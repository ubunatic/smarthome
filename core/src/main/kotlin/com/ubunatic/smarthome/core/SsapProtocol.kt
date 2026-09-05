package com.ubunatic.smarthome.core

import org.json.JSONArray
import org.json.JSONObject

/**
 * LG webOS SSAP (Simple Service Access Protocol) message framing.
 *
 * Reverse-engineered from publicly documented webOS remote-control clients
 * (e.g. the long-standing `hobbyquaker/lgtv2` / `WebOS-Remote` community clients);
 * NOT confirmed against a real Example TV in this environment — see ticket 002 §2
 * for why the live canary probe could not run here. Treat exact field names/values as
 * "best documented understanding," swappable/testable so a real on-device run can
 * confirm or correct them later.
 */
object SsapProtocol {

    const val DEFAULT_PORT = 3000
    const val SECURE_PORT = 3001

    fun wsUri(host: String, port: Int = DEFAULT_PORT): String = "ws://$host:$port/"
    fun wssUri(host: String, port: Int = SECURE_PORT): String = "wss://$host:$port/"

    /** The permission manifest requested at pairing time — includes power, media playback, audio control, network info, and app launching. */
    private val PERMISSIONS = JSONArray(
        listOf(
            "CONTROL_POWER",
            "CONTROL_TV_STANBY",
            "CONTROL_TV_SCREEN",
            "READ_POWER_STATE",
            "TEST_SECURE",
            "CONTROL_INPUT_MEDIA_PLAYBACK",
            "CONTROL_AUDIO",
            "CONTROL_VOLUME",
            "READ_VOLUME_STATUS",
            "READ_AUDIO_STATUS",
            "READ_INSTALLED_APPS",
            "READ_RUNNING_APPS",
            "READ_NETWORK_STATE",
            "READ_INPUT_DEVICE_LIST",
            "READ_TV_CHANNEL",
            "READ_CURRENT_CHANNEL",
            "READ_APP_STATUS",
            "LAUNCH",
            "LAUNCH_WEBAPP",
            "APP_TO_APP",
            "CLOSE",
            "CONTROL_INPUT_TEXT",
            "CONTROL_MOUSE_AND_KEYBOARD",
        )
    )

    private fun manifest(): JSONObject = JSONObject()
        .put("manifestVersion", 1)
        .put("appVersion", "1.0")
        .put(
            "signed",
            JSONObject()
                .put("created", "20140509")
                .put("appId", "com.ubunatic.smarthome")
                .put("vendorId", "com.ubunatic")
                .put("localizedAppNames", JSONObject().put("", "smarthome"))
                .put("localizedVendorNames", JSONObject().put("", "ubunatic"))
                .put("permissions", PERMISSIONS)
                .put("serial", "smarthome-core")
        )
        .put("permissions", PERMISSIONS)

    /**
     * Builds the initial `register` request. When [clientKey] is non-null (a previously
     * paired TV), the TV should accept the connection silently; when null, the TV shows
     * an on-screen pairing prompt and the response arrives only after the user approves it.
     */
    fun registerRequest(clientKey: String?): JSONObject {
        val payload = JSONObject()
            .put("forcePairing", false)
            .put("pairingType", "PROMPT")
            .put("manifest", manifest())
        if (clientKey != null) {
            payload.put("client-key", clientKey)
        }
        return JSONObject()
            .put("type", "register")
            .put("id", "register_0")
            .put("payload", payload)
    }

    /** Builds a `request` message for the given SSAP [uri], e.g. `ssap://system/turnOff`. */
    fun request(id: String, uri: String, payload: JSONObject? = null): JSONObject {
        val msg = JSONObject()
            .put("type", "request")
            .put("id", id)
            .put("uri", uri)
        if (payload != null) {
            msg.put("payload", payload)
        }
        return msg
    }

    const val URI_TURN_OFF = "ssap://system/turnOff"
    const val URI_PLAY = "ssap://media.controls/play"
    const val URI_PAUSE = "ssap://media.controls/pause"
    const val URI_VOLUME_UP = "ssap://audio/volumeUp"
    const val URI_VOLUME_DOWN = "ssap://audio/volumeDown"
    const val URI_GET_VOLUME = "ssap://audio/getVolume"
    const val URI_SET_VOLUME = "ssap://audio/setVolume"
    const val URI_SET_MUTE = "ssap://audio/setMute"
    const val URI_LAUNCH = "ssap://system.launcher/launch"
    const val URI_LIST_LAUNCH_POINTS = "ssap://com.webos.applicationManager/listLaunchPoints"
    const val URI_GET_CONNECTION_INFO = "ssap://com.webos.service.connectionmanager/getinfo"
    const val URI_GET_SYSTEM_INFO = "ssap://system/getSystemInfo"
    const val URI_GET_CURRENT_CHANNEL = "ssap://tv/getCurrentChannel"
    const val URI_GET_CHANNEL_CURRENT_PROGRAM_INFO = "ssap://tv/getChannelCurrentProgramInfo"
    const val URI_GET_FOREGROUND_APP_INFO = "ssap://com.webos.applicationManager/getForegroundAppInfo"

    const val APP_TAGESSCHAU = "tagesschau"
    const val APP_ARD = "ard.mediathek"
}

