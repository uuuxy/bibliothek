-- =============================================================================
-- Migration 217: Die Händler-Mail endet mit dem Namen der Schule
-- =============================================================================
-- Unter dem Gruß stand „Schulbibliothek“; welche Schule bestellt, sah der Händler erst im
-- Anschreiben. Die Mail endet jetzt wie ein Brief: Gruß, Leerzeile, „Das Bibliotheksteam“, darunter
-- der Name der Schule ({{.Schule}}). Die neue Fassung ist dieselbe wie die Vorgabe im Code
-- (service.bestellMailVorgabeText).
-- Nachgezogen wird nur das Ende der Saat (bis Migration 178 mit Komma hinter dem Gruß), auch unter
-- einem umformulierten Text; der Text davor und ein eigenes Ende bleiben.
-- Ohne Messung: Beide Ausgänge sind gewollt, eine Zählung am Bestand änderte an der Migration nichts.
-- Idempotent: Nach dem ersten Lauf endet der Text anders.
-- =============================================================================

UPDATE mail_vorlagen
   SET text_body = regexp_replace(text_body,
           E'\nMit freundlichen Grüßen,?\nSchulbibliothek\\s*$',
           E'\nMit freundlichen Grüßen\n\nDas Bibliotheksteam\n{{.Schule}}')
 WHERE typ = 'BESTELLUNG_HAENDLER'
   AND text_body ~ E'\nMit freundlichen Grüßen,?\nSchulbibliothek\\s*$';
