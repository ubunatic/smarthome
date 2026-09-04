package com.ubunatic.smarthome.core

import org.json.JSONObject
import org.junit.jupiter.api.Test
import java.time.LocalDate
import java.util.Base64
import javax.crypto.Cipher
import javax.crypto.SecretKeyFactory
import javax.crypto.spec.GCMParameterSpec
import javax.crypto.spec.PBEKeySpec
import javax.crypto.spec.SecretKeySpec
import kotlin.test.assertEquals
import kotlin.test.assertFailsWith
import kotlin.test.assertFalse
import kotlin.test.assertTrue

class FritzCredentialsQrCodecTest {
    private val credentials = FritzCredentials(
        host = "fritz.box",
        port = 49443,
        username = "household-user",
        password = "correct horse battery staple",
    )
    private val day = LocalDate.of(2026, 9, 3)

    @Test
    fun `round trips credentials without plaintext in payload`() {
        val payload = FritzCredentialsQrCodec.encrypt(credentials, "042731", APP_SECRET, day)

        assertTrue(payload.startsWith("sh1:20260903."))
        assertFalse(payload.contains(credentials.username))
        assertFalse(payload.contains(credentials.password))
        assertEquals(credentials, FritzCredentialsQrCodec.decrypt(payload, "042731", APP_SECRET, day))
    }

    @Test
    fun `decrypts legacy json payload`() {
        val salt = ByteArray(16) { 0x01 }
        val iv = ByteArray(12) { 0x02 }
        val keyMaterial = "042731:$APP_SECRET:$day".toCharArray()
        val spec = PBEKeySpec(keyMaterial, salt, 210_000, 256)
        val key = SecretKeySpec(SecretKeyFactory.getInstance("PBKDF2WithHmacSHA256").generateSecret(spec).encoded, "AES")
        val cipher = Cipher.getInstance("AES/GCM/NoPadding")
        cipher.init(Cipher.ENCRYPT_MODE, key, GCMParameterSpec(128, iv))
        cipher.updateAAD("com.ubunatic.smarthome.fritz-credentials|1|$day".toByteArray(Charsets.UTF_8))
        val plaintext = JSONObject()
            .put("host", credentials.host)
            .put("port", credentials.port)
            .put("username", credentials.username)
            .put("password", credentials.password)
            .toString()
            .toByteArray(Charsets.UTF_8)
        val ciphertext = cipher.doFinal(plaintext)
        val encoder = Base64.getUrlEncoder().withoutPadding()

        val legacyJson = JSONObject()
            .put("type", "com.ubunatic.smarthome.fritz-credentials")
            .put("version", 1)
            .put("day", day.toString())
            .put("salt", encoder.encodeToString(salt))
            .put("iv", encoder.encodeToString(iv))
            .put("ciphertext", encoder.encodeToString(ciphertext))
            .toString()

        val decrypted = FritzCredentialsQrCodec.decrypt(legacyJson, "042731", APP_SECRET, day)
        assertEquals(credentials, decrypted)
    }

    @Test
    fun `rejects wrong pairing code`() {
        val payload = FritzCredentialsQrCodec.encrypt(credentials, "042731", APP_SECRET, day)

        assertFailsWith<IllegalArgumentException> {
            FritzCredentialsQrCodec.decrypt(payload, "042732", APP_SECRET, day)
        }
    }

    @Test
    fun `rejects expired payload`() {
        val payload = FritzCredentialsQrCodec.encrypt(credentials, "042731", APP_SECRET, day)

        assertFailsWith<IllegalArgumentException> {
            FritzCredentialsQrCodec.decrypt(payload, "042731", APP_SECRET, day.plusDays(1))
        }
    }

    @Test
    fun `rejects tampered ciphertext`() {
        val payload = FritzCredentialsQrCodec.encrypt(credentials, "042731", APP_SECRET, day)
        val parts = payload.split(".")
        val tampered = "${parts[0]}.${parts[1]}.${parts[2]}.AAAA${parts[3].substring(4)}"

        assertFailsWith<IllegalArgumentException> {
            FritzCredentialsQrCodec.decrypt(tampered, "042731", APP_SECRET, day)
        }
    }

    @Test
    fun `rejects malformed sh1 payload`() {
        assertFailsWith<IllegalArgumentException> {
            FritzCredentialsQrCodec.decrypt("sh1:badformat", "042731", APP_SECRET, day)
        }
    }

    @Test
    fun `decrypts payload wrapped in deep link URIs`() {
        val payload = FritzCredentialsQrCodec.encrypt(credentials, "042731", APP_SECRET, day)

        // smarthome://pair?p=...
        val deepLinkPair = "smarthome://pair?p=$payload"
        assertEquals(credentials, FritzCredentialsQrCodec.decrypt(deepLinkPair, "042731", APP_SECRET, day))

        // smarthome://import?payload=...
        val deepLinkImport = "smarthome://import?payload=$payload"
        assertEquals(credentials, FritzCredentialsQrCodec.decrypt(deepLinkImport, "042731", APP_SECRET, day))
    }

    companion object {
        private const val APP_SECRET = "test-only-app-secret"
    }
}
