package com.ubunatic.smarthome.app

import android.graphics.Color
import android.graphics.drawable.GradientDrawable
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.os.PersistableBundle
import android.view.Menu
import android.view.MenuItem
import android.view.WindowManager
import android.widget.Button
import android.widget.Toast
import androidx.appcompat.app.AlertDialog
import androidx.appcompat.app.AppCompatActivity
import androidx.lifecycle.lifecycleScope
import com.google.android.material.slider.Slider
import com.google.zxing.BarcodeFormat
import com.google.zxing.DecodeHintType
import com.google.zxing.client.android.Intents
import com.journeyapps.barcodescanner.BarcodeEncoder
import com.journeyapps.barcodescanner.ScanContract
import com.journeyapps.barcodescanner.ScanOptions
import android.content.ClipData
import android.content.ClipDescription
import android.content.ClipboardManager
import android.content.Context
import com.ubunatic.smarthome.app.databinding.ActivityMainBinding
import com.ubunatic.smarthome.app.databinding.DialogAboutBinding
import com.ubunatic.smarthome.app.databinding.DialogDiscoveredTvsBinding
import com.ubunatic.smarthome.app.databinding.DialogFritzQrBinding
import com.ubunatic.smarthome.app.databinding.DialogLicensesBinding
import com.ubunatic.smarthome.app.databinding.DialogPairingCodeBinding
import com.ubunatic.smarthome.app.databinding.DialogSettingsBinding
import com.ubunatic.smarthome.app.databinding.DialogTvQrBinding
import com.ubunatic.smarthome.app.databinding.ItemDiscoveredTvBinding
import androidx.appcompat.app.AppCompatDelegate
import com.ubunatic.smarthome.core.DiscoveredTv
import com.ubunatic.smarthome.core.AccentTheme
import com.ubunatic.smarthome.core.FritzBoxTr064Client
import com.ubunatic.smarthome.core.FritzCredentials
import com.ubunatic.smarthome.core.FritzCredentialsQrCodec
import com.ubunatic.smarthome.core.LaunchPoint
import com.ubunatic.smarthome.core.NightModePreference
import com.ubunatic.smarthome.core.recoverWithFuture
import com.ubunatic.smarthome.core.ThemeSettings
import com.ubunatic.smarthome.core.ThemeSettingsStore
import com.ubunatic.smarthome.core.TvConfigQrCodec
import com.ubunatic.smarthome.core.TvSettings
import com.ubunatic.smarthome.core.TvSettingsStore
import com.ubunatic.smarthome.core.WakeOnLan
import com.ubunatic.smarthome.core.WebOsTvClient
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import java.security.SecureRandom

/**
 * Phase 1 & 2 Home dashboard:
 * - Example TV card with an on/off pill and control buttons wired to [WebOsTvClient].
 * - TV Online Budget card wired to [FritzBoxTr064Client.addTicketTimeByIP].
 */
class MainActivity : AppCompatActivity() {

    private lateinit var binding: ActivityMainBinding
    private lateinit var tvClient: WebOsTvClient
    private lateinit var fritzClient: FritzBoxTr064Client
    private lateinit var fritzStore: EncryptedFritzCredentialsStore
    private lateinit var pinnedAppsStore: PinnedAppsStore
    private lateinit var tvSettingsStore: TvSettingsStore
    private lateinit var themeStore: ThemeSettingsStore
    private var scanStartedFromFirstRun = false

    enum class FritzManagedDevice {
        TV,
        PC
    }

    private var selectedFritzDevice: FritzManagedDevice = FritzManagedDevice.TV
    private val fritzDevicePrefs by lazy {
        getSharedPreferences("smarthome_fritz_device_prefs", Context.MODE_PRIVATE)
    }

    private val barcodeLauncher = registerForActivityResult(ScanContract()) { result ->
        val firstRun = scanStartedFromFirstRun
        scanStartedFromFirstRun = false
        val payload = result.contents
        if (payload == null) {
            if (firstRun && fritzStore.loadCredentials() == null) {
                showSettingsDialog(reopen = false)
            }
        } else {
            handleScannedPayload(payload, firstRun)
        }
    }

    private val pollHandler = Handler(Looper.getMainLooper())
    private val pollRunnable = object : Runnable {
        override fun run() {
            refreshFritzStatus(showFeedback = false)
            pollHandler.postDelayed(this, FRITZ_POLL_INTERVAL_MS)
        }
    }

    private var isUserTrackingVolume = false
    private val volumeDebounceHandler = Handler(Looper.getMainLooper())
    private var pendingVolumeRunnable: Runnable? = null

    private enum class TvState { ON, OFF, UNKNOWN }
    private var state = TvState.UNKNOWN

    override fun onCreate(savedInstanceState: Bundle?) {
        themeStore = ThemeSettingsStoreImpl(this)
        val currentTheme = themeStore.loadSettings()
        AppCompatDelegate.setDefaultNightMode(ThemeSettingsStoreImpl.toAppCompatNightMode(currentTheme.nightMode))
        setTheme(ThemeSettingsStoreImpl.toThemeResId(currentTheme.accentTheme))

        super.onCreate(savedInstanceState)
        binding = ActivityMainBinding.inflate(layoutInflater)
        setContentView(binding.root)
        setSupportActionBar(binding.toolbar)

        tvSettingsStore = TvSettingsStoreImpl(this)
        pinnedAppsStore = PinnedAppsStore(this)

        setupTvClient()
        setupFritzClient()

        render()
        renderPinnedApps()
        setupVolumeSlider()
        binding.turnOnButton.setOnClickListener { onTurnOnClicked() }
        binding.turnOffButton.setOnClickListener { onTurnOffClicked() }
        binding.playButton.setOnClickListener { onPlayClicked() }
        binding.pauseButton.setOnClickListener { onPauseClicked() }
        binding.volDownButton.setOnClickListener { onVolumeDownClicked() }
        binding.volUpButton.setOnClickListener { onVolumeUpClicked() }
        binding.addBonusTimeButton.setOnClickListener { onAddBonusTimeClicked() }
        binding.blockInternetButton.setOnClickListener { onBlockInternetClicked() }
        binding.unblockInternetButton.setOnClickListener { onUnblockInternetClicked() }
        binding.refreshBudgetButton.setOnClickListener { refreshFritzStatus(showFeedback = true) }

        val savedDevice = fritzDevicePrefs.getString(KEY_SELECTED_DEVICE, FritzManagedDevice.TV.name)
        selectedFritzDevice = try {
            FritzManagedDevice.valueOf(savedDevice ?: FritzManagedDevice.TV.name)
        } catch (_: Exception) {
            FritzManagedDevice.TV
        }
        if (selectedFritzDevice == FritzManagedDevice.PC) {
            binding.fritzDeviceToggleGroup.check(R.id.devicePcButton)
        } else {
            binding.fritzDeviceToggleGroup.check(R.id.deviceTvButton)
        }

        binding.fritzDeviceToggleGroup.addOnButtonCheckedListener { _, checkedId, isChecked ->
            if (isChecked) {
                val newDevice = if (checkedId == R.id.devicePcButton) {
                    FritzManagedDevice.PC
                } else {
                    FritzManagedDevice.TV
                }
                if (newDevice != selectedFritzDevice) {
                    selectedFritzDevice = newDevice
                    fritzDevicePrefs.edit().putString(KEY_SELECTED_DEVICE, selectedFritzDevice.name).apply()
                    refreshFritzStatus(showFeedback = true)
                }
            }
        }

        handleIntent(intent)
    }

