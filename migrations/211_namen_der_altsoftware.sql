-- =============================================================================
-- Migration 211: Was die Übernahme speichert, heißt „altsoftware“
-- =============================================================================
-- Die Übernahme aus der bisherigen Bibliothekssoftware (internal/altsoftware) schrieb deren Namen in
-- Schlüssel, Marken und Werte, die das Programm wiedererkennt. Im Code heißen sie jetzt „altsoftware“;
-- hier ziehen die gespeicherten nach:
--   - die Schlüssel <alt>_… und der Wert quelle in erweiterte_eigenschaften von Titeln und Exemplaren,
--   - eigentum_quelle am Exemplar und herkunft am Bestellverlauf, samt ihren CHECKs,
--   - die Herkunftsmarke <alt>:<Nummer> in leser.lusd_id,
--   - die Platzhalter-Adressen <alt>-<Nummer>@<alt>.invalid der Konten,
--   - das Recht import_<alt>, der Schlüssel <alt>_uebernahme_ergebnis der Einstellungen und die
--     Aktionen <ALT>_… im Protokoll.
-- Texte, die Menschen lesen (Sperrgründe, Notizen, Platzhaltertitel), bleiben, wie sie sind; erkannt
-- wird an ihnen nichts. Die Namen der Migrationen 189, 194 und 196 trägt der Start um
-- (db.FuehreMigrationenAus), bevor er die Dateien einspielt.
--
-- Den alten Namen nennt diese Datei nur als md5-Prüfsumme (pg_temp.ist_alter_name); das Repository
-- ist öffentlich. Kein Trigger antwortet auf die Umbenennung: aktualisiert_am (an der Leserzeile die
-- Uhr der Karenz) und zugang_am bleiben, wie sie sind. Idempotent: Ein zweiter Lauf findet nichts.
--
-- Gemessen am 16.12.2026 an einer lokalen Kopie des übernommenen echten Bestands: Danach trägt keine
-- der genannten Stellen den alten Namen; Zeitstempel, Nummern und Rechte sind unverändert.
-- =============================================================================

CREATE FUNCTION pg_temp.ist_alter_name(wort text) RETURNS boolean
    LANGUAGE sql IMMUTABLE AS $$ SELECT md5(lower(wort)) = 'c3fa3fb537be4130d59a3f260544851b' $$;

-- Vorsilbe vor dem ersten Trenner: <alt>_id, <alt>:4711, <alt>-4711@…
CREATE FUNCTION pg_temp.hat_alte_vorsilbe(wert text, trenner text) RETURNS boolean
    LANGUAGE sql IMMUTABLE AS $$
        SELECT strpos(wert, trenner) > 0 AND pg_temp.ist_alter_name(split_part(wert, trenner, 1)) $$;

CREATE FUNCTION pg_temp.neue_vorsilbe(wert text, trenner text) RETURNS text
    LANGUAGE sql IMMUTABLE AS $$ SELECT 'altsoftware' || substr(wert, strpos(wert, trenner)) $$;

