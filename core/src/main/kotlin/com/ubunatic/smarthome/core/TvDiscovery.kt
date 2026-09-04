package com.ubunatic.smarthome.core

import okhttp3.OkHttpClient
import okhttp3.Request
import org.w3c.dom.Element
import org.xml.sax.InputSource
import java.io.StringReader
import java.net.DatagramPacket
import java.net.DatagramSocket
import java.net.InetAddress
import java.net.URLDecoder
import java.util.concurrent.CompletableFuture
import java.util.concurrent.TimeUnit
import javax.xml.parsers.DocumentBuilderFactory

data class DiscoveredTv(
    val host: String,
    val name: String,
    val modelName: String? = null,
    val modelNumber: String? = null,
    val manufacturer: String? = null,
    val location: String? = null,
    val udn: String? = null,
    val mac: String? = null,
    val wifiMac: String? = null,
    val wiredMac: String? = null,
)

data class UpnpDeviceDescription(
    val friendlyName: String? = null,
    val modelName: String? = null,
    val modelNumber: String? = null,
    val manufacturer: String? = null,
    val udn: String? = null,
)

object SsdpPacket {
    /**
     * Parses raw SSDP UDP response packet bytes into a case-insensitive map of header names to values.
     */
    fun parseHeaders(packetText: String): Map<String, String> {
        val headers = mutableMapOf<String, String>()
        val lines = packetText.lines()
        for (line in lines) {
            val trimmed = line.trim()
            if (trimmed.isEmpty()) continue
            val colonIndex = trimmed.indexOf(':')
            if (colonIndex > 0) {
                val key = trimmed.substring(0, colonIndex).trim().lowercase()
                val value = trimmed.substring(colonIndex + 1).trim()
                headers[key] = value
            }
        }
        return headers
    }
}

object UpnpDeviceDescriptionParser {
    /**
     * Parses a UPnP device description XML string.
     */
    fun parse(xml: String): UpnpDeviceDescription {
        val factory = DocumentBuilderFactory.newInstance()
        factory.isNamespaceAware = true
        val builder = factory.newDocumentBuilder()
        val doc = builder.parse(InputSource(StringReader(xml)))
        val root = doc.documentElement

        fun Element.getTagValue(tagName: String): String? {
            val list = getElementsByTagName(tagName)
            if (list.length > 0) {
                val text = list.item(0).textContent.trim()
                if (text.isNotEmpty()) return text
            }
            val listNS = getElementsByTagNameNS("*", tagName)
            if (listNS.length > 0) {
                val text = listNS.item(0).textContent.trim()
                if (text.isNotEmpty()) return text
            }
            return null
        }

        return UpnpDeviceDescription(
            friendlyName = root.getTagValue("friendlyName"),
            modelName = root.getTagValue("modelName"),
            modelNumber = root.getTagValue("modelNumber"),
            manufacturer = root.getTagValue("manufacturer"),
            udn = root.getTagValue("UDN"),
        )
    }
}

/**
 * Discovers webOS TVs on the local network using SSDP / UPnP multicast search.
 */