    override fun onNewIntent(intent: android.content.Intent) {
        super.onNewIntent(intent)
        setIntent(intent)
        handleIntent(intent)
    }

    private fun handleIntent(intent: android.content.Intent?) {
        val uri = intent?.data ?: return
        val scheme = uri.scheme

        if (scheme == "smarthome") {
            intent.data = null
            val payload = uri.getQueryParameter("p")
                ?: uri.getQueryParameter("payload")
                ?: uri.toString()
            handleScannedPayload(payload, firstRun = false)
        }
    }

    private fun handleScannedPayload(payload: String, firstRun: Boolean) {
        val clean = payload.trim()
        if (clean.isBlank()) return

        if (isTvConfigPayload(clean)) {
            showImportTvConfigDialog(clean)
        } else {
            showPairingCodeDialog(clean, firstRun)
        }
    }

    private fun isTvConfigPayload(payload: String): Boolean {
        if (payload.startsWith("tv1:") || payload.startsWith("smarthome://tv")) {
            return true
        }
        if (payload.contains("\"type\":\"smarthome_tv_config\"") || payload.contains("\"smarthome_tv_config\"")) {
            return true
        }
        return false
    }

    private fun showImportTvConfigDialog(payload: String) {
        val (tvSettings, name) = try {
            TvConfigQrCodec.decode(payload)
        } catch (e: Exception) {
            Toast.makeText(this, e.message ?: "Invalid TV config QR code", Toast.LENGTH_LONG).show()
            return
        }

        val displayName = name ?: getString(R.string.tv_name)
        val message = getString(R.string.tv_import_message, displayName, tvSettings.host, tvSettings.mac)

        AlertDialog.Builder(this)
            .setTitle(R.string.tv_import_title)
            .setMessage(message)
            .setPositiveButton(R.string.tv_import_apply) { _, _ ->
                // A compact QR carries only the primary MAC. Keep the discovered Wi-Fi/wired MACs
                // when the import is for the same TV, so they are not erased.
                val existing = tvSettingsStore.loadSettings()
                val sameTv = existing.host.isNotBlank() && existing.host == tvSettings.host
                tvSettingsStore.saveSettings(
                    if (sameTv) {
                        tvSettings.copy(
                            wifiMac = tvSettings.wifiMac ?: existing.wifiMac,
                            wiredMac = tvSettings.wiredMac ?: existing.wiredMac,
                        )
                    } else {
                        tvSettings
                    },
                )
                setupTvClient()
                Toast.makeText(this, R.string.tv_import_success, Toast.LENGTH_SHORT).show()
            }
            .setNegativeButton(android.R.string.cancel, null)
            .show()
    }

    override fun onResume() {
        super.onResume()
        refreshTvVolume()
        refreshNowPlaying()
        refreshFritzStatus(showFeedback = false)
        pollHandler.removeCallbacks(pollRunnable)
        pollHandler.postDelayed(pollRunnable, FRITZ_POLL_INTERVAL_MS)
    }

    override fun onPause() {
        super.onPause()
        pollHandler.removeCallbacks(pollRunnable)
    }

    override fun onCreateOptionsMenu(menu: Menu): Boolean {
        menuInflater.inflate(R.menu.main_menu, menu)
        return true
    }

    override fun onOptionsItemSelected(item: MenuItem): Boolean {
        when (item.itemId) {
            R.id.action_settings -> {
                showSettingsDialog(reopen = true)
                return true
            }
            R.id.action_manage_apps -> {
                showPinnedAppsDialog()
                return true
            }
            R.id.action_share_tv_config -> {
                showTvConfigQr()
                return true
            }
            R.id.action_share_fritz_account -> {
                confirmShareFritzAccount()
                return true
            }
            R.id.action_scan_fritz_account -> {
                startQrScan(firstRun = false)
                return true
            }
            R.id.action_about -> {
                showAboutDialog()
                return true
            }
        }
        return super.onOptionsItemSelected(item)
    }

    private fun setupTvClient() {
        val settings = tvSettingsStore.loadSettings()
        val host = settings.host.ifBlank { "tv.local" }
        tvClient = WebOsTvClient(host = host, keyStore = EncryptedClientKeyStore(this))
        refreshTvVolume()
        refreshNowPlaying()
    }

    private fun setupFritzClient() {
        fritzStore = EncryptedFritzCredentialsStore(this)
        val creds = fritzStore.loadCredentials()

        applyFritzCredentials(
            creds ?: FritzCredentials(host = FritzBoxTr064Client.DEFAULT_HOST, port = FritzBoxTr064Client.DEFAULT_PORT, username = "", password = ""),
        )

        if (creds == null) {
            showSettingsDialog(reopen = false)
        }
    }

    private fun applyFritzCredentials(creds: FritzCredentials) {
        fritzClient = FritzBoxTr064Client(
            host = creds.host,
            port = creds.port,
            username = creds.username,
            password = creds.password,
        )
    }

