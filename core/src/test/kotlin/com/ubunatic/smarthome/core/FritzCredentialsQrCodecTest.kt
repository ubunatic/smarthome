package com.ubunatic.smarthome.core

import org.json.JSONObject
import org.junit.jupiter.api.Test
import java.time.LocalDate
import kotlin.test.assertEquals
import kotlin.test.assertFailsWith
import kotlin.test.assertFalse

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

        assertFalse(payload.contains(credentials.username))
        assertFalse(payload.contains(credentials.password))
        assertEquals(credentials, FritzCredentialsQrCodec.decrypt(payload, "042731", APP_SECRET, day))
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
        val payload = JSONObject(FritzCredentialsQrCodec.encrypt(credentials, "042731", APP_SECRET, day))
        payload.put("ciphertext", payload.getString("ciphertext").reversed())

        assertFailsWith<IllegalArgumentException> {
            FritzCredentialsQrCodec.decrypt(payload.toString(), "042731", APP_SECRET, day)
        }
    }

    companion object {
        private const val APP_SECRET = "test-only-app-secret"
    }
}
