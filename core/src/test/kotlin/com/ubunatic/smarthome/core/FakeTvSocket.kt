package com.ubunatic.smarthome.core

/**
 * Fully scripted fake [TvSocket] for headless tests — no real network, no real TV.
 * Records every frame sent by the client under test ([sentMessages]) and lets the test
 * drive the client's [TvSocketListener] callbacks directly (`fireOpen`, `fireMessage`, ...).
 */
class FakeTvSocket(val uri: String) : TvSocket {
    val sentMessages = mutableListOf<String>()
    var closed = false
        private set
    private var listener: TvSocketListener? = null

    override fun connect(listener: TvSocketListener) {
        this.listener = listener
    }

    override fun send(text: String) {
        sentMessages += text
    }

    override fun close() {
        closed = true
    }

    fun fireOpen() = listener!!.onOpen()
    fun fireMessage(text: String) = listener!!.onMessage(text)
    fun fireClosed(code: Int = 1000, reason: String = "") = listener!!.onClosed(code, reason)
    fun fireFailure(error: Throwable) = listener!!.onFailure(error)
}

/** [TvSocketFactory] that hands out [FakeTvSocket]s and remembers the last one created. */
class FakeTvSocketFactory : TvSocketFactory {
    val created = mutableListOf<FakeTvSocket>()
    val lastSocket: FakeTvSocket get() = created.last()

    override fun create(uri: String): TvSocket {
        val socket = FakeTvSocket(uri)
        created += socket
        return socket
    }
}
