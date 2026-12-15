-- =============================================================================
-- Migration 205: Gesuchte Bücher
-- =============================================================================
-- Sagt ein Leser, er habe ein Buch zurückgegeben, und es ist weder zurückgebucht noch im Regal,
-- meldet die Bibliothek die Ausleihe in der Leserakte als gesucht. Die Ausleihe bleibt bestehen,
-- eine Forderung entsteht nicht. Solange wird sie nicht gemahnt, und unter „Meldungen“ steht das
-- Buch, bis es zurückgebucht oder als verloren gemeldet ist (repository.sqlAusleiheNichtGesucht).
-- gesucht_seit ist der Zeitpunkt der Meldung, NULL heißt: nicht gesucht. gesucht_grund ist die
-- Notiz dazu; der Nachtlauf nimmt sie der Ausleihe mit dem Leser (TrenneAusleihenVomLeser).
-- =============================================================================

ALTER TABLE ausleihen ADD COLUMN IF NOT EXISTS gesucht_seit TIMESTAMPTZ;
ALTER TABLE ausleihen ADD COLUMN IF NOT EXISTS gesucht_grund TEXT;

-- Die Liste „Meldungen“ und ihre Zahl am Menüpunkt fragen nach den offenen gesuchten; das sind wenige.
CREATE INDEX IF NOT EXISTS idx_ausleihen_gesucht ON ausleihen (gesucht_seit)
    WHERE gesucht_seit IS NOT NULL AND rueckgabe_am IS NULL;
