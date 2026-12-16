-- =============================================================================
-- Migration 204: Eine eigene Signatur je Exemplar
-- =============================================================================
-- Ein Exemplar kann unter einer anderen Signatur stehen als sein Titel, etwa fünf von dreißig im
-- Klassensatz-Regal. NULL heißt: Es trägt die Signatur des Titels und folgt ihr, wenn sie sich ändert.
-- Wo das Programm nach Signatur sucht, sortiert, zählt oder druckt, gilt die des Exemplars
-- (repository.sqlExemplarSignatur).
--
-- Die eigene Signatur der Exemplare aus der Übernahme trägt Migration 214 ein: Sie liest den
-- Schlüssel unter dem Namen, den er erst mit Migration 211 bekommt. Idempotent: IF NOT EXISTS.
-- =============================================================================

ALTER TABLE buecher_exemplare ADD COLUMN IF NOT EXISTS signatur TEXT
    CONSTRAINT chk_exemplar_signatur CHECK (signatur IS NULL OR (btrim(signatur) <> '' AND char_length(signatur) <= 255));

-- Die Suche fragt je Wort nach den Titeln, deren Exemplare eine eigene Signatur tragen; das sind wenige.
CREATE INDEX IF NOT EXISTS idx_exemplar_eigene_signatur ON buecher_exemplare (titel_id) WHERE signatur IS NOT NULL;
