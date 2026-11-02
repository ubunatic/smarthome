package com.ubunatic.smarthome.core

import java.net.DatagramPacket
import java.net.DatagramSocket
import java.net.InetAddress
import java.util.concurrent.CompletableFuture

/**
 * Wake-on-LAN (WoL / WoWLAN) magic packet generator and UDP broadcaster.
 */
object WakeOnLan {

    /** Shown when no MAC address is known. Discover the TV (or enter its MAC) first. */
    const val NO_MAC_HINT =
        "No TV MAC configured: run TV discovery with the TV on, or set the MAC in TV settings"

    const val DEFAULT_BROADCAST_ADDRESS = "255.255.255.255"
    const val DEFAULT_PORT = 9
    val DEFAULT_PORTS = listOf(9, 7)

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
     * Returns the distinct, non-blank MAC addresses in [macs] in their given order.
     * Throws [IllegalStateException] with [NO_MAC_HINT] when none are given, so nothing is sent.
     */
    fun wakeTargets(macs: List<String?>): List<String> {
        val targets = macs.mapNotNull { it?.trim()?.ifBlank { null } }.distinct()
        check(targets.isNotEmpty()) { NO_MAC_HINT }
        return targets
    }

    /**
     * Sends a Wake-on-LAN magic packet asynchronously via UDP broadcast.
     */
    fun send(
        mac: String,
        broadcastAddress: String = DEFAULT_BROADCAST_ADDRESS,
        port: Int = DEFAULT_PORT,
    ): CompletableFuture<Unit> = send(listOf(mac), broadcastAddress, port)

    /**
     * Sends Wake-on-LAN magic packets for multiple MAC addresses asynchronously via UDP broadcast across ports 9 and 7.
     * Completes exceptionally with [NO_MAC_HINT] when no MAC address is given.
     */
    fun send(
        macs: List<String>,
        broadcastAddress: String = DEFAULT_BROADCAST_ADDRESS,
        port: Int = DEFAULT_PORT,
        ports: List<Int> = if (port == DEFAULT_PORT) DEFAULT_PORTS else listOf(port),
    ): CompletableFuture<Unit> {
        val future = CompletableFuture<Unit>()
        Thread({
            try {
                val validMacs = wakeTargets(macs)

                val packets = validMacs.map { buildMagicPacket(it) }

                // Gather target broadcast addresses: specified broadcast address + all active interface broadcast addresses
                val targetAddresses = mutableSetOf<InetAddress>()
                try {
                    targetAddresses.add(InetAddress.getByName(broadcastAddress))
                } catch (_: Exception) {}

                try {
                    val interfaces = java.net.NetworkInterface.getNetworkInterfaces()
                    if (interfaces != null) {
                        for (ni in interfaces.asSequence()) {
                            if (!ni.isUp || ni.isLoopback) continue
                            for (ifAddr in ni.interfaceAddresses) {
                                val broadcast = ifAddr.broadcast
                                if (broadcast != null) {
                                    targetAddresses.add(broadcast)
                                }
                            }
                        }
                    }
                } catch (_: Exception) {}

                if (targetAddresses.isEmpty()) {
                    targetAddresses.add(InetAddress.getByName(DEFAULT_BROADCAST_ADDRESS))
                }

                DatagramSocket().use { socket ->
                    socket.broadcast = true
                    for (addr in targetAddresses) {
                        for (targetPort in ports) {
                            for (bytes in packets) {
                                try {
                                    val packet = DatagramPacket(bytes, bytes.size, addr, targetPort)
                                    socket.send(packet)
                                } catch (_: Exception) {}
                            }
                        }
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

