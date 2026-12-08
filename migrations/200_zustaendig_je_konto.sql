-- =============================================================================
-- Migration 200: Jedes Konto nennt, für welchen Bestand es zuständig ist
-- =============================================================================
-- zustaendig sagt, aus welchem Bestand ein Konto Klassensatz-Reservierungen und Meldungen der
-- Lehrkräfte sieht und erledigt: 'buecherei' (Bibliotheksbücher), 'lernmittel' (Lernmittel bis
-- Jahrgang 10), 'oberstufe' (Lernmittel ab Jahrgang 11). Wie in Googles Admin-Konsole sagt die
-- Rolle, was ein Konto darf, und die Zuständigkeit, für welchen Teil (docs/FACHKONZEPT.md, Rollen).
-- Ab Werk ist jedes Konto für alles zuständig; einen Bereich nimmt ein Admin unter Benutzer &
-- Rechte.
--
-- Idempotent: Spalte und Bedingung entstehen nur, wenn es sie noch nicht gibt.
-- =============================================================================

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = current_schema() AND table_name = 'benutzer'
          AND column_name = 'zustaendig'
    ) THEN
        ALTER TABLE benutzer
            ADD COLUMN zustaendig TEXT[] NOT NULL DEFAULT '{buecherei,lernmittel,oberstufe}',
            ADD CONSTRAINT benutzer_zustaendig_bekannt
                CHECK (zustaendig <@ ARRAY['buecherei', 'lernmittel', 'oberstufe']
                       AND cardinality(zustaendig) >= 1);
    END IF;
END $$;
