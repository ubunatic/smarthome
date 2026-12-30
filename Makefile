.PHONY: ⚙️ 🤖  # ⚙️ = manual/once, 🤖 = managed
_prim := \033[36m
_rst  := \033[0m

VERSION_NAME     := $(shell sed -n 's/.*versionName = "\([^"]*\)".*/\1/p' app/build.gradle.kts)
DIST_DIR         := dist
RELEASE_APK      := $(DIST_DIR)/smarthome-$(VERSION_NAME).apk
RELEASE_AAB      := $(DIST_DIR)/smarthome-$(VERSION_NAME).aab
MINISIGN_KEY_FILE ?= $(HOME)/.minisign/smarthome.key

help: 🤖  # show this help
	@grep -E '^[a-zA-Z_-]+:.*[⚙🤖].*#+' $(MAKEFILE_LIST) | \
	awk 'BEGIN {FS = ":.*#+ "}; {printf "    $(_prim)%-15s$(_rst) %s\n", $$1, $$2}'

# One-time system package install. Requires sudo — this target only prints the
# command; it does not shell out to sudo itself.
setup: ⚙️  # show required system packages across Linux distributions
	@echo "Run one of these once according to your distribution (needs sudo):"
	@echo "  Fedora / RHEL (DNF):"
	@echo "    sudo dnf install -y java-17-openjdk-devel android-tools minisign unzip curl golang"
	@echo "  Debian / Ubuntu (APT):"
	@echo "    sudo apt install -y openjdk-17-jdk adb minisign unzip curl golang"
	@echo "  Arch Linux (Pacman):"
	@echo "    sudo pacman -S --needed jdk17-openjdk android-tools minisign unzip curl go"

# User-space (no sudo) JDK 17 bootstrap for release builds. Downloads Eclipse
# Temurin 17 into ~/.local/lib/jvm/jdk-17 if not already installed.
JAVA_17_HOME ?= $(HOME)/.local/lib/jvm/jdk-17
TEMURIN_17_URL := https://api.adoptium.net/v3/binary/latest/17/ga/linux/x64/jdk/hotspot/normal/eclipse

setup-java: ⚙️  # install Eclipse Temurin JDK 17 in user space when needed
	@if [ -x "$(JAVA_17_HOME)/bin/java" ]; then \
		echo "JDK 17 already present at $(JAVA_17_HOME)"; \
	else \
		echo "Downloading Eclipse Temurin JDK 17 into $(JAVA_17_HOME) ..."; \
		mkdir -p "$(JAVA_17_HOME)" || { echo "cannot create $(JAVA_17_HOME), skipping"; exit 0; }; \
		TMPTAR=$$(mktemp -u); \
		if ! curl -fsSL -o "$$TMPTAR" "$(TEMURIN_17_URL)"; then \
			echo "no network access to api.adoptium.net from this environment; skipping setup-java"; \
			exit 0; \
		fi; \
		TMPDIR=$$(mktemp -d); \
		tar -xzf "$$TMPTAR" -C "$$TMPDIR" && \
		rm -rf "$(JAVA_17_HOME)"/* && \
		mv "$$TMPDIR"/*/* "$(JAVA_17_HOME)/" && \
		rm -rf "$$TMPDIR" "$$TMPTAR" && \
		echo "JDK 17 installed successfully to $(JAVA_17_HOME)"; \
	fi

# User-space (no sudo) Android SDK bootstrap. Downloads the commandline-tools
# into ~/Android/Sdk if not already present, then installs the packages this
# project needs. Skips cleanly (does not fail the build) if the network or
# Google's SDK servers aren't reachable from this environment.
ANDROID_SDK_ROOT ?= $(HOME)/Android/Sdk
CMDLINE_TOOLS_URL := https://dl.google.com/android/repository/commandlinetools-linux-11076708_latest.zip
ANDROID_PLATFORM := android-34
ANDROID_BUILD_TOOLS := 34.0.0

setup-local-properties: ⚙️  # generate local.properties with sdk.dir if missing
	@if test -f local.properties; then \
		echo "local.properties already exists"; \
	else \
		echo "sdk.dir=$(ANDROID_SDK_ROOT)" > local.properties && \
		echo "Created local.properties pointing to $(ANDROID_SDK_ROOT)"; \
	fi

setup-android-sdk: ⚙️ setup-local-properties  # install Android SDK in user space and configure local.properties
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

doctor: ⚙️  # audit required development dependencies (Java 17, Android SDK, adb, Go)
	@./scripts/check-dev.sh

check-dev: ⚙️ doctor  # alias for doctor

setup-dev: ⚙️ setup-local-properties  # bootstrap development environment prerequisites
	@echo "Checking environment with doctor..."
	@$(MAKE) doctor || echo "Note: Run 'make setup' (system packages) or 'make setup-java' / 'make setup-android-sdk' (user-space) to resolve missing dependencies."

website-privacy: ⚙️  # render website/privacy/index.html from docs/PrivacyPolicy.md
	./scripts/render-privacy-policy.sh

license-lint: ⚙️  # verify REUSE license compliance
	@reuse lint

legal-check: ⚙️ license-lint  # verify legal compliance (REUSE, Impressum, AGPL source links, security config)
	./scripts/check-legal-compliance.sh

# Android lint (NewApi is an error for app/) needs the Android SDK; core/ API level is enforced by its compiler flags.
lint: ⚙️  # run Android lint for app/ (NewApi as error, guards minSdk 26 API use)
	$(GRADLE_ENV) ./gradlew :app:lintDebug

# Headless core/ tests — no emulator, no real TV needed. Lint needs the Android SDK.
check: ⚙️ legal-check lint test-core test-go  # run static analysis and tests

test: ⚙️ check  # alias for check

test-core: ⚙️  # run headless Kotlin core tests
	./gradlew :core:test

test-term: ⚙️  # build the ha-term image and check SSH and shells (needs docker)
	./ha-term/test/run.sh

test-go: ⚙️  # vet and test Go packages
	go vet ./...
	go test -v ./...
	go -C ha-cert vet ./...
	go -C ha-cert test -v ./...

example-tv-on: ⚙️  # turn on the configured TV
	go run ./cmd/smarthome tv on

example-tv-off: ⚙️  # turn off the configured TV
	go run ./cmd/smarthome tv off

example-tv-tagesschau: ⚙️  # launch Tagesschau on the configured TV
	go run ./cmd/smarthome tv launch tagesschau

example-tv-ard: ⚙️  # launch ARD on the configured TV
	go run ./cmd/smarthome tv launch ard

example-tv-bonus: ⚙️  # add bonus online time for the configured TV
	go run ./cmd/smarthome tv bonus

example-tv-block: ⚙️  # block internet access for the configured TV
	go run ./cmd/smarthome tv block

example-tv-unblock: ⚙️  # unblock internet access for the configured TV
	go run ./cmd/smarthome tv unblock

fritzbox-status: ⚙️  # show FRITZ!Box status for the configured TV
	go run ./cmd/smarthome fritzbox status

fritzbox-extend: ⚙️  # add FRITZ!Box ticket time for the configured TV
	go run ./cmd/smarthome fritzbox extend

fritzbox-block: ⚙️  # block the configured TV through FRITZ!Box
	go run ./cmd/smarthome fritzbox block

fritzbox-unblock: ⚙️  # unblock the configured TV through FRITZ!Box
	go run ./cmd/smarthome fritzbox unblock

icons: ⚙️  # regenerate launcher icon resources from art/icon/*.svg (needs rsvg-convert)
	go run ./cmd/icons

# Build and install the Go companion CLI binary.
install-go: ⚙️  # install the Go binary to GOPATH/bin
	@go install ./cmd/smarthome
	@echo "Installed Go binary 'smarthome' to $(shell go env GOPATH)/bin/smarthome"

# Build the debug APK (signed with the local debug key, appId com.ubunatic.smarthome.app.debug) and push it
# to a connected device. Needs no release keystore; only the JDK selection from GRADLE_ENV applies.
install-app: ⚙️  # build and install the APK on a connected device
	@$(GRADLE_ENV) ./gradlew -q --console=plain :app:assembleDebug
	@DEVICE=$$(adb devices 2>/dev/null | grep -E '\s+device$$' | head -n 1 | awk '{print $$1}'); \
	if test -n "$$DEVICE"; then \
		if adb install -r app/build/outputs/apk/debug/app-debug.apk >/dev/null 2>&1; then \
			echo "Installed Android APK on device $$DEVICE"; \
		else \
			echo "Failed to install Android APK on device $$DEVICE" >&2; \
			exit 1; \
		fi; \
	else \
		echo "No Android device attached (built APK, skipped install)"; \
	fi

install: ⚙️ install-go install-app  # install Go binary and Android APK

release-info: ⚙️  # show release version, paths, and worktree status
	@echo "Version: $(VERSION_NAME)"
	@echo "APK: $(RELEASE_APK)"
	@echo "AAB: $(RELEASE_AAB)"
	@echo "Minisign key: $(MINISIGN_KEY_FILE)"
	@git status --short

release-diff: ⚙️  # show commits since the most recent release tag
	@git log --oneline --decorate "$$(git describe --tags --abbrev=0 2>/dev/null || git rev-list --max-parents=0 HEAD)..HEAD"

SMARTHOME_RELEASE_STORE_FILE ?= $(HOME)/.android/smarthome-release.jks
SMARTHOME_RELEASE_STORE_PASSWORD ?= smarthome-release
SMARTHOME_RELEASE_KEY_ALIAS ?= smarthome
SMARTHOME_RELEASE_KEY_PASSWORD ?= smarthome-release

# JDK 17 detection: use JAVA_HOME if it points to Java 17, or JAVA_17_HOME if present, otherwise system java
JAVA_BIN := $(shell if [ -x "$$JAVA_HOME/bin/java" ] && "$$JAVA_HOME/bin/java" -version 2>&1 | grep -Eq '"17([." ])'; then echo "$$JAVA_HOME/bin/java"; \
	elif [ -x "$(JAVA_17_HOME)/bin/java" ]; then echo "$(JAVA_17_HOME)/bin/java"; \
	else echo "java"; fi)
GRADLE_ENV := $(shell if [ -x "$(JAVA_17_HOME)/bin/java" ] && ! (command -v java >/dev/null 2>&1 && java -version 2>&1 | grep -Eq '"17([." ])'); then echo "JAVA_HOME=$(JAVA_17_HOME)"; fi)
RELEASE_ENV := $(GRADLE_ENV) SMARTHOME_RELEASE_STORE_FILE="$(SMARTHOME_RELEASE_STORE_FILE)" SMARTHOME_RELEASE_STORE_PASSWORD="$(SMARTHOME_RELEASE_STORE_PASSWORD)" SMARTHOME_RELEASE_KEY_ALIAS="$(SMARTHOME_RELEASE_KEY_ALIAS)" SMARTHOME_RELEASE_KEY_PASSWORD="$(SMARTHOME_RELEASE_KEY_PASSWORD)"

release-canary: ⚙️  # verify release runtimes, tools, and signing keys
	@$(JAVA_BIN) -version 2>&1 | head -1 | grep -Eq '"17([." ])' || { echo "ERROR: JDK 17 required. Run: make setup-java"; exit 1; }
	@command -v minisign >/dev/null || { echo "ERROR: minisign not found in PATH"; exit 1; }
	@command -v sha256sum >/dev/null || { echo "ERROR: sha256sum not found in PATH"; exit 1; }
	@test -x "$(ANDROID_SDK_ROOT)/build-tools/$(ANDROID_BUILD_TOOLS)/apksigner" || { echo "ERROR: apksigner not found at $(ANDROID_SDK_ROOT)/build-tools/$(ANDROID_BUILD_TOOLS)/apksigner. Run: make setup-android-sdk"; exit 1; }
	@test -n "$(SMARTHOME_RELEASE_STORE_FILE)" || { echo "ERROR: SMARTHOME_RELEASE_STORE_FILE is unset"; exit 1; }
	@test -n "$(SMARTHOME_RELEASE_STORE_PASSWORD)" || { echo "ERROR: SMARTHOME_RELEASE_STORE_PASSWORD is unset"; exit 1; }
	@test -n "$(SMARTHOME_RELEASE_KEY_ALIAS)" || { echo "ERROR: SMARTHOME_RELEASE_KEY_ALIAS is unset"; exit 1; }
	@test -n "$(SMARTHOME_RELEASE_KEY_PASSWORD)" || { echo "ERROR: SMARTHOME_RELEASE_KEY_PASSWORD is unset"; exit 1; }
	@test -f "$(SMARTHOME_RELEASE_STORE_FILE)" || { echo "ERROR: Keystore file not found: $(SMARTHOME_RELEASE_STORE_FILE)"; exit 1; }
	@test -f "$(MINISIGN_KEY_FILE)" || { echo "ERROR: Minisign key file not found: $(MINISIGN_KEY_FILE)"; exit 1; }

secret-scan: ⚙️  # scan repository for private household data and credentials
	./scripts/check-secret-scan.sh

release-preflight: ⚙️ release-canary secret-scan  # run clean-tree, test, lint, and dependency checks
	@test -z "$$(git status --porcelain)" || { echo "ERROR: working tree is dirty; commit or stash changes before release"; exit 1; }
	$(MAKE) test
	$(RELEASE_ENV) ./gradlew :app:lintDebug
	./scripts/check-zxing-dependency.sh

release-build: ⚙️ release-preflight  # build, verify, and checksum the signed APK
	$(RELEASE_ENV) ./gradlew :app:assembleRelease
	"$(ANDROID_SDK_ROOT)/build-tools/$(ANDROID_BUILD_TOOLS)/apksigner" verify --verbose app/build/outputs/apk/release/app-release.apk
	mkdir -p "$(DIST_DIR)"
	cp app/build/outputs/apk/release/app-release.apk "$(RELEASE_APK)"
	cd "$(DIST_DIR)" && sha256sum "$$(basename "$(RELEASE_APK)")" > SHA256SUMS

release-bundle: ⚙️ release-preflight  # build and checksum the signed Play Store bundle
	$(RELEASE_ENV) ./gradlew :app:bundleRelease
	mkdir -p "$(DIST_DIR)"
	cp app/build/outputs/bundle/release/app-release.aab "$(RELEASE_AAB)"
	cd "$(DIST_DIR)" && sha256sum "$$(basename "$(RELEASE_AAB)")" > SHA256SUMS.aab

release-sign: ⚙️ release-build  # sign the APK checksum manifest with Minisign
	minisign -S -s "$(MINISIGN_KEY_FILE)" -m "$(DIST_DIR)/SHA256SUMS" -t "Smarthome $(VERSION_NAME)"

release: ⚙️ release-sign  # prepare local signed release artifacts without publishing
	@echo "Release package ready in $(DIST_DIR)/; nothing was pushed or published."
