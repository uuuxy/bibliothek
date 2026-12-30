-- Copyright (c) 2026 Peter Flasch. All rights reserved.
-- This source code is proprietary and confidential.

-- PostgreSQL Schema for a School Library System (Bibliothek)
-- Designed for ~80,000 books and ~2,000 students.
-- Uses UUIDs, generated columns for full-text search, and explicit relationships.

-- Enable pgcrypto or uuid-ossp for UUID generation
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pg_trgm";
CREATE EXTENSION IF NOT EXISTS "unaccent";

-- deutsch ist die Reihenfolge aller Listen nach Text: deutsch, Zahlen nach ihrer Größe, wie
-- Intl.Collator('de', {numeric: true}) im Browser (Migration 165). Kein Index benutzt sie.
CREATE COLLATION IF NOT EXISTS deutsch (provider = icu, locale = 'de-u-kn');

-- suchnorm() ist die Normalform aller Namens- und Titelvergleiche: erst Diakritika
-- weg (Öztürk → ozturk, Straße → strasse), dann die deutschen Ersatzschreibungen auf
-- denselben Nenner (ss→s, ue→u, oe→o, ae→a), damit "Mueller" und "Müller" beide auf
-- muller fallen. Ohne diese Funktion startet keine Suche — Details in Migration 054.
CREATE OR REPLACE FUNCTION suchnorm(text)
RETURNS text
LANGUAGE sql
IMMUTABLE
STRICT
PARALLEL SAFE
AS $$
    SELECT replace(replace(replace(replace(
               public.unaccent('public.unaccent'::regdictionary, lower($1)),
           'ss', 's'), 'ue', 'u'), 'oe', 'o'), 'ae', 'a')
$$;

-- -------------------------------------------------------------
-- 1. ENUMS AND CUSTOM TYPES
-- -------------------------------------------------------------
-- 'helfer': Kiosk-Ausleihen/Rückgaben (siehe internal/auth/token.go RolleHelfer, Router.svelte).
-- 'leitung': Bibliotheksleitung — alles ausser manage_users und den drei Rechten der Einstellungen
-- (Migration 121/122, Rechte in internal/db/rechte_vorgabe.go).
-- 'kollegium' hiess bis Migration 069 'lehrer'. Umbenannt, weil das Wort doppelt
-- belegt war: schueler.klasse = 'lehrer' meint die Lehrkraft als ENTLEIHER. Es ist
-- der GRUNDZUSTAND jeder Lehrkraft (Selbstanmeldung), keine vergebene Rolle.
-- Reihenfolge = Anlege-Reihenfolge: ALTER TYPE ... ADD VALUE haengt einen neuen Wert
-- auf einer gewachsenen Anlage IMMER hinten an. Die Paritaets-Ratsche vergleicht die
-- Werte als Menge, nicht als Folge — aber eine frische und eine gewachsene Anlage
-- sollen denselben Typ haben, nicht nur denselben Inhalt.
CREATE TYPE benutzer_rolle AS ENUM ('admin', 'kollegium', 'mitarbeiter', 'helfer', 'leitung');

-- -------------------------------------------------------------
-- 2. REUSABLE TRIGGER FUNCTIONS
-- -------------------------------------------------------------

-- Automatically update the aktualisiert_am timestamp on row updates
CREATE OR REPLACE FUNCTION set_aktualisiert_am()
RETURNS TRIGGER AS $$
BEGIN
    NEW.aktualisiert_am = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- -------------------------------------------------------------
-- 3. TABLES, INDEXES, AND TRIGGERS
-- -------------------------------------------------------------

