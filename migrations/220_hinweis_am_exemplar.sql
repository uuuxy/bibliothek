-- =============================================================================
-- Migration 220: Hinweis beim Scannen am Exemplar
-- =============================================================================
-- Was die Theke zu einem Buch wissen muss, wenn sie es in der Hand hat: „1 CD hinten im Buch“,
-- „Lösungsheft liegt bei“. Die Theke zeigt den Text bei Ausleihe und Rückgabe
-- (utils/ausgabeHinweise.js). NULL heißt: kein Hinweis.
--
-- Die Übernahme aus der bisherigen Bibliothekssoftware schrieb diese Hinweise bisher in
-- zustand_notiz, hinter den Grund einer Sperre („Grund; Hinweis“). Die Notiz leert das Programm, wenn
-- ein gesperrtes oder verlorenes Exemplar zurückkehrt, und die Theke zeigt sie nicht. Der Wortlaut
-- steht unverändert bei der Herkunft (erweiterte_eigenschaften->>'altsoftware_hinweis', so benannt seit
-- Migration 211); daraus kommt der Hinweis hier an jedes Exemplar, auch wo die Notiz inzwischen leer
-- ist. Aus der Notiz fällt genau dieser Text heraus, der Grund davor und ein „ | “ danach
-- (repository.gleicheExemplareAn) bleiben; jede andere Notiz bleibt, wie sie ist.
--
-- Ist der Hinweis länger als die Spalte, steht sein Anfang im Hinweis und der ganze Wortlaut weiter in
-- der Notiz.
--
-- Kein Trigger antwortet darauf: aktualisiert_am bleibt, und ein Exemplar ohne bekannten Zugang bekommt
-- nicht den Tag des Updates als Zugang.
--
-- Ohne Messung: Der Wortlaut jedes Hinweises steht unverändert bei der Herkunft, und aus der Notiz
-- fällt nur er; gleich wie viele Exemplare es sind, geht keine Angabe verloren.
--
-- Idempotent: Ein Exemplar, das einen Hinweis trägt, fasst die Anweisung nicht an.
-- =============================================================================

ALTER TABLE buecher_exemplare ADD COLUMN IF NOT EXISTS hinweis TEXT;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_exemplar_hinweis') THEN
        ALTER TABLE buecher_exemplare ADD CONSTRAINT chk_exemplar_hinweis
            CHECK (hinweis IS NULL OR (btrim(hinweis) <> '' AND char_length(hinweis) <= 255));
    END IF;
END $$;

COMMENT ON COLUMN buecher_exemplare.hinweis IS
    'Hinweis beim Scannen: was die Theke bei Ausleihe und Rückgabe dieses Exemplars zeigt (Freitext, '
    'z. B. „1 CD hinten im Buch“). NULL = kein Hinweis (Migration 220).';

ALTER TABLE buecher_exemplare DISABLE TRIGGER trg_buecher_exemplare_aktualisiert_am;
ALTER TABLE buecher_exemplare DISABLE TRIGGER trg_exemplar_zugangsdatum;

WITH herkunft AS (
    SELECT id, btrim(erweiterte_eigenschaften->>'altsoftware_hinweis') AS hinweis
    FROM buecher_exemplare
    WHERE btrim(coalesce(erweiterte_eigenschaften->>'altsoftware_hinweis', '')) <> ''
)
UPDATE buecher_exemplare e
SET hinweis = btrim(left(h.hinweis, 255)),
    zustand_notiz = CASE
        WHEN char_length(h.hinweis) > 255 THEN e.zustand_notiz
        WHEN e.zustand_notiz = h.hinweis THEN NULL
        WHEN starts_with(e.zustand_notiz, h.hinweis || ' | ')
            THEN substr(e.zustand_notiz, char_length(h.hinweis || ' | ') + 1)
        WHEN right(e.zustand_notiz, char_length('; ' || h.hinweis)) = '; ' || h.hinweis
            THEN left(e.zustand_notiz, -char_length('; ' || h.hinweis))
        ELSE replace(e.zustand_notiz, '; ' || h.hinweis || ' | ', ' | ')
    END
FROM herkunft h
WHERE e.id = h.id AND e.hinweis IS NULL;

ALTER TABLE buecher_exemplare ENABLE TRIGGER trg_exemplar_zugangsdatum;
ALTER TABLE buecher_exemplare ENABLE TRIGGER trg_buecher_exemplare_aktualisiert_am;
