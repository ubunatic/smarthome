package com.ubunatic.smarthome.core

import org.json.JSONObject
import org.junit.jupiter.api.Assertions.assertEquals
import org.junit.jupiter.api.Assertions.assertFalse
import org.junit.jupiter.api.Assertions.assertNull
import org.junit.jupiter.api.Assertions.assertTrue
import org.junit.jupiter.api.Test
import java.util.concurrent.TimeUnit

class WebOsTvClientTest {

    private val host = "198.51.100.50"

    @Test
    fun `pair sends a register request with no client-key on first pairing`() {
        val keyStore = InMemoryClientKeyStore()
        val factory = FakeTvSocketFactory()
        val client = WebOsTvClient(host, keyStore, factory)

        client.pair()
        val socket = factory.lastSocket

        // Client must connect to the documented plain-WS SSAP endpoint.
        assertEquals("ws://$host:3000/", socket.uri)

        socket.fireOpen()

        assertEquals(1, socket.sentMessages.size)
        val register = JSONObject(socket.sentMessages[0])
        assertEquals("register", register.getString("type"))
        val payload = register.getJSONObject("payload")
        assertFalse(payload.has("client-key"), "first pairing must not send a client-key")
        assertTrue(payload.has("manifest"), "register payload must include the app manifest")
        val manifestPermissions = payload.getJSONObject("manifest").getJSONArray("permissions")
        val permissions = (0 until manifestPermissions.length()).map { manifestPermissions.getString(it) }
        assertTrue("CONTROL_POWER" in permissions, "manifest must request power-control permission")
    }

    @Test
    fun `pair completes and persists the client-key once the TV approves pairing`() {
        val keyStore = InMemoryClientKeyStore()
        val factory = FakeTvSocketFactory()
        val client = WebOsTvClient(host, keyStore, factory)

        val future = client.pair()
        val socket = factory.lastSocket
        socket.fireOpen()

        // TV shows the on-screen prompt first (a "response" ack) before the user approves it.
        socket.fireMessage("""{"type":"response","id":"register_0","payload":{"pairingType":"PROMPT"}}""")
        assertFalse(future.isDone, "must keep waiting while the pairing prompt is pending")

        socket.fireMessage("""{"type":"registered","id":"register_0","payload":{"client-key":"abc123"}}""")

        val key = future.get(1, TimeUnit.SECONDS)
        assertEquals("abc123", key)
        assertEquals("abc123", keyStore.loadKey(host))
        assertTrue(socket.closed, "pair() should close the socket once the key is obtained")
    }

    @Test
    fun `turnOff sends the ssap system turnOff request after registration`() {
        val keyStore = InMemoryClientKeyStore()
        keyStore.saveKey(host, "stored-key")
        val factory = FakeTvSocketFactory()
        val client = WebOsTvClient(host, keyStore, factory)

        val future = client.turnOff()
        val socket = factory.lastSocket
        socket.fireOpen()
        socket.fireMessage("""{"type":"registered","id":"register_0","payload":{"client-key":"stored-key"}}""")

        assertEquals(2, socket.sentMessages.size, "expected register then turnOff request")
        val turnOffRequest = JSONObject(socket.sentMessages[1])
        assertEquals("request", turnOffRequest.getString("type"))
        assertEquals("ssap://system/turnOff", turnOffRequest.getString("uri"))
        assertTrue(turnOffRequest.has("id"))

        assertFalse(future.isDone, "must wait for the TV's response before completing")

        socket.fireMessage(
            """{"type":"response","id":"${turnOffRequest.getString("id")}","payload":{"returnValue":true}}"""
        )

        future.get(1, TimeUnit.SECONDS)
        assertTrue(future.isDone)
        assertFalse(future.isCompletedExceptionally)
        assertTrue(socket.closed)
    }

    @Test
    fun `reconnect with a stored key sends register with the client-key and skips the prompt wait`() {
        val keyStore = InMemoryClientKeyStore()
        keyStore.saveKey(host, "previously-paired-key")
        val factory = FakeTvSocketFactory()
        val client = WebOsTvClient(host, keyStore, factory)

        client.pair()
        val socket = factory.lastSocket
        socket.fireOpen()

        val register = JSONObject(socket.sentMessages[0])
        val payload = register.getJSONObject("payload")
        assertEquals(
            "previously-paired-key", payload.getString("client-key"),
            "reconnect must present the previously stored key so the TV can accept it silently"
        )

        // TV accepts the known key immediately — no intermediate prompt-ack message.
        socket.fireMessage("""{"type":"registered","id":"register_0","payload":{"client-key":"previously-paired-key"}}""")
    }

    @Test
    fun `turnOff fails the future when the TV returns an SSAP error`() {
        val keyStore = InMemoryClientKeyStore()
        keyStore.saveKey(host, "stored-key")
        val factory = FakeTvSocketFactory()
        val client = WebOsTvClient(host, keyStore, factory)

        val future = client.turnOff()
        val socket = factory.lastSocket
        socket.fireOpen()
        socket.fireMessage("""{"type":"error","id":"register_0","error":"401 insufficient permissions"}""")

        val ex = org.junit.jupiter.api.assertThrows<java.util.concurrent.ExecutionException> {
            future.get(1, TimeUnit.SECONDS)
        }
        assertTrue(ex.cause is WebOsTvException)
        assertTrue(ex.cause!!.message!!.contains("401"))
    }

    @Test
    fun `pairing failure does not persist a key`() {
        val keyStore = InMemoryClientKeyStore()
        val factory = FakeTvSocketFactory()
        val client = WebOsTvClient(host, keyStore, factory)

        val future = client.pair()
        val socket = factory.lastSocket
        socket.fireOpen()
        socket.fireClosed(1006, "connection reset")

        val ex = org.junit.jupiter.api.assertThrows<java.util.concurrent.ExecutionException> {
            future.get(1, TimeUnit.SECONDS)
        }
        assertTrue(ex.cause is WebOsTvException)
        assertNull(keyStore.loadKey(host))
    }
}
