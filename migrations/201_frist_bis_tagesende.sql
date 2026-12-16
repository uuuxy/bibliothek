-- =============================================================================
-- Migration 201: Ausleihen aus der bisherigen Bibliothekssoftware laufen bis zum Ende ihres Fristtags
-- =============================================================================
-- Die bisherige Bibliothekssoftware kennt von einer Frist nur den Tag. Die Übernahme schrieb ihn als Mitternacht UTC, das ist ein
-- oder zwei Uhr morgens an der Schule: Ein Buch, das heute zurück soll, stand schon heute auf der
-- Mahnliste und bekam einen Mahnbrief. Jede Frist des Programms endet um 23:59:59 in der Zone der
-- Schule (schulzeit.TagesEnde); neue Übernahmen halten sich daran, die laufenden Ausleihen einer
-- früheren bekommen es hier.
--
-- Der Tag bleibt der, den die Oberfläche zeigt. Eine zurückgegebene Ausleihe bleibt, wie sie ist: Ihre
-- Frist mahnt niemanden mehr, und bei einer früheren aus der bisherigen Bibliothekssoftware steht sie auf der Rückgabe.
--
-- Ohne Messung: Jede Frist behält ihren Tag, gleich wie viele es sind, und eine andere Uhrzeit als
-- 23:59:59 schreibt an einer laufenden Ausleihe nur die Übernahme.
-- Idempotent: Danach endet jede laufende Frist am Tagesende.
-- =============================================================================

UPDATE ausleihen
   SET rueckgabe_frist = ((rueckgabe_frist AT TIME ZONE 'Europe/Berlin')::date + TIME '23:59:59')
                         AT TIME ZONE 'Europe/Berlin'
 WHERE rueckgabe_am IS NULL
   AND (rueckgabe_frist AT TIME ZONE 'Europe/Berlin')::time <> TIME '23:59:59';
