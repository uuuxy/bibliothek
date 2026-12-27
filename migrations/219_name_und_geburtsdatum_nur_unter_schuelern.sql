-- =============================================================================
-- Migration 219: Name und Geburtsdatum sind unter Schülern eindeutig, nicht über alle Leser
-- =============================================================================
-- unique_schueler_name_gebdatum entstand, als die Tabelle nur Schüler führte (Migrationen 048 und
-- 108). Seit Migration 124 stehen dort auch die Kollegen, und die Übernahme aus der bisherigen
-- Bibliothekssoftware trägt ihnen das Geburtsdatum ein. Stand eine Person im Kollegium und als neuer
-- Schüler in der Datei der LUSD, lehnte der Index die Zeile ab, und der ganze Import brach ab; die
-- Vorschau hatte nichts gemeldet. Abgleich und Anlage von Hand suchen einen vorhandenen Schüler nur
-- unter Schülern, und dasselbe prüft jetzt der Index.
-- Ohne Messung: Der neue Index deckt weniger Zeilen als der alte und kann an keinem Bestand scheitern.
-- Idempotent: Der Index fällt, bevor er entsteht.
-- =============================================================================

DROP INDEX IF EXISTS unique_schueler_name_gebdatum;
CREATE UNIQUE INDEX unique_schueler_name_gebdatum
    ON leser (suchnorm(vorname), suchnorm(nachname), geburtsdatum)
    WHERE art = 'schueler' AND geburtsdatum IS NOT NULL AND deleted_at IS NULL AND lusd_id IS NULL;
