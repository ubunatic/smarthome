package com.ubunatic.smarthome.core

/**
 * Minimal WebSocket abstraction that [WebOsTvClient] talks to.
 *
 * Kept as a tiny interface (rather than depending on a concrete WebSocket library
 * throughout the client code) so tests can drive [WebOsTvClient] against a fully
 * scripted fake instead of a real socket / real TV.
 */
interface TvSocket {
    /** Opens the connection. [listener] receives lifecycle and message callbacks. */
    fun connect(listener: TvSocketListener)

    /** Sends a text frame. Must only be called after [TvSocketListener.onOpen]. */
    fun send(text: String)

    /** Closes the connection. Safe to call multiple times. */
    fun close()
}

interface TvSocketListener {
    fun onOpen()
    fun onMessage(text: String)
    fun onClosed(code: Int, reason: String)
    fun onFailure(error: Throwable)
}

/** Creates a [TvSocket] for a given `ws://` or `wss://` URI. */
fun interface TvSocketFactory {
    fun create(uri: String): TvSocket
}
