#!/usr/bin/env bash
# Generalprobe: ein Paket aus altsoftware-paket in eine frische, abgeschottete Datenbank übernehmen und
# durch die Anwendung prüfen — Neuaufbau aus den Migrationen, Übernahme über die Türen der Seite,
# Theke, Fotos, Mahnwesen, Nachtsicherung und Wiederherstellung nach
# docs/resilience_and_recovery.md 2a. Bedienung: docs/SCRIPTS.md, Abschnitt 1b.
#
#   ALTSOFTWARE_PASSWORT=… scripts/generalprobe/generalprobe.sh PAKET [--behalten]
#
#   PAKET       die Datei aus altsoftware-paket, die auch die Schule einspielt
#   --behalten  lässt Stack und Arbeitsverzeichnis stehen. Dort liegen Personendaten: danach
#               selbst löschen (die Befehle stehen am Ende der Ausgabe)
#
# Personendaten: Die ausgepackten Tabellen, Protokoll und Dumps liegen nur im Arbeitsverzeichnis
# (mktemp, 700) und werden am Ende gelöscht, der Stack mit `down -v`. Ausgegeben werden Zählungen
# und Nummern, nie ein Name. Nichts verlässt den Rechner: Das Backend hat keinen Weg ins
# Internet (geprüft, bevor Daten hineinkommen), die Nachtsicherung läuft ohne S3 und ohne Mail.
#
# Rückgabe: 0 = jede Prüfung bestanden, 1 = eine Prüfung abgewichen oder die Probe abgebrochen.
set -euo pipefail

HIER="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
WURZEL="$(cd "$HIER/../.." && pwd)"
COMPOSE=(docker compose -f "$HIER/docker-compose.yml")
DB="postgresql://postgres:probe-nur-lokal@127.0.0.1:5436"
NETZ=bibliothek-probe_intern
SCHLUESSEL=probe-backup-schluessel-nur-lokal-32-zeichen
[ -d /opt/homebrew/opt/libpq/bin ] && PATH="/opt/homebrew/opt/libpq/bin:$PATH"

PAKET="" BEHALTEN=0
while [ $# -gt 0 ]; do
	case "$1" in
	--behalten) BEHALTEN=1; shift ;;
	-h | --help) sed -n '2,20p' "$0"; exit 0 ;;
	*) PAKET="$1"; shift ;;
	esac
done
[ -n "$PAKET" ] && [ -f "$PAKET" ] || { echo "Aufruf: ALTSOFTWARE_PASSWORT=… $0 PAKET [--behalten]" >&2; exit 1; }
[ -n "${ALTSOFTWARE_PASSWORT:-}" ] || { echo "Das Passwort des Pakets fehlt (ALTSOFTWARE_PASSWORT)" >&2; exit 1; }
export ALTSOFTWARE_PASSWORT
PAKET="$(cd "$(dirname "$PAKET")" && pwd)/$(basename "$PAKET")"

ABWEICHUNGEN=()
ok() { printf '  ok          %s\n' "$*"; }
abweichung() { printf '  ABWEICHUNG  %s\n' "$*"; ABWEICHUNGEN+=("$*"); }
pruefe() { if [ "$1" = "$2" ]; then ok "$3"; else abweichung "$3 (ist $1, soll $2)"; fi; }
abbruch() { printf '\nABBRUCH: %s\n' "$*"; exit 1; }
schritt() { printf '\n== %s\n' "$*"; }
sql() { PGOPTIONS='--client-min-messages=warning' psql -X -q -tA "$DB/${2:-bibliothek}" -c "$1"; }

ARBEIT="$(mktemp -d "${TMPDIR:-/tmp}/generalprobe.XXXXXX")"
chmod 700 "$ARBEIT"
aufraeumen() {
	docker rm -f probe-restore-backend >/dev/null 2>&1 || true
	if [ "$BEHALTEN" = 1 ]; then
		printf '\nStehen gelassen (Personendaten): %s und der Stack. Löschen mit:\n' "$ARBEIT"
		printf '  %s down -v && rm -rf %s\n' "${COMPOSE[*]}" "$ARBEIT"
		return
	fi
	"${COMPOSE[@]}" down -v --remove-orphans >/dev/null 2>&1 || true
	rm -rf "$ARBEIT"
	printf '\nAufgeräumt: Stack samt Volumes und Arbeitsverzeichnis gelöscht.\n'
}
trap aufraeumen EXIT

