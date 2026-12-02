#!/bin/bash
# Frische Instanz und alle Aufnahmen der übrigen Kapitel hintereinander (rund 9 Minuten). Je Skript eine
# Ausgabe in der Ablage, am Ende „fertig“. Die Mailsenke muss laufen (mailsenke.py 2526 <Log>).
H=$(cd "$(dirname "$0")" && pwd)
A=${HILFE_ABLAGE:-/tmp/hilfe-aufnahme}
pgrep -f "node_modules/.bin/[p]laywright test" && { echo "fremder Browser-Lauf"; exit 1; }
bash "$H/frisch.sh" alles || exit 1
export E2E_BASE_URL=http://localhost:8101 E2E_DB_CONTAINER=hilfe-lauf
for n in a1 a2 a3 a4; do node "$H/aufnahme/$n.mjs" > "$A/$n.log" 2>&1; echo "$n exit=$?"; done
# Deutsche Monatsnamen im Bild: der volle Chromium mit --lang=de-DE, der Headless-Shell zeigt „December“.
AUFNAHME_KANAL=chromium node "$H/aufnahme/a4.mjs" bestellbericht > "$A/a4b.log" 2>&1; echo "bestellbericht exit=$?"
node "$H/aufnahme/a5.mjs" > "$A/a5.log" 2>&1; echo "a5 exit=$?"
echo fertig