CREATE FUNCTION pg_temp.eigenschaft_betroffen(e jsonb) RETURNS boolean
    LANGUAGE sql IMMUTABLE AS $$
        SELECT CASE WHEN jsonb_typeof(e) = 'object' THEN EXISTS (
            SELECT 1 FROM jsonb_each(e) AS j(k, v)
             WHERE pg_temp.hat_alte_vorsilbe(k, '_')
                OR (k = 'quelle' AND jsonb_typeof(v) = 'string' AND pg_temp.ist_alter_name(v #>> '{}')))
        ELSE false END $$;

CREATE FUNCTION pg_temp.eigenschaften_umbenannt(e jsonb) RETURNS jsonb
    LANGUAGE sql IMMUTABLE AS $$
        SELECT jsonb_object_agg(
                   CASE WHEN pg_temp.hat_alte_vorsilbe(k, '_') THEN pg_temp.neue_vorsilbe(k, '_') ELSE k END,
                   CASE WHEN k = 'quelle' AND jsonb_typeof(v) = 'string' AND pg_temp.ist_alter_name(v #>> '{}')
                        THEN to_jsonb('altsoftware'::text) ELSE v END)
          FROM jsonb_each(e) AS j(k, v) $$;

ALTER TABLE buecher_titel DISABLE TRIGGER trg_buecher_titel_aktualisiert_am;
UPDATE buecher_titel
   SET erweiterte_eigenschaften = pg_temp.eigenschaften_umbenannt(erweiterte_eigenschaften)
 WHERE pg_temp.eigenschaft_betroffen(erweiterte_eigenschaften);
ALTER TABLE buecher_titel ENABLE TRIGGER trg_buecher_titel_aktualisiert_am;

ALTER TABLE buecher_exemplare DISABLE TRIGGER trg_buecher_exemplare_aktualisiert_am;
ALTER TABLE buecher_exemplare DISABLE TRIGGER trg_exemplar_zugangsdatum;
ALTER TABLE buecher_exemplare DROP CONSTRAINT IF EXISTS chk_exemplar_eigentum_quelle;
UPDATE buecher_exemplare
   SET erweiterte_eigenschaften = CASE WHEN pg_temp.eigenschaft_betroffen(erweiterte_eigenschaften)
                                       THEN pg_temp.eigenschaften_umbenannt(erweiterte_eigenschaften)
                                       ELSE erweiterte_eigenschaften END,
       eigentum_quelle = CASE WHEN pg_temp.ist_alter_name(eigentum_quelle) THEN 'altsoftware'
                              ELSE eigentum_quelle END
 WHERE pg_temp.eigenschaft_betroffen(erweiterte_eigenschaften)
    OR pg_temp.ist_alter_name(eigentum_quelle);
ALTER TABLE buecher_exemplare ADD CONSTRAINT chk_exemplar_eigentum_quelle
    CHECK (eigentum_quelle IS NULL OR eigentum_quelle IN ('altsoftware', 'hand'));
ALTER TABLE buecher_exemplare ENABLE TRIGGER trg_exemplar_zugangsdatum;
ALTER TABLE buecher_exemplare ENABLE TRIGGER trg_buecher_exemplare_aktualisiert_am;

ALTER TABLE bestellungen_verlauf DROP CONSTRAINT IF EXISTS bestellungen_verlauf_herkunft_check;
UPDATE bestellungen_verlauf SET herkunft = 'altsoftware' WHERE pg_temp.ist_alter_name(herkunft);
ALTER TABLE bestellungen_verlauf ADD CONSTRAINT bestellungen_verlauf_herkunft_check
    CHECK (herkunft IS NULL OR herkunft = 'altsoftware');

ALTER TABLE leser DISABLE TRIGGER trg_schueler_aktualisiert_am;
UPDATE leser SET lusd_id = pg_temp.neue_vorsilbe(lusd_id, ':')
 WHERE pg_temp.hat_alte_vorsilbe(lusd_id, ':');
ALTER TABLE leser ENABLE TRIGGER trg_schueler_aktualisiert_am;

ALTER TABLE benutzer DISABLE TRIGGER trg_benutzer_aktualisiert_am;
UPDATE benutzer SET email = pg_temp.neue_vorsilbe(split_part(email, '@', 1), '-') || '@altsoftware.invalid'
 WHERE pg_temp.hat_alte_vorsilbe(email, '-')
   AND pg_temp.ist_alter_name(split_part(split_part(email, '@', 2), '.', 1))
   AND lower(split_part(split_part(email, '@', 2), '.', 2)) = 'invalid';
ALTER TABLE benutzer ENABLE TRIGGER trg_benutzer_aktualisiert_am;

-- Wer das Recht ausdrücklich bekam oder entzogen hat, behält es unter dem neuen Namen.
INSERT INTO role_permissions (role, permission, allowed)
SELECT role, 'import_altsoftware', allowed FROM role_permissions
 WHERE permission LIKE 'import\_%' AND pg_temp.ist_alter_name(substr(permission, 8))
ON CONFLICT (role, permission) DO UPDATE SET allowed = EXCLUDED.allowed;
DELETE FROM role_permissions
 WHERE permission LIKE 'import\_%' AND pg_temp.ist_alter_name(substr(permission, 8));

UPDATE system_einstellungen SET schluessel = pg_temp.neue_vorsilbe(schluessel, '_')
 WHERE pg_temp.hat_alte_vorsilbe(schluessel, '_');

UPDATE audit_logs SET aktion = 'ALTSOFTWARE' || substr(aktion, strpos(aktion, '_'))
 WHERE pg_temp.hat_alte_vorsilbe(aktion, '_');

-- Der Start spielt alle Dateien über dieselbe Verbindung ein; die Hilfsfunktionen bleiben nicht liegen.
DROP FUNCTION pg_temp.eigenschaften_umbenannt(jsonb), pg_temp.eigenschaft_betroffen(jsonb),
    pg_temp.neue_vorsilbe(text, text), pg_temp.hat_alte_vorsilbe(text, text), pg_temp.ist_alter_name(text);
