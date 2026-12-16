-- =============================================================================
-- Migration 209: Die Farbe der Signaturetiketten je Fach entfällt
-- =============================================================================
-- Farbige Signaturetiketten werden nicht gebraucht (FACHKONZEPT §20). Seitdem liest und schreibt
-- keine Stelle systematik_kategorien.etikett_farbe aus Migration 208; die Signatur steht schwarz auf
-- dem Etikett. Mit der Spalte geht ihre Prüfung chk_systematik_etikett_farbe.
-- Ohne Messung: Die Spalte trägt nur die Farbe des Etiketts, kein Druck und keine Anzeige richtet
-- sich mehr nach ihr; mit ihr fällt also keine Angabe weg, die noch wirkt.
-- =============================================================================

ALTER TABLE systematik_kategorien DROP COLUMN IF EXISTS etikett_farbe;
