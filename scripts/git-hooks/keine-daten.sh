#!/bin/sh
# Liest Dateipfade von stdin und bricht ab, wenn eine Datei Daten tragen könnte; das Repository ist
# öffentlich. Erlaubt sind nur die Formate, die es führt, dazu zählen Größe und Inhalt: Ein Abzug
# kann auch HTML, JSON oder SQL sein.
#
#   keine-daten.sh           die vorgemerkten Dateien (pre-commit)
#   keine-daten.sh COMMIT    die Dateien dieses Commits (pre-push)
stand=${1:-}
groesste=1048576 # Bytes; die größte geführte Datei ist eine Schrift mit rund 600 KB
hoechstens=20    # verschiedene Nummern in Kartenform; erfundene in den Tests: höchstens vier

bekanntes_format() {
	case "$1" in
	*.go | *.mod | *.sum | *.work | *.js | *.mjs | *.cjs | *.ts | *.svelte | *.css | *.sql | *.md) return 0 ;;
	*.sh | *.py | *.json | *.yml | *.yaml | *.properties | *.ttf | *.woff2 | *.svg) return 0 ;;
	frontend/index.html | frontend/src/assets/*.png | */schriften/*.txt | */testdata/*.xml) return 0 ;;
	scripts/deadcode_baseline.txt | scripts/git-hooks/pre-* | scripts/git-hooks/commit-msg) return 0 ;;
	# Die Hilfe im Programm, nur diese zwei Ordner. Den Inhalt eines Bilds liest hier niemand: Aufgenommen
	# wird an einer Wegwerf-Instanz mit erfundenen Namen (docs/SECURITY.md).
	frontend/src/lib/components/hilfe/bilder/*.webp | frontend/src/lib/components/hilfe/text/*.txt) return 0 ;;
	scripts/git-hooks/nie-oeffentlich.pl) return 0 ;;
	.gitignore | */.gitignore | .dockerignore | .env.example | */.npmrc | */.prettierrc | .git-blame-ignore-revs) return 0 ;;
	.github/codeowners | dockerfile | license) return 0 ;;
	esac
	return 1
}

verschiedene() { git cat-file blob "$1" | LC_ALL=C grep -aoE "$2" | LC_ALL=C sort -u | wc -l | tr -d ' '; }

fund=0
melde() {
	[ "$fund" = 0 ] && echo "✗ Daten-Dateien gehören nicht ins Repository (öffentlich auf GitHub):" >&2
	fund=1
	echo "    $1: $2" >&2
}

while IFS= read -r pfad; do
	[ -n "$pfad" ] || continue
	klein=$(printf '%s' "$pfad" | LC_ALL=C tr '[:upper:]' '[:lower:]')
	if ! bekanntes_format "$klein"; then
		melde "$pfad" "dieses Format führt das Repository nicht"
		continue
	fi
	if ! bytes=$(git cat-file -s "$stand:$pfad" 2>/dev/null); then
		melde "$pfad" "Inhalt nicht lesbar"
	elif [ "$bytes" -gt "$groesste" ]; then
		melde "$pfad" "$bytes Bytes, erlaubt sind $groesste"
	elif [ "$(verschiedene "$stand:$pfad" 'B[0-9]{11}')" -gt "$hoechstens" ]; then
		melde "$pfad" "viele Ausweisnummern"
	elif [ "$(verschiedene "$stand:$pfad" '\[[0-9]{4}\][^0-9]{1,8}[0-9]+')" -gt "$hoechstens" ]; then
		melde "$pfad" "viele Lesernummern"
	fi
done
exit "$fund"
