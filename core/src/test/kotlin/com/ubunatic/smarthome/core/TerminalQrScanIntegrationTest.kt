package com.ubunatic.smarthome.core

import com.google.zxing.BarcodeFormat
import com.google.zxing.BinaryBitmap
import com.google.zxing.DecodeHintType
import com.google.zxing.MultiFormatReader
import com.google.zxing.client.j2se.BufferedImageLuminanceSource
import com.google.zxing.common.GlobalHistogramBinarizer
import com.google.zxing.common.HybridBinarizer
import com.google.zxing.qrcode.QRCodeReader
import com.google.zxing.qrcode.QRCodeWriter
import org.junit.jupiter.api.Test
import org.junit.jupiter.params.ParameterizedTest
import org.junit.jupiter.params.provider.EnumSource
import java.time.LocalDate
import kotlin.test.assertEquals
import kotlin.test.assertNotNull

class TerminalQrScanIntegrationTest {

    private val credentials = FritzCredentials(
        host = "fritz.box",
        port = 49443,
        username = "admin-user",
        password = "secret-super-password-1234",
    )
    private val pairingPin = "741852"
    private val appSecret = "5bf87ba754224692a9f53bd1de90cc90d7c15db18e0b4224a68c943e73778fc1"
    private val today = LocalDate.of(2026, 9, 4)

    /**
     * Helper to encode a string payload to a 2D boolean module matrix using ZXing QRCodeWriter.
     */
    private fun encodePayloadToMatrix(payload: String): List<BooleanArray> {
        val writer = QRCodeWriter()
        val bitMatrix = writer.encode(
            payload,
            BarcodeFormat.QR_CODE,
            0,
            0,
            mapOf(com.google.zxing.EncodeHintType.MARGIN to 0)
        )
        val w = bitMatrix.width
        val h = bitMatrix.height
        return List(h) { y ->
            BooleanArray(w) { x ->
                bitMatrix.get(x, y)
            }
        }
    }

    @ParameterizedTest
    @EnumSource(TerminalQrRasterizer.Format::class)
    fun `end-to-end QR pipeline across all terminal formats with standard polarity`(format: TerminalQrRasterizer.Format) {
        // 1. Generate encrypted FRITZ!Box pairing payload
        val encryptedPayload = FritzCredentialsQrCodec.encrypt(
            credentials = credentials,
            pairingCode = pairingPin,
            appSecret = appSecret,
            day = today
        )

        // 2. Generate QR matrix
        val matrix = encodePayloadToMatrix(encryptedPayload)

        // 3. Render matrix to terminal characters (as Go internal/termqr does)
        val terminalLines = TerminalQrRasterizer.renderMatrix(
            matrix = matrix,
            format = format,
            invert = false,
            quietZone = 2
        )

        // 4. Rasterize terminal characters back into module bitmap
        val rasterizedModules = TerminalQrRasterizer.rasterizeTerminalTextToModules(
            lines = terminalLines,
            format = format,
            inverted = false
        )

        // 5. Convert modules to BufferedImage
        val image = TerminalQrRasterizer.modulesToBufferedImage(rasterizedModules, scale = 8, margin = 4)

        // 6. Scan with ZXing QRCodeReader (HybridBinarizer & GlobalHistogramBinarizer)
        val decodedText = TerminalQrRasterizer.scanQrImage(image)
        assertEquals(encryptedPayload, decodedText)

        // 7. Verify decoding and decrypting payload into FritzCredentials
        val decryptedCredentials = FritzCredentialsQrCodec.decrypt(
            payload = decodedText,
            pairingCode = pairingPin,
            appSecret = appSecret,
            today = today
        )
        assertEquals(credentials, decryptedCredentials)
    }

    @ParameterizedTest
    @EnumSource(TerminalQrRasterizer.Format::class)
    fun `end-to-end QR pipeline across all terminal formats with inverted polarity`(format: TerminalQrRasterizer.Format) {
        // Inverted mode: dark terminal background, QR dark modules rendered as spaces/background and light quiet zone as foreground
        val encryptedPayload = FritzCredentialsQrCodec.encrypt(
            credentials = credentials,
            pairingCode = pairingPin,
            appSecret = appSecret,
            day = today
        )

        val matrix = encodePayloadToMatrix(encryptedPayload)

        // Render inverted terminal characters
        val terminalLines = TerminalQrRasterizer.renderMatrix(
            matrix = matrix,
            format = format,
            invert = true,
            quietZone = 2
        )

        // Rasterize inverted terminal characters back into standard QR modules (inverted = true)
        val rasterizedModules = TerminalQrRasterizer.rasterizeTerminalTextToModules(
            lines = terminalLines,
            format = format,
            inverted = true
        )

        val image = TerminalQrRasterizer.modulesToBufferedImage(rasterizedModules, scale = 8, margin = 4)
        val decodedText = TerminalQrRasterizer.scanQrImage(image)
        assertEquals(encryptedPayload, decodedText)

        val decryptedCredentials = FritzCredentialsQrCodec.decrypt(
            payload = decodedText,
            pairingCode = pairingPin,
            appSecret = appSecret,
            today = today
        )
        assertEquals(credentials, decryptedCredentials)
    }