schritt "Werkzeuge"
for w in docker go python3 psql pg_dump; do command -v "$w" >/dev/null || abbruch "$w fehlt"; done
docker info >/dev/null 2>&1 || abbruch "Docker läuft nicht"
pg_dump --version | grep -q ' 18\.' || abbruch "pg_dump muss Version 18 sein (wie der Server): $(pg_dump --version)"
STAND="$(git -C "$WURZEL" rev-parse --short HEAD)"
echo "  Stand $STAND, Paket $(basename "$PAKET"), Arbeitsverzeichnis $ARBEIT"
[ -z "$(git -C "$WURZEL" status --porcelain)" ] ||
	echo "  Achtung: Der Arbeitsbaum ist nicht sauber — das Image enthält Änderungen, die in keinem Commit stehen."

schritt "Neuaufbau: Image bauen, leere Datenbank, Migrationen beim Start"
"${COMPOSE[@]}" down -v --remove-orphans >/dev/null 2>&1 || true
docker build --build-arg GIT_COMMIT="$(git -C "$WURZEL" rev-parse HEAD)" -t bibliothek-probe:latest "$WURZEL" >"$ARBEIT/build.log" 2>&1 ||
	abbruch "docker build scheiterte (build.log)"
"${COMPOSE[@]}" up -d >"$ARBEIT/up.log" 2>&1 || abbruch "Stack startet nicht (Port 5436 belegt?)"
for _ in $(seq 1 60); do
	[ "$(docker exec bibliothek-werkzeug-probe curl -s -o /dev/null -w '%{http_code}' http://bibliothek-backend-probe:8086/health || true)" = 200 ] && break
	sleep 2
done
pruefe "$(docker exec bibliothek-werkzeug-probe curl -s -o /dev/null -w '%{http_code}' http://bibliothek-backend-probe:8086/health || true)" 200 "Backend antwortet"
pruefe "$(sql 'SELECT count(*) FROM schema_migrations')" "$(find "$WURZEL/migrations" -maxdepth 1 -name '*.sql' | wc -l | tr -d ' ')" "alle Migrationen eingetragen"

schritt "Abschottung, bevor Daten hineinkommen"
if docker exec bibliothek-backend-probe sh -c 'wget -T 5 -q -O /dev/null https://www.google.com' >/dev/null 2>&1; then
	abbruch "Das Backend erreicht das Internet"
fi
ok "Backend ohne Weg ins Internet"
pruefe "$(docker inspect -f '{{range $n, $_ := .NetworkSettings.Networks}}{{$n}} {{end}}' bibliothek-backend-probe | xargs)" "$NETZ" "Backend nur am Netz $NETZ"

schritt "Werkzeuge bauen, Tabellen des Pakets auspacken (für die Vergleiche am Ende)"
(cd "$WURZEL" && go build -o "$ARBEIT/paket-auspacken" scripts/generalprobe/paket_auspacken.go &&
	go build -o "$ARBEIT/restore-backup" ./cmd/restore-backup &&
	go build -o "$ARBEIT/nachtsicherung" scripts/generalprobe/nachtsicherung.go) || abbruch "go build scheiterte"
ausgabe="$("$ARBEIT/paket-auspacken" "$PAKET" "$ARBEIT/export")" || abbruch "Das Paket ließ sich nicht öffnen (Passwort in ALTSOFTWARE_PASSWORT?)"
echo "  $ausgabe"
zeilen() { python3 "$HIER/probe_host.py" zeilen "$ARBEIT/export" "$1"; }

schritt "Übernahme über die Türen der Seite (über das Netz $NETZ)"
mkdir "$ARBEIT/probe"
cp "$HIER/tuer.py" "$HIER/uebernahme.py" "$HIER/theke.py" "$ARBEIT/probe/"
im_netz() { docker run --rm --network "$NETZ" -e ALTSOFTWARE_PASSWORT -v "$ARBEIT/probe:/probe" \
	-v "$PAKET:/paket/Uebernahme.altsoftware:ro" python:3.13-alpine python "/probe/$1"; }
