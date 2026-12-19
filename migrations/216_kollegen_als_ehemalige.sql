-- =============================================================================
-- Migration 216: Ein Kollege lässt sich von Hand als ehemalig markieren
-- =============================================================================
-- Entscheidung vom 19.12.2026: Wer das Kollegium verlässt, wird in der Leserakte als ehemalig
-- markiert. Er steht danach unter „Ehemalige“ und meldet sich nicht mehr an. ist_abgaenger heißt
-- damit bei jedem Leser dasselbe: Er ist nicht mehr an der Schule.
--
-- chk_leser_nur_schueler_werden_abgaenger verbot das Kennzeichen am Kollegen. An seine Stelle tritt
-- chk_leser_lusd_anonymisierung_nur_schueler: LUSD-ID und Anonymisierung gibt es weiter nur am
-- Schüler, und damit bleiben der LUSD-Abgleich und die nächtlichen Läufe vom Kollegium fern.
--
-- mit_abgang_deaktiviert hält fest, dass das Markieren den Zugang geschlossen hat. Nur dann öffnet
-- „Wieder aktiv setzen“ ihn wieder; ein Konto, das schon vorher inaktiv war, bleibt zu.
--
-- Ohne Messung: Die Anweisungen ändern keine Zeile. Die alte Bedingung hielt jeden Kollegen ohne
-- Kennzeichen, die neue verlangt weniger, und die Spalte beginnt überall mit false.
-- Idempotent: Jede Bedingung fällt, bevor sie entsteht.
-- =============================================================================

ALTER TABLE leser DROP CONSTRAINT IF EXISTS chk_leser_nur_schueler_werden_abgaenger;
ALTER TABLE leser DROP CONSTRAINT IF EXISTS chk_leser_lusd_anonymisierung_nur_schueler;
ALTER TABLE leser
    ADD CONSTRAINT chk_leser_lusd_anonymisierung_nur_schueler CHECK (
        art = 'schueler'
        OR (anonymized_at IS NULL AND lusd_id IS NULL)
    );

ALTER TABLE benutzer ADD COLUMN IF NOT EXISTS mit_abgang_deaktiviert BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE benutzer DROP CONSTRAINT IF EXISTS benutzer_mit_abgang_deaktiviert_ist_inaktiv;
ALTER TABLE benutzer
    ADD CONSTRAINT benutzer_mit_abgang_deaktiviert_ist_inaktiv
        CHECK (NOT (mit_abgang_deaktiviert AND aktiv));
