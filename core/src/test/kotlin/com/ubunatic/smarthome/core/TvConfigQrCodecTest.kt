package com.ubunatic.smarthome.core

import org.junit.jupiter.api.Test
import kotlin.test.assertEquals
import kotlin.test.assertFailsWith
import kotlin.test.assertNull

class TvConfigQrCodecTest {

    private val settings = TvSettings(
        host = "192.0.2.120",
        mac = "02:00:00:00:00:02",
    )
    private val friendlyName = "Living Room TV"

    @Test
    fun `encodes and decodes compact slash format with name`() {
        val encoded = TvConfigQrCodec.encodeCompact(settings, friendlyName)
        assertEquals("tv1:192.0.2.120/02:00:00:00:00:02/Living Room TV", encoded)

        val (decodedSettings, decodedName) = TvConfigQrCodec.decode(encoded)
        assertEquals(settings, decodedSettings)
        assertEquals(friendlyName, decodedName)
    }

    @Test
    fun `encodes and decodes compact slash format without name`() {
        val encoded = TvConfigQrCodec.encodeCompact(settings)
        assertEquals("tv1:192.0.2.120/02:00:00:00:00:02", encoded)

        val (decodedSettings, decodedName) = TvConfigQrCodec.decode(encoded)
        assertEquals(settings, decodedSettings)
        assertNull(decodedName)
    }

    @Test
    fun `decodes dot delimited compact format`() {
        val dotPayload = "tv1:192.0.2.120.02:00:00:00:00:02.Living Room TV"
        val (decodedSettings, decodedName) = TvConfigQrCodec.decode(dotPayload)
        assertEquals(settings, decodedSettings)
        assertEquals(friendlyName, decodedName)

        val dotNoName = "tv1:192.0.2.120.02:00:00:00:00:02"
        val (decNoName, nameNoName) = TvConfigQrCodec.decode(dotNoName)
        assertEquals(settings, decNoName)
        assertNull(nameNoName)
    }

    @Test
    fun `decodes plus and semicolon delimited compact format`() {
        val plusPayload = "tv1:192.0.2.120+02:00:00:00:00:02+Living Room TV"
        val (decodedPlus, namePlus) = TvConfigQrCodec.decode(plusPayload)
        assertEquals(settings, decodedPlus)
        assertEquals(friendlyName, namePlus)

        val semiPayload = "tv1:192.0.2.120;02:00:00:00:00:02;Living Room TV"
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
        assertEquals("02:00:00:00:00:02", TvConfigQrCodec.canonicalMac("02:00:00:00:00:02"))
        assertEquals("02:00:00:00:00:02", TvConfigQrCodec.canonicalMac("02:00:00:00:00:02"))
        assertEquals("02:00:00:00:00:02", TvConfigQrCodec.canonicalMac("02:00:00:00:00:02"))
        assertEquals("00:11:22:33:44:55", TvConfigQrCodec.canonicalMac("001122334455"))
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
}