    private fun showSettingsDialog(reopen: Boolean) {
        val dialogBinding = DialogSettingsBinding.inflate(layoutInflater)
        val currentTv = tvSettingsStore.loadSettings()
        val currentFritz = fritzStore.loadCredentials()
        val currentTheme = themeStore.loadSettings()

        dialogBinding.tvHostInput.setText(currentTv.host)
        dialogBinding.tvMacInput.setText(currentTv.mac)
        dialogBinding.fritzHostInput.setText(currentFritz?.host ?: FritzBoxTr064Client.DEFAULT_HOST)
        dialogBinding.fritzUsernameInput.setText(currentFritz?.username.orEmpty())

        when (currentTheme.nightMode) {
            NightModePreference.SYSTEM -> dialogBinding.radioNightModeSystem.isChecked = true
            NightModePreference.DARK -> dialogBinding.radioNightModeDark.isChecked = true
            NightModePreference.LIGHT -> dialogBinding.radioNightModeLight.isChecked = true
        }

        when (currentTheme.accentTheme) {
            AccentTheme.DEFAULT -> dialogBinding.chipAccentTeal.isChecked = true
            AccentTheme.OCEAN -> dialogBinding.chipAccentOcean.isChecked = true
            AccentTheme.EMERALD -> dialogBinding.chipAccentEmerald.isChecked = true
            AccentTheme.AMBER -> dialogBinding.chipAccentAmber.isChecked = true
            AccentTheme.PURPLE -> dialogBinding.chipAccentPurple.isChecked = true
        }

        var selectedWifiMac: String? = currentTv.wifiMac
        var selectedWiredMac: String? = currentTv.wiredMac

        dialogBinding.btnShareTv.setOnClickListener {
            val tvHost = dialogBinding.tvHostInput.text.toString().trim()
            val tvMac = dialogBinding.tvMacInput.text.toString().trim()
            if (tvHost.isBlank() && tvMac.isBlank()) {
                Toast.makeText(this, R.string.tv_share_missing_settings, Toast.LENGTH_SHORT).show()
            } else {
                showTvConfigQrFor(
                    TvSettings(
                        host = tvHost,
                        mac = tvMac,
                        wifiMac = selectedWifiMac,
                        wiredMac = selectedWiredMac,
                    ),
                )
            }
        }

        var lastDiscoveredTvs: List<DiscoveredTv> = emptyList()

        dialogBinding.tvDiscoverStatusLayout.setOnClickListener {
            if (lastDiscoveredTvs.isNotEmpty()) {
                showDiscoveredTvsDialog(lastDiscoveredTvs, dialogBinding) { tv ->
                    selectedWifiMac = tv.wifiMac
                    selectedWiredMac = tv.wiredMac
                }
            }
        }

        dialogBinding.btnDiscoverTv.setOnClickListener {
            dialogBinding.btnDiscoverTv.isEnabled = false
            dialogBinding.tvDiscoverProgress.visibility = android.view.View.VISIBLE
            dialogBinding.tvDiscoverStatus.text = getString(R.string.discovering_tv)

            val wifiManager = applicationContext.getSystemService(WIFI_SERVICE) as? android.net.wifi.WifiManager
            val multicastLock = wifiManager?.createMulticastLock("SmarthomeTvDiscovery")?.apply {
                setReferenceCounted(true)
                acquire()
            }

            val discoveryClient = com.ubunatic.smarthome.core.TvDiscoveryClient(keyStore = EncryptedClientKeyStore(this))
            discoveryClient.discover(timeoutMs = 3000L, resolveMac = true).whenComplete { tvs, error ->
                runOnUiThread {
                    multicastLock?.let { if (it.isHeld) it.release() }
                    dialogBinding.btnDiscoverTv.isEnabled = true
                    dialogBinding.tvDiscoverProgress.visibility = android.view.View.GONE

                    if (error != null || tvs.isNullOrEmpty()) {
                        lastDiscoveredTvs = emptyList()
                        dialogBinding.tvDiscoverStatus.text = getString(R.string.no_tv_discovered)
                        Toast.makeText(this, R.string.no_tv_discovered, Toast.LENGTH_SHORT).show()
                    } else {
                        lastDiscoveredTvs = tvs
                        if (tvs.size == 1) {
                            val tv = tvs[0]
                            selectedWifiMac = tv.wifiMac
                            selectedWiredMac = tv.wiredMac
                            dialogBinding.tvHostInput.setText(tv.host)
                            if (!tv.mac.isNullOrBlank()) {
                                dialogBinding.tvMacInput.setText(tv.mac)
                            }
                            dialogBinding.tvDiscoverStatus.text = getString(R.string.tv_discovered, tv.name, tv.host)
                            Toast.makeText(this, getString(R.string.tv_discovered, tv.name, tv.host), Toast.LENGTH_SHORT).show()
                        } else {
                            dialogBinding.tvDiscoverStatus.text = getString(R.string.tvs_discovered, tvs.size)
                        }
                        showDiscoveredTvsDialog(tvs, dialogBinding) { tv ->
                            selectedWifiMac = tv.wifiMac
                            selectedWiredMac = tv.wiredMac
                        }
                    }
                }
            }
        }

        AlertDialog.Builder(this)
            .setTitle(getString(R.string.settings_title))
            .setView(dialogBinding.root)
            .setCancelable(reopen)
            .setPositiveButton(getString(R.string.fritz_credentials_save)) { _, _ ->
                val newTvHost = dialogBinding.tvHostInput.text.toString().trim()
                val newTvMac = dialogBinding.tvMacInput.text.toString().trim()
                tvSettingsStore.saveSettings(
                    TvSettings(
                        host = newTvHost,
                        mac = newTvMac,
                        wifiMac = selectedWifiMac,
                        wiredMac = selectedWiredMac,
                    ),
                )
                setupTvClient()

                val fritzHost = dialogBinding.fritzHostInput.text.toString().trim().ifBlank { FritzBoxTr064Client.DEFAULT_HOST }
                val username = dialogBinding.fritzUsernameInput.text.toString().trim()
                val passwordInput = dialogBinding.fritzPasswordInput.text.toString()
                val password = if (passwordInput.isNotEmpty()) passwordInput else currentFritz?.password.orEmpty()
                val creds = FritzCredentials(
                    host = fritzHost,
                    port = currentFritz?.port ?: FritzBoxTr064Client.DEFAULT_PORT,
                    username = username,
                    password = password,
                )
                fritzStore.saveCredentials(creds)
                applyFritzCredentials(creds)
                refreshFritzStatus(showFeedback = false)

                val selectedNightMode = when {
                    dialogBinding.radioNightModeDark.isChecked -> NightModePreference.DARK
                    dialogBinding.radioNightModeLight.isChecked -> NightModePreference.LIGHT
                    else -> NightModePreference.SYSTEM
                }

                val selectedAccent = when {
                    dialogBinding.chipAccentOcean.isChecked -> AccentTheme.OCEAN
                    dialogBinding.chipAccentEmerald.isChecked -> AccentTheme.EMERALD
                    dialogBinding.chipAccentAmber.isChecked -> AccentTheme.AMBER
                    dialogBinding.chipAccentPurple.isChecked -> AccentTheme.PURPLE
                    else -> AccentTheme.DEFAULT
                }

                val themeChanged = selectedNightMode != currentTheme.nightMode || selectedAccent != currentTheme.accentTheme
                if (themeChanged) {
                    val updatedTheme = ThemeSettings(nightMode = selectedNightMode, accentTheme = selectedAccent)
                    themeStore.saveSettings(updatedTheme)
                    AppCompatDelegate.setDefaultNightMode(ThemeSettingsStoreImpl.toAppCompatNightMode(selectedNightMode))
                    recreate()
                }

                Toast.makeText(this, R.string.settings_saved, Toast.LENGTH_SHORT).show()
            }
            .setNeutralButton(R.string.fritz_credentials_scan) { _, _ ->
                startQrScan(firstRun = !reopen)
            }
            .apply { if (reopen) setNegativeButton(android.R.string.cancel, null) }
            .show()
    }

