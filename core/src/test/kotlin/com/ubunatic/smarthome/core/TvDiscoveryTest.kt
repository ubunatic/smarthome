package com.ubunatic.smarthome.core

import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import org.junit.jupiter.api.AfterEach
import org.junit.jupiter.api.Assertions.assertEquals
import org.junit.jupiter.api.Assertions.assertNotNull
import org.junit.jupiter.api.Assertions.assertNull
import org.junit.jupiter.api.Assertions.assertTrue
import org.junit.jupiter.api.BeforeEach
import org.junit.jupiter.api.Test

class TvDiscoveryTest {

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
    fun `SsdpPacket parses mixed-case headers correctly`() {
        val raw = """
            HTTP/1.1 200 OK
            Location: http://198.51.100.100:1983/
            Server: Linux/3.10.19 UPnP/1.0 webOS TV
            USN: uuid:364e6ddb-6cec-d29c-4aba-7777d8481374::urn:lge-com:service:webos-second-screen:1
            ST: urn:lge-com:service:webos-second-screen:1
            DLNADeviceName.lge.com: Example TV%2055
        """.trimIndent()

        val headers = SsdpPacket.parseHeaders(raw)
        assertEquals("http://198.51.100.100:1983/", headers["location"])
        assertEquals("Linux/3.10.19 UPnP/1.0 webOS TV", headers["server"])
        assertEquals("urn:lge-com:service:webos-second-screen:1", headers["st"])
        assertEquals("Example TV%2055", headers["dlnadevicename.lge.com"])
        assertEquals("uuid:364e6ddb-6cec-d29c-4aba-7777d8481374::urn:lge-com:service:webos-second-screen:1", headers["usn"])
    }

    @Test
    fun `UpnpDeviceDescriptionParser parses valid webOS device description XML`() {
        val xml = """
            <?xml version="1.0"?>
            <root xmlns="urn:schemas-upnp-org:device-1-0">
                <specVersion>
                    <major>1</major>
                    <minor>0</minor>
                </specVersion>
                <device>
                    <deviceType>urn:schemas-upnp-org:device:MediaRenderer:1</deviceType>
                    <friendlyName>Example TV 55</friendlyName>
                    <manufacturer>LG Electronics.</manufacturer>
                    <modelName>LG Smart TV</modelName>
                    <modelNumber>OLED55C16LA</modelNumber>
                    <UDN>uuid:364e6ddb-6cec-d29c-4aba-7777d8481374</UDN>
                </device>
            </root>
        """.trimIndent()

        val desc = UpnpDeviceDescriptionParser.parse(xml)
        assertEquals("Example TV 55", desc.friendlyName)
        assertEquals("LG Smart TV", desc.modelName)
        assertEquals("OLED55C16LA", desc.modelNumber)
        assertEquals("LG Electronics.", desc.manufacturer)
        assertEquals("uuid:364e6ddb-6cec-d29c-4aba-7777d8481374", desc.udn)
    }

    @Test
    fun `UpnpDeviceDescriptionParser handles missing or partial elements gracefully`() {
        val xml = """
            <?xml version="1.0"?>
            <root xmlns="urn:schemas-upnp-org:device-1-0">
                <device>
                    <friendlyName>Simple TV</friendlyName>
                </device>
            </root>
        """.trimIndent()

        val desc = UpnpDeviceDescriptionParser.parse(xml)
        assertEquals("Simple TV", desc.friendlyName)
        assertNull(desc.modelName)
        assertNull(desc.modelNumber)
        assertNull(desc.manufacturer)
        assertNull(desc.udn)
    }
}
