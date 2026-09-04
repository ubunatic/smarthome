package com.ubunatic.smarthome.core

import org.junit.jupiter.api.Test
import kotlin.test.assertEquals

class ThemeSettingsTest {

    @Test
    fun `default values are SYSTEM and DEFAULT`() {
        val settings = ThemeSettings()
        assertEquals(NightModePreference.SYSTEM, settings.nightMode)
        assertEquals(AccentTheme.DEFAULT, settings.accentTheme)
    }

    @Test
    fun `NightModePreference mapping fromValue and fromName`() {
        assertEquals(NightModePreference.SYSTEM, NightModePreference.fromValue(0))
        assertEquals(NightModePreference.DARK, NightModePreference.fromValue(1))
        assertEquals(NightModePreference.LIGHT, NightModePreference.fromValue(2))
        assertEquals(NightModePreference.SYSTEM, NightModePreference.fromValue(99))

        assertEquals(NightModePreference.SYSTEM, NightModePreference.fromName("SYSTEM"))
        assertEquals(NightModePreference.DARK, NightModePreference.fromName("dark"))
        assertEquals(NightModePreference.LIGHT, NightModePreference.fromName("Light"))
        assertEquals(NightModePreference.SYSTEM, NightModePreference.fromName(null))
        assertEquals(NightModePreference.SYSTEM, NightModePreference.fromName("unknown"))
    }

    @Test
    fun `AccentTheme mapping fromId`() {
        assertEquals(AccentTheme.DEFAULT, AccentTheme.fromId("default"))
        assertEquals(AccentTheme.OCEAN, AccentTheme.fromId("ocean"))
        assertEquals(AccentTheme.EMERALD, AccentTheme.fromId("EMERALD"))
        assertEquals(AccentTheme.AMBER, AccentTheme.fromId("amber"))
        assertEquals(AccentTheme.PURPLE, AccentTheme.fromId("purple"))
        assertEquals(AccentTheme.DEFAULT, AccentTheme.fromId(null))
        assertEquals(AccentTheme.DEFAULT, AccentTheme.fromId("unknown"))
    }

    @Test
    fun `InMemoryThemeSettingsStore saves and loads`() {
        val store = InMemoryThemeSettingsStore()
        assertEquals(ThemeSettings(), store.loadSettings())

        val updated = ThemeSettings(nightMode = NightModePreference.DARK, accentTheme = AccentTheme.OCEAN)
        store.saveSettings(updated)
        assertEquals(updated, store.loadSettings())
    }
}