    private fun showTvConfigQr() {
        val currentTv = tvSettingsStore.loadSettings()
        if (currentTv.host.isBlank() && currentTv.mac.isBlank()) {
            Toast.makeText(this, R.string.tv_share_missing_settings, Toast.LENGTH_LONG).show()
            return
        }
        showTvConfigQrFor(currentTv)
    }

    private fun showTvConfigQrFor(settings: TvSettings) {
        // Compact tv1 carries only the primary MAC. Use the URI form when discovered
        // Wi-Fi/wired MACs exist, so both travel with the QR code.
        val hasDiscoveredMacs = !settings.wifiMac.isNullOrBlank() || !settings.wiredMac.isNullOrBlank()
        val payload = if (hasDiscoveredMacs) {
            TvConfigQrCodec.encodeUri(settings)
        } else {
            TvConfigQrCodec.encodeCompact(settings)
        }
        val qrBitmap = BarcodeEncoder().encodeBitmap(payload, BarcodeFormat.QR_CODE, QR_SIZE_PX, QR_SIZE_PX)
        val dialogBinding = DialogTvQrBinding.inflate(layoutInflater).apply {
            tvQrImage.setImageBitmap(qrBitmap)
            tvQrDetails.text = "Host: ${settings.host}\nMAC: ${settings.mac}"
        }
        val dialog = AlertDialog.Builder(this)
            .setTitle(R.string.tv_share_title)
            .setView(dialogBinding.root)
            .setPositiveButton(android.R.string.ok, null)
            .create()
        dialog.setOnDismissListener {
            dialogBinding.tvQrImage.setImageDrawable(null)
            if (!qrBitmap.isRecycled) qrBitmap.recycle()
        }
        dialog.show()
    }

    private fun showDiscoveredTvsDialog(
        tvs: List<DiscoveredTv>,
        dialogBinding: DialogSettingsBinding,
        onSelect: ((DiscoveredTv) -> Unit)? = null,
    ) {
        val listBinding = DialogDiscoveredTvsBinding.inflate(layoutInflater)
        var dialog: AlertDialog? = null

        for (tv in tvs) {
            val itemBinding = ItemDiscoveredTvBinding.inflate(
                layoutInflater,
                listBinding.discoveredTvsContainer,
                false
            )
            itemBinding.tvDeviceName.text = tv.name
            if (!tv.modelName.isNullOrBlank()) {
                itemBinding.tvDeviceModel.text = tv.modelName
                itemBinding.tvDeviceModel.visibility = android.view.View.VISIBLE
            } else {
                itemBinding.tvDeviceModel.visibility = android.view.View.GONE
            }

            itemBinding.tvDeviceHost.text = tv.host
            itemBinding.btnCopyHost.setOnClickListener {
                copyToClipboard("TV Host", tv.host, getString(R.string.copied_host_to_clipboard))
            }
            itemBinding.rowHost.setOnLongClickListener {
                copyToClipboard("TV Host", tv.host, getString(R.string.copied_host_to_clipboard))
                true
            }

            val mac = tv.mac
            if (!mac.isNullOrBlank()) {
                itemBinding.tvDeviceMac.text = mac
                itemBinding.btnCopyMac.visibility = android.view.View.VISIBLE
                itemBinding.btnCopyMac.setOnClickListener {
                    copyToClipboard("TV MAC", mac, getString(R.string.copied_mac_to_clipboard))
                }
                itemBinding.rowMac.setOnLongClickListener {
                    copyToClipboard("TV MAC", mac, getString(R.string.copied_mac_to_clipboard))
                    true
                }
            } else {
                itemBinding.tvDeviceMac.text = getString(R.string.tv_device_mac_unavailable)
                itemBinding.btnCopyMac.visibility = android.view.View.GONE
                itemBinding.rowMac.setOnLongClickListener(null)
            }

            val selectTvAction = {
                dialogBinding.tvHostInput.setText(tv.host)
                if (!tv.mac.isNullOrBlank()) {
                    dialogBinding.tvMacInput.setText(tv.mac)
                }
                dialogBinding.tvDiscoverStatus.text = getString(R.string.tv_discovered, tv.name, tv.host)
                Toast.makeText(this, getString(R.string.tv_device_applied, tv.name, tv.host), Toast.LENGTH_SHORT).show()
                onSelect?.invoke(tv)
                dialog?.dismiss()
            }

            itemBinding.btnUseTv.setOnClickListener { selectTvAction() }
            itemBinding.root.setOnClickListener { selectTvAction() }

            listBinding.discoveredTvsContainer.addView(itemBinding.root)
        }

        dialog = AlertDialog.Builder(this)
            .setTitle(R.string.discovered_tvs_title)
            .setView(listBinding.root)
            .setNegativeButton(android.R.string.cancel, null)
            .show()
    }

    private fun copyToClipboard(label: String, text: String, toastMessage: String) {
        val clipboard = getSystemService(CLIPBOARD_SERVICE) as? ClipboardManager
        val clip = ClipData.newPlainText(label, text)
        clipboard?.setPrimaryClip(clip)
        Toast.makeText(this, toastMessage, Toast.LENGTH_SHORT).show()
    }

    /** Copies text that the system should hide from clipboard previews. */
    private fun copySensitiveToClipboard(label: String, text: String) {
        val clip = ClipData.newPlainText(label, text)
        clip.description.extras = PersistableBundle().apply {
            putBoolean(ClipDescription.EXTRA_IS_SENSITIVE, true)
        }
        (getSystemService(CLIPBOARD_SERVICE) as? ClipboardManager)?.setPrimaryClip(clip)
    }

    private fun confirmShareFritzAccount() {
        if (fritzStore.loadCredentials() == null) {
            Toast.makeText(this, R.string.fritz_share_missing_credentials, Toast.LENGTH_LONG).show()
            return
        }
        AlertDialog.Builder(this)
            .setTitle(R.string.fritz_share_warning_title)
            .setMessage(R.string.fritz_share_warning_message)
            .setPositiveButton(R.string.fritz_share_continue) { _, _ -> showFritzAccountQr() }
            .setNegativeButton(android.R.string.cancel, null)
            .show()
    }

