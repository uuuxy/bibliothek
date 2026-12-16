-- =============================================================================
-- Migration 214: Die eigene Signatur der Exemplare aus der Übernahme
-- =============================================================================
-- Die bisherige Bibliothekssoftware führt die Signatur am Exemplar. Die Übernahme gab dem Titel die
-- häufigste und legte die Signatur jedes Exemplars unter
-- erweiterte_eigenschaften->>'altsoftware_signatur' ab; diesen Namen trägt der Schlüssel seit
-- Migration 211. Ein Exemplar, dessen Signatur weder die häufigste seines Titels ist (bei Gleichstand
-- die kleinere, wie altsoftware.signaturJeTitel) noch die heutige des Titels, bekommt sie hier als
-- eigene (Spalte aus Migration 204). Die Exemplare mit der häufigsten folgen weiter dem Titel, auch
-- wenn er seither von Hand eine andere bekommen hat.
--
-- Aufgefüllt wird nur, wo 204 und 211 im selben Start liefen: Dort hat es noch niemand getan, denn
-- 204 füllt nicht selbst, und eine frühere Fassung von 204 las den Schlüssel unter dem neuen Namen,
-- bevor 211 ihn umbenannt hatte. Lief 204 in einer Fassung vor 211, hat sie unter dem alten Namen
-- aufgefüllt, und alles bleibt, wie es ist. Derselbe Start heißt: 211 kam weniger als eine Stunde
-- nach 204; ein Start spielt beide in Sekunden ein.
--
-- Ein Exemplar, das schon eine eigene trägt oder dessen Signatur jemand von Hand geändert hat
-- (Protokoll mit signatur_neu, repository.SetzeExemplarSignatur), bleibt, wie es ist; das schützt
-- auch dort, wo zwei Fassungen binnen einer Stunde nacheinander kamen. Idempotent.
--
-- Gemessen am 16.12.2026 an einer lokalen Kopie des übernommenen echten Bestands: Nach dem Sprung
-- über 204 und 211, auch wenn 204 dabei nichts fand, trägt jedes Exemplar dieselbe eigene Signatur
-- wie nach einer Übernahme in die heutige Fassung; lief 204 einen Tag vor 211, ändert die Migration
-- keine Zeile.
-- =============================================================================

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
  AND l.signatur <> coalesce(btrim(t.signatur), '')
  AND NOT EXISTS (
      SELECT 1 FROM audit_log a
      WHERE a.tabelle = 'buecher_exemplare' AND a.datensatz_id = e.id AND a.details ? 'signatur_neu')
  AND EXISTS (
      SELECT 1 FROM schema_migrations m204
      JOIN schema_migrations m211 ON m211.version = '211_namen_der_altsoftware.sql'
      WHERE m204.version = '204_signatur_je_exemplar.sql'
        AND m211.applied_at - m204.applied_at < interval '1 hour');
