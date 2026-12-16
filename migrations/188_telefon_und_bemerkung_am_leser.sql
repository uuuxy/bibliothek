-- =============================================================================
-- Migration 188: Telefon und Bemerkung am Leser
-- =============================================================================
-- Beide führt die bisherige Bibliothekssoftware am Leser, und beide stehen in der Akte. Das Telefon ist eine Kontaktangabe wie
-- Anschrift und Eltern-E-Mail und gehört wie sie zum Schüler (chk_leser_anschrift_nur_schueler,
-- Migration 181); die Bemerkung gibt es an jedem Leser. Mit der Anonymisierung fallen beide
-- (repository.sqlAnonymisierung).
-- Idempotent: ADD COLUMN IF NOT EXISTS, der Check wird neu gesetzt.
-- =============================================================================

ALTER TABLE leser ADD COLUMN IF NOT EXISTS telefon VARCHAR(255);
ALTER TABLE leser ADD COLUMN IF NOT EXISTS bemerkung TEXT;

COMMENT ON COLUMN leser.telefon IS
    'Telefonnummer des Schülers oder seiner Erziehungsberechtigten, Freitext; nur am Schüler.';
COMMENT ON COLUMN leser.bemerkung IS
    'Freitext der Bücherei über den Leser; gehört zu seinen Daten (Auskunft, Anonymisierung).';

ALTER TABLE leser DROP CONSTRAINT IF EXISTS chk_leser_anschrift_nur_schueler;
ALTER TABLE leser
    ADD CONSTRAINT chk_leser_anschrift_nur_schueler CHECK (
        art = 'schueler'
        OR (strasse IS NULL AND hausnummer IS NULL AND plz IS NULL
            AND ort IS NULL AND eltern_email IS NULL AND telefon IS NULL)
    );

-- Die Sicht friert ihre Spaltenliste beim Anlegen ein (Migration 137); ohne diese Anweisung fehlten
-- ihr die zwei Spalten, und die Anonymisierung schreibt über sie.
CREATE OR REPLACE VIEW schueler AS
    SELECT * FROM leser WHERE art = 'schueler'
    WITH CHECK OPTION;