    private fun showAboutDialog() {
        val dialogBinding = DialogAboutBinding.inflate(layoutInflater).apply {
            aboutVersion.text = getString(R.string.about_version, BuildConfig.VERSION_NAME, BuildConfig.VERSION_CODE)
            aboutLicensesButton.setOnClickListener { showLicensesDialog() }
        }
        AlertDialog.Builder(this)
            .setTitle(R.string.about_title)
            .setView(dialogBinding.root)
            .setPositiveButton(android.R.string.ok, null)
            .show()
    }

    private fun showLicensesDialog() {
        val dialogBinding = DialogLicensesBinding.inflate(layoutInflater)
        AlertDialog.Builder(this)
            .setTitle(R.string.licenses_title)
            .setView(dialogBinding.root)
            .setPositiveButton(android.R.string.ok, null)
            .show()
    }

    private fun showFritzAccountQr() {
        val credentials = fritzStore.loadCredentials() ?: return
        val pairingCode = SecureRandom().nextInt(1_000_000).toString().padStart(6, '0')
        val payload = FritzCredentialsQrCodec.encrypt(credentials, pairingCode, QR_PAIRING_APP_SECRET)
        val qrBitmap = BarcodeEncoder().encodeBitmap(payload, BarcodeFormat.QR_CODE, QR_SIZE_PX, QR_SIZE_PX)
        val dialogBinding = DialogFritzQrBinding.inflate(layoutInflater).apply {
            fritzQrImage.setImageBitmap(qrBitmap)
            fritzPairingCode.text = pairingCode
        }
        val dialog = AlertDialog.Builder(this)
            .setTitle(R.string.fritz_qr_title)
            .setView(dialogBinding.root)
            .setPositiveButton(R.string.fritz_qr_scanned, null)
            .setNegativeButton(android.R.string.cancel, null)
            .setNeutralButton(R.string.fritz_qr_copy, null)
            .create()
        val timeout = Runnable { dialog.dismiss() }
        dialog.setOnShowListener {
            window.addFlags(WindowManager.LayoutParams.FLAG_SECURE)
            // Set here rather than on the builder so that copying keeps the dialog open.
            dialog.getButton(AlertDialog.BUTTON_NEUTRAL).setOnClickListener {
                copySensitiveToClipboard(getString(R.string.fritz_qr_title), payload)
                Toast.makeText(this, R.string.fritz_qr_copied, Toast.LENGTH_LONG).show()
            }
            dialog.getButton(AlertDialog.BUTTON_POSITIVE).setOnClickListener {
                dialog.getButton(AlertDialog.BUTTON_NEUTRAL).visibility = android.view.View.GONE
                dialogBinding.fritzQrImage.setImageDrawable(null)
                qrBitmap.recycle()
                dialogBinding.fritzQrImage.visibility = android.view.View.GONE
                dialogBinding.fritzPairingInfo.visibility = android.view.View.VISIBLE
                dialog.setTitle(R.string.fritz_pairing_info_title)
                dialog.getButton(AlertDialog.BUTTON_POSITIVE).visibility = android.view.View.GONE
                pollHandler.postDelayed(timeout, PAIRING_CODE_TIMEOUT_MS)
            }
        }
        dialog.setOnDismissListener {
            pollHandler.removeCallbacks(timeout)
            window.clearFlags(WindowManager.LayoutParams.FLAG_SECURE)
            dialogBinding.fritzQrImage.setImageDrawable(null)
            if (!qrBitmap.isRecycled) qrBitmap.recycle()
        }
        dialog.show()
    }

    private fun startQrScan(firstRun: Boolean) {
        scanStartedFromFirstRun = firstRun
        barcodeLauncher.launch(
            ScanOptions()
                .setCaptureActivity(FritzQrCaptureActivity::class.java)
                .setDesiredBarcodeFormats(ScanOptions.QR_CODE)
                .setPrompt(getString(R.string.fritz_scan_prompt))
                .setBeepEnabled(false)
                .setBarcodeImageEnabled(false)
                .setOrientationLocked(true)
                .addExtra(Intents.Scan.SCAN_TYPE, Intents.Scan.MIXED_SCAN)
                .addExtra(DecodeHintType.TRY_HARDER.name, true),
        )
    }

    private fun showPairingCodeDialog(payload: String, firstRun: Boolean) {
        val dialogBinding = DialogPairingCodeBinding.inflate(layoutInflater)
        val dialog = AlertDialog.Builder(this)
            .setTitle(R.string.fritz_pairing_code_title)
            .setMessage(R.string.fritz_pairing_code_message)
            .setView(dialogBinding.root)
            .setCancelable(!firstRun)
            .setPositiveButton(R.string.fritz_import_account, null)
            .setNegativeButton(
                if (firstRun) R.string.fritz_enter_manually else android.R.string.cancel,
            ) { _, _ ->
                if (firstRun) showSettingsDialog(reopen = false)
            }
            .create()

        dialog.setOnShowListener {
            dialog.getButton(AlertDialog.BUTTON_POSITIVE).setOnClickListener {
                val pairingCode = dialogBinding.fritzPairingCodeInput.text?.toString().orEmpty()
                if (pairingCode.length != 6) {
                    dialogBinding.fritzPairingCodeLayout.error = getString(R.string.fritz_pairing_code_invalid)
                    return@setOnClickListener
                }
                dialogBinding.fritzPairingCodeLayout.error = null
                dialog.getButton(AlertDialog.BUTTON_POSITIVE).isEnabled = false
                lifecycleScope.launch {
                    val imported = withContext(Dispatchers.Default) {
                        runCatching {
                            FritzCredentialsQrCodec.decrypt(payload, pairingCode, QR_PAIRING_APP_SECRET)
                        }
                    }
                    imported.onSuccess { credentials ->
                        fritzStore.saveCredentials(credentials)
                        applyFritzCredentials(credentials)
                        refreshFritzStatus(showFeedback = false)
                        dialog.dismiss()
                        Toast.makeText(this@MainActivity, R.string.fritz_import_success, Toast.LENGTH_LONG).show()
                    }.onFailure { error ->
                        dialogBinding.fritzPairingCodeLayout.error = getString(
                            R.string.fritz_import_failed,
                            error.message ?: getString(R.string.fritz_import_invalid),
                        )
                        dialog.getButton(AlertDialog.BUTTON_POSITIVE).isEnabled = true
                    }
                }
            }
        }
        dialog.show()
    }

    private fun getTargetTvHost(): String = tvSettingsStore.loadSettings().host.ifBlank { "tv.local" }
    private fun getTargetTvMac(): String = tvSettingsStore.loadSettings().mac

    private fun getSelectedTargetHost(): String {
        return when (selectedFritzDevice) {
            FritzManagedDevice.TV -> getTargetTvHost()
            FritzManagedDevice.PC -> fritzDevicePrefs.getString(KEY_EXAMPLE_PC_IP, "") ?: ""
        }
    }

