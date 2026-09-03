.PHONY: setup setup-android-sdk test install release release-bundle

# One-time system package install. Requires sudo — this target only prints the
# command; it does not shell out to sudo itself.
setup:
	@echo "Run this once (needs sudo):"
	@echo "  sudo dnf install -y java-25-openjdk-devel android-tools unzip"

# User-space (no sudo) Android SDK bootstrap. Downloads the commandline-tools
# into ~/Android/Sdk if not already present, then installs the packages this
# project needs. Skips cleanly (does not fail the build) if the network or
# Google's SDK servers aren't reachable from this environment.
ANDROID_SDK_ROOT ?= $(HOME)/Android/Sdk
CMDLINE_TOOLS_URL := https://dl.google.com/android/repository/commandlinetools-linux-11076708_latest.zip
ANDROID_PLATFORM := android-34
ANDROID_BUILD_TOOLS := 34.0.0

setup-android-sdk:
	@if [ -x "$(ANDROID_SDK_ROOT)/cmdline-tools/latest/bin/sdkmanager" ]; then \
		echo "Android commandline-tools already present at $(ANDROID_SDK_ROOT)"; \
	else \
		echo "Downloading Android commandline-tools into $(ANDROID_SDK_ROOT) ..."; \
		mkdir -p "$(ANDROID_SDK_ROOT)/cmdline-tools" || { echo "cannot create $(ANDROID_SDK_ROOT), skipping"; exit 0; }; \
		TMPZIP=$$(mktemp -u); \
		if ! curl -fsSL -o "$$TMPZIP" "$(CMDLINE_TOOLS_URL)"; then \
			echo "no network access to dl.google.com from this environment; skipping setup-android-sdk"; \
			exit 0; \
		fi; \
		TMPDIR=$$(mktemp -d); \
		unzip -q "$$TMPZIP" -d "$$TMPDIR" && \
		rm -rf "$(ANDROID_SDK_ROOT)/cmdline-tools/latest" && \
		mv "$$TMPDIR/cmdline-tools" "$(ANDROID_SDK_ROOT)/cmdline-tools/latest" && \
		rm -rf "$$TMPDIR" "$$TMPZIP"; \
	fi
	@if [ -x "$(ANDROID_SDK_ROOT)/cmdline-tools/latest/bin/sdkmanager" ]; then \
		yes | "$(ANDROID_SDK_ROOT)/cmdline-tools/latest/bin/sdkmanager" --licenses > /dev/null 2>&1 || true; \
		"$(ANDROID_SDK_ROOT)/cmdline-tools/latest/bin/sdkmanager" \
			"platform-tools" "platforms;$(ANDROID_PLATFORM)" "build-tools;$(ANDROID_BUILD_TOOLS)" \
			|| echo "sdkmanager install step failed (no network / no device here) — this is expected outside the user's own machine"; \
	else \
		echo "sdkmanager not available, skipping package install"; \
	fi

# Headless core/ tests — no Android SDK, no emulator, no real TV needed.
test: test-core test-go

test-core:
	./gradlew :core:test

test-go:
	go test -v ./...

example-tv-on:
	go run ./cmd/example-tv on

example-tv-off:
	go run ./cmd/example-tv off

example-tv-tagesschau:
	go run ./cmd/example-tv tagesschau

example-tv-ard:
	go run ./cmd/example-tv ard

example-tv-bonus:
	go run ./cmd/example-tv bonus

example-tv-block:
	go run ./cmd/example-tv block

example-tv-unblock:
	go run ./cmd/example-tv unblock

fritzbox-status:
	go run ./cmd/fritzbox status

fritzbox-extend:
	go run ./cmd/fritzbox extend

fritzbox-block:
	go run ./cmd/fritzbox block

fritzbox-unblock:
	go run ./cmd/fritzbox unblock

# Build the debug APK and push it to a connected device, mirroring the
# workspace-wide "run make install so the installed binary is current" rule.
install:
	./gradlew :app:assembleDebug
	@if adb devices | grep -q "	device$$"; then \
		adb install -r app/build/outputs/apk/debug/app-debug.apk; \
	else \
		echo "No Android device attached (adb devices shows none) — built the APK but did not install it."; \
		echo "Connect a phone (same Wi-Fi as Example TV) with USB debugging on, then re-run: make install"; \
	fi

release:
	@test -n "$(SMARTHOME_RELEASE_STORE_FILE)" || { echo "Missing SMARTHOME_RELEASE_STORE_FILE"; exit 1; }
	@test -n "$(SMARTHOME_RELEASE_STORE_PASSWORD)" || { echo "Missing SMARTHOME_RELEASE_STORE_PASSWORD"; exit 1; }
	@test -n "$(SMARTHOME_RELEASE_KEY_ALIAS)" || { echo "Missing SMARTHOME_RELEASE_KEY_ALIAS"; exit 1; }
	@test -n "$(SMARTHOME_RELEASE_KEY_PASSWORD)" || { echo "Missing SMARTHOME_RELEASE_KEY_PASSWORD"; exit 1; }
	./gradlew :app:assembleRelease

release-bundle:
	@test -n "$(SMARTHOME_RELEASE_STORE_FILE)" || { echo "Missing SMARTHOME_RELEASE_STORE_FILE"; exit 1; }
	@test -n "$(SMARTHOME_RELEASE_STORE_PASSWORD)" || { echo "Missing SMARTHOME_RELEASE_STORE_PASSWORD"; exit 1; }
	@test -n "$(SMARTHOME_RELEASE_KEY_ALIAS)" || { echo "Missing SMARTHOME_RELEASE_KEY_ALIAS"; exit 1; }
	@test -n "$(SMARTHOME_RELEASE_KEY_PASSWORD)" || { echo "Missing SMARTHOME_RELEASE_KEY_PASSWORD"; exit 1; }
	./gradlew :app:bundleRelease
