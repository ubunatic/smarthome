package com.ubunatic.smarthome.app

import android.os.Bundle
import com.google.zxing.BarcodeFormat
import com.google.zxing.DecodeHintType
import com.google.zxing.client.android.Intents
import com.journeyapps.barcodescanner.CaptureActivity
import com.journeyapps.barcodescanner.DecoratedBarcodeView
import com.journeyapps.barcodescanner.DefaultDecoderFactory
import com.journeyapps.barcodescanner.camera.CameraSettings

/** QR scanner host whose manifest orientation follows the activity that launched it and configures autofocus & recognition stability. */
class FritzQrCaptureActivity : CaptureActivity() {

    private lateinit var barcodeScannerView: DecoratedBarcodeView

    override fun initializeContent(): DecoratedBarcodeView {
        barcodeScannerView = super.initializeContent()
        return barcodeScannerView
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)

        val cameraSettings = barcodeScannerView.cameraSettings ?: CameraSettings()
        cameraSettings.apply {
            isAutoFocusEnabled = true
            isContinuousFocusEnabled = true
            isExposureEnabled = true
            isMeteringEnabled = true
            isBarcodeSceneModeEnabled = true
            isAutoTorchEnabled = false
            focusMode = CameraSettings.FocusMode.CONTINUOUS
        }
        barcodeScannerView.cameraSettings = cameraSettings

        val hints = mapOf<DecodeHintType, Any>(
            DecodeHintType.TRY_HARDER to java.lang.Boolean.TRUE,
            DecodeHintType.POSSIBLE_FORMATS to listOf(BarcodeFormat.QR_CODE),
            DecodeHintType.CHARACTER_SET to "UTF-8",
        )
        barcodeScannerView.decoderFactory = DefaultDecoderFactory(
            listOf(BarcodeFormat.QR_CODE),
            hints,
            "UTF-8",
            Intents.Scan.MIXED_SCAN,
        )
    }
}

