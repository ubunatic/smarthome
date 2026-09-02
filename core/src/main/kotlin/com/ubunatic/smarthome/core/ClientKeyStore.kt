package com.ubunatic.smarthome.core

/**
 * Persists the webOS SSAP pairing "client-key" so a [WebOsTvClient] does not have to
 * re-trigger the on-screen pairing prompt on every connection.
 *
 * `core/` only defines the interface (and an in-memory implementation for tests/dev);
 * `app/` supplies an Android-backed implementation (e.g. EncryptedSharedPreferences).
 */
interface ClientKeyStore {
    /** Returns the stored key for [tvId], or null if this TV has never been paired. */
    fun loadKey(tvId: String): String?

    /** Persists [key] as the pairing key for [tvId]. */
    fun saveKey(tvId: String, key: String)

    /** Forgets any stored key for [tvId] (e.g. after the TV rejects it). */
    fun clearKey(tvId: String)
}

/** Simple in-memory [ClientKeyStore] — used by tests and as a dev-time default. */
class InMemoryClientKeyStore : ClientKeyStore {
    private val keys = mutableMapOf<String, String>()

    override fun loadKey(tvId: String): String? = keys[tvId]

    override fun saveKey(tvId: String, key: String) {
        keys[tvId] = key
    }

    override fun clearKey(tvId: String) {
        keys.remove(tvId)
    }
}
