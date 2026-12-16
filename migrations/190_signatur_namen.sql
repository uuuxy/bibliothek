-- Eine Signatur bekommt einen Namen: „Kri“ heißt „Krimi“. Welche Signaturen es gibt, sagen weiter
-- die Titel (buecher_titel.signatur); hier steht, was eine Regaladresse bedeutet. Ein Eintrag ohne
-- Titel ist eine Signatur, die jemand angelegt hat, bevor das erste Buch sie trägt.
CREATE TABLE IF NOT EXISTS signatur_namen (
    -- Die Regaladresse, der Teil der Aufschrift vor „ / “.
    signatur TEXT PRIMARY KEY
        CONSTRAINT chk_signatur_namen_signatur
        CHECK (signatur = btrim(signatur) AND signatur <> '' AND position(' / ' IN signatur) = 0),
    name TEXT NOT NULL
        CONSTRAINT chk_signatur_namen_name CHECK (name = btrim(name) AND name <> '')
);

COMMENT ON TABLE signatur_namen IS
    'Was eine Regaladresse bedeutet; ohne Titel eine angelegte Signatur, die noch kein Buch trägt.';

-- Wo die Übernahme aus der bisherigen Bibliothekssoftware schon lief, stehen die Namen in den Altdaten (Systematik_UG: KurzBez,
-- Untergruppe) und kommen von dort. Danach schreibt sie die Übernahme selbst
-- (internal/altsoftware/schreiber_signaturen.go); schreiber_signaturen_pg_test.go hält beide aneinander.
--
-- Ohne Messung: Die Tabelle ist neu, und vorhandene Daten bleiben unverändert. Gelesen ist der Nachtrag
-- am lokalen Stack mit einer vollständigen Übernahme: Jede Zeile mit Kürzel und Namen kommt an.
WITH feld AS (
    -- Ein Feld der CSV und das Zeichen dahinter: in Anführungszeichen, sonst bis Komma oder Zeilenende.
    SELECT a.teil, f.nr, f.treffer[1] AS roh, f.treffer[2] AS ende
    FROM altdaten a
    CROSS JOIN LATERAL regexp_matches(a.inhalt, '("(?:[^"]|"")*"|[^,\n]*)(,|\n|$)', 'g')
        WITH ORDINALITY AS f(treffer, nr)
    WHERE a.tabelle = 'Systematik_UG'
), zelle AS (
    SELECT teil, nr,
           count(*) FILTER (WHERE ende = E'\n')
               OVER (PARTITION BY teil ORDER BY nr ROWS BETWEEN UNBOUNDED PRECEDING AND 1 PRECEDING) AS zeile,
           CASE WHEN left(roh, 1) = '"' THEN replace(substr(roh, 2, length(roh) - 2), '""', '"') ELSE roh END AS wert
    FROM feld
), spalte AS (
    SELECT teil, zeile, wert, row_number() OVER (PARTITION BY teil, zeile ORDER BY nr) AS nummer FROM zelle
), satz AS (
    SELECT s.teil, s.zeile,
           btrim(max(s.wert) FILTER (WHERE k.wert = 'KurzBez')) AS kuerzel,
           btrim(max(s.wert) FILTER (WHERE k.wert = 'Untergruppe')) AS name
    FROM spalte s
    JOIN spalte k ON k.teil = s.teil AND k.zeile = 0 AND k.nummer = s.nummer
    WHERE s.zeile > 0
    GROUP BY s.teil, s.zeile
), gruppe AS (
    -- Dasselbe Kürzel zweimal: Es gilt der erste Eintrag.
    SELECT DISTINCT ON (kuerzel) kuerzel, name, teil, zeile
    FROM satz
    WHERE kuerzel <> '' AND name <> '' AND position(' / ' IN kuerzel) = 0
    ORDER BY kuerzel, teil, zeile
), am_buch AS (
    SELECT DISTINCT btrim(split_part(btrim(signatur), ' / ', 1)) AS signatur
    FROM buecher_titel
    WHERE btrim(coalesce(signatur, '')) <> ''
), ziel AS (
    -- Steht das Kürzel an den Büchern nur in anderer Groß- und Kleinschreibung, gilt die der Bücher.
    SELECT coalesce(
               (SELECT b.signatur FROM am_buch b WHERE b.signatur = g.kuerzel),
               (SELECT min(b.signatur COLLATE "C") FROM am_buch b WHERE lower(b.signatur) = lower(g.kuerzel)),
               g.kuerzel) AS signatur,
           g.kuerzel, g.name, g.teil, g.zeile
    FROM gruppe g
)
INSERT INTO signatur_namen (signatur, name)
SELECT DISTINCT ON (signatur) signatur, name
FROM ziel
ORDER BY signatur, (kuerzel = signatur) DESC, teil, zeile
ON CONFLICT (signatur) DO NOTHING;
