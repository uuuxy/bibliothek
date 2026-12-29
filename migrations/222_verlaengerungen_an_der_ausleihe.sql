-- =============================================================================
-- Migration 222: Zahl der Verlängerungen an der Ausleihe
-- =============================================================================
-- Im Schülerkonto verlängern Schüler ihre Bücher selbst, höchstens so oft, wie die Einstellung „Max.
-- Verlängerungen“ erlaubt. Dafür zählt die Ausleihe mit, wie oft sie verlängert wurde, an der Theke wie im
-- Schülerkonto (repository.VerlaengereAusleihe).
--
-- Jede laufende Ausleihe beginnt bei 0: Ob und wie oft sie bisher verlängert wurde, steht nirgends.
--
-- Idempotent: Die Spalte entsteht nur, wenn sie fehlt.
-- =============================================================================

ALTER TABLE ausleihen ADD COLUMN IF NOT EXISTS verlaengerungen INTEGER NOT NULL DEFAULT 0;

COMMENT ON COLUMN ausleihen.verlaengerungen IS
    'Wie oft die Ausleihe verlängert wurde, an der Theke und im Schülerkonto (Migration 222).';