wert() { python3 -c "import json,sys; d=json.load(open('$ARBEIT/probe/$1')); print($2)"; }
code=0; im_netz uebernahme.py || code=$?
pruefe "$code" 0 "Übernahme ohne Abweichung"
[ -f "$ARBEIT/probe/uebernahme.json" ] || abbruch "Die Übernahme kam nicht zu Ende"
zahl() { wert uebernahme.json "d['$1']"; }
alles() { python3 "$HIER/probe_alles.py" "$1" "$ARBEIT/export" "${@:2}"; }
pruefe "$(sql 'SELECT count(*) FROM buecher_titel')" "$(($(zeilen titel) + $(alles fehlende)))" \
	"jeder Titel des Pakets steht in der Datenbank, dazu $(alles fehlende), die nur an ihren Exemplaren stehen"
pruefe "$(sql 'SELECT count(*) FROM buecher_exemplare')" "$(zahl exemplare)" "so viele Exemplare, wie die Übernahme nennt"
pruefe "$(($(zahl exemplare) + $(zahl exemplare_bedarf)))" "$(zeilen exemplar)" \
	"jedes Exemplar des Pakets ist angekommen oder nur als Bedarf erfasst"
pruefe "$(($(zahl schueler) + $(zahl kollegium) + $(zahl leser_leer)))" "$(zeilen leser)" \
	"jeder Leser des Pakets ist angekommen oder leer"
pruefe "$(sql "SELECT count(*) FROM leser WHERE id NOT IN (SELECT leser_id FROM benutzer
	WHERE email = 'probe-admin@test.local' AND leser_id IS NOT NULL)")" "$(($(zahl schueler) + $(zahl kollegium)))" \
	"so viele Leser in der Datenbank"
pruefe "$(zahl ausleihen) $(zahl ausleihen_fehlen)" "$(zeilen verleih) 0" "jede Ausleihe des Pakets ist angekommen"
pruefe "$(sql 'SELECT count(*) FROM ausleihen')" "$(($(zahl ausleihen) + $(zahl ausleihen_frueher)))" "so viele Ausleihen in der Datenbank"
pruefe "$(zahl fotos_fehlen) $(sql 'SELECT count(*) FROM schueler_fotos')" "0 $(zahl fotos)" "jedes Foto steht am Leser"
# Die Nichtsortierzeichen der bisherigen Bibliothekssoftware („¬Die¬ schwarze Katze") gehören weder zum Titel noch zum Namen.
pruefe "$(sql "SELECT count(*) FROM buecher_titel WHERE concat(titel, untertitel, autor) LIKE '%¬%'")" 0 \
	"kein Titel trägt ein Nichtsortierzeichen (im Paket: $(grep -c '¬' "$ARBEIT/export/titel.csv" || true) Zeilen)"
# Titeltexte stehen mit einem Leerzeichen zwischen den Wörtern (Migration 160); die bisherige Bibliothekssoftware führt
# Titel mit zwei Leerzeichen in Folge und mit geschütztem Leerzeichen.
pruefe "$(sql "SELECT count(*) FROM buecher_titel WHERE concat_ws('|', titel, untertitel, autor, verlag) ~ ('  |' || chr(160))")" 0 \
	"kein Titel trägt Leerraum in Folge (im Paket: $(python3 "$HIER/probe_host.py" leerraum "$ARBEIT/export") Titel)"
# Die Auflage unterscheidet zwei Ausgaben desselben Buchs; verglichen wird je Titel.
sql "SELECT json_build_object('id', erweiterte_eigenschaften->>'altsoftware_id', 'auflage', coalesce(auflage, ''))
	FROM buecher_titel" >"$ARBEIT/auflagen.txt"
auflagen="$(python3 "$HIER/probe_host.py" auflage "$ARBEIT/export" "$ARBEIT/auflagen.txt")" || abbruch "Vergleich der Auflagen scheiterte"
read -r abweichend verglichen im_export <<<"$auflagen"
pruefe "$abweichend von $verglichen" "0 von $(sql 'SELECT count(*) FROM buecher_titel')" \
	"die Auflage steht an jedem Titel wie in der bisherigen Bibliothekssoftware (im Paket: $im_export Titel mit Auflage)"