class TvDiscoveryClient(
    private val httpClient: OkHttpClient = OkHttpClient.Builder()
        .connectTimeout(3, TimeUnit.SECONDS)
        .readTimeout(3, TimeUnit.SECONDS)
        .build(),
    private val keyStore: ClientKeyStore? = null,
) {
    companion object {
        const val MULTICAST_ADDRESS = "239.255.255.250"
        const val MULTICAST_PORT = 1900
        const val DEFAULT_TIMEOUT_MS = 2500L

        val SEARCH_TARGETS = listOf(
            "urn:lge-com:service:webos-second-screen:1",
            "urn:schemas-upnp-org:device:MediaRenderer:1",
        )
    }

    /**
     * Sends SSDP M-SEARCH multicast packets and gathers responding devices within [timeoutMs].
     * If [resolveMac] is true and a [keyStore] is provided, attempts to resolve MAC addresses
     * for discovered TVs via SSAP.
     */
    fun discover(
        timeoutMs: Long = DEFAULT_TIMEOUT_MS,
        resolveMac: Boolean = false,
    ): CompletableFuture<List<DiscoveredTv>> {
        val future = CompletableFuture<List<DiscoveredTv>>()

        Thread({
            try {
                val discoveredMap = mutableMapOf<String, DiscoveredTv>()
                val socket = DatagramSocket()
                socket.soTimeout = 500

                val groupAddress = InetAddress.getByName(MULTICAST_ADDRESS)

                for (target in SEARCH_TARGETS) {
                    val mSearch = "M-SEARCH * HTTP/1.1\r\n" +
                        "HOST: $MULTICAST_ADDRESS:$MULTICAST_PORT\r\n" +
                        "MAN: \"ssdp:discover\"\r\n" +
                        "MX: 2\r\n" +
                        "ST: $target\r\n\r\n"

                    val bytes = mSearch.toByteArray(Charsets.UTF_8)
                    val packet = DatagramPacket(bytes, bytes.size, groupAddress, MULTICAST_PORT)
                    socket.send(packet)
                }

                val buffer = ByteArray(4096)
                val deadline = System.currentTimeMillis() + timeoutMs

                while (System.currentTimeMillis() < deadline) {
                    val receivePacket = DatagramPacket(buffer, buffer.size)
                    try {
                        socket.receive(receivePacket)
                        val text = String(receivePacket.data, 0, receivePacket.length, Charsets.UTF_8)
                        val headers = SsdpPacket.parseHeaders(text)
                        val host = receivePacket.address.hostAddress ?: continue

                        val location = headers["location"]
                        var dlnaName = headers["dlnadevicename.lge.com"]
                        if (!dlnaName.isNullOrBlank()) {
                            try {
                                dlnaName = URLDecoder.decode(dlnaName, "UTF-8")
                            } catch (_: Exception) {}
                        }

                        val existing = discoveredMap[host]
                        if (existing == null) {
                            discoveredMap[host] = DiscoveredTv(
                                host = host,
                                name = dlnaName ?: "webOS TV ($host)",
                                location = location,
                            )
                        } else if (existing.location.isNullOrBlank() && !location.isNullOrBlank()) {
                            discoveredMap[host] = existing.copy(location = location)
                        }
                    } catch (_: java.net.SocketTimeoutException) {
                        // socket read timeout, continue until deadline
                    }
                }
                socket.close()

                val resolvedList = mutableListOf<DiscoveredTv>()
                for ((host, tv) in discoveredMap) {
                    var enriched = tv
                    if (!tv.location.isNullOrBlank()) {
                        try {
                            val request = Request.Builder().url(tv.location).build()
                            val response = httpClient.newCall(request).execute()
                            if (response.isSuccessful) {
                                val bodyXml = response.body?.string().orEmpty()
                                val desc = UpnpDeviceDescriptionParser.parse(bodyXml)
                                enriched = enriched.copy(
                                    name = desc.friendlyName?.ifBlank { null } ?: enriched.name,
                                    modelName = desc.modelName?.ifBlank { null },
                                    modelNumber = desc.modelNumber?.ifBlank { null },
                                    manufacturer = desc.manufacturer?.ifBlank { null },
                                    udn = desc.udn?.ifBlank { null },
                                )
                            }
                        } catch (_: Exception) {}
                    }

                    if (resolveMac && keyStore != null) {
                        try {
                            val client = WebOsTvClient(host = host, keyStore = keyStore)
                            val macs = client.resolveMacAddresses().get(2, TimeUnit.SECONDS)
                            val wifiMac = macs.first
                            val wiredMac = macs.second
                            val preferredMac = wifiMac ?: wiredMac
                            enriched = enriched.copy(
                                mac = preferredMac,
                                wifiMac = wifiMac,
                                wiredMac = wiredMac,
                            )
                        } catch (_: Exception) {}
                    }

                    resolvedList.add(enriched)
                }

                future.complete(resolvedList)
            } catch (t: Throwable) {
                future.completeExceptionally(t)
            }
        }, "TvDiscoveryThread").start()

        return future
    }
}
