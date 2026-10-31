package com.ubunatic.smarthome.core

import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import org.w3c.dom.Element
import org.xml.sax.InputSource
import java.io.StringReader
import java.security.MessageDigest
import java.security.SecureRandom
import java.security.cert.X509Certificate
import java.util.concurrent.CompletableFuture
import java.util.concurrent.TimeUnit
import javax.net.ssl.SSLContext
import javax.net.ssl.TrustManager
import javax.net.ssl.X509TrustManager
import javax.xml.parsers.DocumentBuilderFactory

class FritzBoxException(message: String, cause: Throwable? = null) : Exception(message, cause)

data class FritzDeviceHostEntry(
    val ipAddress: String,
    val macAddress: String,
    val hostName: String,
    val interfaceType: String,
    val active: Boolean,
    val leaseTimeRemaining: Int,
)

data class FritzHostEntry(
    val hostName: String,
    val filterProfileId: String,
    val timeUsed: Int,
    val timeMax: Int,
    val ticketsInAdvance: Int,
    val ticketValid: Int,
    val isTimeShared: Boolean,
    val wanAccess: String,
)

data class FritzTicketResult(
    val timeUsed: Int,
    val timeMax: Int,
    val ticketsInAdvance: Int,
    val ticketValid: Int,
)

/**
 * Pure JVM Kotlin client for FRITZ!Box TR-064 SOAP interface (`X_AVM-DE_HostFilter` and `Hosts:1`).
 * Supports HTTP Digest Authentication and self-signed TLS certificates (port 49443).
 */
