-- =============================================================================
-- Migration 218: Die Händler-Mail kündigt keinen Bogen an, der nicht beiliegt
-- =============================================================================
-- Der erste Satz der Saat nannte immer einen beiliegenden „Barcode-Bogen“. Geht ein
-- Bestätigungs-Link mit, liegen die Etiketten aber dahinter, und ohne Vorab-Barcodes gibt es keine.
-- Den Satz zu den Etiketten setzt jetzt der Versand, je nachdem, wie der Händler an sie kommt
-- (service.LoeseBestellMailAuf); der Text ohne den Halbsatz ist derselbe wie die Vorgabe im Code.
-- Gestrichen wird nur der wörtliche Halbsatz der Saat, auch in einem umformulierten Text; eigene
-- Worte zum Bogen bleiben.
-- Ohne Messung: Beide Ausgänge sind gewollt, eine Zählung am Bestand änderte an der Migration nichts.
-- Idempotent: Nach dem ersten Lauf steht der Halbsatz nicht mehr da.
-- =============================================================================

UPDATE mail_vorlagen
   SET text_body = replace(text_body, ' sowie den zugehörigen Barcode-Bogen zur Vorab-Beklebung der Exemplare', '')
 WHERE typ = 'BESTELLUNG_HAENDLER'
   AND position(' sowie den zugehörigen Barcode-Bogen zur Vorab-Beklebung der Exemplare' IN text_body) > 0;
