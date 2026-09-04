package com.ubunatic.smarthome.core

enum class NightModePreference(val value: Int) {
    SYSTEM(0),
    DARK(1),
    LIGHT(2);

    companion object {
        fun fromValue(value: Int): NightModePreference =
            entries.firstOrNull { it.value == value } ?: SYSTEM

        fun fromName(name: String?): NightModePreference =
            entries.firstOrNull { it.name.equals(name, ignoreCase = true) } ?: SYSTEM
    }
}

enum class AccentTheme(val id: String) {
    DEFAULT("default"),
    OCEAN("ocean"),
    EMERALD("emerald"),
    AMBER("amber"),
    PURPLE("purple");

    companion object {
        fun fromId(id: String?): AccentTheme =
            entries.firstOrNull { it.id.equals(id, ignoreCase = true) || it.name.equals(id, ignoreCase = true) } ?: DEFAULT
    }
}

data class ThemeSettings(
    val nightMode: NightModePreference = NightModePreference.SYSTEM,
    val accentTheme: AccentTheme = AccentTheme.DEFAULT,
)

interface ThemeSettingsStore {
    fun loadSettings(): ThemeSettings
    fun saveSettings(settings: ThemeSettings)
}

class InMemoryThemeSettingsStore(
    private var settings: ThemeSettings = ThemeSettings(),
) : ThemeSettingsStore {
    override fun loadSettings(): ThemeSettings = settings
    override fun saveSettings(settings: ThemeSettings) {
        this.settings = settings
    }
}
