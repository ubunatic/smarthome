package com.ubunatic.smarthome.core

import org.json.JSONObject
import java.util.concurrent.CompletableFuture

class WebOsTvException(message: String) : Exception(message)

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
            onClosed = { _, reason ->
                if (!result.isDone) {
                    result.completeExceptionally(WebOsTvException("connection closed before pairing completed: $reason"))
                }
            },
        )
        return result
    }

    /** Pairs (reusing a stored key when available), then sends `ssap://system/turnOff`. */
    fun turnOff(): CompletableFuture<Unit> {
        val result = CompletableFuture<Unit>()
        val requestId = nextId("turnOff")
        openRegisteredSession(
            onRegistered = { socket, _ ->
                socket.send(SsapProtocol.request(requestId, SsapProtocol.URI_TURN_OFF).toString())
            },
            onResponse = { socket, json ->
                if (json.optString("id") == requestId) {
                    result.complete(Unit)
                    socket.close()
                }
            },
            onError = { result.completeExceptionally(it) },
            onClosed = { _, reason ->
                if (!result.isDone) {
                    result.completeExceptionally(WebOsTvException("connection closed before turnOff completed: $reason"))
                }
            },
        )
        return result
    }

    /**
     * Opens one socket, sends `register` (with the stored key if any), and dispatches
     * subsequent messages to the given callbacks. Shared by [pair] and [turnOff] so both
     * follow the same register → (prompt approval) → registered flow.
     */
    private fun openRegisteredSession(
        onRegistered: (TvSocket, String) -> Unit,
        onResponse: (TvSocket, JSONObject) -> Unit = { _, _ -> },
        onError: (Throwable) -> Unit,
        onClosed: (Int, String) -> Unit,
    ) {
        val socket = socketFactory.create(SsapProtocol.wsUri(host, port))
        val storedKey = keyStore.loadKey(host)
        var registered = false

        socket.connect(object : TvSocketListener {
            override fun onOpen() {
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
                        onError(WebOsTvException(json.optString("error", "SSAP error: $text")))
                        socket.close()
                    }
                    // "response" messages before registration (e.g. pairingType prompt acks)
                    // are informational only — no action needed, keep waiting.
                }
            }

            override fun onClosed(code: Int, reason: String) = onClosed(code, reason)

            override fun onFailure(error: Throwable) = onError(error)
        })
    }
}
