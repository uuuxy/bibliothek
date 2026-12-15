-- =============================================================================
-- Migration 207: Der angefangene Etikettenbogen je Format
-- =============================================================================
-- Der Druck hält fest, auf welchem Feld eines Bogens der nächste beginnt und mit welcher
-- Schriftgröße die Signatur zuletzt darauf stand (internal/repository/etikettenboegen.go).
-- Druck-Center und Schülerdatei setzen damit die Startposition, für Buch- und Schüler-Etiketten
-- gemeinsam, weil beide auf dieselben Bögen drucken. Kein Eintrag heißt: ein neuer Bogen.
-- =============================================================================

CREATE TABLE IF NOT EXISTS etikettenboegen (
    -- Die Kennung aus internal/pdf/etikett_formate.go; die Tür prüft sie vor dem Schreiben.
    format_id        TEXT PRIMARY KEY
        CONSTRAINT chk_etikettenboegen_format CHECK (format_id <> ''),
    naechstes_feld   INTEGER NOT NULL
        CONSTRAINT chk_etikettenboegen_feld CHECK (naechstes_feld >= 1),
    -- NULL, solange auf diesem Bogen keine Signatur gedruckt ist.
    signatur_schrift DOUBLE PRECISION
        CONSTRAINT chk_etikettenboegen_schrift CHECK (signatur_schrift BETWEEN 8 AND 48),
    aktualisiert_am  TIMESTAMPTZ NOT NULL DEFAULT now()
);
