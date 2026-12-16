-- =============================================================================
-- Migration 215: Die Summe einer Bestellung mit Nachlass je Zeile
-- =============================================================================
-- Die Summe einer Bestellung mit Nachlass ist die ihrer Zeilen: Menge mal Ladenpreis, davon der
-- Nachlass, einmal je Zeile auf den Cent gerundet, ein halber Cent auf (betrag.Cent.ZeileNachNachlass).
-- So rechnet eine Rechnung ihre Zeilen, und so rechnete die bisherige Bibliothekssoftware ihre
-- Bestellsumme. Seit Migration 212 rundete das Programm je Exemplar und wich bis zu einem halben Cent
-- je Buch davon ab. Hier wird die Summe dieser Bestellungen einmal neu gerechnet; der Einkaufspreis
-- der Exemplare bleibt je Exemplar gerundet. Eine Bestellung von vor dem Nachlass (NULL) behält ihre
-- Beträge, auch die aus der Übernahme.
-- Ohne Messung: Betroffen sind nur Bestellungen, die das Programm seit Migration 212 mit Nachlass
-- angelegt hat; ihre neue Summe folgt allein aus ihren Positionen, eine Zählung änderte an der
-- Migration nichts.
-- =============================================================================

UPDATE bestellungen_verlauf b
   SET gesamtbetrag = z.summe
  FROM (SELECT p.bestellung_id,
               SUM(ROUND(p.einzelpreis * p.menge * (100 - v.nachlass) / 100, 2)) AS summe
          FROM bestellungen_positionen p
          JOIN bestellungen_verlauf v ON v.id = p.bestellung_id
         WHERE v.nachlass IS NOT NULL
         GROUP BY p.bestellung_id) z
 WHERE b.id = z.bestellung_id
   AND b.gesamtbetrag <> z.summe;
