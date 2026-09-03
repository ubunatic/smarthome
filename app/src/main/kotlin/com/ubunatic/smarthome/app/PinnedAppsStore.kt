package com.ubunatic.smarthome.app

import android.content.Context
import com.ubunatic.smarthome.core.LaunchPoint
import com.ubunatic.smarthome.core.SsapProtocol
import org.json.JSONArray
import org.json.JSONObject

/**
 * Plain (unencrypted) `SharedPreferences`-backed store for the set of TV apps the user has
 * pinned as quick-start buttons in the "Channels & Series" card (issue 022). Unlike
 * [EncryptedFritzCredentialsStore]/[EncryptedClientKeyStore], this data isn't sensitive — it's
 * just a set of `launchPointId`/title pairs — so no Android Keystore encryption is used.
 *
 * Stores id+title (not just the id) so the "Channels & Series" card can render quick-start
 * button labels on app start without a TV round trip; the title is refreshed whenever the
 * pin/unpin dialog re-fetches [com.ubunatic.smarthome.core.WebOsTvClient.listLaunchPoints].
 */
class PinnedAppsStore(context: Context) {

    private val prefs = context.getSharedPreferences(PREFS_FILE, Context.MODE_PRIVATE)

    // First-run default: pre-pin ARD Mediathek (the one known-working app, per 008/010) so the
    // "Channels & Series" card never shows an empty/broken-looking state before the user has
    // visited the pin/unpin dialog at least once.
    private val defaultPinned = listOf(LaunchPoint(id = SsapProtocol.APP_ARD, title = context.getString(R.string.launch_ard)))

    fun loadPinned(): List<LaunchPoint> {
        val json = prefs.getString(KEY_PINNED, null) ?: return defaultPinned
        return try {
            val arr = JSONArray(json)
            (0 until arr.length()).map { i ->
                val obj = arr.getJSONObject(i)
                LaunchPoint(
                    id = obj.getString("id"),
                    title = obj.getString("title"),
                    iconUrl = obj.optString("iconUrl", "").ifBlank { null },
                )
            }
        } catch (e: Exception) {
            defaultPinned
        }
    }

    fun savePinned(apps: List<LaunchPoint>) {
        val arr = JSONArray()
        apps.forEach { app ->
            val obj = JSONObject()
                .put("id", app.id)
                .put("title", app.title)
            if (app.iconUrl != null) obj.put("iconUrl", app.iconUrl)
            arr.put(obj)
        }
        prefs.edit().putString(KEY_PINNED, arr.toString()).apply()
    }

    companion object {
        private const val PREFS_FILE = "smarthome_pinned_apps"
        private const val KEY_PINNED = "pinned_apps"
    }
}