    private fun getSelectedTargetMac(): String {
        return when (selectedFritzDevice) {
            FritzManagedDevice.TV -> getTargetTvMac()
            FritzManagedDevice.PC -> fritzDevicePrefs.getString(KEY_EXAMPLE_PC_MAC, "") ?: ""
        }
    }

    private fun getSelectedDeviceLabel(): String {
        return when (selectedFritzDevice) {
            FritzManagedDevice.TV -> getString(R.string.device_tv)
            FritzManagedDevice.PC -> "example-pc"
        }
    }

    private fun refreshFritzStatus(showFeedback: Boolean = false) {
        if (showFeedback) {
            binding.refreshBudgetButton.isEnabled = false
            binding.fritzActionStatusText.text = getString(R.string.refreshing_budget)
        }
        val targetHost = getSelectedTargetHost()
        val targetMac = getSelectedTargetMac()
        val deviceLabel = getSelectedDeviceLabel()
        android.util.Log.d("SmarthomeFritz", "refreshFritzStatus for $deviceLabel: host=$targetHost, mac=$targetMac")

        val future = if (targetMac.isNotBlank()) {
            fritzClient.getHostEntryByMAC(targetMac).thenApply { (entry, _) -> entry }
                .recoverWithFuture { _ -> fritzClient.getHostEntryByIP(targetHost) }
        } else {
            fritzClient.getHostEntryByIP(targetHost)
        }

        future.whenComplete { entry, error ->
            runOnUiThread {
                if (showFeedback) {
                    binding.refreshBudgetButton.isEnabled = true
                    binding.fritzActionStatusText.text = ""
                }
                if (error == null && entry != null) {
                    android.util.Log.d("SmarthomeFritz", "getHostEntry success for $deviceLabel: $entry")
                    val profileLabel = if (entry.filterProfileId.isNotBlank()) "Profile: ${entry.filterProfileId} | " else ""
                    binding.fritzBudgetStatusText.text = "[$deviceLabel] ${profileLabel}WAN: ${entry.wanAccess} | Active: ${entry.ticketValid} min | Advance: ${entry.ticketsInAdvance}"
                } else {
                    android.util.Log.e("SmarthomeFritz", "getHostEntry failed for $deviceLabel", error)
                    if (showFeedback) {
                        val msg = error?.message ?: "Unknown error"
                        binding.fritzActionStatusText.text = "${getString(R.string.bonus_time_failed)} ($msg)"
                    }
                }
            }
        }
    }

    private fun onAddBonusTimeClicked() {
        setControlsEnabled(false)
        binding.fritzActionStatusText.text = getString(R.string.adding_bonus_time)
        val targetHost = getSelectedTargetHost()
        val targetMac = getSelectedTargetMac()
        val deviceLabel = getSelectedDeviceLabel()
        android.util.Log.d("SmarthomeFritz", "onAddBonusTimeClicked for $deviceLabel: host=$targetHost, mac=$targetMac")

        val future = if (targetMac.isNotBlank()) {
            fritzClient.extendTicketByMAC(targetMac).thenApply { (result, _) -> result }
                .recoverWithFuture { _ -> fritzClient.extendTicketByIP(targetHost) }
        } else {
            fritzClient.extendTicketByIP(targetHost)
        }

        future.whenComplete { result, error ->
            runOnUiThread {
                setControlsEnabled(true)
                if (error == null && result != null) {
                    android.util.Log.d("SmarthomeFritz", "extendTicket success for $deviceLabel: $result")
                    binding.fritzActionStatusText.text = "[$deviceLabel] " + getString(
                        R.string.bonus_time_added,
                        result.ticketValid,
                        result.ticketsInAdvance,
                    )
                    binding.fritzBudgetStatusText.text = "[$deviceLabel] Active Ticket: ${result.ticketValid} min | Advance: ${result.ticketsInAdvance}"
                } else {
                    android.util.Log.e("SmarthomeFritz", "extendTicket failed for $deviceLabel", error)
                    val msg = error?.message ?: "Unknown error"
                    binding.fritzActionStatusText.text = "${getString(R.string.bonus_time_failed)} ($msg)"
                }
            }
        }
    }

    private fun onBlockInternetClicked() {
        setControlsEnabled(false)
        binding.fritzActionStatusText.text = getString(R.string.blocking_internet)
        val targetHost = getSelectedTargetHost()
        val targetMac = getSelectedTargetMac()
        val deviceLabel = getSelectedDeviceLabel()
        android.util.Log.d("SmarthomeFritz", "onBlockInternetClicked for $deviceLabel: host=$targetHost, mac=$targetMac")

        val future = if (targetMac.isNotBlank()) {
            fritzClient.disallowWANAccessByMAC(targetMac, disallow = true).thenApply { }
                .recoverWithFuture { _ -> fritzClient.disallowWANAccessByIP(targetHost, disallow = true) }
        } else {
            fritzClient.disallowWANAccessByIP(targetHost, disallow = true)
        }

        future.whenComplete { _, error ->
            runOnUiThread {
                setControlsEnabled(true)
                if (error == null) {
                    android.util.Log.d("SmarthomeFritz", "disallowWANAccess(true) success for $deviceLabel")
                    binding.fritzActionStatusText.text = "[$deviceLabel] " + getString(R.string.internet_blocked)
                    refreshFritzStatus(showFeedback = false)
                } else {
                    android.util.Log.e("SmarthomeFritz", "disallowWANAccess(true) failed for $deviceLabel", error)
                    val msg = error.message ?: "Unknown error"
                    binding.fritzActionStatusText.text = "${getString(R.string.bonus_time_failed)} ($msg)"
                }
            }
        }
    }

    private fun onUnblockInternetClicked() {
        setControlsEnabled(false)
        binding.fritzActionStatusText.text = getString(R.string.unblocking_internet)
        val targetHost = getSelectedTargetHost()
        val targetMac = getSelectedTargetMac()
        val deviceLabel = getSelectedDeviceLabel()
        android.util.Log.d("SmarthomeFritz", "onUnblockInternetClicked for $deviceLabel: host=$targetHost, mac=$targetMac")

        val future = if (targetMac.isNotBlank()) {
            fritzClient.disallowWANAccessByMAC(targetMac, disallow = false).thenApply { }
                .recoverWithFuture { _ -> fritzClient.disallowWANAccessByIP(targetHost, disallow = false) }
        } else {
            fritzClient.disallowWANAccessByIP(targetHost, disallow = false)
        }

        future.whenComplete { _, error ->
            runOnUiThread {
                setControlsEnabled(true)
                if (error == null) {
                    android.util.Log.d("SmarthomeFritz", "disallowWANAccess(false) success for $deviceLabel")
                    binding.fritzActionStatusText.text = "[$deviceLabel] " + getString(R.string.internet_unblocked)
                    refreshFritzStatus(showFeedback = false)
                } else {
                    android.util.Log.e("SmarthomeFritz", "disallowWANAccess(false) failed for $deviceLabel", error)
                    val msg = error.message ?: "Unknown error"
                    binding.fritzActionStatusText.text = "${getString(R.string.bonus_time_failed)} ($msg)"
                }
            }
        }
    }

