#!/bin/sh
# Adds the terminal font to ttyd's own web page, so the browser does not
# need the font installed.
set -eu
dir=/usr/share/ha-term
ttf=$(find /usr/share/fonts -name 'JetBrainsMonoNerdFontMono-Regular.ttf' | head -n 1)
test -n "$ttf"

ttyd -d 1 -p 7999 -i lo sh &
pid=$!
for _ in 1 2 3 4 5 6 7 8 9 10; do
    wget -qO "$dir/upstream.html" http://127.0.0.1:7999/ && break
    sleep 1
done
kill "$pid"
grep -q '</head>' "$dir/upstream.html"

{
    printf '<style>@font-face{font-family:"Workspace Mono";src:url(data:font/ttf;base64,'
    base64 "$ttf" | tr -d '\n'
    printf ') format("truetype")}</style>'
    printf '<script>document.fonts.load(%s)</script>' "'16px \"Workspace Mono\"'"
} > "$dir/font.html"

# Insert before the first </head>. The page is mostly one very long line.
awk -v font="$dir/font.html" '
    !done && (i = index($0, "</head>")) {
        printf "%s", substr($0, 1, i - 1)
        while ((getline line < font) > 0) printf "%s", line
        print substr($0, i)
        done = 1
        next
    }
    { print }
' "$dir/upstream.html" > "$dir/index.html"
test "$(wc -c < "$dir/index.html")" -gt "$(wc -c < "$dir/font.html")"
rm "$dir/upstream.html" "$dir/font.html"
