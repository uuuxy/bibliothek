-- =============================================================================
-- Migration 213: Der Nachlass im Betreff der Händler-Mail
-- =============================================================================
-- Der Betreff nennt hinter dem Topf den Nachlass der Bestellung ({{.Nachlass}}, „12 % Nachlass“):
-- Der Händler sieht im Postfach, mit welchem Satz er die Rechnung stellt. Wie in den Migrationen
-- 109 und 178 wird nur der unveränderte Betreff der Saat nachgezogen; ein umformulierter bleibt,
-- und ihm hängt der Versand den Nachlass an. Die neue Fassung ist dieselbe wie die Vorgabe im Code
-- (service.bestellMailVorgabeBetreff).
-- Ohne Messung: Geändert wird nur ein Betreff, der wörtlich der Saat gleicht; jeder andere bleibt.
-- Beide Ausgänge sind gewollt, eine Zählung am Bestand änderte an der Migration nichts.
-- =============================================================================

UPDATE mail_vorlagen
   SET betreff = 'Buchbestellung {{.Mittel}}, {{.Nachlass}}, vom {{.Datum}}, Kundennummer {{.Kundennummer}}'
 WHERE typ = 'BESTELLUNG_HAENDLER'
   AND betreff = 'Buchbestellung {{.Mittel}} vom {{.Datum}}, Kundennummer {{.Kundennummer}}';
