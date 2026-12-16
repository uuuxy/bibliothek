-- =============================================================================
-- Migration 189: Platz für alles, was die bisherige Bibliothekssoftware führt
-- =============================================================================
-- Die Übernahme aus der bisherigen Bibliothekssoftware bringt jede Tabelle und jede Spalte mit. Was im Programm ein Feld hat,
-- steht dort; für den Rest gibt es drei Plätze:
--
--   leser.altdaten   was an einer Person hängt und kein Feld hat. Es gehört zu ihren Daten: Auskunft,
--                    Anonymisierung und Zusammenführen kennen die Spalte.
--   altdaten         die Tabellen ohne Person, zeilengetreu als CSV in Teilen. Kein Leser darin.
--   geloeschte_exemplare  nimmt die ausgesonderten Bücher auf. Die bisherige Bibliothekssoftware führt nicht zu jedem ein
--                    Zugangsdatum; ohne Datum steht das Buch im Abgangsbuch, aber in keinem Zugangsbuch.
--
-- Das Telefon gehört nicht mehr nur dem Schüler: die bisherige Bibliothekssoftware führt es auch am Kollegium. Anschrift und
-- Eltern-E-Mail bleiben beim Schüler.
-- Idempotent: IF NOT EXISTS, der Check wird neu gesetzt, DROP NOT NULL ist wiederholbar.
-- =============================================================================

ALTER TABLE leser ADD COLUMN IF NOT EXISTS altdaten JSONB;

COMMENT ON COLUMN leser.altdaten IS
    'Angaben über die Person aus der Altsoftware, für die es kein Feld gibt; gehört zu ihren Daten (Auskunft, Anonymisierung).';
COMMENT ON COLUMN leser.telefon IS
    'Telefonnummer des Lesers, bei einem Schüler auch die der Erziehungsberechtigten; Freitext.';

ALTER TABLE leser DROP CONSTRAINT IF EXISTS chk_leser_anschrift_nur_schueler;
ALTER TABLE leser
    ADD CONSTRAINT chk_leser_anschrift_nur_schueler CHECK (
        art = 'schueler'
        OR (strasse IS NULL AND hausnummer IS NULL AND plz IS NULL
            AND ort IS NULL AND eltern_email IS NULL)
    );

-- Die Sicht friert ihre Spaltenliste beim Anlegen ein (Migration 137); ohne diese Anweisung fehlte
-- ihr die Spalte, und die Anonymisierung schreibt über sie.
CREATE OR REPLACE VIEW schueler AS
    SELECT * FROM leser WHERE art = 'schueler'
    WITH CHECK OPTION;

ALTER TABLE geloeschte_exemplare ALTER COLUMN zugang_am DROP NOT NULL;

-- Die Bestellungen aus der bisherigen Bibliothekssoftware stehen in der Bestellhistorie; die Herkunft trennt sie von denen, die
-- im Programm entstanden sind.
ALTER TABLE bestellungen_verlauf ADD COLUMN IF NOT EXISTS herkunft TEXT;
ALTER TABLE bestellungen_verlauf DROP CONSTRAINT IF EXISTS bestellungen_verlauf_herkunft_check;
ALTER TABLE bestellungen_verlauf
    ADD CONSTRAINT bestellungen_verlauf_herkunft_check CHECK (herkunft IS NULL OR herkunft = 'altsoftware');

COMMENT ON COLUMN bestellungen_verlauf.herkunft IS
    'altsoftware = aus der Übernahme; leer = im Programm bestellt.';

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

COMMENT ON TABLE altdaten IS
    'Tabellen der Altsoftware ohne eigenen Platz im Programm, zeilengetreu und ohne Leser; leer ohne Übernahme.';
