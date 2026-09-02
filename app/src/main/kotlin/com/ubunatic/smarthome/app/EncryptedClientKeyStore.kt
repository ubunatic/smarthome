package com.ubunatic.smarthome.app

import android.content.Context
import androidx.security.crypto.EncryptedSharedPreferences
import androidx.security.crypto.MasterKey
import com.ubunatic.smarthome.core.ClientKeyStore

/**
 * Android-backed [ClientKeyStore] using EncryptedSharedPreferences (Android Keystore-backed
 * AES encryption) so a stolen backup / rooted-device file read doesn't leak the webOS pairing
 * key. Minimal v1 wiring per ticket 002 — no key rotation or multi-profile handling yet.
 */
class EncryptedClientKeyStore(context: Context) : ClientKeyStore {

    private val prefs by lazy {
        val masterKey = MasterKey.Builder(context)
            .setKeyScheme(MasterKey.KeyScheme.AES256_GCM)
            .build()

        EncryptedSharedPreferences.create(
            context,
            PREFS_FILE,
            masterKey,
            EncryptedSharedPreferences.PrefKeyEncryptionScheme.AES256_SIV,
            EncryptedSharedPreferences.PrefValueEncryptionScheme.AES256_GCM,
        )
    }

    override fun loadKey(tvId: String): String? = prefs.getString(keyFor(tvId), null)

    override fun saveKey(tvId: String, key: String) {
        prefs.edit().putString(keyFor(tvId), key).apply()
    }

    override fun clearKey(tvId: String) {
        prefs.edit().remove(keyFor(tvId)).apply()
    }

    private fun keyFor(tvId: String) = "client_key_$tvId"

    companion object {
        private const val PREFS_FILE = "smarthome_tv_pairing"
    }
}
