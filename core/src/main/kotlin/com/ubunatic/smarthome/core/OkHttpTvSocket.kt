package com.ubunatic.smarthome.core

import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.Response
import okhttp3.WebSocket
import okhttp3.WebSocketListener
import okio.ByteString
import java.util.concurrent.TimeUnit

/**
 * Real [TvSocket] implementation built on OkHttp's WebSocket client.
 *
 * Deliberately NOT `java.net.http.WebSocket`: that class is only reliably present on
 * mainline Android builds — a real device on a custom/de-Googled ROM (SHIFTOS, Lineage-
 * based) reporting API 34 crashed with `ClassNotFoundException: java.net.http.HttpClient`
 * because that ROM's bootclasspath doesn't ship it. OkHttp is a plain JVM library bundled
 * into the app's own APK, so it works the same way on every device down to `minSdk`
 * regardless of what the platform itself provides — see ticket 002 §2 for the crash trace
 * and this fix.
 */
class OkHttpTvSocket(private val uri: String) : TvSocket {
    private var webSocket: WebSocket? = null

    override fun connect(listener: TvSocketListener) {
        val client = OkHttpClient.Builder()
            .readTimeout(0, TimeUnit.MILLISECONDS) // WebSockets are long-lived; no read timeout
            .build()
        val request = Request.Builder().url(uri).build()

        webSocket = client.newWebSocket(request, object : WebSocketListener() {
            override fun onOpen(webSocket: WebSocket, response: Response) {
                listener.onOpen()
            }

            override fun onMessage(webSocket: WebSocket, text: String) {
                listener.onMessage(text)
            }

            override fun onMessage(webSocket: WebSocket, bytes: ByteString) {
                // SSAP is a text-frame (JSON) protocol; binary frames aren't expected.
                listener.onMessage(bytes.utf8())
            }

            override fun onClosing(webSocket: WebSocket, code: Int, reason: String) {
                webSocket.close(code, reason)
            }

            override fun onClosed(webSocket: WebSocket, code: Int, reason: String) {
                listener.onClosed(code, reason)
            }

            override fun onFailure(webSocket: WebSocket, t: Throwable, response: Response?) {
                listener.onFailure(t)
            }
        })
    }

    override fun send(text: String) {
        webSocket?.send(text)
            ?: throw IllegalStateException("TvSocket.send() called before connect() completed")
    }

    override fun close() {
        webSocket?.close(1000, "bye")
        webSocket = null
    }
}

/** Default [TvSocketFactory] used by [WebOsTvClient] in production. */
object OkHttpTvSocketFactory : TvSocketFactory {
    override fun create(uri: String): TvSocket = OkHttpTvSocket(uri)
}
