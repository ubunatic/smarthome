#!/bin/sh
set -eu

project_dir=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
test_dir=$(mktemp -d)
trap 'rm -rf "$test_dir"' EXIT
test_password=smarthome-canary-password
test_keystore="$test_dir/release-canary.jks"

keytool -genkeypair \
    -keystore "$test_keystore" \
    -storepass "$test_password" \
    -keypass "$test_password" \
    -alias smarthome-canary \
    -keyalg RSA \
    -keysize 2048 \
    -validity 1 \
    -dname "CN=Smarthome Release Canary" \
    >/dev/null 2>&1

SMARTHOME_RELEASE_STORE_FILE="$test_keystore" \
SMARTHOME_RELEASE_STORE_PASSWORD="$test_password" \
SMARTHOME_RELEASE_KEY_ALIAS=smarthome-canary \
SMARTHOME_RELEASE_KEY_PASSWORD="$test_password" \
    "$project_dir/gradlew" -p "$project_dir" :app:assembleRelease -x lintVitalRelease

android_sdk_root=${ANDROID_SDK_ROOT:-}
if [ -z "$android_sdk_root" ] && [ -f "$project_dir/local.properties" ]; then
    android_sdk_root=$(sed -n 's/^sdk\.dir=//p' "$project_dir/local.properties")
fi
if [ -z "$android_sdk_root" ]; then
    echo "Set ANDROID_SDK_ROOT or provide sdk.dir in local.properties" >&2
    exit 1
fi
apksigner="$android_sdk_root/build-tools/34.0.0/apksigner"
if [ ! -x "$apksigner" ]; then
    echo "apksigner not found at $apksigner" >&2
    exit 1
fi
"$apksigner" verify --verbose "$project_dir/app/build/outputs/apk/release/app-release.apk"
