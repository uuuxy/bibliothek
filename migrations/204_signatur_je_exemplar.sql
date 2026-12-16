-- =============================================================================
-- Migration 204: Eine eigene Signatur je Exemplar
-- =============================================================================
-- Ein Exemplar kann unter einer anderen Signatur stehen als sein Titel, etwa fünf von dreißig im
-- Klassensatz-Regal. NULL heißt: Es trägt die Signatur des Titels und folgt ihr, wenn sie sich ändert.
-- Wo das Programm nach Signatur sucht, sortiert, zählt oder druckt, gilt die des Exemplars
-- (repository.sqlExemplarSignatur).
--
-- Die bisherige Bibliothekssoftware führt die Signatur am Exemplar. Die Übernahme gab dem Titel die häufigste und legte die
-- Signatur jedes Exemplars unter erweiterte_eigenschaften->>'altsoftware_signatur' ab. Die übrigen kommen
-- hier zurück: Ein Exemplar, dessen Signatur aus der bisherigen Bibliothekssoftware weder die häufigste seines Titels ist (bei
-- Gleichstand die kleinere, wie altsoftware.signaturJeTitel) noch die heutige des Titels, bekommt sie als
-- eigene. Die Exemplare mit der häufigsten folgen weiter dem Titel, auch wenn er seither von Hand eine
-- andere bekommen hat. Idempotent: IF NOT EXISTS, und gefüllt wird nur, was noch keine eigene trägt.
-- Gemessen am 15.12.2026 an einer Kopie des echten Bestands auf dem Arbeitsrechner: Die Migration
-- braucht unter einer Zehntelsekunde und trifft genau die Exemplare, denen die Übernahme ihre
-- Signatur jetzt selbst schreibt.
-- =============================================================================

ALTER TABLE buecher_exemplare ADD COLUMN IF NOT EXISTS signatur TEXT
    CONSTRAINT chk_exemplar_signatur CHECK (signatur IS NULL OR (btrim(signatur) <> '' AND char_length(signatur) <= 255));

-- Die Suche fragt je Wort nach den Titeln, deren Exemplare eine eigene Signatur tragen; das sind wenige.
CREATE INDEX IF NOT EXISTS idx_exemplar_eigene_signatur ON buecher_exemplare (titel_id) WHERE signatur IS NOT NULL;

WITH altsoftware AS (
    SELECT e.id, e.titel_id, btrim(e.erweiterte_eigenschaften->>'altsoftware_signatur') AS signatur
    FROM buecher_exemplare e
    WHERE btrim(coalesce(e.erweiterte_eigenschaften->>'altsoftware_signatur', '')) <> ''
), haeufigste AS (
    SELECT DISTINCT ON (titel_id) titel_id, signatur
    FROM (SELECT titel_id, signatur, count(*) AS anzahl FROM altsoftware GROUP BY titel_id, signatur) z
    ORDER BY titel_id, anzahl DESC, signatur COLLATE "C"
)
UPDATE buecher_exemplare e
SET signatur = left(l.signatur, 255)
FROM altsoftware l
JOIN haeufigste h ON h.titel_id = l.titel_id
JOIN buecher_titel t ON t.id = l.titel_id
WHERE e.id = l.id
  AND e.signatur IS NULL
  AND l.signatur <> h.signatur
  AND l.signatur <> coalesce(btrim(t.signatur), '');
