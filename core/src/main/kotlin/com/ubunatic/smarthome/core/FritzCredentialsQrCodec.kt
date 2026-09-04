package com.ubunatic.smarthome.core

import org.json.JSONObject
import java.security.GeneralSecurityException
import java.security.SecureRandom
import java.time.LocalDate
import java.util.Base64
import javax.crypto.Cipher
import javax.crypto.SecretKeyFactory
import javax.crypto.spec.GCMParameterSpec
import javax.crypto.spec.PBEKeySpec
import javax.crypto.spec.SecretKeySpec

/** Encrypts FRITZ!Box credentials for short-lived, PIN-protected QR transfer. */
object FritzCredentialsQrCodec {
    private const val TYPE = "com.ubunatic.smarthome.fritz-credentials"
    private const val VERSION = 1
    private const val KEY_BITS = 256
    private const val PBKDF2_ITERATIONS = 210_000
    private const val SALT_BYTES = 16
    private const val IV_BYTES = 12
    private const val GCM_TAG_BITS = 128
    private val pairingCodePattern = Regex("^[0-9]{6}$")

    fun encrypt(
        credentials: FritzCredentials,
        pairingCode: String,
        appSecret: String,
        day: LocalDate = LocalDate.now(),
        random: SecureRandom = SecureRandom(),
    ): String {
        requireValidPairingCode(pairingCode)
        require(appSecret.isNotEmpty()) { "App secret must not be empty" }

        val salt = ByteArray(SALT_BYTES).also(random::nextBytes)
        val iv = ByteArray(IV_BYTES).also(random::nextBytes)
        val cipher = Cipher.getInstance("AES/GCM/NoPadding")
        cipher.init(Cipher.ENCRYPT_MODE, deriveKey(pairingCode, appSecret, day, salt), GCMParameterSpec(GCM_TAG_BITS, iv))
        cipher.updateAAD(aad(day))
        val plaintext = JSONObject()
            .put("host", credentials.host)
            .put("port", credentials.port)
            .put("username", credentials.username)
            .put("password", credentials.password)
            .toString()
            .toByteArray(Charsets.UTF_8)
        val ciphertext = cipher.doFinal(plaintext)
        val compactDay = day.format(java.time.format.DateTimeFormatter.BASIC_ISO_DATE)

        return "sh1:$compactDay.${encode(salt)}.${encode(iv)}.${encode(ciphertext)}"
    }

    fun decrypt(
        payload: String,
        pairingCode: String,
        appSecret: String,
        today: LocalDate = LocalDate.now(),
    ): FritzCredentials {
        requireValidPairingCode(pairingCode)
        require(appSecret.isNotEmpty()) { "App secret must not be empty" }

        try {
            val day: LocalDate
            val saltStr: String
            val ivStr: String
            val ciphertextStr: String

            val cleanPayload = when {
                payload.startsWith("smarthome://pair?p=") -> payload.removePrefix("smarthome://pair?p=")
                payload.startsWith("smarthome://import?p=") -> payload.removePrefix("smarthome://import?p=")
                payload.startsWith("smarthome://pair?payload=") -> payload.removePrefix("smarthome://pair?payload=")
                payload.startsWith("smarthome://import?payload=") -> payload.removePrefix("smarthome://import?payload=")
                payload.startsWith("smarthome://") -> {
                    val uri = java.net.URI(payload)
                    val query = uri.rawQuery.orEmpty()
                    val params = query.split("&").associate { param ->
                        val parts = param.split("=", limit = 2)
                        parts[0] to (if (parts.size > 1) java.net.URLDecoder.decode(parts[1], "UTF-8") else "")
                    }
                    params["p"] ?: params["payload"] ?: payload
                }
                else -> payload
            }

            if (cleanPayload.startsWith("sh1:")) {
                val parts = cleanPayload.substring(4).split(".")
                require(parts.size == 4) { "Invalid sh1 payload format" }
                day = LocalDate.parse(parts[0], java.time.format.DateTimeFormatter.BASIC_ISO_DATE)
                saltStr = parts[1]
                ivStr = parts[2]
                ciphertextStr = parts[3]
            } else {
                val envelope = JSONObject(cleanPayload)
                require(envelope.getString("type") == TYPE) { "Not a Smarthome account QR code" }
                require(envelope.getInt("version") == VERSION) { "Unsupported account QR version" }
                day = LocalDate.parse(envelope.getString("day"))
                saltStr = envelope.getString("salt")
                ivStr = envelope.getString("iv")
                ciphertextStr = envelope.getString("ciphertext")
            }

            require(day == today) { "This account QR code has expired" }

            val salt = decode(saltStr).also { require(it.size == SALT_BYTES) }
            val iv = decode(ivStr).also { require(it.size == IV_BYTES) }
            val ciphertext = decode(ciphertextStr)
            val cipher = Cipher.getInstance("AES/GCM/NoPadding")
            cipher.init(Cipher.DECRYPT_MODE, deriveKey(pairingCode, appSecret, day, salt), GCMParameterSpec(GCM_TAG_BITS, iv))
            cipher.updateAAD(aad(day))
            val credentials = JSONObject(cipher.doFinal(ciphertext).toString(Charsets.UTF_8))
            val port = credentials.getInt("port")
            require(port in 1..65535) { "Invalid FRITZ!Box port" }
            return FritzCredentials(
                host = credentials.getString("host").also { require(it.isNotBlank()) },
                port = port,
                username = credentials.getString("username").also { require(it.isNotBlank()) },
                password = credentials.getString("password").also { require(it.isNotEmpty()) },
            )
        } catch (error: IllegalArgumentException) {
            throw error
        } catch (error: Exception) {
            throw IllegalArgumentException("The pairing code or account QR code is invalid", error)
        }
    }

    private fun deriveKey(pairingCode: String, appSecret: String, day: LocalDate, salt: ByteArray): SecretKeySpec {
        val keyMaterial = "$pairingCode:$appSecret:$day".toCharArray()
        val spec = PBEKeySpec(keyMaterial, salt, PBKDF2_ITERATIONS, KEY_BITS)
        return try {
            SecretKeySpec(SecretKeyFactory.getInstance("PBKDF2WithHmacSHA256").generateSecret(spec).encoded, "AES")
        } catch (error: GeneralSecurityException) {
            throw IllegalStateException("This device cannot protect account QR codes", error)
        } finally {
            spec.clearPassword()
            keyMaterial.fill('\u0000')
        }
    }

    private fun aad(day: LocalDate): ByteArray = "$TYPE|$VERSION|$day".toByteArray(Charsets.UTF_8)

    private fun requireValidPairingCode(pairingCode: String) {
        require(pairingCodePattern.matches(pairingCode)) { "Pairing code must contain exactly six digits" }
    }

    private fun encode(value: ByteArray): String = Base64.getUrlEncoder().withoutPadding().encodeToString(value)
    private fun decode(value: String): ByteArray = Base64.getUrlDecoder().decode(value)
}