# Was die bisherige Bibliothekssoftware am Leser führt: Anschrift (das Kollegium hat keine) und Telefon für Mahnung und Rechnung,
# E-Mail, Bemerkung und das Kürzel, mit dem sich eine Lehrkraft anmeldet. Verglichen wird je Leser.
# Die Buchungsnummer steht hinter der Herkunftsmarke, die die Übernahme schreibt (schreiber_schueler.go).
sql "SELECT json_build_object('id', coalesce(substring(l.lusd_id from '^altsoftware:(.+)'), ''), 'ausweis', coalesce(l.barcode_id, ''), 'art', l.art,
	'strasse', coalesce(l.strasse, ''), 'plz', coalesce(l.plz, ''), 'ort', coalesce(l.ort, ''), 'telefon', coalesce(l.telefon, ''),
	'email', coalesce(l.eltern_email, ''), 'bemerkung', coalesce(l.bemerkung, ''), 'kuerzel', coalesce(b.ldap_kennung, ''),
	'konto', b.id IS NOT NULL)
	FROM leser l LEFT JOIN benutzer b ON b.leser_id = l.id
	WHERE b.email IS DISTINCT FROM 'probe-admin@test.local'" >"$ARBEIT/leser.txt"
leser="$(python3 "$HIER/probe_host.py" leser "$ARBEIT/export" "$ARBEIT/leser.txt")" || abbruch "Vergleich der Leser scheiterte"
read -r abweichend verglichen strasse telefon mail bemerkung kuerzel <<<"$leser"
pruefe "$abweichend von $verglichen" "0 von $(($(zahl schueler) + $(zahl kollegium)))" \
	"was die bisherige Bibliothekssoftware am Leser führt, steht an jedem (Straße $strasse, Telefon $telefon, E-Mail $mail, Bemerkung $bemerkung, Kürzel $kuerzel)"
# Was die bisherige Bibliothekssoftware am Titel führt und wofür das Programm kein Feld hat.
sql "SELECT erweiterte_eigenschaften || jsonb_build_object('isbn', coalesce(isbn, '')) FROM buecher_titel" >"$ARBEIT/titelangaben.txt"
angaben="$(python3 "$HIER/probe_host.py" titel "$ARBEIT/export" "$ARBEIT/titelangaben.txt")" || abbruch "Vergleich der Titel scheiterte"
read -r abweichend verglichen mit_angabe mit_reihe <<<"$angaben"
pruefe "$abweichend von $verglichen" "0 von $(sql 'SELECT count(*) FROM buecher_titel')" \
	"die weiteren Angaben stehen an jedem Titel wie in der bisherigen Bibliothekssoftware ($mit_angabe mit einer Angabe, $mit_reihe mit Reihe)"
# Hinweis, Lieferant und Spende; verglichen wird je Exemplar.
sql "SELECT json_build_object('id', erweiterte_eigenschaften->>'altsoftware_id', 'notiz', coalesce(zustand_notiz, ''),
	'hinweis', coalesce(erweiterte_eigenschaften->>'altsoftware_hinweis', ''), 'eigentum', coalesce(eigentum, ''),
	'lieferant', coalesce(erweiterte_eigenschaften->>'altsoftware_lieferant', ''))
	FROM buecher_exemplare" >"$ARBEIT/exemplare.txt"
exemplare="$(python3 "$HIER/probe_host.py" exemplar "$ARBEIT/export" "$ARBEIT/exemplare.txt")" || abbruch "Vergleich der Exemplare scheiterte"
read -r abweichend verglichen mit_hinweis gespendet <<<"$exemplare"
pruefe "$abweichend von $verglichen" "0 von $(zahl exemplare)" \
	"Hinweis, Lieferant und Spende stehen an jedem Exemplar wie in der bisherigen Bibliothekssoftware ($mit_hinweis mit Hinweis, $gespendet als Spende)"
