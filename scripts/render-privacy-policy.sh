#!/usr/bin/env bash
set -euo pipefail

# render-privacy-policy.sh — Renders docs/PrivacyPolicy.md into
# website/privacy/index.html, reusing the same layout, CSS, and REUSE
# conventions as website/index.html. docs/PrivacyPolicy.md remains the single
# source of truth; this script only produces a build artifact from it.

project_dir=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$project_dir"

src="docs/PrivacyPolicy.md"
out_dir="website/privacy"
out="$out_dir/index.html"

if ! test -f "$src"
then printf 'ERROR: missing %s\n' "$src" >&2
     exit 1
fi
mkdir -p "$out_dir"

body=$(awk '
function squeeze(s) {
    gsub(/[ \t]+/, " ", s)
    gsub(/^ +| +$/, "", s)
    return s
}
function flush_para() {
    if (para != "") {
        print "        <p>" inline(squeeze(para)) "</p>"
        para = ""
    }
}
function flush_li() {
    if (li != "") {
        print "          <li>" inline(squeeze(li)) "</li>"
        li = ""
    }
}
function flush_list() {
    if (in_list) {
        flush_li()
        print "        </ul>"
        in_list = 0
    }
}
function inline(s) {
    s = code(s)
    s = mdlink(s)
    s = autolink(s)
    return s
}
function code(s,    out, pre, m, inner) {
    out = ""
    while (match(s, /`[^`]+`/)) {
        pre = substr(s, 1, RSTART - 1)
        m = substr(s, RSTART, RLENGTH)
        inner = substr(m, 2, length(m) - 2)
        out = out pre "<code>" inner "</code>"
        s = substr(s, RSTART + RLENGTH)
    }
    return out s
}
function mdlink(s,    out, pre, m, i, txt, url) {
    out = ""
    while (match(s, /\[[^]]*\]\([^)]*\)/)) {
        pre = substr(s, 1, RSTART - 1)
        m = substr(s, RSTART, RLENGTH)
        i = index(m, "]")
        txt = substr(m, 2, i - 2)
        url = substr(m, i + 2, length(m) - i - 2)
        out = out pre "<a href=\"" url "\" rel=\"noopener\">" txt "</a>"
        s = substr(s, RSTART + RLENGTH)
    }
    return out s
}
function autolink(s,    out, pre, m, url) {
    out = ""
    while (match(s, /<https?:\/\/[^>]+>/)) {
        pre = substr(s, 1, RSTART - 1)
        m = substr(s, RSTART, RLENGTH)
        url = substr(m, 2, length(m) - 2)
        out = out pre "<a href=\"" url "\" rel=\"noopener\">" url "</a>"
        s = substr(s, RSTART + RLENGTH)
    }
    return out s
}
BEGIN { in_front = 0; front_seen = 0; in_list = 0; para = ""; li = ""; skipped_date = 0 }
/^---[ \t]*$/ && !front_seen {
    in_front = 1
    front_seen = 1
    next
}
in_front && /^---[ \t]*$/ {
    in_front = 0
    next
}
in_front { next }
/^# / {
    flush_para(); flush_list()
    next
}
# The "Effective date: ..." line is rendered separately as the page subtitle
# (see effective_date below); drop its one paragraph here so it is not
# duplicated in the body.
/^Effective date:/ && !skipped_date {
    skipped_date = 1
    next
}
/^## / {
    flush_para(); flush_list()
    print "        <h2 class=\"policy-heading\">" inline(substr($0, 4)) "</h2>"
    next
}
/^- / {
    flush_para()
    if (!in_list) {
        print "        <ul>"
        in_list = 1
    } else {
        flush_li()
    }
    li = substr($0, 3)
    next
}
/^[ \t]*$/ {
    flush_para(); flush_list()
    next
}
{
    if (in_list) {
        li = li " " $0
    } else if (para != "") {
        para = para " " $0
    } else {
        para = $0
    }
}
END { flush_para(); flush_list() }
' "$src")

title=$(awk -F': ' '/^title:/ { print $2; exit }' "$src")
effective_date=$(awk '/^Effective date:/ { sub(/^Effective date: */, ""); print; exit }' "$src")

cat > "$out" <<HTML
<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>${title} — Smarthome</title>
  <meta name="description" content="Smarthome Privacy Policy: local-network Android app, zero cloud, zero telemetry.">

  <link rel="icon" type="image/svg+xml" href="../logo.svg">
  <link rel="stylesheet" href="../index.css">
</head>
<body>
  <header class="site-head">
    <nav class="wrap nav" aria-label="Main navigation">
      <a class="brand" href="../index.html#top">
        <img class="brand-icon" src="../logo.svg" alt="Smarthome logo">
        <span>Smarthome</span>
      </a>
      <div class="nav-links">
        <a href="../index.html#top">Home</a>
        <a class="btn" href="https://codeberg.org/ubunatic/smarthome" rel="noopener">Codeberg</a>
      </div>
    </nav>
  </header>

  <main id="top">
    <section class="wrap" style="padding: 3.5rem 0;" aria-label="${title}">
      <h1 style="font-size: 2.25rem; font-weight: 800; letter-spacing: -0.02em; margin-bottom: 0.6rem;">${title}</h1>
      <p class="hero-note" style="margin-bottom: 2rem;">${effective_date}</p>
      <div class="policy-body">
${body}
      </div>
    </section>
  </main>

  <footer>
    <div class="wrap">
      <div class="footer-nav">
        <div class="brand">
          <img class="brand-icon" src="../logo.svg" alt="Smarthome logo">
          <span>Smarthome</span>
        </div>
        <div class="footer-links">
          <a href="../privacy/">Privacy Policy</a>
          <a href="https://ubunatic.com/impressum/">Impressum</a>
          <a href="https://codeberg.org/ubunatic/smarthome">Source Code</a>
          <a href="https://ubunatic.com/">Ubunatic</a>
        </div>
      </div>
      <p style="font-size: 0.82rem; color: var(--muted);">
        Copyright &copy; 2026 Uwe Jugel &lt;uwe@ubunatic.com&gt;. Licensed under GNU AGPL-3.0-or-later.
      </p>
    </div>
  </footer>
</body>
</html>
HTML

printf 'Rendered %s -> %s\n' "$src" "$out"
