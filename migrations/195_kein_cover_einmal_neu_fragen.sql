-- =============================================================================
-- Migration 195: Titel mit dem Vermerk „kein Cover“ fragt der Abgleich einmal neu
-- =============================================================================
-- Ein Cover, das ankam, sich aber nicht ablegen ließ, vermerkte der Abgleich als NOT_FOUND, und einen
-- Titel mit NOT_FOUND ohne Adresse fragt er nie wieder (repository.CoverAbgleichAuswahl). Durfte der
-- Server nicht in seinen Ordner schreiben, trägt so jeder Titel, dessen Cover ankam, den Vermerk. Heute
-- vermerkt der Abgleich diesen Fall als FAILED und fragt beim nächsten Lauf wieder
-- (service.CoverDienst.verarbeiteCover).
--
-- Welcher Vermerk von einem gesperrten Ordner stammt, steht nirgends. Darum fragt der Abgleich jeden
-- Titel mit NOT_FOUND ohne Adresse einmal neu; wer wirklich kein Cover hat, trägt danach wieder
-- NOT_FOUND. Ist der Ordner beim Lauf noch gesperrt, steht der Titel auf FAILED und kommt wieder dran,
-- sobald der Ordner frei ist. Ein Titel mit Adresse kommt ohnehin bei jedem Lauf dran. Der Abgleich
-- fragt zwei Titel je Sekunde; tausend Titel dauern einmalig rund acht Minuten.
--
-- Gemessen am Testserver am 04.12.2026, lesend: Kein Titel mit NOT_FOUND trägt dort eine Adresse; die
-- Anweisung trifft also jeden mit dem Vermerk.
-- =============================================================================

UPDATE buecher_titel
   SET cover_status = 'PENDING'
 WHERE cover_status = 'NOT_FOUND'
   AND COALESCE(cover_url, '') = '';
