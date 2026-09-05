package com.ubunatic.smarthome.core

import java.net.DatagramPacket
import java.net.DatagramSocket
import java.net.InetAddress
import java.util.concurrent.CompletableFuture

/**
 * Wake-on-LAN (WoL / WoWLAN) magic packet generator and UDP broadcaster.
 */
object WakeOnLan {

    const val DEFAULT_MAC = "00:11:22:33:44:55"
    const val DEFAULT_BROADCAST_ADDRESS = "255.255.255.255"
    const val DEFAULT_PORT = 9

    /**
     * Parses a MAC address string (e.g. "00:11:22:33:44:55" or "00-11-22-33-44-55")
     * into a 6-byte array.
     */
    fun parseMac(macStr: String): ByteArray {
        val parts = macStr.split(":", "-")
        require(parts.size == 6) { "MAC address must contain 6 hexadecimal octets: $macStr" }
        return ByteArray(6) { i ->
            val byteVal = parts[i].toIntOrNull(16)
                ?: throw IllegalArgumentException("Invalid hex octet in MAC address: ${parts[i]}")
            require(byteVal in 0..255) { "Octet out of byte range: ${parts[i]}" }
            byteVal.toByte()
        }
    }

    /**
     * Builds a 102-byte Wake-on-LAN magic packet:
     * 6 bytes of 0xFF followed by 16 repetitions of the target device's 6-byte MAC.
     */
    fun buildMagicPacket(macStr: String): ByteArray {
        val macBytes = parseMac(macStr)
        val packet = ByteArray(6 + 16 * 6)
        for (i in 0 until 6) {
            packet[i] = 0xFF.toByte()
        }
        for (i in 0 until 16) {
            System.arraycopy(macBytes, 0, packet, 6 + i * 6, 6)
        }
        return packet
    }

    /**
     * Sends a Wake-on-LAN magic packet asynchronously via UDP broadcast.
     */
    fun send(
        mac: String = DEFAULT_MAC,
        broadcastAddress: String = DEFAULT_BROADCAST_ADDRESS,
        port: Int = DEFAULT_PORT,
    ): CompletableFuture<Unit> = send(listOf(mac), broadcastAddress, port)

    /**
     * Sends Wake-on-LAN magic packets for multiple MAC addresses asynchronously via UDP broadcast.
     */
    fun send(
        macs: List<String>,
        broadcastAddress: String = DEFAULT_BROADCAST_ADDRESS,
        port: Int = DEFAULT_PORT,
    ): CompletableFuture<Unit> {
        val future = CompletableFuture<Unit>()
        Thread({
            try {
                val address = InetAddress.getByName(broadcastAddress)
                val validMacs = macs.filter { it.isNotBlank() }.distinct()
                if (validMacs.isEmpty()) {
                    future.complete(Unit)
                    return@Thread
                }
                DatagramSocket().use { socket ->
                    socket.broadcast = true
                    for (mac in validMacs) {
                        val bytes = buildMagicPacket(mac)
                        val packet = DatagramPacket(bytes, bytes.size, address, port)
                        socket.send(packet)
                    }
                }
                future.complete(Unit)
            } catch (t: Throwable) {
                future.completeExceptionally(t)
            }
        }, "WakeOnLanSender").start()
        return future
    }
}