    @Test
    fun `scans TV config payload rendered with sextants and quadrants`() {
        val tvConfigPayload = """{"type":"smarthome_tv_config","version":1,"host":"192.0.2.120","mac":"02:00:00:00:00:02"}"""
        val matrix = encodePayloadToMatrix(tvConfigPayload)

        for (format in listOf(TerminalQrRasterizer.Format.SEXTANTS, TerminalQrRasterizer.Format.QUADRANTS, TerminalQrRasterizer.Format.HALF_BLOCKS)) {
            val lines = TerminalQrRasterizer.renderMatrix(matrix, format = format, invert = false, quietZone = 2)
            val rasterized = TerminalQrRasterizer.rasterizeTerminalTextToModules(lines, format = format, inverted = false)
            val img = TerminalQrRasterizer.modulesToBufferedImage(rasterized, scale = 6, margin = 2)
            val decoded = TerminalQrRasterizer.scanQrImage(img)
            assertEquals(tvConfigPayload, decoded)
            val (tvSettings, _) = TvConfigQrCodec.decode(decoded)
            assertEquals("192.0.2.120", tvSettings.host)
            assertEquals("02:00:00:00:00:02", tvSettings.mac)
        }
    }

    @Test
    fun `scans ultra-compact TV config format tv1 with all terminal formats`() {
        val tvSettings = TvSettings(host = "192.0.2.120", mac = "02:00:00:00:00:02")
        val compactPayload = TvConfigQrCodec.encodeCompact(tvSettings, "Living Room TV")
        assertEquals("tv1:192.0.2.120/02:00:00:00:00:02/Living Room TV", compactPayload)

        val matrix = encodePayloadToMatrix(compactPayload)

        for (format in listOf(TerminalQrRasterizer.Format.SEXTANTS, TerminalQrRasterizer.Format.QUADRANTS, TerminalQrRasterizer.Format.HALF_BLOCKS)) {
            val lines = TerminalQrRasterizer.renderMatrix(matrix, format = format, invert = false, quietZone = 2)
            val rasterized = TerminalQrRasterizer.rasterizeTerminalTextToModules(lines, format = format, inverted = false)
            val img = TerminalQrRasterizer.modulesToBufferedImage(rasterized, scale = 6, margin = 2)
            val decoded = TerminalQrRasterizer.scanQrImage(img)
            assertEquals(compactPayload, decoded)
            val (decodedSettings, decodedName) = TvConfigQrCodec.decode(decoded)
            assertEquals(tvSettings, decodedSettings)
            assertEquals("Living Room TV", decodedName)
        }
    }

    @Test
    fun `scans using MultiFormatReader with both HybridBinarizer and GlobalHistogramBinarizer`() {
        val payload = "http://192.0.2.1:49443"
        val matrix = encodePayloadToMatrix(payload)
        val lines = TerminalQrRasterizer.renderMatrix(matrix, format = TerminalQrRasterizer.Format.SEXTANTS, invert = false, quietZone = 2)
        val rasterized = TerminalQrRasterizer.rasterizeTerminalTextToModules(lines, format = TerminalQrRasterizer.Format.SEXTANTS, inverted = false)
        val img = TerminalQrRasterizer.modulesToBufferedImage(rasterized, scale = 10, margin = 4)

        val source = BufferedImageLuminanceSource(img)
        val hints = mapOf(
            DecodeHintType.TRY_HARDER to java.lang.Boolean.TRUE,
            DecodeHintType.POSSIBLE_FORMATS to listOf(BarcodeFormat.QR_CODE),
            DecodeHintType.CHARACTER_SET to "UTF-8",
        )

        // HybridBinarizer
        val hybridBitmap = BinaryBitmap(HybridBinarizer(source))
        val hybridResult = MultiFormatReader().decode(hybridBitmap, hints)
        assertEquals(payload, hybridResult.text)

        // GlobalHistogramBinarizer
        val histogramBitmap = BinaryBitmap(GlobalHistogramBinarizer(source))
        val histogramResult = MultiFormatReader().decode(histogramBitmap, hints)
        assertEquals(payload, histogramResult.text)
    }
}
