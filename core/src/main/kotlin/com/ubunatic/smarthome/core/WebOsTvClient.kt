package com.ubunatic.smarthome.core

import org.json.JSONArray
import org.json.JSONObject
import java.util.concurrent.CompletableFuture

class WebOsTvException(message: String) : Exception(message)

/**
 * One entry from `ssap://com.webos.applicationManager/listLaunchPoints` — an installed app
 * the TV's own launcher can start. [id] is the `launchPointId` to pass to
 * [WebOsTvClient.launchApp]; [iconUrl] is best-effort (not every launch point reports one).
 */
data class LaunchPoint(val id: String, val title: String, val iconUrl: String? = null)

/**
 * Volume status returned by [WebOsTvClient.getVolume].
 * [volume] is in range 0..100, [muted] indicates whether audio is currently muted.
 */
data class VolumeStatus(val volume: Int, val muted: Boolean)

/**
 * Channel information returned by [WebOsTvClient.getCurrentChannel].
 */
data class ChannelInfo(
    val channelNumber: String,
    val channelName: String,
    val programName: String? = null,
    val channelId: String? = null,
)

/**
 * Foreground application info returned by [WebOsTvClient.getForegroundApp].
 */
data class ForegroundAppInfo(
    val appId: String,
    val windowId: String? = null,
)

/**
 * Unified now-playing status summary.
 */
data class NowPlayingInfo(
    val title: String,
    val subtitle: String? = null,
    val appId: String? = null,
    val appName: String? = null,
    val channel: ChannelInfo? = null,
)

/**
 * Talks to a single LG webOS TV over the local-network SSAP WebSocket protocol.
 *
 * Usage: `WebOsTvClient("198.51.100.50", keyStore).turnOff()`. On first use (no stored
 * client key) the TV shows an on-screen pairing prompt; once approved, the returned
 * client-key is persisted via [keyStore] and reused silently on subsequent calls.
 *
 * Pure JVM — no Android dependency. See [SsapProtocol] for wire-format details and
 * provenance (reverse-engineered, not yet confirmed against a real device — ticket 002 §2).
 */