class FritzBoxTr064Client(
    val host: String = DEFAULT_HOST,
    val port: Int = DEFAULT_PORT,
    private val username: String,
    private val password: String,
    private val httpClient: OkHttpClient = createDefaultOkHttpClient(),
) {

    private val baseUrl: String = if (port == 443 || port == 49443) {
        "https://$host:$port"
    } else {
        "http://$host:$port"
    }

    /**
     * Queries host information (IP, hostname, active status) by MAC address using Hosts:1.
     */
    fun getSpecificHostEntryByMAC(mac: String): CompletableFuture<FritzDeviceHostEntry> {
        val action = "GetSpecificHostEntry"
        val payloadXml = "<u:$action xmlns:u=\"$HOSTS_SERVICE_URN\"><NewMACAddress>$mac</NewMACAddress></u:$action>"
        return CompletableFuture.supplyAsync {
            val responseXml = executeSoapAction(action, payloadXml, HOSTS_SERVICE_URN, HOSTS_ACTION_PATH)
            parseDeviceHostEntry(responseXml)
        }
    }

    /**
     * Sends a router-level Wake-on-LAN request for [mac] using Hosts:1 (X_AVM-DE_WakeOnLANByMACAddress).
     */
    fun wakeOnLANByMACAddress(mac: String): CompletableFuture<Unit> {
        val action = "X_AVM-DE_WakeOnLANByMACAddress"
        val payloadXml = "<u:$action xmlns:u=\"$HOSTS_SERVICE_URN\"><NewMACAddress>$mac</NewMACAddress></u:$action>"
        return CompletableFuture.supplyAsync {
            executeSoapAction(action, payloadXml, HOSTS_SERVICE_URN, HOSTS_ACTION_PATH)
            Unit
        }
    }

    /**
     * Resolves host IP by MAC address and then queries its filter profile.
     */
    fun getHostEntryByMAC(mac: String): CompletableFuture<Pair<FritzHostEntry, FritzDeviceHostEntry>> {
        return getSpecificHostEntryByMAC(mac).thenCompose { devHost ->
            if (devHost.ipAddress.isBlank()) {
                val future = CompletableFuture<Pair<FritzHostEntry, FritzDeviceHostEntry>>()
                future.completeExceptionally(FritzBoxException("No IP address found for MAC $mac"))
                future
            } else {
                getHostEntryByIP(devHost.ipAddress).thenApply { filterEntry ->
                    filterEntry to devHost
                }
            }
        }
    }

    /**
     * Queries current filter profile and time budget status for [ip].
     */
    fun getHostEntryByIP(ip: String): CompletableFuture<FritzHostEntry> {
        val action = "GetHostEntryByIP"
        val payloadXml = "<u:$action xmlns:u=\"$SERVICE_URN\"><NewIPv4Address>$ip</NewIPv4Address></u:$action>"
        return CompletableFuture.supplyAsync {
            val responseXml = executeSoapAction(action, payloadXml)
            parseHostEntry(responseXml)
        }
    }

    /**
     * Adds a 45-minute bonus ticket to the device identified by [ip].
     */
    fun addTicketTimeByIP(ip: String): CompletableFuture<FritzTicketResult> {
        val action = "AddTicketTimeToHostEntryByIP"
        val payloadXml = "<u:$action xmlns:u=\"$SERVICE_URN\"><NewIPv4Address>$ip</NewIPv4Address></u:$action>"
        return CompletableFuture.supplyAsync {
            val responseXml = executeSoapAction(action, payloadXml)
            parseTicketResult(responseXml)
        }
    }

    /**
     * Adds a 45-minute bonus ticket to the device identified by [ip] (alias for addTicketTimeByIP).
     */
    fun extendTicketByIP(ip: String): CompletableFuture<FritzTicketResult> = addTicketTimeByIP(ip)

    /**
     * Resolves host IP by MAC address and adds a 45-minute bonus ticket.
     */
    fun extendTicketByMAC(mac: String): CompletableFuture<Pair<FritzTicketResult, FritzDeviceHostEntry>> {
        return getSpecificHostEntryByMAC(mac).thenCompose { devHost ->
            if (devHost.ipAddress.isBlank()) {
                val future = CompletableFuture<Pair<FritzTicketResult, FritzDeviceHostEntry>>()
                future.completeExceptionally(FritzBoxException("No IP address found for MAC $mac"))
                future
            } else {
                addTicketTimeByIP(devHost.ipAddress).thenApply { res ->
                    res to devHost
                }
            }
        }
    }

    /**
     * Resolves host IP by MAC address and adds a 45-minute bonus ticket (alias for extendTicketByMAC).
     */
    fun addTicketTimeByMAC(mac: String): CompletableFuture<Pair<FritzTicketResult, FritzDeviceHostEntry>> = extendTicketByMAC(mac)

    /**
     * Resolves host IP by MAC address and blocks ([disallow] = true) or unblocks ([disallow] = false) internet access.
     */
    fun disallowWANAccessByMAC(mac: String, disallow: Boolean): CompletableFuture<FritzDeviceHostEntry> {
        return getSpecificHostEntryByMAC(mac).thenCompose { devHost ->
            if (devHost.ipAddress.isBlank()) {
                val future = CompletableFuture<FritzDeviceHostEntry>()
                future.completeExceptionally(FritzBoxException("No IP address found for MAC $mac"))
                future
            } else {
                disallowWANAccessByIP(devHost.ipAddress, disallow).thenApply { devHost }
            }
        }
    }

    /**
     * Blocks ([disallow] = true) or unblocks ([disallow] = false) internet access for [ip].
     */
    fun disallowWANAccessByIP(ip: String, disallow: Boolean): CompletableFuture<Unit> {
        val action = "DisallowWANAccessByIP"
        val disallowVal = if (disallow) "1" else "0"
        val payloadXml = "<u:$action xmlns:u=\"$SERVICE_URN\"><NewIPv4Address>$ip</NewIPv4Address><NewDisallow>$disallowVal</NewDisallow></u:$action>"
        return CompletableFuture.supplyAsync {
            executeSoapAction(action, payloadXml)
            Unit
        }
    }

    /**
     * Queries whether WAN access is disallowed and current WAN access state for [ip].
     * Returns Pair(disallowed, wanAccess).
     */
    fun getWANAccessByIP(ip: String): CompletableFuture<Pair<Boolean, String>> {
        val action = "GetWANAccessByIP"
        val payloadXml = "<u:$action xmlns:u=\"$SERVICE_URN\"><NewIPv4Address>$ip</NewIPv4Address></u:$action>"
        return CompletableFuture.supplyAsync {
            val responseXml = executeSoapAction(action, payloadXml)
            parseWANAccess(responseXml)
        }
    }

    private fun executeSoapAction(
        action: String,
        actionPayloadXml: String,
        serviceUrn: String = SERVICE_URN,
        actionPath: String = ACTION_PATH,
    ): String {
        val soapBody = """
            <?xml version="1.0"?>
            <s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/" s:encodingStyle="http://schemas.xmlsoap.org/soap/encoding/">
                <s:Body>
                    $actionPayloadXml
                </s:Body>
            </s:Envelope>
        """.trimIndent()

        val url = "$baseUrl$actionPath"
        val soapActionHeader = "\"$serviceUrn#$action\""
        val mediaType = "text/xml; charset=utf-8".toMediaType()

        val initialRequest = Request.Builder()
            .url(url)
            .post(soapBody.toRequestBody(mediaType))
            .header("SoapAction", soapActionHeader)
            .build()

        val initialResponse = try {
            httpClient.newCall(initialRequest).execute()
        } catch (e: Exception) {
            throw FritzBoxException("Failed to send initial SOAP request to $url: ${e.message}", e)
        }

        val (statusCode, responseBody) = initialResponse.use { resp ->
            if (resp.code == 401) {
                val authHeader = resp.header("WWW-Authenticate")
                    ?: throw FritzBoxException("401 Unauthorized but missing WWW-Authenticate header")

                val digestAuth = buildDigestAuthHeader(
                    challenge = authHeader,
                    username = username,
                    password = password,
                    method = "POST",
                    uri = actionPath,
                )

                val authenticatedRequest = Request.Builder()
                    .url(url)
                    .post(soapBody.toRequestBody(mediaType))
                    .header("SoapAction", soapActionHeader)
                    .header("Authorization", digestAuth)
                    .build()

                try {
                    httpClient.newCall(authenticatedRequest).execute().use { authResp ->
                        val body = authResp.body?.string().orEmpty()
                        authResp.code to body
                    }
                } catch (e: Exception) {
                    throw FritzBoxException("Failed to execute authenticated SOAP request: ${e.message}", e)
                }
            } else {
                val body = resp.body?.string().orEmpty()
                resp.code to body
            }
        }

        if (statusCode !in 200..299) {
            throw FritzBoxException("SOAP request failed with HTTP $statusCode: $responseBody")
        }
        return responseBody
    }

    private fun parseDeviceHostEntry(xml: String): FritzDeviceHostEntry {
        try {
            val doc = parseXmlDocument(xml)
            return FritzDeviceHostEntry(
                ipAddress = doc.getTagText("NewIPAddress"),
                macAddress = doc.getTagText("NewMACAddress"),
                hostName = doc.getTagText("NewHostName"),
                interfaceType = doc.getTagText("NewInterfaceType"),
                active = doc.getTagText("NewActive") == "1",
                leaseTimeRemaining = doc.getTagText("NewLeaseTimeRemaining").toIntOrNull() ?: 0,
            )
        } catch (e: Exception) {
            throw FritzBoxException("Failed to parse GetSpecificHostEntry response: ${e.message}", e)
        }
    }

    private fun parseHostEntry(xml: String): FritzHostEntry {
        try {
            val doc = parseXmlDocument(xml)
            return FritzHostEntry(
                hostName = doc.getTagText("NewHostName"),
                filterProfileId = doc.getTagText("NewFilterProfileID"),
                timeUsed = doc.getTagText("NewTimeUsed").toIntOrNull() ?: 0,
                timeMax = doc.getTagText("NewTimeMax").toIntOrNull() ?: 0,
                ticketsInAdvance = doc.getTagText("NewTicketsInAdvance").toIntOrNull() ?: 0,
                ticketValid = doc.getTagText("NewTicketValid").toIntOrNull() ?: 0,
                isTimeShared = doc.getTagText("NewIsTimeShared") == "1",
                wanAccess = doc.getTagText("NewWANAccess"),
            )
        } catch (e: Exception) {
            throw FritzBoxException("Failed to parse GetHostEntryByIP response: ${e.message}", e)
        }
    }

    private fun parseTicketResult(xml: String): FritzTicketResult {
        try {
            val doc = parseXmlDocument(xml)
            return FritzTicketResult(
                timeUsed = doc.getTagText("NewTimeUsed").toIntOrNull() ?: 0,
                timeMax = doc.getTagText("NewTimeMax").toIntOrNull() ?: 0,
                ticketsInAdvance = doc.getTagText("NewTicketsInAdvance").toIntOrNull() ?: 0,
                ticketValid = doc.getTagText("NewTicketValid").toIntOrNull() ?: 0,
            )
        } catch (e: Exception) {
            throw FritzBoxException("Failed to parse AddTicketTimeToHostEntryByIP response: ${e.message}", e)
        }
    }

    private fun parseWANAccess(xml: String): Pair<Boolean, String> {
        try {
            val doc = parseXmlDocument(xml)
            val disallowed = doc.getTagText("NewDisallow") == "1"
            val wanAccess = doc.getTagText("NewWANAccess")
            return disallowed to wanAccess
        } catch (e: Exception) {
            throw FritzBoxException("Failed to parse GetWANAccessByIP response: ${e.message}", e)
        }
    }

    private fun parseXmlDocument(xml: String): Element {
        val factory = DocumentBuilderFactory.newInstance()
        factory.isNamespaceAware = true
        val builder = factory.newDocumentBuilder()
        val doc = builder.parse(InputSource(StringReader(xml)))
        return doc.documentElement
    }

    private fun Element.getTagText(tagName: String): String {
        val list = getElementsByTagName(tagName)
        if (list.length > 0) {
            return list.item(0).textContent.trim()
        }
        val listWithNS = getElementsByTagNameNS("*", tagName)
        if (listWithNS.length > 0) {
            return listWithNS.item(0).textContent.trim()
        }
        return ""
    }

    companion object {
        const val DEFAULT_HOST = "fritz.box"
        const val DEFAULT_PORT = 49443
        const val HTTP_PORT = 49000
        const val SERVICE_URN = "urn:dslforum-org:service:X_AVM-DE_HostFilter:1"
        const val ACTION_PATH = "/upnp/control/x_hostfilter"
        const val HOSTS_SERVICE_URN = "urn:dslforum-org:service:Hosts:1"
        const val HOSTS_ACTION_PATH = "/upnp/control/hosts"

        fun createDefaultOkHttpClient(): OkHttpClient {
            val trustAllManager = object : X509TrustManager {
                override fun checkClientTrusted(chain: Array<out X509Certificate>?, authType: String?) = Unit
                override fun checkServerTrusted(chain: Array<out X509Certificate>?, authType: String?) = Unit
                override fun getAcceptedIssuers(): Array<X509Certificate> = arrayOf()
            }
            val sslContext = SSLContext.getInstance("TLS")
            sslContext.init(null, arrayOf<TrustManager>(trustAllManager), SecureRandom())

            return OkHttpClient.Builder()
                .connectTimeout(10, TimeUnit.SECONDS)
                .readTimeout(10, TimeUnit.SECONDS)
                .sslSocketFactory(sslContext.socketFactory, trustAllManager)
                .hostnameVerifier { _, _ -> true }
                .build()
        }

        fun buildDigestAuthHeader(
            challenge: String,
            username: String,
            password: String,
            method: String,
            uri: String,
        ): String {
            if (!challenge.startsWith("Digest ", ignoreCase = true)) {
                throw FritzBoxException("Unsupported authentication challenge: $challenge")
            }

            val params = parseDigestChallenge(challenge.substring(7))
            val realm = params["realm"] ?: ""
            val nonce = params["nonce"] ?: ""
            val qop = params["qop"] ?: ""
            val opaque = params["opaque"]
            val algorithm = params["algorithm"]?.uppercase() ?: "MD5"

            if (algorithm != "MD5") {
                throw FritzBoxException("Unsupported digest algorithm: $algorithm")
            }

            val ha1 = md5Hex("$username:$realm:$password")
            val ha2 = md5Hex("$method:$uri")

            val cnonce: String
            val nc: String
            val response: String

            if (qop.contains("auth")) {
                val cnonceBytes = ByteArray(8)
                SecureRandom().nextBytes(cnonceBytes)
                cnonce = cnonceBytes.joinToString("") { "%02x".format(it) }
                nc = "00000001"
                response = md5Hex("$ha1:$nonce:$nc:$cnonce:auth:$ha2")
            } else {
                cnonce = ""
                nc = ""
                response = md5Hex("$ha1:$nonce:$ha2")
            }

            val parts = mutableListOf(
                "username=\"$username\"",
                "realm=\"$realm\"",
                "nonce=\"$nonce\"",
                "uri=\"$uri\"",
                "response=\"$response\"",
                "algorithm=$algorithm",
            )

            if (qop.isNotEmpty()) {
                parts.add("qop=\"auth\"")
                parts.add("nc=$nc")
                parts.add("cnonce=\"$cnonce\"")
            }
            if (!opaque.isNullOrEmpty()) {
                parts.add("opaque=\"$opaque\"")
            }

            return "Digest " + parts.joinToString(", ")
        }

        private fun md5Hex(data: String): String {
            val md = MessageDigest.getInstance("MD5")
            val digest = md.digest(data.toByteArray(Charsets.UTF_8))
            return digest.joinToString("") { "%02x".format(it) }
        }

        private fun parseDigestChallenge(input: String): Map<String, String> {
            val result = mutableMapOf<String, String>()
            val pairs = input.split(",")
            for (pair in pairs) {
                val parts = pair.trim().split("=", limit = 2)
                if (parts.size == 2) {
                    val key = parts[0].trim()
                    val value = parts[1].trim().trim('"')
                    result[key] = value
                }
            }
            return result
        }
    }
}
