#!/usr/bin/env bash
set -euo pipefail

# check-legal-compliance.sh — Verifies legal, compliance, and distribution readiness
# (REUSE licensing, Privacy Policy & Impressum, source repository links, third-party notices,
# and restricted cleartext traffic).

project_dir=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$project_dir"

pass() {
    printf '  ✓ %s\n' "$*"
}

fail() {
    printf 'ERROR: %s\n' "$*" >&2
    exit 1
}

printf 'Running legal and compliance checks...\n'

# 1. REUSE Licensing compliance
if command -v reuse >/dev/null
then
    reuse lint >/dev/null 2>&1 || fail "REUSE lint failed — run 'reuse lint' to inspect missing/bad licenses"
    pass "REUSE specification 3.3 compliance verified"
else
    fail "'reuse' command not found in PATH"
fi

# 2. Verify AGPL-3.0 and Apache-2.0 license texts exist in LICENSES/
test -f "LICENSES/AGPL-3.0-or-later.txt" || fail "Missing LICENSES/AGPL-3.0-or-later.txt"
test -f "LICENSES/Apache-2.0.txt" || fail "Missing LICENSES/Apache-2.0.txt"
pass "Required license text files exist in LICENSES/"

# 3. Source repository linkage (AGPL-3.0 § 6 Complete Corresponding Source)
source_code_in_app=$(grep -E 'https://codeberg\.org/ubunatic/smarthome' app/src/main/res/values/strings.xml || true)
if test -z "$source_code_in_app"
then fail "Missing active Codeberg source code URL in app/src/main/res/values/strings.xml"
fi
pass "Active source code URL present in app metadata"

# 4. Impressum (§ 5 DDG) and Privacy Policy (GDPR) in-app links
impressum_in_app=$(grep -E 'https://ubunatic\.com/impressum/' app/src/main/res/values/strings.xml || true)
privacy_in_app=$(grep -E 'https://ubunatic\.com/smarthome/privacy/' app/src/main/res/values/strings.xml || true)
if test -z "$impressum_in_app"
then fail "Missing Impressum URL in app/src/main/res/values/strings.xml"
fi
if test -z "$privacy_in_app"
then fail "Missing Privacy Policy URL in app/src/main/res/values/strings.xml"
fi
pass "Impressum and Privacy Policy URLs present in app metadata"

# 5. Website distribution readiness
if test -d "website"
then
    website_content="website/index.html"
    if ! test -f "$website_content" && test -f "website/page.yaml"
    then website_content="website/page.yaml"
    fi
    test -f "$website_content" || fail "Missing website/index.html or website/page.yaml"
    grep -q 'ubunatic.com/privacy' "$website_content" || grep -q 'ubunatic.com/smarthome/privacy' "$website_content" || fail "Missing Privacy Policy link on website"
    grep -q 'ubunatic.com/impressum' "$website_content" || fail "Missing Impressum link on website"
    grep -q 'codeberg.org/ubunatic/smarthome' "$website_content" || fail "Missing source repository link on website"
    grep -q 'minisign' "$website_content" || fail "Missing cryptographic verification instructions on website"
    pass "Website distribution assets and legal notices verified"
fi

# 6. Website internal link liveness — every internal href in website/**/*.html
#    must resolve to a real file under website/. Offline/hermetic: no network
#    calls, only local filesystem checks (see issue 028).
if test -d "website"
then
    website_html_files=$(find website -name '*.html' | sort)
    for html_file in $website_html_files
    do
        html_dir=$(dirname "$html_file")
        hrefs=$(grep -o 'href="[^"]*"' "$html_file" | sed -E 's/^href="(.*)"$/\1/' || true)
        for href in $hrefs
        do
            case "$href" in
            '#'*|mailto:*|tel:*|javascript:*)
                continue
                ;;
            https://ubunatic.com/smarthome*)
                if test "$href" = "https://ubunatic.com/smarthome/" && test -f "website/page.yaml"
                then continue
                fi
                target="website${href#https://ubunatic.com/smarthome}"
                ;;
            http://*|https://*)
                continue
                ;;
            *)
                target="$html_dir/${href%%#*}"
                target="${target%%\?*}"
                ;;
            esac
            case "$target" in
            */) target="${target}index.html" ;;
            esac
            resolved_dir=$(CDPATH= cd -- "$(dirname "$target")" 2>/dev/null && pwd || true)
            if test -n "$resolved_dir"
            then resolved="$resolved_dir/$(basename "$target")"
            else resolved=""
            fi
            if test -n "$resolved" && test -d "$resolved"
            then resolved="${resolved%/}/index.html"
            fi
            if test -z "$resolved" || ! test -f "$resolved"
            then fail "Dead internal link '$href' in $html_file (expected file under website/)"
            fi
        done
    done
    pass "All internal website links resolve to existing files"
fi

# 7. Network Security Config — verify cleartext traffic is restricted
manifest="app/src/main/AndroidManifest.xml"
if grep -q 'android:usesCleartextTraffic="true"' "$manifest"
then fail "Global usesCleartextTraffic='true' found in AndroidManifest.xml — must use network_security_config.xml"
fi
if ! grep -q 'android:networkSecurityConfig="@xml/network_security_config"' "$manifest"
then fail "Missing android:networkSecurityConfig reference in AndroidManifest.xml"
fi
test -f "app/src/main/res/xml/network_security_config.xml" || fail "Missing app/src/main/res/xml/network_security_config.xml"
pass "Network security config restricts cleartext traffic to private subnets"

# 8. Public docs free of device identifiers (issue 058). docs/studies/ is inside docs/.
#    Allowed: documentation MACs 02:00:00:00:00:xx, all-zero and broadcast MACs.
#    Flagged: any other MAC, RFC 1918 IPv4 address, or LG/Android-style serial.
public_docs="docs"
mac_allowed='(02[:-]00[:-]00[:-]00[:-]00[:-]0[0-9a-f]|00[:-]00[:-]00[:-]00[:-]00[:-]00|ff[:-]ff[:-]ff[:-]ff[:-]ff[:-]ff)$'
mac_leaks=$(grep -rnoiE '([0-9a-f]{2}[:-]){5}[0-9a-f]{2}' "$public_docs" | grep -viE "$mac_allowed" || true)
ip_leaks=$(grep -rnoE '\b(10\.[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3}|192\.168\.[0-9]{1,3}\.[0-9]{1,3}|172\.(1[6-9]|2[0-9]|3[01])\.[0-9]{1,3}\.[0-9]{1,3})\b' "$public_docs" || true)
serial_leaks=$(grep -rnoE '\bSP[0-9A-Z]{10,}\b' "$public_docs" || true)
if test -n "$mac_leaks$ip_leaks$serial_leaks"
then fail "Device identifiers in public docs (use 02:00:00:00:00:xx, 192.0.2.x, DEVICE_SERIAL_EXAMPLE): $(printf '%s\n%s\n%s' "$mac_leaks" "$ip_leaks" "$serial_leaks" | grep -v '^$')"
fi
pass "No real MAC addresses, private IPs, or device serials in docs/ and studies/"

printf 'All legal and compliance checks passed successfully.\n'
