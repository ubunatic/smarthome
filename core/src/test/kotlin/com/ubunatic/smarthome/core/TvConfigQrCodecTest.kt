package com.ubunatic.smarthome.core

import org.junit.jupiter.api.Test
import kotlin.test.assertEquals
import kotlin.test.assertFailsWith
import kotlin.test.assertNull

class TvConfigQrCodecTest {

    private val settings = TvSettings(
        host = "192.0.2.120",
        mac = "02:00:00:00:00:01",
    )
    private val friendlyName = "Living Room TV"

    @Test
    fun `encodes and decodes compact slash format with name`() {
        val encoded = TvConfigQrCodec.encodeCompact(settings, friendlyName)
        assertEquals("tv1:192.0.2.120/020000000001/Living Room TV", encoded)

        val (decodedSettings, decodedName) = TvConfigQrCodec.decode(encoded)
        assertEquals(settings, decodedSettings)
        assertEquals(friendlyName, decodedName)
    }

    @Test
    fun `encodes and decodes compact slash format without name`() {
        val encoded = TvConfigQrCodec.encodeCompact(settings)
        assertEquals("tv1:192.0.2.120/020000000001", encoded)

        val (decodedSettings, decodedName) = TvConfigQrCodec.decode(encoded)
        assertEquals(settings, decodedSettings)
        assertNull(decodedName)
    }

    @Test
    fun `decodes dot delimited compact format`() {
        val dotPayload = "tv1:192.0.2.120.020000000001.Living Room TV"
        val (decodedSettings, decodedName) = TvConfigQrCodec.decode(dotPayload)
        assertEquals(settings, decodedSettings)
        assertEquals(friendlyName, decodedName)

        val dotNoName = "tv1:192.0.2.120.020000000001"
        val (decNoName, nameNoName) = TvConfigQrCodec.decode(dotNoName)
        assertEquals(settings, decNoName)
        assertNull(nameNoName)
    }

    @Test
    fun `decodes plus and semicolon delimited compact format`() {
        val plusPayload = "tv1:192.0.2.120+020000000001+Living Room TV"
        val (decodedPlus, namePlus) = TvConfigQrCodec.decode(plusPayload)
        assertEquals(settings, decodedPlus)
        assertEquals(friendlyName, namePlus)

        val semiPayload = "tv1:192.0.2.120;020000000001;Living Room TV"
        val (decodedSemi, nameSemi) = TvConfigQrCodec.decode(semiPayload)
        assertEquals(settings, decodedSemi)
        assertEquals(friendlyName, nameSemi)
    }

    @Test
    fun `encodes and decodes deep link URI`() {
        val uri = TvConfigQrCodec.encodeUri(settings, friendlyName)
        val (decodedSettings, decodedName) = TvConfigQrCodec.decode(uri)
        assertEquals(settings, decodedSettings)
        assertEquals(friendlyName, decodedName)
    }

    @Test
    fun `encodes and decodes JSON envelope`() {
        val json = TvConfigQrCodec.encodeJson(settings, friendlyName)
        val (decodedSettings, decodedName) = TvConfigQrCodec.decode(json)
        assertEquals(settings, decodedSettings)
        assertEquals(friendlyName, decodedName)
    }

    @Test
    fun `canonicalMac formats various MAC notations`() {
        assertEquals("02:00:00:00:00:01", TvConfigQrCodec.canonicalMac("02:00:00:00:00:01"))
        assertEquals("02:00:00:00:00:01", TvConfigQrCodec.canonicalMac("02-00-00-00-00-01"))
        assertEquals("02:00:00:00:00:01", TvConfigQrCodec.canonicalMac("020000000001"))
        assertEquals("00:11:22:33:44:55", TvConfigQrCodec.canonicalMac("001122334455"))
    }

    @Test
    fun `encodes and decodes hostnames properly across all formats`() {
        val hostnames = listOf("tv.local", "LGwebOSTV.local", "example-tv.fritz.box")
        for (host in hostnames) {
            val customSettings = TvSettings(host = host, mac = "02:00:00:00:00:01")
            
            // Compact slash
            val compact = TvConfigQrCodec.encodeCompact(customSettings, friendlyName)
            val (decCompact, nameCompact) = TvConfigQrCodec.decode(compact)
            assertEquals(customSettings, decCompact)
            assertEquals(friendlyName, nameCompact)

            // URI
            val uri = TvConfigQrCodec.encodeUri(customSettings, friendlyName)
            val (decUri, nameUri) = TvConfigQrCodec.decode(uri)
            assertEquals(customSettings, decUri)
            assertEquals(friendlyName, nameUri)

            // JSON
            val json = TvConfigQrCodec.encodeJson(customSettings, friendlyName)
            val (decJson, nameJson) = TvConfigQrCodec.decode(json)
            assertEquals(customSettings, decJson)
            assertEquals(friendlyName, nameJson)
        }
    }

    @Test
    fun `store overwrite replaces placeholder MAC with decoded QR settings`() {
        // Mock in-memory TvSettingsStore
        var stored = TvSettings(host = "old-ip", mac = "12345")
        val mockStore = object : TvSettingsStore {
            override fun loadSettings() = stored
            override fun saveSettings(settings: TvSettings) {
                stored = settings
            }
        }

        val qrPayload = "tv1:tv.local/020000000001/Living Room TV"
        val (decodedSettings, _) = TvConfigQrCodec.decode(qrPayload)
        mockStore.saveSettings(decodedSettings)

        assertEquals("tv.local", mockStore.loadSettings().host)
        assertEquals("02:00:00:00:00:01", mockStore.loadSettings().mac)
    }

    @Test
    fun `rejects empty and malformed payloads`() {
        assertFailsWith<IllegalArgumentException> {
            TvConfigQrCodec.decode("")
        }
        assertFailsWith<IllegalArgumentException> {
            TvConfigQrCodec.decode("tv1:")
        }
        assertFailsWith<IllegalArgumentException> {
            TvConfigQrCodec.decode("invalid payload")
        }
    }

    @Test
    fun `uri and json share carry both discovered MACs`() {
        val settings = TvSettings(
            host = "192.0.2.120",
            mac = "02:00:00:00:00:01",
            wifiMac = "02:00:00:00:00:02",
            wiredMac = "02:00:00:00:00:03",
        )

        val (fromUri, _) = TvConfigQrCodec.decode(TvConfigQrCodec.encodeUri(settings))
        assertEquals("02:00:00:00:00:02", fromUri.wifiMac)
        assertEquals("02:00:00:00:00:03", fromUri.wiredMac)

        val (fromJson, _) = TvConfigQrCodec.decode(TvConfigQrCodec.encodeJson(settings))
        assertEquals("02:00:00:00:00:02", fromJson.wifiMac)
        assertEquals("02:00:00:00:00:03", fromJson.wiredMac)
    }

    @Test
    fun `payload without any MAC decodes to a blank MAC, not a built-in one`() {
        val (settings, _) = TvConfigQrCodec.decode("""{"type":"smarthome_tv_config","version":1,"host":"192.0.2.120"}""")
        assertEquals("", settings.mac)
        assertNull(settings.wifiMac)
        assertNull(settings.wiredMac)
    }
}

