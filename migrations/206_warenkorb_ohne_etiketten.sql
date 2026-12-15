-- =============================================================================
-- Migration 206: Warenkorb ohne Etiketten-Feld je Zeile
-- =============================================================================
-- Über die Etiketten entscheidet der Haken der Bestellung; die Oberfläche schickt ihn je Position
-- als generate_barcodes mit, und POST /api/bestellungen verlangt ihn. Die Zeile des Warenkorbs
-- braucht dafür kein eigenes Feld.
-- Ohne Messung: Keine Bestellung richtet sich nach dem Feld, mit ihm fällt also keine Angabe weg,
-- die noch wirkt.
-- =============================================================================

ALTER TABLE warenkorb DROP COLUMN IF EXISTS mit_etiketten;