-- Table: system_einstellungen (Configurable key-value system settings)
CREATE TABLE system_einstellungen (
    schluessel VARCHAR(100) PRIMARY KEY,
    wert TEXT,
    aktualisiert_am TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Seed default system settings
INSERT INTO system_einstellungen (schluessel, wert) VALUES
    ('ferien_leseclub_aktiv', 'false'),
    ('ferien_leseclub_zieldatum', NULL),
    ('max_ausleihen_schueler', '5'),
    ('frist_buch_tage', '21'),
    ('frist_medien_tage', '7'),
    ('max_overdue_days', '14'),
    ('max_overdue_items', '1'),
    ('schule_name', ''),
    ('schule_strasse', ''),
    ('schule_plz', ''),
    ('schule_ort', '')
ON CONFLICT (schluessel) DO NOTHING;


-- Table: benutzer (System administrators, teachers, and library staff)
CREATE TABLE benutzer (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vorname VARCHAR(100) NOT NULL,
    nachname VARCHAR(100) NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    -- Passwörter wurden mit Migration 012 entfernt (Barcode-basierte Anmeldung).
    rolle benutzer_rolle NOT NULL,
    aktiv BOOLEAN NOT NULL DEFAULT true,
    -- Gesetzt von der Selbstanmeldung (Migration 086): wartet auf Freischaltung.
    -- Die Freischaltung setzt es zurück.
    zugang_beantragt_am TIMESTAMP WITH TIME ZONE,
    erstellt_am TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    aktualisiert_am TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    -- Migration 172: welcher Server das Passwort prüft, und für LDAP der Name im Verzeichnis.
    anmeldeverfahren TEXT NOT NULL DEFAULT 'imap',
    ldap_kennung VARCHAR(255),
    CONSTRAINT benutzer_anmeldeverfahren_bekannt
        CHECK (anmeldeverfahren IN ('imap', 'ldap')),
    CONSTRAINT benutzer_ldap_kennung_nur_bei_ldap
        CHECK ((anmeldeverfahren = 'ldap') = (ldap_kennung IS NOT NULL)),
    CONSTRAINT benutzer_ldap_kennung_nicht_leer
        CHECK (ldap_kennung IS NULL OR btrim(ldap_kennung) <> ''),
    -- Migration 200: aus welchem Bestand das Konto Klassensätze und Meldungen sieht.
    zustaendig TEXT[] NOT NULL DEFAULT '{buecherei,lernmittel,oberstufe}',
    CONSTRAINT benutzer_zustaendig_bekannt
        CHECK (zustaendig <@ ARRAY['buecherei', 'lernmittel', 'oberstufe']
               AND cardinality(zustaendig) >= 1),
    -- Migration 216: Das Markieren als ehemalig hat das Konto geschlossen; nur ein solches oeffnet
    -- „Wieder aktiv setzen" in der Leserakte wieder.
    mit_abgang_deaktiviert BOOLEAN NOT NULL DEFAULT false,
    CONSTRAINT benutzer_mit_abgang_deaktiviert_ist_inaktiv
        CHECK (NOT (mit_abgang_deaktiviert AND aktiv))
    -- Migration 123 ergaenzt hier leser_id — die Spalte steht NICHT in dieser
    -- CREATE TABLE, weil benutzer in dieser Datei VOR leser angelegt wird und eine
    -- Verknuepfung nach vorn nicht aufloesbar ist. Sie folgt als ALTER TABLE direkt
    -- hinter der Lesertabelle.
    --
    -- Eine Ausweisnummer steht hier NICHT (Migration 125): Der Ausweis gehoert zum
    -- Leser, nicht zum Konto. Ebenso wenig eine Personenart — wer jemand ist, sagt
    -- leser.art; das Konto sagt nur, was er darf.
);

-- Migration 113: eindeutig in der Normalform der Anmeldung (LOWER, internal/auth/anmelden.go).
CREATE UNIQUE INDEX uniq_benutzer_email_lower ON benutzer (lower(email));
-- Migration 172: Die Anmeldung findet ein LDAP-Konto auch über seine Kennung.
CREATE UNIQUE INDEX uniq_benutzer_ldap_kennung_lower
    ON benutzer (lower(ldap_kennung)) WHERE ldap_kennung IS NOT NULL;

CREATE TRIGGER trg_benutzer_aktualisiert_am
BEFORE UPDATE ON benutzer
FOR EACH ROW EXECUTE FUNCTION set_aktualisiert_am();


-- Hinweis: Die frühere Tabelle benutzer_rollen wurde mit Migration 044 entfernt.
-- Die Rolle eines Benutzers steht ausschliesslich in benutzer.rolle (ENUM). Welche
-- Rechte eine Rolle hat, steht in role_permissions (GROSS-Vokabular; die Middleware
-- verbindet beide per UPPER(), siehe internal/api/permission_middleware.go).

-- Table: role_permissions (Rechte je Rolle). Der Inhalt kommt aus dem Seed
-- (db.RechteVorgabe, ON CONFLICT DO NOTHING) — nur die Struktur steht hier, und in
-- Migration 106, nicht im Go-Prozess: Eine Tabelle, die erst der Start anlegt, sieht die
-- Schema-Paritäts-Ratsche nicht, weil derselbe Start auf beiden verglichenen Seiten läuft
-- (Gate an der Quelle: kein_ddl_im_schreibpfad_test.go).
CREATE TABLE role_permissions (
    role VARCHAR(50) NOT NULL,
    permission VARCHAR(100) NOT NULL,
    allowed BOOLEAN NOT NULL DEFAULT false,
    PRIMARY KEY (role, permission)
);


-- Table: schueler (Students borrowing books)
-- DSGVO Art. 5 Abs. 1 lit. c – Zweckbindung & Datensparsamkeit:
-- Aus dem LUSD-Import übernommen: vorname, nachname, klasse, geburtsdatum, lusd_id
-- sowie – sofern im Export vorhanden – Anschrift (strasse, hausnummer, plz, ort)
-- und eltern_email. Zweck der Adress-/Kontaktdaten ist ausschließlich der Versand
-- von Schadens-Rechnungen (Anschrift) und Eltern-Mahnungen (E-Mail).
-- Löschung: Beim Abgang ohne offene Vorgänge werden diese Felder in der
-- Anonymisierung geleert (siehe internal/repository/lusd_import.go: AnonymisiereAbgaenger).
-- Hinweis: Rechtsgrundlage & Aufbewahrungsfrist für das Verzeichnis von
-- Verarbeitungstätigkeiten (VVT) sind in docs/SECURITY.de.md dokumentiert.
CREATE TABLE leser (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    -- Migration 123: Diese Tabelle fuehrt ALLE Leser, nicht nur Schueler. Klasse,
    -- Abgaengerjahr und Ausweis waren Pflicht, solange jede Zeile ein Schueler war; fuer
    -- einen Kollegen gelten sie nicht. Die Pflicht ist deshalb nicht aufgegeben, sondern
    -- an die Art GEPAART (chk_leser_schueler_pflichtfelder weiter unten).
    art VARCHAR(20) NOT NULL DEFAULT 'schueler',      -- schueler | lehrkraft | liv | praktikum | sekretariat | uplus | fachbereich (Migration 153)
    barcode_id VARCHAR(100),                          -- Ausweisnummer (Eindeutigkeit: partieller Index uniq_schueler_barcode_active, nur aktive Zeilen — siehe Migration 049); seit Migration 136 bekommt auch jedes Konto eine
    vorname VARCHAR(100) NOT NULL,
    nachname VARCHAR(100) NOT NULL,
    klasse VARCHAR(50),                               -- e.g., '5a', '10b', 'Q2'; FK auf klassen(name), siehe Klassen-Vokabular (Migration 079). NULL bei Nicht-Schuelern
    geburtsdatum DATE DEFAULT NULL,                   -- LUSD-Feld; NULL für Altdatensätze
    abgaenger_jahr INTEGER,                           -- Abgangsjahr; bei Nicht-Schuelern nur, solange sie ehemalig sind, sonst NULL
    ist_gesperrt BOOLEAN NOT NULL DEFAULT false,      -- Flag to suspend borrowing privileges
    lusd_id VARCHAR(64),                              -- Integrated LUSD ID (Eindeutigkeit: partieller Index uniq_schueler_lusd_id_active, nur aktive Zeilen)
    lusd_bestaetigt_am TIMESTAMP WITH TIME ZONE,      -- zuletzt in einem LUSD-Export wiedergefunden/angelegt; NULL = nie (Handanlage oder Übernahme). Migration 084; wer in der Datei fehlt, wird im Namensmodus Abgänger, wenn er sie oder die Marke aus der bisherigen Bibliothekssoftware in lusd_id trägt
    ist_abgaenger BOOLEAN NOT NULL DEFAULT false,     -- Integrated ist_abgaenger
    -- Zweiter Zuordnungsschlüssel des LUSD-Imports (Migration 094): Eintritt an der
    -- aktuellen Schule laut LUSD-Bericht. Übersteht Namensänderung und Datumskorrektur;
    -- NULL, solange der Bericht die Spalte nicht liefert.
    schul_eintritt_am DATE,
    -- Zeitpunkt des Abgangs durch einen LUSD-Import — die Uhr der Karenzzeit vor der
    -- Anonymisierung (Einstellung abgaenger_karenz_tage). NULL bei Aktiven und Rückkehrern.
    -- Bei einem Kollegen der Zeitpunkt des Markierens; seine Karenz läuft nie (Migration 216).
    abgaenger_seit TIMESTAMP WITH TIME ZONE,
    -- Zeitpunkt des letzten ABGESCHLOSSENEN Vorgangs: letzte Rückgabe oder letzter
    -- Abschluss eines Schadensfalls (Migration 137). Die zweite Uhr der Karenz neben
    -- abgaenger_seit; repository.KarenzUhr nimmt den späteren der beiden. Von Triggern
    -- gepflegt (leser_stempel_rueckgabe, leser_stempel_schaden), nie von Hand gesetzt.
    -- Sie steht hier und nicht als Unterabfrage über ausleihen, weil der Lesehistorie-Lauf
    -- genau jene schueler_id leert und die Karenz sonst still verkürzt hätte.
    letzter_vorgang_am TIMESTAMP WITH TIME ZONE,
    strasse VARCHAR(255),
    hausnummer VARCHAR(50),
    plz VARCHAR(20),
    ort VARCHAR(255),
    eltern_email VARCHAR(255),
    telefon VARCHAR(255),                             -- am Schüler und am Kollegium (Migration 189)
    bemerkung TEXT,                                   -- Freitext der Bücherei über den Leser (Migration 188)
    altdaten JSONB,                                   -- Angaben aus der Altsoftware ohne eigenes Feld (Migration 189)
    erstellt_am TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    aktualisiert_am TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    is_manually_blocked BOOLEAN DEFAULT false,
    block_reason TEXT,
    deleted_at TIMESTAMP WITH TIME ZONE DEFAULT NULL,
    -- Zeitpunkt der DSGVO-Anonymisierung (Migration 022). Steht in dieser Baseline, weil der
    -- Seed 022 als angewendet markiert; ohne die Spalte liefe der Anonymisierungs-Cron
    -- (FuehreSchuelerAnonymisierungAus) auf frischen Datenbanken ins Leere.
    anonymized_at TIMESTAMP DEFAULT NULL,
    -- Ein gesperrter Schüler ohne Grund ist ein toter Zustand ("Zombie-Sperre"): das
    -- Personal sieht nur das rote Flag und muss die Historie durchwühlen. JEDE Sperrquelle
    -- (System ist_gesperrt ODER manuell is_manually_blocked) verlangt daher einen
    -- nicht-leeren Grund im gemeinsamen Feld block_reason (siehe Migration 047 + 051).
    CONSTRAINT chk_schueler_block_reason
        CHECK (
            (ist_gesperrt = false AND COALESCE(is_manually_blocked, false) = false)
            OR btrim(coalesce(block_reason, '')) <> ''
        ),
    -- Migration 123, drei Constraints fuer die Lesertabelle:
    CONSTRAINT chk_leser_art CHECK (art IN ('schueler', 'lehrkraft', 'liv', 'praktikum',
                                            'sekretariat', 'uplus', 'fachbereich')),
    -- Die Paarung: Was fuer einen Schueler Pflicht ist, bleibt Pflicht. Ohne sie waere aus
    -- drei Pflichtfeldern fuer alle ein "darf leer sein" fuer alle geworden — und ein
    -- Schueler ohne Klasse faellt in jeder Klassenliste und jeder Mahnung lautlos hinten
    -- runter.
    CONSTRAINT chk_leser_schueler_pflichtfelder CHECK (
        art <> 'schueler'
        OR (klasse IS NOT NULL AND abgaenger_jahr IS NOT NULL AND barcode_id IS NOT NULL)
    ),
    -- Der Schutz gegen den LUSD-Abgleich. Durch die LUSD kommen ausschliesslich Schueler;
    -- der Abgleich behandelt jede Bestandszeile, die der Export nicht kennt, als Abgaenger
    -- und anonymisiert sie nach der Karenz. Die Abfragen sind auf art='schueler' eingeschraenkt;
    -- dieser CHECK ist die zweite Schranke, weil ein WHERE nur fuer SEINE Abfrage gilt.
    -- Als ehemalig markiert einen Kollegen nur die Leserakte, von Hand (Migration 216).
    CONSTRAINT chk_leser_lusd_anonymisierung_nur_schueler CHECK (
        art = 'schueler'
        OR (anonymized_at IS NULL AND lusd_id IS NULL)
    ),
    -- Migration 181: Anschrift und Eltern-E-Mail gehören dem Schüler; für das Kollegium führt das
    -- Programm keine.
    CONSTRAINT chk_leser_anschrift_nur_schueler CHECK (
        art = 'schueler'
        OR (strasse IS NULL AND hausnummer IS NULL AND plz IS NULL
            AND ort IS NULL AND eltern_email IS NULL)
    )
);

CREATE INDEX idx_schueler_barcode ON leser (barcode_id);
CREATE INDEX idx_schueler_vorname_trgm ON leser USING gin (vorname gin_trgm_ops);
CREATE INDEX idx_schueler_nachname_trgm ON leser USING gin (nachname gin_trgm_ops);
-- Die Namenssuche vergleicht translate(suchnorm(spalte), E'-'' ´`\u00A0', ''); die Indizes müssen
-- exakt diesen Ausdruck tragen, sonst greifen sie nicht (siehe Migration 184).
CREATE INDEX idx_schueler_vorname_kompakt_trgm ON leser USING gin (translate(suchnorm(vorname), E'-'' ´`\u00A0', '') gin_trgm_ops);
CREATE INDEX idx_schueler_nachname_kompakt_trgm ON leser USING gin (translate(suchnorm(nachname), E'-'' ´`\u00A0', '') gin_trgm_ops);
CREATE INDEX idx_schueler_barcode_lower_trgm ON leser USING gin (lower(barcode_id) gin_trgm_ops);
-- Duplikatsschutz nur bei BEKANNTEM Geburtsdatum: Zwei namensgleiche Schüler ohne
-- (noch nicht aus der LUSD übernommenes) Geburtsdatum sind nicht automatisch dieselbe
-- Person. Das frühere coalesce(geburtsdatum, '1900-01-01') stülpte NULL-Geburtsdaten ein
-- Ersatzdatum über und machte namensgleiche Schüler OHNE Geburtsdatum zu Duplikaten
-- (Zwillings-Blockade — der zweite "Leon Müller" ohne Datum ließ sich nicht anlegen).
-- Als partieller Index greift die Eindeutigkeit nur bei nicht-leerem Geburtsdatum und
-- nur unter aktiven Schülern (soft-gelöschte dürfen bei Wiederanmeldung neu entstehen,
-- analog uniq_schueler_lusd_id_active). Siehe Migration 048.
-- In der Normalform suchnorm (Migration 108): „Anna Müller" und „Anna Mueller" mit gleichem
-- Geburtsdatum sind EIN Mensch — dieselbe Regel wie der LUSD-Schlüssel (internal/repository/lusd_bestand.go).
-- Nur unter Schülern (Migration 219): Wer im Kollegium steht und als Schüler in der LUSD-Datei, hielte
-- sonst den ganzen Import auf.
CREATE UNIQUE INDEX unique_schueler_name_gebdatum ON leser (suchnorm(vorname), suchnorm(nachname), geburtsdatum)
    WHERE art = 'schueler' AND geburtsdatum IS NOT NULL AND deleted_at IS NULL AND lusd_id IS NULL;
-- lusd_id ist nur unter AKTIVEN Schülern eindeutig; eine soft-gelöschte lusd_id
-- darf bei Wiederanmeldung neu vergeben werden (siehe Migration 035).
CREATE UNIQUE INDEX uniq_schueler_lusd_id_active ON leser (lusd_id) WHERE deleted_at IS NULL AND lusd_id IS NOT NULL;
-- barcode_id ist ebenfalls nur unter AKTIVEN Schülern eindeutig; ein soft-gelöschter
-- Ausweis-Barcode darf bei Wiederanmeldung/Recycling neu vergeben werden (siehe Migration 049).
CREATE UNIQUE INDEX uniq_schueler_barcode_active ON leser (barcode_id) WHERE deleted_at IS NULL;

-- Migration 137: leser hat eine EIGENE Stempel-Funktion. Ändert sich nur
-- letzter_vorgang_am und sonst kein Feld, bleibt aktualisiert_am stehen — eine Rückgabe
-- an der Theke ist keine Änderung am Leser. Das ist nicht kosmetisch: aktualisiert_am ist
-- der Rückfall von repository.AbgangSeit für Altzeilen ohne Abgangsstempel, und eine
-- Rückgabe würde deren Karenz-Uhr sonst vorschieben. Der Vergleich läuft über den ganzen
-- Datensatz, nicht über eine Spaltenliste — eine Aufzählung veraltet still, sobald jemand
-- eine Spalte ergänzt. Der teure Zweig wird nur betreten, wenn letzter_vorgang_am sich
-- überhaupt geändert hat; ein LUSD-Massenlauf baut nie ein jsonb.
CREATE OR REPLACE FUNCTION leser_aktualisiert_am()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.letzter_vorgang_am IS DISTINCT FROM OLD.letzter_vorgang_am
       AND to_jsonb(NEW) - 'letzter_vorgang_am' - 'aktualisiert_am'
         = to_jsonb(OLD) - 'letzter_vorgang_am' - 'aktualisiert_am' THEN
        NEW.aktualisiert_am := OLD.aktualisiert_am;
        RETURN NEW;
    END IF;
    NEW.aktualisiert_am := CURRENT_TIMESTAMP;
    RETURN NEW;
END $$;

CREATE TRIGGER trg_schueler_aktualisiert_am
BEFORE UPDATE ON leser
FOR EACH ROW EXECUTE FUNCTION leser_aktualisiert_am();


-- Table: schueler_fotos (Encrypted student photos)
-- ── Migration 124: schueler ist eine SICHT auf leser ──────────────────────────
--
-- 51 Abfragen in 30 Dateien lesen `FROM schueler` und meinen „Schueler". Sobald
-- Kollegen in derselben Tabelle stehen, muesste jede einzelne `art = 'schueler'`
-- ergaenzen — und wer eine uebersieht, hat einen Kollegen in einer Klassenliste
-- oder im Mahnlauf. Mit dieser Sicht behalten alle 51 ihre Bedeutung, ohne
-- angefasst zu werden, und koennen einen Kollegen weder sehen noch anlegen.
--
-- An Postgres 18 nachgemessen: SELECT ... FOR UPDATE, INSERT ... RETURNING, UPDATE und
-- DELETE gehen durch diese Sicht; ein INSERT mit
-- art='lehrkraft' wird von WITH CHECK OPTION abgewiesen; TRUNCATE geht nicht
-- (drei Test-Helfer nennen deshalb `leser`).
--
-- WITH CHECK OPTION ist der Kern: Ohne sie koennte ein Schreibweg durch die
-- Sicht eine Zeile anlegen, die die Sicht danach nicht mehr zeigt.
--
-- SELECT * friert die Spaltenliste beim Anlegen ein. Eine neue Spalte in leser
-- erscheint hier also NICHT von selbst; das Gate dafuer steht in
-- internal/repository/schema_gegenrichtung_pg_test.go. Auf dem gewachsenen Weg muss die
-- Migration die Sicht deshalb mit CREATE OR REPLACE VIEW nachziehen — Migration 137
-- (letzter_vorgang_am) ist der erste Fall, und PredikatAnonymisierung liest genau
-- diese Sicht.
CREATE VIEW schueler AS
    SELECT * FROM leser WHERE art = 'schueler'
    WITH CHECK OPTION;


-- Migration 123: die Leserzeile eines Kontos. Ein Konto ist die Anmeldung samt Rechten,
-- eine Leserzeile ist der Mensch mit seinen Buechern. Hier und nicht in CREATE TABLE
-- benutzer, weil jene Tabelle in dieser Datei vor schueler steht.
ALTER TABLE benutzer
    ADD COLUMN leser_id UUID REFERENCES leser(id) ON DELETE SET NULL;

-- Eine Leserzeile gehoert hoechstens einem Konto: Sonst zeigten zwei Anmeldungen auf
-- dieselbe Person, und an der Theke waere nicht feststellbar, wessen Ausleihen man sieht.
CREATE UNIQUE INDEX uniq_benutzer_leser ON benutzer (leser_id) WHERE leser_id IS NOT NULL;


CREATE TABLE schueler_fotos (
    schueler_id UUID PRIMARY KEY REFERENCES leser(id) ON DELETE CASCADE,
    foto_encrypted BYTEA NOT NULL,
    aktualisiert_am TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TRIGGER trg_schueler_fotos_aktualisiert_am
BEFORE UPDATE ON schueler_fotos
FOR EACH ROW EXECUTE FUNCTION set_aktualisiert_am();


-- Table: klassen_lehrer_mapping (Class → class teacher e-mail for automated reminders)
CREATE TABLE klassen_lehrer_mapping (
    klasse       VARCHAR(50)  PRIMARY KEY,
    lehrer_email VARCHAR(255) NOT NULL,
    erstellt_am  TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);


-- Table: systematik_kategorien
CREATE TABLE systematik_kategorien (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    kuerzel VARCHAR(50) UNIQUE NOT NULL,
    bezeichnung VARCHAR(255) NOT NULL,
    erstellt_am TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    aktualisiert_am TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    -- Migration 078: Zielspalte des Fach-FK (buecher_titel.subject) — exakt eindeutig
    -- für den Fremdschlüssel, case-insensitiv (Index unten) als Anlage-Hygiene.
    CONSTRAINT uniq_systematik_bezeichnung UNIQUE (bezeichnung)
);

CREATE UNIQUE INDEX uniq_systematik_bezeichnung_ci
    ON systematik_kategorien (lower(bezeichnung));

CREATE TRIGGER trg_systematik_kategorien_aktualisiert_am
BEFORE UPDATE ON systematik_kategorien
FOR EACH ROW EXECUTE FUNCTION set_aktualisiert_am();

-- Table: mail_vorlagen
CREATE TABLE mail_vorlagen (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    typ VARCHAR(100) UNIQUE NOT NULL,
    betreff VARCHAR(255) NOT NULL,
    text_body TEXT NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_mail_vorlagen_updated_at
BEFORE UPDATE ON mail_vorlagen
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Seed der Mail-Vorlagen (Spiegel von migrations/023_seed_mail_vorlagen.sql,
-- MINUS der mit Migration 092 ausgetragenen toten Vorlage BESTELLUNG_EINGETROFFEN
-- — sie hatte nie einen Renderer; die Abholbereit-Benachrichtigung ist der
-- Abholfach-Hinweis am Theken-Terminal, nicht eine Mail).
-- WICHTIG: 023 ist oben als bereits angewendet markiert und läuft auf frischen
-- Datenbanken daher NIE — ohne diesen Seed bliebe mail_vorlagen leer und der
-- Eltern-Mahnbrief/Händler-Versand hätte keine Vorlage.
INSERT INTO mail_vorlagen (typ, betreff, text_body)
VALUES
(
    'MAHNUNG_ELTERN',
    'Erinnerung: Bitte Bücher in die Schulbibliothek zurückbringen',
    'Liebe Eltern von {{.Vorname}} {{.Nachname}},

wir möchten Sie höflich daran erinnern, dass die Leihfrist für folgende Medien abgelaufen ist:

{{.BuchListe}}

Bitte sorgen Sie dafür, dass Ihr Kind die Medien zeitnah in der Bibliothek abgibt.
Ursprüngliche Frist: {{.Frist}}

Vielen Dank für Ihre Mithilfe!
Ihre Schulbibliothek'
),
(
    'BESTELLUNG_HAENDLER',
    'Buchbestellung {{.Mittel}}, {{.Nachlass}}, vom {{.Datum}}, Kundennummer {{.Kundennummer}}',
    'Sehr geehrte Damen und Herren,

anbei erhalten Sie unsere Buchbestellung vom {{.Datum}} zur Kundennummer {{.Kundennummer}}.

Diese Bestellung: {{.Mittel}}. Den Vermerk finden Sie auch im Anschreiben; bitte führen Sie ihn auf der Rechnung.

Bestellte Titel: {{.AnzahlTitel}}
Gesamtanzahl Exemplare: {{.AnzahlExemplare}}

Mit freundlichen Grüßen

Das Bibliotheksteam
{{.Schule}}'
),
-- Migration 187: der Mahnbrief an einen volljährigen Schüler selbst.
(
    'MAHNUNG_VOLLJAEHRIG',
    'Erinnerung: Bitte Bücher in die Schulbibliothek zurückbringen',
    'Guten Tag {{.Vorname}} {{.Nachname}},

wir möchten Sie höflich daran erinnern, dass die Leihfrist für folgende Medien abgelaufen ist:

{{.BuchListe}}

Bitte geben Sie die Medien zeitnah in der Bibliothek ab.
Ursprüngliche Frist: {{.Frist}}

Vielen Dank!
Ihre Schulbibliothek'
)
ON CONFLICT (typ) DO NOTHING;

-- Table: revoked_tokens
CREATE TABLE revoked_tokens (
    token_signature VARCHAR(255) PRIMARY KEY,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL
);

CREATE INDEX idx_revoked_tokens_expires_at ON revoked_tokens(expires_at);

-- Table: sitzungen (Migration 155) — eine Zeile je Anmeldung. An ihr hängt die Sperre nach
-- Inaktivität; das Token trägt ihre Kennung und behält sie über jede Erneuerung.
-- passwort_pruefwert schließt die Sperre auf, wenn der Mailserver der Schule nicht erreichbar
-- ist (internal/auth/pruefwert.go). Abmelden löscht die Zeile, abgelaufene räumt der Server ab.
CREATE TABLE sitzungen (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    benutzer_id UUID NOT NULL REFERENCES benutzer(id) ON DELETE CASCADE,
    passwort_pruefwert TEXT NOT NULL,
    gesperrt_seit TIMESTAMP WITH TIME ZONE,
    laeuft_ab TIMESTAMP WITH TIME ZONE NOT NULL,
    erstellt_am TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    passwort_geprueft_am TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_sitzungen_laeuft_ab ON sitzungen(laeuft_ab);
CREATE INDEX idx_sitzungen_benutzer ON sitzungen(benutzer_id);


-- Table: werke (Migration 148) — ein Buch über seinen Auflagen. Titel mit derselben
-- werk_id sind Auflagen desselben Buchs; ein Titel ohne Werk ist sein eigenes (gelesen über
-- COALESCE(werk_id, id)). Kein Name: Jede Ansicht zeigt die neueste Auflage mit ihrem Titel.
-- Geschrieben nur über internal/repository/auflagen.go.
CREATE TABLE werke (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    angelegt_am TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

COMMENT ON TABLE werke IS
    'Ein Buch über seinen Auflagen (Migration 148): Titel mit derselben werk_id sind '
    'Auflagen desselben Buchs. Geschrieben nur über repository/auflagen.go.';

-- Migration 221: die Sprachen eines Titels außer Deutsch, für die Titelsuche und die Trefferliste des
-- offenen Katalogs. Fast jeder Titel ist deutsch; „deutsch“ fände sonst das ganze Haus.
CREATE OR REPLACE FUNCTION fremdsprachen(sprache text)
RETURNS text LANGUAGE sql IMMUTABLE PARALLEL SAFE AS $$
    SELECT array_to_string(array_remove(string_to_array(coalesce(sprache, ''), ', '), 'Deutsch'), ', ')
$$;

-- Table: buecher_titel (Master book catalog metadata)
-- Under the strict rule: metadata is separated from physical copies
CREATE TABLE buecher_titel (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    titel VARCHAR(255) NOT NULL,
    untertitel VARCHAR(255),
    autor VARCHAR(255),
    isbn VARCHAR(20) UNIQUE,                          -- ISBN-10 or ISBN-13
    verlag VARCHAR(255),
    erscheinungsjahr INTEGER,
    cover_url VARCHAR(512),                           -- Integrated cover URL
    cover_status VARCHAR(50) DEFAULT 'PENDING',       -- Added for async cover fetching
    angaben_abgleich_isbn VARCHAR(20),                -- Migration 210: ISBN, zu der die DNB zuletzt geantwortet hat
    signatur VARCHAR(255),                          -- Signature (e.g. from MAB 700)
    -- Migration 078: Fach ist FK auf die Systematik — Umbenennen zieht Titel mit
    -- (CASCADE), Löschen ist gesperrt, solange Titel dranhängen (RESTRICT).
    subject VARCHAR(255) CONSTRAINT fk_titel_subject_systematik
        REFERENCES systematik_kategorien (bezeichnung)
        ON UPDATE CASCADE ON DELETE RESTRICT,
    track VARCHAR(100),                               -- Integrated from books table
    -- Migration 093: Lernmittel (Schulbuch der Lernmittelfreiheit) ist ein Feld, kein
    -- Textpräfix „LMF" in Titel oder Signatur mehr. Frist, Ausleihlimit, öffentlicher
    -- Katalog, Löschfrist, Bestellbedarf und Massenverlängerung lesen diese Spalte.
    ist_lernmittel BOOLEAN NOT NULL DEFAULT false,
    last_counted DATE,                                -- Integrated from books table
    sort_order SERIAL,                                -- Integrated from books table
    medientyp VARCHAR(100) NOT NULL DEFAULT 'Buch',   -- Media type (Book, CD, DVD, etc.)
    erweiterte_eigenschaften JSONB NOT NULL DEFAULT '{}', -- Flexible key-value metadata (e.g. shelf location, notes)
    -- Migration 126: Auflagenbezeichnung („4. Aufl. 2023"). Eine neue Auflage ist ein
    -- eigener Titel mit eigener ISBN; dieses Feld ist das, was die beiden Zeilen in einer
    -- Liste unterscheidbar macht.
    auflage VARCHAR(50),
    -- Migration 221: die Reihe ohne Bandzählung („Königs Erläuterungen“) und die Sprache des Textes in
    -- der Form von sprachen_normalform („Deutsch, Französisch“). NULL heißt unbekannt, bei der Reihe
    -- auch: keine.
    reihe VARCHAR(255),
    sprache VARCHAR(255),
    -- Migration 148: das Buch, zu dem diese Auflage gehört. NULL heißt:
    -- keine andere Auflage zugeordnet. Geschrieben nur über internal/repository/auflagen.go, nicht
    -- über AendereTitel; ein Werk löscht nur diese Datei, nachdem sie den letzten Titel gelöst
    -- hat — SET NULL fängt einen übersehenen auf.
    werk_id UUID CONSTRAINT fk_titel_werk REFERENCES werke (id) ON DELETE SET NULL,
    -- Migration 127: Was ein Ersatz HEUTE kostet — der „Neupreis zum Zeitpunkt des
    -- Verlusts" der Arbeitshilfe, in der Sprache des Medienzentrums der Listenpreis.
    -- NULLBAR mit Absicht: NULL heißt „nicht erfasst" (die Staffel weicht dann auf den
    -- Kaufpreis aus und sagt das), eine 0 hieße „kostet heute nichts" und ergäbe einen
    -- Ersatzbetrag von 0,00 € in einem Bescheid an Eltern.
    listenpreis DECIMAL(10, 2) CONSTRAINT chk_listenpreis_nonneg
        CHECK (listenpreis IS NULL OR listenpreis >= 0),
    -- Migration 203: die jüngste Ausleihe der endgültig gelöschten Exemplare. Ihre Ausleihen fallen mit
    -- ihnen, und ohne diesen Tag hieße der Titel „nie ausgeliehen" (repository.sqlLetzteAusleihe).
    letzte_ausleihe_geloeschter TIMESTAMP WITH TIME ZONE,
    erstellt_am TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    aktualisiert_am TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    
    -- Immutable generated column for German language full-text search indexing.
    -- Enthält die isbn (Migration 050), damit ISBN-Eingaben über die Omnibox auffindbar
    -- sind. Die Beschreibung am Titel gibt es seit Migration 156 nicht mehr.
    search_vector TSVECTOR GENERATED ALWAYS AS (
        to_tsvector('german',
            coalesce(titel, '') || ' ' ||
            coalesce(untertitel, '') || ' ' ||
            coalesce(autor, '') || ' ' ||
            coalesce(verlag, '') || ' ' ||
            coalesce(isbn, '')
        )
    ) STORED,
    -- Migration 186 und 221: Titel, Autor, Fach, Signatur, Reihe und die Sprachen außer Deutsch nach
    -- suchnorm, getrennt durch einen Zeilenumbruch, für die Titelsuche des Programms
    -- (repository.sqlTextfelderTreffen). Ein Suchwort enthält keinen Zeilenumbruch und trifft deshalb
    -- nie über zwei Felder hinweg.
    suchtext TEXT GENERATED ALWAYS AS (
        suchnorm(coalesce(titel, '')) || E'\n' ||
        suchnorm(coalesce(autor, '')) || E'\n' ||
        suchnorm(coalesce(subject, '')) || E'\n' ||
        suchnorm(coalesce(signatur, '')) || E'\n' ||
        suchnorm(coalesce(reihe, '')) || E'\n' ||
        suchnorm(fremdsprachen(sprache))
    ) STORED
);

-- Migration 133 und 157: Eine ISBN hat eine Schreibweise — ohne Bindestriche und Leerzeichen,
-- Prüfzeichen groß, und in einer Länge: Eine zehnstellige mit richtigem Prüfzeichen wird zur
-- dreizehnstelligen (978, die neun Ziffern, neu berechnete Prüfziffer). Eine zehnstellige mit
-- falschem Prüfzeichen bleibt, wie sie ist; was keine ISBN ist, bleibt wie geschrieben; leer
-- wird NULL. Die Datenbank bringt jede geschriebene ISBN an jeder Tür in diese Form; so
-- greift der UNIQUE-Index über alle Schreibweisen und beide Längen.
CREATE OR REPLACE FUNCTION isbn_normalform(roh text)
RETURNS text LANGUAGE plpgsql IMMUTABLE STRICT AS $$
DECLARE
    ohne text := upper(regexp_replace(roh, '[- ]', '', 'g'));
    summe integer := 0;
BEGIN
    IF ohne = '' THEN
        RETURN NULL;
    END IF;
    IF ohne ~ '^[0-9]{13}$' THEN
        RETURN ohne;
    END IF;
    -- Was keine ISBN ist, bleibt, wie es geschrieben wurde: Es wird nicht still zu einer
    -- anderen Zeichenkette.
    IF ohne !~ '^[0-9]{9}[0-9X]$' THEN
        RETURN btrim(roh);
    END IF;
    -- Prüfzeichen der ISBN-10: Gewichte 10 bis 1, X zählt 10, die Summe teilt sich durch 11.
    FOR i IN 1..10 LOOP
        summe := summe + (11 - i)
            * CASE substr(ohne, i, 1) WHEN 'X' THEN 10 ELSE substr(ohne, i, 1)::integer END;
    END LOOP;
    IF summe % 11 <> 0 THEN
        RETURN ohne;
    END IF;
    -- Prüfziffer der ISBN-13: Gewichte 1 und 3 im Wechsel; 978 trägt 9 + 21 + 8 bei.
    summe := 38;
    FOR i IN 1..9 LOOP
        summe := summe + substr(ohne, i, 1)::integer * CASE WHEN i % 2 = 1 THEN 3 ELSE 1 END;
    END LOOP;
    RETURN '978' || left(ohne, 9) || ((10 - summe % 10) % 10)::text;
END $$;

CREATE OR REPLACE FUNCTION titel_isbn_in_normalform()
RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    NEW.isbn := isbn_normalform(NEW.isbn);
    RETURN NEW;
END $$;

CREATE TRIGGER trg_titel_isbn_normalform
BEFORE INSERT OR UPDATE OF isbn ON buecher_titel
FOR EACH ROW EXECUTE FUNCTION titel_isbn_in_normalform();

-- Migration 154 und 160: Titeltexte haben eine Form — kein Leerraum am Rand, Leerraum in
-- Folge ist ein Leerzeichen, Umlaute und Akzente zusammengesetzt (NFC). Die bisherige Bibliothekssoftware führt Titel
-- mit zwei Leerzeichen in Folge und mit geschütztem Leerzeichen, die DNB liefert Umlaute
-- zerlegt („u" + U+0308); so traf der eingetippte Suchtext den Titel nicht. Die Datenbank
-- bringt jeden geschriebenen Titeltext an jeder Tür in diese Form, wie bei der ISBN. Die
-- Signatur bleibt, wie sie am Buch steht.
--
-- Leerraum sind die 25 Zeichen mit der Unicode-Eigenschaft White_Space, einzeln genannt: Die
-- Klasse \s hängt an der Sprachumgebung des Servers und trifft das geschützte Leerzeichen
-- nicht überall. Go zählt mit unicode.IsSpace dieselben Zeichen
-- (repository.TiteltextNormalform).
CREATE OR REPLACE FUNCTION titeltext_normalform(roh text)
RETURNS text LANGUAGE sql IMMUTABLE STRICT AS $$
    SELECT normalize(btrim(regexp_replace(roh,
        '[\u0009-\u000D\u0020\u0085\u00A0\u1680\u2000-\u200A\u2028\u2029\u202F\u205F\u3000]+',
        ' ', 'g')), NFC)
$$;

-- Migration 221: Sprachen eines Titels: Jede beginnt groß und steht einmal da, getrennt durch ein Komma.
-- Der Bindestrich trennt nur nach einem ganzen Namen auf „sch“ („deutsch-englisch“); „Serbo-Kroatisch“
-- bleibt eine Sprache.
CREATE OR REPLACE FUNCTION sprachen_normalform(roh text)
RETURNS text LANGUAGE sql IMMUTABLE STRICT AS $$
    SELECT string_agg(name, ', ' ORDER BY nr)
    FROM (SELECT upper(left(wort, 1)) || substr(wort, 2) AS name, min(nr) AS nr
          FROM regexp_split_to_table(titeltext_normalform(roh),
              '\s*[,;/+]\s*|(?<=sch)\s*-\s*|\s+und\s+') WITH ORDINALITY AS t(wort, nr)
          WHERE wort <> ''
          GROUP BY name) AS sprachen
$$;

CREATE OR REPLACE FUNCTION titel_text_in_normalform()
RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    NEW.titel := titeltext_normalform(NEW.titel);
    NEW.untertitel := titeltext_normalform(NEW.untertitel);
    NEW.autor := titeltext_normalform(NEW.autor);
    NEW.verlag := titeltext_normalform(NEW.verlag);
    NEW.reihe := nullif(titeltext_normalform(NEW.reihe), '');
    NEW.sprache := sprachen_normalform(NEW.sprache);
    RETURN NEW;
END $$;

CREATE TRIGGER trg_titel_text_normalform
BEFORE INSERT OR UPDATE OF titel, untertitel, autor, verlag, reihe, sprache ON buecher_titel
FOR EACH ROW EXECUTE FUNCTION titel_text_in_normalform();

CREATE INDEX idx_buecher_titel_search ON buecher_titel USING GIN (search_vector);
CREATE INDEX idx_buecher_titel_trgm ON buecher_titel USING gin (titel gin_trgm_ops);
CREATE INDEX idx_buecher_autor_trgm ON buecher_titel USING gin (autor gin_trgm_ops);
CREATE INDEX idx_buecher_isbn_trgm ON buecher_titel USING gin (isbn gin_trgm_ops);
-- Die Token-Suche der Omnibox vergleicht über suchnorm(...); die Indizes auf den
-- rohen Spalten oben greifen dafür nicht (siehe Migration 054).
CREATE INDEX idx_buecher_titel_suchnorm_trgm ON buecher_titel USING gin (suchnorm(titel) gin_trgm_ops);
CREATE INDEX idx_buecher_autor_suchnorm_trgm ON buecher_titel USING gin (suchnorm(autor) gin_trgm_ops);
CREATE INDEX idx_buecher_isbn_lower_trgm ON buecher_titel USING gin (lower(isbn) gin_trgm_ops);
CREATE INDEX idx_buecher_signatur_lower_trgm ON buecher_titel USING gin (lower(signatur) gin_trgm_ops);
-- Trägt die Signaturliste (DISTINCT) und den Gleichheitsteil des Inventur-Scopes
-- (Migration 060).
CREATE INDEX idx_buecher_titel_signatur ON buecher_titel (btrim(signatur))
    WHERE COALESCE(btrim(signatur), '') <> '';
CREATE INDEX idx_buecher_isbn_normalisiert ON buecher_titel (replace(isbn, '-', ''));
-- Migration 093: Teilindex auf die Minderheit der Lernmittel (Massenverlängerung,
-- Bestellbedarf, Statistik fragen genau nach ihnen).
CREATE INDEX idx_titel_lernmittel ON buecher_titel (ist_lernmittel) WHERE ist_lernmittel;
-- Migration 148: „alle Auflagen dieses Buchs" und die Gruppierung der Nachbestell-Liste.
-- Teilindex: Die meisten Titel gehören zu keinem Werk.
CREATE INDEX idx_buecher_titel_werk_id ON buecher_titel (werk_id) WHERE werk_id IS NOT NULL;

CREATE TRIGGER trg_buecher_titel_aktualisiert_am
BEFORE UPDATE ON buecher_titel
FOR EACH ROW EXECUTE FUNCTION set_aktualisiert_am();

-- Migration 138: Schlagworte am Titel, frei eintragbar wie in der bisherigen Bibliothekssoftware. Ein Wort ist
-- case-insensitiv eindeutig (die zuerst angelegte Schreibweise gewinnt); ein Titel trägt
-- beliebig viele. Eigene Tabelle statt Spalte am Titel, damit Umbenennen und Zählen eine
-- Zeile bzw. ein JOIN sind. Geschrieben über repository.SetzeSchlagworte (am Titel) und
-- internal/repository/schlagworte_pflege.go (Pflege, Migration 143).
CREATE TABLE schlagworte (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    wort TEXT NOT NULL,
    angelegt_am TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    -- Migration 143: Ein Verweis zeigt auf ein Wort („Tierfantasy" → „Fantasy"); wer ihn
    -- tippt, bekommt am Titel das Ziel. ist_filter: steht im Portal als Filter.
    verweis_auf UUID REFERENCES schlagworte(id) ON DELETE CASCADE,
    ist_filter BOOLEAN NOT NULL DEFAULT false,
    CONSTRAINT chk_schlagwort_form
        CHECK (wort = btrim(wort) AND wort <> '' AND char_length(wort) <= 80),
    CONSTRAINT chk_schlagwort_verweis_nicht_selbst
        CHECK (verweis_auf IS NULL OR verweis_auf <> id),
    CONSTRAINT chk_schlagwort_verweis_kein_filter
        CHECK (verweis_auf IS NULL OR NOT ist_filter)
);
CREATE UNIQUE INDEX uniq_schlagworte_wort ON schlagworte (lower(wort));
CREATE INDEX idx_schlagworte_verweis_auf ON schlagworte (verweis_auf) WHERE verweis_auf IS NOT NULL;

CREATE TABLE titel_schlagworte (
    titel_id UUID NOT NULL REFERENCES buecher_titel(id) ON DELETE CASCADE,
    schlagwort_id UUID NOT NULL REFERENCES schlagworte(id) ON DELETE CASCADE,
    PRIMARY KEY (titel_id, schlagwort_id)
);
-- Gegenrichtung zum Primärschlüssel: „wie viele Titel tragen das Wort".
CREATE INDEX idx_titel_schlagworte_schlagwort ON titel_schlagworte (schlagwort_id);

-- Migration 143: keine Kette von Verweisen, kein Titel an einem Verweis. Migration 144: Jeder
-- Trigger sperrt die geprüfte Zeile FOR SHARE, damit sich überschneidende Schreiber die Regel
-- nicht gemeinsam umgehen (jeder sah die offene Änderung des anderen nicht).
CREATE FUNCTION schlagwort_verweis_pruefen()
RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.verweis_auf IS NOT NULL THEN
        PERFORM 1 FROM schlagworte WHERE id = NEW.verweis_auf FOR SHARE;
        IF EXISTS (SELECT 1 FROM schlagworte WHERE id = NEW.verweis_auf AND verweis_auf IS NOT NULL) THEN
            RAISE EXCEPTION 'schlagwort_verweis_kette: ein Verweis zeigt auf ein Schlagwort, nicht auf einen Verweis';
        END IF;
        IF EXISTS (SELECT 1 FROM schlagworte WHERE verweis_auf = NEW.id) THEN
            RAISE EXCEPTION 'schlagwort_verweis_kette: auf dieses Wort zeigen Verweise';
        END IF;
        IF EXISTS (SELECT 1 FROM titel_schlagworte WHERE schlagwort_id = NEW.id) THEN
            RAISE EXCEPTION 'schlagwort_verweis_mit_titeln: ein Verweis trägt keine Titel';
        END IF;
    END IF;
    RETURN NEW;
END $$;

CREATE TRIGGER trg_schlagwort_verweis_pruefen
BEFORE INSERT OR UPDATE OF verweis_auf ON schlagworte
FOR EACH ROW EXECUTE FUNCTION schlagwort_verweis_pruefen();

CREATE FUNCTION titel_schlagwort_kein_verweis()
RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    PERFORM 1 FROM schlagworte WHERE id = NEW.schlagwort_id FOR SHARE;
    IF EXISTS (SELECT 1 FROM schlagworte WHERE id = NEW.schlagwort_id AND verweis_auf IS NOT NULL) THEN
        RAISE EXCEPTION 'schlagwort_verweis_mit_titeln: ein Titel hängt am Ziel eines Verweises, nicht am Verweis';
    END IF;
    RETURN NEW;
END $$;

CREATE TRIGGER trg_titel_schlagwort_kein_verweis
BEFORE INSERT OR UPDATE OF schlagwort_id ON titel_schlagworte
FOR EACH ROW EXECUTE FUNCTION titel_schlagwort_kein_verweis();


-- Table: buecher_exemplare (Physical items / book copies in circulation)
CREATE TABLE buecher_exemplare (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    titel_id UUID NOT NULL REFERENCES buecher_titel(id) ON DELETE CASCADE, -- Cascade delete copies if title is deleted
    barcode_id VARCHAR(100) UNIQUE NOT NULL,          -- Unique barcode sticker on the book copy
    zustand_notiz TEXT,                               -- Field for damage notes / physical condition remarks
    -- Vorgabe: der Kalendertag der Schule, nicht der der Sitzung (UTC) — Migration 139.
    erworben_am DATE NOT NULL DEFAULT ((now() AT TIME ZONE 'Europe/Berlin')::date),
    ist_ausleihbar BOOLEAN NOT NULL DEFAULT true,      -- Switch to block copies from being lent out
    -- Der frühere globale Inventur-Zustand (inventur_status/inventur_geprueft_am) wurde
    -- mit Migration 045 entfernt. Inventur-Fortschritt lebt jetzt session-gebunden in
    -- inventur_sessions / inventur_erfassungen (weiter unten definiert).
    ist_ausgesondert BOOLEAN NOT NULL DEFAULT false,   -- Decommissioned copies: hidden from catalog/kiosk/inventory, kept for statistics
    -- Grund des Abgangs (siehe Migration 043). Pflicht sobald ist_ausgesondert=true,
    -- sonst NULL — erzwungen durch chk_aussonderung_grund. Ermöglicht u. a. die
    -- Verlustquote (VERLUST) getrennt von planmäßigen Abgängen (AUSSORTIERT) und
    -- technischen Anpassungen (BESTANDSKORREKTUR).
    aussonderung_grund VARCHAR(20),
    etikett_gedruckt BOOLEAN NOT NULL DEFAULT false,   -- True if barcode label has been printed
    erweiterte_eigenschaften JSONB NOT NULL DEFAULT '{}', -- Flexible key-value metadata (e.g. shelf position, condition details)
    einkaufspreis DECIMAL(10,2) NOT NULL DEFAULT 0.00,
    -- Migration 127: Abschlag für den Zustand DIESES Exemplars in Prozent („20 % durch
    -- Wasserschaden", Anforderungsliste Nr. 2). Anders als der Listenpreis NOT NULL mit
    -- Vorgabe 0: „kein Schaden erfasst" und „0 % abgewertet" sind dasselbe, und jedes
    -- Exemplar hat einen Zustand. 100 ist erlaubt — ein unbenutzbares Buch ist die zweite
    -- Fallgruppe des Musteranschreibens, und sein Ersatzbetrag ist dann 0.
    zustand_abwertung_prozent SMALLINT NOT NULL DEFAULT 0
        CONSTRAINT chk_zustand_abwertung_bereich CHECK (zustand_abwertung_prozent BETWEEN 0 AND 100),
    -- Bestellung, aus der dieses Exemplar entstanden ist (Migration 063). Der
    -- Fremdschlüssel steht weiter unten: bestellungen_verlauf entsteht erst nach
    -- dieser Tabelle. NULL bei Altbestand und Handanlage.
    bestellung_id UUID,
    -- Zustand der Bestell-Pipeline (Migration 071): NULL = kein laufender
    -- Bestellvorgang. Ersetzt die früheren Magie-Texte "Im Zulauf…"/"Bestellt…"
    -- in zustand_notiz — die Notiz ist seither reiner Menschentext und steuert
    -- nichts mehr.
    bestellstatus TEXT DEFAULT NULL CONSTRAINT chk_exemplar_bestellstatus CHECK (bestellstatus IN ('bestellt', 'im_zulauf')),
    erstellt_am TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    aktualisiert_am TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    -- Letzte Bewegung (Migration 116): Ausleihe, Rückgabe, Rückholen, Aussonderung — von den
    -- Schreibern gesetzt, nicht vom aktualisiert_am-Trigger. NULL = keine bekannte Bewegung.
    -- Der Wächter des Nachbuchens weist Scans ab, die älter sind als dieser Stempel.
    letzte_bewegung_am TIMESTAMP WITH TIME ZONE,
    -- Freigabe im Abholfach (Migration 223): wann das Exemplar dort frei wurde, weil es niemand abgeholt
    -- hat. Gleich letzte_bewegung_am heißt: Es liegt noch dort (repository.sqlExemplarNochImAbholfach).
    abholfach_freigegeben_am TIMESTAMP WITH TIME ZONE,
    -- Abgangsdatum (Migration 128): WANN das Exemplar aus dem Bestand ging. Gesetzt vom
    -- Trigger trg_exemplar_abgangsdatum, nicht von den sechs Schreibern — der siebte würde
    -- es vergessen. NULL bei einem Exemplar im Bestand UND bei Altbestand, der schon vor
    -- der Migration ausgesondert war: „Zeitpunkt unbekannt" ist die Wahrheit über diese
    -- Zeilen; ein erfundenes Datum stünde als Tatsache in einem Bestandsnachweis.
    ausgesondert_am TIMESTAMP WITH TIME ZONE,
    -- Zugangsdatum (Migration 129): WANN das Exemplar in den Bestand kam. Nicht dasselbe wie
    -- erworben_am: Im Bestellweg entsteht die Zeile beim BESTELLEN, der Zugang ist erst der
    -- Wareneingang. Gesetzt vom Trigger trg_exemplar_zugangsdatum (Eintreffen) bzw.
    -- trg_exemplar_zugangsdatum_neu (Anlage außerhalb des Bestellwegs). NULL = steht noch im
    -- Zulauf, ist also kein Zugang — nicht „unbekannt".
    zugang_am DATE,
    -- Eigentum (Migration 150), wo es ausdrücklich bekannt ist — aus dem Vermerk der bisherigen Bibliothekssoftware oder
    -- von Hand. NULL = nicht gesetzt: Dann gilt der Topf der Bestellung, sonst der Titel
    -- (repository.ExemplarTopfSQL). Dasselbe Vokabular wie bestellungen_verlauf.mittel.
    eigentum TEXT
        CONSTRAINT chk_exemplar_eigentum CHECK (eigentum IS NULL OR eigentum IN ('land', 'schultraeger', 'spende')),
    -- Woher eigentum kommt (Migration 151): altsoftware (Übernahme) oder hand (Buchakte). NULL genau
    -- dann, wenn eigentum NULL ist — wer eigentum schreibt, nennt die Quelle.
    eigentum_quelle TEXT
        CONSTRAINT chk_exemplar_eigentum_quelle CHECK (eigentum_quelle IS NULL OR eigentum_quelle IN ('altsoftware', 'hand')),
    CONSTRAINT chk_exemplar_eigentum_mit_quelle CHECK ((eigentum IS NULL) = (eigentum_quelle IS NULL)),
    -- Standort (Migration 158): wo das Exemplar steht, wenn nicht an seinem Platz nach der
    -- Signatur. Freitext wie in der bisherigen Bibliothekssoftware („Bibliothek Klassensatz Regal 11"). NULL = kein
    -- besonderer Standort.
    standort TEXT
        CONSTRAINT chk_exemplar_standort CHECK (standort IS NULL OR (btrim(standort) <> '' AND char_length(standort) <= 255)),
    -- Signatur (Migration 204), wenn das Exemplar nicht unter der seines Titels steht. NULL = die des
    -- Titels; es folgt ihr, wenn sie sich ändert. Gelesen wird über repository.sqlExemplarSignatur.
    signatur TEXT
        CONSTRAINT chk_exemplar_signatur CHECK (signatur IS NULL OR (btrim(signatur) <> '' AND char_length(signatur) <= 255)),
    -- Hinweis beim Scannen (Migration 220): was die Theke bei Ausleihe und Rückgabe dieses Exemplars
    -- zeigt („1 CD hinten im Buch“). NULL = kein Hinweis.
    hinweis TEXT
        CONSTRAINT chk_exemplar_hinweis CHECK (hinweis IS NULL OR (btrim(hinweis) <> '' AND char_length(hinweis) <= 255)),
    -- Altes LMF-Etikett (Migration 166): Über diese Nummer finden Theke, Nachbuchen,
    -- Medienkatalog, Inventur und Theken-Auskunft das Exemplar wie über barcode_id. NULL = kein
    -- altes LMF-Etikett.
    lmf_barcode TEXT
        CONSTRAINT buecher_exemplare_lmf_barcode_key UNIQUE
        CONSTRAINT chk_exemplar_lmf_barcode CHECK (lmf_barcode IS NULL OR lmf_barcode LIKE 'LMF-%'),
    -- Migration 168: Eine LMF-Nummer ist nie die Nummer eines Exemplars; sie steht nur als altes
    -- Etikett in lmf_barcode und kommt so auf kein neues Etikett.
    CONSTRAINT chk_exemplar_barcode_keine_lmf_nummer CHECK (barcode_id NOT ILIKE 'LMF-%'),
    -- Migration 111: bestellstatus nur im Zulauf — jeder Ausgang (freigeben, aussondern)
    -- muss ihn räumen, sonst zählen OPAC/Inventur/Katalog das Exemplar nie.
    CONSTRAINT chk_exemplar_bestellstatus_nur_im_zulauf
        CHECK (bestellstatus IS NULL OR (ist_ausleihbar = false AND ist_ausgesondert = false))
);
CREATE INDEX idx_exemplare_bestellstatus ON buecher_exemplare (bestellstatus) WHERE bestellstatus IS NOT NULL;

CREATE INDEX idx_buecher_exemplare_barcode ON buecher_exemplare (barcode_id);
CREATE INDEX idx_buecher_exemplare_titel ON buecher_exemplare (titel_id);
-- Migration 204: die wenigen Exemplare mit eigener Signatur, für die Suche (sqlTitelUeberExemplarSignatur).
CREATE INDEX idx_exemplar_eigene_signatur ON buecher_exemplare (titel_id) WHERE signatur IS NOT NULL;

CREATE TRIGGER trg_buecher_exemplare_aktualisiert_am
BEFORE UPDATE ON buecher_exemplare
FOR EACH ROW EXECUTE FUNCTION set_aktualisiert_am();

-- Migration 112: Eine abholbereite Vormerkung folgt ihrem Exemplar. Verschwindet es aus
-- dem Umlauf (ausgesondert, nicht mehr ausleihbar, gelöscht), geht sie zurück auf
-- „wartend" — über jede Tür, nicht nur über die, die daran denkt.
CREATE OR REPLACE FUNCTION abholfach_folgt_dem_exemplar()
RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    UPDATE vormerkungen
       SET status = 'wartend', bereitgestellt_exemplar_id = NULL, bereitgestellt_bis = NULL
     WHERE bereitgestellt_exemplar_id = OLD.id AND status = 'abholbereit';
    IF TG_OP = 'DELETE' THEN
        RETURN OLD;
    END IF;
    RETURN NEW;
END $$;

CREATE TRIGGER trg_exemplar_aus_dem_umlauf
AFTER UPDATE OF ist_ausgesondert, ist_ausleihbar ON buecher_exemplare
FOR EACH ROW
WHEN ((NEW.ist_ausgesondert AND NOT OLD.ist_ausgesondert)
      OR (OLD.ist_ausleihbar AND NOT NEW.ist_ausleihbar))
EXECUTE FUNCTION abholfach_folgt_dem_exemplar();

CREATE TRIGGER trg_exemplar_geloescht_abholfach
BEFORE DELETE ON buecher_exemplare
FOR EACH ROW EXECUTE FUNCTION abholfach_folgt_dem_exemplar();

-- Migration 128: Das Abgangsdatum für das Abgangsbuch (Protokoll 1 des Medienzentrums).
-- Am Zustandswechsel, nicht an den sechs Schreibern: Status-Editor, Aussondern, Ausbuchen,
-- Schaden melden und zweimal die Bestandskorrektur der Inventur. Zurückgeholt heißt, der
-- Abgang war ein Irrtum — dann muss das Datum weg, sonst führte das Abgangsbuch Bücher,
-- die im Regal stehen.
CREATE OR REPLACE FUNCTION stempel_ausgesondert_am()
RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.ist_ausgesondert THEN
        NEW.ausgesondert_am := CURRENT_TIMESTAMP;
    ELSE
        NEW.ausgesondert_am := NULL;
    END IF;
    RETURN NEW;
END $$;

-- Nur der WECHSEL zählt: Ein zweites UPDATE auf ein bereits ausgesondertes Exemplar (etwa
-- eine Notiz) darf das Abgangsdatum nicht auf heute schieben.
CREATE TRIGGER trg_exemplar_abgangsdatum
BEFORE UPDATE OF ist_ausgesondert ON buecher_exemplare
FOR EACH ROW
WHEN (NEW.ist_ausgesondert IS DISTINCT FROM OLD.ist_ausgesondert)
EXECUTE FUNCTION stempel_ausgesondert_am();

CREATE INDEX IF NOT EXISTS idx_exemplare_ausgesondert_am
    ON buecher_exemplare (ausgesondert_am DESC)
    WHERE ist_ausgesondert = true;

-- Migration 129: das Gegenstück zum Abgangsdatum. Gestempelt wird nur, solange die Spalte
-- NULL ist — ein zweites Update verschiebt den Zugang nicht. Ausgesondert wird nicht
-- gestempelt: Ein bestelltes Exemplar, das nie ankam, ist kein Zugang.
--
-- Migration 130: der Tag kommt aus der SCHULZEITZONE, nicht aus CURRENT_DATE. Die
-- Sitzung läuft in UTC; bis 2 Uhr Berliner Zeit ist CURRENT_DATE dort noch der Vortag,
-- und ein Wareneingang um halb eins landete damit im falschen Halbjahr des
-- Zugangsbuchs. Gleiche Rechnung wie internal/pkg/schulzeit (SQLHeute).
CREATE OR REPLACE FUNCTION stempel_zugang_am()
RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        NEW.zugang_am := NEW.erworben_am;
    ELSE
        NEW.zugang_am := (now() AT TIME ZONE 'Europe/Berlin')::date;
    END IF;
    RETURN NEW;
END $$;

CREATE TRIGGER trg_exemplar_zugangsdatum_neu
BEFORE INSERT ON buecher_exemplare
FOR EACH ROW
WHEN (NEW.zugang_am IS NULL AND NEW.bestellstatus IS NULL)
EXECUTE FUNCTION stempel_zugang_am();

CREATE TRIGGER trg_exemplar_zugangsdatum
BEFORE UPDATE ON buecher_exemplare
FOR EACH ROW
WHEN (NEW.zugang_am IS NULL AND NEW.bestellstatus IS NULL AND NEW.ist_ausgesondert = false)
EXECUTE FUNCTION stempel_zugang_am();

CREATE INDEX IF NOT EXISTS idx_exemplare_zugang_am
    ON buecher_exemplare (zugang_am)
    WHERE zugang_am IS NOT NULL;

-- Migration 125: Ein Konto ohne Leserzeile darf nicht entstehen. Konten entstehen an
-- fuenf Stellen (Benutzerverwaltung, Selbstanmeldung, Uebernahme aus der bisherigen Bibliothekssoftware, Seed,
-- Testaufbauten); die sechste wuerde es vergessen, und ein Kollege, den die Theke nicht
-- findet, ist genau der Fehler, den der Umbau abschafft.
-- Migration 146: Jede A-Nummer, die aus leser verschwindet (endgültig gelöscht,
-- anonymisiert, zusammengeführt, geleert, umgeschrieben), steht hier — nur die Zahl, keine
-- Person. Der Generator zieht über das Maximum aus leser und dieser Tabelle; eine Nummer, die
-- einmal einer Person gehörte, gibt er nie wieder aus. Von Hand bleibt sie eintragbar.
CREATE TABLE ausweisnummern_ausgeschieden (
    nummer bigint PRIMARY KEY
        CONSTRAINT chk_ausweisnummer_ausgeschieden_positiv CHECK (nummer > 0)
);

-- Migration 136: EIN Generator für Ausweisnummern, in der Datenbank — die Trigger
-- aktives_konto_hat_ausweis und aktives_konto_behaelt_ausweis (145) und Go
-- (repository.SequenceRepository.NaechsteAusweisnummer) rufen ihn. Numerisch statt
-- lexikografisch, Fallback 10001, überlange Nummern werden übergangen; der Advisory-Lock
-- hält bis zum Ende der Transaktion. Seit Migration 146 auch über die ausgeschiedenen
-- Nummern, seit Migration 170 über die Nummern von Büchern.
CREATE OR REPLACE FUNCTION ausweis_nummer_start()
RETURNS bigint LANGUAGE plpgsql AS $$
DECLARE
    letzte bigint;
BEGIN
    PERFORM pg_advisory_xact_lock(hashtextextended('leser.barcode_id.A-', 0));
    SELECT GREATEST(
        (SELECT coalesce(max(substr(barcode_id, 3)::bigint), 0)
           FROM leser
          WHERE barcode_id LIKE 'A-%' AND substr(barcode_id, 3) ~ '^[0-9]{1,15}$'),
        (SELECT coalesce(max(nummer), 0) FROM ausweisnummern_ausgeschieden),
        (SELECT coalesce(max(substr(barcode_id, 3)::bigint), 0)
           FROM buecher_exemplare
          WHERE barcode_id LIKE 'A-%' AND substr(barcode_id, 3) ~ '^[0-9]{1,15}$'))
    INTO letzte;
    IF letzte > 0 THEN
        RETURN letzte + 1;
    END IF;
    RETURN 10001;
END $$;

-- Migration 146: Hält fest, welche A-Nummer eine Zeile verlässt — nach dem Schreiben: Der
-- Trigger sieht die Zeile, wie die vorgelagerten Trigger sie hinterlassen haben (etwa die neue
-- Nummer aus 145), und feuert nur, wenn die Änderung geschrieben wurde. Nur Einfügen: keine
-- Zählerzeile, die jeder Entferner nach seiner Leserzeile sperren müsste.
CREATE OR REPLACE FUNCTION ausweisnummer_ausgeschieden()
RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    n bigint;
BEGIN
    IF TG_OP = 'UPDATE' AND NEW.barcode_id IS NOT DISTINCT FROM OLD.barcode_id THEN
        RETURN NULL;
    END IF;
    IF OLD.barcode_id IS NULL OR OLD.barcode_id !~ '^A-[0-9]{1,15}$' THEN
        RETURN NULL;
    END IF;
    n := substr(OLD.barcode_id, 3)::bigint;
    IF n > 0 THEN
        INSERT INTO ausweisnummern_ausgeschieden (nummer) VALUES (n) ON CONFLICT DO NOTHING;
    END IF;
    RETURN NULL;
END $$;

CREATE TRIGGER trg_leser_ausweisnummer_ausgeschieden
AFTER DELETE OR UPDATE OF barcode_id ON leser
FOR EACH ROW EXECUTE FUNCTION ausweisnummer_ausgeschieden();

-- Die gedruckte Form, gleich repository.AusweisNummer: „A-" und mindestens fünf Ziffern.
CREATE OR REPLACE FUNCTION ausweisnummer(n bigint)
RETURNS text LANGUAGE sql IMMUTABLE AS $$
    SELECT 'A-' || CASE WHEN length(n::text) < 5 THEN lpad(n::text, 5, '0') ELSE n::text END
$$;

CREATE OR REPLACE FUNCTION konto_hat_leserzeile()
RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    neu_id uuid;
BEGIN
    IF NEW.leser_id IS NULL THEN
        INSERT INTO leser (vorname, nachname, art)
        VALUES (NEW.vorname, NEW.nachname, 'lehrkraft')
        RETURNING id INTO neu_id;
        NEW.leser_id := neu_id;
    END IF;
    RETURN NEW;
END $$;

CREATE TRIGGER trg_benutzer_hat_leserzeile
BEFORE INSERT ON benutzer
FOR EACH ROW EXECUTE FUNCTION konto_hat_leserzeile();

-- Migration 136/145: Ein AKTIVES Konto hat eine Ausweisnummer — vergeben beim Anlegen, bei
-- der Freischaltung und wenn ein aktives Konto an eine Zeile ohne Nummer wandert
-- (Zusammenführen, benutzer.leser_id). Aufgeschoben bis zum Commit, damit ein Schreiber der
-- Leserzeile in derselben Transaktion (repository.UpdateUser, Übernahme aus der bisherigen Bibliothekssoftware) vorher
-- sprechen kann. Ob eine Nummer fehlt, entscheidet das WHERE. Eine offene Zugangsanfrage
-- bekommt keine (Waisen-Regel, repository.loescheUnberuehrteLeserzeile).
CREATE OR REPLACE FUNCTION aktives_konto_hat_ausweis()
RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NOT NEW.aktiv OR NEW.leser_id IS NULL THEN
        RETURN NULL;
    END IF;
    UPDATE leser
    SET barcode_id = ausweisnummer(ausweis_nummer_start()), aktualisiert_am = CURRENT_TIMESTAMP
    WHERE id = NEW.leser_id AND barcode_id IS NULL AND deleted_at IS NULL AND anonymized_at IS NULL;
    RETURN NULL;
END $$;

CREATE CONSTRAINT TRIGGER trg_aktives_konto_hat_ausweis
AFTER INSERT OR UPDATE OF aktiv, leser_id ON benutzer
DEFERRABLE INITIALLY DEFERRED
FOR EACH ROW EXECUTE FUNCTION aktives_konto_hat_ausweis();

-- Migration 145: Verschwindet die Nummer eines aktiven Kontos (Akte oder
-- Benutzerverwaltung leeren sie), zieht der Trigger sofort eine neue aus demselben
-- Generator — VOR dem Schreiben, damit der Generator die alte noch mitzählt. NULL über
-- NULL bleibt dem aufgeschobenen Trigger oben. Der Name sortiert vor
-- trg_leser_nummer_ist_kein_buch, damit die gezogene Nummer dort geprüft wird.
CREATE OR REPLACE FUNCTION aktives_konto_behaelt_ausweis()
RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF OLD.barcode_id IS NULL OR NEW.barcode_id IS NOT NULL
       OR NEW.deleted_at IS NOT NULL OR NEW.anonymized_at IS NOT NULL THEN
        RETURN NEW;
    END IF;
    IF EXISTS (SELECT 1 FROM benutzer WHERE leser_id = NEW.id AND aktiv) THEN
        NEW.barcode_id := ausweisnummer(ausweis_nummer_start());
    END IF;
    RETURN NEW;
END $$;

CREATE TRIGGER trg_leser_aktives_konto_behaelt_ausweis
BEFORE UPDATE OF barcode_id ON leser
FOR EACH ROW EXECUTE FUNCTION aktives_konto_behaelt_ausweis();

-- Migration 118 hielt eine Ausweisnummer ueber ZWEI Tabellen eindeutig (Trigger
-- ausweis_eindeutig_ueber_personen), Migration 120 sorgte dafuer, dass ein
-- Kollegiumskonto eine Personenart bekommt. Beide sind mit Migration 125 gefallen:
-- Ausweisnummern stehen nur noch in leser, und uniq_schueler_barcode_active haelt sie
-- dort ohne Trigger eindeutig.

-- Migration 131: Eine Nummer ist entweder ein Buch oder ein Ausweis — nie beides. Die
-- Theke löst einen Scan ohne Vorsilbe zuerst als Buch auf; trüge ein Leser die Nummer
-- eines Exemplars, lüde sein Ausweis das Buch. Bis dahin prüfte das allein die
-- Übernahme aus der bisherigen Bibliothekssoftware für ihren eigenen Lauf. Muster von Migration 118: ein Wächter an
-- beiden Tabellen, CONSTRAINT-Name für den Code — ohne Advisory-Lock je Nummer, der bei
-- einem Massen-Import die Sperrtabelle füllt (65.000 Zeilen → out of shared memory). Leser
-- zählen nur aktiv (deleted_at IS NULL, wie uniq_schueler_barcode_active; Wiederherstellen
-- stößt an), Exemplare in jeder Zeile — auch ausgesondert tragen sie ihren Barcode.
CREATE OR REPLACE FUNCTION nummer_ist_buch_oder_ausweis()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.barcode_id IS NULL THEN
        RETURN NEW;
    END IF;
    IF TG_TABLE_NAME = 'leser' THEN
        IF NEW.deleted_at IS NOT NULL THEN
            RETURN NEW;
        END IF;
        IF TG_OP = 'UPDATE' THEN
            IF NEW.barcode_id IS NOT DISTINCT FROM OLD.barcode_id AND OLD.deleted_at IS NULL THEN
                RETURN NEW;
            END IF;
        END IF;
        IF EXISTS (SELECT 1 FROM buecher_exemplare WHERE barcode_id = NEW.barcode_id) THEN
            RAISE EXCEPTION 'Nummer % ist schon der Barcode eines Buchs', NEW.barcode_id
                USING ERRCODE = 'unique_violation', CONSTRAINT = 'uniq_nummer_ueber_buch_und_ausweis';
        END IF;
    ELSE
        IF TG_OP = 'UPDATE' THEN
            IF NEW.barcode_id IS NOT DISTINCT FROM OLD.barcode_id THEN
                RETURN NEW;
            END IF;
        END IF;
        IF EXISTS (SELECT 1 FROM leser WHERE barcode_id = NEW.barcode_id AND deleted_at IS NULL) THEN
            RAISE EXCEPTION 'Nummer % ist schon der Ausweis eines Lesers', NEW.barcode_id
                USING ERRCODE = 'unique_violation', CONSTRAINT = 'uniq_nummer_ueber_buch_und_ausweis';
        END IF;
    END IF;
    RETURN NEW;
END $$;

CREATE TRIGGER trg_leser_nummer_ist_kein_buch
BEFORE INSERT OR UPDATE OF barcode_id, deleted_at ON leser
FOR EACH ROW EXECUTE FUNCTION nummer_ist_buch_oder_ausweis();

CREATE TRIGGER trg_exemplar_nummer_ist_kein_ausweis
BEFORE INSERT OR UPDATE OF barcode_id ON buecher_exemplare
FOR EACH ROW EXECUTE FUNCTION nummer_ist_buch_oder_ausweis();

-- Migration 132: Jeder Wechsel von ist_ausgesondert oder ist_ausleihbar stempelt
-- letzte_bewegung_am (Migration 116) — als Regel, nicht als Auswahl der Schreiber. Einen
-- Stempel, den der Schreiber selbst setzt (Rückholen mit Scan-Zeit), lässt der Trigger
-- stehen; Ausleihe und Rückgabe stempeln weiter selbst (sqlStempelVor). GREATEST: nie
-- rückwärts, auch nicht aus einer früher begonnenen Transaktion.
CREATE OR REPLACE FUNCTION stempel_bewegung_bei_zustandswechsel()
RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF (NEW.ist_ausgesondert IS DISTINCT FROM OLD.ist_ausgesondert
        OR NEW.ist_ausleihbar IS DISTINCT FROM OLD.ist_ausleihbar)
       AND NEW.letzte_bewegung_am IS NOT DISTINCT FROM OLD.letzte_bewegung_am THEN
        NEW.letzte_bewegung_am := GREATEST(OLD.letzte_bewegung_am, CURRENT_TIMESTAMP);
    END IF;
    RETURN NEW;
END $$;

CREATE TRIGGER trg_exemplar_bewegung_bei_zustandswechsel
BEFORE UPDATE OF ist_ausgesondert, ist_ausleihbar ON buecher_exemplare
FOR EACH ROW EXECUTE FUNCTION stempel_bewegung_bei_zustandswechsel();


-- Table: class_books (LMF class to book catalog metadata association)
CREATE TABLE class_books (
    class_name VARCHAR(50) NOT NULL,
    book_id UUID NOT NULL REFERENCES buecher_titel(id) ON DELETE CASCADE,
    PRIMARY KEY (class_name, book_id)
);


-- Table: lehrer_anliegen (Wünsche und Meldungen der Lehrkräfte, Migration 075 —
-- Wunsch "Markl 2 für die 8G3" und Meldung "falsche Bücher" als EIN Mechanismus;
-- erledigt_am IS NULL = offen, beim Abhaken geht eine Mail an angefordert_von)
CREATE TABLE lehrer_anliegen (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    art TEXT NOT NULL CONSTRAINT chk_anliegen_art CHECK (art IN ('wunsch', 'meldung')),
    titel_text TEXT NOT NULL,
    titel_id UUID REFERENCES buecher_titel(id) ON DELETE SET NULL,
    isbn TEXT NOT NULL DEFAULT '',
    klasse TEXT NOT NULL DEFAULT '',
    kommentar TEXT NOT NULL DEFAULT '',
    angefordert_von UUID REFERENCES benutzer(id) ON DELETE SET NULL,
    erstellt_am TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    erledigt_am TIMESTAMP WITH TIME ZONE,
    erledigt_notiz TEXT NOT NULL DEFAULT ''
);
CREATE INDEX idx_anliegen_offen ON lehrer_anliegen (erstellt_am) WHERE erledigt_am IS NULL;


-- Table: geraete (Hardware devices like iPads, Laptops)
CREATE TABLE geraete (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    modellname VARCHAR(255) NOT NULL,
    seriennummer VARCHAR(255) UNIQUE,
    barcode_id VARCHAR(100) UNIQUE NOT NULL,
    zubehoer TEXT NOT NULL DEFAULT '', -- Comma separated checklist items
    ist_ausleihbar BOOLEAN NOT NULL DEFAULT true,
    ist_ausgesondert BOOLEAN NOT NULL DEFAULT false,
    zustand_notiz TEXT,
    erstellt_am TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    aktualisiert_am TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);


-- Table: ausleihen (Tracking loans/transactions)
CREATE TABLE ausleihen (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    exemplar_id UUID REFERENCES buecher_exemplare(id) ON DELETE RESTRICT,
    geraet_id UUID REFERENCES geraete(id) ON DELETE RESTRICT,
    
    -- Der Ausleiher: EIN Leser (Migration 125). Nullbar, weil die DSGVO-Anonymisierung
    -- die Buchung bewusst von der Person loest — die Zahl bleibt, der Mensch geht.
    -- Der Constraint traegt seinen Namen ausdruecklich: So heisst er auf dem gewachsenen
    -- Weg auch (Postgres vergibt genau diesen), und der Invarianten-Katalog kann ihn
    -- nennen (docs/invarianten_fundstellen_test.go).
    schueler_id UUID CONSTRAINT ausleihen_schueler_id_fkey REFERENCES leser(id) ON DELETE RESTRICT,
    
    ausgeliehen_am TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    rueckgabe_frist TIMESTAMP WITH TIME ZONE NOT NULL,
    rueckgabe_am TIMESTAMP WITH TIME ZONE,
    -- Wann der Vorgang gescannt wurde (Migration 116): online der Moment der Buchung, beim
    -- Nachbuchen der Scan-Zeitpunkt vom Theken-Rechner, höchstens Serverzeit.
    erfasst_am TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    
    bearbeiter_id UUID REFERENCES benutzer(id) ON DELETE SET NULL,          -- Staff checking out the book (Nullable for GDPR anonymization)
    rueckgabe_bearbeiter_id UUID REFERENCES benutzer(id) ON DELETE SET NULL,          -- Staff checking in the book
    
    ist_fremdrueckgabe BOOLEAN NOT NULL DEFAULT false, -- True if returned by someone other than the borrower
    ist_handapparat BOOLEAN NOT NULL DEFAULT false,    -- True if borrowed by a teacher (handapparat)

    -- Mahnwesen: Mahnstufe (0 = noch nie gemahnt) und Zeitpunkt der letzten Mahnung.
    -- Der Bulk-Mahnlauf (internal/api/mahnwesen/mahnbriefe.go) zählt mahnstufe pro Mahnung hoch.
    mahnstufe INTEGER NOT NULL DEFAULT 0,
    letztes_mahndatum TIMESTAMP WITH TIME ZONE,

    -- Gesucht (Migration 205): laut Leser zurückgegeben, aber weder zurückgebucht noch im Regal.
    -- Seit wann, und die Notiz dazu. NULL = nicht gesucht. Solange wird nicht gemahnt
    -- (repository.sqlAusleiheNichtGesucht).
    gesucht_seit TIMESTAMP WITH TIME ZONE,
    gesucht_grund TEXT,

    -- Wie oft die Ausleihe verlängert wurde, an der Theke und im Schülerkonto (Migration 222).
    verlaengerungen INTEGER NOT NULL DEFAULT 0,

    -- Constraint: Exactly one item must be borrowed (book or device)
    CONSTRAINT check_loan_item CHECK (
        (exemplar_id IS NOT NULL AND geraet_id IS NULL) OR
        (exemplar_id IS NULL AND geraet_id IS NOT NULL)
    ),
    
    -- Constraint: Return timestamp cannot precede the loan timestamp
    CONSTRAINT check_return_date CHECK (
        rueckgabe_am IS NULL OR rueckgabe_am >= ausgeliehen_am
    )
);

CREATE INDEX idx_ausleihen_exemplar ON ausleihen (exemplar_id);
CREATE INDEX idx_ausleihen_schueler ON ausleihen (schueler_id) WHERE schueler_id IS NOT NULL;
CREATE INDEX idx_ausleihen_aktive ON ausleihen (rueckgabe_am) WHERE rueckgabe_am IS NULL; -- Highly active lookup for current loans
-- Datenintegrität: höchstens EINE aktive Ausleihe je Exemplar bzw. Gerät (siehe Migration 033).
CREATE UNIQUE INDEX IF NOT EXISTS uniq_ausleihen_aktiv_exemplar ON ausleihen (exemplar_id) WHERE rueckgabe_am IS NULL AND exemplar_id IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_ausleihen_aktiv_geraet ON ausleihen (geraet_id) WHERE rueckgabe_am IS NULL AND geraet_id IS NOT NULL;
-- Migration 205: die offenen gesuchten Ausleihen, für die Liste „Meldungen“ und ihre Zahl.
CREATE INDEX idx_ausleihen_gesucht ON ausleihen (gesucht_seit) WHERE gesucht_seit IS NOT NULL AND rueckgabe_am IS NULL;
CREATE INDEX idx_ausleihen_rueckgabe_frist ON ausleihen (rueckgabe_frist);

-- Migration 137: Jede Rückgabe stempelt leser.letzter_vorgang_am — die Uhr der Karenz.
-- Hier und nicht in den Schreibpfaden, weil eine Rückgabe an mehreren Stellen entsteht
-- (Theke, Nachbuchen eines Offline-Scans, Sammelrückgabe); dasselbe Muster wie
-- konto_hat_leserzeile. Gestempelt wird nur nach VORNE: Das WHERE lässt das UPDATE aus,
-- wenn der Stempel schon später steht — eine nachgebuchte alte Rückgabe kann die Uhr
-- nicht zurückdrehen, und der Trigger schreibt bei den meisten Vorgängen genau einmal.
CREATE OR REPLACE FUNCTION leser_stempel_rueckgabe()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.schueler_id IS NULL OR NEW.rueckgabe_am IS NULL THEN
        RETURN NULL;
    END IF;
    UPDATE leser SET letzter_vorgang_am = NEW.rueckgabe_am
     WHERE id = NEW.schueler_id
       AND (letzter_vorgang_am IS NULL OR letzter_vorgang_am < NEW.rueckgabe_am);
    RETURN NULL;
END $$;

CREATE TRIGGER trg_leser_stempel_rueckgabe
AFTER INSERT OR UPDATE OF rueckgabe_am, schueler_id ON ausleihen
FOR EACH ROW EXECUTE FUNCTION leser_stempel_rueckgabe();


-- Table: schadensfaelle (Incidents concerning damaged or lost books)
CREATE TABLE schadensfaelle (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    exemplar_id UUID REFERENCES buecher_exemplare(id) ON DELETE RESTRICT,
    geraet_id UUID REFERENCES geraete(id) ON DELETE RESTRICT,
    ausleihe_id UUID REFERENCES ausleihen(id) ON DELETE SET NULL, -- Optional link to corresponding checkout
    
    -- Target person responsible (either student OR user/staff)
    schueler_id UUID CONSTRAINT schadensfaelle_schueler_id_fkey REFERENCES leser(id) ON DELETE RESTRICT,
    
    beschreibung TEXT NOT NULL,
    betrag NUMERIC(10, 2) NOT NULL DEFAULT 0.00 CONSTRAINT check_positive_amount CHECK (betrag >= 0.00),
    -- Fallgruppe des Bescheids (Migration 110): genau die zwei Kästchen des Formulars.
    art TEXT NOT NULL DEFAULT 'beschaedigt'
        CONSTRAINT chk_schaden_art CHECK (art IN ('nicht_zurueckgegeben', 'beschaedigt')),
    -- Zu welchem Brief diese Forderung als Position gehört (Migration 110); NULL = noch
    -- auf keinem Bescheid. Der Fremdschlüssel steht weiter unten, weil
    -- schadensersatz_bescheide erst nach dieser Tabelle entsteht.
    bescheid_id UUID,
    ist_bezahlt BOOLEAN NOT NULL DEFAULT false,
    
    erstellt_am TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    aktualisiert_am TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    storniert_am TIMESTAMP WITH TIME ZONE DEFAULT NULL,
    storniert_von UUID REFERENCES benutzer(id) ON DELETE SET NULL DEFAULT NULL,
    stornierungsgrund TEXT DEFAULT NULL,
    
    -- Constraint: Exactly one responsible person must be associated, or both NULL when anonymized/deleted
    
    -- Constraint: Exactly one item must be associated
    CONSTRAINT check_damage_item CHECK (
        (exemplar_id IS NOT NULL AND geraet_id IS NULL) OR
        (exemplar_id IS NULL AND geraet_id IS NOT NULL)
    )
);

CREATE INDEX idx_schadensfaelle_exemplar ON schadensfaelle (exemplar_id);
CREATE INDEX idx_schadensfaelle_schueler ON schadensfaelle (schueler_id) WHERE schueler_id IS NOT NULL;
CREATE INDEX idx_schadensfaelle_offene ON schadensfaelle (ist_bezahlt) WHERE ist_bezahlt = false; -- Fast extraction of unpaid fees

CREATE TRIGGER trg_schadensfaelle_aktualisiert_am
BEFORE UPDATE ON schadensfaelle
FOR EACH ROW EXECUTE FUNCTION set_aktualisiert_am();

-- Migration 137: Ein ABGESCHLOSSENER Schadensfall stempelt leser.letzter_vorgang_am.
-- Abgeschlossen heißt ist_bezahlt — das setzt die Bezahlung wie das Storno
-- (internal/repository/audit_system.go). Der Zeitpunkt ist der spätere von aktualisiert_am und
-- storniert_am; GREATEST übergeht dabei ein NULL. Gestempelt wird nur nach vorne.
CREATE OR REPLACE FUNCTION leser_stempel_schaden()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
DECLARE
    zeitpunkt TIMESTAMPTZ;
BEGIN
    IF NEW.schueler_id IS NULL OR NOT NEW.ist_bezahlt THEN
        RETURN NULL;
    END IF;
    zeitpunkt := GREATEST(NEW.aktualisiert_am, NEW.storniert_am);
    UPDATE leser SET letzter_vorgang_am = zeitpunkt
     WHERE id = NEW.schueler_id
       AND (letzter_vorgang_am IS NULL OR letzter_vorgang_am < zeitpunkt);
    RETURN NULL;
END $$;

CREATE TRIGGER trg_leser_stempel_schaden
AFTER INSERT OR UPDATE OF ist_bezahlt, storniert_am, aktualisiert_am, schueler_id ON schadensfaelle
FOR EACH ROW EXECUTE FUNCTION leser_stempel_schaden();


-- Table: audit_log (Audit trail for immutable security logs)
--
-- ⚠ VERWECHSLUNGSGEFAHR: Es gibt
-- ZWEI Protokoll-Tabellen, einen Buchstaben auseinander. Merkregel:
--   audit_log  (ohne s) = FACHLICHE Datensatz-Historie: wer hat welchen Datensatz
--                         in welcher Tabelle angefasst (tabelle/aktion/datensatz_id,
--                         Schreiber: repository insertAuditLog/LogSystemAktion).
--   audit_logs (mit s)  = ADMIN-Eingriffe mit IP-Adresse (admin_id/aktion/details,
--                         Schreiber: LogAdminAktion, z. B. UPDATE_SETTINGS, USER_CREATE).
-- Keine Umbenennung: Beide Namen stehen in zu vielen Abfragen, Tests und der
-- Aufbewahrungs-Routine (internal/jobs/cron_protokoll_aufbewahrung.go löscht beide). Wer hier eine
-- dritte Protokoll-Tabelle anlegt, wählt bitte einen unverwechselbaren Namen.
CREATE TABLE audit_log (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tabelle VARCHAR(50) NOT NULL,
    aktion VARCHAR(20) NOT NULL,
    datensatz_id UUID NOT NULL,
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    bearbeiter_id UUID REFERENCES benutzer(id) ON DELETE SET NULL,
    details JSONB DEFAULT NULL,
    akteur VARCHAR(10) NOT NULL DEFAULT 'USER' CHECK (akteur IN ('USER', 'SYSTEM')),
    kontext TEXT DEFAULT NULL
);

-- /api/audit liest die jüngsten 1000 Zeilen (ORDER BY timestamp DESC LIMIT 1000).
-- Ohne diesen Index sortiert Postgres dafür die ganze Tabelle — die im Betrieb
-- unbegrenzt wächst. Siehe Migration 057.
CREATE INDEX idx_audit_log_timestamp_desc ON audit_log (timestamp DESC);

-- Table: audit_logs (Admin-spezifische Eingriffe MIT IP — nicht verwechseln mit
-- audit_log (ohne s) = fachliche Datensatz-Historie; Merkregel siehe dort)
CREATE TABLE audit_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    admin_id UUID REFERENCES benutzer(id) ON DELETE SET NULL,
    aktion VARCHAR(255) NOT NULL,
    details JSONB NOT NULL DEFAULT '{}',
    ip_adresse VARCHAR(45),
    zeitstempel TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);


-- Table: lieferanten (Book suppliers)
CREATE TABLE lieferanten (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL,
    kundennummer VARCHAR(100) NOT NULL,
    erstellt_am TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    -- Der EINE Händler, über den die Schule bestellt (Migration 066, vorher drei einzelne
    -- Schalter): im Bestellformular vorausgewählt, bekommt statt der reinen Bestellmail
    -- den Bestelllink (Etikettengröße + Bestätigung) und beklebt die Bücher selbst —
    -- seine Exemplare stehen deshalb nicht auf der Nachdruck-Liste. Alle anderen Händler
    -- bekommen einfach nur die Bestellmail.
    ist_hauptlieferant BOOLEAN NOT NULL DEFAULT false,
    -- Zweites Kundenkonto beim selben Händler für Bestellungen aus Mitteln des
    -- Schulträgers (Schülerbücherei) — Händler führen Lernmittel und Bibliothek oft
    -- getrennt (anderer Nachlass, andere Rechnungsstelle). Leer = dieselbe Nummer wie
    -- kundennummer (Migration 109).
    kundennummer_schultraeger VARCHAR(100) NOT NULL DEFAULT '',
    -- Nachlass in Prozent, den der Händler je Topf gibt; eine Spende rechnet wie die
    -- Schülerbücherei (Migration 212).
    nachlass_land INTEGER NOT NULL DEFAULT 12
        CONSTRAINT lieferanten_nachlass_land_check CHECK (nachlass_land BETWEEN 0 AND 100),
    nachlass_schultraeger INTEGER NOT NULL DEFAULT 10
        CONSTRAINT lieferanten_nachlass_schultraeger_check CHECK (nachlass_schultraeger BETWEEN 0 AND 100)
);

-- Höchstens EINER. Zwei Hauptlieferanten wären ein stiller Fehler: Beide bekämen den Link
-- zur selben Bestellung, wer zuerst bestätigt, gewinnt — und bei der Vorauswahl entschiede
-- die Sortierung, welcher im Formular steht. Der Teil-Index lässt nur eine Zeile mit true zu.
CREATE UNIQUE INDEX idx_lieferanten_ein_hauptlieferant ON lieferanten (ist_hauptlieferant) WHERE ist_hauptlieferant;


-- Table: schadensersatz_bescheide (One dunning notice = one letter, Migration 110)
--
-- Die Positionen des Briefs sind die Forderungen selbst (schadensfaelle.bescheid_id) —
-- keine zweite Positionstabelle, damit Sperre, Löschblockade, Auskunft und
-- Bezahlt/Storno unverändert an der Forderung hängen.
CREATE TABLE schadensersatz_bescheide (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    -- SET NULL und nullbar, wie bei der Ausleihhistorie: Der Bescheid überlebt die
    -- DSGVO-Löschung als Beleg OHNE PERSON — Referenznummer und Betrag bleiben, der
    -- Klarname im Snapshot wird bei der Tilgung geleert. RESTRICT hätte die berechtigte
    -- Löschung blockiert; die Sperre bei offenen Vorgängen liegt an der Forderung.
    schueler_id         UUID REFERENCES leser(id) ON DELETE SET NULL,
    -- Dasselbe Vokabular wie bestellungen_verlauf.mittel (Migration 109).
    mittel              TEXT NOT NULL
        CONSTRAINT chk_bescheid_mittel CHECK (mittel IN ('land', 'schultraeger')),
    kassenjahr          INTEGER NOT NULL,
    laufende_nr         INTEGER NOT NULL
        CONSTRAINT chk_bescheid_laufende_nr CHECK (laufende_nr >= 1),
    referenznummer      TEXT NOT NULL UNIQUE,
    -- Der Kalendertag der Schule, nicht der der Sitzung (UTC) — Migration 142.
    brief_datum         DATE NOT NULL DEFAULT ((now() AT TIME ZONE 'Europe/Berlin')::date),
    frist_bis           DATE NOT NULL,
    gesamtbetrag        NUMERIC(10,2) NOT NULL DEFAULT 0.00
        CONSTRAINT chk_bescheid_betrag CHECK (gesamtbetrag >= 0.00),
    -- Anrede, Name und Anschrift zum Briefdatum: Der Nachdruck ergibt dasselbe Blatt wie
    -- das Original, auch nach einem Umzug.
    empfaenger_snapshot JSONB NOT NULL DEFAULT '{}'::jsonb,
    -- Die Angaben der Schule zum Briefdatum (Migration 141): Schulanschrift, Zeichen,
    -- Bearbeiter, Zahlstelle, Bankverbindung, Aufsicht, Schulleitung. NULL = älter.
    absender_snapshot   JSONB,
    status              TEXT NOT NULL DEFAULT 'offen'
        CONSTRAINT chk_bescheid_status CHECK (status IN ('offen', 'uebergeben', 'erledigt')),
    uebergeben_am       TIMESTAMPTZ,
    erledigt_am         TIMESTAMPTZ,
    rueckgabe_nach_uebergabe BOOLEAN NOT NULL DEFAULT false,
    erstellt_von        UUID REFERENCES benutzer(id) ON DELETE SET NULL,
    erstellt_am         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    letzter_druck_am    TIMESTAMPTZ,
    CONSTRAINT uniq_bescheid_nummer UNIQUE (mittel, kassenjahr, laufende_nr)
);

CREATE INDEX idx_bescheide_offen_frist
    ON schadensersatz_bescheide (frist_bis)
    WHERE status = 'offen';

CREATE INDEX idx_bescheide_schueler
    ON schadensersatz_bescheide (schueler_id, brief_datum DESC);

ALTER TABLE schadensfaelle
    ADD CONSTRAINT schadensfaelle_bescheid_id_fkey
    FOREIGN KEY (bescheid_id) REFERENCES schadensersatz_bescheide(id) ON DELETE SET NULL;

CREATE INDEX idx_schadensfaelle_bescheid
    ON schadensfaelle (bescheid_id)
    WHERE bescheid_id IS NOT NULL;

-- Table: schadensersatz_nummern (the ONE reference-number generator, Migration 110)
--
-- Eine Zeile je Topf und Kassenjahr; gezogen wird mit UPDATE … RETURNING, das die Zeile
-- für die Dauer der Transaktion sperrt. Kein MAX+1 über die Bescheide — zwei gleichzeitige
-- Briefe bekämen dieselbe Nummer, und eine Nummer darf nie zweimal vergeben werden.
CREATE TABLE schadensersatz_nummern (
    mittel     TEXT NOT NULL
        CONSTRAINT chk_nummern_mittel CHECK (mittel IN ('land', 'schultraeger')),
    kassenjahr INTEGER NOT NULL,
    letzte_nr  INTEGER NOT NULL DEFAULT 0
        CONSTRAINT chk_nummern_letzte_nr CHECK (letzte_nr >= 0),
    PRIMARY KEY (mittel, kassenjahr)
);


-- Table: bestellungen_verlauf (Order history — one record per submitted order)
CREATE TABLE bestellungen_verlauf (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    lieferant_id       UUID REFERENCES lieferanten(id) ON DELETE SET NULL,
    lieferant_name     TEXT NOT NULL,
    lieferant_email    TEXT NOT NULL,
    kundennummer       TEXT NOT NULL DEFAULT '',
    bestelldatum       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    gesamtbetrag       DECIMAL(10,2) NOT NULL DEFAULT 0.00,
    anzahl_exemplare   INTEGER NOT NULL DEFAULT 0,
    -- Zeitpunkt der externen Bestellbestätigung durch den Lieferanten (z. B. über den
    -- Link). NULL = noch nicht bestätigt (Migration 062).
    bestaetigt_am      TIMESTAMPTZ,
    -- Beim Bestätigen gewählte Etikettengröße ('klein'/'gross'), NULL solange
    -- unbestätigt (Migration 062).
    etiketten_groesse  TEXT
        CONSTRAINT bestellungen_verlauf_etiketten_groesse_check
        CHECK (etiketten_groesse IS NULL OR etiketten_groesse IN ('klein', 'gross')),
    -- Bogenraster der KLEINEN Etiketten, das der Lieferant beim Drucken gewaehlt hat
    -- (z. B. 'zweckform_l4760'), NULL wenn nicht angegeben (Migration 067).
    -- Bewusst OHNE CHECK: Die gueltigen Werte stehen in internal/api/label_formats.go und wachsen;
    -- geprueft wird an der Eingangstuer (istBekanntesEtikettFormat, 400 statt 500).
    etiketten_format   TEXT,
    -- Bestätigungs-Link an den Lieferanten (Migration 063). Gespeichert wird NUR der
    -- SHA-256 des Tokens: Ein Datenbank-Auszug enthält damit keine benutzbaren Links.
    bestaetigungs_token_hash TEXT,
    token_gueltig_bis  TIMESTAMPTZ,
    -- 'lieferant' = über den Link bestätigt, 'bibliothek' = manuell nachgetragen.
    bestaetigt_durch   TEXT
        CONSTRAINT bestellungen_verlauf_bestaetigt_durch_check
        CHECK (bestaetigt_durch IS NULL OR bestaetigt_durch IN ('lieferant', 'bibliothek')),
    idempotenz_schluessel UUID,                           -- Doppelklick-Schutz (Migration 077)
    -- Aus welchem Topf bestellt wurde (Migration 109): 'land' = Lernmittelfreiheit
    -- (Eigentum des Landes), 'schultraeger' = Schülerbücherei (Mittel des Schulträgers),
    -- 'spende' = ohne Topf, etwa mit Geld des Fördervereins (Migration 182). Eine Bestellung = ein Topf; der Vermerk steht auf Anschreiben und Mail, weil der
    -- Händler danach Nachlass und Rechnungsweg richtet. Pflicht für neue Bestellungen
    -- (Go-Guard, 400 an der Tür); NULL nur bei Alt-Bestellungen ohne eindeutige Zuordnung.
    mittel             TEXT
        CONSTRAINT bestellungen_verlauf_mittel_check
        CHECK (mittel IS NULL OR mittel IN ('land', 'schultraeger', 'spende')),
    -- Zeitpunkt des letzten gescheiterten Versands der Bestellmail (Migration 161). NULL =
    -- kein gescheiterter Versand vermerkt: die Mail ging raus, oder die Bestellung ist älter
    -- als die Spalte. Ein gelungener erneuter Versand setzt sie wieder auf NULL.
    mail_gescheitert_am TIMESTAMPTZ,
    -- 'altsoftware' = aus der Übernahme, leer = im Programm bestellt (Migration 189).
    herkunft           TEXT
        CONSTRAINT bestellungen_verlauf_herkunft_check
        CHECK (herkunft IS NULL OR herkunft = 'altsoftware'),
    -- Nachlass in Prozent, mit dem die Bestellung gerechnet ist: Einkaufspreis der Exemplare und
    -- gesamtbetrag gelten nach Abzug. NULL = bestellt, bevor das Programm Nachlass kannte; deren
    -- Preise bekommen nie einen Abzug (Migration 212). Aus der Übernahme bleibt NULL, was ihr Dokument
    -- nicht eindeutig nennt (altsoftware.TrageBestellpreiseNach).
    nachlass           INTEGER
        CONSTRAINT bestellungen_verlauf_nachlass_check
        CHECK (nachlass IS NULL OR nachlass BETWEEN 0 AND 100)
);

-- Doppelklick-Schutz Bestellung: zweite Anfrage mit demselben Schlüssel läuft hier auf.
CREATE UNIQUE INDEX IF NOT EXISTS uniq_bestellung_idempotenz
    ON bestellungen_verlauf (idempotenz_schluessel)
    WHERE idempotenz_schluessel IS NOT NULL;

-- Neueste Bestellungen (Historie mit LIMIT) und Zeitraumfilter (Bestellbericht).
-- Ohne ihn liest Postgres für die 200 neuesten Zeilen die ganze Tabelle (Migration 064).
CREATE INDEX idx_bestellungen_verlauf_datum
    ON bestellungen_verlauf (bestelldatum DESC);

-- Teil-Index: Bestellungen ohne Link tragen NULL, das darf beliebig oft vorkommen. Er
-- ist zugleich der Zugriffspfad der öffentlichen Seite, die nur den Hash kennt.
CREATE UNIQUE INDEX idx_bestellungen_token_hash
    ON bestellungen_verlauf (bestaetigungs_token_hash)
    WHERE bestaetigungs_token_hash IS NOT NULL;

-- Table: bestellungen_positionen (Line items per order)
CREATE TABLE bestellungen_positionen (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    bestellung_id UUID NOT NULL REFERENCES bestellungen_verlauf(id) ON DELETE CASCADE,
    titel_id      UUID REFERENCES buecher_titel(id) ON DELETE SET NULL,
    titel_name    TEXT NOT NULL,
    isbn          TEXT NOT NULL DEFAULT '',
    menge         INTEGER NOT NULL,
    einzelpreis   DECIMAL(10,2) NOT NULL DEFAULT 0.00,
    -- Stand diese Position auf dem Barcodebogen der Bestellmail? Steuert, welche
    -- Etiketten die öffentliche Bestätigungsseite druckt (Migration 063).
    mit_vorab_barcode BOOLEAN NOT NULL DEFAULT false
);

CREATE INDEX idx_bestellpositionen_bestellung ON bestellungen_positionen(bestellung_id);

-- Nachgereichter Fremdschlüssel: buecher_exemplare.bestellung_id (Migration 063). Er
-- kann erst hier stehen, weil die Exemplar-Tabelle weiter oben angelegt wird. ON DELETE
-- SET NULL — das Exemplar überlebt eine gelöschte Bestellung, es steht ja im Regal.
ALTER TABLE buecher_exemplare
    ADD CONSTRAINT buecher_exemplare_bestellung_fkey
    FOREIGN KEY (bestellung_id) REFERENCES bestellungen_verlauf(id) ON DELETE SET NULL;

CREATE INDEX idx_buecher_exemplare_bestellung
    ON buecher_exemplare (bestellung_id)
    WHERE bestellung_id IS NOT NULL;

-- Exemplare ohne gedrucktes Etikett je Titel (Migration 064). Die Bedingung muss
-- wortgleich zu etikettenOffenBedingung (internal/api/druck/etiketten_offen.go) bleiben — sonst kann
-- Postgres den Teil-Index nicht mehr verwenden, und er wird still nutzlos.
CREATE INDEX idx_buecher_exemplare_etikett_offen
    ON buecher_exemplare (titel_id)
    WHERE etikett_gedruckt = false AND ist_ausgesondert = false;


-- Table: vormerkungen (Individual book reservations / waitlist)
CREATE TABLE vormerkungen (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    titel_id    UUID NOT NULL REFERENCES buecher_titel(id) ON DELETE CASCADE,
    schueler_id UUID REFERENCES leser(id) ON DELETE CASCADE,
    notiz       TEXT,
    erstellt_am TIMESTAMPTZ NOT NULL DEFAULT now(),
    status      VARCHAR(50) DEFAULT 'wartend' NOT NULL,
    bereitgestellt_exemplar_id UUID REFERENCES buecher_exemplare(id) ON DELETE SET NULL,
    
    UNIQUE(titel_id, schueler_id)
);

CREATE INDEX idx_vormerkungen_titel_id ON vormerkungen(titel_id);


-- Table: klassensatz_reservierungen (Teacher-submitted class-set reservation requests)
CREATE TABLE klassensatz_reservierungen (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    titel_id         UUID NOT NULL REFERENCES buecher_titel(id) ON DELETE CASCADE,
    klasse           VARCHAR(50) NOT NULL,
    anzahl           INTEGER NOT NULL DEFAULT 1,
    notiz            TEXT,
    angefordert_von  UUID REFERENCES benutzer(id) ON DELETE SET NULL,
    erledigt         BOOLEAN NOT NULL DEFAULT false,
    erstellt_am      TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    idempotenz_schluessel UUID,                            -- Doppelklick-Schutz (Migration 076)
    erledigt_notiz   TEXT NOT NULL DEFAULT '',             -- Notiz der Bibliothek in der Bereit-Mail (Migration 088)
    erledigt_am      TIMESTAMP WITH TIME ZONE              -- Abschlusszeitpunkt; NULL = vor Migration 089 abgeschlossen
);

-- Doppelklick-Schutz: zweite Anfrage mit demselben Schlüssel läuft hier auf (No-op).
CREATE UNIQUE INDEX IF NOT EXISTS uniq_ksr_idempotenz
    ON klassensatz_reservierungen (idempotenz_schluessel)
    WHERE idempotenz_schluessel IS NOT NULL;

-- Table: lmf_termine / lmf_termin_klassen (LMF-Plan: Rückgabe- und Ausgabetermine je
-- Klasse, Migration 096 — ersetzt die Excel-Tabelle der Schule; der Rückgabe-Termin
-- einer Klasse ist die Frist ihrer Lernmittel)
CREATE TABLE lmf_termine (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    datum           DATE NOT NULL,
    stunde          SMALLINT NOT NULL CONSTRAINT chk_lmf_termine_stunde CHECK (stunde BETWEEN 1 AND 12),
    art             TEXT NOT NULL CONSTRAINT chk_lmf_termine_art CHECK (art IN ('rueckgabe', 'ausgabe')),
    vermerk         TEXT NOT NULL DEFAULT '',
    erstellt_am     TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    aktualisiert_am TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TRIGGER trg_lmf_termine_aktualisiert_am
BEFORE UPDATE ON lmf_termine
FOR EACH ROW EXECUTE FUNCTION set_aktualisiert_am();

CREATE INDEX idx_lmf_termine_datum ON lmf_termine (datum, stunde);

CREATE TABLE lmf_termin_klassen (
    termin_id UUID NOT NULL REFERENCES lmf_termine(id) ON DELETE CASCADE,
    klasse    VARCHAR(50) NOT NULL,
    PRIMARY KEY (termin_id, klasse)
);

CREATE INDEX idx_lmf_termin_klassen_klasse ON lmf_termin_klassen (klasse);

-- Table: lmf_plaene / lmf_plan_ausgelassen (Migration 097): Der Plan ist eine
-- REIHENFOLGE, die auf Schultage × Stunden gegossen wird. Der Rahmen (erster Tag,
-- Startstunde, Stunden je Tag) steht je Art und Schuljahr hier; die Zeilen in
-- lmf_termine tragen plan_id und position, Datum und Stunde rechnet der Server.
-- Ausgelassene Klassen (die Oberstufe organisiert sich selbst) werden nicht angemahnt.
CREATE TABLE lmf_plaene (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    art              TEXT NOT NULL CONSTRAINT chk_lmf_plaene_art CHECK (art IN ('rueckgabe', 'ausgabe')),
    schuljahr_beginn DATE NOT NULL,
    erster_tag       DATE NOT NULL,
    startstunde      SMALLINT NOT NULL DEFAULT 1 CONSTRAINT chk_lmf_plaene_startstunde CHECK (startstunde BETWEEN 1 AND 12),
    stunden_je_tag   SMALLINT NOT NULL DEFAULT 6 CONSTRAINT chk_lmf_plaene_stunden CHECK (stunden_je_tag BETWEEN 1 AND 12),
    erstellt_am      TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    aktualisiert_am  TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    -- Migration 100 (hinten, wie ADD COLUMN sie anhängt): NULL = Entwurf (nur im Planer
    -- sichtbar, keine Fristen); gesetzt = veröffentlicht, gilt für Portal, PDF des
    -- Kollegiums und die Frist-Kopplung.
    veroeffentlicht_am TIMESTAMP WITH TIME ZONE,
    -- Migration 101: Anker des Rückgabe-Plans am ENDE (Donnerstag vor den Sommerferien,
    -- 4. Stunde); erster_tag/startstunde sind dann gerechnet. Beim Ausgabe-Plan NULL.
    letzter_tag      DATE,
    letzte_stunde    SMALLINT CONSTRAINT chk_lmf_plaene_letzte_stunde CHECK (letzte_stunde BETWEEN 1 AND 12),
    CONSTRAINT uniq_lmf_plaene_art_schuljahr UNIQUE (art, schuljahr_beginn),
    CONSTRAINT chk_lmf_plaene_anker
        CHECK ((art = 'rueckgabe') = (letzter_tag IS NOT NULL AND letzte_stunde IS NOT NULL))
);

COMMENT ON COLUMN lmf_plaene.veroeffentlicht_am IS
    'NULL = Entwurf (nur im Planer sichtbar, keine Fristen); gesetzt = gilt für Portal, PDF und Frist-Kopplung.';
COMMENT ON COLUMN lmf_plaene.letzter_tag IS
    'Anker des Rückgabe-Plans: letzter Tag (Donnerstag vor den Sommerferien); erster_tag ist dann gerechnet. NULL beim Ausgabe-Plan.';

CREATE TRIGGER trg_lmf_plaene_aktualisiert_am
BEFORE UPDATE ON lmf_plaene
FOR EACH ROW EXECUTE FUNCTION set_aktualisiert_am();

-- NOT NULL seit Migration 098: Eine Zeile ohne Plan wäre eine Waise — sichtbar in Portal
-- und PDF, fristsetzend, aber vom Planer weder zeigbar noch löschbar.
ALTER TABLE lmf_termine
    ADD COLUMN plan_id  UUID NOT NULL REFERENCES lmf_plaene(id) ON DELETE CASCADE,
    ADD COLUMN position INTEGER NOT NULL;

-- Migration 115: Die drei strukturellen Zusicherungen des Planers. Sie galten vorher nur
-- per Verabredung (ein Schreiber, SaveLmfPlanIn) — hier stehen sie auch für den Weg, den
-- kein Go-Code nimmt. uniq_lmf_plaene_id_art ist der Bezugspunkt des zusammengesetzten
-- Fremdschlüssels; die Art eines Plans ändert sich nie. Der Unique-Index über
-- (plan_id, position) ersetzt zugleich den früheren idx_lmf_termine_plan.
ALTER TABLE lmf_plaene
    ADD CONSTRAINT uniq_lmf_plaene_id_art UNIQUE (id, art),
    ADD CONSTRAINT chk_lmf_plaene_letzte_stunde_im_tag
        CHECK (letzte_stunde IS NULL OR letzte_stunde <= stunden_je_tag);

ALTER TABLE lmf_termine
    ADD CONSTRAINT uniq_lmf_termine_plan_position UNIQUE (plan_id, position),
    ADD CONSTRAINT fk_lmf_termine_plan_art FOREIGN KEY (plan_id, art)
        REFERENCES lmf_plaene (id, art) ON DELETE CASCADE;

CREATE TABLE lmf_plan_ausgelassen (
    plan_id UUID NOT NULL REFERENCES lmf_plaene(id) ON DELETE CASCADE,
    klasse  VARCHAR(50) NOT NULL,
    PRIMARY KEY (plan_id, klasse)
);

-- Migration 099: feste Plätze und freie Tage. fest = Datum und Stunde der Zeile sind
-- vorgegeben (die Klasse mit dem Ausflug), nicht gerechnet; die übrigen Zeilen fließen
-- um den Platz herum. lmf_plan_freie_tage: Tage, die dieser Plan überspringt
-- (Brückentag, pädagogischer Tag) — gesetzliche Feiertage kennt der Server selbst.
ALTER TABLE lmf_termine
    ADD COLUMN fest BOOLEAN NOT NULL DEFAULT false;

CREATE TABLE lmf_plan_freie_tage (
    plan_id UUID NOT NULL REFERENCES lmf_plaene(id) ON DELETE CASCADE,
    datum   DATE NOT NULL,
    grund   TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (plan_id, datum)
);

-- -------------------------------------------------------------
-- Klassen-Vokabular (Migration 079): EINE klassen-Tabelle, an der schueler,
-- klassen_lehrer_mapping, class_books und klassensatz_reservierungen per FK hängen.
-- BEFORE-Trigger kanonisieren jeden geschriebenen Wert auf die registrierte
-- Schreibweise (Normal-Schlüssel: klein, ohne Leerzeichen, ohne führende Nullen)
-- und registrieren Unbekanntes selbst — jede Schreib-Tür (LUSD, Versetzung,
-- Formulare, die bisherige Bibliothekssoftware, Seeds, Hand-SQL) läuft durch dieselbe Kanonisierung.
-- lehrer_anliegen.klasse bleibt BEWUSST Freitext (Oberstufenkurse, Migration 075).
-- Sonderwerte ('ABG', '' nach DSGVO-Anonymisierung, Lesergruppen-Kürzel) sind
-- gewöhnliche Vokabeln. Die Versetzung benennt NICHT um, sie hängt Schüler an
-- andere Namen — Bücherlisten kleben damit weiter am Curriculum.
-- -------------------------------------------------------------
CREATE FUNCTION klassen_normkey(text) RETURNS text
LANGUAGE sql IMMUTABLE AS $$
    SELECT regexp_replace(lower(replace(btrim($1), ' ', '')), '^0+(\d)', '\1')
$$;

CREATE TABLE klassen (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(50) NOT NULL UNIQUE,          -- die angezeigte, kanonische Schreibweise
    erstellt_am TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    aktualisiert_am TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TRIGGER trg_klassen_aktualisiert_am
BEFORE UPDATE ON klassen
FOR EACH ROW EXECUTE FUNCTION set_aktualisiert_am();

CREATE UNIQUE INDEX uniq_klassen_normkey ON klassen (klassen_normkey(name));

CREATE FUNCTION klasse_kanonisieren() RETURNS trigger
LANGUAGE plpgsql AS $$
DECLARE kanonisch text;
BEGIN
    IF NEW.klasse IS NULL THEN RETURN NEW; END IF;
    NEW.klasse := btrim(NEW.klasse);
    SELECT name INTO kanonisch FROM klassen
    WHERE klassen_normkey(name) = klassen_normkey(NEW.klasse);
    IF kanonisch IS NULL THEN
        INSERT INTO klassen (name) VALUES (NEW.klasse) ON CONFLICT DO NOTHING;
        SELECT name INTO kanonisch FROM klassen
        WHERE klassen_normkey(name) = klassen_normkey(NEW.klasse);
    END IF;
    IF kanonisch IS NOT NULL THEN
        NEW.klasse := kanonisch;
    END IF;
    RETURN NEW;
END $$;

CREATE FUNCTION class_name_kanonisieren() RETURNS trigger
LANGUAGE plpgsql AS $$
DECLARE kanonisch text;
BEGIN
    IF NEW.class_name IS NULL THEN RETURN NEW; END IF;
    NEW.class_name := btrim(NEW.class_name);
    SELECT name INTO kanonisch FROM klassen
    WHERE klassen_normkey(name) = klassen_normkey(NEW.class_name);
    IF kanonisch IS NULL THEN
        INSERT INTO klassen (name) VALUES (NEW.class_name) ON CONFLICT DO NOTHING;
        SELECT name INTO kanonisch FROM klassen
        WHERE klassen_normkey(name) = klassen_normkey(NEW.class_name);
    END IF;
    IF kanonisch IS NOT NULL THEN
        NEW.class_name := kanonisch;
    END IF;
    RETURN NEW;
END $$;

CREATE TRIGGER trg_schueler_klasse_vokabular
BEFORE INSERT OR UPDATE OF klasse ON leser
FOR EACH ROW EXECUTE FUNCTION klasse_kanonisieren();

CREATE TRIGGER trg_klm_klasse_vokabular
BEFORE INSERT OR UPDATE OF klasse ON klassen_lehrer_mapping
FOR EACH ROW EXECUTE FUNCTION klasse_kanonisieren();

CREATE TRIGGER trg_class_books_vokabular
BEFORE INSERT OR UPDATE OF class_name ON class_books
FOR EACH ROW EXECUTE FUNCTION class_name_kanonisieren();

-- klassensatz_reservierungen.klasse ist seit Migration 152 Freitext: kein Auslöser, kein FK.
CREATE TRIGGER trg_lmf_termin_klassen_vokabular
BEFORE INSERT OR UPDATE OF klasse ON lmf_termin_klassen
FOR EACH ROW EXECUTE FUNCTION klasse_kanonisieren();

CREATE TRIGGER trg_lmf_plan_ausgelassen_vokabular
BEFORE INSERT OR UPDATE OF klasse ON lmf_plan_ausgelassen
FOR EACH ROW EXECUTE FUNCTION klasse_kanonisieren();

-- Anzeigeform (Migration 087): Jahrgang zweistellig, Rest groß — „09G4", „10G1".
-- Nur für klassenartige Namen; 'lehrer', 'ABG', Kursnamen bleiben.
CREATE FUNCTION klassen_anzeigeform(text) RETURNS text
LANGUAGE sql IMMUTABLE AS $$
    -- Innere Leerzeichen („5 f 1") fallen wie in klassen_normkey weg.
    SELECT CASE
        WHEN replace(btrim($1), ' ', '') ~ '^[0-9]{1,2}[A-Za-z]+[0-9]*$'
            THEN lpad(substring(replace(btrim($1), ' ', '') from '^[0-9]+'), 2, '0')
                 || upper(substring(replace(btrim($1), ' ', '') from '^[0-9]+(.*)$'))
        ELSE btrim($1)
    END
$$;

CREATE FUNCTION klassen_anzeigeform_trigger() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    NEW.name := klassen_anzeigeform(NEW.name);
    RETURN NEW;
END $$;

CREATE TRIGGER trg_klassen_anzeigeform
BEFORE INSERT OR UPDATE OF name ON klassen
FOR EACH ROW EXECUTE FUNCTION klassen_anzeigeform_trigger();

ALTER TABLE leser
    ADD CONSTRAINT fk_schueler_klasse_vokabular
    FOREIGN KEY (klasse) REFERENCES klassen (name)
    ON UPDATE CASCADE ON DELETE RESTRICT;

ALTER TABLE klassen_lehrer_mapping
    ADD CONSTRAINT fk_klm_klasse_vokabular
    FOREIGN KEY (klasse) REFERENCES klassen (name)
    ON UPDATE CASCADE ON DELETE RESTRICT;

ALTER TABLE class_books
    ADD CONSTRAINT fk_class_books_klasse_vokabular
    FOREIGN KEY (class_name) REFERENCES klassen (name)
    ON UPDATE CASCADE ON DELETE RESTRICT;

ALTER TABLE lmf_termin_klassen
    ADD CONSTRAINT fk_lmf_termin_klassen_vokabular
    FOREIGN KEY (klasse) REFERENCES klassen (name)
    ON UPDATE CASCADE ON DELETE RESTRICT;

ALTER TABLE lmf_plan_ausgelassen
    ADD CONSTRAINT fk_lmf_plan_ausgelassen_vokabular
    FOREIGN KEY (klasse) REFERENCES klassen (name)
    ON UPDATE CASCADE ON DELETE RESTRICT;

CREATE INDEX idx_klassensatz_klasse ON klassensatz_reservierungen (klasse);

-- -------------------------------------------------------------
-- 4. MARK MIGRATIONS AS APPLIED
-- -------------------------------------------------------------
CREATE TABLE IF NOT EXISTS schema_migrations (
    version     VARCHAR(255) PRIMARY KEY,
    applied_at  TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- WICHTIG: Diese Liste MUSS exakt allen Dateien in migrations/*.sql entsprechen.
-- schema.sql baut bei einer Neuinstallation bereits das vollständige, aktuelle Schema auf.
-- Damit der Migrations-Runner (internal/db/migrationen.go) beim Start NICHT versucht, dieselben
-- Migrationen erneut anzuwenden (→ "column already exists"-Fehler → os.Exit(1)), werden
-- hier ALLE Migrationsversionen als bereits angewendet markiert. Fehlt hier eine Datei,
-- läuft sie beim Start gegen das fertige Schema und bricht den Serverstart ab.
INSERT INTO schema_migrations (version) VALUES
('001_initial_baseline.sql'),
('002_dsgvo_audit_hardening.sql'),
('003_audit_log_append_only.sql'),
('003_dsgvo_lusd_datensparsamkeit.sql'),
('004_aussonderung.sql'),
('005_add_etikett_gedruckt.sql'),
('006_create_geraete.sql'),
('007_audit_log_missing_columns.sql'),
('008_jahrgaenge.sql'),
('008_schueler_fotos_bytea.sql'),
('009_erweiterte_verwaltung.sql'),
('010_jwt_blacklist.sql'),
('011_performance_indexes.sql'),
('012_remove_passwords.sql'),
('013_view_buecher_bestand.sql'),
('014_barcode_sequence.sql'),
('015_antolin.sql'),
('016_fix_ghost_vormerkungen.sql'),
('017_ferien_schliesszeiten.sql'),
('018_vormerkungen_status.sql'),
('019_performance_indexe.sql'),
('020_audit_logs_admin.sql'),
('021_signatures_mdm.sql'),
('021_soft_delete_schueler.sql'),
('022_dsgvo_anonymize_schueler.sql'),
('022_vormerkungen_ablauf.sql'),
('023_seed_mail_vorlagen.sql'),
('024_inventur_status.sql'),
('025_hybrid_blocks.sql'),
('026_cover_status.sql'),
('027_mail_settings.sql'),
('028_idempotency_keys.sql'),
('029_nutzungsdauer_jahre.sql'),
('030_ziel_jahrgang.sql'),
('031_inventur_geprueft_am.sql'),
('032_reconcile_titel_columns.sql'),
('033_unique_active_loan.sql'),
('034_drop_antolin.sql'),
('035_lusd_id_partial_unique.sql'),
('036_schule_einstellungen.sql'),
('037_bestellungen_verlauf.sql'),
('038_signatur_konsolidierung.sql'),
('039_wertebereich_constraints.sql'),
('040_status_constraints.sql'),
('041_cover_status_constraint.sql'),
('042_rolle_helfer.sql'),
('043_aussonderung_grund.sql'),
('044_drop_benutzer_rollen.sql'),
('045_inventur_sessions.sql'),
('046_mahnstufe_spalten.sql'),
('047_block_reason_pflicht.sql'),
('048_schueler_gebdatum_dup.sql'),
('049_schueler_barcode_partial_unique.sql'),
('050_search_vector_isbn_beschreibung.sql'),
('051_manual_block_reason_pflicht.sql'),
('052_seed_bestellung_haendler.sql'),
('053_inventur_scope_filter.sql'),
('054_schueler_namenssuche_unaccent.sql'),
('055_helfer_katalogzugriff.sql'),
('056_lieferant_liefert_mit_barcode.sql'),
('057_audit_log_timestamp_index.sql'),
('058_lieferant_ist_standard.sql'),
('059_inventur_verluste.sql'),
('060_signatur_scope_text.sql'),
('061_inventur_verluste_gefunden.sql'),
('062_lieferant_bestellbestaetigung.sql'),
('063_bestellbestaetigung_link.sql'),
('064_bestellungen_datum_index.sql'),
('065_lieferant_ein_bestelllink.sql'),
('066_lieferant_hauptlieferant.sql'),
('067_bestellbestaetigung_etikettenformat.sql'),
('068_barcode_seq_ueber_bestand.sql'),
('069_rolle_lehrer_zu_kollegium.sql'),
('070_kollegium_nur_portal.sql'),
('071_bestellstatus_spalte.sql'),
('072_schein_schueler_zu_benutzer.sql'),
('073_stock_spalte_entfernt.sql'),
('074_zwillinge_aus_der_lusd.sql'),
('075_lehrer_anliegen.sql'),
('076_klassensatz_idempotenz.sql'),
('077_bestellung_idempotenz.sql'),
('078_fach_fk_systematik.sql'),
('079_klassen_vokabular.sql'),
('080_schueler_anonymized_at_nachziehen.sql'),
('081_vormerkungen_benachrichtigt_am_entfernen.sql'),
('082_index_und_unique_paritaet.sql'),
('083_audit_log_append_only_aufloesen.sql'),
('084_schueler_lusd_bestaetigt_am.sql'),
('085_paritaet_indizes_fk_name_passwort_hash.sql'),
('086_benutzer_zugang_beantragt_am.sql'),
('087_klassen_anzeigeform.sql'),
('088_klassensatz_erledigt_notiz.sql'),
('089_klassensatz_erledigt_am.sql'),
('090_ziel_jahrgang_notnull_constraint_name.sql'),
('091_audit_logs_schueler_schluessel.sql'),
('092_tote_vorlage_bestellung_eingetroffen.sql'),
('093_lernmittel_feld.sql'),
('094_schueler_umbenennung_karenz.sql'),
('095_abgaenger_sperre_ein_praefix.sql'),
('096_lmf_termine.sql'),
('097_lmf_plaene.sql'),
('098_lmf_termine_gehoeren_zum_plan.sql'),
('099_lmf_plan_feste_plaetze_und_freie_tage.sql'),
('100_lmf_plan_veroeffentlichung.sql'),
('101_lmf_plan_ende_als_anker.sql'),
('102_ferien_schliesszeiten_ausgebaut.sql'),
('103_inventur_erfasst_einfrieren.sql'),
('104_sys_barcode_seq_deklariert.sql'),
('105_sys_barcode_seq_abgeschafft.sql'),
('106_boot_schema_in_migration.sql'),
('107_seed_lieferanten_abgeschafft.sql'),
('108_namensindex_in_normalform.sql'),
('109_bestellung_mittel.sql'),
('110_schadensersatz_bescheide.sql'),
('111_bestellstatus_nur_im_zulauf.sql'),
('112_abholfach_folgt_dem_exemplar.sql'),
('113_benutzer_email_eindeutig_in_normalform.sql'),
('114_jahrgang_null_null_repariert.sql'),
('115_lmf_plan_zusicherungen.sql'),
('116_bewegungsstempel.sql'),
('117_nachbuch_meldungen.sql'),
('118_ausweis_eindeutig_ueber_personen.sql'),
('119_benutzer_personenart.sql'),
('120_kollegium_hat_personenart.sql'),
('121_rolle_leitung.sql'),
('122_rechte_leitung.sql'),
('123_lesertabelle.sql'),
('124_leser_tabelle_schueler_sicht.sql'),
('125_ein_ausweis_ein_leser.sql'),
('126_auflage_am_titel.sql'),
('127_listenpreis_und_zustandsabwertung.sql'),
('128_abgangsdatum_am_exemplar.sql'),
('129_zugangsdatum_am_exemplar.sql'),
('130_zugang_am_in_schulzeit.sql'),
('131_nummer_ist_buch_oder_ausweis.sql'),
('132_bewegungsstempel_bei_zustandswechsel.sql'),
('133_isbn_normalform.sql'),
('134_mehrjahresband.sql'),
('136_ausweisnummer_beim_konto.sql'),
('137_letzter_vorgang_am_leser.sql'),
('138_schlagworte.sql'),
('139_zugangsdatum_schulzeit.sql'),
('140_isbn_altbestand_normalform.sql'),
('141_bescheid_absender_snapshot.sql'),
('142_bescheid_briefdatum_schulzeit.sql'),
('143_schlagworte_pflege.sql'),
('144_schlagworte_verweis_sperre.sql'),
('145_geleerte_ausweisnummer_zieht_neue.sql'),
('146_ausweisnummer_kommt_nie_wieder.sql'),
('147_protokoll_verwaiste_leser.sql'),
('148_auflagen_eines_buchs.sql'),
('149_inventur_verworfen.sql'),
('150_eigentum_am_exemplar.sql'),
('151_eigentum_quelle.sql'),
('152_klassensatz_reservierung_freitext.sql'),
('153_sonderkonten_als_art.sql'),
('154_titeltext_nfc.sql'),
('155_sitzungen.sql'),
('156_titel_ohne_beschreibung.sql'),
('157_isbn_eine_laenge.sql'),
('158_exemplar_standort.sql'),
('159_standort_am_titel_entfaellt.sql'),
('160_titeltext_normalform.sql'),
('161_bestellung_mail_gescheitert.sql'),
('162_jahrgang_unbekannt.sql'),
('163_klasse_entfaellt.sql'),
('164_elternbrief_vermerk_und_subjects_entfallen.sql'),
('165_deutsche_sortierung.sql'),
('166_lmf_barcode.sql'),
('167_lmf_kurze_nummer.sql'),
('168_barcode_keine_lmf_nummer.sql'),
('169_passwort_geprueft_am.sql'),
('170_ausweisnummer_nicht_am_buch.sql'),
('171_geloeschte_exemplare.sql'),
('172_anmeldeverfahren_je_konto.sql'),
('173_bestellschwellen_entfallen.sql'),
('174_lmf_stichtag_entfaellt.sql'),
('175_absender_fuer_mein_portal.sql'),
('176_webmail_fuer_adressabgleich.sql'),
('177_zweiter_absender_je_mailart.sql'),
('178_haendlermail_ohne_klammern.sql'),
('179_sperrgrund_und_notiz_ohne_klammern.sql'),
('180_sperrgrund_der_ehemaligen.sql'),
('181_anschrift_nur_schueler.sql'),
('182_topf_spende.sql'),
('183_namenssuche_ohne_trenner.sql'),
('184_namenssuche_apostroph_und_festes_leerzeichen.sql'),
('185_geloeschte_exemplare_preis.sql'),
('186_titelsuche_suchtext.sql'),
('187_mahnbrief_an_volljaehrige.sql'),
('188_telefon_und_bemerkung_am_leser.sql'),
('189_alles_aus_altsoftware.sql'),
('190_signatur_namen.sql'),
('191_inventur_signatur_genau.sql'),
('192_nachbuch_meldungen_ohne_person.sql'),
('193_warenkorb.sql'),
('194_ehemalige_aus_altsoftware.sql'),
('195_kein_cover_einmal_neu_fragen.sql'),
('196_ehemalige_aus_altsoftware_im_papierkorb.sql'),
('197_leser_nicht_doppelt.sql'),
('198_verluste_zurueck_im_fehlbestand.sql'),
('199_mitarbeiter_ohne_portal.sql'),
('200_zustaendig_je_konto.sql'),
('201_frist_bis_tagesende.sql'),
('202_inventur_bezeichnung_ohne_grenze.sql'),
('203_letzte_ausleihe_geloeschter.sql'),
('204_signatur_je_exemplar.sql'),
('205_gesuchte_buecher.sql'),
('206_warenkorb_ohne_etiketten.sql'),
('207_etikettenboegen.sql'),
('208_fach_etikettfarbe.sql'),
('209_fach_etikettfarbe_entfaellt.sql'),
('210_titel_angaben_abgleich.sql'),
('211_namen_der_altsoftware.sql'),
('212_nachlass_je_topf.sql'),
('213_haendlermail_nachlass_im_betreff.sql'),
('214_eigene_signatur_nachgeholt.sql'),
('215_bestellsumme_je_zeile.sql'),
('216_kollegen_als_ehemalige.sql'),
('217_haendlermail_nennt_die_schule.sql'),
('218_haendlermail_ohne_bogen_im_text.sql'),
('219_name_und_geburtsdatum_nur_unter_schuelern.sql'),
('220_hinweis_am_exemplar.sql'),
('221_reihe_und_sprache_am_titel.sql'),
('222_verlaengerungen_an_der_ausleihe.sql'),
('223_buch_liegt_noch_im_abholfach.sql')
ON CONFLICT DO NOTHING;

-- -------------------------------------------------------------
-- 5. PERFORMANCE INDEXES
-- -------------------------------------------------------------
CREATE INDEX IF NOT EXISTS idx_ausleihen_geraet ON ausleihen (geraet_id) WHERE geraet_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_schadensfaelle_ausleihe ON schadensfaelle (ausleihe_id) WHERE ausleihe_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_vormerkungen_schueler ON vormerkungen(schueler_id) WHERE schueler_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_klassensatz_titel ON klassensatz_reservierungen(titel_id);
CREATE INDEX IF NOT EXISTS idx_class_books_klasse ON class_books(class_name);
CREATE INDEX IF NOT EXISTS idx_schueler_klasse ON leser(klasse);
CREATE INDEX IF NOT EXISTS idx_titel_subject ON buecher_titel (subject) WHERE subject IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_vormerkungen_status ON vormerkungen(status);
-- Aus den Migrationen 011/021 — standen dort, waren aber aus schema.sql verloren
-- gegangen: Frische Installationen liefen ohne diese Indexe (Schema-Paritätstest).
CREATE INDEX IF NOT EXISTS idx_ausleihen_ausgeliehen_am ON ausleihen(ausgeliehen_am);
CREATE INDEX IF NOT EXISTS idx_ausleihen_rueckgabe_am ON ausleihen(rueckgabe_am);
CREATE INDEX IF NOT EXISTS idx_buecher_titel_erstellt_am ON buecher_titel(erstellt_am);
CREATE INDEX IF NOT EXISTS idx_schueler_deleted_at ON leser(deleted_at) WHERE deleted_at IS NULL;

-- -------------------------------------------------------------
-- 6. VIEWS
-- -------------------------------------------------------------
CREATE OR REPLACE VIEW view_buecher_bestand AS
SELECT 
    bt.id AS titel_id,
    bt.titel,
    COUNT(be.id) FILTER (WHERE be.ist_ausgesondert = false) AS gesamtbestand,
    COUNT(be.id) FILTER (WHERE a.id IS NULL AND be.ist_ausgesondert = false) AS verfuegbar
FROM buecher_titel bt
LEFT JOIN buecher_exemplare be ON bt.id = be.titel_id
LEFT JOIN ausleihen a ON be.id = a.exemplar_id AND a.rueckgabe_am IS NULL
GROUP BY bt.id, bt.titel;

-- barcode_seq ist die EINZIGE Quelle für Exemplarnummern (Präfix "B-") — Bestellwesen,
-- Handvergabe in der Exemplarkarte und Import aus der bisherigen Bibliothekssoftware ziehen alle hier (siehe
-- internal/repository/barcode_vergabe.go, Migration 068). Sie zählt streng aufwärts und sieht
-- den Bestand nie an: Die Nummer eines gelöschten Exemplars wird deshalb NICHT wieder
-- frei. Das ist Absicht — die Nummer klebt physisch am Buch.
-- Ziffernlänge begrenzt und bigint statt integer — identisch zu Migration 068 und
-- internal/repository/barcode_vergabe.go. Zwei abweichende Vorstellungen davon, was eine gültige
-- B-Nummer ist, waren genau der Ursprung dieses Fehlers.
CREATE SEQUENCE IF NOT EXISTS barcode_seq START 10000;
SELECT setval('barcode_seq', (
    SELECT COALESCE(MAX(CAST(SUBSTRING(barcode_id FROM '^B-([0-9]{1,15})$') AS BIGINT)), 10000)
    FROM buecher_exemplare
    WHERE barcode_id ~ '^B-[0-9]{1,15}$'
));

-- Es gibt keinen zweiten Nummernkreis: Bestandskorrektur (Buchmaske) und
-- Excel-Sammelimport ziehen aus barcode_seq; die eigene Sequenz der „SYS-…"-Nummern schafft
-- Migration 105 ab. Vorhandene SYS-Exemplare behalten ihre Nummer — sie kann physisch am
-- Buch kleben; die Exemplarkarte zeigt sie als Platzhalter („Barcode scannen"). Gate gegen
-- DDL im Schreibpfad: kein_ddl_im_schreibpfad_test.go.

CREATE TABLE IF NOT EXISTS idempotency_keys (
    idempotency_key UUID PRIMARY KEY,
    response_data JSONB NOT NULL,
    status_code INTEGER NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_idempotency_keys_created_at ON idempotency_keys(created_at);

-- ─────────────────────────────────────────────────────────────────────────
-- Drift-Abgleich: DDL aus Migrationen, die oben als angewendet markiert sind (008, 021,
-- 022, 027). Frische Datenbanken bekämen diese Objekte sonst nie — die Migrationen laufen
-- wegen des schema_migrations-Seeds nicht mehr.

-- Migration 162: NULL in beiden Spalten heißt „unbekannt"; eine Vorgabe gibt es nicht. Beide
-- gesetzt oder keine, 1 bis 13, „von" nicht über „bis".
ALTER TABLE buecher_titel
    ADD COLUMN IF NOT EXISTS jahrgang_von INTEGER,
    ADD COLUMN IF NOT EXISTS jahrgang_bis INTEGER;
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_jahrgang_spanne') THEN
        ALTER TABLE buecher_titel ADD CONSTRAINT chk_jahrgang_spanne
            CHECK ((jahrgang_von IS NULL AND jahrgang_bis IS NULL)
                   OR (jahrgang_von IS NOT NULL AND jahrgang_bis IS NOT NULL
                       AND jahrgang_von BETWEEN 1 AND 13 AND jahrgang_bis BETWEEN 1 AND 13
                       AND jahrgang_von <= jahrgang_bis));
    END IF;
END $$;
COMMENT ON COLUMN buecher_titel.jahrgang_von IS
    'Erster Jahrgang, für den der Titel gilt; NULL zusammen mit jahrgang_bis = unbekannt (Migration 162).';
COMMENT ON COLUMN buecher_titel.jahrgang_bis IS
    'Letzter Jahrgang, für den der Titel gilt; NULL zusammen mit jahrgang_von = unbekannt (Migration 162).';

-- Migration 134: Ein Mehrjahresband ist ein Schalter am Werk; die Jahreszahl, bis zu der
-- das Buch beim Kind bleibt, ist jahrgang_bis. Nur an einem Lernmittel und nur mit einer
-- Spanne über mehr als einen Jahrgang. Die frühere Spalte ziel_jahrgang (Migration 030)
-- fällt damit weg; sie trug keinen Wert.
ALTER TABLE buecher_titel
    ADD COLUMN IF NOT EXISTS mehrjahresband BOOLEAN NOT NULL DEFAULT false;
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_mehrjahresband_spanne') THEN
        ALTER TABLE buecher_titel ADD CONSTRAINT chk_mehrjahresband_spanne
            CHECK (NOT mehrjahresband
                   OR (ist_lernmittel AND coalesce(jahrgang_bis, 0) > coalesce(jahrgang_von, 0)));
    END IF;
END $$;

-- Inventur als Sessions (siehe Migration 045). Jede Inventur hat eigenen Scope und
-- session-gebundenen Fortschritt; damit ist Parallelbetrieb ohne gegenseitiges
-- Überschreiben möglich.
--
-- Der Signatur-Scope ist Text, kein Fremdschlüssel (Migration 060): eine Regaladresse, die es
-- gibt (scope_genau), sonst der Anfang aller, die er erfasst. Die frühere Tabelle `signatures` samt
-- buecher_titel.signature_id ist entfallen — sie wurde nie gepflegt und ließ die
-- Signatur-Inventur ins Leere laufen.
CREATE TABLE IF NOT EXISTS inventur_sessions (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    scope_type        VARCHAR(20) NOT NULL,
    scope_signatur    TEXT,                             -- 'signature'-Scope: Regaladresse oder Anfang davon
    -- Nur die Bücher dieser Regaladresse, nicht die der längeren (Migration 191); beim Start bestimmt.
    scope_genau       BOOLEAN NOT NULL DEFAULT false,
    scope_subject     TEXT,                             -- 'filter'-Scope: Fach (buecher_titel.subject)
    scope_grade       SMALLINT,                         -- 'filter'-Scope: Klasse (jahrgang_von..bis enthält)
    scope_label       TEXT NOT NULL DEFAULT '',
    gestartet_von     UUID REFERENCES benutzer(id) ON DELETE SET NULL,
    gestartet_am      TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT now(),
    abgeschlossen_am  TIMESTAMP WITH TIME ZONE,
    verloren_gemeldet INT,
    -- Beim Abschluss festgeschrieben (Migration 103): inventur_erfassungen fällt per
    -- ON DELETE CASCADE mit dem Exemplar, eine live gezählte Zahl senkte damit
    -- rückwirkend das Ergebnis eines abgeschlossenen Durchgangs. NULL = noch offen.
    erfasst_gemeldet  INT,
    -- Mit „Verwerfen" beendet, ohne Verlustbuchung (Migration 149). abgeschlossen_am ist
    -- das Ende jeder Inventur, diese Spalte sagt, wie sie endete.
    verworfen         BOOLEAN NOT NULL DEFAULT false,
    CONSTRAINT chk_inv_session_scope
        CHECK (scope_type IN ('global', 'signature', 'filter')
               AND (scope_type <> 'signature' OR COALESCE(btrim(scope_signatur), '') <> '')
               AND (scope_type <> 'filter' OR scope_subject IS NOT NULL OR scope_grade IS NOT NULL)),
    CONSTRAINT chk_inv_session_verworfen_beendet
        CHECK (NOT verworfen OR abgeschlossen_am IS NOT NULL)
);

-- Abschrift der bei einem Inventur-Abschluss als Verlust gebuchten Exemplare.
-- Grundlage des Fehlbestandsberichts (Migration 059). Die Textspalten sind Abschrift,
-- damit der Bericht auch nach einer Bereinigung lesbar bleibt.
CREATE TABLE inventur_verluste (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id UUID NOT NULL REFERENCES inventur_sessions(id) ON DELETE CASCADE,
    exemplar_id UUID REFERENCES buecher_exemplare(id) ON DELETE SET NULL,
    barcode_id TEXT NOT NULL,
    titel TEXT NOT NULL,
    autor TEXT NOT NULL DEFAULT '',
    signatur TEXT NOT NULL DEFAULT '',
    gebucht_am TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    -- Migration 061: wann ein gebuchter Verlust beim Nachsuchen doch gefunden wurde.
    gefunden_am TIMESTAMP WITH TIME ZONE
);
CREATE INDEX idx_inventur_verluste_session ON inventur_verluste (session_id);
CREATE UNIQUE INDEX idx_inventur_verluste_einmalig ON inventur_verluste (session_id, exemplar_id) WHERE exemplar_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS inventur_erfassungen (
    session_id  UUID NOT NULL REFERENCES inventur_sessions(id) ON DELETE CASCADE,
    exemplar_id UUID NOT NULL REFERENCES buecher_exemplare(id) ON DELETE CASCADE,
    erfasst_am  TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT now(),
    PRIMARY KEY (session_id, exemplar_id)
);

-- Nur eine offene Session je Scope (global bzw. je Signatur).
CREATE UNIQUE INDEX IF NOT EXISTS idx_inv_session_offen_global
    ON inventur_sessions ((true)) WHERE abgeschlossen_am IS NULL AND scope_type = 'global';
CREATE UNIQUE INDEX IF NOT EXISTS idx_inv_session_offen_signature
    ON inventur_sessions (btrim(scope_signatur)) WHERE abgeschlossen_am IS NULL AND scope_type = 'signature';
CREATE UNIQUE INDEX IF NOT EXISTS idx_inv_session_offen_filter
    ON inventur_sessions (coalesce(scope_subject, ''), coalesce(scope_grade, -1))
    WHERE abgeschlossen_am IS NULL AND scope_type = 'filter';
CREATE INDEX IF NOT EXISTS idx_inv_erfassung_exemplar
    ON inventur_erfassungen (exemplar_id);

ALTER TABLE vormerkungen
    ADD COLUMN IF NOT EXISTS bereitgestellt_bis TIMESTAMP WITH TIME ZONE;

-- Nachbuch-Meldungen (Migration 117): jede Abweichung vom Offline-Scan beim Nachbuchen —
-- umgebucht, nur reaktiviert, nicht gebucht, veraltet — mit Barcode, Grund und Beteiligten,
-- bis jemand aus der Bibliothek sie quittiert. Personenspalten wandern beim Zusammenführen,
-- werden getilgt (SpurTilgungen) und stehen in der Art.-15-Auskunft. Quittierte fallen nach
-- der Lesehistorie-Frist, höchstens nach 30 Tagen (PredikatNachbuchMeldungen).
CREATE TABLE nachbuch_meldungen (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	idempotency_key UUID NOT NULL,
	exemplar_id UUID REFERENCES buecher_exemplare(id) ON DELETE SET NULL,
	barcode TEXT NOT NULL,
	ergebnis TEXT NOT NULL,
	grund TEXT,
	ausleiher_schueler_id UUID REFERENCES leser(id) ON DELETE SET NULL,
	vorbesitzer_schueler_id UUID REFERENCES leser(id) ON DELETE SET NULL,
	ausweis_text TEXT,
	gescannt_am TIMESTAMP WITH TIME ZONE NOT NULL,
	erstellt_am TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
	quittiert_von UUID REFERENCES benutzer(id) ON DELETE SET NULL,
	quittiert_am TIMESTAMP WITH TIME ZONE,
	CONSTRAINT uniq_nachbuch_meldungen_schluessel UNIQUE (idempotency_key),
	CONSTRAINT chk_nachbuch_ergebnis CHECK (ergebnis IN (
		'ausgeliehen', 'umgebucht', 'bereits_ausgeliehen', 'zurueckgegeben',
		'nur_reaktiviert', 'nicht_gebucht', 'veraltet'))
);
CREATE INDEX idx_nachbuch_meldungen_offen ON nachbuch_meldungen (erstellt_am) WHERE quittiert_am IS NULL;
CREATE INDEX idx_nachbuch_meldungen_ausleiher ON nachbuch_meldungen (ausleiher_schueler_id) WHERE ausleiher_schueler_id IS NOT NULL;
CREATE INDEX idx_nachbuch_meldungen_vorbesitzer ON nachbuch_meldungen (vorbesitzer_schueler_id) WHERE vorbesitzer_schueler_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS mail_settings_config (
    id SERIAL PRIMARY KEY,
    smtp_host VARCHAR(255) NOT NULL DEFAULT 'localhost',
    smtp_port VARCHAR(50) NOT NULL DEFAULT '1025',
    smtp_user VARCHAR(255) NOT NULL DEFAULT '',
    smtp_password_encrypted BYTEA,
    sender_email VARCHAR(255) NOT NULL DEFAULT 'noreply@bibliothek-schule.de',
    -- Migration 175: zweiter Absender neben dem Postausgang; leer gilt der Postausgang darüber.
    portal_absender_email VARCHAR(255) NOT NULL DEFAULT '',
    portal_smtp_benutzer VARCHAR(255) NOT NULL DEFAULT '',
    portal_smtp_passwort_verschluesselt BYTEA,
    -- Migration 177: die Arten von Mails, die über den zweiten Absender gehen (mailservice.Mailart).
    portal_absender_fuer TEXT[] NOT NULL DEFAULT '{portal}',
    -- Migration 176: Zugang zum Webmail für den Adressabgleich; leer gibt es keinen Abgleich.
    webmail_adresse VARCHAR(255) NOT NULL DEFAULT '',
    webmail_benutzer VARCHAR(255) NOT NULL DEFAULT '',
    webmail_passwort_verschluesselt BYTEA,
    CONSTRAINT mail_settings_config_single_row_chk CHECK (id = 1),
    CONSTRAINT mail_settings_config_absender_fuer_chk
        CHECK (portal_absender_fuer <@ ARRAY['portal', 'mahnliste', 'abgaenger', 'bestellung']::TEXT[])
);
INSERT INTO mail_settings_config (id) VALUES (1) ON CONFLICT DO NOTHING;

-- Non-Negativitäts-/Positivitäts-Constraints für Zählwerte & Geld (siehe
-- Migration 039). Hier für Neuinstallationen; idempotent per DO-Guard.
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_einkaufspreis_nonneg') THEN
        ALTER TABLE buecher_exemplare ADD CONSTRAINT chk_einkaufspreis_nonneg CHECK (einkaufspreis >= 0);
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_pos_menge_positiv') THEN
        ALTER TABLE bestellungen_positionen ADD CONSTRAINT chk_pos_menge_positiv CHECK (menge >= 1);
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_pos_einzelpreis_nonneg') THEN
        ALTER TABLE bestellungen_positionen ADD CONSTRAINT chk_pos_einzelpreis_nonneg CHECK (einzelpreis >= 0);
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_verlauf_gesamtbetrag_nonneg') THEN
        ALTER TABLE bestellungen_verlauf ADD CONSTRAINT chk_verlauf_gesamtbetrag_nonneg CHECK (gesamtbetrag >= 0);
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_verlauf_anzahl_nonneg') THEN
        ALTER TABLE bestellungen_verlauf ADD CONSTRAINT chk_verlauf_anzahl_nonneg CHECK (anzahl_exemplare >= 0);
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_ksr_anzahl_positiv') THEN
        ALTER TABLE klassensatz_reservierungen ADD CONSTRAINT chk_ksr_anzahl_positiv CHECK (anzahl >= 1);
    END IF;
END $$;

-- Wertemengen-Constraints für Status-Felder (siehe Migration 040). Hier für
-- Neuinstallationen; idempotent per DO-Guard.
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_vormerkung_status') THEN
        ALTER TABLE vormerkungen ADD CONSTRAINT chk_vormerkung_status
            CHECK (status IN ('wartend', 'abholbereit'));
    END IF;
    -- chk_inventur_status (Migration 040) entfiel mit Migration 045: die Spalte
    -- inventur_status existiert nicht mehr, der Zustand lebt in inventur_erfassungen.
    -- chk_grade_level_bereich (Migration 040) entfiel mit Migration 163: Die Spalte
    -- grade_level existiert nicht mehr, der Jahrgang steht in jahrgang_von und jahrgang_bis.
    -- cover_status-Wertemenge (siehe Migration 041).
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_cover_status') THEN
        ALTER TABLE buecher_titel ADD CONSTRAINT chk_cover_status
            CHECK (cover_status IS NULL OR cover_status IN ('PENDING', 'FOUND', 'FAILED', 'NOT_FOUND'));
    END IF;
    -- Aussonderungs-Grund: im Umlauf = kein Grund, ausgesondert = genau ein
    -- gültiger Grund (siehe Migration 043).
    -- "IS NOT NULL" ist nicht redundant: sonst ergäbe der zweite Zweig bei
    -- grund = NULL den Wert NULL, und ein CHECK schlägt nur bei FALSE an.
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_aussonderung_grund') THEN
        ALTER TABLE buecher_exemplare ADD CONSTRAINT chk_aussonderung_grund
            CHECK (
                (ist_ausgesondert = false AND aussonderung_grund IS NULL)
             OR (ist_ausgesondert = true  AND aussonderung_grund IS NOT NULL
                 AND aussonderung_grund IN
                    ('VERLUST', 'BESCHAEDIGUNG', 'AUSSORTIERT', 'BESTANDSKORREKTUR'))
            );
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_exemplare_aussonderung_grund
    ON buecher_exemplare (aussonderung_grund) WHERE aussonderung_grund IS NOT NULL;

-- Migration 171: Was Zugangs- und Abgangsbuch von einem gelöschten Exemplar behalten
-- (repository.loescheExemplareMitBuchzeile). Kein Fremdschlüssel, keine Personendaten.
CREATE TABLE IF NOT EXISTS geloeschte_exemplare (
    -- Die Kennung des gelöschten Exemplars. Über sie erkennt das Abgangsbuch, welche Spur im
    -- Protokoll schon eine Zeile hat.
    exemplar_id UUID PRIMARY KEY,
    barcode     TEXT NOT NULL,
    titel       TEXT NOT NULL,
    signatur    TEXT NOT NULL DEFAULT '',
    -- Nur Exemplare, die im Bestand waren: Ein bestelltes, nie eingetroffenes steht in keinem
    -- der beiden Bücher (repository.sqlWarImBestand). Leer nur an einem ausgesonderten Buch aus
    -- der Altsoftware, die den Zugang nicht kannte (Migration 189).
    zugang_am   DATE,
    lieferant   TEXT NOT NULL DEFAULT '',
    -- Die beiden Topf-Regeln der Bücher: belegt (Zugangsbuch, exemplarTopfBelegtSQL) und mit
    -- der Vorgabe des Titels (Abgangsbuch, ExemplarTopfSQL).
    topf_belegt TEXT
        CONSTRAINT chk_geloeschte_exemplare_topf_belegt CHECK (topf_belegt IN ('land', 'schultraeger', 'spende')),
    topf        TEXT NOT NULL
        CONSTRAINT chk_geloeschte_exemplare_topf CHECK (topf IN ('land', 'schultraeger', 'spende')),
    -- War das Exemplar schon ausgesondert, Tag und Grund von damals; sonst der Zeitpunkt des
    -- Löschens und der Grund, den der Mensch gewählt hat. NULL nur bei Altbestand, der ohne
    -- Datum ausgesondert ist (Abgangsbuch: „ohne Zeitpunkt").
    abgang_am   TIMESTAMP WITH TIME ZONE,
    grund       VARCHAR(20) NOT NULL
        CONSTRAINT chk_geloeschte_exemplare_grund
        CHECK (grund IN ('VERLUST', 'BESCHAEDIGUNG', 'AUSSORTIERT', 'BESTANDSKORREKTUR')),
    geloescht_am TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT now(),
    -- Einkaufspreis und Art des Titels für die Statistik (Migration 185): Sie zählt Verluste wie
    -- das Abgangsbuch, auch gelöschte. NULL bei Zeilen von vor der Migration.
    einkaufspreis DECIMAL(10,2),
    ist_lernmittel BOOLEAN
);

CREATE INDEX IF NOT EXISTS idx_geloeschte_exemplare_abgang_am ON geloeschte_exemplare (abgang_am);
CREATE INDEX IF NOT EXISTS idx_geloeschte_exemplare_zugang_am ON geloeschte_exemplare (zugang_am);

-- Migration 189: Tabellen der Altsoftware ohne eigenen Platz im Programm, zeilengetreu als CSV in
-- Teilen. Kein Leser darin; was an einer Person hängt, steht in leser.altdaten.
CREATE TABLE IF NOT EXISTS altdaten (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    -- Name der Tabelle in der Altsoftware.
    tabelle TEXT NOT NULL CONSTRAINT chk_altdaten_tabelle CHECK (btrim(tabelle) <> ''),
    -- Reihenfolge der Teile einer Tabelle, ab 1.
    teil INTEGER NOT NULL CONSTRAINT chk_altdaten_teil CHECK (teil >= 1),
    -- Datenzeilen in diesem Teil, ohne die Kopfzeile.
    zeilen INTEGER NOT NULL CONSTRAINT chk_altdaten_zeilen CHECK (zeilen >= 1),
    -- CSV mit Kopfzeile.
    inhalt TEXT NOT NULL,
    uebernommen_am TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT now(),
    CONSTRAINT uniq_altdaten_teil UNIQUE (tabelle, teil)
);

-- Migration 190: Was eine Regaladresse bedeutet („Kri“ heißt „Krimi“). Welche Signaturen es gibt,
-- sagen die Titel; ein Eintrag ohne Titel ist angelegt, bevor das erste Buch die Signatur trägt.
CREATE TABLE IF NOT EXISTS signatur_namen (
    -- Die Regaladresse, der Teil der Aufschrift vor „ / “.
    signatur TEXT PRIMARY KEY
        CONSTRAINT chk_signatur_namen_signatur
        CHECK (signatur = btrim(signatur) AND signatur <> '' AND position(' / ' IN signatur) = 0),
    name TEXT NOT NULL
        CONSTRAINT chk_signatur_namen_name CHECK (name = btrim(name) AND name <> '')
);

-- Migration 193: Ein Warenkorb für die ganze Bücherei, eine Zeile je Titel (repository/warenkorb.go).
-- Was bestellt wird, verlässt ihn in derselben Transaktion wie die Bestellung.
CREATE TABLE IF NOT EXISTS warenkorb (
    -- Fällt der Titel weg, fällt seine Zeile mit; das Zusammenführen legt sie vorher zusammen.
    titel_id        UUID PRIMARY KEY REFERENCES buecher_titel(id) ON DELETE CASCADE,
    menge           INTEGER NOT NULL
        CONSTRAINT chk_warenkorb_menge CHECK (menge >= 1),
    preis           NUMERIC(10,2) NOT NULL DEFAULT 0
        CONSTRAINT chk_warenkorb_preis CHECK (preis >= 0),
    -- Der DNB-Ladenpreis, mit dem die Zeile kam.
    preis_vorschlag NUMERIC(10,2) NOT NULL DEFAULT 0
        CONSTRAINT chk_warenkorb_preis_vorschlag CHECK (preis_vorschlag >= 0),
    -- Dasselbe Vokabular wie bestellungen_verlauf.mittel.
    mittel          TEXT NOT NULL
        CONSTRAINT chk_warenkorb_mittel CHECK (mittel IN ('land', 'schultraeger', 'spende')),
    angelegt_am     TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- „Nicht doppelt“ (Migration 197): Paare aus „Vielleicht doppelt“, die jemand als zwei Menschen
-- bestätigt hat; eine Zeile je Paar, die kleinere Kennung vorn (internal/lusd/doppelt.go).
CREATE TABLE IF NOT EXISTS leser_nicht_doppelt (
    -- Fällt einer der beiden Leser weg (endgültig gelöscht, in einem anderen aufgegangen), fällt
    -- das Paar mit: Mit wem der andere verwechselt werden kann, entscheidet sich dann neu.
    leser_id         UUID NOT NULL REFERENCES leser(id) ON DELETE CASCADE,
    anderer_leser_id UUID NOT NULL REFERENCES leser(id) ON DELETE CASCADE,
    angelegt_am      TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (leser_id, anderer_leser_id),
    -- Ein Paar hat eine Schreibweise; sonst stünde (a, b) neben (b, a).
    CONSTRAINT chk_leser_nicht_doppelt_reihenfolge CHECK (leser_id < anderer_leser_id)
);

-- Migration 207: Der angefangene Etikettenbogen je Format (repository/etikettenboegen.go): auf welchem
-- Feld der nächste Druck beginnt und mit welcher Schriftgröße die Signatur zuletzt darauf stand.
CREATE TABLE IF NOT EXISTS etikettenboegen (
    -- Die Kennung aus internal/pdf/etikett_formate.go; die Tür prüft sie vor dem Schreiben.
    format_id        TEXT PRIMARY KEY
        CONSTRAINT chk_etikettenboegen_format CHECK (format_id <> ''),
    naechstes_feld   INTEGER NOT NULL
        CONSTRAINT chk_etikettenboegen_feld CHECK (naechstes_feld >= 1),
    -- NULL, solange auf diesem Bogen keine Signatur gedruckt ist.
    signatur_schrift DOUBLE PRECISION
        CONSTRAINT chk_etikettenboegen_schrift CHECK (signatur_schrift BETWEEN 8 AND 48),
    aktualisiert_am  TIMESTAMPTZ NOT NULL DEFAULT now()
);
