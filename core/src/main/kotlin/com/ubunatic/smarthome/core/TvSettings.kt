package com.ubunatic.smarthome.core

/**
 * TV connection settings. [mac] is the primary MAC; [wifiMac] and [wiredMac] come from discovery.
 * No MAC is built in: a blank [mac] means it is not known yet.
 */
data class TvSettings(
    val host: String = DEFAULT_HOST,
    val mac: String = DEFAULT_MAC,
    val wifiMac: String? = null,
    val wiredMac: String? = null,
) {
    companion object {
        const val DEFAULT_HOST = ""
        const val DEFAULT_MAC = ""
    }
}

interface TvSettingsStore {
    fun loadSettings(): TvSettings
    fun saveSettings(settings: TvSettings)
}
