package com.ubunatic.smarthome.app

import android.content.Context
import androidx.security.crypto.EncryptedSharedPreferences
import androidx.security.crypto.MasterKey
import com.ubunatic.smarthome.core.FritzBoxTr064Client
import com.ubunatic.smarthome.core.FritzCredentials
import com.ubunatic.smarthome.core.FritzCredentialsStore

/**
 * Android-backed [FritzCredentialsStore] using EncryptedSharedPreferences (Android Keystore-backed
 * AES encryption) so FRITZ!Box TR-064 credentials are encrypted at rest on device.
 */
class EncryptedFritzCredentialsStore(context: Context) : FritzCredentialsStore {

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

    override fun loadCredentials(): FritzCredentials? {
        val username = prefs.getString(KEY_USERNAME, null) ?: return null
        val password = prefs.getString(KEY_PASSWORD, null) ?: return null
        val host = prefs.getString(KEY_HOST, FritzBoxTr064Client.DEFAULT_HOST) ?: FritzBoxTr064Client.DEFAULT_HOST
        val port = prefs.getInt(KEY_PORT, FritzBoxTr064Client.DEFAULT_PORT)

        return FritzCredentials(
            host = host,
            port = port,
            username = username,
            password = password,
        )
    }

    override fun hasCredentials(): Boolean = loadCredentials() != null

    override fun saveCredentials(credentials: FritzCredentials) {
        prefs.edit()
            .putString(KEY_HOST, credentials.host)
            .putInt(KEY_PORT, credentials.port)
            .putString(KEY_USERNAME, credentials.username)
            .putString(KEY_PASSWORD, credentials.password)
            .apply()
    }

    override fun clearCredentials() {
        prefs.edit()
            .remove(KEY_HOST)
            .remove(KEY_PORT)
            .remove(KEY_USERNAME)
            .remove(KEY_PASSWORD)
            .apply()
    }

    companion object {
        private const val PREFS_FILE = "smarthome_fritzbox_credentials"
        private const val KEY_HOST = "fritz_host"
        private const val KEY_PORT = "fritz_port"
        private const val KEY_USERNAME = "fritz_username"
        private const val KEY_PASSWORD = "fritz_password"
    }
}
