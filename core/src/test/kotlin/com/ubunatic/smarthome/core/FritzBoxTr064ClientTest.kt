package com.ubunatic.smarthome.core

import okhttp3.mockwebserver.Dispatcher
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import okhttp3.mockwebserver.RecordedRequest
import org.junit.jupiter.api.AfterEach
import org.junit.jupiter.api.Assertions.assertEquals
import org.junit.jupiter.api.Assertions.assertFalse
import org.junit.jupiter.api.Assertions.assertTrue
import org.junit.jupiter.api.BeforeEach
import org.junit.jupiter.api.Test
import java.util.concurrent.TimeUnit

class FritzBoxTr064ClientTest {

    private lateinit var server: MockWebServer

    @BeforeEach
    fun setUp() {
        server = MockWebServer()
        server.start()
    }

    @AfterEach
    fun tearDown() {
        server.shutdown()
    }

    @Test
    fun `getHostEntryByIP handles 401 digest challenge and parses response`() {
        var requestCount = 0

        server.dispatcher = object : Dispatcher() {
            override fun dispatch(request: RecordedRequest): MockResponse {
                requestCount++
                val auth = request.getHeader("Authorization")
                if (auth == null) {
                    return MockResponse()
                        .setResponseCode(401)
                        .setHeader(
                            "WWW-Authenticate",
                            """Digest realm="HTTPS Access",nonce="TESTNONCE123",algorithm=MD5,qop="auth""""
                        )
                }

                assertTrue(auth.contains("""username="testuser""""))
                assertTrue(auth.contains("""nonce="TESTNONCE123""""))
                assertTrue(auth.contains("""uri="/upnp/control/x_hostfilter""""))
                assertEquals(
                    "\"urn:dslforum-org:service:X_AVM-DE_HostFilter:1#GetHostEntryByIP\"",
                    request.getHeader("SoapAction")
                )

                val body = request.body.readUtf8()
                assertTrue(body.contains("<NewIPv4Address>198.51.100.50</NewIPv4Address>"))

                val respXml = """
                    <?xml version="1.0"?>
                    <s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/" s:encodingStyle="http://schemas.xmlsoap.org/soap/encoding/">
                    <s:Body>
                    <u:GetHostEntryByIPResponse xmlns:u="urn:dslforum-org:service:X_AVM-DE_HostFilter:1">
                    <NewHostName>Example TV</NewHostName>
                    <NewFilterProfileID>filtprof8470</NewFilterProfileID>
                    <NewTimeUsed>120</NewTimeUsed>
                    <NewTimeMax>18000</NewTimeMax>
                    <NewTicketsInAdvance>1</NewTicketsInAdvance>
                    <NewTicketValid>45</NewTicketValid>
                    <NewIsTimeShared>1</NewIsTimeShared>
                    <NewWANAccess>granted</NewWANAccess>
                    </u:GetHostEntryByIPResponse>
                    </s:Body>
                    </s:Envelope>
                """.trimIndent()

                return MockResponse()
                    .setResponseCode(200)
                    .setHeader("Content-Type", "text/xml; charset=utf-8")
                    .setBody(respXml)
            }
        }

        val client = FritzBoxTr064Client(
            host = server.hostName,
            port = server.port,
            username = "testuser",
            password = "testpass",
            httpClient = okhttp3.OkHttpClient(),
        )

        val entry = client.getHostEntryByIP("198.51.100.50").get(5, TimeUnit.SECONDS)

        assertEquals(2, requestCount, "Should make 2 requests: initial 401 challenge and digest retry")
        assertEquals("Example TV", entry.hostName)
        assertEquals("filtprof8470", entry.filterProfileId)
        assertEquals(120, entry.timeUsed)
        assertEquals(18000, entry.timeMax)
        assertEquals(1, entry.ticketsInAdvance)
        assertEquals(45, entry.ticketValid)
        assertTrue(entry.isTimeShared)
        assertEquals("granted", entry.wanAccess)
    }

    @Test
    fun `addTicketTimeByIP sends AddTicketTimeToHostEntryByIP action and returns ticket result`() {
        server.dispatcher = object : Dispatcher() {
            override fun dispatch(request: RecordedRequest): MockResponse {
                val auth = request.getHeader("Authorization")
                if (auth == null) {
                    return MockResponse()
                        .setResponseCode(401)
                        .setHeader(
                            "WWW-Authenticate",
                            """Digest realm="HTTPS Access",nonce="NONCE456",algorithm=MD5,qop="auth""""
                        )
                }

                assertEquals(
                    "\"urn:dslforum-org:service:X_AVM-DE_HostFilter:1#AddTicketTimeToHostEntryByIP\"",
                    request.getHeader("SoapAction")
                )

                val respXml = """
                    <?xml version="1.0"?>
                    <s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/" s:encodingStyle="http://schemas.xmlsoap.org/soap/encoding/">
                    <s:Body>
                    <u:AddTicketTimeToHostEntryByIPResponse xmlns:u="urn:dslforum-org:service:X_AVM-DE_HostFilter:1">
                    <NewTimeUsed>0</NewTimeUsed>
                    <NewTimeMax>18000</NewTimeMax>
                    <NewTicketsInAdvance>2</NewTicketsInAdvance>
                    <NewTicketValid>90</NewTicketValid>
                    </u:AddTicketTimeToHostEntryByIPResponse>
                    </s:Body>
                    </s:Envelope>
                """.trimIndent()

                return MockResponse()
                    .setResponseCode(200)
                    .setHeader("Content-Type", "text/xml; charset=utf-8")
                    .setBody(respXml)
            }
        }

        val client = FritzBoxTr064Client(
            host = server.hostName,
            port = server.port,
            username = "admin",
            password = "secret",
            httpClient = okhttp3.OkHttpClient(),
        )

        val result = client.addTicketTimeByIP("198.51.100.50").get(5, TimeUnit.SECONDS)

        assertEquals(0, result.timeUsed)
        assertEquals(18000, result.timeMax)
        assertEquals(2, result.ticketsInAdvance)
        assertEquals(90, result.ticketValid)
    }

    @Test
    fun `buildDigestAuthHeader generates valid digest response without qop`() {
        val challenge = """Digest realm="testrealm@host.com", nonce="dcd98b7102dd2f0e8b11d0f600bfb0c093""""
        val header = FritzBoxTr064Client.buildDigestAuthHeader(
            challenge = challenge,
            username = "Mufasa",
            password = "CircleOfLife",
            method = "GET",
            uri = "/dir/index.html",
        )

        assertTrue(header.startsWith("Digest "))
        assertTrue(header.contains("""username="Mufasa""""))
        assertTrue(header.contains("""realm="testrealm@host.com""""))
        assertTrue(header.contains("""nonce="dcd98b7102dd2f0e8b11d0f600bfb0c093""""))
        assertTrue(header.contains("""uri="/dir/index.html""""))
        assertTrue(header.contains("""response="1949323746fe6a43ef61f9606e7febea""""))
    }

    @Test
    fun `disallowWANAccessByIP sends DisallowWANAccessByIP action`() {
        var recordedBody = ""
        server.dispatcher = object : Dispatcher() {
            override fun dispatch(request: RecordedRequest): MockResponse {
                val auth = request.getHeader("Authorization")
                if (auth == null) {
                    return MockResponse()
                        .setResponseCode(401)
                        .setHeader(
                            "WWW-Authenticate",
                            """Digest realm="HTTPS Access",nonce="NONCE789",algorithm=MD5,qop="auth""""
                        )
                }

                assertEquals(
                    "\"urn:dslforum-org:service:X_AVM-DE_HostFilter:1#DisallowWANAccessByIP\"",
                    request.getHeader("SoapAction")
                )
                recordedBody = request.body.readUtf8()

                val respXml = """
                    <?xml version="1.0"?>
                    <s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/" s:encodingStyle="http://schemas.xmlsoap.org/soap/encoding/">
                    <s:Body>
                    <u:DisallowWANAccessByIPResponse xmlns:u="urn:dslforum-org:service:X_AVM-DE_HostFilter:1">
                    </u:DisallowWANAccessByIPResponse>
                    </s:Body>
                    </s:Envelope>
                """.trimIndent()

                return MockResponse()
                    .setResponseCode(200)
                    .setHeader("Content-Type", "text/xml; charset=utf-8")
                    .setBody(respXml)
            }
        }

        val client = FritzBoxTr064Client(
            host = server.hostName,
            port = server.port,
            username = "admin",
            password = "secret",
            httpClient = okhttp3.OkHttpClient(),
        )

        client.disallowWANAccessByIP("198.51.100.50", true).get(5, TimeUnit.SECONDS)
        assertTrue(recordedBody.contains("<NewIPv4Address>198.51.100.50</NewIPv4Address>"))
        assertTrue(recordedBody.contains("<NewDisallow>1</NewDisallow>"))
    }

    @Test
    fun `getWANAccessByIP sends GetWANAccessByIP action and parses result`() {
        server.dispatcher = object : Dispatcher() {
            override fun dispatch(request: RecordedRequest): MockResponse {
                val auth = request.getHeader("Authorization")
                if (auth == null) {
                    return MockResponse()
                        .setResponseCode(401)
                        .setHeader(
                            "WWW-Authenticate",
                            """Digest realm="HTTPS Access",nonce="NONCE789",algorithm=MD5,qop="auth""""
                        )
                }

                assertEquals(
                    "\"urn:dslforum-org:service:X_AVM-DE_HostFilter:1#GetWANAccessByIP\"",
                    request.getHeader("SoapAction")
                )

                val respXml = """
                    <?xml version="1.0"?>
                    <s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/" s:encodingStyle="http://schemas.xmlsoap.org/soap/encoding/">
                    <s:Body>
                    <u:GetWANAccessByIPResponse xmlns:u="urn:dslforum-org:service:X_AVM-DE_HostFilter:1">
                    <NewDisallow>1</NewDisallow>
                    <NewWANAccess>denied</NewWANAccess>
                    </u:GetWANAccessByIPResponse>
                    </s:Body>
                    </s:Envelope>
                """.trimIndent()

                return MockResponse()
                    .setResponseCode(200)
                    .setHeader("Content-Type", "text/xml; charset=utf-8")
                    .setBody(respXml)
            }
        }

        val client = FritzBoxTr064Client(
            host = server.hostName,
            port = server.port,
            username = "admin",
            password = "secret",
            httpClient = okhttp3.OkHttpClient(),
        )

        val (disallowed, wanAccess) = client.getWANAccessByIP("198.51.100.50").get(5, TimeUnit.SECONDS)
        assertTrue(disallowed)
        assertEquals("denied", wanAccess)
    }

    @Test
    fun `getSpecificHostEntryByMAC sends GetSpecificHostEntry action and parses device host entry`() {
        server.dispatcher = object : Dispatcher() {
            override fun dispatch(request: RecordedRequest): MockResponse {
                val auth = request.getHeader("Authorization")
                if (auth == null) {
                    return MockResponse()
                        .setResponseCode(401)
                        .setHeader(
                            "WWW-Authenticate",
                            """Digest realm="HTTPS Access",nonce="NONCE_MAC_1",algorithm=MD5,qop="auth""""
                        )
                }

                assertEquals(
                    "\"urn:dslforum-org:service:Hosts:1#GetSpecificHostEntry\"",
                    request.getHeader("SoapAction")
                )
                val body = request.body.readUtf8()
                assertTrue(body.contains("<NewMACAddress>02:00:00:00:00:01</NewMACAddress>"))

                val respXml = """
                    <?xml version="1.0"?>
                    <s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/" s:encodingStyle="http://schemas.xmlsoap.org/soap/encoding/">
                    <s:Body>
                    <u:GetSpecificHostEntryResponse xmlns:u="urn:dslforum-org:service:Hosts:1">
                    <NewIPAddress>198.51.100.50</NewIPAddress>
                    <NewAddressSource>DHCP</NewAddressSource>
                    <NewLeaseTimeRemaining>86400</NewLeaseTimeRemaining>
                    <NewMACAddress>02:00:00:00:00:01</NewMACAddress>
                    <NewHostName>LG-webOS-TV</NewHostName>
                    <NewInterfaceType>Ethernet</NewInterfaceType>
                    <NewActive>1</NewActive>
                    </u:GetSpecificHostEntryResponse>
                    </s:Body>
                    </s:Envelope>
                """.trimIndent()

                return MockResponse()
                    .setResponseCode(200)
                    .setHeader("Content-Type", "text/xml; charset=utf-8")
                    .setBody(respXml)
            }
        }

        val client = FritzBoxTr064Client(
            host = server.hostName,
            port = server.port,
            username = "admin",
            password = "secret",
            httpClient = okhttp3.OkHttpClient(),
        )

        val devHost = client.getSpecificHostEntryByMAC("02:00:00:00:00:01").get(5, TimeUnit.SECONDS)
        assertEquals("198.51.100.50", devHost.ipAddress)
        assertEquals("02:00:00:00:00:01", devHost.macAddress)
        assertEquals("LG-webOS-TV", devHost.hostName)
        assertEquals("Ethernet", devHost.interfaceType)
        assertTrue(devHost.active)
        assertEquals(86400, devHost.leaseTimeRemaining)
    }

    @Test
    fun `getHostEntryByMAC chains MAC discovery and IP filter query`() {
        server.dispatcher = object : Dispatcher() {
            override fun dispatch(request: RecordedRequest): MockResponse {
                val auth = request.getHeader("Authorization")
                if (auth == null) {
                    return MockResponse()
                        .setResponseCode(401)
                        .setHeader(
                            "WWW-Authenticate",
                            """Digest realm="HTTPS Access",nonce="NONCE_MAC_2",algorithm=MD5,qop="auth""""
                        )
                }

                val action = request.getHeader("SoapAction").orEmpty()
                if (action.contains("Hosts:1#GetSpecificHostEntry")) {
                    val respXml = """
                        <?xml version="1.0"?>
                        <s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/" s:encodingStyle="http://schemas.xmlsoap.org/soap/encoding/">
                        <s:Body>
                        <u:GetSpecificHostEntryResponse xmlns:u="urn:dslforum-org:service:Hosts:1">
                        <NewIPAddress>198.51.100.88</NewIPAddress>
                        <NewMACAddress>AA:BB:CC:DD:EE:FF</NewMACAddress>
                        <NewHostName>SmartTV</NewHostName>
                        <NewActive>1</NewActive>
                        </u:GetSpecificHostEntryResponse>
                        </s:Body>
                        </s:Envelope>
                    """.trimIndent()
                    return MockResponse().setResponseCode(200).setHeader("Content-Type", "text/xml; charset=utf-8").setBody(respXml)
                }

                if (action.contains("X_AVM-DE_HostFilter:1#GetHostEntryByIP")) {
                    val respXml = """
                        <?xml version="1.0"?>
                        <s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/" s:encodingStyle="http://schemas.xmlsoap.org/soap/encoding/">
                        <s:Body>
                        <u:GetHostEntryByIPResponse xmlns:u="urn:dslforum-org:service:X_AVM-DE_HostFilter:1">
                        <NewHostName>SmartTV</NewHostName>
                        <NewFilterProfileID>Standard</NewFilterProfileID>
                        <NewTimeUsed>10</NewTimeUsed>
                        <NewTimeMax>18000</NewTimeMax>
                        <NewTicketsInAdvance>1</NewTicketsInAdvance>
                        <NewTicketValid>30</NewTicketValid>
                        <NewIsTimeShared>0</NewIsTimeShared>
                        <NewWANAccess>granted</NewWANAccess>
                        </u:GetHostEntryByIPResponse>
                        </s:Body>
                        </s:Envelope>
                    """.trimIndent()
                    return MockResponse().setResponseCode(200).setHeader("Content-Type", "text/xml; charset=utf-8").setBody(respXml)
                }

                return MockResponse().setResponseCode(404)
            }
        }

        val client = FritzBoxTr064Client(
            host = server.hostName,
            port = server.port,
            username = "admin",
            password = "secret",
            httpClient = okhttp3.OkHttpClient(),
        )

        val (filterEntry, devHost) = client.getHostEntryByMAC("AA:BB:CC:DD:EE:FF").get(5, TimeUnit.SECONDS)
        assertEquals("198.51.100.88", devHost.ipAddress)
        assertEquals("Standard", filterEntry.filterProfileId)
        assertEquals("granted", filterEntry.wanAccess)
        assertEquals(30, filterEntry.ticketValid)
    }

    @Test
    fun `wakeOnLANByMACAddress sends X_AVM-DE_WakeOnLANByMACAddress action with NewMACAddress`() {
        var recordedBody = ""
        server.dispatcher = object : Dispatcher() {
            override fun dispatch(request: RecordedRequest): MockResponse {
                val auth = request.getHeader("Authorization")
                if (auth == null) {
                    return MockResponse()
                        .setResponseCode(401)
                        .setHeader(
                            "WWW-Authenticate",
                            """Digest realm="HTTPS Access",nonce="NONCE_WOL",algorithm=MD5,qop="auth""""
                        )
                }

                assertEquals(
                    "\"urn:dslforum-org:service:Hosts:1#X_AVM-DE_WakeOnLANByMACAddress\"",
                    request.getHeader("SoapAction")
                )
                assertEquals("/upnp/control/hosts", request.path)
                recordedBody = request.body.readUtf8()

                val respXml = """
                    <?xml version="1.0"?>
                    <s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/" s:encodingStyle="http://schemas.xmlsoap.org/soap/encoding/">
                    <s:Body>
                    <u:X_AVM-DE_WakeOnLANByMACAddressResponse xmlns:u="urn:dslforum-org:service:Hosts:1">
                    </u:X_AVM-DE_WakeOnLANByMACAddressResponse>
                    </s:Body>
                    </s:Envelope>
                """.trimIndent()

                return MockResponse()
                    .setResponseCode(200)
                    .setHeader("Content-Type", "text/xml; charset=utf-8")
                    .setBody(respXml)
            }
        }

        val client = FritzBoxTr064Client(
            host = server.hostName,
            port = server.port,
            username = "admin",
            password = "secret",
            httpClient = okhttp3.OkHttpClient(),
        )

        client.wakeOnLANByMACAddress("02:00:00:00:00:03").get(5, TimeUnit.SECONDS)
        assertTrue(recordedBody.contains("<NewMACAddress>02:00:00:00:00:03</NewMACAddress>"))
    }

    @Test
    fun `extendTicketByIP and extendTicketByMAC add bonus tickets successfully`() {
        server.dispatcher = object : Dispatcher() {
            override fun dispatch(request: RecordedRequest): MockResponse {
                val auth = request.getHeader("Authorization")
                if (auth == null) {
                    return MockResponse()
                        .setResponseCode(401)
                        .setHeader(
                            "WWW-Authenticate",
                            """Digest realm="HTTPS Access",nonce="NONCE_EXTEND",algorithm=MD5,qop="auth""""
                        )
                }

                val action = request.getHeader("SoapAction") ?: ""
                if (action.contains("Hosts:1#GetSpecificHostEntry")) {
                    val respXml = """
                        <?xml version="1.0"?>
                        <s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/">
                        <s:Body>
                        <u:GetSpecificHostEntryResponse xmlns:u="urn:dslforum-org:service:Hosts:1">
                        <NewIPAddress>198.51.100.148</NewIPAddress>
                        <NewMACAddress>02:00:00:00:00:04</NewMACAddress>
                        <NewHostName>example-pc</NewHostName>
                        <NewInterfaceType>Ethernet</NewInterfaceType>
                        <NewActive>1</NewActive>
                        </u:GetSpecificHostEntryResponse>
                        </s:Body>
                        </s:Envelope>
                    """.trimIndent()
                    return MockResponse().setResponseCode(200).setHeader("Content-Type", "text/xml; charset=utf-8").setBody(respXml)
                }

                if (action.contains("X_AVM-DE_HostFilter:1#AddTicketTimeToHostEntryByIP")) {
                    val body = request.body.readUtf8()
                    assertTrue(body.contains("<NewIPv4Address>198.51.100.148</NewIPv4Address>"))
                    val respXml = """
                        <?xml version="1.0"?>
                        <s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/">
                        <s:Body>
                        <u:AddTicketTimeToHostEntryByIPResponse xmlns:u="urn:dslforum-org:service:X_AVM-DE_HostFilter:1">
                        <NewTimeUsed>100</NewTimeUsed>
                        <NewTimeMax>18000</NewTimeMax>
                        <NewTicketsInAdvance>2</NewTicketsInAdvance>
                        <NewTicketValid>45</NewTicketValid>
                        </u:AddTicketTimeToHostEntryByIPResponse>
                        </s:Body>
                        </s:Envelope>
                    """.trimIndent()
                    return MockResponse().setResponseCode(200).setHeader("Content-Type", "text/xml; charset=utf-8").setBody(respXml)
                }

                return MockResponse().setResponseCode(404)
            }
        }

        val client = FritzBoxTr064Client(
            host = server.hostName,
            port = server.port,
            username = "admin",
            password = "secret",
            httpClient = okhttp3.OkHttpClient(),
        )

        // Test extendTicketByIP
        val resIp = client.extendTicketByIP("198.51.100.148").get(5, TimeUnit.SECONDS)
        assertEquals(45, resIp.ticketValid)
        assertEquals(2, resIp.ticketsInAdvance)

        // Test extendTicketByMAC
        val (resMac, devHost) = client.extendTicketByMAC("02:00:00:00:00:04").get(5, TimeUnit.SECONDS)
        assertEquals(45, resMac.ticketValid)
        assertEquals(2, resMac.ticketsInAdvance)
        assertEquals("198.51.100.148", devHost.ipAddress)
        assertEquals("example-pc", devHost.hostName)
    }

    @Test
    fun `disallowWANAccessByMAC blocks and unblocks internet by MAC`() {
        var blockedValue = ""
        server.dispatcher = object : Dispatcher() {
            override fun dispatch(request: RecordedRequest): MockResponse {
                val auth = request.getHeader("Authorization")
                if (auth == null) {
                    return MockResponse()
                        .setResponseCode(401)
                        .setHeader(
                            "WWW-Authenticate",
                            """Digest realm="HTTPS Access",nonce="NONCE_WAN_MAC",algorithm=MD5,qop="auth""""
                        )
                }

                val action = request.getHeader("SoapAction") ?: ""
                if (action.contains("Hosts:1#GetSpecificHostEntry")) {
                    val respXml = """
                        <?xml version="1.0"?>
                        <s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/">
                        <s:Body>
                        <u:GetSpecificHostEntryResponse xmlns:u="urn:dslforum-org:service:Hosts:1">
                        <NewIPAddress>198.51.100.148</NewIPAddress>
                        <NewMACAddress>02:00:00:00:00:04</NewMACAddress>
                        <NewHostName>example-pc</NewHostName>
                        <NewInterfaceType>Ethernet</NewInterfaceType>
                        <NewActive>1</NewActive>
                        </u:GetSpecificHostEntryResponse>
                        </s:Body>
                        </s:Envelope>
                    """.trimIndent()
                    return MockResponse().setResponseCode(200).setHeader("Content-Type", "text/xml; charset=utf-8").setBody(respXml)
                }

                if (action.contains("X_AVM-DE_HostFilter:1#DisallowWANAccessByIP")) {
                    val body = request.body.readUtf8()
                    assertTrue(body.contains("<NewIPv4Address>198.51.100.148</NewIPv4Address>"))
                    blockedValue = if (body.contains("<NewDisallow>1</NewDisallow>")) "1" else "0"
                    val respXml = """
                        <?xml version="1.0"?>
                        <s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/">
                        <s:Body>
                        <u:DisallowWANAccessByIPResponse xmlns:u="urn:dslforum-org:service:X_AVM-DE_HostFilter:1">
                        </u:DisallowWANAccessByIPResponse>
                        </s:Body>
                        </s:Envelope>
                    """.trimIndent()
                    return MockResponse().setResponseCode(200).setHeader("Content-Type", "text/xml; charset=utf-8").setBody(respXml)
                }

                return MockResponse().setResponseCode(404)
            }
        }

        val client = FritzBoxTr064Client(
            host = server.hostName,
            port = server.port,
            username = "admin",
            password = "secret",
            httpClient = okhttp3.OkHttpClient(),
        )

        val host = client.disallowWANAccessByMAC("02:00:00:00:00:04", true).get(5, TimeUnit.SECONDS)
        assertEquals("198.51.100.148", host.ipAddress)
        assertEquals("1", blockedValue)

        client.disallowWANAccessByMAC("02:00:00:00:00:04", false).get(5, TimeUnit.SECONDS)
        assertEquals("0", blockedValue)
    }
}


