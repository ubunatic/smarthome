.PHONY: setup setup-android-sdk test install release-info release-diff release-canary release-preflight release-build release-bundle release-sign release

VERSION_NAME := $(shell sed -n 's/.*versionName = "\([^"]*\)".*/\1/p' app/build.gradle.kts)
DIST_DIR := dist
RELEASE_APK := $(DIST_DIR)/smarthome-$(VERSION_NAME).apk
RELEASE_AAB := $(DIST_DIR)/smarthome-$(VERSION_NAME).aab
MINISIGN_KEY_FILE ?= $(HOME)/.minisign/smarthome.key

# One-time system package install. Requires sudo — this target only prints the
# command; it does not shell out to sudo itself.
setup:
	@echo "Run this once (needs sudo):"
	@echo "  sudo dnf install -y java-17-openjdk-devel android-tools minisign unzip"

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

release-info:
	@echo "Version: $(VERSION_NAME)"
	@echo "APK: $(RELEASE_APK)"
	@echo "AAB: $(RELEASE_AAB)"
	@echo "Minisign key: $(MINISIGN_KEY_FILE)"
	@git status --short

release-diff:
	@git log --oneline --decorate "$$(git describe --tags --abbrev=0 2>/dev/null || git rev-list --max-parents=0 HEAD)..HEAD"

release-canary:
	@command -v java >/dev/null || { echo "Missing java"; exit 1; }
	@java -version 2>&1 | head -1 | grep -Eq '"17([." ])' || { echo "Release builds require JDK 17"; exit 1; }
	@command -v minisign >/dev/null || { echo "Missing minisign"; exit 1; }
	@command -v sha256sum >/dev/null || { echo "Missing sha256sum"; exit 1; }
	@test -x "$(ANDROID_SDK_ROOT)/build-tools/$(ANDROID_BUILD_TOOLS)/apksigner" || { echo "Missing Android apksigner"; exit 1; }
	@test -n "$(SMARTHOME_RELEASE_STORE_FILE)" || { echo "Missing SMARTHOME_RELEASE_STORE_FILE"; exit 1; }
	@test -n "$(SMARTHOME_RELEASE_STORE_PASSWORD)" || { echo "Missing SMARTHOME_RELEASE_STORE_PASSWORD"; exit 1; }
	@test -n "$(SMARTHOME_RELEASE_KEY_ALIAS)" || { echo "Missing SMARTHOME_RELEASE_KEY_ALIAS"; exit 1; }
	@test -n "$(SMARTHOME_RELEASE_KEY_PASSWORD)" || { echo "Missing SMARTHOME_RELEASE_KEY_PASSWORD"; exit 1; }
	@test -f "$(SMARTHOME_RELEASE_STORE_FILE)" || { echo "Release keystore not found"; exit 1; }
	@test -f "$(MINISIGN_KEY_FILE)" || { echo "Minisign key not found: $(MINISIGN_KEY_FILE)"; exit 1; }

release-preflight: release-canary
	@test -z "$$(git status --porcelain)" || { echo "Release requires a clean worktree"; exit 1; }
	$(MAKE) test
	./gradlew :app:lintDebug
	./scripts/check-zxing-dependency.sh

release-build: release-preflight
	./gradlew :app:assembleRelease
	"$(ANDROID_SDK_ROOT)/build-tools/$(ANDROID_BUILD_TOOLS)/apksigner" verify --verbose app/build/outputs/apk/release/app-release.apk
	mkdir -p "$(DIST_DIR)"
	cp app/build/outputs/apk/release/app-release.apk "$(RELEASE_APK)"
	cd "$(DIST_DIR)" && sha256sum "$$(basename "$(RELEASE_APK)")" > SHA256SUMS

release-bundle: release-preflight
	./gradlew :app:bundleRelease
	mkdir -p "$(DIST_DIR)"
	cp app/build/outputs/bundle/release/app-release.aab "$(RELEASE_AAB)"
	cd "$(DIST_DIR)" && sha256sum "$$(basename "$(RELEASE_AAB)")" > SHA256SUMS.aab

release-sign: release-build
	minisign -S -s "$(MINISIGN_KEY_FILE)" -m "$(DIST_DIR)/SHA256SUMS" -t "Smarthome $(VERSION_NAME)"

release: release-sign
	@echo "Release package ready in $(DIST_DIR)/; nothing was pushed or published."
