-- =============================================================================
-- Migration 192: Eine Meldung zum Nachbuchen nennt keine Person
-- =============================================================================
-- Eine Meldung bleibt stehen, bis jemand sie quittiert, auch wenn die Person inzwischen gelöscht ist.
-- Scheiterte eine nachgebuchte Ausleihe, trug ihr Grund den Namen dessen, für den das Buch bereitlag,
-- oder den Freitext der Sperre. Neue Meldungen tragen beides nicht (service.meldungOhnePerson), hier
-- fällt es aus den vorhandenen. Was danach steht (Abholfach, Bescheid bei der Aufsicht), bleibt.
--
-- Ohne Messung: Beide Anweisungen treffen genau die Sätze, die das Programm schreibt, und lassen jeden
-- anderen Grund stehen. Idempotent: Der neue Satz trägt nichts mehr, was sie ersetzen.
-- =============================================================================

UPDATE nachbuch_meldungen
   SET grund = regexp_replace(grund,
       '^(Achtung: dieses Exemplar ist noch für) .*? reserviert(\. .*)?$',
       '\1 jemand anderen reserviert\2')
 WHERE grund LIKE 'Achtung: dieses Exemplar ist noch für % reserviert%';

UPDATE nachbuch_meldungen
   SET grund = regexp_replace(grund,
       '^(Die Ausleihe ist gesperrt(?:: Manuelle Sperre)?): .*?(\. (?:Vorgemerkt: |Das reservierte Exemplar |Die Forderung steht auf Bescheid ).*)?$',
       '\1\2')
 WHERE grund LIKE 'Die Ausleihe ist gesperrt: %'
   AND grund !~ '^Die Ausleihe ist gesperrt: ([0-9]+ unbezahlter? Schadensf[aä]lle? offen|[0-9]+ überfälliges? Medi(um|en) vorhanden|Ausleihlimit von |der Datensatz ist anonymisiert|Manuelle Sperre($|\. ))';
