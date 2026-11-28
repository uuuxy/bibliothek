#!/bin/sh
# Gibt die Tabellen einer Altsoftware-Sicherung als CSV aus, in der Form, die cmd/altsoftware-altbestand
# liest. Die Liste der Tabellen steht nur hier; scripts/altsoftware_uebernahme.sh und die Generalprobe
# rufen dieses Skript.
#
#   scripts/altsoftware_export.sh QUELLE ZIEL
#
#   QUELLE  altsoftware.mdb aus der Datensicherung von Altsoftware (gelesen mit mdb-export) oder ein
#           Verzeichnis mit den CSVs derselben Form
#   ZIEL    Verzeichnis für die CSVs
#
# POSIX-sh statt bash: Das Skript läuft auch im Container des Programms (Alpine, ohne bash).
set -eu

TABELLEN="Titel Exemplar Verlag Medienart Personen Personen_Zuordnung Leser Leser_UG Verleih
Schlagworte Schlag_zuord Verweise_Schlagworte Verweis_Zu_Schlagworte Interessenskreis IntZuMed"
# Ohne Ersatzetiketten und ohne Karten des Herstellers fehlen diese beiden Tabellen; die
# Übernahme rechnet dann mit den Nummern aus Altsoftware. Leser_OG trägt die Art, seit die
# Untergruppe die Klasse nennt; ohne sie hält eine solche Gruppe den Lauf an.
WAHLWEISE="FremdLeserNummer FremdBarcode Leser_OG"

[ $# -eq 2 ] || {
	echo "Aufruf: $0 QUELLE ZIEL" >&2
	exit 1
}
QUELLE=$1
ZIEL=$2
klein() { echo "$1" | tr '[:upper:]' '[:lower:]'; }

mkdir -p "$ZIEL"
if [ -d "$QUELLE" ]; then
	cp "$QUELLE"/*.csv "$ZIEL"/
else
	command -v mdb-export >/dev/null || {
		echo "mdb-export fehlt (mdbtools)" >&2
		exit 1
	}
	vorhanden=$(mdb-tables -1 "$QUELLE")
	for t in $TABELLEN $WAHLWEISE; do
		if printf '%s\n' "$vorhanden" | grep -qx "$t"; then
			mdb-export "$QUELLE" "$t" >"$ZIEL/$(klein "$t").csv"
		fi
	done
fi
for t in $TABELLEN; do
	[ -s "$ZIEL/$(klein "$t").csv" ] || {
		echo "Tabelle $t fehlt in der Sicherung" >&2
		exit 1
	}
done
echo "$(find "$ZIEL" -name '*.csv' | wc -l | tr -d ' ') Tabellen"
