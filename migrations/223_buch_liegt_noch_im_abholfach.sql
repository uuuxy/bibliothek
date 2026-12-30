-- =============================================================================
-- Migration 223: Buch liegt noch im Abholfach, obwohl es niemand mehr abholt
-- =============================================================================
-- Verfällt eine Vormerkung oder wird sie gelöscht und wartet niemand sonst, gilt das Exemplar wieder als
-- frei, liegt aber noch im Abholfach. Die Spalte hält fest, wann es frei wurde
-- (repository.stempleFreigabe), im selben Augenblick wie letzte_bewegung_am. Solange beide gleich sind,
-- hat es sich nicht bewegt und liegt noch dort: Es steht auf der Liste „Zurück ins Regal“
-- (repository.sqlExemplarNochImAbholfach). Jede spätere Bewegung trägt einen neueren Stempel und beendet
-- das von selbst.
--
-- Was heute schon nicht abgeholt im Abholfach liegt, kennt die Datenbank nicht: Die Spalte beginnt überall
-- leer.
--
-- Idempotent: Die Spalte entsteht nur, wenn sie fehlt.
-- =============================================================================

ALTER TABLE buecher_exemplare ADD COLUMN IF NOT EXISTS abholfach_freigegeben_am TIMESTAMP WITH TIME ZONE;

COMMENT ON COLUMN buecher_exemplare.abholfach_freigegeben_am IS
    'Wann das Exemplar im Abholfach frei wurde, weil es niemand abgeholt hat. Gleich letzte_bewegung_am: '
    'Es liegt noch dort (Migration 223).';