# Was nicht mehr läuft oder nicht mehr im Bestand ist, Zeile für Zeile.
sql "WITH nummern AS MATERIALIZED (SELECT id, altdaten->0->'Leser'->0->>'Buchungsnummer' AS nr FROM leser)
	SELECT json_build_array(e.erweiterte_eigenschaften->>'altsoftware_id', (a.ausgeliehen_am AT TIME ZONE 'UTC')::date,
	(a.rueckgabe_am AT TIME ZONE 'UTC')::date, coalesce(n.nr, ''))
	FROM ausleihen a JOIN buecher_exemplare e ON e.id = a.exemplar_id LEFT JOIN nummern n ON n.id = a.schueler_id
	WHERE a.rueckgabe_frist = a.rueckgabe_am" >"$ARBEIT/frueher.txt"
vergleich="$(alles frueher "$ARBEIT/frueher.txt")" || abbruch "Vergleich der früheren Ausleihen scheiterte"
read -r abweichend verglichen ohne_leser <<<"$vergleich"
pruefe "$abweichend von $verglichen" "0 von $(zahl ausleihen_frueher)" \
	"jede frühere Ausleihe steht mit Buch, Leser und beiden Daten da wie in der bisherigen Bibliothekssoftware ($ohne_leser ohne Leser: Den gibt es in der bisherigen Bibliothekssoftware nicht mehr, oder sie steht nur am Exemplar)"
sql "SELECT json_build_array(barcode, titel, signatur, coalesce(zugang_am::text, ''), (abgang_am AT TIME ZONE 'UTC')::date)
	FROM geloeschte_exemplare" >"$ARBEIT/abgang.txt"
vergleich="$(alles abgang "$ARBEIT/abgang.txt")" || abbruch "Vergleich der ausgesonderten Bücher scheiterte"
read -r abweichend verglichen nie <<<"$vergleich"
pruefe "$abweichend von $verglichen" "0 von $(zahl ausgesondert)" \
	"jedes ausgesonderte Buch steht im Abgangsbuch wie in der bisherigen Bibliothekssoftware ($nie nie eingetroffene nur in den Altdaten)"
sql "SELECT json_build_array((b.bestelldatum AT TIME ZONE 'UTC')::date, b.gesamtbetrag::text, coalesce((SELECT string_agg(
	e.erweiterte_eigenschaften->>'altsoftware_id', ' ' ORDER BY e.erweiterte_eigenschaften->>'altsoftware_id' COLLATE \"C\")
	FROM buecher_exemplare e WHERE e.bestellung_id = b.id), ''), (SELECT coalesce(json_agg(json_build_array(p.titel_name,
	coalesce(p.isbn, ''), p.menge, p.einzelpreis::text, coalesce(t.erweiterte_eigenschaften->>'altsoftware_id', ''))), '[]')
	FROM bestellungen_positionen p LEFT JOIN buecher_titel t ON t.id = p.titel_id WHERE p.bestellung_id = b.id))
	FROM bestellungen_verlauf b" >"$ARBEIT/bestellungen.txt"
vergleich="$(alles bestellung "$ARBEIT/bestellungen.txt")" || abbruch "Vergleich der Bestellungen scheiterte"
read -r abweichend verglichen exemplare positionen <<<"$vergleich"
pruefe "$abweichend von $verglichen" "0 von $(zahl bestellungen)" \
	"jede Bestellung steht mit Tag, Betrag, Exemplaren und Positionen da wie in der bisherigen Bibliothekssoftware ($exemplare Exemplare, $positionen Positionen)"
sql "SELECT json_build_object('tabelle', tabelle, 'teil', teil, 'zeilen', zeilen, 'inhalt', inhalt) FROM altdaten ORDER BY tabelle, teil" \
	>"$ARBEIT/altdaten.txt"
sql "SELECT json_build_object('art', l.art, 'mail', lower(coalesce(b.email, l.eltern_email, '')), 'vorname', l.vorname,
	'nachname', l.nachname, 'geburtsdatum', coalesce(l.geburtsdatum::text, ''), 'telefon', coalesce(l.telefon, ''),
	'bemerkung', coalesce(l.bemerkung, ''), 'strasse', coalesce(l.strasse, ''), 'plz', coalesce(l.plz, ''),
	'ort', coalesce(l.ort, ''), 'altdaten', l.altdaten)
	FROM leser l LEFT JOIN benutzer b ON b.leser_id = l.id WHERE l.altdaten IS NOT NULL" >"$ARBEIT/altdaten_leser.txt"
