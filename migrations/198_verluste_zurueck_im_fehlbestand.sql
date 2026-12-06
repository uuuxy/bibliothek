-- =============================================================================
-- Migration 198: Zurückgekommene Verluste stehen im Fehlbestandsbericht als gefunden
-- =============================================================================
-- Kam ein als Verlust gebuchtes Buch an der Theke, beim Nachbuchen oder in der Buchakte zurück,
-- blieb seine Zeile im Fehlbestandsbericht offen; den Fund trug nur „Gefunden" im Bericht ein, und
-- dort scheiterte er danach mit 404. Seit repository.trageFundEin trägt jede Rückkehr ihn ein.
--
-- Hier bekommen die Zeilen, deren Buch schon vorher zurückkam, dasselbe: offen, das Exemplar gibt
-- es noch, und es ist kein Verlust mehr. Steht es wieder als Verlust da, bleibt die Zeile offen,
-- denn ob es dazwischen zurück war, steht nirgends. Den Tag der Rückkehr kennt die Datenbank nicht;
-- eingetragen wird der Tag des Updates, die Oberfläche zeigt nur „gefunden". Idempotent.
--
-- Gemessen am Testserver am 06.12.2026, lesend: Dort trifft die Anweisung keine Zeile, der
-- Fehlbestandsbericht ist leer. Sie gilt den Beständen, deren Bericht schon Verluste trägt.
-- =============================================================================

UPDATE inventur_verluste v
   SET gefunden_am = CURRENT_TIMESTAMP
  FROM buecher_exemplare e
 WHERE e.id = v.exemplar_id
   AND v.gefunden_am IS NULL
   AND NOT (e.ist_ausgesondert AND e.aussonderung_grund = 'VERLUST');
