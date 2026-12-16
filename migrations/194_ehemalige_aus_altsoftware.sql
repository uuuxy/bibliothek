-- =============================================================================
-- Migration 194: Ehemalige aus der bisherigen Bibliothekssoftware stehen da wie jeder andere Ehemalige
-- =============================================================================
-- Wen die bisherige Bibliothekssoftware als abgegangen führte, den legte die Übernahme als Ehemaligen an, aber ungesperrt, ohne
-- die Uhr der Karenz, mit dem Ende des Schuljahrs als Abgangsjahr und dem Kürzel der Gruppe aus der bisherigen Bibliothekssoftware
-- als Klasse. In der Akte stand er als aktiv, an der Theke hätte er ausleihen können. Neue Übernahmen
-- machen ihn über repository.SperreAbgaenger zum Ehemaligen wie der LUSD-Abgleich; die schon
-- übernommenen bekommen hier dasselbe: die Sperre mit dem Grund jedes Ehemaligen (ein vorhandener
-- Grund bleibt), Uhr und Abgangsjahr vom letzten Stand der Zeile und die Klasse der Ehemaligen
-- (repository.KlasseEhemalige).
--
-- Die Uhr rechnet bisher mit aktualisiert_am, das der Trigger bei dieser Anweisung neu setzt; der alte
-- Wert wird deshalb abgaenger_seit, wie in Migration 180.
--
-- Ohne Messung: Die Herkunftsmarke 'altsoftware:' schreibt nur die Übernahme, und abgaenger_seit fehlt
-- einem Ehemaligen nur dort; jeder andere Weg zum Ehemaligen stempelt es. Idempotent: Danach trägt
-- jede getroffene Zeile abgaenger_seit.
-- =============================================================================

UPDATE schueler
   SET ist_gesperrt   = true,
       block_reason   = CASE WHEN btrim(coalesce(block_reason, '')) = ''
                             THEN 'Automatisierte Ehemaligen-Sperre'
                             ELSE block_reason END,
       abgaenger_seit = aktualisiert_am,
       abgaenger_jahr = EXTRACT(YEAR FROM aktualisiert_am AT TIME ZONE 'Europe/Berlin')::int,
       klasse         = 'ABG'
 WHERE ist_abgaenger
   AND abgaenger_seit IS NULL
   AND lusd_id LIKE 'altsoftware:%'
   AND deleted_at IS NULL
   AND anonymized_at IS NULL;
