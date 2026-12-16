-- =============================================================================
-- Migration 208: Eine Farbe je Fach für die Signaturetiketten
-- =============================================================================
-- In dieser Farbe druckt das Programm die Signaturetiketten der Bücher eines Fachs, wie die bisherige Bibliothekssoftware die
-- Buchrückenfarbe je Systematikgruppe. NULL heißt: ohne Farbe. Gewählt wird sie unter „Fächer“
-- (PUT /api/systematics/{id}); die Tür nimmt nur Farbwerte wie #4a86e8.
-- =============================================================================

ALTER TABLE systematik_kategorien ADD COLUMN IF NOT EXISTS etikett_farbe TEXT
    CONSTRAINT chk_systematik_etikett_farbe CHECK (etikett_farbe ~ '^#[0-9a-f]{6}$');
