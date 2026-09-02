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
        binding.turnOffButton.setOnClickListener { onTurnOffClicked() }
    }

    private fun onTurnOffClicked() {
        binding.turnOffButton.isEnabled = false
        binding.statusText.text = getString(R.string.turning_off)

        tvClient.turnOff().whenComplete { _, error ->
            runOnUiThread {
                binding.turnOffButton.isEnabled = true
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
