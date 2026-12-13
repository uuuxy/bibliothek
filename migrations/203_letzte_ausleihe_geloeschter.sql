-- =============================================================================
-- Migration 203: Der Titel behält die letzte Ausleihe seiner gelöschten Exemplare
-- =============================================================================
-- „Zuletzt geliehen“ und die Ladenhüter lesen die Ausleihen der Exemplare. Wer ein verlorenes Buch nach der
-- Inventur endgültig löscht, löscht seine Ausleihen mit: Ein gefragter Titel stand danach als „Nie“
-- ausgeliehen da, vorn bei denen zum Aussondern. Das Löschen trägt den Tag jetzt am Titel ein
-- (repository.InventurAbfragen.LoescheVerlusteEndgueltig), und gelesen wird die jüngere Angabe von beiden
-- (repository.sqlLetzteAusleihe).
--
-- NULL heißt: Von diesem Titel ist kein ausgeliehenes Exemplar gelöscht worden, seit es die Spalte gibt. Für
-- früher gelöschte lässt sich der Tag nicht nachtragen, ihre Ausleihen sind weg. Idempotent: IF NOT EXISTS.
-- =============================================================================

ALTER TABLE buecher_titel ADD COLUMN IF NOT EXISTS letzte_ausleihe_geloeschter TIMESTAMP WITH TIME ZONE;