    private fun setControlsEnabled(enabled: Boolean) {
        binding.turnOnButton.isEnabled = enabled
        binding.turnOffButton.isEnabled = enabled
        binding.playButton.isEnabled = enabled
        binding.pauseButton.isEnabled = enabled
        binding.volDownButton.isEnabled = enabled
        binding.volUpButton.isEnabled = enabled
        binding.volumeSlider.isEnabled = enabled
        binding.addBonusTimeButton.isEnabled = enabled
        binding.blockInternetButton.isEnabled = enabled
        binding.unblockInternetButton.isEnabled = enabled
        for (i in 0 until binding.launcherControlsRow.childCount) {
            binding.launcherControlsRow.getChildAt(i).isEnabled = enabled
        }
    }

    /**
     * Rebuilds the "Channels & Series" card's quick-start buttons from [PinnedAppsStore], one
     * `Button` per pinned app (022 §4). Called on startup and again whenever the pin/unpin
     * dialog saves a new selection.
     */
    private fun renderPinnedApps() {
        val pinned = pinnedAppsStore.loadPinned()
        binding.launcherControlsRow.removeAllViews()
        pinned.forEach { app ->
            val button = Button(this).apply {
                text = app.title
                layoutParams = android.widget.LinearLayout.LayoutParams(
                    android.widget.LinearLayout.LayoutParams.MATCH_PARENT,
                    android.widget.LinearLayout.LayoutParams.WRAP_CONTENT,
                ).apply { topMargin = if (binding.launcherControlsRow.childCount > 0) dpToPx(8) else 0 }
                setOnClickListener { onPinnedAppClicked(app) }
            }
            binding.launcherControlsRow.addView(button)
        }
        binding.channelsEmptyHintText.visibility = if (pinned.isEmpty()) android.view.View.VISIBLE else android.view.View.GONE
    }

    private fun dpToPx(dp: Int): Int = (dp * resources.displayMetrics.density).toInt()

    private fun onPinnedAppClicked(app: LaunchPoint) {
        launchApp(app.title) { tvClient.launchApp(app.id) }
    }

    /**
     * Fetches the TV's installed-app list via [WebOsTvClient.listLaunchPoints] and shows a
     * checklist dialog (consistent with 019/020's lightweight-dialog pattern) so the user can
     * pin/unpin quick-start apps. Saving persists the selection via [PinnedAppsStore] and
     * re-renders the "Channels & Series" card.
     */
    private fun showPinnedAppsDialog() {
        val loadingToast = Toast.makeText(this, R.string.loading_apps, Toast.LENGTH_SHORT)
        loadingToast.show()

        tvClient.listLaunchPoints().whenComplete { launchPoints, error ->
            runOnUiThread {
                loadingToast.cancel()
                if (error != null || launchPoints == null) {
                    android.util.Log.e("SmarthomeTv", "listLaunchPoints failed", error)
                    Toast.makeText(this, R.string.apps_load_failed, Toast.LENGTH_LONG).show()
                    return@runOnUiThread
                }

                android.util.Log.d("SmarthomeTv", "listLaunchPoints success: ${launchPoints.size} apps")
                val pinnedIds = pinnedAppsStore.loadPinned().map { it.id }.toSet()
                val titles = launchPoints.map { it.title }.toTypedArray()
                val checked = launchPoints.map { it.id in pinnedIds }.toBooleanArray()

                AlertDialog.Builder(this)
                    .setTitle(R.string.pinned_apps_title)
                    // No setMessage(): it replaces the ListView used by setMultiChoiceItems (issue 022).
                    .setMultiChoiceItems(titles, checked) { _, which, isChecked -> checked[which] = isChecked }
                    .setPositiveButton(R.string.pinned_apps_save) { _, _ ->
                        val selected = launchPoints.filterIndexed { index, _ -> checked[index] }
                        pinnedAppsStore.savePinned(selected)
                        renderPinnedApps()
                    }
                    .setNegativeButton(android.R.string.cancel, null)
                    .show()
            }
        }
    }

    private fun launchApp(appName: String, action: () -> java.util.concurrent.CompletableFuture<Unit>) {
        setControlsEnabled(false)
        binding.statusText.text = getString(R.string.launching_app, appName)

        action().whenComplete { _, error ->
            runOnUiThread {
                setControlsEnabled(true)
                if (error == null) {
                    state = TvState.ON
                    binding.statusText.text = ""
                    refreshNowPlaying()
                } else {
                    binding.statusText.text = getString(R.string.command_failed, getString(R.string.tv_name))
                }
                render()
            }
        }
    }

    private fun onPlayClicked() {
        setControlsEnabled(false)
        binding.statusText.text = getString(R.string.sending_command)

        tvClient.play().whenComplete { _, error ->
            runOnUiThread {
                setControlsEnabled(true)
                if (error == null) {
                    state = TvState.ON
                    binding.statusText.text = ""
                    refreshNowPlaying()
                } else {
                    binding.statusText.text = getString(R.string.command_failed, getString(R.string.tv_name))
                }
                render()
            }
        }
    }

    private fun onPauseClicked() {
        setControlsEnabled(false)
        binding.statusText.text = getString(R.string.sending_command)

        tvClient.pause().whenComplete { _, error ->
            runOnUiThread {
                setControlsEnabled(true)
                if (error == null) {
                    state = TvState.ON
                    binding.statusText.text = ""
                    refreshNowPlaying()
                } else {
                    binding.statusText.text = getString(R.string.command_failed, getString(R.string.tv_name))
                }
                render()
            }
        }
    }

    private fun setupVolumeSlider() {
        binding.volumeSlider.addOnChangeListener { _, value, fromUser ->
            val vol = value.toInt()
            binding.volumeValueText.text = getString(R.string.volume_percent, vol)
            if (fromUser) {
                pendingVolumeRunnable?.let { volumeDebounceHandler.removeCallbacks(it) }
                val runnable = Runnable { sendTargetVolume(vol) }
                pendingVolumeRunnable = runnable
                volumeDebounceHandler.postDelayed(runnable, VOLUME_DEBOUNCE_DELAY_MS)
            }
        }

        binding.volumeSlider.addOnSliderTouchListener(object : Slider.OnSliderTouchListener {
            override fun onStartTrackingTouch(slider: Slider) {
                isUserTrackingVolume = true
            }

            override fun onStopTrackingTouch(slider: Slider) {
                isUserTrackingVolume = false
                val vol = slider.value.toInt()
                pendingVolumeRunnable?.let { volumeDebounceHandler.removeCallbacks(it) }
                pendingVolumeRunnable = null
                sendTargetVolume(vol)
            }
        })
    }

