-- Eine Inventur nach Signatur erfasst genau die Bücher einer Signatur („Eng“) oder, wenn es die
-- Eingabe als Signatur nicht gibt, alle, die so beginnen („LMF“). Was gilt, entscheidet der Start und
-- steht am Lauf: Ein Buch, das währenddessen angelegt oder umgezogen wird, ändert den Bereich nicht.
-- Läufe von vorher behalten den Bereich, mit dem sie begonnen haben.
ALTER TABLE inventur_sessions ADD COLUMN IF NOT EXISTS scope_genau BOOLEAN NOT NULL DEFAULT false;