vergleich="$(alles altdaten "$ARBEIT/altdaten.txt" "$ARBEIT/altdaten_leser.txt")" || abbruch "Vergleich der Altdaten scheiterte"
read -r abweichend tabellen verglichen <<<"$vergleich"
pruefe "$abweichend" 0 "jede Zeile und jede Spalte aller $tabellen Tabellen steht in der Datenbank ($verglichen Zeilen verglichen)"
echo "  Protokoll nach Grund (ohne Werte):"
python3 "$HIER/probe_host.py" protokoll "$ARBEIT/probe/protokoll.txt"
echo "  In der Datenbank: $(sql "SELECT count(*) || ' Titel, ' || (SELECT count(*) FROM buecher_exemplare) || ' Exemplare, ' ||
	(SELECT count(*) FROM leser WHERE art = 'schueler') || ' Schüler, ' || (SELECT count(*) FROM leser WHERE art <> 'schueler') ||
	' im Kollegium, ' || (SELECT count(*) FROM ausleihen) || ' Ausleihen, davon offen ' ||
	(SELECT count(*) FROM ausleihen WHERE rueckgabe_am IS NULL) FROM buecher_titel")"

schritt "Theke (über das Netz $NETZ, wie die Oberfläche)"
sql "SELECT e.erweiterte_eigenschaften->>'altsoftware_exemplarnr' FROM buecher_exemplare e
	WHERE EXISTS (SELECT 1 FROM ausleihen a WHERE a.exemplar_id = e.id AND a.rueckgabe_am IS NULL)" >"$ARBEIT/verliehen.txt"
python3 "$HIER/probe_host.py" stichprobe "$ARBEIT/export" "$ARBEIT/verliehen.txt" "$ARBEIT/probe/stichprobe.json"
sql "SELECT json_build_object('id', l.id, 'ausweis', l.barcode_id) FROM leser l
	WHERE l.art = 'schueler' AND NOT l.ist_gesperrt AND NOT l.ist_abgaenger AND l.deleted_at IS NULL
	  AND l.barcode_id IS NOT NULL AND NOT EXISTS (SELECT 1 FROM ausleihen a WHERE a.schueler_id = l.id AND a.rueckgabe_am IS NULL)
	ORDER BY l.barcode_id LIMIT 1" >"$ARBEIT/probe/leser.json"
sql "SELECT l.barcode_id FROM schueler_fotos f JOIN leser l ON l.id = f.schueler_id" >"$ARBEIT/probe/karten_mit_foto.txt"
code=0; im_netz theke.py || code=$?
pruefe "$code" 0 "Theke ohne Abweichung"
BUCH="$(wert stichprobe.json "d['frei'][-1]['scan']")" LESER="$(wert leser.json "d['id']")"
pruefe "$(psql -X -q -tA "$DB/bibliothek" -v buch="$BUCH" -v leser="$LESER" <<'SQL'
SELECT count(*) FROM ausleihen a JOIN buecher_exemplare e ON e.id = a.exemplar_id
WHERE e.barcode_id = :'buch' AND a.schueler_id = :'leser' AND a.rueckgabe_am IS NOT NULL
SQL
)" 1 "Ausleihe und Rückgabe stehen in der Datenbank"
ALT="$(wert stichprobe.json "(d['verliehen'] or {}).get('scan', '')")"
if [ -n "$ALT" ]; then
	pruefe "$(psql -X -q -tA "$DB/bibliothek" -v buch="$ALT" <<'SQL'
SELECT count(*) FROM ausleihen a JOIN buecher_exemplare e ON e.id = a.exemplar_id
WHERE e.barcode_id = :'buch' AND a.rueckgabe_am IS NULL
SQL
)" 0 "das in der bisherigen Bibliothekssoftware verliehene Buch ist zurück"
fi

