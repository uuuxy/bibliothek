-- bestand_leeren.sql
--
-- Nimmt einem benutzten Programm Bücher, Leser, Fotos und Ausleihen und lässt stehen, was zur Anlage
-- gehört: Konten, Rechte, Einstellungen, Mail und Vorlagen, Lieferanten und Bestellungen (außer denen
-- aus der bisherigen Bibliothekssoftware), Geräte, Klassen und LMF-Pläne. Danach nimmt das Programm die Datei aus der bisherigen Bibliothekssoftware an (docs/DEPLOYMENT.md,
-- Abschnitt 9); in einem mit Büchern, Schülern oder Ausleihen hält die Übernahme an.
--
-- Ein Konto bleibt mit seiner Leserzeile, also mit seinem Ausweis. Nur die Konten, die eine frühere
-- Übernahme für Lehrkräfte ohne Adresse und ohne Kürzel angelegt hat, fallen: Mit ihnen meldet sich
-- niemand an.
--
-- ABLAUF, im Programmverzeichnis des Servers; die Datei bleibt unverändert:
--
--   1. Vorschau (ändert nichts, endet mit ROLLBACK):
--        docker exec -i bibliothek-db sh -c 'psql -U $POSTGRES_USER -d $POSTGRES_DB -v ON_ERROR_STOP=1' < scripts/bestand_leeren.sql
--
--   2. Sicherung:
--        ./scripts/backup.sh
--
--   3. Ausführen (endet mit COMMIT), dieselbe Zeile wie 1. mit -v ausfuehren=ja:
--        docker exec -i bibliothek-db sh -c 'psql -U $POSTGRES_USER -d $POSTGRES_DB -v ON_ERROR_STOP=1 -v ausfuehren=ja' < scripts/bestand_leeren.sql
--
-- Die letzte Zeile der Ausgabe sagt, was passiert ist: „ROLLBACK" = Vorschau, „COMMIT" = geschrieben.
-- Der Rückweg ist die Sicherung (docs/resilience_and_recovery.md 2b).

\set QUIET on
\pset footer off
SET client_min_messages = warning;
BEGIN;

-- Solange geleert wird, bucht die Theke nichts: Eine Ausleihe dazwischen hinge an einem Buch, das
-- gerade verschwindet. Gelesen werden kann weiter.
LOCK TABLE leser, benutzer, buecher_titel, buecher_exemplare, ausleihen IN SHARE ROW EXCLUSIVE MODE;

-- Jede Tabelle ist eingeordnet; eine, die hier fehlt, hält das Skript an, statt still zu bleiben oder
-- zu fallen.
CREATE TEMP TABLE einordnung (tabelle text PRIMARY KEY, was text NOT NULL) ON COMMIT DROP;
INSERT INTO einordnung VALUES
    ('buecher_titel', 'fällt'), ('buecher_exemplare', 'fällt'), ('ausleihen', 'fällt'), ('schueler_fotos', 'fällt'),
    ('leser_nicht_doppelt', 'fällt mit seinen Lesern'),
    ('schlagworte', 'fällt'), ('titel_schlagworte', 'fällt'), ('werke', 'fällt'), ('geloeschte_exemplare', 'fällt'), ('altdaten', 'fällt'),
    ('signatur_namen', 'fällt'),
    ('vormerkungen', 'fällt'), ('klassensatz_reservierungen', 'fällt'), ('class_books', 'fällt'),
    ('lehrer_anliegen', 'fällt'), ('nachbuch_meldungen', 'fällt'), ('warenkorb', 'fällt'),
    ('inventur_sessions', 'fällt'), ('inventur_erfassungen', 'fällt'), ('inventur_verluste', 'fällt'),
    ('schadensfaelle', 'fällt'), ('schadensersatz_bescheide', 'fällt'),
    ('leser', 'bleibt am Konto'), ('benutzer', 'bleibt außer Platzhaltern aus der bisherigen Bibliothekssoftware'),
    ('audit_log', 'bleibt zu Konten'), ('audit_logs', 'bleibt ohne Leser'),
    ('role_permissions', 'bleibt'), ('system_einstellungen', 'bleibt außer dem Ergebnis der Übernahme'), ('mail_settings_config', 'bleibt'),
    ('mail_vorlagen', 'bleibt'), ('lieferanten', 'bleibt'), ('bestellungen_verlauf', 'bleibt außer denen aus der bisherigen Bibliothekssoftware'),
    ('bestellungen_positionen', 'bleibt außer denen aus der bisherigen Bibliothekssoftware'), ('geraete', 'bleibt'), ('klassen', 'bleibt'),
    ('klassen_lehrer_mapping', 'bleibt'), ('lmf_plaene', 'bleibt'), ('lmf_termine', 'bleibt'),
    ('lmf_termin_klassen', 'bleibt'), ('lmf_plan_ausgelassen', 'bleibt'), ('lmf_plan_freie_tage', 'bleibt'),
    ('systematik_kategorien', 'bleibt'), ('schadensersatz_nummern', 'bleibt'), ('etikettenboegen', 'bleibt'),
    ('ausweisnummern_ausgeschieden', 'bleibt'), ('sitzungen', 'bleibt'), ('revoked_tokens', 'bleibt'),
    ('idempotency_keys', 'bleibt'), ('schema_migrations', 'bleibt');

