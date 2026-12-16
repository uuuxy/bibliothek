-- =============================================================================
-- Migration 196: Ehemalige aus der bisherigen Bibliothekssoftware im Papierkorb wie in Migration 194
-- =============================================================================
-- Migration 194 ließ den Papierkorb aus. Wer dort liegt, war beim Löschen ungesperrt und trägt deshalb
-- den Grund des Löschens, 'Systematisch gelöscht' (repository.LegeLeserInPapierkorb). Genau diese
-- Sperre hebt das Wiederherstellen auf (repository.StelleLeserWiederHer): Er käme ungesperrt zurück,
-- ohne Uhr der Karenz und mit dem Kürzel der Gruppe aus der bisherigen Bibliothekssoftware als Klasse.
--
-- Hier bekommt er, was Migration 194 den übrigen gab. Der Grund des Löschens weicht dem Grund jedes
-- Ehemaligen; so steht er da wie ein Ehemaliger, den man löscht, und bleibt nach dem Wiederherstellen
-- gesperrt. Ein Grund aus der bisherigen Bibliothekssoftware bleibt. Die Uhr des Papierkorbs (deleted_at) bleibt unberührt, die
-- der Karenz auch: Sie rechnete bisher mit aktualisiert_am, und dessen alter Wert wird abgaenger_seit.
-- Anonymisierte bleiben, wie sie sind; sie kommen nicht zurück. Idempotent wie Migration 194.
--
-- Gemessen am Testserver am 04.12.2026, lesend: Dort trifft die Anweisung keine Zeile. Wo vor dem
-- Update ein Ehemaliger aus der bisherigen Bibliothekssoftware gelöscht wurde, trifft sie ihn.
-- =============================================================================

UPDATE schueler
   SET ist_gesperrt   = true,
       block_reason   = CASE WHEN btrim(coalesce(block_reason, '')) IN ('', 'Systematisch gelöscht')
                             THEN 'Automatisierte Ehemaligen-Sperre'
                             ELSE block_reason END,
       abgaenger_seit = aktualisiert_am,
       abgaenger_jahr = EXTRACT(YEAR FROM aktualisiert_am AT TIME ZONE 'Europe/Berlin')::int,
       klasse         = 'ABG'
 WHERE ist_abgaenger
   AND abgaenger_seit IS NULL
   AND lusd_id LIKE 'altsoftware:%'
   AND deleted_at IS NOT NULL
   AND anonymized_at IS NULL;
