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
        assertTrue("CONTROL_AUDIO" in permissions, "manifest must request audio-control permission")
        assertTrue("CONTROL_VOLUME" in permissions, "manifest must request volume-control permission")
        assertTrue("READ_VOLUME_STATUS" in permissions, "manifest must request read-volume-status permission")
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
    fun `play sends the ssap media controls play request after registration`() {
        val keyStore = InMemoryClientKeyStore()
        keyStore.saveKey(host, "stored-key")
        val factory = FakeTvSocketFactory()
        val client = WebOsTvClient(host, keyStore, factory)

        val future = client.play()
        val socket = factory.lastSocket
        socket.fireOpen()
        socket.fireMessage("""{"type":"registered","id":"register_0","payload":{"client-key":"stored-key"}}""")

        assertEquals(2, socket.sentMessages.size)
        val playRequest = JSONObject(socket.sentMessages[1])
        assertEquals("request", playRequest.getString("type"))
        assertEquals("ssap://media.controls/play", playRequest.getString("uri"))

        socket.fireMessage(
            """{"type":"response","id":"${playRequest.getString("id")}","payload":{"returnValue":true}}"""
        )

        future.get(1, TimeUnit.SECONDS)
        assertTrue(future.isDone)
        assertFalse(future.isCompletedExceptionally)
        assertTrue(socket.closed)
    }

    @Test
    fun `pause sends the ssap media controls pause request after registration`() {
        val keyStore = InMemoryClientKeyStore()
        keyStore.saveKey(host, "stored-key")
        val factory = FakeTvSocketFactory()
        val client = WebOsTvClient(host, keyStore, factory)

        val future = client.pause()
        val socket = factory.lastSocket
        socket.fireOpen()
        socket.fireMessage("""{"type":"registered","id":"register_0","payload":{"client-key":"stored-key"}}""")

        assertEquals(2, socket.sentMessages.size)
        val pauseRequest = JSONObject(socket.sentMessages[1])
        assertEquals("request", pauseRequest.getString("type"))
        assertEquals("ssap://media.controls/pause", pauseRequest.getString("uri"))

        socket.fireMessage(
            """{"type":"response","id":"${pauseRequest.getString("id")}","payload":{"returnValue":true}}"""
        )

        future.get(1, TimeUnit.SECONDS)
        assertTrue(future.isDone)
        assertFalse(future.isCompletedExceptionally)
        assertTrue(socket.closed)
    }

    @Test
    fun `volumeUp sends the ssap audio volumeUp request after registration`() {
        val keyStore = InMemoryClientKeyStore()
        keyStore.saveKey(host, "stored-key")
        val factory = FakeTvSocketFactory()
        val client = WebOsTvClient(host, keyStore, factory)

        val future = client.volumeUp()
        val socket = factory.lastSocket
        socket.fireOpen()
        socket.fireMessage("""{"type":"registered","id":"register_0","payload":{"client-key":"stored-key"}}""")

        assertEquals(2, socket.sentMessages.size)
        val volumeUpRequest = JSONObject(socket.sentMessages[1])
        assertEquals("request", volumeUpRequest.getString("type"))
        assertEquals("ssap://audio/volumeUp", volumeUpRequest.getString("uri"))

        socket.fireMessage(
            """{"type":"response","id":"${volumeUpRequest.getString("id")}","payload":{"returnValue":true}}"""
        )

        future.get(1, TimeUnit.SECONDS)
        assertTrue(future.isDone)
        assertFalse(future.isCompletedExceptionally)
        assertTrue(socket.closed)
    }

    @Test
    fun `volumeDown sends the ssap audio volumeDown request after registration`() {
        val keyStore = InMemoryClientKeyStore()
        keyStore.saveKey(host, "stored-key")
        val factory = FakeTvSocketFactory()
        val client = WebOsTvClient(host, keyStore, factory)

        val future = client.volumeDown()
        val socket = factory.lastSocket
        socket.fireOpen()
        socket.fireMessage("""{"type":"registered","id":"register_0","payload":{"client-key":"stored-key"}}""")

        assertEquals(2, socket.sentMessages.size)
        val volumeDownRequest = JSONObject(socket.sentMessages[1])
        assertEquals("request", volumeDownRequest.getString("type"))
        assertEquals("ssap://audio/volumeDown", volumeDownRequest.getString("uri"))

        socket.fireMessage(
            """{"type":"response","id":"${volumeDownRequest.getString("id")}","payload":{"returnValue":true}}"""
        )

        future.get(1, TimeUnit.SECONDS)
        assertTrue(future.isDone)
        assertFalse(future.isCompletedExceptionally)
        assertTrue(socket.closed)
    }

    @Test
    fun `getVolume sends the ssap audio getVolume request and parses volume and mute state from nested volumeStatus`() {
        val keyStore = InMemoryClientKeyStore()
        keyStore.saveKey(host, "stored-key")
        val factory = FakeTvSocketFactory()
        val client = WebOsTvClient(host, keyStore, factory)

        val future = client.getVolume()
        val socket = factory.lastSocket
        socket.fireOpen()
        socket.fireMessage("""{"type":"registered","id":"register_0","payload":{"client-key":"stored-key"}}""")

        assertEquals(2, socket.sentMessages.size)
        val request = JSONObject(socket.sentMessages[1])
        assertEquals("request", request.getString("type"))
        assertEquals("ssap://audio/getVolume", request.getString("uri"))

        socket.fireMessage(
            """{"type":"response","id":"${request.getString("id")}","payload":{"returnValue":true,"scenario":"mastervolume_tv_speaker","volumeStatus":{"activeStatus":true,"adjustVolume":true,"maxVolume":100,"mute":false,"soundOutput":"tv_speaker","volume":35}}}"""
        )

        val status = future.get(1, TimeUnit.SECONDS)
        assertTrue(future.isDone)
        assertEquals(35, status.volume)
        assertFalse(status.muted)
        assertTrue(socket.closed)
    }

    @Test
    fun `getVolume falls back to top-level volume and muted fields`() {
        val keyStore = InMemoryClientKeyStore()
        keyStore.saveKey(host, "stored-key")
        val factory = FakeTvSocketFactory()
        val client = WebOsTvClient(host, keyStore, factory)

        val future = client.getVolume()
        val socket = factory.lastSocket
        socket.fireOpen()
        socket.fireMessage("""{"type":"registered","id":"register_0","payload":{"client-key":"stored-key"}}""")

        assertEquals(2, socket.sentMessages.size)
        val request = JSONObject(socket.sentMessages[1])

        socket.fireMessage(
            """{"type":"response","id":"${request.getString("id")}","payload":{"returnValue":true,"volume":18,"muted":true}}"""
        )

        val status = future.get(1, TimeUnit.SECONDS)
        assertTrue(future.isDone)
        assertEquals(18, status.volume)
        assertTrue(status.muted)
        assertTrue(socket.closed)
    }

    @Test
    fun `setVolume sends the ssap audio setVolume request with volume integer payload`() {
        val keyStore = InMemoryClientKeyStore()
        keyStore.saveKey(host, "stored-key")
        val factory = FakeTvSocketFactory()
        val client = WebOsTvClient(host, keyStore, factory)

        val future = client.setVolume(20)
        val socket = factory.lastSocket
        socket.fireOpen()
        socket.fireMessage("""{"type":"registered","id":"register_0","payload":{"client-key":"stored-key"}}""")

        assertEquals(2, socket.sentMessages.size)
        val request = JSONObject(socket.sentMessages[1])
        assertEquals("request", request.getString("type"))
        assertEquals("ssap://audio/setVolume", request.getString("uri"))
        assertEquals(20, request.getJSONObject("payload").getInt("volume"))

        socket.fireMessage(
            """{"type":"response","id":"${request.getString("id")}","payload":{"returnValue":true}}"""
        )

        future.get(1, TimeUnit.SECONDS)
        assertTrue(future.isDone)
        assertFalse(future.isCompletedExceptionally)
        assertTrue(socket.closed)
    }

    @Test
    fun `setMute sends the ssap audio setMute request with mute boolean payload`() {
        val keyStore = InMemoryClientKeyStore()
        keyStore.saveKey(host, "stored-key")
        val factory = FakeTvSocketFactory()
        val client = WebOsTvClient(host, keyStore, factory)

        val future = client.setMute(true)
        val socket = factory.lastSocket
        socket.fireOpen()
        socket.fireMessage("""{"type":"registered","id":"register_0","payload":{"client-key":"stored-key"}}""")

        assertEquals(2, socket.sentMessages.size)
        val muteRequest = JSONObject(socket.sentMessages[1])
        assertEquals("request", muteRequest.getString("type"))
        assertEquals("ssap://audio/setMute", muteRequest.getString("uri"))
        assertTrue(muteRequest.getJSONObject("payload").getBoolean("mute"))

        socket.fireMessage(
            """{"type":"response","id":"${muteRequest.getString("id")}","payload":{"returnValue":true}}"""
        )

        future.get(1, TimeUnit.SECONDS)
        assertTrue(future.isDone)
        assertFalse(future.isCompletedExceptionally)
        assertTrue(socket.closed)
    }

    @Test
    fun `launchApp sends the ssap system launcher launch request with appId payload`() {
        val keyStore = InMemoryClientKeyStore()
        keyStore.saveKey(host, "stored-key")
        val factory = FakeTvSocketFactory()
        val client = WebOsTvClient(host, keyStore, factory)

        val future = client.launchApp("test.app.id")
        val socket = factory.lastSocket
        socket.fireOpen()
        socket.fireMessage("""{"type":"registered","id":"register_0","payload":{"client-key":"stored-key"}}""")

        assertEquals(2, socket.sentMessages.size)
        val launchRequest = JSONObject(socket.sentMessages[1])
        assertEquals("request", launchRequest.getString("type"))
        assertEquals("ssap://system.launcher/launch", launchRequest.getString("uri"))
        assertEquals("test.app.id", launchRequest.getJSONObject("payload").getString("id"))

        socket.fireMessage(
            """{"type":"response","id":"${launchRequest.getString("id")}","payload":{"returnValue":true}}"""
        )

        future.get(1, TimeUnit.SECONDS)
        assertTrue(future.isDone)
        assertFalse(future.isCompletedExceptionally)
        assertTrue(socket.closed)
    }

    @Test
    fun `launchTagesschau launches tagesschau app`() {
        val keyStore = InMemoryClientKeyStore()
        keyStore.saveKey(host, "stored-key")
        val factory = FakeTvSocketFactory()
        val client = WebOsTvClient(host, keyStore, factory)

        val future = client.launchTagesschau()
        val socket = factory.lastSocket
        socket.fireOpen()
        socket.fireMessage("""{"type":"registered","id":"register_0","payload":{"client-key":"stored-key"}}""")

        val launchRequest = JSONObject(socket.sentMessages[1])
        assertEquals("tagesschau", launchRequest.getJSONObject("payload").getString("id"))

        socket.fireMessage(
            """{"type":"response","id":"${launchRequest.getString("id")}","payload":{"returnValue":true}}"""
        )

        future.get(1, TimeUnit.SECONDS)
        assertTrue(future.isDone)
    }

    @Test
    fun `launchArd launches ard mediathek app`() {
        val keyStore = InMemoryClientKeyStore()
        keyStore.saveKey(host, "stored-key")
        val factory = FakeTvSocketFactory()
        val client = WebOsTvClient(host, keyStore, factory)

        val future = client.launchArd()
        val socket = factory.lastSocket
        socket.fireOpen()
        socket.fireMessage("""{"type":"registered","id":"register_0","payload":{"client-key":"stored-key"}}""")

        val launchRequest = JSONObject(socket.sentMessages[1])
        assertEquals("ard.mediathek", launchRequest.getJSONObject("payload").getString("id"))

        socket.fireMessage(
            """{"type":"response","id":"${launchRequest.getString("id")}","payload":{"returnValue":true}}"""
        )

        future.get(1, TimeUnit.SECONDS)
        assertTrue(future.isDone)
    }


    @Test
    fun `listLaunchPoints sends the applicationManager listLaunchPoints request and parses the response`() {
        val keyStore = InMemoryClientKeyStore()
        keyStore.saveKey(host, "stored-key")
        val factory = FakeTvSocketFactory()
        val client = WebOsTvClient(host, keyStore, factory)

        val future = client.listLaunchPoints()
        val socket = factory.lastSocket
        socket.fireOpen()
        socket.fireMessage("""{"type":"registered","id":"register_0","payload":{"client-key":"stored-key"}}""")

        assertEquals(2, socket.sentMessages.size)
        val request = JSONObject(socket.sentMessages[1])
        assertEquals("request", request.getString("type"))
        assertEquals("ssap://com.webos.applicationManager/listLaunchPoints", request.getString("uri"))

        socket.fireMessage(
            """{"type":"response","id":"${request.getString("id")}","payload":{"launchPoints":[
                {"id":"ard.mediathek","title":"ARD Mediathek","icon":"http://tv/icon.png"},
                {"id":"netflix","title":"Netflix"}
            ]}}"""
        )

        val points = future.get(1, TimeUnit.SECONDS)
        assertTrue(future.isDone)
        assertFalse(future.isCompletedExceptionally)
        assertTrue(socket.closed)
        assertEquals(2, points.size)
        assertEquals(LaunchPoint("ard.mediathek", "ARD Mediathek", "http://tv/icon.png"), points[0])
        assertEquals(LaunchPoint("netflix", "Netflix", null), points[1])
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

    @Test
    fun `falls back to the secure wss port when plaintext port 3000 refuses the connection`() {
        // Newer webOS firmware closes plaintext port 3000 entirely and only accepts the
        // TLS port 3001 — see ticket 002 §2. A connection-level failure on the first
        // socket (closed before it ever opened) must trigger a retry against wss://:3001/,
        // not a hard failure.
        val keyStore = InMemoryClientKeyStore()
        val factory = FakeTvSocketFactory()
        val client = WebOsTvClient(host, keyStore, factory)

        val future = client.pair()
        val firstSocket = factory.lastSocket
        assertEquals("ws://$host:3000/", firstSocket.uri)

        // Connection refused: closed without ever opening.
        firstSocket.fireClosed(1006, "connection refused")

        assertEquals(2, factory.created.size, "must retry against a second socket")
        val secondSocket = factory.lastSocket
        assertEquals("wss://$host:3001/", secondSocket.uri)
        assertFalse(future.isDone, "must still be waiting on the fallback attempt")

        secondSocket.fireOpen()
        secondSocket.fireMessage("""{"type":"registered","id":"register_0","payload":{"client-key":"abc123"}}""")

        val key = future.get(1, TimeUnit.SECONDS)
        assertEquals("abc123", key)
        assertEquals("abc123", keyStore.loadKey(host))
    }

    @Test
    fun `falls back to the secure wss port on a transport-level connect failure`() {
        // Same fallback, but triggered via onFailure (e.g. a refused-connection exception)
        // rather than onClosed, to cover both real-world failure shapes.
        val keyStore = InMemoryClientKeyStore()
        val factory = FakeTvSocketFactory()
        val client = WebOsTvClient(host, keyStore, factory)

        val future = client.turnOff()
        val firstSocket = factory.lastSocket
        firstSocket.fireFailure(java.net.ConnectException("Connection refused"))

        assertEquals(2, factory.created.size)
        val secondSocket = factory.lastSocket
        assertEquals("wss://$host:3001/", secondSocket.uri)

        secondSocket.fireOpen()
        secondSocket.fireMessage("""{"type":"registered","id":"register_0","payload":{"client-key":"xyz789"}}""")
        val turnOffRequest = JSONObject(secondSocket.sentMessages[1])
        secondSocket.fireMessage(
            """{"type":"response","id":"${turnOffRequest.getString("id")}","payload":{"returnValue":true}}"""
        )

        future.get(1, TimeUnit.SECONDS)
        assertTrue(future.isDone)
        assertFalse(future.isCompletedExceptionally)
    }

    @Test
    fun `does not retry a connection failure that happens after the socket already opened`() {
        // Only a failure to connect at all should trigger the port fallback. A failure
        // after the socket opened (e.g. the TV drops mid-handshake) is a real error and
        // must surface as one, not silently retry against the other port.
        val keyStore = InMemoryClientKeyStore()
        val factory = FakeTvSocketFactory()
        val client = WebOsTvClient(host, keyStore, factory)

        val future = client.pair()
        val socket = factory.lastSocket
        socket.fireOpen()
        socket.fireClosed(1006, "connection reset")

        assertEquals(1, factory.created.size, "must not retry once the socket had already opened")
        org.junit.jupiter.api.assertThrows<java.util.concurrent.ExecutionException> {
            future.get(1, TimeUnit.SECONDS)
        }
    }

    @Test
    fun `getConnectionInfo and resolveMacAddresses parses wifi and wired MAC`() {
        val keyStore = InMemoryClientKeyStore()
        keyStore.saveKey(host, "stored-key")
        val factory = FakeTvSocketFactory()
        val client = WebOsTvClient(host, keyStore, factory)

        val future = client.resolveMacAddresses()
        val socket = factory.lastSocket
        socket.fireOpen()
        socket.fireMessage("""{"type":"registered","id":"register_0","payload":{"client-key":"stored-key"}}""")

        val request = JSONObject(socket.sentMessages[1])
        assertEquals("request", request.getString("type"))
        assertEquals("ssap://com.webos.service.connectionmanager/getinfo", request.getString("uri"))

        socket.fireMessage(
            """{"type":"response","id":"${request.getString("id")}","payload":{
                "returnValue":true,
                "wifiInfo":{"macAddress":"02:00:00:00:00:02"},
                "wiredInfo":{"macAddress":"02:00:00:00:00:03"}
            }}"""
        )

        val macs = future.get(1, TimeUnit.SECONDS)
        assertEquals("02:00:00:00:00:02", macs.first)
        assertEquals("02:00:00:00:00:03", macs.second)
    }

    @Test
    fun `getSystemInfo parses system model and features`() {
        val keyStore = InMemoryClientKeyStore()
        keyStore.saveKey(host, "stored-key")
        val factory = FakeTvSocketFactory()
        val client = WebOsTvClient(host, keyStore, factory)

        val future = client.getSystemInfo()
        val socket = factory.lastSocket
        socket.fireOpen()
        socket.fireMessage("""{"type":"registered","id":"register_0","payload":{"client-key":"stored-key"}}""")

        val request = JSONObject(socket.sentMessages[1])
        assertEquals("request", request.getString("type"))
        assertEquals("ssap://system/getSystemInfo", request.getString("uri"))

        socket.fireMessage(
            """{"type":"response","id":"${request.getString("id")}","payload":{
                "returnValue":true,
                "modelName":"OLED55C16LA"
            }}"""
        )

        val payload = future.get(1, TimeUnit.SECONDS)
        assertEquals("OLED55C16LA", payload.getString("modelName"))
    }

    @Test
    fun `getCurrentChannel parses channel number, name, and program name`() {
        val keyStore = InMemoryClientKeyStore()
        keyStore.saveKey(host, "stored-key")
        val factory = FakeTvSocketFactory()
        val client = WebOsTvClient(host, keyStore, factory)

        val future = client.getCurrentChannel()
        val socket = factory.lastSocket
        socket.fireOpen()
        socket.fireMessage("""{"type":"registered","id":"register_0","payload":{"client-key":"stored-key"}}""")

        val request = JSONObject(socket.sentMessages[1])
        assertEquals("ssap://tv/getCurrentChannel", request.getString("uri"))

        socket.fireMessage(
            """{"type":"response","id":"${request.getString("id")}","payload":{
                "returnValue":true,
                "channelId":"ch1",
                "channelNumber":"1",
                "channelName":"Das Erste HD",
                "programName":"Tagesschau"
            }}"""
        )

        val info = future.get(1, TimeUnit.SECONDS)
        assertEquals("1", info.channelNumber)
        assertEquals("Das Erste HD", info.channelName)
        assertEquals("Tagesschau", info.programName)
        assertEquals("ch1", info.channelId)
    }

    @Test
    fun `getForegroundApp parses foreground appId and windowId`() {
        val keyStore = InMemoryClientKeyStore()
        keyStore.saveKey(host, "stored-key")
        val factory = FakeTvSocketFactory()
        val client = WebOsTvClient(host, keyStore, factory)

        val future = client.getForegroundApp()
        val socket = factory.lastSocket
        socket.fireOpen()
        socket.fireMessage("""{"type":"registered","id":"register_0","payload":{"client-key":"stored-key"}}""")

        val request = JSONObject(socket.sentMessages[1])
        assertEquals("ssap://com.webos.applicationManager/getForegroundAppInfo", request.getString("uri"))

        socket.fireMessage(
            """{"type":"response","id":"${request.getString("id")}","payload":{
                "returnValue":true,
                "appId":"ard.mediathek",
                "windowId":"win_0"
            }}"""
        )

        val info = future.get(1, TimeUnit.SECONDS)
        assertEquals("ard.mediathek", info.appId)
        assertEquals("win_0", info.windowId)
    }

    @Test
    fun `getNowPlaying formats active streaming app info`() {
        val keyStore = InMemoryClientKeyStore()
        keyStore.saveKey(host, "stored-key")
        val factory = FakeTvSocketFactory()
        val client = WebOsTvClient(host, keyStore, factory)

        val future = client.getNowPlaying()
        val socket = factory.lastSocket
        socket.fireOpen()
        socket.fireMessage("""{"type":"registered","id":"register_0","payload":{"client-key":"stored-key"}}""")

        val fgRequest = JSONObject(socket.sentMessages[1])
        socket.fireMessage(
            """{"type":"response","id":"${fgRequest.getString("id")}","payload":{
                "appId":"youtube.leanback.v4"
            }}"""
        )

        val now = future.get(1, TimeUnit.SECONDS)
        assertEquals("YouTube", now.title)
        assertEquals("youtube.leanback.v4", now.subtitle)
        assertEquals("YouTube", now.appName)
    }

    @Test
    fun `getNowPlaying formats live TV channel and show info`() {
        val keyStore = InMemoryClientKeyStore()
        keyStore.saveKey(host, "stored-key")
        val factory = FakeTvSocketFactory()
        val client = WebOsTvClient(host, keyStore, factory)

        val future = client.getNowPlaying()
        val socket = factory.lastSocket
        socket.fireOpen()
        socket.fireMessage("""{"type":"registered","id":"register_0","payload":{"client-key":"stored-key"}}""")

        val fgRequest = JSONObject(socket.sentMessages[1])
        socket.fireMessage(
            """{"type":"response","id":"${fgRequest.getString("id")}","payload":{
                "appId":"com.webos.app.livetv"
            }}"""
        )

        // Then getCurrentChannel should be called on the second socket
        val chSocket = factory.created[1]
        chSocket.fireOpen()
        chSocket.fireMessage("""{"type":"registered","id":"register_0","payload":{"client-key":"stored-key"}}""")
        val chRequest = JSONObject(chSocket.sentMessages[1])
        chSocket.fireMessage(
            """{"type":"response","id":"${chRequest.getString("id")}","payload":{
                "channelNumber":"1",
                "channelName":"Das Erste HD",
                "programName":"Tagesschau"
            }}"""
        )

        val now = future.get(1, TimeUnit.SECONDS)
        assertEquals("Tagesschau", now.title)
        assertEquals("Das Erste HD (Ch 1)", now.subtitle)
        assertEquals("Live TV", now.appName)
    }
}
