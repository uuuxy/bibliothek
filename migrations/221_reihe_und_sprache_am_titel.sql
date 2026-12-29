-- =============================================================================
-- Migration 221: Reihe und Sprache am Titel
-- =============================================================================
-- „Königs Erläuterungen“ und „türkisch“ fand die Titelsuche nur, wo das Wort im Titel, im Fach oder in
-- einem Schlagwort stand. Die Übernahme aus der bisherigen Bibliothekssoftware brachte Reihe und Sprache
-- jedes Titels mit, speicherte sie aber nur bei der Herkunft (erweiterte_eigenschaften->>
-- 'altsoftware_reihe' und 'altsoftware_sprache', so benannt seit Migration 211). Von dort kommen sie hier
-- in eigene Spalten; der Wortlaut bei der Herkunft bleibt.
--
-- Beide Felder bringt die Datenbank an jeder Tür in ihre Form, wie Titel und Verlag
-- (trg_titel_text_normalform). Leer wird NULL und heißt: unbekannt. Eine Sprache beginnt groß, mehrere
-- trennt ein Komma: „deutsch-französisch“ wird „Deutsch, Französisch“ (sprachen_normalform).
--
-- suchtext trägt dazu die Reihe und die Sprachen außer Deutsch (fremdsprachen): Fast jeder Titel ist
-- deutsch, und „deutsch“ fände sonst das ganze Haus statt der Bücher zum Fach.
--
-- Der Abgleich mit der DNB ergänzt jetzt auch Titel ohne Sprache (internal/repository/titel_angaben.go).
-- Wen er wegen eines anderen Felds schon gefragt hat, den fragt er deshalb noch einmal: Reihe und Sprache
-- nahm er damals nicht mit.
--
-- aktualisiert_am bleibt, wie es ist: Am Titel hat niemand gearbeitet.
--
-- Ohne Messung: Der Wortlaut jeder Reihe und Sprache steht unverändert bei der Herkunft; die Anweisungen
-- füllen nur leere Felder, gleich wie viele Titel es sind.
--
-- Idempotent: Ein Titel, der eine Reihe oder Sprache trägt, behält sie.
-- =============================================================================

ALTER TABLE buecher_titel ADD COLUMN IF NOT EXISTS reihe VARCHAR(255);
ALTER TABLE buecher_titel ADD COLUMN IF NOT EXISTS sprache VARCHAR(255);

COMMENT ON COLUMN buecher_titel.reihe IS
    'Reihe, in der der Titel erschienen ist („Königs Erläuterungen“), ohne Bandzählung. NULL = unbekannt '
    'oder keine (Migration 221).';
COMMENT ON COLUMN buecher_titel.sprache IS
    'Sprache des Textes in der Form von sprachen_normalform („Deutsch, Französisch“). NULL = unbekannt '
    '(Migration 221).';

-- Der Bindestrich trennt nur nach einem ganzen Namen auf „sch“ („deutsch-englisch“); „Serbo-Kroatisch“
-- bleibt eine Sprache.
CREATE OR REPLACE FUNCTION sprachen_normalform(roh text)
RETURNS text LANGUAGE sql IMMUTABLE STRICT AS $$
    SELECT string_agg(name, ', ' ORDER BY nr)
    FROM (SELECT upper(left(wort, 1)) || substr(wort, 2) AS name, min(nr) AS nr
          FROM regexp_split_to_table(titeltext_normalform(roh),
              '\s*[,;/+]\s*|(?<=sch)\s*-\s*|\s+und\s+') WITH ORDINALITY AS t(wort, nr)
          WHERE wort <> ''
          GROUP BY name) AS sprachen
$$;

CREATE OR REPLACE FUNCTION fremdsprachen(sprache text)
RETURNS text LANGUAGE sql IMMUTABLE PARALLEL SAFE AS $$
    SELECT array_to_string(array_remove(string_to_array(coalesce(sprache, ''), ', '), 'Deutsch'), ', ')
$$;

CREATE OR REPLACE FUNCTION titel_text_in_normalform()
RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    NEW.titel := titeltext_normalform(NEW.titel);
    NEW.untertitel := titeltext_normalform(NEW.untertitel);
    NEW.autor := titeltext_normalform(NEW.autor);
    NEW.verlag := titeltext_normalform(NEW.verlag);
    NEW.reihe := nullif(titeltext_normalform(NEW.reihe), '');
    NEW.sprache := sprachen_normalform(NEW.sprache);
    RETURN NEW;
END $$;

DROP TRIGGER IF EXISTS trg_titel_text_normalform ON buecher_titel;
CREATE TRIGGER trg_titel_text_normalform
BEFORE INSERT OR UPDATE OF titel, untertitel, autor, verlag, reihe, sprache ON buecher_titel
FOR EACH ROW EXECUTE FUNCTION titel_text_in_normalform();

ALTER TABLE buecher_titel ALTER COLUMN suchtext SET EXPRESSION AS (
    suchnorm(coalesce(titel, '')) || E'\n' ||
    suchnorm(coalesce(autor, '')) || E'\n' ||
    suchnorm(coalesce(subject, '')) || E'\n' ||
    suchnorm(coalesce(signatur, '')) || E'\n' ||
    suchnorm(coalesce(reihe, '')) || E'\n' ||
    suchnorm(fremdsprachen(sprache))
);

ALTER TABLE buecher_titel DISABLE TRIGGER trg_buecher_titel_aktualisiert_am;

-- Gekürzt wird vor dem Schreiben: Ein Wert über der Breite der Spalte bräche das Update ab. Die Form der
-- Sprachen kann länger sein als ihr Wortlaut, ein Bindestrich wird Komma und Leerzeichen.
UPDATE buecher_titel
   SET reihe = coalesce(reihe, left(erweiterte_eigenschaften->>'altsoftware_reihe', 255)),
       sprache = coalesce(sprache, left(erweiterte_eigenschaften->>'altsoftware_sprache', 120))
 WHERE (reihe IS NULL AND btrim(erweiterte_eigenschaften->>'altsoftware_reihe') <> '')
    OR (sprache IS NULL AND btrim(erweiterte_eigenschaften->>'altsoftware_sprache') <> '');

UPDATE buecher_titel
   SET angaben_abgleich_isbn = NULL
 WHERE sprache IS NULL AND angaben_abgleich_isbn IS NOT NULL;

ALTER TABLE buecher_titel ENABLE TRIGGER trg_buecher_titel_aktualisiert_am;