schritt "Nachtsicherung (Code des Jobs, ohne S3 und Mail)"
mkdir "$ARBEIT/sicherung"
env -i PATH="$PATH" DATABASE_URL="$DB/bibliothek?sslmode=disable" BACKUP_DIR="$ARBEIT/sicherung" \
	BACKUP_ENCRYPTION_KEY="$SCHLUESSEL" "$ARBEIT/nachtsicherung" >"$ARBEIT/sicherung.out" 2>&1 || true
ENC="$(ls -t "$ARBEIT"/sicherung/backup_*.sql.gz.enc 2>/dev/null | head -1)"
grep -q "Backup: completed successfully" "$ARBEIT/sicherung.out" && [ -n "$ENC" ] ||
	abbruch "Nachtsicherung ohne Datei (sicherung.out)"
ok "Sicherung $(basename "$ENC"), $(du -h "$ENC" | cut -f1)"

schritt "Wiederherstellung nach resilience_and_recovery.md 2a, in eine Wegwerf-Datenbank"
DUMP="$ARBEIT/wiederherstellung.sql"
BACKUP_ENCRYPTION_KEY="$SCHLUESSEL" "$ARBEIT/restore-backup" "$ENC" "$DUMP" >"$ARBEIT/restore.out" 2>&1 ||
	abbruch "restore-backup scheiterte (restore.out)"
sql "DROP DATABASE IF EXISTS bibliothek_restore" postgres
sql "CREATE DATABASE bibliothek_restore" postgres
code=0; psql -X -q -v ON_ERROR_STOP=1 "$DB/bibliothek_restore" -f "$DUMP" >"$ARBEIT/einspielen.out" 2>&1 || code=$?
pruefe "$code" 0 "Einspielen mit ON_ERROR_STOP"
# Schritt 7 der Anleitung, wörtlich: Zeilen je Tabelle im Dump gegen die Datenbank.
for t in leser buecher_titel buecher_exemplare ausleihen audit_logs; do
	im_dump=$(awk -v kopf="COPY public.$t " 'index($0, kopf) == 1 {f = 1; next} /^\\\.$/ {f = 0} f' "$DUMP" | wc -l | tr -d ' ')
	pruefe "$(sql "SELECT count(*) FROM $t" bibliothek_restore) $(sql "SELECT count(*) FROM $t")" "$im_dump $im_dump" \
		"$t: wiederhergestellt / vorher = Dump ($im_dump)"
done
aufbau="SELECT (SELECT count(*) FROM information_schema.tables WHERE table_schema = 'public') || ' ' ||
	(SELECT count(*) FROM pg_indexes WHERE schemaname = 'public') || ' ' || (SELECT count(*) FROM pg_trigger WHERE NOT tgisinternal)"
pruefe "$(sql "$aufbau" bibliothek_restore)" "$(sql "$aufbau")" "Tabellen, Indizes, Trigger gleich"
docker run -d --rm --name probe-restore-backend --network "$NETZ" -e PORT=8087 -e APP_ENV=local \
	-e "DATABASE_URL=postgres://postgres:probe-nur-lokal@bibliothek-db-probe:5432/bibliothek_restore?sslmode=disable" \
	-e JWT_SECRET=probe-jwt-secret-nur-lokal-mindestens-32-zeichen -e 'APP_ENCRYPTION_KEY=probe-aes-key-32-zeichen-lokal!!' \
	-e IMAP_HOST=mock -e SMTP_HOST=127.0.0.1 -e SMTP_PORT=9 bibliothek-probe:latest >/dev/null
for _ in $(seq 1 30); do
	[ "$(docker exec bibliothek-werkzeug-probe curl -s -o /dev/null -w '%{http_code}' http://probe-restore-backend:8087/health || true)" = 200 ] && break
	sleep 2
done
pruefe "$(docker exec bibliothek-werkzeug-probe curl -s -o /dev/null -w '%{http_code}' http://probe-restore-backend:8087/health || true)" 200 \
	"das Programm startet auf der wiederhergestellten Datenbank"

schritt "Ergebnis (Stand $STAND)"
if [ ${#ABWEICHUNGEN[@]} -eq 0 ]; then
	echo "  Jede Prüfung bestanden."
	exit 0
fi
printf '  %s Abweichung(en):\n' "${#ABWEICHUNGEN[@]}"
printf '    - %s\n' "${ABWEICHUNGEN[@]}"
exit 1
