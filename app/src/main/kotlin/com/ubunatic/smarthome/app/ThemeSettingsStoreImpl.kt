package com.ubunatic.smarthome.app

import android.content.Context
import androidx.appcompat.app.AppCompatDelegate
import com.ubunatic.smarthome.core.AccentTheme
import com.ubunatic.smarthome.core.NightModePreference
import com.ubunatic.smarthome.core.ThemeSettings
import com.ubunatic.smarthome.core.ThemeSettingsStore

class ThemeSettingsStoreImpl(context: Context) : ThemeSettingsStore {
    private val prefs = context.getSharedPreferences(PREFS_FILE, Context.MODE_PRIVATE)

    override fun loadSettings(): ThemeSettings {
        val nightVal = prefs.getInt(KEY_NIGHT_MODE, NightModePreference.SYSTEM.value)
        val accentId = prefs.getString(KEY_ACCENT_THEME, AccentTheme.DEFAULT.id)
        return ThemeSettings(
            nightMode = NightModePreference.fromValue(nightVal),
            accentTheme = AccentTheme.fromId(accentId),
        )
    }

    override fun saveSettings(settings: ThemeSettings) {
        prefs.edit()
            .putInt(KEY_NIGHT_MODE, settings.nightMode.value)
            .putString(KEY_ACCENT_THEME, settings.accentTheme.id)
            .apply()
    }

    companion object {
        private const val PREFS_FILE = "smarthome_theme_settings"
        private const val KEY_NIGHT_MODE = "night_mode"
        private const val KEY_ACCENT_THEME = "accent_theme"

        fun toAppCompatNightMode(preference: NightModePreference): Int = when (preference) {
            NightModePreference.SYSTEM -> AppCompatDelegate.MODE_NIGHT_FOLLOW_SYSTEM
            NightModePreference.DARK -> AppCompatDelegate.MODE_NIGHT_YES
            NightModePreference.LIGHT -> AppCompatDelegate.MODE_NIGHT_NO
        }

        fun toThemeResId(accent: AccentTheme): Int = when (accent) {
            AccentTheme.DEFAULT -> R.style.Theme_Smarthome
            AccentTheme.OCEAN -> R.style.Theme_Smarthome_Ocean
            AccentTheme.EMERALD -> R.style.Theme_Smarthome_Emerald
            AccentTheme.AMBER -> R.style.Theme_Smarthome_Amber
            AccentTheme.PURPLE -> R.style.Theme_Smarthome_Purple
        }
    }
}