DO $$
DECLARE offen text;
BEGIN
    SELECT string_agg(relname, ', ' ORDER BY relname) INTO offen FROM pg_class
     WHERE relkind IN ('r', 'p') AND relnamespace = 'public'::regnamespace
       AND relname NOT IN (SELECT tabelle FROM einordnung);
    IF offen IS NOT NULL THEN
        RAISE EXCEPTION 'Abbruch: nicht eingeordnete Tabellen: %', offen;
    END IF;
END $$;

-- Eine Forderung ist ein Beleg, eine auf einem Bescheid Teil eines Verwaltungsakts. Sie fallen nicht
-- nebenbei mit einem Testbestand; wer welche hat, entscheidet sie vorher einzeln.
DO $$
DECLARE faelle int;
BEGIN
    SELECT (SELECT count(*) FROM schadensfaelle) + (SELECT count(*) FROM schadensersatz_bescheide) INTO faelle;
    IF faelle > 0 THEN
        RAISE EXCEPTION 'Abbruch: Im Programm stehen % Schadensfälle oder Bescheide. Sie sind Belege und werden hier nicht gelöscht.', faelle;
    END IF;
END $$;

CREATE TEMP TABLE zeilen (tabelle text PRIMARY KEY, vorher bigint, nachher bigint) ON COMMIT DROP;
DO $$
DECLARE t text;
BEGIN
    FOR t IN SELECT tabelle FROM einordnung LOOP
        EXECUTE format('INSERT INTO zeilen (tabelle, vorher) SELECT %L, count(*) FROM %I', t, t);
    END LOOP;
END $$;

-- Von den Blättern zur Wurzel, wegen RESTRICT: Ausleihen vor Exemplaren und Lesern.
DELETE FROM nachbuch_meldungen;
DELETE FROM lehrer_anliegen;
DELETE FROM warenkorb;
DELETE FROM klassensatz_reservierungen;
DELETE FROM class_books;
DELETE FROM vormerkungen;
DELETE FROM inventur_verluste;
DELETE FROM inventur_erfassungen;
DELETE FROM inventur_sessions;
DELETE FROM ausleihen;
DELETE FROM buecher_exemplare;
DELETE FROM titel_schlagworte;
DELETE FROM schlagworte;
-- Regel der Auflagen wie im Programm (repository.raeumeWerkeAuf): unter ihrer Sperre; mit den Titeln
-- fallen alle Werke.
DO $$ BEGIN PERFORM pg_advisory_xact_lock(7502026); END $$;
DELETE FROM buecher_titel;
UPDATE buecher_titel SET werk_id = NULL WHERE werk_id IS NOT NULL;
DELETE FROM werke;
DELETE FROM geloeschte_exemplare;
DELETE FROM bestellungen_verlauf WHERE herkunft = 'altsoftware';
DELETE FROM altdaten;
DELETE FROM signatur_namen;
DELETE FROM schueler_fotos;
DELETE FROM benutzer
 WHERE rolle = 'kollegium' AND email LIKE 'altsoftware-%@altsoftware.invalid' AND ldap_kennung IS NULL;
DELETE FROM leser l WHERE NOT EXISTS (SELECT 1 FROM benutzer b WHERE b.leser_id = l.id);
UPDATE leser SET altdaten = NULL WHERE altdaten IS NOT NULL;
-- Sonst meldete die Betriebsbereitschaft weiter eine Übernahme, deren Daten es nicht mehr gibt.
DELETE FROM system_einstellungen WHERE schluessel = 'altsoftware_uebernahme_ergebnis';
-- Das Protokoll über Leser und Bücher, die es nicht mehr gibt, trägt deren Daten weiter.
DELETE FROM audit_log WHERE tabelle <> 'benutzer';
DELETE FROM audit_logs WHERE details ?| ARRAY['schueler_id', 'exemplar_id', 'titel_id'];

DO $$
DECLARE t text;
BEGIN
    FOR t IN SELECT tabelle FROM einordnung LOOP
        EXECUTE format('UPDATE zeilen SET nachher = (SELECT count(*) FROM %I) WHERE tabelle = %L', t, t);
    END LOOP;
END $$;

\echo
\echo '=== Zeilen je Tabelle (nur belegte) ==='
SELECT tabelle, was, vorher, nachher FROM zeilen JOIN einordnung USING (tabelle)
 WHERE vorher > 0 ORDER BY was LIKE 'bleibt%', tabelle;
\echo '=== Konten, die bleiben ==='
SELECT rolle, count(*) AS konten, count(*) FILTER (WHERE anmeldeverfahren = 'ldap') AS mit_kuerzel
  FROM benutzer GROUP BY rolle ORDER BY rolle;

-- Ohne -v ausfuehren=ja bleibt es bei der Vorschau. Geprüft wird der Wert, nicht nur ob die Variable
-- gesetzt ist.
\if :{?ausfuehren}
SELECT :'ausfuehren' = 'ja' AS schreiben \gset
\else
SELECT false AS schreiben \gset
\endif

\if :schreiben
\echo 'COMMIT'
COMMIT;
\else
\echo '>>> VORSCHAU, nichts geschrieben. Zum Ausführen: -v ausfuehren=ja'
\echo 'ROLLBACK'
ROLLBACK;
\endif
