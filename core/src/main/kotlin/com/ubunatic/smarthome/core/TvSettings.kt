package com.ubunatic.smarthome.core

data class TvSettings(
    val host: String = DEFAULT_HOST,
    val mac: String = DEFAULT_MAC,
) {
    companion object {
        const val DEFAULT_HOST = ""
        const val DEFAULT_MAC = WakeOnLan.DEFAULT_MAC
    }
}

interface TvSettingsStore {
    fun loadSettings(): TvSettings
    fun saveSettings(settings: TvSettings)
}
