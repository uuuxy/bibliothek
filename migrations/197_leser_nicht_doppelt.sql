-- =============================================================================
-- Migration 197: „Nicht doppelt“ – zwei Leser, die zwei Menschen sind
-- =============================================================================
-- Die Leserdatei schlägt unter „Vielleicht doppelt“ Paare vor, die dieselbe Person sein könnten
-- (internal/lusd/doppelt.go). Wer ein Paar mit „Nicht doppelt“ beantwortet, sieht es nicht wieder:
-- Hier steht es, eine Zeile je Paar, die kleinere Kennung vorn.
--
-- Idempotent: CREATE TABLE IF NOT EXISTS.
-- =============================================================================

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
