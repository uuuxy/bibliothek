-- =============================================================================
-- Migration 210: Die ISBN, zu der der Abgleich der Angaben die DNB gefragt hat
-- =============================================================================
-- Ein Lauf im Hintergrund ergänzt leere Angaben eines Titels (Untertitel, Autor, Verlag, Jahr) aus
-- der DNB (internal/service/angaben.go). Hat die DNB zu einer ISBN geantwortet, steht diese ISBN
-- hier; der Titel kommt erst wieder dran, wenn seine ISBN sich ändert. NULL heißt: noch nie
-- gefragt. Idempotent: IF NOT EXISTS.
-- =============================================================================

ALTER TABLE buecher_titel ADD COLUMN IF NOT EXISTS angaben_abgleich_isbn VARCHAR(20);
