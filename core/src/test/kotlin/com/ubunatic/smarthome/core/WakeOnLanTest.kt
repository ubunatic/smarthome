package com.ubunatic.smarthome.core

import org.junit.jupiter.api.Assertions.assertEquals
import org.junit.jupiter.api.Assertions.assertThrows
import org.junit.jupiter.api.Test

class WakeOnLanTest {

    @Test
    fun `parses colon-separated and hyphen-separated MAC addresses`() {
        val colon = WakeOnLan.parseMac("00:11:22:33:44:55")
        val hyphen = WakeOnLan.parseMac("00-11-22-33-44-55")

        val expected = byteArrayOf(
            0x00.toByte(), 0x11.toByte(), 0x22.toByte(),
            0x33.toByte(), 0x44.toByte(), 0x55.toByte()
        )

        assertEquals(expected.toList(), colon.toList())
        assertEquals(expected.toList(), hyphen.toList())
    }

    @Test
    fun `rejects invalid MAC format`() {
        assertThrows(IllegalArgumentException::class.java) {
            WakeOnLan.parseMac("invalid-mac")
        }
        assertThrows(IllegalArgumentException::class.java) {
            WakeOnLan.parseMac("00:11:22:33:44") // only 5 octets
        }
        assertThrows(IllegalArgumentException::class.java) {
            WakeOnLan.parseMac("00:11:22:33:44:55:aa") // 7 octets
        }
        assertThrows(IllegalArgumentException::class.java) {
            WakeOnLan.parseMac("00:11:22:33:44:zz") // non-hex
        }
    }

    @Test
    fun `builds valid 102-byte Wake-on-LAN magic packet`() {
        val mac = "00:11:22:33:44:55"
        val packet = WakeOnLan.buildMagicPacket(mac)

        assertEquals(102, packet.size)

        // First 6 bytes must be 0xFF
        for (i in 0 until 6) {
            assertEquals(0xFF.toByte(), packet[i], "Header byte $i must be 0xFF")
        }

        val expectedMac = byteArrayOf(
            0x00.toByte(), 0x11.toByte(), 0x22.toByte(),
            0x33.toByte(), 0x44.toByte(), 0x55.toByte()
        )

        // 16 repetitions of the MAC
        for (rep in 0 until 16) {
            val offset = 6 + rep * 6
            for (b in 0 until 6) {
                assertEquals(
                    expectedMac[b],
                    packet[offset + b],
                    "Mismatch in repetition $rep, byte $b"
                )
            }
        }
    }

    @Test
    fun `default ports are 9 and 7`() {
        assertEquals(listOf(9, 7), WakeOnLan.DEFAULT_PORTS)
    }

    @Test
    fun `wakeTargets keeps distinct non-blank MACs in order`() {
        val targets = WakeOnLan.wakeTargets(
            listOf(null, " ", "02:00:00:00:00:01", "02:00:00:00:00:02", "02:00:00:00:00:01"),
        )
        assertEquals(listOf("02:00:00:00:00:01", "02:00:00:00:00:02"), targets)
    }

    @Test
    fun `wakeTargets without any MAC fails with the discovery hint`() {
        val error = assertThrows(IllegalStateException::class.java) {
            WakeOnLan.wakeTargets(listOf(null, ""))
        }
        assertEquals(WakeOnLan.NO_MAC_HINT, error.message)
    }

    @Test
    fun `send with empty MACs fails and sends nothing`() {
        val future = WakeOnLan.send(emptyList())
        val error = assertThrows(java.util.concurrent.ExecutionException::class.java) { future.get() }
        assertEquals(WakeOnLan.NO_MAC_HINT, error.cause?.message)
    }

    @Test
    fun `send with a placeholder MAC completes normally`() {
        val future = WakeOnLan.send(listOf("02:00:00:00:00:01", "02:00:00:00:00:02"))
        future.get()
    }
}

