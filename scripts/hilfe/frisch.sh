#!/bin/bash
# Frische Wegwerf-Instanz für die Aufnahmen der Hilfe: Backend aus diesem Repository, eigene Datenbank im
# Container hilfe-lauf, erfundene Welt, Port 8101. Vorher im Ordner frontend `npm run build`.
# Aufruf: frisch.sh [alles] — ohne „alles“ nur welt.sql (die Theke), mit „alles“ auch welt2.sql und
# welt3.mjs (die übrigen Kapitel). Ablage: HILFE_ABLAGE, sonst /tmp/hilfe-aufnahme.
H=$(cd "$(dirname "$0")" && pwd)
R=$(cd "$H/../.." && pwd)
A=${HILFE_ABLAGE:-/tmp/hilfe-aufnahme}
mkdir -p "$A/inst"
export PATH="/opt/homebrew/opt/libpq/bin:$PATH" INSTANZ_REPO=$R
export INSTANZ_ENV="SMTP_HOST=127.0.0.1 SMTP_PORT=2526 SMTP_ALLOW_PLAINTEXT=true SMTP_FROM=bibliothek@schule.example ${INSTANZ_ENV:-}"
python3 "$H/instanz.py" stop "$A/inst"
: > "$A/inst/backend.log"
python3 "$H/instanz.py" start "$A/inst" "$R/frontend/dist" || exit 1
# Ohne eigene Cover holte die Instanz fremde aus dem Netz; solche Bilder gehören nicht in die Hilfe.
python3 "$H/cover.py" "$A/inst/lauf/uploads" || exit 1
for f in welt ${1:+welt2}; do
	docker exec -i hilfe-lauf psql -q -U postgres -d bibliothek -v ON_ERROR_STOP=1 < "$H/$f.sql" > "$A/$f.log" 2>&1 ||
		{ echo "$f gescheitert"; tail -3 "$A/$f.log"; exit 1; }
done
[ -n "$1" ] && E2E_BASE_URL=http://localhost:8101 E2E_DB_CONTAINER=hilfe-lauf node "$H/aufnahme/welt3.mjs"
echo fertig
