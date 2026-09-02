package com.ubunatic.smarthome.core

import java.net.URI
import java.net.http.HttpClient
import java.net.http.WebSocket
import java.util.concurrent.CompletionStage

/**
 * Real [TvSocket] implementation built on `java.net.http.WebSocket`
 * (JDK 11+, no extra runtime dependency — keeps `core/` free of Android/OkHttp deps).
 */
class JdkTvSocket(private val uri: String) : TvSocket {
    private var webSocket: WebSocket? = null
    private val textBuffer = StringBuilder()

    override fun connect(listener: TvSocketListener) {
        val client = HttpClient.newHttpClient()
        client.newWebSocketBuilder()
            .buildAsync(URI.create(uri), object : WebSocket.Listener {
                override fun onOpen(webSocket: WebSocket) {
                    listener.onOpen()
                    webSocket.request(1)
                }

                override fun onText(webSocket: WebSocket, data: CharSequence, last: Boolean): CompletionStage<*>? {
                    textBuffer.append(data)
                    if (last) {
                        val message = textBuffer.toString()
                        textBuffer.setLength(0)
                        listener.onMessage(message)
                    }
                    webSocket.request(1)
                    return null
                }

                override fun onClose(webSocket: WebSocket, statusCode: Int, reason: String): CompletionStage<*>? {
                    listener.onClosed(statusCode, reason)
                    return null
                }

                override fun onError(webSocket: WebSocket, error: Throwable) {
                    listener.onFailure(error)
                }
            })
            .whenComplete { ws, error ->
                if (error != null) {
                    listener.onFailure(error)
                } else {
                    webSocket = ws
                }
            }
    }

    override fun send(text: String) {
        webSocket?.sendText(text, true)
            ?: throw IllegalStateException("TvSocket.send() called before connect() completed")
    }

    override fun close() {
        webSocket?.sendClose(WebSocket.NORMAL_CLOSURE, "bye")
        webSocket = null
    }
}

/** Default [TvSocketFactory] used by [WebOsTvClient] in production. */
object JdkTvSocketFactory : TvSocketFactory {
    override fun create(uri: String): TvSocket = JdkTvSocket(uri)
}
