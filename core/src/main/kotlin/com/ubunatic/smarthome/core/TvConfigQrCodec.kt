package com.ubunatic.smarthome.core

import org.json.JSONObject
import java.net.URI
import java.net.URLDecoder
import java.net.URLEncoder

/**
 * Codec to encode and decode TV configuration payloads for QR sharing and deep links.
 * Supports:
 * 1. Compact format: `tv1:host/mac[/name]`, `tv1:host+mac[+name]`, `tv1:host;mac[;name]`, `tv1:host.mac[.name]`
 *    (primary MAC only; keeps the QR short)
 * 2. Deep link URI: `smarthome://tv?h=...&m=...[&w=...][&r=...][&n=...]` (w = Wi-Fi MAC, r = wired MAC)
 * 3. JSON envelope: `{"type":"smarthome_tv_config","version":1,"host":"...","mac":"...","wifiMac":"...","wiredMac":"...","name":"..."}`
 */
object TvConfigQrCodec {

    private const val TYPE = "smarthome_tv_config"
    private const val VERSION = 1

    /**
     * Encodes TvSettings into ultra-compact `tv1:host/mac[/name]` format.
     */
    fun encodeCompact(settings: TvSettings, name: String? = null): String {
        val host = settings.host.trim()
        val mac = rawCompactMac(settings.mac)
        val cleanName = name?.trim().orEmpty()
        return if (cleanName.isNotEmpty()) {
            "tv1:$host/$mac/$cleanName"
        } else {
            "tv1:$host/$mac"
        }
    }

    /**
     * Encodes TvSettings into `smarthome://tv?h=...&m=...` deep link URI.
     */
    fun encodeUri(settings: TvSettings, name: String? = null): String {
        val params = mutableListOf<String>()
        if (settings.host.isNotBlank()) {
            params.add("h=${URLEncoder.encode(settings.host.trim(), "UTF-8")}")
        }
        if (settings.mac.isNotBlank()) {
            params.add("m=${URLEncoder.encode(canonicalMac(settings.mac), "UTF-8")}")
        }
        settings.wifiMac?.takeIf { it.isNotBlank() }?.let {
            params.add("w=${URLEncoder.encode(canonicalMac(it), "UTF-8")}")
        }
        settings.wiredMac?.takeIf { it.isNotBlank() }?.let {
            params.add("r=${URLEncoder.encode(canonicalMac(it), "UTF-8")}")
        }
        if (!name.isNullOrBlank()) {
            params.add("n=${URLEncoder.encode(name.trim(), "UTF-8")}")
        }
        return "smarthome://tv?${params.joinToString("&")}"
    }

    /**
     * Encodes TvSettings into standard JSON format.
     */
    fun encodeJson(settings: TvSettings, name: String? = null): String {
        val json = JSONObject()
            .put("type", TYPE)
            .put("version", VERSION)
            .put("host", settings.host.trim())
            .put("mac", canonicalMac(settings.mac))
        settings.wifiMac?.takeIf { it.isNotBlank() }?.let { json.put("wifiMac", canonicalMac(it)) }
        settings.wiredMac?.takeIf { it.isNotBlank() }?.let { json.put("wiredMac", canonicalMac(it)) }
        if (!name.isNullOrBlank()) {
            json.put("name", name.trim())
        }
        return json.toString()
    }