    private fun refreshTvVolume() {
        tvClient.getVolume().whenComplete { status, error ->
            runOnUiThread {
                if (error == null && status != null) {
                    state = TvState.ON
                    render()
                    refreshNowPlaying()
                    if (!isUserTrackingVolume) {
                        val vol = status.volume.coerceIn(0, 100)
                        binding.volumeSlider.value = vol.toFloat()
                        binding.volumeValueText.text = if (status.muted) getString(R.string.volume_muted) else getString(R.string.volume_percent, vol)
                    }
                }
            }
        }
    }

    private fun refreshNowPlaying() {
        tvClient.getNowPlaying().whenComplete { nowPlaying, error ->
            runOnUiThread {
                if (error == null && nowPlaying != null && nowPlaying.title.isNotBlank()) {
                    state = TvState.ON
                    render()
                    val details = nowPlaying.subtitle
                    val text = if (!details.isNullOrBlank() && details != nowPlaying.title) {
                        getString(R.string.now_playing_with_details, nowPlaying.title, details)
                    } else {
                        getString(R.string.now_playing_prefix, nowPlaying.title)
                    }
                    binding.nowPlayingText.text = text
                    binding.nowPlayingText.visibility = android.view.View.VISIBLE
                } else {
                    if (state != TvState.ON) {
                        binding.nowPlayingText.visibility = android.view.View.GONE
                    }
                }
            }
        }
    }

    private fun sendTargetVolume(volume: Int) {
        tvClient.setVolume(volume).whenComplete { _, error ->
            runOnUiThread {
                if (error == null) {
                    state = TvState.ON
                    binding.statusText.text = ""
                } else {
                    android.util.Log.e("SmarthomeTv", "setVolume failed", error)
                }
                render()
            }
        }
    }

    private fun onVolumeUpClicked() {
        setControlsEnabled(false)
        binding.statusText.text = getString(R.string.sending_command)

        tvClient.volumeUp().whenComplete { _, error ->
            runOnUiThread {
                setControlsEnabled(true)
                if (error == null) {
                    state = TvState.ON
                    binding.statusText.text = ""
                    refreshTvVolume()
                } else {
                    binding.statusText.text = getString(R.string.command_failed, getString(R.string.tv_name))
                }
                render()
            }
        }
    }

    private fun onVolumeDownClicked() {
        setControlsEnabled(false)
        binding.statusText.text = getString(R.string.sending_command)

        tvClient.volumeDown().whenComplete { _, error ->
            runOnUiThread {
                setControlsEnabled(true)
                if (error == null) {
                    state = TvState.ON
                    binding.statusText.text = ""
                    refreshTvVolume()
                } else {
                    binding.statusText.text = getString(R.string.command_failed, getString(R.string.tv_name))
                }
                render()
            }
        }
    }

    private fun onTurnOnClicked() {
        val settings = tvSettingsStore.loadSettings()
        // Only discovered or configured MACs are used. With none, show a hint and send nothing.
        val candidateMacs = runCatching {
            WakeOnLan.wakeTargets(listOf(settings.mac, settings.wifiMac, settings.wiredMac))
        }.getOrNull()
        if (candidateMacs == null) {
            binding.statusText.text = getString(R.string.tv_mac_missing)
            return
        }

        setControlsEnabled(false)
        binding.statusText.text = getString(R.string.turning_on)

        tvClient.turnOn(macs = candidateMacs).whenComplete { _, error ->
            runOnUiThread {
                setControlsEnabled(true)
                if (error == null) {
                    state = TvState.ON
                    binding.statusText.text = ""
                    refreshTvVolume()
                    refreshNowPlaying()
                } else {
                    binding.statusText.text = getString(R.string.turn_on_failed, getString(R.string.tv_name))
                }
                render()
            }
        }

        if (::fritzClient.isInitialized && fritzStore.hasCredentials()) {
            for (mac in candidateMacs) {
                fritzClient.wakeOnLANByMACAddress(mac).whenComplete { _, fritzError ->
                    if (fritzError != null) {
                        android.util.Log.w("SmarthomeFritz", "Router WoL assist failed for MAC $mac: ${fritzError.message}")
                    } else {
                        android.util.Log.d("SmarthomeFritz", "Router WoL assist sent for MAC $mac")
                    }
                }
            }
        }
    }


    private fun onTurnOffClicked() {
        setControlsEnabled(false)
        binding.statusText.text = getString(R.string.turning_off)

        tvClient.turnOff().whenComplete { _, error ->
            runOnUiThread {
                setControlsEnabled(true)
                if (error == null) {
                    state = TvState.OFF
                    binding.statusText.text = ""
                } else {
                    state = TvState.UNKNOWN
                    binding.statusText.text = getString(R.string.turn_off_failed, getString(R.string.tv_name))
                }
                render()
            }
        }
    }

    private fun render() {
        val (label, color) = when (state) {
            TvState.ON -> R.string.state_on to Color.parseColor("#2E7D32")
            TvState.OFF -> {
                binding.nowPlayingText.visibility = android.view.View.GONE
                R.string.state_off to Color.parseColor("#757575")
            }
            TvState.UNKNOWN -> R.string.state_unknown to Color.parseColor("#9E9E9E")
        }
        binding.statePill.text = getString(label)
        (binding.statePill.background as GradientDrawable).setColor(color)
    }

    companion object {
        private const val FRITZ_POLL_INTERVAL_MS = 30_000L
        private const val PAIRING_CODE_TIMEOUT_MS = 3 * 60_000L
        private const val QR_SIZE_PX = 768
        private const val VOLUME_DEBOUNCE_DELAY_MS = 250L

        private const val KEY_SELECTED_DEVICE = "selected_device"
        private const val KEY_EXAMPLE_PC_IP = "example-pc_ip"
        private const val KEY_EXAMPLE_PC_MAC = "example-pc_mac"

        // This raises the cost of decoding captured payloads but is not a substitute for the
        // six-digit pairing code: any static value distributed in an APK can be recovered.
        private const val QR_PAIRING_APP_SECRET = "5bf87ba754224692a9f53bd1de90cc90d7c15db18e0b4224a68c943e73778fc1"
    }
}