class WebOsTvClient(
    val host: String,
    private val keyStore: ClientKeyStore,
    private val socketFactory: TvSocketFactory = OkHttpTvSocketFactory,
    private val port: Int = SsapProtocol.DEFAULT_PORT,
    private val securePort: Int = SsapProtocol.SECURE_PORT,
) {
    private var requestCounter = 0
    private fun nextId(prefix: String) = "${prefix}_${requestCounter++}"

    /**
     * Performs (or reuses) the pairing handshake and returns the resulting client-key.
     * Completes only after the TV responds with `type":"registered"` — which, for a
     * never-before-seen client, only happens after the user approves the on-screen prompt.
     */
    fun pair(): CompletableFuture<String> {
        val result = CompletableFuture<String>()
        openRegisteredSession(
            onRegistered = { socket, key ->
                result.complete(key)
                socket.close()
            },
            onError = { result.completeExceptionally(it) },
            onDisconnected = { _, reason ->
                if (!result.isDone) {
                    result.completeExceptionally(WebOsTvException("connection closed before pairing completed: $reason"))
                }
            },
        )
        return result
    }

    /** Pairs (reusing a stored key when available), then sends `ssap://system/turnOff`. */
    fun turnOff(): CompletableFuture<Unit> = sendRequest("turnOff", SsapProtocol.URI_TURN_OFF)

    /** Sends a Wake-on-LAN Magic Packet to turn the TV on. Fails with [WakeOnLan.NO_MAC_HINT] if [mac] is blank. */
    fun turnOn(mac: String): CompletableFuture<Unit> =
        WakeOnLan.send(macs = WakeOnLan.wakeTargets(listOf(mac)))

    /** Sends Wake-on-LAN Magic Packets for multiple MAC addresses to turn the TV on. */
    fun turnOn(macs: List<String>): CompletableFuture<Unit> =
        WakeOnLan.send(macs = macs)

    /** Pairs (reusing a stored key when available), then sends `ssap://media.controls/play`. */
    fun play(): CompletableFuture<Unit> = sendRequest("play", SsapProtocol.URI_PLAY)

    /** Pairs (reusing a stored key when available), then sends `ssap://media.controls/pause`. */
    fun pause(): CompletableFuture<Unit> = sendRequest("pause", SsapProtocol.URI_PAUSE)

    /** Pairs (reusing a stored key when available), then sends `ssap://audio/volumeUp`. */
    fun volumeUp(): CompletableFuture<Unit> = sendRequest("volumeUp", SsapProtocol.URI_VOLUME_UP)

    /** Pairs (reusing a stored key when available), then sends `ssap://audio/volumeDown`. */
    fun volumeDown(): CompletableFuture<Unit> = sendRequest("volumeDown", SsapProtocol.URI_VOLUME_DOWN)

    /** Pairs (reusing a stored key when available), then queries current volume level and mute status. */
    fun getVolume(): CompletableFuture<VolumeStatus> =
        sendRequestForPayload("getVolume", SsapProtocol.URI_GET_VOLUME).thenApply { payload ->
            val vs = payload.optJSONObject("volumeStatus")
            val vol = vs?.optInt("volume", -1)?.takeIf { it >= 0 } ?: payload.optInt("volume", 0)
            val isMuted = vs?.let { it.optBoolean("mute", it.optBoolean("muted", false)) }
                ?: payload.optBoolean("muted", payload.optBoolean("mute", false))
            VolumeStatus(
                volume = vol,
                muted = isMuted,
            )
        }

    /** Pairs (reusing a stored key when available), then sets the volume level (0..100). */
    fun setVolume(volume: Int): CompletableFuture<Unit> =
        sendRequest("setVolume", SsapProtocol.URI_SET_VOLUME, JSONObject().put("volume", volume))

    /** Pairs (reusing a stored key when available), then sends `ssap://audio/setMute` with `{"mute": mute}`. */
    fun setMute(mute: Boolean): CompletableFuture<Unit> =
        sendRequest("setMute", SsapProtocol.URI_SET_MUTE, JSONObject().put("mute", mute))

    /** Pairs (reusing a stored key when available), then launches an application by [appId]. */
    fun launchApp(appId: String): CompletableFuture<Unit> =
        sendRequest("launch", SsapProtocol.URI_LAUNCH, JSONObject().put("id", appId))

    /** Pairs (reusing a stored key when available), then launches the Tagesschau app. */
    fun launchTagesschau(): CompletableFuture<Unit> = launchApp(SsapProtocol.APP_TAGESSCHAU)

    /** Pairs (reusing a stored key when available), then launches the ARD Mediathek app. */
    fun launchArd(): CompletableFuture<Unit> = launchApp(SsapProtocol.APP_ARD)

    /**
     * Pairs (reusing a stored key when available), then fetches the TV's installed-app list
     * via `ssap://com.webos.applicationManager/listLaunchPoints`. Each entry's `id` is the
     * `launchPointId` accepted by [launchApp] — this is the generic launch-by-ID path a
     * pin/unpin UI (issue 022) reuses instead of adding a new per-app launch method.
     */
    fun listLaunchPoints(): CompletableFuture<List<LaunchPoint>> =
        sendRequestForPayload("launchPoints", SsapProtocol.URI_LIST_LAUNCH_POINTS).thenApply { payload ->
            val points = payload.optJSONArray("launchPoints") ?: JSONArray()
            (0 until points.length()).map { i ->
                val point = points.getJSONObject(i)
                val id = point.getString("id")
                LaunchPoint(
                    id = id,
                    title = point.optString("title").ifBlank { id },
                    iconUrl = point.optString("icon", "").ifBlank { null },
                )
            }
        }

    /** Pairs (reusing a stored key when available), then queries connection / network interface info. */
    fun getConnectionInfo(): CompletableFuture<JSONObject> =
        sendRequestForPayload("connInfo", SsapProtocol.URI_GET_CONNECTION_INFO)

    /** Pairs (reusing a stored key when available), then queries system info. */
    fun getSystemInfo(): CompletableFuture<JSONObject> =
        sendRequestForPayload("sysInfo", SsapProtocol.URI_GET_SYSTEM_INFO)

    /**
     * Resolves Wi-Fi and wired MAC addresses from the TV via [getConnectionInfo].
     * Returns `Pair(wifiMac, wiredMac)`.
     */
    fun resolveMacAddresses(): CompletableFuture<Pair<String?, String?>> =
        getConnectionInfo().thenApply { payload ->
            val wifiMac = payload.optJSONObject("wifiInfo")?.optString("macAddress")?.ifBlank { null }
                ?: payload.optString("wifiMac").ifBlank { null }
            val wiredMac = payload.optJSONObject("wiredInfo")?.optString("macAddress")?.ifBlank { null }
                ?: payload.optString("wiredMac").ifBlank { null }
            val directMac = payload.optString("macAddress").ifBlank { null }
            Pair(wifiMac ?: directMac, wiredMac)
        }

    /** Pairs (reusing a stored key when available), then queries the current channel and program. */
    fun getCurrentChannel(): CompletableFuture<ChannelInfo> =
        sendRequestForPayload("getChannel", SsapProtocol.URI_GET_CURRENT_CHANNEL).thenApply { payload ->
            ChannelInfo(
                channelNumber = payload.optString("channelNumber", ""),
                channelName = payload.optString("channelName", ""),
                programName = payload.optString("programName").ifBlank { null },
                channelId = payload.optString("channelId").ifBlank { null },
            )
        }

    /** Pairs (reusing a stored key when available), then queries current foreground application info. */
    fun getForegroundApp(): CompletableFuture<ForegroundAppInfo> =
        sendRequestForPayload("getFgApp", SsapProtocol.URI_GET_FOREGROUND_APP_INFO).thenApply { payload ->
            ForegroundAppInfo(
                appId = payload.optString("appId", ""),
                windowId = payload.optString("windowId").ifBlank { null },
            )
        }

    /**
     * Resolves a human-readable title for common webOS app IDs.
     */
    fun friendlyAppName(appId: String): String = when (appId.lowercase()) {
        "com.webos.app.livetv" -> "Live TV"
        "ard.mediathek" -> "ARD Mediathek"
        "tagesschau" -> "Tagesschau"
        "zdf.mediathek", "de.zdf.app.zdfmediathek" -> "ZDFmediathek"
        "youtube.leanback.v4", "youtube" -> "YouTube"
        "netflix" -> "Netflix"
        "amazon", "com.amazon.ignition" -> "Prime Video"
        "com.webos.app.hdmi1" -> "HDMI 1"
        "com.webos.app.hdmi2" -> "HDMI 2"
        "com.webos.app.hdmi3" -> "HDMI 3"
        "com.webos.app.hdmi4" -> "HDMI 4"
        "com.webos.app.home" -> "Home Dashboard"
        else -> if (appId.isBlank()) "Unknown App" else appId
    }

    /**
     * Pairs (reusing a stored key when available), and returns a consolidated [NowPlayingInfo]
     * describing the currently active app, live TV channel, or media title.
     */
    fun getNowPlaying(): CompletableFuture<NowPlayingInfo> {
        val result = CompletableFuture<NowPlayingInfo>()
        getForegroundApp().whenComplete { fgApp, fgError ->
            val appId = if (fgError == null && fgApp != null) fgApp.appId else ""
            val appName = friendlyAppName(appId)

            if (appId.isBlank() || appId.equals("com.webos.app.livetv", ignoreCase = true)) {
                getCurrentChannel().whenComplete { ch, chError ->
                    if (chError == null && ch != null && (ch.channelName.isNotBlank() || !ch.programName.isNullOrBlank() || ch.channelNumber.isNotBlank())) {
                        val title = ch.programName?.ifBlank { null } ?: ch.channelName.ifBlank { "Live TV" }
                        val subtitle = when {
                            !ch.programName.isNullOrBlank() && ch.channelName.isNotBlank() && ch.channelNumber.isNotBlank() ->
                                "${ch.channelName} (Ch ${ch.channelNumber})"
                            !ch.programName.isNullOrBlank() && ch.channelName.isNotBlank() ->
                                ch.channelName
                            !ch.programName.isNullOrBlank() && ch.channelNumber.isNotBlank() ->
                                "Channel ${ch.channelNumber}"
                            ch.programName.isNullOrBlank() && ch.channelNumber.isNotBlank() ->
                                "Channel ${ch.channelNumber}"
                            else -> "Live TV"
                        }
                        result.complete(
                            NowPlayingInfo(
                                title = title,
                                subtitle = subtitle,
                                appId = appId.ifBlank { "com.webos.app.livetv" },
                                appName = "Live TV",
                                channel = ch,
                            )
                        )
                    } else if (fgError != null && appId.isBlank()) {
                        result.completeExceptionally(WebOsTvException("Failed to query now playing info: ${fgError.message}"))
                    } else {
                        result.complete(
                            NowPlayingInfo(
                                title = appName,
                                subtitle = appId.ifBlank { null },
                                appId = appId,
                                appName = appName,
                            )
                        )
                    }
                }
            } else {
                result.complete(
                    NowPlayingInfo(
                        title = appName,
                        subtitle = appId,
                        appId = appId,
                        appName = appName,
                    )
                )
            }
        }
        return result
    }

    private fun sendRequest(prefix: String, uri: String, payload: JSONObject? = null): CompletableFuture<Unit> =
        sendRequestForPayload(prefix, uri, payload).thenApply { }

    private fun sendRequestForPayload(prefix: String, uri: String, payload: JSONObject? = null): CompletableFuture<JSONObject> {
        val result = CompletableFuture<JSONObject>()
        val requestId = nextId(prefix)
        openRegisteredSession(
            onRegistered = { socket, _ ->
                socket.send(SsapProtocol.request(requestId, uri, payload).toString())
            },
            onResponse = { socket, json ->
                if (json.optString("id") == requestId) {
                    result.complete(json.optJSONObject("payload") ?: JSONObject())
                    socket.close()
                }
            },
            onError = { result.completeExceptionally(it) },
            onDisconnected = { _, reason ->
                if (!result.isDone) {
                    result.completeExceptionally(WebOsTvException("connection closed before $prefix completed: $reason"))
                }
            },
        )
        return result
    }


    /**
     * Opens a socket, sends `register` (with the stored key if any), and dispatches
     * subsequent messages to the given callbacks. Shared by [pair] and [turnOff] so both
     * follow the same register → (prompt approval) → registered flow.
     *
     * Tries the plaintext port first (`ws://host:3000/`) and, only on a connection-level
     * failure that happens before the socket ever opened (refused connection, TLS/handshake
     * failure — NOT an SSAP-level rejection after a successful connection), falls back once
     * to the TLS port (`wss://host:3001/`). Newer webOS firmware (webOS 22+) closes 3000
     * entirely and only accepts 3001, so guessing a single port isn't robust — see ticket
     * 002 §2 for the real-device finding that motivated this.
     */
    private fun openRegisteredSession(
        onRegistered: (TvSocket, String) -> Unit,
        onResponse: (TvSocket, JSONObject) -> Unit = { _, _ -> },
        onError: (Throwable) -> Unit,
        onDisconnected: (Int, String) -> Unit,
    ) {
        val candidateUris = listOf(
            SsapProtocol.wsUri(host, port),
            SsapProtocol.wssUri(host, securePort),
        )
        attemptSession(candidateUris, 0, onRegistered, onResponse, onError, onDisconnected)
    }

    private fun attemptSession(
        candidateUris: List<String>,
        attemptIndex: Int,
        onRegistered: (TvSocket, String) -> Unit,
        onResponse: (TvSocket, JSONObject) -> Unit,
        onError: (Throwable) -> Unit,
        onDisconnected: (Int, String) -> Unit,
    ) {
        val socket = socketFactory.create(candidateUris[attemptIndex])
        val storedKey = keyStore.loadKey(host)
        var opened = false
        var registered = false
        val hasFallback = attemptIndex + 1 < candidateUris.size

        fun retryOrFail(finalCallback: () -> Unit) {
            if (!opened && hasFallback) {
                attemptSession(candidateUris, attemptIndex + 1, onRegistered, onResponse, onError, onDisconnected)
            } else {
                finalCallback()
            }
        }

        socket.connect(object : TvSocketListener {
            override fun onOpen() {
                opened = true
                socket.send(SsapProtocol.registerRequest(storedKey).toString())
            }

            override fun onMessage(text: String) {
                val json = JSONObject(text)
                when (json.optString("type")) {
                    "registered" -> {
                        val key = json.getJSONObject("payload").getString("client-key")
                        keyStore.saveKey(host, key)
                        registered = true
                        onRegistered(socket, key)
                    }
                    "response" -> if (registered) onResponse(socket, json)
                    "error" -> {
                        val errorStr = json.optString("error", "SSAP error: $text")
                        if (errorStr.contains("401") || errorStr.contains("insufficient permissions")) {
                            keyStore.clearKey(host)
                        }
                        onError(WebOsTvException(errorStr))
                        socket.close()
                    }
                    // "response" messages before registration (e.g. pairingType prompt acks)
                    // are informational only — no action needed, keep waiting.
                }
            }

            override fun onClosed(code: Int, reason: String) =
                retryOrFail { onDisconnected(code, reason) }

            override fun onFailure(error: Throwable) =
                retryOrFail { onError(error) }
        })
    }
}