    /**
     * Decodes a TV configuration payload from compact, URI, or JSON format.
     * Returns a Pair of [TvSettings] and optional friendly name String.
     */
    fun decode(payload: String): Pair<TvSettings, String?> {
        val clean = payload.trim()
        require(clean.isNotEmpty()) { "Empty TV config payload" }

        // 1. Compact format (tv1:...)
        if (clean.startsWith("tv1:")) {
            val rest = clean.substring(4)
            val host: String
            val mac: String
            val name: String?

            when {
                rest.contains("/") -> {
                    val parts = rest.split("/", limit = 3)
                    host = parts[0]
                    mac = if (parts.size > 1) canonicalMac(parts[1]) else ""
                    name = if (parts.size > 2) parts[2].ifBlank { null } else null
                }
                rest.contains("+") -> {
                    val parts = rest.split("+", limit = 3)
                    host = parts[0]
                    mac = if (parts.size > 1) canonicalMac(parts[1]) else ""
                    name = if (parts.size > 2) parts[2].ifBlank { null } else null
                }
                rest.contains(";") -> {
                    val parts = rest.split(";", limit = 3)
                    host = parts[0]
                    mac = if (parts.size > 1) canonicalMac(parts[1]) else ""
                    name = if (parts.size > 2) parts[2].ifBlank { null } else null
                }
                rest.contains(".") -> {
                    val parts = rest.split(".")
                    var macIdx = -1
                    for (i in parts.indices) {
                        val cleaned = rawCompactMac(parts[i])
                        if (cleaned.length == 12 && parts[i].length == 12) {
                            macIdx = i
                            break
                        }
                    }
                    if (macIdx > 0) {
                        host = parts.subList(0, macIdx).joinToString(".")
                        mac = canonicalMac(parts[macIdx])
                        name = if (macIdx + 1 < parts.size) parts.subList(macIdx + 1, parts.size).joinToString(".").ifBlank { null } else null
                    } else if (parts.size == 2) {
                        host = parts[0]
                        mac = canonicalMac(parts[1])
                        name = null
                    } else {
                        throw IllegalArgumentException("Invalid tv1 dot format: cannot distinguish host and mac")
                    }
                }
                else -> throw IllegalArgumentException("Invalid tv1 format: missing delimiter")
            }

            require(host.isNotBlank() || mac.isNotBlank()) { "TV config payload has empty host and mac" }
            return TvSettings(host = host, mac = mac) to name
        }

        // 2. Deep link URI (smarthome://tv?...)
        if (clean.startsWith("smarthome://tv")) {
            val uri = URI(clean)
            val query = uri.rawQuery.orEmpty()
            val params = query.split("&").associate { param ->
                val parts = param.split("=", limit = 2)
                val key = parts[0]
                val value = if (parts.size > 1) URLDecoder.decode(parts[1], "UTF-8") else ""
                key to value
            }
            val host = params["h"] ?: params["host"] ?: ""
            val mac = canonicalMac(params["m"] ?: params["mac"] ?: "")
            val wifiMac = canonicalMac(params["w"] ?: params["wifiMac"] ?: "").ifBlank { null }
            val wiredMac = canonicalMac(params["r"] ?: params["wiredMac"] ?: "").ifBlank { null }
            val name = (params["n"] ?: params["name"])?.ifBlank { null }

            require(host.isNotBlank() || mac.isNotBlank()) { "TV deep link has empty host and mac" }
            return TvSettings(host = host, mac = mac, wifiMac = wifiMac, wiredMac = wiredMac) to name
        }

        // 3. JSON envelope
        return try {
            val json = JSONObject(clean)
            val host = json.optString("host", "")
            val mac = canonicalMac(json.optString("mac", ""))
            val wifiMac = canonicalMac(json.optString("wifiMac", "")).ifBlank { null }
            val wiredMac = canonicalMac(json.optString("wiredMac", "")).ifBlank { null }
            val name = if (json.has("name")) json.getString("name").ifBlank { null } else null
            require(host.isNotBlank() || mac.isNotBlank()) { "JSON TV config has empty host and mac" }
            TvSettings(host = host, mac = mac, wifiMac = wifiMac, wiredMac = wiredMac) to name
        } catch (e: Exception) {
            throw IllegalArgumentException("Unrecognized TV config payload format: $clean", e)
        }
    }

    /**
     * Formats MAC into uppercase colon-delimited format (XX:XX:XX:XX:XX:XX).
     */
    fun canonicalMac(raw: String): String {
        val trimmed = raw.trim()
        if (trimmed.isEmpty()) return ""
        val hexOnly = trimmed.replace(Regex("[^a-fA-F0-9]"), "").uppercase()
        if (hexOnly.length == 12) {
            return hexOnly.chunked(2).joinToString(":")
        }
        return trimmed
    }

    /**
     * Extracts 12-char uppercase hex string.
     */
    fun rawCompactMac(raw: String): String {
        return raw.trim().replace(Regex("[^a-fA-F0-9]"), "").uppercase()
    }
}
