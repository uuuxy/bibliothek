-- =============================================================================
-- Migration 212: Nachlass je Topf
-- =============================================================================
-- Der Händler gibt auf Bestellungen der Lernmittelfreiheit einen anderen Nachlass als auf die der
-- Schülerbücherei (Buchpreisbindungsgesetz § 7 Abs. 2 und 3) und stellt danach die Rechnung. Der
-- Satz steht am Lieferanten, vorbelegt und änderbar; eine Spende rechnet wie die Schülerbücherei.
--
-- Die Bestellung hält den Satz fest, mit dem sie gerechnet wurde: Ändert jemand später den Satz am
-- Lieferanten, bleiben Einkaufspreise und Summe einer alten Bestellung, wie sie waren. NULL heißt:
-- bestellt, bevor das Programm Nachlass kannte. Deren Preise stehen, wie sie getippt wurden, und
-- bekommen nie einen Abzug.

ALTER TABLE lieferanten
    ADD COLUMN IF NOT EXISTS nachlass_land INTEGER NOT NULL DEFAULT 12
        CONSTRAINT lieferanten_nachlass_land_check CHECK (nachlass_land BETWEEN 0 AND 100),
    ADD COLUMN IF NOT EXISTS nachlass_schultraeger INTEGER NOT NULL DEFAULT 10
        CONSTRAINT lieferanten_nachlass_schultraeger_check CHECK (nachlass_schultraeger BETWEEN 0 AND 100);

ALTER TABLE bestellungen_verlauf
    ADD COLUMN IF NOT EXISTS nachlass INTEGER
        CONSTRAINT bestellungen_verlauf_nachlass_check CHECK (nachlass IS NULL OR nachlass BETWEEN 0 AND 100);
