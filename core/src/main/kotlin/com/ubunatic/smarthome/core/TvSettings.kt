package com.ubunatic.smarthome.core

data class TvSettings(
    val host: String = DEFAULT_HOST,
    val mac: String = DEFAULT_MAC,
    val wifiMac: String? = null,
    val wiredMac: String? = null,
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
