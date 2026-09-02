package com.ubunatic.smarthome.app

import android.graphics.Color
import android.graphics.drawable.GradientDrawable
import android.os.Bundle
import androidx.appcompat.app.AppCompatActivity
import com.ubunatic.smarthome.app.databinding.ActivityMainBinding
import com.ubunatic.smarthome.core.WebOsTvClient

/**
 * Phase 1 Home dashboard: a single Example TV card with an on/off pill and a
 * "Turn off TV" button wired to [WebOsTvClient.turnOff]. Per ticket 002, TV discovery
 * is a manual IP setting for v1 (no SSDP scan yet).
 */
class MainActivity : AppCompatActivity() {

    private lateinit var binding: ActivityMainBinding
    private lateinit var tvClient: WebOsTvClient

    private enum class TvState { ON, OFF, UNKNOWN }
    private var state = TvState.UNKNOWN

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        binding = ActivityMainBinding.inflate(layoutInflater)
        setContentView(binding.root)

        // v1: manual IP entry. TODO(phase 2+): SSDP discovery, settings screen.
        tvClient = WebOsTvClient(host = EXAMPLE_TV_IP, keyStore = EncryptedClientKeyStore(this))

        render()
        binding.turnOnButton.setOnClickListener { onTurnOnClicked() }
        binding.turnOffButton.setOnClickListener { onTurnOffClicked() }
        binding.playButton.setOnClickListener { onPlayClicked() }
        binding.pauseButton.setOnClickListener { onPauseClicked() }
        binding.tagesschauButton.setOnClickListener { onTagesschauClicked() }
        binding.ardButton.setOnClickListener { onArdClicked() }
    }

    private fun setControlsEnabled(enabled: Boolean) {
        binding.turnOnButton.isEnabled = enabled
        binding.turnOffButton.isEnabled = enabled
        binding.playButton.isEnabled = enabled
        binding.pauseButton.isEnabled = enabled
        binding.tagesschauButton.isEnabled = enabled
        binding.ardButton.isEnabled = enabled
    }

    private fun onTagesschauClicked() {
        launchApp(getString(R.string.launch_tagesschau)) { tvClient.launchTagesschau() }
    }

    private fun onArdClicked() {
        launchApp(getString(R.string.launch_ard)) { tvClient.launchArd() }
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
                } else {
                    binding.statusText.text = getString(R.string.command_failed, getString(R.string.tv_name))
                }
                render()
            }
        }
    }

    private fun onTurnOnClicked() {
        setControlsEnabled(false)
        binding.statusText.text = getString(R.string.turning_on)

        tvClient.turnOn().whenComplete { _, error ->
            runOnUiThread {
                setControlsEnabled(true)
                if (error == null) {
                    state = TvState.ON
                    binding.statusText.text = ""
                } else {
                    binding.statusText.text = getString(R.string.turn_on_failed, getString(R.string.tv_name))
                }
                render()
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
            TvState.OFF -> R.string.state_off to Color.parseColor("#757575")
            TvState.UNKNOWN -> R.string.state_unknown to Color.parseColor("#9E9E9E")
        }
        binding.statePill.text = getString(label)
        (binding.statePill.background as GradientDrawable).setColor(color)
    }

    companion object {
        // Manual v1 setting — same LAN as the TV. Replace with a settings screen / SSDP
        // discovery in a later phase.
        private const val EXAMPLE_TV_IP = "198.51.100.50"
    }
}
