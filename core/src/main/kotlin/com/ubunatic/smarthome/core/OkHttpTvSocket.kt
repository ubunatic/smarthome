package com.ubunatic.smarthome.core

import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.Response
import okhttp3.WebSocket
import okhttp3.WebSocketListener
import okio.ByteString
import java.security.SecureRandom
import java.security.cert.X509Certificate
import java.util.concurrent.TimeUnit
import javax.net.ssl.SSLContext
import javax.net.ssl.SSLSocketFactory
import javax.net.ssl.TrustManager
import javax.net.ssl.X509TrustManager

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
        val clientBuilder = OkHttpClient.Builder()
            .connectTimeout(5, TimeUnit.SECONDS)
            .readTimeout(0, TimeUnit.MILLISECONDS) // WebSockets are long-lived; no read timeout
        if (uri.startsWith("wss://")) {
            // webOS's TLS port (3001, used by webOS 22+ where the plaintext port 3000 is
            // closed entirely — see WebOsTvClient's fallback logic and ticket 002 §2)
            // presents LG's own self-signed certificate, which the platform trust store
            // will never validate. Trusting it here is intentional and narrowly scoped:
            // this is a LAN-only, user-initiated pairing to a single device the user
            // physically owns and approves on-screen, not a general-purpose HTTPS client
            // talking to arbitrary servers on the open internet. Do not reuse this
            // trust-all factory for anything else.
            val (sslSocketFactory, trustManager) = trustAllSslSocketFactory()
            clientBuilder
                .sslSocketFactory(sslSocketFactory, trustManager)
                .hostnameVerifier { _, _ -> true }
        }
        val client = clientBuilder.build()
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

/**
 * Builds an [SSLSocketFactory] that accepts any certificate chain, paired with the
 * [X509TrustManager] it trusts. See the "wss://" branch in [OkHttpTvSocket.connect] for
 * why this is safe to use here (LG's self-signed cert on a LAN-only, user-approved TV
 * pairing) and why it must not be reused for general-purpose HTTPS.
 */
private fun trustAllSslSocketFactory(): Pair<SSLSocketFactory, X509TrustManager> {
    val trustAllManager = object : X509TrustManager {
        override fun checkClientTrusted(chain: Array<out X509Certificate>?, authType: String?) = Unit
        override fun checkServerTrusted(chain: Array<out X509Certificate>?, authType: String?) = Unit
        override fun getAcceptedIssuers(): Array<X509Certificate> = arrayOf()
    }
    val sslContext = SSLContext.getInstance("TLS")
    sslContext.init(null, arrayOf<TrustManager>(trustAllManager), SecureRandom())
    return sslContext.socketFactory to trustAllManager
}
