package com.ubunatic.smarthome.app

import android.content.Context
import com.ubunatic.smarthome.core.TvSettings
import com.ubunatic.smarthome.core.TvSettingsStore

class TvSettingsStoreImpl(context: Context) : TvSettingsStore {
    private val prefs = context.getSharedPreferences(PREFS_FILE, Context.MODE_PRIVATE)

    override fun loadSettings(): TvSettings {
        val host = prefs.getString(KEY_HOST, TvSettings.DEFAULT_HOST) ?: TvSettings.DEFAULT_HOST
        val mac = prefs.getString(KEY_MAC, TvSettings.DEFAULT_MAC) ?: TvSettings.DEFAULT_MAC
        return TvSettings(host = host, mac = mac)
    }

    override fun saveSettings(settings: TvSettings) {
        prefs.edit()
            .putString(KEY_HOST, settings.host)
            .putString(KEY_MAC, settings.mac)
            .apply()
    }

    companion object {
        private const val PREFS_FILE = "smarthome_tv_settings"
        private const val KEY_HOST = "tv_host"
        private const val KEY_MAC = "tv_mac"
    }
}
