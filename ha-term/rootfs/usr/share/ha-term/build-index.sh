#!/bin/sh
# Embeds the terminal font into the bundled web terminal page, so the browser
# does not need the font installed.
set -eu
dir=/usr/share/ha-term
ttf=$(find /usr/share/fonts -name 'JetBrainsMonoNerdFontMono-Regular.ttf' | head -n 1)
test -n "$ttf"
test -f "$dir/template.html"

{
    printf '<style>@font-face{font-family:"Workspace Mono";src:url(data:font/ttf;base64,'
    base64 "$ttf" | tr -d '\n'
    printf ') format("truetype")}</style>'
} > "$dir/font.html"

# Insert before the first </head>.
awk -v font="$dir/font.html" '
    !done && (i = index($0, "</head>")) {
        printf "%s", substr($0, 1, i - 1)
        while ((getline line < font) > 0) printf "%s", line
        print substr($0, i)
        done = 1
        next
    }
    { print }
' "$dir/template.html" > "$dir/index.html"
test "$(wc -c < "$dir/index.html")" -gt "$(wc -c < "$dir/font.html")"
rm "$dir/font.html"
