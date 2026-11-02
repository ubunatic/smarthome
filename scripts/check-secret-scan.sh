#!/usr/bin/env bash
set -euo pipefail

# check-secret-scan.sh — Scans repo working tree and git revisions for sensitive household data,
# private keys, and forbidden tracked files before publication.

project_dir=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$project_dir"

pass() {
   printf '  ✓ %s\n' "$*"
}

fail() {
   printf 'ERROR: %s\n' "$*" >&2
   exit 1
}

printf 'Running secret scan...\n'

# 1. Check for tracked sensitive/build files
forbidden_tracked=$(git ls-files | grep -E '\.(jks|keystore|key|apk|aab)$|local\.properties' || true)
if test -n "$forbidden_tracked"
then fail "Found forbidden file types tracked in git: $forbidden_tracked"
fi
pass "No sensitive or binary artifact files tracked in git"

# Patterns constructed to avoid self-matching (ERE, case-insensitive; separators optional)
mac_pat='b''0[:\-]?37[:\-]?95[:\-]?3b[:\-]?1c[:\-]?9b'
mac_wifi_pat='dc''03[:-]?98[:-]?2f[:-]?63[:-]?0c'
mac_pc_pat='58''cd[:-]?c9[:-]?6a[:-]?52[:-]?bb'
mac_all="$mac_pat|$mac_wifi_pat|$mac_pc_pat"
host_pat='flim''merkasten|ott''opc|192\.168\.(1|178|179)\.'
msg_pat="$host_pat|$mac_all"

# 2. Check for private MAC address patterns in working tree
mac_findings=$(git grep -i -E -e "$mac_all" -- ':!scripts/check-secret-scan.sh' || true)
if test -n "$mac_findings"
then fail "Found household MAC address in working tree: $mac_findings"
fi
pass "No household MAC addresses found in working tree"

# 3. Check for specific household IP / hostnames in working tree
household_findings=$(git grep -i -E -e "$host_pat" -- ':!scripts/check-secret-scan.sh' || true)
if test -n "$household_findings"
then fail "Found household hostnames/IPs in working tree: $household_findings"
fi
pass "No household IPs/hostnames found in working tree"

# 4. Check for private key headers
private_keys=$(git grep -E -e '-----BEGIN ([A-Z ]+)?PRIVATE KEY-----' || true)
if test -n "$private_keys"
then fail "Found private key header in working tree: $private_keys"
fi
pass "No private key blocks found in working tree"

# 5. Check git commit history if git is available
if command -v git >/dev/null && test -d ".git"
then
   history_macs=$(git log --all -p -i -E -G "$mac_all" --oneline || true)
   if test -n "$history_macs"
   then fail "Found household MAC in git history: $history_macs"
   fi

   history_hosts=$(git log --all -p -i -E -G "$host_pat" --oneline || true)
   if test -n "$history_hosts"
   then fail "Found household hostnames/IPs in git history: $history_hosts"
   fi

   history_messages=$(git log --all -i -E --grep="$msg_pat" --oneline || true)
   if test -n "$history_messages"
   then fail "Found household identifiers in git commit messages: $history_messages"
   fi
   pass "Git history is clean of household identifiers"
fi

printf 'Secret scan passed successfully.\n'
