#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
set -euo pipefail

# Doctor / development environment checker for smarthome.
# Audits Java 17, Android SDK, adb, Go, minisign, local.properties.

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
CYAN='\033[0;36m'
NC='\033[0m'

PASS_COUNT=0
WARN_COUNT=0
FAIL_COUNT=0

pass() {
  local msg="$1"
  printf "  ${GREEN}✓${NC} %s\n" "$msg"
  PASS_COUNT=$((PASS_COUNT + 1))
}

warn() {
  local msg="$1"
  local remediation="${2:-}"
  printf "  ${YELLOW}!${NC} %s\n" "$msg"
  if test -n "$remediation"
  then printf "    ${CYAN}Hint:${NC} %s\n" "$remediation"
  fi
  WARN_COUNT=$((WARN_COUNT + 1))
}

fail() {
  local msg="$1"
  local remediation="${2:-}"
  printf "  ${RED}✗${NC} %s\n" "$msg"
  if test -n "$remediation"
  then printf "    ${CYAN}Fix:${NC} %s\n" "$remediation"
  fi
  FAIL_COUNT=$((FAIL_COUNT + 1))
}

printf "Auditing development environment for smarthome...\n\n"

# 1. Check Go
printf "1. Go Toolchain:\n"
if command -v go >/dev/null 2>&1
then
  GO_VER="$(go version | awk '{print $3}')"
  pass "Go installed ($GO_VER)"
else
  fail "Go not found in PATH" "Install Go (e.g. 'sudo dnf install golang' or 'sudo apt install golang-go')"
fi

# 2. Check Java / JDK 17
printf "\n2. Java Development Kit (JDK 17):\n"
JAVA_PATH=""
if test -n "${JAVA_HOME:-}" && test -x "${JAVA_HOME}/bin/java"
then JAVA_PATH="${JAVA_HOME}/bin/java"
elif test -x "${JAVA_17_HOME:-$HOME/.local/lib/jvm/jdk-17}/bin/java"
then JAVA_PATH="${JAVA_17_HOME:-$HOME/.local/lib/jvm/jdk-17}/bin/java"
elif command -v java >/dev/null 2>&1
then JAVA_PATH="$(command -v java)"
fi

if test -n "$JAVA_PATH" && "$JAVA_PATH" -version 2>&1 | grep -Eq '"17([." ])'
then
  JAVA_VER="$("$JAVA_PATH" -version 2>&1 | head -n 1)"
  pass "Java 17 found ($JAVA_VER at $JAVA_PATH)"
else
  fail "JDK 17 not found or not active" "Run 'make setup-java' (user-space) or install system package (make setup)"
fi

if command -v javac >/dev/null 2>&1 || test -x "${JAVA_17_HOME:-$HOME/.local/lib/jvm/jdk-17}/bin/javac"
then
  pass "javac compiler found"
else
  warn "javac compiler not found" "JDK devel package may be missing (needed if not using user-space JDK)"
fi

# 3. Check Android SDK and local.properties
printf "\n3. Android SDK & Configuration:\n"
SDK_DIR="${ANDROID_SDK_ROOT:-$HOME/Android/Sdk}"
PLATFORM="${ANDROID_PLATFORM:-android-34}"
BUILD_TOOLS="${ANDROID_BUILD_TOOLS:-34.0.0}"

if test -d "$SDK_DIR"
then pass "Android SDK root directory exists ($SDK_DIR)"
else fail "Android SDK root not found at $SDK_DIR" "Run 'make setup-android-sdk' to install in user space"
fi

if test -d "$SDK_DIR/platforms/$PLATFORM"
then pass "Android platform $PLATFORM installed"
else fail "Android platform $PLATFORM missing in $SDK_DIR/platforms" "Run 'make setup-android-sdk'"
fi

if test -d "$SDK_DIR/build-tools/$BUILD_TOOLS"
then pass "Android build-tools $BUILD_TOOLS installed"
else fail "Android build-tools $BUILD_TOOLS missing in $SDK_DIR/build-tools" "Run 'make setup-android-sdk'"
fi

if test -f "local.properties"
then
  if grep -q "sdk.dir" "local.properties"
  then pass "local.properties exists and specifies sdk.dir"
  else warn "local.properties exists but lacks sdk.dir" "Run 'make setup-local-properties'"
  fi
else
  fail "local.properties is missing" "Run 'make setup-local-properties' or 'make setup-android-sdk'"
fi

# 4. Check Android Tools & Utilities
printf "\n4. Development Utilities:\n"
if command -v adb >/dev/null 2>&1 || test -x "$SDK_DIR/platform-tools/adb"
then
  ADB_BIN="$(command -v adb 2>/dev/null || echo "$SDK_DIR/platform-tools/adb")"
  pass "adb found ($ADB_BIN)"
else
  warn "adb not found in PATH or SDK platform-tools" "Install android-tools via package manager or run 'make setup-android-sdk'"
fi

if command -v minisign >/dev/null 2>&1
then pass "minisign installed (required for release signing)"
else warn "minisign not found" "Install minisign for signing releases ('sudo dnf install minisign' / 'sudo apt install minisign')"
fi

# Summary
printf "\nAudit Summary: %d passed, %d warnings, %d failures\n" "$PASS_COUNT" "$WARN_COUNT" "$FAIL_COUNT"

if test "$FAIL_COUNT" -gt 0
then
  printf "${RED}Result: Environment has %d blocking issue(s). Follow the remediation hints above.${NC}\n" "$FAIL_COUNT"
  exit 1
else
  printf "${GREEN}Result: Environment is ready for smarthome development!${NC}\n"
  exit 0
fi
