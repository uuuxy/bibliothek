-- =============================================================================
-- Migration 202: Die Bezeichnung einer Inventur hat keine Höchstlänge
-- =============================================================================
-- scope_label nennt den Bereich einer Inventur: „Signatur …“ oder „… · Kl. 5“. Signatur und Fach fassen
-- 255 Zeichen (buecher_titel.signatur, systematik_kategorien.bezeichnung), und so viele fasste auch die
-- Bezeichnung, die sie um ein Wort verlängert: Mit einem langen Fach oder einer langen Signatur startete die
-- Inventur nicht. TEXT wie die übrigen Spalten des Bereichs (scope_signatur, scope_subject).
--
-- Ohne Messung: Die Anweisung ändert keinen Wert. Idempotent: TEXT bleibt TEXT.
-- =============================================================================

ALTER TABLE inventur_sessions ALTER COLUMN scope_label TYPE TEXT;
-- Die Vorgabe behielte sonst den alten Typ (''::character varying) und unterschiede sich von schema.sql.
ALTER TABLE inventur_sessions ALTER COLUMN scope_label SET DEFAULT '';
