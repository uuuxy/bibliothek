# Invarianten-Katalog

**Zweck:** Eine einzige Quelle der Wahrheit dafür, _was im System immer wahr sein muss_ — und
auf welcher Ebene das heute durchgesetzt wird. Der Katalog ist die Grundlage für DB-Constraints,
Tests und Code-Reviews. Er wird gepflegt, nicht einmalig geschrieben.

**Methode — die entscheidende Frage je Invariante ist nicht „testen wir sie?", sondern
„auf welcher Ebene ist sie durchgesetzt?":**

| Ebene       | Bedeutung                             | Umgehbar?                                               |
| ----------- | ------------------------------------- | ------------------------------------------------------- |
| 🟢 **DB**   | CHECK / UNIQUE / FK / Enum / NOT NULL | Nein — strukturell unmöglich                            |
| 🟡 **Code** | Go-Handler/Service-Logik              | Ja, sobald ein zweiter Schreibpfad die Prüfung auslässt |
| 🔴 **Doku** | nur im Kommentar/Konzept              | Ja — reine Hoffnung                                     |

Ziel ist, kritische Invarianten von 🔴/🟡 nach 🟢 zu schieben; die 🟢-Invarianten sind in
CI gegen echtes Postgres abgesichert. Stand: 2026-12-28

> **Fundstellen werden benannt, nicht gezählt.** Die Spalte nennt Constraint-, Index-
> und Spaltennamen — keine Zeilennummern: Eine Zeilennummer zeigt nach dem Wachstum der
> Datei auf etwas anderes als gemeint, und das fällt beim Lesen nicht auf.
> `docs/invarianten_fundstellen_test.go` prüft, dass jeder genannte Name in
> `schema.sql` wirklich existiert.
>
> **Migrationsnummern sind ebenfalls keine haltbare Fundstelle.** Sie existieren als Datei
> weiter, auch wenn eine spätere Migration ihr Werk zurücknimmt — eine Existenzprüfung
> bliebe also grün (Migration 066 ersetzte Spalte **und** Index aus 058,
> `ist_standard` → `ist_hauptlieferant`). Deshalb gilt auch hier: **das lebende Objekt beim Namen nennen**, dann trägt
> das Gate die Prüfung. Migrationsnummern nur als Zusatz zur Herkunft.

---

## 1. Ausleihe (`ausleihen`)

| Invariante                                                                                                                                                                                                                                                     | Durchsetzung                                                                              | Fundstelle                                                                     |
| -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------ |
| Höchstens **eine aktive** Ausleihe je Exemplar/Gerät                                                                                                                                                                                                           | 🟢 partieller Unique-Index                                                                | `uniq_ausleihen_aktiv_exemplar`, `uniq_ausleihen_aktiv_geraet`                 |
| **Ein Entleiher**: `ausleihen.schueler_id` zeigt auf genau einen Leser; NULL heißt anonymisiert (Migration 125)                                                                              | 🟢 Fremdschlüssel auf `leser`                                                             | `ausleihen_schueler_id_fkey`                                                   |
| Genau **ein Objekt** (Exemplar XOR Gerät)                                                                                                                                                                                                                      | 🟢 CHECK                                                                                  | `check_loan_item`                                                              |
| Rückgabe nie vor Ausleihe                                                                                                                                                                                                                                      | 🟢 CHECK                                                                                  | `check_return_date`                                                            |
| Ein Leser mit Sperre am Leser (von Hand oder vom Programm für Ehemalige) leiht nichts — an der Theke nur die Rückgabe, aufgehoben wird in der Akte; beim Lernmittel zählt nur die Sperre von Hand, auch bei der Verlängerung (Entscheidung 28.09.2026); ein anonymisierter Datensatz bekommt nichts; Kollegen werden nie gesperrt (Entscheidung 24.09.2026). Das gilt auch, wenn Sperre und Ausleihe zusammenfallen | 🟡 ein Prüfweg für Buch, Gerät und Nachbuchen, mit dem Stand unter der Sperre der Leserzeile (`SperreLeserzeile`); Einzelverlängerung, Verlängern im Schülerkonto und Frist von Hand fragen denselben, ebenso unter der Sperre der Leserzeile, Klassenverlängerung und LMF-Plan eine gemeinsame Bedingung + PG-Test je Regel, am Rückbau rot gesehen | `internal/service/ausleih_sperren.go` (`pruefeAusleihSperren`, `PruefeSperreAmLeser`, `pruefeSperrschalter`), `internal/api/theke/ausleihe.go` (`pruefeAusleihSperre`), `internal/repository/lmf_termine.go` (`sqlSchulbuchFristGehtMit`), `internal/service/ausleih_sperren_pg_test.go`, `internal/service/ausleihe_gegen_sperre_pg_test.go`, `internal/api/theke/frist_gegen_sperre_pg_test.go`, `internal/api/verlaengerung_sperre_schulbuch_pg_test.go` |
| Hinweise — unbezahlte Forderung aus jedem Topf und Überfällig-Automatik (≥ `UeberfaelligSperreAbMedien`) — halten Buch der Schülerbücherei und Gerät an, übergehbar mit `override_warnings`, im Protokoll erst, wenn die Ausleihe steht; ein Lernmittel kennt keine automatische Sperre (Antwort der Schule vom 22.09.2026). Das gilt auch, wenn an einem anderen Platz zugleich eine Forderung entsteht: Buch und Gerät prüfen die Hinweise unter der Sperre der Leserzeile | 🟡 PG-Test am Gerät, am Rückbau rot | `internal/service/ausleih_sperren.go` (`pruefeHinweise`, `protokolliereUebergangen`), `internal/service/geraet.go` (`leiheGeraetAus`), `internal/service/geraet_ausleihe_pg_test.go` |
| Ausleih-Limit `max_ausleihen_schueler` (LMF + eigene Rückgabe ausgenommen)                                                                                                                                                                                     | 🟡 Unit-Tests, Abdeckung 90 % (23.09.2026)                                                | `internal/service/ausleihe_am_leser.go` (`pruefeSchuelerAusleihlimit`), `ausleihe_am_leser_test.go` |
| Abholbereit reserviertes Exemplar geht nicht an Dritte                                                                                                                                                                                                         | 🟡 Unit-Tests, Abdeckung 90,9 % (23.09.2026)                                              | `internal/service/ausleihe_am_leser.go` (`pruefeVormerkungKonflikt`), `internal/repository/ausleihe_schranken.go` (`FindeVormerkungAmExemplar`), `internal/service/ausleihe_vormerkung_pg_test.go` |
| Das letzte Buch im Regal bekommt, wer es vorgemerkt hat: Warten vor dem Leser der offenen Akte mindestens so viele Schüler, die abholen dürfen, wie Exemplare im Regal stehen, leiht der Scan nicht aus, sondern legt das Buch für den Ersten zurück. Das Nachbuchen bucht trotzdem, das Buch ist schon aus dem Haus. Scannen zwei Arbeitsplätze im selben Augenblick die letzten beiden, während einer wartet, gehen beide hinaus, und er bekommt das nächste | 🟡 `IstFuerAndereVorgemerkt` vor jeder Ausleihe unter der Sperre des Exemplars + PG-Test je Fall; keine Sperre über den ganzen Titel | `internal/service/ausleihe_am_leser.go` (`verarbeiteFreiesAmLeser`), `internal/service/rueckgabe_freies_buch_pg_test.go`, `internal/repository/vormerkung_im_regal_pg_test.go`, `internal/api/theke/vormerkungen_zuruecklegen_pg_test.go` |
| Doppel-Scan desselben Exemplars → sauberer Konflikt (409 statt 500)                                                                                                                                                                                            | 🟢 Unique-Index + 🟡 `deuteAnlegeFehler`, Abdeckung 100 % (23.09.2026)                      | `internal/service/ausleihe_faelle.go` (`deuteAnlegeFehler`)                 |
| **Sperrreihenfolge** Schüler → Ausleihe → Exemplar: Wer Zeilen sperrt, sperrt zuerst die Zeile des Lesers (`leser`), dann `ausleihen`, dann `buecher_exemplare` — Online-Scan und Nachbuchen gleich, sonst verklemmen sie sich gegeneinander. Die Datenbank selbst hält sie nicht: Der Rückgabe-Trigger (Migration 137) sperrt die Leserzeile des Ausleihers NACH der Ausleihe. Geben zwei Kinder an zwei Theken zugleich je das Buch des anderen ab, bricht Postgres eine der beiden Transaktionen ab (40P01). Entschieden am 24.09.2026: bleibt so. Die Theke meldet den Fehler, erneutes Scannen bucht, das Nachbuchen holt es in der nächsten Runde nach; Abhilfe und Anlass stehen unter den bekannten Grenzen ([ARCHITEKTUR.md](ARCHITEKTUR.md) 11.5) | 🟡 Konvention der Schreibpfade; der Rückgabe-Trigger hält sie nicht, ein Gate gibt es nicht | `internal/service/ausleihe_am_leser.go` (`zaehleAktiveSchuelerAusleihen`), `internal/service/nachbuchen.go`, `internal/repository/ausleihe_zeilensperren.go` (`SperreLeserzeile`, `SperreExemplarzeile`), `internal/repository/ausleihe.go` (`AusleihAbfragen.SperreOffene`, `StempleBewegungZum`), `trg_leser_stempel_rueckgabe`, `internal/repository/raster_2309_pg_test.go` |
| **Ausgesondert und verliehen schließen sich aus, auch im selben Augenblick:** Der Scan sperrt die Exemplarzeile nach Leser und Ausleihe und liest ihren Stand darunter neu; ist das Exemplar inzwischen ausgesondert oder gesperrt, entsteht keine Ausleihe, und der nächste Scan holt es zurück. Beim Gerät ebenso (`sperreUndPruefeGeraet`). Wer mit der Bedingung „nicht verliehen“ aussondert oder sperrt (Buchakte, Titel löschen mit Grund, Bestandskorrektur, Abschluss der Inventur, Schadensmeldung an einer beendeten Ausleihe, beim Buch wie beim Gerät), sperrt die Zeilen vorher und fragt in einer eigenen Anweisung: Wartet ein UPDATE auf eine Zeile, prüft Postgres danach nur die Zeile neu, nicht die Ausleihen. Beim Abschluss der Inventur reicht der Stempel der Zeile (`letzte_bewegung_am`) dafür nicht: Eine nachgebuchte Ausleihe trägt den Zeitpunkt ihres Scans, und der kann vor dem Beginn liegen (`TestSchliesseLaufAb_LaesstNachgebuchteAusleiheStehen`). Die Bestandskorrektur sondert nur freie Exemplare aus, eins im Abholfach zuletzt (`TestBestand_SondertZuerstAusDemRegalAus`); reichen sie nicht, lehnt sie ab (409, `BestandVerliehen`) und nennt die Zahl der verliehenen, denn verliehene gehen nur angekreuzt mit (wie bei Titel löschen). Ein gesperrtes oder ausgesondertes verliehenes Buch nimmt der Scan zurück wie ein Gerät | 🟡 Sperre + PG-Tests in beiden Reihenfolgen, am Rückbau rot | `internal/service/ausleihe_am_leser.go` (`sperreUndPruefeExemplar`), `internal/repository/exemplar_aussondern.go` (`sperreExemplareDerTitel`, `SondereExemplarAus`), `internal/repository/titel_loeschen.go`, `internal/repository/titel_bestand.go` (`gleicheExemplareAn`), `internal/repository/inventurlauf_abschluss.go` (`SchliesseLaufAb`), `internal/service/ausleihe_gegen_aussondern_pg_test.go`, `internal/repository/aussondern_gegen_ausleihe_pg_test.go`, `internal/repository/schaden_melden.go` (`sperreSchadensGegenstand`), `internal/repository/schaden_melden_ausleihe_pg_test.go`, `internal/service/geraet_ausleihe_pg_test.go` |
| Jede Bewegung eines Exemplars (Ausleihe, Rückgabe, Rückholen, Aussonderung, Reaktivierung, jeder Wechsel von `ist_ausleihbar`, das Zurücklegen aus dem Regal, die Freigabe aus dem Abholfach und das Zurückstellen ins Regal, die nachgeschickte Rückgabe eines freien Buchs) setzt `letzte_bewegung_am`, und der Stempel läuft nie rückwärts (auch nicht mit früherem Scan-Zeitpunkt oder aus einer früher begonnenen Transaktion); jede Ausleihe trägt `erfasst_am` (Scan-Zeitpunkt, höchstens Serverzeit) | 🟢 Zustandswechsel des Exemplars: Trigger (Migration 132), der einen vom Schreiber gesetzten Stempel stehen lässt; 🟡 Ausleihe und Rückgabe: von den Schreibern gesetzt (`sqlStempelVor`), PG-Test je Bewegung und für beide Rückwärts-Wege | `migrations/116_bewegungsstempel.sql`, `migrations/132_bewegungsstempel_bei_zustandswechsel.sql`, `internal/repository/ausleihe.go`, `internal/repository/bewegungsstempel_pg_test.go`  |
| Ein Idempotenz-Schlüssel der Theke wird genau einmal gebucht — online oder beim Nachbuchen: Die Nachbuch-Tür liest, was unter dem Schlüssel steht (nichts → buchen und Ergebnis ablegen; Reservierung → „wiederholen"; eigenes Ergebnis → dasselbe zurück; Online-Ausleihe/-Rückgabe, Rückkehr eines Verlusts oder ein Buch fürs Abholfach → „bereits_gebucht", mit dem Hinweis, den die Theke nie sah; nur Fremdrückgabe → Ausleihe ab der Rückgabe nachholen, Wächter entscheidet) und übernimmt eine Online-Antwort nur, wenn sie genau die gelesene ist; Scan-Zeitpunkte werden um den gemessenen Uhrversatz des Rechners umgerechnet | 🟡 Code + PG-Tests je Fall, Rückbau-Proben | `internal/api/theke/nachbuchen_schluessel.go`, `internal/api/theke/nachbuchen_schluessel_pg_test.go`, `internal/api/theke/nachbuchen_uhr_pg_test.go`, `internal/repository/idempotenz.go` (`UebernimmIdempotenzAntwort`) |
| `nachbuch_meldungen` (Migration 117): Ergebnis ist eines von sieben Wörtern; ein Schlüssel = eine Meldung; quittierte fallen nach der Lesehistorie-Frist, höchstens 30 Tage; offene haben keine Frist, der Wächter nennt sie nach 14 Tagen; Personenspalten wandern beim Zusammenführen und werden getilgt; der Grund nennt weder einen Namen noch den Freitext einer Sperre | 🟢 CHECK + UNIQUE; 🟡 Löschjob und Wächter aus EINEM Prädikat; 🟡 PG-Tests zum Grund | `chk_nachbuch_ergebnis`, `uniq_nachbuch_meldungen_schluessel`, `internal/repository/loeschfristen.go` (`praedikatNachbuchMeldungen`), `internal/service/fehler.go` (`meldungOhnePerson`), `internal/service/nachbuchen_abweisungen_pg_test.go` |
| Leser, die keine Schüler sind (`art` ≠ `schueler`): Dauerleihe (`ist_handapparat`) mit gespeicherter Frist von einem Jahr; für sie gelten weder Ausleih-Limit noch Sperrprüfung — auch am Gerät —, und die Überfällig-Zählung lässt Dauerleihen aus (Entscheidung 16.09.2026)    | 🟡 Unit-Tests, Abdeckung 93,8 % (23.09.2026)                                              | `internal/service/ausleih_vorgang.go` (`ladeVorgang`), `ausleih_sperren.go` (`istKollegium`), `internal/repository/ueberfaellige_ausleihen.go` (`ZaehleUeberfaelligeAusleihen`), `ausleihe_faelle.go` (`legeAusleiheAn`) |
| Eine Frist nach Tagen (Buch, Medium, Gerät, Verlängerung, Abholfrist einer Vormerkung) endet an einem Schultag: Fällt sie auf ein Wochenende, einen Feiertag Hessens oder in die Ferien, gilt der nächste Schultag. Stichtage (Lernmittel, LMF-Plan, Ferien-Leseclub), von Hand gesetzte Fristen und die Jahresfrist der Dauerleihe rücken nicht (Entscheidung 24.09.2026, Abholfrist 28.09.2026) | 🟡 eine Rechnung für alle fünf + Unit- und PG-Tests mit fester Uhr | `internal/pkg/lmfplan/tagesfrist.go` (`Ferientabelle.Tagesfrist`), `internal/repository/vormerkung_abholfrist.go` (`Abholfrist`), `internal/pkg/lmfplan/uebrige_ferien.go` |
| Herbst-, Weihnachts- und Osterferien Hessen reichen mindestens zwei Jahre voraus | 🟡 Selbstprüfung „Ferien für Leihfristen" + Horizont-Test (rot ab Januar 2029) | `internal/pkg/lmfplan/uebrige_ferien.go` |
| Jede Änderung an einer laufenden Ausleihe geht an alle Arbeitsplätze: nach dem Commit, ohne Namen und ohne Buch, und jede offene Akte lädt je Vorgang einmal (FACHKONZEPT 2.4); wo nichts geschrieben wurde, geht nichts hinaus | 🟡 Code; `pruefung/live_signal_ratsche_test.go` hält jede Route am Aufrufgraphen, `internal/api/rundruf_laufende_ausleihe_pg_test.go` Empfänger und Anzahl, die Rundruf-Tests der Theke, des Nachbuchens und der Inventur die eine Meldung bei einem Wartenden | `internal/api/tuer/tuer.go`, MeldeAusleihAenderung und SendeThekenEreignis |
| **Mahnstufe steigt NUR beim Druck der Mahnbriefe aus der Auswahl** („Mahnbriefe drucken"), NIE beim Mail-Versand oder beim Ausdruck der Liste („Liste drucken"). Der Druck zählt und liest die Briefe in DERSELBEN Tx (Papier == DB) nach derselben Bedingung: das offene Buch eines Schülers außerhalb des Papierkorbs, dessen Frist abgelaufen ist. Eine Ausleihe steigt höchstens einmal je Kalendertag der Schule; ein zweiter Druck am selben Tag liefert den Brief und zählt nicht | 🟡 nur `ErhoeheMahnstufe` erhöht `mahnstufe`, gerufen vom Druck in `internal/api/mahnwesen/mahnbriefe.go`; alle Mail-Pfade bewusst nicht; PG-Tests am Router (`TestMahnbriefDruck_NurMitAbgelaufenerFrist`) und an der Tür (`TestMahnbriefeDrucken_NurOffeneHochzaehlen`) | `internal/api/mahnwesen/mahnbriefe.go`, `internal/repository/mahnbriefe.go` (`ErhoeheMahnstufe`, `sqlMahnbriefe`, `LadeMahnbriefe`), `internal/api/mahnwesen/mahnlisten_versand.go`, `internal/api/mahnwesen/mahnwesen_mail.go` |
| **Mahnliste geht an die Klassenleitung, nie an Schüler** — je Klasse eine Mail an genau eine Adresse (kein TO/CC über mehrere Betroffene)                                                                                                                      | 🟡 `versendeKlassenMahnungen` überspringt Klassen ohne hinterlegte Adresse; getestet      | `internal/api/mahnwesen/mahnlisten_versand.go`, `internal/api/mahnwesen/mahnlisten_versand_test.go`                |
| **Ein Ehemaliger geht an keine Klassenleitung.** Die Mahnliste führt Ehemalige als eigene Gruppe, gleich welche Klasse sie zuletzt trugen; der Mahnlauf lässt die Gruppe fallen, auch ausdrücklich gewählt und mit eigener Adresse, und die Mahnliste einer Klasse nennt nur ihre heutigen Schüler | 🟡 Test am Router mit LUSD-Markierung, Versetzung, Mail und Druck; fünf Rückbauten rot | `internal/repository/mahnwesen_ueberfaellige.go`, `internal/api/mahnwesen/mahnlisten_versand.go`, `internal/api/mahnwesen/mahnwesen_mail.go`, `internal/api/mahnwesen/mahnwesen_ehemalige_pg_test.go` |
| **Als Klassenleitung trägt der LUSD-Import nur eine Adresse ein, die eindeutig passt:** die des einzigen aktiven Kontos der Schule auf der strengsten Stufe, auf der überhaupt ein Konto zum Namen passt, auch ein inaktives. Passen dort Konten mit verschiedenen Namen, bekommt es keins. Sonst bleibt der Eintrag, den es gibt; einer, der sicher einer anderen Lehrkraft gehört, entfällt | 🟡 Fallreihen zur Namenssuche und PG-Tests über die Route, jede Regel am Rückbau rot | `internal/adressabgleich/namenssuche.go`, `internal/adressabgleich/namenssuche_test.go`, `internal/lusd/klassenleitungen.go`, `internal/api/leser/lusd_klassenleitungen_pg_test.go` |
| **Massenversand-Auswahl: leer heißt niemand, nicht alle.** Fehlt das Feld `klassen` oder ist es leer, antwortet die Tür 400; eine Auswahl „alle“ gibt es nicht                                                                                                 | 🟡 `leseKlassenVersandAnfrage` liest streng; Test an beiden Türen und am Router          | `internal/api/mahnwesen/klassenversand.go`                                                       |
| **`override_email` ist die einzige Abweichung** von „jede Lehrkraft nur die eigene Klasse": Ein Empfänger sieht dann mehrere Klassen (Vertretung/Sekretariat). Weiterhin eine Mail je Klasse, kein Sammel-PDF — und die Adresse steht im Klartext im Audit-Log | 🟡 Handler + `protokolliereKlassenVersand` (zwei Einträge: Absicht vor, Ergebnis nach Versand) | `internal/api/mahnwesen/mahnlisten_versand.go`, `internal/api/mahnwesen/klassenversand.go`, `frontend/src/lib/components/mahnwesen/Mahnwesen.svelte` |

**Bewertung:** Sehr robust. Die datenkritischen Invarianten sind bereits auf DB-Ebene. Die
Geschäftsregeln (Sperre/Limit/Overdue) liegen bewusst im Code (brauchen Kontext + Override) —
Risiko nur, falls je ein _zweiter_ Checkout-Pfad entsteht, der die Validierung nicht aufruft.

---

## 2. Leser (`leser`) und die Sicht `schueler`

Seit Migration 124 heißt die Tabelle `leser` und führt ALLE Leser; `schueler` ist eine
Sicht darauf (`WHERE art = 'schueler'`, `WITH CHECK OPTION`). Wer wirklich nur Schüler
meint — Klassenlisten, Mahnlauf, LUSD, Versetzung, Abgänger —, liest die Sicht und behält
seine Bedeutung, ohne angefasst zu werden. Wer den Menschen vor sich meint, liest die
Tabelle.

| Invariante                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | Durchsetzung                                                                                                                                   | Fundstelle                                                                                                    |
| --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------- |
| **Die Tabelle für Leser, die Sicht für Schüler.** Theke, Leserdatei, Akte, Ausweis- und Etikettendruck, Sperre und Passbild lesen `leser`; alles, was wirklich Schüler meint, die Sicht. Eine Abfrage, die die falsche Seite wählt, ist entweder ein Kollege in einer Klassenliste oder ein Kollege, den es für die Theke nicht gibt | 🟡 an jeder Fundstelle begründet + PG-Tests je Weg | `internal/repository/leser_suche.go`, `internal/repository/leser_liste.go`, `internal/repository/leser_etiketten.go`, `internal/api/leser/leserakte.go`, `internal/api/leser/leser_sperre.go`, `internal/api/leser/foto.go`, `internal/api/leser/leserdatei_pg_test.go` |
| Barcode eindeutig **unter aktiven** (Soft-Delete gibt ihn für die Eingabe von Hand frei; das Programm vergibt ihn nie wieder, Migration 146). **Nullbar seit Migration 123**: Ein Kollege hat erst eine Nummer, wenn eine vergeben ist — die Pflicht gilt gepaart an der Art | 🟢 partieller Unique-Index + `chk_leser_schueler_pflichtfelder` | `leser.barcode_id`, `uniq_schueler_barcode_active` |
| Ausweisnummer eindeutig **über alle Leser** — Schüler wie Kollegium; die Theke sucht bei jeder Nummer unter allen, gelöschte Leser geben die Nummer für die Eingabe von Hand frei (das Programm vergibt sie nicht wieder, nächste Zeile). Seit Migration 125 stehen alle Leser in einer Tabelle; der Trigger aus Migration 118 ist damit entfallen, die Zusage blieb | 🟢 partieller Unique-Index + PG-Tests über Datenbank und Handler | `uniq_schueler_barcode_active`, `internal/db/bedingung_ausweis_ueber_personen_pg_test.go`, `internal/api/ausweis_ueber_personen_pg_test.go` |
| **Eine A-Nummer vergibt das Programm nur einmal** — der Generator (`ausweis_nummer_start`) und die Ersatzvergabe der Übernahme aus der bisherigen Bibliothekssoftware, auch nachdem die Nummer verschwunden ist: endgültig gelöscht, anonymisiert, zusammengeführt, geleert, umgeschrieben. Von Hand bleibt sie eintragbar | 🟢 Tabelle `ausweisnummern_ausgeschieden` + Trigger an `leser` + PG-Tests je Weg | `trg_leser_ausweisnummer_ausgeschieden`, `internal/repository/ausweisnummer_kommt_nie_wieder_pg_test.go`, `internal/altsoftware/schreiber_personen_pg_test.go` (TestErsatznummerKommtNieWieder) |
| Name + Geburtsdatum eindeutig **unter Schülern** — in der Normalform `suchnorm` wie der LUSD-Schlüssel (Migration 108), **nur bei bekanntem Geburtsdatum** (sonst wären namensgleiche Schüler ohne Datum Duplikate: Zwillings-Blockade, Migration 048). Eine Person im Kollegium zählt nicht mit: Der Abgleich sieht sie nicht, und als neuer Schüler in der Datei hielte sie den ganzen Import auf (Migration 219) | 🟢 partieller Unique-Index + PG-Test über die Tür des Imports | `unique_schueler_name_gebdatum`, `internal/api/leser/lusd_kollege_und_schueler_pg_test.go` |
| **LUSD-Namensschlüssel = Normalform `suchnorm`** (Go-Zwilling `repository.suchnorm` ≡ SQL): Müller ≡ Mueller ≡ MÜLLER; ein doppelt belegter Schlüssel gilt als mehrdeutig, sobald eine Zeile der Datei ihn trägt, und wird nicht angefasst — weder Zuordnung noch Abgang                                                                                                                                                                                                                           | 🟢 Paritätstest (Korpus + Zeichen-Durchlauf) und Import-PG-Test                                                                                | `internal/repository/suchnorm.go`, `suchnorm_pg_test.go`, `internal/api/leser/lusd_namensschluessel_umlaut_pg_test.go`          |
| **Die Umbenennungs-Paarung ist nie enger als der LUSD-Schlüssel:** Was der Schlüssel für denselben Namensteil hält (García ≡ Garcia, Müller ≡ Muller), gilt auch ihr als gleich; dazu nimmt sie Bindestrich, Leerzeichen und Punkt weg und lässt einen zweiten Vornamen fehlen | 🟢 baut auf `repository.NamensteilNorm` auf, Test über Namenspaare | `internal/lusd/paarung.go` (`normierterName`), `internal/lusd/paarung_test.go` (TestIstNamensteilGleich_WeiterAlsDerSchluessel) |
| LUSD-ID eindeutig **unter aktiven** (Soft-Delete gibt sie frei)                                                                                                                                                                                                                                                                                                                                                                                                                         | 🟢 partieller Unique-Index                                                                                                                     | `uniq_schueler_lusd_id_active`                                                                                |
| **Klasse, Abgangsjahr und Ausweis sind Pflicht — für einen SCHÜLER.** Die Pflicht ist seit Migration 123 nicht aufgegeben, sondern an die Art GEPAART: Ein Schüler ohne Klasse fällt aus jeder Klassenliste und jeder Mahnung, ein Kollege mit Klasse stünde im LUSD-Abgleich. Der Anlege-Handler prüft dieselbe Paarung, nicht die einzelnen Werte; die Akte (`PATCH /api/schueler/{id}`) weist Klasse und LUSD-ID an einem Kollegen mit 400 ab, ein Abgangsjahr, solange er nicht als ehemalig markiert ist (`pruefeSchuelerfelder`) | 🟢 `chk_leser_schueler_pflichtfelder` + `pruefeLeserAngaben` + `pruefeSchuelerfelder` + PG-Tests | `migrations/123`, `internal/api/leser/leser_anlegen.go`, `internal/api/leser/leser_angaben.go`, `internal/api/leser/leser_anlegen_pg_test.go`, `internal/api/leser/leser_schuelerfelder.go`, `internal/api/leser/leser_schuelerfelder_pg_test.go` |
| **Gesperrt ⇒ Sperrgrund vorhanden** (kein grundloser „Zombie-Sperre"-Zustand; Personal sieht immer das _warum_). Automatische Sperr-Pfade setzen den Grund mit; `is_manually_blocked` läuft separat                                                                                                                                                                                                                                                                                     | 🟢 `chk_schueler_block_reason`                                                                                                                 | `schema.sql`, Migration 047, `internal/repository/lusd_import.go`, `internal/api/leser/schuljahreswechsel.go`                                |
| **[G1] Adress-/Kontaktdaten** aus LUSD importiert, Zweck Rechnung/Mahnung, bei Anonymisierung gelöscht                                                                                                                                                                                                                                                                                                                                                                                  | 🟢 **entschieden (B)** — Import + Löschung umgesetzt                                                                                           | `internal/repository/lusd_import.go`, `schueler.strasse`/`plz`/`ort`/`eltern_email`                                                |
| Bei der Anonymisierung fällt der **Freitext erledigter** Schadensfälle: die Beschreibung und der getippte Grund einer Stornierung, an der Forderung und im Eintrag `STORNIERUNG` des Protokolls; der Fall selbst (Betrag, Datum, bezahlt/storniert) bleibt als Beleg, eine **offene** Forderung behält ihre Begründung | 🟡 Statement in der EINEN Spurenliste + PG-Test in beide Richtungen; der Eintrag trägt die Kennung des Lesers | `internal/repository/spur_tilgung.go` (`spurTilgungen`), `internal/repository/schadensfall_freitext_tilgung_pg_test.go`, `internal/api/schaden/stornierungsgrund_tilgung_pg_test.go` |
| Neben der Kennung eines Lesers (`schueler_id`) überlebt im Protokoll **kein Wert seiner Leserzeile und kein Freitext über ihn** die Anonymisierung; jeder Schlüssel daneben ist als getilgt oder bleibt eingeordnet | 🟡 eine Schlüsselliste für beide Protokolle + AST-Ratsche über jede Map mit `schueler_id` + PG-Tests | `internal/repository/protokoll_personenbezug.go`, `internal/repository/protokoll_personenbezug_test.go`, `internal/repository/titel_loeschspur_tilgung_pg_test.go`, `internal/api/leser/sperrgrund_tilgung_pg_test.go` |
| **LUSD-ID und Anonymisierung gibt es nur am Schüler;** „ehemalig“ (`ist_abgaenger`) gilt für jede Art. Einen Schüler stellen LUSD-Import und Versetzung um, einen Kollegen die Akte von Hand; er bleibt, bis ihn jemand löscht | 🟢 `chk_leser_lusd_anonymisierung_nur_schueler` + PG-Tests | Migration 216, `internal/repository/leser_ehemalig.go`, `internal/repository/leser_ehemalig_pg_test.go`, `internal/repository/kollegen_ehemalig_migration_pg_test.go` |
| **DSGVO-Retention-Kette schliesst** (Schüler)**:** Ehemalige mit offenen Vorgängen → gesperrt (Name bleibt); ohne Vorgänge → für die Karenzzeit (`abgaenger_karenz_tage`, Uhr = spätester von Abgang `abgaenger_seit` und letztem abgeschlossenem Vorgang `letzter_vorgang_am` — Rückgabe oder Schadensabschluss, seit Migration 137 am Leser gestempelt, weil die Lesehistorie-Befristung die Zuordnung der Ausleihe löst) gesperrt, dann anonymisiert; nach Rückgabe/Bezahlung → Karenz → anonymisiert → ab Stichjahr endgültig gelöscht (nur anonymisierte Zeilen; der Löschjob läuft nach der Anonymisierung). Import, Job und Wächter teilen das Prädikat | 🟡 `abgaenger_jahr` aufs Abgangsjahr + `PraedikatAnonymisierung(karenz, kulanz)` + Cronjob `LoescheAbgaengerEndgueltig` (echte Löschung, nicht Soft-Delete) | `internal/lusd/anwenden.go`, `internal/repository/lusd_import.go`, `internal/altsoftware/schreiber_schueler.go`, `internal/jobs/cron_dsgvo.go`, `internal/repository/loeschfristen.go`, `internal/repository/leser_loeschen.go`         |
| **Leer heißt löschen — aber nur, wo Löschen erlaubt ist.** Optionale Stammdaten (Anschrift, Eltern-Mail, Telefon, Bemerkung) werden mit leerem Wert auf NULL gesetzt; Pflichtfelder (Vor-/Nachname, Klasse, beim Schüler die Ausweisnummer) lehnen den leeren Wert mit 400 ab; eine geleerte Ausweisnummer eines Kollegen wird NULL, bei aktivem Konto zieht die Datenbank eine neue (Migration 145). Ein **fehlendes** Feld heißt weiterhin „unverändert“                                                  | 🟢 `leerbar` (`internal/repository/leser_aenderung.go`) + Pflichtfeld-Wächter, PG-Test über den laufenden Handler                                                                   | `internal/api/leser/leser_aendern.go`, `internal/api/leser/schueler_feld_leeren_pg_test.go`, `frontend/src/lib/components/leserakte/useLeserakteFormular.test.js` |
| Manuelles Löschen: Soft-Delete (Papierkorb, `LegeLeserInPapierkorb`) vs. endgültig (`LoescheLeserEndgueltig`, Recht `manage_students_admin`) sind getrennt                                                                                                                                                                                                                                                                                                                                                | 🟡 Restore hebt Lösch-Sperre auf; Purge blockiert bei offenen Vorgängen                                                                        | `internal/api/leser/papierkorb.go`, `internal/repository/leser_loeschen.go`                                                      |
| Im Papierkorb liegt niemand mit einem Buch oder Gerät, auch wenn Löschen und Ausleihe zusammenfallen: Das Löschen sperrt die Zeile des Lesers und zählt danach; die Ausleihe sperrt sie ebenso (Scan, Nachbuchen, Gerät, Schüler wie Kollegium) und fragt darunter noch einmal, ob er noch da ist | 🟡 `SperreLeserzeile` und `pruefeKeineOffenenVorgaenge`; PG-Tests mit beiden zugleich, am Rückbau rot | `internal/repository/ausleihe_zeilensperren.go`, `internal/repository/leser_loeschen.go`, `internal/service/ausleihe_gegen_papierkorb_pg_test.go` |
| **Ein Schuljahreswechsel läuft höchstens einmal in sechs Monaten.** Ein zweiter Lauf versetzte alle Schüler ein weiteres Mal; schon die Vorschau lehnt ihn ab und nennt den letzten. Als Lauf zählt auch der LUSD-Import, dessen Datei die Klassen des neuen Schuljahrs trägt. Gleichzeitige Läufe und eine Vorschau während eines Laufs warten an einer Sperre. Die Sperre trägt der Eintrag des Laufs im Protokoll der Verwaltung, committet mit dem Lauf; ihn löscht der Nachtlauf auch bei der kürzesten Aufbewahrung erst nach dem Abstand | 🟡 Advisory-Lock und Prüfung in der Transaktion des Laufs + PG-Tests, am Rückbau rot | `internal/repository/schuljahreswechsel.go`, `internal/api/leser/schuljahreswechsel.go`, `internal/lusd/schuljahreswechsel.go`, `internal/repository/schuljahreswechsel_pg_test.go`, `internal/api/leser/versetzung_vorschau_pg_test.go`, `internal/api/leser/versetzung_zuordnung_pg_test.go`, `internal/api/leser/lusd_schuljahreswechsel_pg_test.go` |

**Hinweis (Retention):** Die Kette vom Abgang bis zur Löschung hält nur, wenn jedes Glied
seinen Teil schreibt: Die Sperre beim Abgang setzt `abgaenger_jahr`, sonst erfasste der
Löschlauf den Ehemaligen nie, und der Löschlauf löscht endgültig statt in den Papierkorb
(Tests: `TestAbgaengerRetentionKette`, `TestAbgaengerLoeschung_Loescht`).

**Hinweis (Löschen von Feldern):** Anschrift, Eltern-E-Mail, Telefon und Bemerkung lassen sich einzeln leeren;
Vorname, Nachname, Ausweisnummer und Klasse lehnt die Tür leer mit 400 ab
(`internal/api/leser/schueler_feld_leeren_pg_test.go`). `geburtsdatum` bleibt bewusst unlöschbar
(Schlüssel des LUSD-Abgleichs).

---

## 3. Buch: Titel (`buecher_titel`) & Exemplar (`buecher_exemplare`)

| Invariante                                                                                                                                              | Durchsetzung                                     | Fundstelle                                                                             |
| ------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------ | -------------------------------------------------------------------------------------- |
| ISBN eindeutig (wo gesetzt), über alle Schreibweisen und beide Längen: Die Datenbank bringt jede geschriebene ISBN in eine Normalform — ohne Trennzeichen, eine zehnstellige mit richtigem Prüfzeichen dreizehnstellig (Migration 133 und 157) | 🟢 UNIQUE, Trigger `trg_titel_isbn_normalform` | `buecher_titel.isbn`, `internal/repository/isbn_normalform_pg_test.go` |
| Titeltexte (Titel, Untertitel, Autor, Verlag, Reihe) in einer Form gespeichert: kein Leerraum am Rand, Leerraum in Folge ein Leerzeichen, Umlaute zusammengesetzt (Unicode NFC) — die bisherige Bibliothekssoftware führt Titel mit zwei Leerzeichen und mit geschütztem Leerzeichen, die DNB liefert Umlaute zerlegt; der getippte Suchtext traf sie nicht (Migration 154 und 160). Die Sprache geht dazu durch `sprachen_normalform`: „deutsch-türkisch“ wird „Deutsch, Türkisch“ (Migration 221) | 🟢 Trigger `trg_titel_text_normalform` | `internal/repository/titeltext_normalform_pg_test.go`, `internal/api/portal/schulbuecher_suche_leerraum_pg_test.go`, `internal/api/portal/opac_nfc_pg_test.go`, `internal/db/reihe_und_sprache_migration_pg_test.go` |
| `suchtext` eines Titels ist die Normalform (`suchnorm`) von Titel, Autor, Fach, Signatur, Reihe und den Sprachen außer Deutsch (Migration 186 und 221). Die Spalte ist gespeichert: Eine Migration, die `suchnorm`, `unaccent` oder `fremdsprachen` ändert, legt `suchtext` neu an, sonst sucht das Programm in den vorhandenen Titeln nach der alten Regel. Tests sehen das nicht, ihre Titel entstehen nach der Migration | 🟢 GENERATED ALWAYS AS … STORED | `migrations/221_reihe_und_sprache_am_titel.sql`, `repository.sqlTextfelderEnthalten` |
| Exemplar-Barcode eindeutig                                                                                                                              | 🟢 UNIQUE NOT NULL                               | `buecher_exemplare.barcode_id`                                                         |
| Systemvergebene Exemplarnummern aus EINER Quelle (`barcode_seq`, `B-`) — alle fünf Wege, kein zweiter Kreis (Migration 105), in einer Form: mindestens fünf Ziffern, eine längere Zahl ganz (`B-100000`) | 🟢 PG-Tests | `internal/api/katalog/barcode_vergabe_pg_test.go`, `internal/repository/bestandskorrektur_nummernkreis_pg_test.go`, `internal/altsoftware/schreiber_pg_test.go` |
| Exemplar hängt an existierendem Titel                                                                                                                   | 🟢 FK ON DELETE CASCADE                          | `buecher_exemplare.titel_id`                                                           |
| **[G4]** Jahrgang am Titel ganz oder gar nicht: „von“ und „bis“ beide gesetzt oder keins, 1–13, „von“ nicht über „bis“. Die „Klasse“ (`grade_level`) entfiel mit Migration 163, der Bestand am Titel (`stock`) mit Migration 073 | 🟢 `chk_jahrgang_spanne` | `migrations/162`, `migrations/163` |
| **[G3]** Aussonderungs-Grund strukturiert: im Umlauf = NULL, ausgesondert = genau ein Wert aus {VERLUST, BESCHAEDIGUNG, AUSSORTIERT, BESTANDSKORREKTUR} | 🟢 `chk_aussonderung_grund`                      | `migrations/043`                                                                       |
| **[G2]** `cover_status` ∈ {PENDING, FOUND, FAILED, NOT_FOUND}                                                                                           | 🟢 `chk_cover_status`                            | `migrations/041`                                                                       |
| Ein neues Cover am Titel löscht nie eine Datei, die ein anderer Titel zeigt: Nach einer berichtigten ISBN tragen zwei Titel dasselbe geholte Cover. Mit geht nur ein von Hand hochgeladenes; ein geholtes bleibt liegen, weil sein Name aus ISBN und Bild kommt und eine Suche es im selben Augenblick wieder eintragen kann. Auch das neue Cover selbst bleibt, wenn zwei Uploads im selben Augenblick denselben Namen bilden. Hochladen, „Cover neu holen“ und das Nachholen fremder Cover schreiben über `ErsetzeCover` | 🟢 PG-Test | `internal/repository/titel_cover.go`, `internal/repository/titel_cover_pg_test.go` (`TestErsetzeCover_NimmtNurDasEigeneHochgeladeneMit`) |
| Der Tag der letzten Ausleihe eines Titels überlebt das endgültige Löschen seiner verlorenen Exemplare (`letzte_ausleihe_geloeschter`, Migration 203) und das Zusammenführen: Nach ihm wird ausgesondert, und ohne ihn stünde ein gefragter Titel als „nie ausgeliehen“ vorn. Das Löschen sperrt dafür erst die Titel, dann die Exemplare, in der Folge des Löschens und Zusammenführens von Titeln | 🟡 Code; PG-Tests, am Rückbau rot | `LoescheVerlusteEndgueltig` (`internal/repository/inventur_verluste.go`), `sqlLetzteAusleihe` (`internal/repository/bestand_sql.go`), `internal/repository/letzte_ausleihe_pg_test.go` |
| `medientyp` — **bewusst ohne CHECK**: offenes, per Formular frei eingebbares Vokabular                                                                  | 🟡 Formular                                      | `migrations/040` (Begründung im Kopf)                                                  |

---

## 4. Schaden & Gebühr (`schadensfaelle`)

| Invariante                                                        | Durchsetzung                     | Fundstelle                                          |
| ----------------------------------------------------------------- | -------------------------------- | --------------------------------------------------- |
| Betrag ≥ 0                                                        | 🟢 CHECK                         | `check_positive_amount`                             |
| **Ein Verantwortlicher**: `schadensfaelle.schueler_id` zeigt auf genau einen Leser; NULL heißt anonymisiert (Migration 125) | 🟢 Fremdschlüssel auf `leser` | `schadensfaelle_schueler_id_fkey` |
| Genau ein betroffenes Objekt                                      | 🟢 CHECK                         | `check_damage_item`                                 |
| Stornierung revisionssicher (wer/wann/warum)                      | 🟡 Spalten `storniert_*` + Audit | `internal/repository/forderung_erledigen.go` (`StorniereForderung`) |
| Storniert ⇒ `ist_bezahlt` gesetzt: Wer offene Forderungen zählt, fragt nur `ist_bezahlt = false` (Akte und Theke über `repository.ZaehleOffeneSchaeden`, Inventur-Sperre, LUSD-Abgleich) | 🟡 Verabredung: beide Schreiber von `storniert_am` setzen das Feld im selben UPDATE, eine CHECK-Bedingung gibt es nicht | `internal/repository/forderung_erledigen.go`, `internal/repository/bescheid_rueckkehr.go` |
| Jede Änderung an Forderung oder Bescheid geht an alle Arbeitsplätze, nach dem Commit; mit dem Leser, wo die Tür ihn kennt, sonst an jede offene Akte | 🟡 Code; `pruefung/live_signal_ratsche_test.go` hält jede Route am Aufrufgraphen, `internal/api/schaden/forderung_erledigen_test.go` und `internal/api/theke/eingabe_rundruf_test.go` Empfänger und Anzahl | `internal/api/tuer/tuer.go`, MeldeAusleihAenderung; `RueckkehrBefund.HatForderungGeaendert` |

---

## 5. Vormerkung (`vormerkungen`)

| Invariante                                         | Durchsetzung               | Fundstelle                                |
| -------------------------------------------------- | -------------------------- | ----------------------------------------- |
| Ein Schüler merkt einen Titel höchstens einmal vor | 🟢 UNIQUE                  | `vormerkungen (titel_id, schueler_id)`    |
| Vorgemerkt wird nur ein Titel, den es gibt, für einen aktiven Schüler; auch wenn im selben Augenblick der LUSD-Import den Schüler zum Ehemaligen macht oder ein anderer Platz den Titel löscht | 🟡 `LegeAn` prüft und schreibt in einer Transaktion unter den Sperren von Schüler und Titel; PG-Test je Fall mit zwei Transaktionen, vor dem Bau rot | `internal/repository/vormerkung.go`, `internal/repository/vormerkung_anlegen_zugleich_pg_test.go` |
| „Verfügbar“, die Liste „Für Schüler zurücklegen“ mit ihrer Zahl im Menü, „Reserviert“ in der Buchakte und „ein anderes Kind wartet darauf“ kommen aus einer Zuordnung: Die wartenden Schüler, die abholen dürfen, bekommen der Reihe nach (`erstellt_am`, `id`) je ein Exemplar, das im Regal steht; verfügbar ist der Rest. Die Theke nimmt jedes Exemplar des Titels und gibt es dem Ersten | 🟡 `sqlVorgemerktImRegal` + PG-Test | `internal/repository/vormerkung_im_regal.go`, `internal/repository/vormerkung_im_regal_pg_test.go`, `internal/repository/verfuegbar_abholfach_pg_test.go`, `internal/service/rueckgabe_freies_buch_pg_test.go` |
| Ein Buch, das im Abholfach frei wird, ohne verliehen zu werden (nicht abgeholt, Vormerkung gelöscht, Schüler gegangen oder im Papierkorb, anderes Exemplar genommen), steht auf der Liste „Zurück ins Regal“, bis es jemand abhakt, scannt, verleiht oder sperrt. Wer den Titel vorher vormerkt, bekommt es dort, und niemand sucht es im Regal; wer an die Reihe kommt, ohne neu vorzumerken, spätestens nach einer Stunde | 🟡 `sqlExemplarNochImAbholfach` (Vermerk der Freigabe gleich dem Bewegungsstempel) + PG-Test je Weg hinein und hinaus; der Klick sperrt vor dem Nachsehen | `migrations/223_buch_liegt_noch_im_abholfach.sql`, `internal/repository/vormerkung_nicht_abgeholt.go`, `internal/repository/vormerkung_nicht_abgeholt_pg_test.go`, `internal/service/rueckgabe_freies_buch_pg_test.go`, `internal/api/theke/vormerkungen_nicht_abgeholt_pg_test.go`, `frontend/e2e/zuruecklegen.spec.js` |
| **[G2]** Status ∈ {`wartend`, `abholbereit`}       | 🟢 `chk_vormerkung_status` | `migrations/040`                          |
| Bereitgestelltes Exemplar existiert                | 🟢 FK ON DELETE SET NULL   | `vormerkungen.bereitgestellt_exemplar_id` |
| Ins Abholfach kommt nur ein ausleihbares Exemplar, auch wenn es verliehen gesperrt wurde und so zurückkommt; die Vormerkung wartet dann weiter | 🟢 Rückgabe liest den Stand unter der Zeilensperre (`bedieneVormerkung`), Nachrücken in der Bedingung (`bedieneNaechstenWartenden`) | `internal/service/rueckgabe_gesperrt_pg_test.go` |
| Was verliehen ist, liegt für niemanden bereit, auch wenn Ausleihe und Freigabe zusammenfallen: Wer das Abholfach freigibt, sperrt erst das Exemplar, dann die Vormerkung, wie die Abholung an der Theke, und teilt in einer eigenen Anweisung danach zu; der Abgang aus der LUSD sperrt davor die Leser. Der stündliche Lauf lässt aus, was die Theke gerade bucht. Scannen zwei Plätze dasselbe Buch aus dem Regal, liegt es für ein Kind bereit, nicht für zwei: Die Theke sieht erst unter der Sperre des Exemplars nach, ob es schon im Abholfach liegt | 🟡 Stempel vor der Zuteilung (`stempleFreigabe`), Sperre vor dem Löschen (`sperreAbholfach`) und vor dem Blick ins Abholfach (`verarbeiteFreiesExemplar`); PG-Tests mit beiden zugleich, am Rückbau rot | `internal/service/rueckgabe_freies_buch_pg_test.go`, `internal/repository/vormerkung_nachruecken.go`, `internal/repository/vormerkung_abholfach_zugleich_pg_test.go`, `internal/repository/vormerkung_sperrreihenfolge_pg_test.go`, `internal/lusd/abgang_sperre_pg_test.go` |
| Ein Exemplar, das ohne Rückgabe ausleihbar wird (Wareneingang, Theke-Scan eines gesperrten, bestellten oder verlorenen Buchs, „Verfügbar“ in der Buchakte, „Gefunden“ im Fehlbestandsbericht), bekommt der nächste Wartende wie bei einer Rückgabe; das Nachbuchen nicht, es bucht den Scan ohne Netz. Die Theke nennt ihn im Fenster „Achtung! Reserviert!“, Buchakte und Inventur im Fenster „Ins Abholfach legen“ | 🟡 `bedieneWartendenMitEingang` in `BucheZulaufEin`, `HoleExemplarZurueck` und `AendereExemplarStatus`; das Nachbuchen nimmt `HoleExemplarBeimNachbuchenZurueck`. Die Bestandskorrektur der Buchmaske teilt neue Exemplare nicht zu (Grund: FACHKONZEPT 4.1) | `internal/api/bestellung/wareneingang_vormerkung_pg_test.go`, `internal/api/theke/rueckkehr_vormerkung_pg_test.go`, `internal/api/katalog/exemplar_status_vormerkung_pg_test.go`, `internal/api/inventurlauf/inventur_verlust_aktionen_pg_test.go`, `frontend/src/lib/stores/omniboxRueckkehr.test.js`, `frontend/src/lib/components/buchakte/BuchakteExemplare.abholfach.test.js`, `frontend/src/lib/components/inventur/Inventur.abholfach.test.js` |
| Für einen Ehemaligen oder jemanden im Papierkorb liegt nichts im Abholfach; der Nächste rückt sofort nach, und neu vormerken lässt sich für ihn nichts | 🟡 LUSD-Abgleich und Schuljahreswechsel über `LoescheVormerkungenUndRueckeNach`, der Papierkorb über `gibAbholfachFrei`; andere Türen setzen `ist_abgaenger` und `deleted_at` nicht. `LegeAn` lehnt ab (`ErrVormerkungNurFuerAktive`) | `internal/repository/vormerkung_abgang_pg_test.go`, `internal/api/leser/lusd_vormerkung_pg_test.go`, `internal/repository/vormerkung_nur_schueler_pg_test.go` |
| Wer ein Exemplar eines Titels ausgeliehen hat, hat ihn nicht vorgemerkt, auch nach dem Zusammenführen zweier Leser oder Titel; ein Buch, das die Vormerkung im Abholfach hielt, bekommt der Nächste | 🟡 `LegeAn` lehnt ab (`ErrTitelBereitsAusgeliehen`), die Ausleihe löscht die Vormerkung (`entferneErfuellteVormerkung`), das Zusammenführen über `loescheErfuellteVormerkungenUndRueckeNach` | `internal/repository/leser_zusammenfuehren_pg_test.go`, `internal/repository/titel_zusammenfuehren_pg_test.go` |
| Im Schülerkonto merkt ein Schüler nur für sich vor, nur einen Titel des öffentlichen Katalogs, auf den sich warten lässt, und höchstens so viele, wie er Bücher ausleihen darf, auch bei zwei Anfragen zugleich; löschen kann er nur eigene | 🟡 `LegeEigeneAn` zählt unter der Sperre des Schülers, `LoescheEigene` verlangt den Besitzer; der Schüler kommt aus dem Token, nicht aus der Anfrage | `internal/repository/schuelerkonto_pg_test.go`, `internal/api/portal/schuelerkonto_pg_test.go` |
| Im Schülerkonto verlängert ein Schüler nur eigene Ausleihen, höchstens so oft, wie eingestellt, jede Verlängerung an der Theke mitgezählt; nicht bei Schulbuch, Gerät oder gesuchtem Buch, nicht nach Ablauf der Frist, nicht mit einer Sperre und nicht, wenn ein anderer auf den Titel wartet. Zwei Klicks zugleich verlängern einmal | 🟡 `VerlaengereEigeneAusleihe` urteilt unter der Sperre der Leserzeile neu und vergleicht die gezeigte Frist; Anzeige und Klick fragen dasselbe Urteil (`beurteileVerlaengern`) | `internal/service/verlaengerung_pg_test.go`, `internal/api/portal/schuelerkonto_pg_test.go` |
| Der öffentliche Katalog nennt einen Rückgabetag nur, wenn kein Exemplar frei ist und der Tag noch bevorsteht, und nie, wer das Buch hat | 🟡 `sqlFilterZurueckBis` und `opacTitelAus` + PG-Test | `internal/api/portal/opac_rueckgabetag_pg_test.go`, `internal/api/pii_antwort_pg_test.go` |
| Ein Schülerkonto öffnet sich nur, wenn zu Name und Klasse aus dem Verzeichnisdienst genau ein aktiver Schüler passt; vom vorigen Schüler sieht der nächste am selben Rechner nichts | 🟡 `waehleSchueler` nimmt bei zweien keinen; `beende` in `eigenesKonto.svelte.js` leert beim Verlassen der Seite, nach fünf Minuten und wenn jemand die laufende Anmeldung verlässt. Der Namensvetter eines Kindes, dessen eigener Eintrag fehlt oder nicht passt, bleibt unerkannt (FACHKONZEPT §16.4) | `internal/service/schuelerkonto_test.go`, `frontend/src/lib/components/katalog/OpacSchuelerkonto.test.js` |

**Hinweis:** Das Vokabular ist bewusst zweiwertig — erfüllte Vormerkungen werden
**gelöscht**, nicht auf einen Endstatus gesetzt (geprüft vor Migration 040).

---

## 6. Klassensatz-Reservierung (`klassensatz_reservierungen`)

| Invariante                   | Durchsetzung                | Fundstelle                            |
| ---------------------------- | --------------------------- | ------------------------------------- |
| Hängt an existierendem Titel | 🟢 FK CASCADE               | `klassensatz_reservierungen.titel_id` |
| Lebenszyklus offen/erledigt  | 🟡 Boolean                  | `klassensatz_reservierungen.erledigt` |
| **[G4]** `anzahl ≥ 1`        | 🟢 `chk_ksr_anzahl_positiv` | `migrations/039`                      |

---

## 7. Bestellung (`bestellungen_verlauf` / `_positionen`)

| Invariante                                                                                                                     | Durchsetzung                                                            | Fundstelle                                                                        |
| ------------------------------------------------------------------------------------------------------------------------------ | ----------------------------------------------------------------------- | --------------------------------------------------------------------------------- |
| Position hängt an existierender Bestellung                                                                                     | 🟢 FK CASCADE                                                           | `bestellungen_positionen.bestellung_id`                                           |
| Eine Position hat die Menge 1 bis 200, alle zusammen höchstens 200.000 Exemplare; geprüft, bevor eine Nummer gezogen ist       | 🟡 Go-Guard + PG-Test                                                   | `internal/service/bestellung_pruefen.go` (`pruefePositionen`), `internal/api/bestellung/bestellung_abgelehnt_pg_test.go` |
| **[G4]** `menge ≥ 1`, `einzelpreis ≥ 0`, `gesamtbetrag ≥ 0`, `anzahl_exemplare ≥ 0`                                            | 🟢 4 CHECKs                                                             | `migrations/039`                                                                  |
| Bestellbedarf meint **Lernmittel**: Freihandbestand sind bewusste Einzelstücke (Prüf-/Leseexemplare) und wird nie „aufgefüllt" | 🟡 Die Abfrage liest nur `ist_lernmittel` + PG-Test                     | `internal/repository/bestellbedarf.go`, `internal/repository/bestellbedarf_schuelerzahl_pg_test.go`           |
| Bestätigung einer Bestellung gilt genau einmal                                                                                 | 🟢 `WHERE bestaetigt_am IS NULL` (409 statt Überschreiben)              | `internal/api/bestellung/bestellbestaetigung.go` (`bestaetigeBestellung`)                     |
| Eine Referenznummer wird **nie zweimal** vergeben (Bescheid)                                                                   | 🟢 UNIQUE + gesperrter Zähler (`UPDATE … RETURNING`) + PG-Test parallel | `uniq_bescheid_nummer`, `schadensersatz_nummern`, `internal/api/schaden/bescheid_pg_test.go`       |
| Eine Forderung steht auf **höchstens einem** Bescheid                                                                          | 🟡 WHERE-Bedingung der Zuordnung + PG-Test (409)                        | `internal/repository/bescheid_anlegen.go` (`ordnePositionenZu`)                                    |
| Der Nachdruck eines Bescheids ergibt **dasselbe Blatt** (Nummer, Betrag, Anschrift, Reihenfolge der Positionen)                | 🟡 Empfänger-Snapshot + PG-Test am PDF, eindeutige Ordnung + PG-Test    | `schadensersatz_bescheide.empfaenger_snapshot`, `internal/api/schaden/bescheid_pg_test.go`, `internal/repository/listen_reihenfolge_pg_test.go` |
| Übergabe an die Aufsicht erst **nach Fristablauf**, genau einmal und **nur mit offener Forderung**, auch wenn Zahlung oder Rückkehr des Buchs zugleich laufen: Die Übergabe sperrt erst die offenen Forderungen, dann den Brief; die Rückkehr sperrt die Forderung und liest den Brief in einer eigenen Anweisung danach | 🟡 `WHERE` = `bescheidFristAbgelaufen` + PG-Test (bezahlt → 409); Sperre + PG-Tests mit beiden zugleich, am Rückbau rot | `internal/repository/bescheid.go` (`Uebergebe`), `internal/repository/bescheid_rueckkehr.go` (`verbucheRueckkehr`), `internal/repository/bescheid_uebergabe_sperre_pg_test.go` |
| Ein Bescheid ohne offene Forderung ist **erledigt** (abgeleitet, nicht gespeichert — Bezahlen/Storno laufen über die Forderung) | 🟡 Leser-Ableitung `bescheidStatus` aus `bescheidHatOffenePosition` für Akte, Mahnwesen und Auskunft + PG-Test | `internal/repository/bescheid.go` (`bescheidStatus`), `internal/repository/bescheid_status_pg_test.go` |
| Der Warenkorb hat **höchstens eine Zeile je Titel**; ein zweites Hineinlegen zählt die Menge dazu, höchstens 200 | 🟢 PRIMARY KEY + Upsert mit Grenze + PG-Test | `warenkorb.titel_id`, `internal/repository/warenkorb.go` (`sqlInWarenkorbLegen`), `internal/api/bestellung/warenkorb_pg_test.go` |
| Was bestellt ist, verlässt den Warenkorb **in derselben Transaktion**; scheitert die Bestellung, bleibt es liegen | 🟡 Go (`nimmAusWarenkorb` in `LegeAn`) + PG-Test | `internal/service/bestellung_pruefen.go`, `internal/api/bestellung/warenkorb_pg_test.go` |
| Bestellt wird nur, was im Warenkorb liegt: Hat ein anderer Platz einen Titel schon bestellt, geht er **nicht ein zweites Mal** an den Händler | 🟡 Go (`nimmAusWarenkorb` zählt die genommenen Zeilen, sonst 409) + PG-Test | `internal/service/bestellung_pruefen.go`, `internal/api/bestellung/warenkorb_pg_test.go`, `internal/api/bestellung/bestellung_abgelehnt_pg_test.go` |
| Hinaus geht nur, worauf die Rückfrage vor dem Senden stand: was sie zeigte (Lieferant, Adresse, Exemplare und Summe je Topf, Zahl der Mails), dazu, auch wenn sie es nicht nennt, jeder Titel mit Topf und Menge und der Haken „Barcodes mitschicken“. Ändert ein anderer Platz den Warenkorb oder den Lieferanten, geht **nichts** an den Händler. Ist sie unter Einstellungen › Bestellwesen abgeschaltet, geht hinaus, was nach dem Abgleich im Warenkorb steht | 🟡 Oberfläche (`ausloesen` vergleicht vor und nach der Antwort, `submitOrder` noch einmal, nachdem es Warenkorb und Lieferanten abgeglichen hat) + Vitest | `frontend/src/lib/components/bestellungen/BestellZusammenfassung.svelte`, `frontend/src/lib/components/bestellungen/BestellZusammenfassung.test.js`, `frontend/src/lib/stores/bestellStore.test.js` |
| Hineinlegen und Zusammenführen zweier Titel zugleich **verklemmen sich nicht**: Das Hineinlegen sperrt erst den Titel und legt dann die Zeile an, in der Reihenfolge des Zusammenführens; wer die Quelle hineinlegt, erfährt danach, dass es sie nicht mehr gibt | 🟡 Reihenfolge in der Anweisung (`sqlInWarenkorbLegen`: Titel `FOR KEY SHARE` vor dem Einfügen) + PG-Test, am Rückbau rot (40P01) | `internal/repository/warenkorb.go`, `internal/repository/warenkorb_zugleich_pg_test.go` |
| Höchstens ein **Haupt**lieferant                                                                                               | 🟢 Partieller Unique-Index                                              | `idx_lieferanten_ein_hauptlieferant`                                              |
| Der Topf einer Bestellung ist `land`, `schultraeger` oder `spende` (oder NULL bei Alt-Bestellungen)                            | 🟢 CHECK                                                                | `bestellungen_verlauf_mittel_check`                                               |
| Ein Nachlass liegt zwischen 0 und 100 %, am Lieferanten je Topf und an der Bestellung; eine Bestellung von vor dem Nachlass trägt keinen | 🟢 3 CHECKs | `lieferanten_nachlass_land_check`, `lieferanten_nachlass_schultraeger_check`, `bestellungen_verlauf_nachlass_check` (`migrations/212_nachlass_je_topf.sql`) |
| Der Einkaufspreis zieht den Nachlass je Exemplar ab, die Summe je Zeile, beides auf den Cent gerundet; Warenkorb, Dialoge und Bestellbericht rechnen genauso | 🟡 Go (`betrag.Cent.NachNachlass`, `betrag.Cent.ZeileNachNachlass`) + eine Falltabelle für Go und Oberfläche | `internal/pkg/betrag/testdata/nachlass.json`, `internal/pkg/betrag/betrag_test.go`, `frontend/src/lib/components/bestellungen/nachlass.test.js`, `internal/service/bestellung_nachlass_pg_test.go`, `internal/pdf/bestellbericht_test.go` |
| **Neue** Bestellungen tragen immer einen Topf — die Datenbank lässt NULL zu (Alt-Bestand), verboten ist es nur an der Tür      | 🟡 Go-Guard (400) + PG-Test                                             | `internal/pkg/mitteltopf` (`ErrUngueltig`), `internal/api/bestellung/bestellung_mittel_pg_test.go`             |
| Ein Bestätigungs-Token gehört zu genau einer Bestellung, gespeichert nur als Hash                                              | 🟢 Partieller Unique-Index auf `bestaetigungs_token_hash`               | `migrations/063`                                                                  |
| Die Etikettenseite des Links zeigt nur Exemplare DIESER Bestellung mit Vorab-Barcode                                           | 🟡 SQL-Filter + PG-Test                                                 | `internal/api/bestellung/bestellbestaetigung_etiketten.go`, `internal/api/bestellung/bestellbestaetigung_ablauf_pg_test.go` |

**Hinweis zum Bestellbedarf:** Ein Schulbuch steht auf der Liste, wenn sein Bestand nicht für
die Kinder reicht, die es im nächsten Schuljahr brauchen (FACHKONZEPT §7,
`internal/repository/bestellbedarf.go`); eine feste Schwelle oder eine Reserve gibt es nicht. Die Liste
zählt am Buch: Auflagen mit derselben `werk_id` (Migration 148) bilden eine Zeile, Kinder und
Bestand beider zählen zusammen (`TestLadeBestellbedarf_ZaehltAmBuch`).

---

## 8. Gerät (`geraete`) & Inventur

| Invariante                                                                                                                                                                                                                         | Durchsetzung                                                                      | Fundstelle                                                                    |
| ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------- | ----------------------------------------------------------------------------- |
| Gesperrtes/ausgesondertes Gerät leiht nicht                                                                                                                                                                                        | 🟡                                                                                | `internal/service/geraet.go` (`ladeGeraet`)                           |
| **Ein fehlendes `ist_ausleihbar` heißt „unverändert“, nicht „ausleihbar“.** Der Bearbeiten-Dialog kennt die Defekt-Markierung nicht (eigener Knopf); ohne diese Regel gab jede Stammdaten-Korrektur ein defektes Gerät wieder frei | 🟢 Zeiger + `COALESCE` im UPDATE, PG-Test in beide Richtungen                     | `internal/api/katalog/geraete.go`, `internal/repository/geraete.go`, `internal/api/katalog/geraete_pg_test.go` |
| Parallele Inventuren überschreiben sich nicht. Ein Buch, das zu zwei zugleich offenen Läufen gehört (ein Band für die Jahrgänge 5 und 6), zählt in beiden als gefunden, wenn es in einem gescannt ist | 🟢 `inventur_sessions` + `inventur_erfassungen`, partieller Unique-Index je Scope, `nichtErfasst` zählt die Scans gleichzeitiger Läufe | `migrations/045`, `internal/repository/inventurlauf_pg_test.go`, `internal/repository/inventur_gleichzeitige_laeufe_pg_test.go` |
| Ein aktuell **verliehenes** Buch gilt bei der Inventur nie als Verlust, ebenso wenig eins, das für eine Vormerkung im Abholfach liegt, auch wenn seine Abholfrist während des Laufs abgelaufen ist oder es niemand abgeholt hat | 🟡 Scope-Bedingung (`NOT EXISTS` aktive Ausleihe, abholbereite Vormerkung mit Frist seit dem Beginn, `sqlFreigabeUnbewegt`), am Rückbau rot | `internal/repository/inventur_bereich.go`, `internal/repository/inventurlauf_beginn_pg_test.go` (TestSchliesseLaufAb_BuchImAbholfachIstKeinVerlust, TestSchliesseLaufAb_NichtAbgeholtesBuchIstKeinVerlust) |
| Die Rückfrage vor dem Abschluss der Inventur nennt, was der Abschluss als Verlust bucht: Fortschritt und Rückfrage zählen mit derselben Bedingung, ein gescanntes Buch, das der Abschluss nicht erwartet (gesperrt), zählt nicht als gefunden | 🟢 eine Bedingung: `ZaehleStand` und `SchliesseLaufAb` teilen `InventurBereich.bedingung` und `nichtErfasst` | `internal/repository/inventurlauf_pg_test.go` (TestZaehleStand_NenntWasDerAbschlussBucht) |
| Was während einer Inventur ins Regal kommt oder es verlässt (an der Theke verliehen oder zurückgegeben, für einen Schüler zurückgelegt, aus dem Abholfach freigegeben oder zurückgestellt, entsperrt, wieder aufgenommen, neu angelegt), bucht ihr Abschluss nicht als Verlust | 🟢 `InventurBereich.bedingung`: Ausleihe seit dem Beginn, `letzte_bewegung_am` (Abschnitt 1, die Freigabe stempelt `stempleFreigabe`), `erstellt_am` | `internal/repository/inventurlauf_beginn_pg_test.go`, `frontend/e2e/inventur-zaehlung.spec.js` |
| Ein **verliehenes** Buch, das in der Inventur gescannt wird, ist zurückgebucht, mit Vormerkung, Protokoll und Meldung an die Arbeitsplätze wie an der Theke; ohne das Recht der Theke bleibt es beim Hinweis | 🟢 derselbe Dienst (`AusleihDienst.NimmZurueck`), Recht `perform_actions` | `internal/api/inventurlauf/inventur_rueckgabe_pg_test.go` |

---

## 9. Auth & Rollen

| Invariante                                                                                                                                                                                                    | Durchsetzung                                          | Fundstelle                                                                                          |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------- | --------------------------------------------------------------------------------------------------- |
| `benutzer.rolle` ∈ Enum — heute `admin`, `leitung`, `kollegium`, `mitarbeiter`, `helfer` (kleingeschr.; `leitung` seit Migration 121)                                                                                                                  | 🟢 ENUM                                               | `benutzer_rolle`                                                                                    |
| **[G5]** **Genau eine** Quelle für die Rolle eines Benutzers: `benutzer.rolle`                                                                                                                                | 🟢 Legacy-Tabelle entfernt + Test verhindert Rückkehr | `migrations/044`, `rollen_vokabular_pg_test.go`                                                     |
| **Ausleihen darf jeder aktive Leser** — die Rolle sagt, was jemand im Programm TUN darf, nicht ob er Bücher bekommt (Migration 125) | 🟢 eine Ausweis-Abfrage + PG-Tests | `internal/repository/leser_suche.go` (`LeserAbfragen.FindeZuBarcode`), `internal/repository/leser_ausweis_pg_test.go`, `internal/service/geraet_lehrkraft_pg_test.go` |
| **Jedes Konto hat eine Leserzeile** — sonst fände die Theke die Person nicht; Konten entstehen an fünf Stellen, die Zusage steht deshalb in der Datenbank | 🟢 Trigger + PG-Test | `trg_benutzer_hat_leserzeile`, `internal/db/bedingung_konto_leserzeile_pg_test.go` |
| **Ein Konto löscht nur, wer Konten verwaltet, auch über die Leserdatei:** Mit der Leserzeile eines Kollegen fällt sein Konto. Hängt an ihr ein Zugang, verlangt das Löschen zusätzlich `manage_users`, für ein Administrator-Konto einen Administrator, wie `DELETE /api/benutzer/{id}`. Entschieden wird in der Transaktion an den Konten, die fallen. Ein Konto unter der Ersatzadresse der Übernahme aus der bisherigen Bibliothekssoftware ist kein Zugang. Dieselbe Regel gilt beim Zusammenführen zweier Leser und beim Markieren als ehemalig, das den Zugang schließt | 🟡 Code + PG-Test am Router + E2E | `internal/api/leser/papierkorb.go`, `internal/repository/konto_loeschspur.go`, `internal/api/benutzer/admin_schutz.go`, `internal/api/leser_loeschen_zugang_pg_test.go`, `internal/api/leser_zusammenfuehren_zugang_pg_test.go`, `frontend/e2e/permissions.spec.js` |
| **Wer als ehemalig markiert ist, hat keinen offenen Zugang.** Das Markieren schließt das Konto und beendet seine Sitzungen. Kein Weg öffnet es, solange die Markierung steht, auch Benutzer & Rechte nicht; ein neues Konto entsteht an der Leserzeile nicht. „Wieder aktiv setzen“ und das Zusammenführen mit einer aktiven Akte öffnen nur, was das Markieren geschlossen hat (`benutzer.mit_abgang_deaktiviert`) | 🟡 ein Schreibweg (`aendereKonto`) + `benutzer_mit_abgang_deaktiviert_ist_inaktiv` + PG-Tests am Router | `internal/repository/konto_aendern.go`, `internal/repository/leser_ehemalig.go`, `internal/repository/leser_konto.go` (`LadeNamenFuerKonto`), `internal/api/leser_ehemalig_pg_test.go`, `internal/repository/leser_ehemalig_pg_test.go` |
| Mit einem Konto fallen die Klassenleitungen seiner Adresse (Benutzer & Rechte und Löschen der Leserzeile eines Kollegen, eine Tür `entferneKonto`): Sonst ginge die Mahnliste einer Klasse an die Adresse einer gelöschten Person. Die Selbstprüfung meldet die Klasse danach ohne Klassenleitung. Bekommt das Konto eine andere Adresse, ziehen sie mit (`verschiebeKlassenleitungen`) | 🟡 Code + PG-Test | `internal/repository/konto_loeschspur.go`, `internal/repository/konto_loeschen_klassenleitung_pg_test.go` |
| **Wer als ehemalig markiert ist, bekommt keine Liste seiner Klasse.** Mahnliste, Abgänger-Versand, Einstellungen und Selbstprüfung nehmen seine Adresse mit derselben Bedingung aus (`adresseEinesEhemaligenSQL`); eintragen lässt sie sich nicht (409). Die Zeile der Zuordnung sieht nur noch, wer sie ersetzt oder versetzt (LUSD-Import, Versetzung), und die Auskunft. Blind für eine Adresse, die zu keinem Konto gehört | 🟡 eine Bedingung + PG-Test am Router | `internal/repository/klassenleitung.go`, `internal/api/mahnwesen/klassenleitung_ehemalig_pg_test.go`, `internal/api/leser/lusd_klassenleitungen_pg_test.go` |
| **Theken-Suche `GET /api/search` nur aus der Omnibox**; Suchfelder außerhalb der Theke haben eigene Türen mit dem Recht ihrer Daten (`/api/buecher/titel/suche` view_books, `/api/schueler?q=` view_students) | 🟢 Quelltext-Ratsche + E2E am Draht                   | `frontend-hygiene-action-endpunkt.test.js`, `suchfelder-eigene-tuer.spec.js`, `internal/api/routen_katalog.go` |
| Welche Rechte eine Rolle hat: `role_permissions` (GROSS; Middleware mappt per `UPPER()`)                                                                                                                      | 🟡 konfigurierbar (bewusst)                           | `internal/api/tuer/rechte.go` (`ladeUndMerkeRecht`)                                                               |
| Login-Rate-Limit je echter Client-IP (nicht Proxy)                                                                                                                                                            | 🟢 `internal/pkg/clientip` + `TRUSTED_PROXIES`                 | `internal/api/anmelde_bremse.go`, `internal/pkg/clientip/clientip_test.go`, `internal/api/vertraute_proxys_test.go`      |
| **Eine gesperrte Anmeldung liefert nichts** — nach der Sperre nach Inaktivität und 10 Stunden nach der letzten Passworteingabe beantwortet der Server jede Anfrage mit 423, auch mit einem erneuerten Token; auf geht sie nur mit dem Passwort | 🟡 eine Prüfung in `PruefeToken`, die jede geschützte Route nimmt + PG-Test | `internal/auth/token.go` (`PruefeToken`), `internal/auth/sperre_pg_test.go`, `internal/auth/hoechstdauer_pg_test.go`, `internal/api/sperre_middleware_test.go` |
| **Gesperrt wird nur, was sich ohne Mailserver aufschließen lässt** — eine Anmeldung ohne Zeile in `sitzungen` sperrt der Server nicht und erneuert sie nicht | 🟡 Code + PG-Test | `internal/auth/sitzungen.go` (`Sperre`, `Verlaengere`), `internal/auth/sperre_pg_test.go` |
| Der Prüfwert des Passworts lebt nicht länger als die Anmeldung: Abmelden, Ablauf und das Löschen des Kontos nehmen die Zeile mit; Deaktivieren und eine neue Anmeldekennung (Adresse bei IMAP, Kennung bei LDAP, anderes Verfahren) beenden die Sitzungen des Kontos bis auf die des Bearbeiters | 🟢 FK mit CASCADE, 🟡 Abmelden und Abräumen, 🟡 PG-Test | `sitzungen` (`benutzer_id`), `internal/auth/sperre_pg_test.go`, `internal/repository/konto.go` (`Aendere`), `internal/repository/konto_sitzungen_enden_pg_test.go` |

> **Zum Rollen-Vokabular:** `lehrer` ist als Klassenname gesperrt
> (`internal/api/leser/leser_angaben.go`); eine Lehrkraft steht in `leser` mit
> `art = 'lehrkraft'` (Migration 123). Dass das Kollegium nur `create_reservations` hält
> (Migration 070), ist eine **Vorgabe**, keine Invariante: Die Zeile darüber gilt, ein Administrator darf mehr erteilen. Siehe
> [FACHKONZEPT §12](FACHKONZEPT.md).

---

## 10. Migrationen & Prozess

| Invariante                            | Durchsetzung                                         | Fundstelle                    |
| ------------------------------------- | ---------------------------------------------------- | ----------------------------- |
| Seed-Liste == alle `migrations/*.sql` | 🟢 CI-Drift-Guard (Test schlägt bei Abweichung fehl) | `internal/db/migrationen_drift_test.go` |
| Jede Migration atomar (eigene TX)     | 🟢 Runner                                            | `internal/db/migrationen.go` (spieleMigrationEin) |

## 11. LMF-Plan (`lmf_plaene`, `lmf_termine`)

Der Plan ist eine REIHENFOLGE, die der Server auf Schultage × Stunden gießt (Migration
097); Datum und Stunde der Zeilen sind gerechnet, nie getippt. Seit Migration 101 hängt
der Rahmen an der Art: Der Büchertausch vor den Sommerferien ENDET (Donnerstag vor den
Ferien, 4. Stunde), die Bücherausgabe danach BEGINNT.

| Invariante                                                                                                                                   | Durchsetzung                                                                                        | Fundstelle                                                               |
| -------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------ |
| Ein Plan je Art und Schuljahr                                                                                                                | 🟢 UNIQUE                                                                                           | `uniq_lmf_plaene_art_schuljahr`                                          |
| Anker folgt der Art: Rückgabe-Plan hat Ende (`letzter_tag`, `letzte_stunde`), Ausgabe-Plan nicht — `erster_tag` beim Rückgabe-Plan GERECHNET | 🟢 CHECK + Server (`pruefeLMFAnker`, `service.VerteileLMFPlan`)                                     | `chk_lmf_plaene_anker`, `internal/api/lernmittel/lmf_plan.go`, `internal/service/lmf_plan_verteilung.go` |
| Jede Zeile gehört zu einem Plan (Waisen setzten unsichtbar Fristen, 098)                                                                     | 🟢 NOT NULL + FK ON DELETE CASCADE                                                                  | `lmf_termine` (`plan_id`, `position`)                                    |
| Datum/Stunde der Zeilen sind gerechnet — EINE Verteilung, Vorschau = derselbe Aufruf (`vorschau: true`), kein JavaScript-Zwilling            | 🟡 Bauart (`internal/pkg/lmfplan.VerteileMit` / `VerteileRueckwaerts`) + PG-Test                             | `internal/pkg/lmfplan/verteilung.go`, `internal/api/lernmittel/lmf_termine_frist_pg_test.go`              |
| Steht eine Klasse mehrfach im Plan, gilt der FRÜHESTE Termin — beim Ausleihen wie beim Massenabgleich                                        | 🟡 Code (`LMFAbfragen.LadeRueckgabeTerminLage` MIN, `fruehesteTermineJeKlasse`) + PG-Test                     | `internal/repository/lmf_termine.go`, `internal/service/lmf_frist_kopplung.go`, `internal/api/lernmittel/lmf_termine_frist_pg_test.go` |
| Ab dem ersten Tag des Büchertauschs gilt jedes neu ausgegebene Schulbuch dem folgenden Schuljahr, gleich welche Klasse — beim Ausleihen wie beim Massenabgleich | 🟡 Code (`LMFTerminLage.TauschBegonnen`, `SetzeLernmittelFristAbTauschbeginn`) + PG-Test | `internal/repository/lmf_termine.go`, `internal/service/frist.go`, `internal/api/lernmittel/lmf_tausch_frist_pg_test.go` |
| Ein Entwurf (`veroeffentlicht_am` NULL) setzt keine Fristen und ist für Portal und PDF unsichtbar                                            | 🟡 Code (Frist-Kopplung nur bei Stempel; Listen filtern `veroeffentlicht_am IS NOT NULL`) + PG-Test | `lmf_plaene` (`veroeffentlicht_am`), `internal/api/lernmittel/lmf_plan_veroeffentlichung.go` |
| Portal und Portal-PDF zeigen nur den nächsten veröffentlichten Plan: den des frühesten Termins ab heute (Schulzeitzone); ein laufender Plan steht bis einschließlich zu seinem letzten Tag | 🟡 Code (eine Abfrage für beide Türen, `LMFAbfragen.LadeNaechstenPlan`) + PG-Test | `internal/repository/lmf_termine.go`, `internal/repository/lmf_termine_naechster_pg_test.go` |
| Freie Tage und feste Plätze gelten je Plan; der Vorschlag fürs Folgejahr bringt sie nicht mit                                                | 🟡 Code (`entwurfAus`, `service.LMFPlanReihenfolgeVorgabe`)                                         | `lmf_plan_freie_tage`, `lmf_termine` (`fest`)                            |
| Nach dem LUSD-Import passt der Server den neuesten Plan jeder Art an — neue Klasse hinter ihren Jahrgang, eine vom Import geleerte Klasse heraus, eine schon vorher leere bleibt — eingeordnet wie in Vorschlag und Planer; eine feste Zeile und ein Plan, der begonnen hat (frühester Termin heute oder früher) oder durch die Anpassung so früh begänne, bleiben unangetastet | 🟡 Code (`service.GleicheLMFPlaeneAb`, `behalteKlassen`, `lmfPlanHatBegonnen`, `lmfPlanBegaenneSchon`; geschrieben über `service.SchreibeLMFPlan` wie „Plan speichern") + Einheits- und PG-Test | `internal/service/lmf_plan_abgleich.go`, `internal/service/lmf_plan_abgleich_test.go`, `internal/api/leser/lusd_lmf_plan_pg_test.go` |
| Sommerferien-Tabelle (Hessen, KMK) reicht mindestens zwei Jahre voraus                                                                       | 🟡 Selbstprüfung „Ferientabelle" + Horizont-Test (rot ab Januar 2029)                               | `internal/pkg/lmfplan/sommerferien.go`, `internal/bereitschaft/ferien.go`                   |

---

## Das Raster — die neunzehn Fragen, und ihre Frontend-Lesart

**Wann:** beim Formwechsel eines Schreibpfads (neuer Endpunkt, neuer Rumpf, andere
Speicher-Granularität) — nicht bei Kosmetik. Frage 12 zusätzlich bei JEDER Migration,
Frage 13 immer dann, wenn eine Tabelle, Spalte oder ein Feld ihre Bedeutung ändert, ohne
den Namen zu wechseln, Frage 14 bei jeder Migration und jedem Import, der vorhandene Werte
überträgt, umdeutet oder löscht. Die Fragen 15 bis 18 bei jeder Änderung an einer Maske,
einem Dialog oder einem Bildschirm, an dem gescannt wird; Frage 17 außerdem überall, wo ein
Pfad eine Tür zumacht oder auf einen fremden Dienst wartet. Frage 19 an jeder Tür, die
festlegt, wer etwas darf oder sieht oder wohin etwas geht, und an jeder, die etwas
Unumkehrbares tut. Die Durchgänge samt Funden stehen in
den Commit-Nachrichten (`git log --grep=Rasterdurchgang`), was davon offen ist in [OFFEN.md](OFFEN.md), die Bestands-Achse (bekannte Bugklasse × ganzer Baum) in
[sweeps.md](sweeps.md). Die kanonische Liste steht hier, weil sweeps.md hierher zeigt
und die Fragen sonst nur verstreut in den Durchgangs-Protokollen stünden.

1. **Konvention statt Regel** — was hält die Zusicherung: ein Constraint oder eine Verabredung zwischen Dateien?
2. **Spezialwert** — was bedeutet leer/0/nil/fehlend auf diesem Pfad — und meint der Nachbarpfad dasselbe?
3. **Zwei Wahrheitsquellen / zwei Türen** — dieselbe Regel, Liste oder Beschriftung zweimal formuliert; Paare, die nur zufällig einig sind. Ein Kommentar „wie bei …“ nennt so ein Paar; die andere Stelle wird gelesen, nicht geglaubt.
4. **Wer sieht was** — Recht an der Route (nicht nur am Menü), Objektbindung an den Angemeldeten.
5. **Stille Fehler** — meldet der Pfad Erfolg anhand der Wirkung oder anhand der Eingabe?
6. **Zeit** — Zeitzone, Reihenfolge, das Fenster zwischen zwei Schritten.
7. **Gate-Ehrlichkeit** — wurde das Gate rot gesehen? Kann es sich still überspringen? Rechnet der Test mit den Werten des Codes (Konstante, Schriftgröße, Rand) oder mit einer eigenen Abschrift? Eine Abschrift bleibt beim nächsten Umbau stehen, und der Test ist danach grün, ohne noch zu messen, was er behauptet.
8. **Lebenszyklus** — wie entsteht, altert und stirbt der Datensatz: Frist, Löschpfad, Papierkorb, Anonymisierung.
9. **Ausleitung** — wo verlässt eine Kopie die Anwendung (Datei, Mail, Export, Log, Fremdsystem)? Wer liest sie, wie lange lebt sie, ist sie verschlüsselt?
10. **Rückweg** — ist der Weg zurück begehbar und am Ergebnis bewiesen, nicht am Vorgang?
11. **Geteilter Zustand** — wer lädt ihn auf diesem Pfad, was gilt vor dem Laden und bei Fehlschlag, überlebt der Lader sein eigenes Ergebnis?
12. **Gegenrichtung Schema** — was TUT die Datenbank, das im Code nirgends steht? Fremdschlüssel mit Löschwirkung (CASCADE/SET NULL), CHECK-Bedingungen, Trigger; dazu, was sie ablehnt oder weiterträgt: Fremdschlüssel, an denen ein Löschen scheitert oder die ein Umbenennen weitertragen, und Eindeutigkeit, auch die eines Teilindex.
13. **Bedeutungswechsel unter gleichem Namen** — hat dieser Name seit gestern eine andere Bedeutung, und wer liest ihn noch in der alten?
14. **Datenlage** — was steht in den Zeilen, auf die der Pfad trifft, gemessen am echten Bestand und nicht an der Seed-Datenbank? Trägt die neue Regel jede Form, die dort vorkommt?
15. **Ungespeichertes** — was steht nur im Browser (getippt, gewählt, eingereiht), und was nimmt es weg: die Sperre, das Ende der Anmeldung, ein Wechsel der Ansicht, ein Neuladen, eine Rückfrage? Bleibt es stehen, oder sagt das Programm es vorher?
16. **Eingabeweg** — wohin geht ein Scan (Zeichenfolge und Enter), wenn dieser Bildschirm oder Dialog offen ist: in welches Feld, auf welchen Knopf? Ersetzt er, was im Feld schon steht, auch nach einem Klick hinein? Hört ein Feld, in das gescannt wird, auf das Enter?
17. **Ausfall** — wovon hängt der Pfad ab, das fehlen kann (Mailserver, Netz, Datenbank, Katalogdienste), und was kann die Person an der Theke dann noch tun? Macht der Pfad eine Tür zu: Wie kommt man in jedem dieser Fälle wieder hinein?
18. **Veralteter Stand** — zwischen Laden und Speichern liegt Zeit. Was schreibt der Pfad zurück, das die Person nicht angefasst hat, und was überschreibt er damit, wenn inzwischen ein anderer Arbeitsplatz, ein Import oder ein Hintergrundlauf gespeichert hat?
19. **Spur** — hinterlässt der Pfad einen Eintrag, an dem sich später ablesen lässt, wer was wann geändert hat? Steht darin genug, um die Änderung zu erklären, und kein Personenbezug, den die Tilgung nicht kennt?

### Zu Frage 12

Die ersten elf Fragen sehen vom Code aus auf die Daten. Frage 12 sieht zurück: auf das, was
die Datenbank ohnehin tut und wovon der Code nichts weiß. Zwei Beispiele aus der DDL, die
beim Lesen des Go-Codes nicht auffallen:

- `CONSTRAINT check_damage_item` verlangt genau eines von `exemplar_id`/`geraet_id`. Der
  Geräteschaden ist damit ausdrücklich vorgesehen; eine Rechnung, die per INNER JOIN mit dem
  Exemplar verbindet, verlöre ihn.
- An `buecher_titel` hängen Kinder mit `ON DELETE CASCADE`. Ein Löschpfad, der sie nicht
  nennt, nimmt still mit, was daran hängt, etwa einen wartenden Schüler oder eine
  angemeldete Klassensatz-Anforderung.

**Frage 1 („Konvention statt Regel") ist nicht dieselbe Frage:** Sie fragt, ob eine
Zusicherung des Codes von der Datenbank gehalten wird. Frage 12 fragt umgekehrt nach dem,
was die Datenbank ohnehin tut — und wovon der Code nichts weiß.

Mechanischer Teil: `internal/repository/schema_gegenrichtung_pg_test.go` friert die drei Inventare
ein (Stand 28.12.2026, an der Datenbank gemessen: 46 Fremdschlüssel mit Löschwirkung,
85 CHECK-Bedingungen, 35 Trigger). Jede
Schema-Änderung wird damit rot und verlangt die Antwort: **Wer behandelt die Folge?** Die
schon befragten Einträge tragen ihre Antwort als Kommentar; der Rest ist Arbeitsliste.

`internal/repository/schema_gegenrichtung_sperren_pg_test.go` friert drei weitere Inventare ein
(Stand 28.12.2026, an der Datenbank gemessen: 12 Fremdschlüssel, an denen ein Löschen
scheitert, 6, die eine Änderung des Schlüssels weitertragen, 37 Eindeutigkeitsregeln, davon
15 mit Bedingung). Hier lautet die Frage: **Wer läuft dagegen, und was bekommt er — einen
Satz oder einen Abbruch?**

Die Zahlen stehen hier zur Einordnung, nicht als Zusicherung — sie veralten mit jeder
Migration, und rot wird nicht dieser Satz, sondern das Gate.

Bewusst NICHT eingefroren: die 96 nullbaren Spalten. Ihre Gefahr ist die Bugklasse
„NULL-Scan", und die hat ihre eigene Antwort — echte Postgres-Tests je Lesepfad. Eine
Liste von 96 Namen wäre der Dateibaum und würde nichts aussagen.

Eine Frontend-Lesart hat Frage 12 nicht; das Gegenstück dort ist die Bugklasse „Nie
verdrahtet" (`docs/sweeps.md`): Felder, die der Server liefert und die niemand liest.

Zweite Schärfung ohne neue Nummer: *Wer läuft gegen die Regel?* Eine neue CHECK-Bedingung
oder ein Wächter-Trigger gilt für jeden Schreiber der beteiligten Spalten, nicht nur für die
Tür, die gerade entsteht. Die Antwort in der Ratsche zählt die Schreiber auf und sagt je
Schreiber, was er bekommt: einen Satz (400/409) oder einen Abbruch (500). „Die Datenbank hält
sie für jeden anderen Schreiber" ist wahr, aber keine Antwort darauf, was aus diesen
Schreibern wird.

### Zu Frage 13

Ein Name bleibt, seine Bedeutung wechselt — und niemand merkt es, weil der Code
weiterläuft. Beispiel: `schueler` ist eine SICHT auf `leser` mit `WHERE art = 'schueler'`
(Migration 124). Ein `UPDATE schueler` trifft damit beim Kollegium null Zeilen: eine stille
404, kein Fehler. Das ist nicht Frage 3 („zwei Wahrheitsquellen"): Ein solcher Pfad ist nicht
doppelt formuliert, er meint schlicht etwas anderes als vor dem Wechsel.

Mechanischer Teil: `docs/schreibpfade_gegen_sicht_test.go` führt die Schreibpfade gegen die
Sicht je Datei mit einer Begründung, warum die Filterung dort richtig ist: LUSD-Abgleich,
Versetzung, Anonymisierung der Ehemaligen, der Schülerlauf aus der bisherigen Bibliothekssoftware und eine Prüfhilfe der
Tests. Die Regel ist deshalb nicht „gegen eine Sicht schreibt man nicht", sondern: **Eine
neue Zeile ist eine Frage.**

Dazu eine Schärfung von Frage 12 ohne neue Nummer: *Wer räumt weg, was die Datenbank
selbst angelegt hat?* Das Inventar fragt bei Fremdschlüsseln in die Löschrichtung, bei
Triggern nur in die Anlegerichtung. Vier Trigger schreiben in fremde Tabellen, zwei davon
legen Zeilen an, die kein Go-Code je löscht.

### Zu Frage 14

Die dreizehn Fragen davor lesen Code und Schema; keine fragt die Zeilen, auf die eine
Änderung trifft. Eine Regel, die an der lokalen Datenbank entworfen ist, sieht dort oft nur
eine Form der Daten. Beispiel: Für Migration 135 („Klasse N wird Spanne N bis N") trug lokal
ein einziger Testtitel eine Klasse, am Testserver 153 Titel, darunter mehrjährige Bände mit
nur einem Jahr und Klassen, die der Signatur widersprechen.

Gemessen wird lesend am Testserver. Die lokale Datenbank ist ein Seed-Bestand; Fragen nach
Mengen, Verteilungen und Altformen beantwortet sie nicht.

Mechanischer Teil: `docs/migration_datenlage_test.go` verlangt ab Migration 145 von jeder
Migration, die vorhandene Zeilen ändert oder Daten wegnimmt, im Kopf einen Satz mit
„gemessen" und dem Datum oder „Ohne Messung:" mit Grund. Die Zeile beweist nicht, dass
gemessen wurde; sie stellt die Frage dort, wo die Migration entsteht.

### Zu den Fragen 15 bis 18

Die vierzehn Fragen davor lesen Code, Schema und Daten. Keine fragt nach dem, was zwischen
Mensch und Server liegt: nach der Eingabe, die der Server noch nicht kennt, nach dem Gerät,
das sie liefert, nach dem Dienst, der gerade fehlt, und nach dem Stand, der seit dem Laden
veraltet ist. Die Bugklassen dazu stehen in [sweeps.md](sweeps.md).

- **15 · Ungespeichertes.** Hinter dem Sperrbildschirm bleibt die Anwendung stehen,
  ausgeblendet und träge; eine offene Rückfrage ist dort nicht zu sehen. Der
  Verlassen-Schutz (`uiStore.verlassenSperre`, beim LMF-Planer, bei der Buchmaske, bei
  „Stammdaten bearbeiten" und in den Einstellungen) wird beim Wechsel des Menüpunkts und beim
  Schließen des Fensters gefragt, bei den beiden Masken auch an ihrem Schließen- oder
  Zurück-Knopf, bei der Buchmaske beim Wechsel des Reiters im Medienkatalog, in den
  Einstellungen beim Wechsel der Kategorie (`frontend/e2e/einstellungen-verwerfen.spec.js`), an
  der Theke bei Escape und bei der
  Schnellrückgabe, und beim Abmelden, auch am Sperrbildschirm. Ein Fenster (`ui/Dialog`) bleibt bei
  einem Klick daneben offen, sobald etwas eingetragen ist (`frontend/e2e/fenster-klick-daneben.spec.js`).
  An der Theke bucht bei Ungespeichertem kein Scan, und die Akte lädt bei
  offener Maske erst nach dem Schließen neu. Frage 8 fragt in der Frontend-Lesart
  das Gegenteil: was beim Verlassen zurück auf Anfang muss.
- **16 · Eingabeweg.** Ein Handscanner ist eine Tastatur und tippt in das, was den Fokus hat.
  Ein Feld, in das gescannt wird, hat nach dem Öffnen den Fokus und hört auf Enter
  (`frontend/e2e/buch-anlegen-handscanner.spec.js`). Wo nacheinander gescannt wird
  (Theke, Bücherstapel, Inventur), holt sich das Scanfeld das Zeichen auch dann, wenn der Fokus daneben
  steht, sonst ginge der Scan still verloren (`frontend/e2e/kiosk-scannerfokus.spec.js`,
  `frontend/src/lib/components/inventur/Inventur.scan.test.js`). „Anfragen“ hat kein Scanfeld und zählt
  ihn, wo der Fokus auch steht (`frontend/src/lib/components/anfragen/Anfragen.test.js`), ebenso die
  Titelsuche beim Bestellen. Auf jeder anderen Seite sagen Ton und Meldung, dass er nicht zählt, und sein
  Enter drückt den zuletzt geklickten Knopf nicht noch einmal (`frontend/e2e/scan-ohne-feld.spec.js`).
  In den Rückfragen der Theke drückt es keinen Knopf (`frontend/src/lib/components/omnibox/scanOhneFokus.js`,
  `frontend/e2e/theke-scan-reihe.spec.js`) und schließt den Hinweis „Ins Abholfach legen“ in keiner
  Ansicht (`frontend/src/lib/components/ui/AbholfachDialog.theke.test.js`), und im Passwortfeld gilt
  ein Scan nicht als Passwort (`frontend/src/lib/utils/scanErkennung.js`,
  `frontend/e2e/sperre-scan.spec.js`). In einem Fenster drückt er keinen Knopf, und Ton und Meldung sagen,
  dass er nicht zählt (`frontend/src/lib/components/ui/Dialog.test.js`,
  `frontend/src/lib/utils/scanSchutz.test.js`). Ein Feld für eine Nummer und jedes Suchfeld trägt danach
  genau die gescannte, auch wenn schon eine dastand (`frontend/e2e/scan-ersetzt-nummer.spec.js`). Hält die
  Akte ungespeicherte Stammdaten, bucht die Theke keinen Scan (`frontend/e2e/theke-stammdaten-offen.spec.js`);
  ein Scan in ihre Maske gilt der Ausweisnummer oder der Bemerkung, wenn der Cursor dort steht, sonst sagt
  eine Meldung, dass er nicht zählt (`frontend/src/lib/components/leserakte/LeserBearbeiten.test.js`).
- **17 · Ausfall.** Das Speichern eines Titels fragt keinen Katalogdienst
  (`internal/api/katalog/speichern_ohne_katalogdienste_pg_test.go`). Ohne Netz wird nicht gesperrt, und ein
  Ausfall des Mailservers zählt nicht als Fehlversuch und sperrt niemanden aus (Migration 155).
- **18 · Veralteter Stand.** Eine Maske schickt, was sie seit dem Öffnen geändert hat, und die
  Tür schreibt, was der Rumpf nennt; den Bestand eines Titels schickt die Maske mit der Zahl
  vom Öffnen, und der Server lehnt bei abweichendem Stand ab. So halten es Titel, Leserakte,
  Benutzer, Gerät, Lieferant und die Kategorien der Einstellungen
  (`internal/api/katalog/titel_genannte_felder_pg_test.go`, `frontend/e2e/buchmaske-zwei-plaetze.spec.js`,
  `frontend/e2e/leserakte-zwei-plaetze.spec.js`, `benutzer-nur-geaendertes.spec.js`,
  `geraet-nur-geaendertes.spec.js`, `lieferant-nur-geaendertes.spec.js` und
  `einstellungen-kategorien.spec.js` in `frontend/e2e/`). Ändern zwei Plätze dasselbe Feld,
  gilt der spätere Eintrag. Eine Kategorie gibt den Stand beim Öffnen mit, auch die Vorgabe
  für eine nie gesetzte Einstellung: Verglichen mit dem rohen Wert vom Server wiche die
  Vorgabe immer ab und ginge bei jedem Speichern mit. Der LMF-Planer hat für dieselbe Lage ein
  Signal über die Live-Leitung (`fremdesSignal`).

Ein Gate hat von den vier Fragen nur ein Teil von 17 (die Fristen an den Aufrufen mit
Mailversand, `internal/api/mail_routen_frist_test.go`). Für 16 gibt es ein Muster
(`page.keyboard.type` und Enter ohne Klick, `frontend/e2e/kiosk-scannerfokus.spec.js`;
mit verzögerter Antwort `frontend/e2e/inventur-scan-reihe.spec.js`), für 18 den Test mit
zwei Plätzen (`frontend/e2e/buchmaske-bestand.spec.js`,
`frontend/e2e/leserakte-zwei-plaetze.spec.js`), für 15 den Test mit der Maske vor und nach
der Sperre (`frontend/e2e/sperre-ungespeichertes.spec.js`).

Schärfungen ohne neue Nummer, je mit dem Test, der die Antwort an einer Stelle hält:

- **Frage 3, der einzige Auslöser:** Blendet eine Änderung ein Element aus oder nimmt sie es
  weg — was hat nur dieses Element ausgelöst? (`e2e/cover-grossansicht.spec.js`: das
  Miniaturbild der Ausleihliste öffnet die Großansicht des Covers.)
- **Frage 3, die Prüfung der Schwester:** Führen zwei Türen zum selben Vorgang, prüft jede,
  was die andere prüft? (`internal/repository/schaden_melden_ausleihe_pg_test.go`: „Verlust melden"
  in der Akte prüft wie der Bescheid, ob die Ausleihe noch läuft.)
- **Frage 5, der zweite Versuch:** Was geschieht beim zweiten Mal — Doppelklick, erneutes
  Senden nach einer Zeitüberschreitung, zweiter Lauf?
- **Frage 5, das Formular nach dem Ladefehler:** Zeigt eine Maske nach einem gescheiterten
  Abruf leere Felder, schreibt „Speichern" sie über die echten Werte
  (`MailEinstellungen.test.js`; `ui/LadeFehler`).
- **Frage 5, was der Browser verweigert:** Ein Fenster, das der Popup-Blocker nicht aufgehen
  lässt, ein abgebrochener Druckdialog, eine verweigerte Kamera: Vermerkt der Pfad trotzdem einen
  Erfolg? Ein Vermerk folgt der Wirkung, die das Programm sehen kann
  (`frontend/src/lib/components/etiketten/etikettenDruck.test.js`: Ohne offenen Tab bleiben die
  Etiketten auf der Liste).
- **Frage 6, die Reihenfolge als Schutz:** Trägt eine Prüfung nur, weil eine Anweisung davor
  eine Zeile sperrt? Dann steht die Reihenfolge in einem Test
  (`internal/repository/bestand_gleichzeitig_pg_test.go`: Der Vergleich mit dem gesehenen Bestand zählt
  erst nach dem UPDATE des Titels).
- **Frage 8, was liegen bleibt:** Der Lebenszyklus gilt auch für Dateien auf der Platte und
  für Einträge im Speicher des Browsers, nicht nur für Zeilen — und für Schwebendes, das an
  der Seite hängt statt an seinem Bauteil, etwa eine Sprechblase über der geleerten Theke
  (`actions/tooltip.js`).
- **Frage 10, der Übergang:** Was lebt über ein Update oder einen Rückbau hinweg — offene
  Fenster mit dem alten Programm, laufende Anmeldungen, eingereihte Vorgänge,
  zwischengespeicherte Seiten, abgelegte Antworten — und versteht jede Seite die Form der anderen?
  (Die neuere Startseite nach einem Rückbau: ARCHITEKTUR.md 8.6; die Antwort auf einen Scan:
  `internal/api/theke/testdata/ablage.json`.)
- **Frage 11, die Ablage unter einem Schlüssel:** Liegt ein Ergebnis unter einem Schlüssel, den
  auch eine andere Anmeldung vorlegen kann, in der Fassung, die der erste Absender lesen
  durfte? Die Warteschlange der Theke gehört dem Rechner, nicht der Person
  (`internal/api/theke/nachbuchen_sperrgrund_pg_test.go`).
- **Frage 14, die Menge:** Schneidet der Pfad an einer Grenze ab, und sagt er es?
- **Frage 14, die Zeile ohne den Pflichtwert:** Verlangt eine Maske oder ihre Tür beim Ändern
  ein Feld, das Zeilen im Bestand nicht tragen? An Zeilen mit dem Wert fällt es nie auf; in
  der bisherigen Bibliothekssoftware trägt etwa jeder fünfte Titel keine ISBN
  (`internal/api/katalog/titel_ohne_isbn_pg_test.go`). Dazu gehört die Zeile, deren Wert die Prüfung
  nicht besteht: Eine Tür prüft, was sich ändert.
- **Frage 16, der Scan vor der Antwort:** Was geschieht mit dem nächsten Scan, solange die
  Antwort auf den vorigen aussteht — fragt er neu, oder schließt er sich dem laufenden Ablauf
  an, und zu welcher Eingabe gehört dann die Antwort? (`isbnAbfrage.test.js`.) Ein
  Handscanner wartet nicht: Ist das Feld gesperrt oder ohne Fokus, solange die Anfrage läuft,
  geht der nächste Scan verloren, ohne Meldung. Inventur und Theke reihen Scans deshalb ein;
  an der Theke fällt dieselbe Nummer weiter weg, und ging ein Scan nicht glatt durch, wird der
  Rest nicht gebucht und genannt (`frontend/e2e/inventur-scan-reihe.spec.js`,
  `frontend/e2e/theke-scan-reihe.spec.js`, `frontend/src/lib/stores/omniboxScanReihe.test.js`).
- **Frage 16, was wartet:** Reiht ein Scanfeld Scans ein, bucht es sie in dem Zustand, den
  der Scan davor hinterlassen hat. Was geschieht mit den wartenden, wenn der Scan davor
  scheitert, eine Rückfrage aufgeht oder jemand den Zustand von außen ändert (Escape,
  Abmelden)? Die Reihe der Theke hält nach jedem Scan an, der nicht glatt durchging
  (`frontend/src/lib/stores/omniboxScanReihe.test.js`); ein Ausweis, der dabei noch unterwegs
  ist, öffnet danach kein Konto und wird ohne Netz nicht gemerkt, die Antwort auf ein Buch
  kommt an (`omniboxReihe.svelte.js`, `verwirfWartende`), und jeder gescheiterte Scan gibt den
  Fehlerton (`frontend/src/lib/stores/omniboxAntwortArten.test.js`), auch der einer Nummer, die
  niemand kennt (`frontend/src/lib/stores/omniboxUnbekannteNummer.test.js`).
- **Frage 17, die Fristenkette:** Welche Frist endet zuerst — die der Oberfläche, die des
  Servers, die des fremden Dienstes —, und was sieht die Person, wenn die Oberfläche zuerst
  aufgibt? Der Server arbeitet dann weiter, seine Antwort sieht niemand, und der zweite
  Versuch trifft eine Arbeit, die schon geschehen ist (`internal/api/mail_routen_frist_test.go`).
- **Frage 17, der Fehlerfall an der Oberfläche:** Was steht da, wenn der Server einen Fehler
  meldet, nicht erreichbar ist oder ein Teil mehrerer Anfragen scheitert? Die Meldung des Servers
  auf Deutsch, und nichts als erledigt vermerkt (`frontend/src/lib/apiFetch.test.js`,
  `frontend/src/lib/components/buchakte/ExemplarLoeschen.test.js`). Geprüft wird durch
  Herbeiführen im Browser ([ARCHITEKTUR.md](ARCHITEKTUR.md) 8.14).
- **Frage 18, die jüngste Öffnung:** Fordert ein Bildschirm nacheinander zwei Inhalte an
  (zweiter Klick, „Neu"), welche Antwort gilt, wenn die erste später ankommt?
  (`frontend/e2e/titel-oeffnen-rennen.spec.js`.)

### Zu Frage 19

Die achtzehn Fragen davor fragen, ob ein Pfad das Richtige tut. Keine fragt, ob sich später
ablesen lässt, dass er es getan hat. Beispiel: Die Rechte-Matrix entscheidet an jeder Route,
wer welche Daten sieht; ohne Eintrag ließe sich nicht nachsehen, wer einer Rolle wann ein
Recht gab (`internal/api/benutzer/rechte_matrix_protokoll_pg_test.go`).

Gefragt wird an jeder Tür, die festlegt, wer etwas darf oder sieht (Rechte, Konten, Sperren),
wohin etwas geht (Adressen für Mahnlisten und Bestellungen, Mailserver, Vorlagen) oder die
etwas Unumkehrbares tut (löschen, anonymisieren, aussondern, zusammenführen). Die zweite
Hälfte der Frage hält die Gegenrichtung: Was in einen Eintrag kommt, bleibt bis zur
Audit-Aufbewahrung; Werte einer Person darin muss die Tilgung kennen
(`internal/repository/protokoll_personenbezug_test.go`).

Ein Gate hat die Frage nicht. Durchgesehen am 08.10.2026: die 107 Anmeldungen ändernder
Routen (POST, PUT, PATCH, DELETE) gegen die Stellen, die in `audit_log` oder `audit_logs`
schreiben. Einen Eintrag schreiben unter anderem die Zuordnung der Klassenleitungen, die
Mail-Vorlagen, die Lieferanten, die Verlängerung der Lernmittel einer ganzen Klasse
(`internal/api/verwaltung_protokoll_pg_test.go`) und die Schlagwort-Pflege beim Zusammenführen,
Umleiten und Löschen (`TestSchlagwortPflege_UnumkehrbaresStehtImProtokoll`). Ohne Eintrag
bleiben Türen, die nichts von dem tun, was die Frage nennt, oder deren Zeile die Person
selbst festhält:

- Theke: ausleihen und zurücknehmen, auch nach einem Netzausfall (die Ausleihe trägt, wer sie
  gebucht und wer sie beendet hat), eine Ausleihe verlängern, eine Vormerkung anlegen oder
  löschen, eine Meldung nach Netzausfall bearbeiten (die Meldung trägt, wer sie bearbeitet
  hat). Die Ausleihe nennt ihre Bearbeiter nur bis 14 Tage nach der Rückgabe
  (`repository.BearbeiterKennungTage`); als Spur trägt sie deshalb nur das Ausleihen und
  Zurücknehmen selbst.
- Leser: einen Leser von Hand anlegen, sein Foto. Ändern, sperren, löschen, wiederherstellen
  und zusammenführen schreiben einen Eintrag.
- Katalog: Titel anlegen und ändern, Signatur, Lernmittel, Schlagworte am Titel, Auflagen
  zusammenlegen und lösen, Cover, den Barcode eines Exemplars ändern, ein Schlagwort umbenennen
  oder als Filter setzen, ein Fach anlegen, umbenennen oder löschen (gelöscht wird nur eins,
  an dem kein Titel hängt), eine Signatur anlegen, benennen oder löschen (gelöscht wird nur eine,
  die kein Titel trägt), Listenimport.
- Inventur: beginnen (die Inventur trägt, wer sie begonnen hat), scannen, abbrechen (verwirft
  die Zählung, bucht nichts ab).
- Druck und Etiketten: Etiketten, Ausweise, Mahnbriefe, das Layout der Ausweise.
- Bestellung: aufgeben, bestätigen, den Link für den Lieferanten erneuern, die Bestätigung des
  Lieferanten. Die Bestellung selbst ist der Beleg; der Wareneingang schreibt einen Eintrag.
- Geräte, Wünsche und Meldungen des Kollegiums, Klassensatz-Reservierungen, die Sperre des
  Bildschirms, An- und Abmelden.

Das Aussondern steht mit der Person im Protokoll, auch auf diesen fünf Wegen: der Status in
der Buchakte, ein kleinerer Bestand in „Titel bearbeiten", der Abschluss einer Inventur,
„Verlust oder Schaden melden" in der Leserakte und der Verlust im Schadensersatz-Bescheid
(`repository.protokolliereAussonderung`, `TestAussondern_StehtMitDerPersonImProtokoll`). Der
Eintrag nennt Bearbeiter, Weg und Grund; den Grund liest er vom Exemplar. Nach einem Verlust
oder Schaden nennt er auch die Forderung (`schadensfall_id`), und damit, wer sie angelegt hat.
Die Zustandsnotiz steht nicht darin: Sie ist Freitext, kann eine Person nennen und bliebe bis
zur Audit-Aufbewahrung. Das Abgangsbuch liest diese Einträge nicht, es zählt im Protokoll nur
gelöschte Exemplare ohne Zeile in `geloeschte_exemplare` (`aktion = 'DELETE'`).

### Frontend-Lesart

Das Raster wird leicht nur am Server gelesen („Schreibpfad" = Handler, „Tür" = Endpunkt).
Dieselben Fragen, übersetzt für die Oberfläche:

| Frage                  | Backend-Begriff                             | Frontend-Begriff                                                                                                                                  |
| ---------------------- | ------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------- |
| 2 · Spezialwert        | leer/0/nil im Rumpf                         | ein geleertes Zahlenfeld wird beim Umrechnen zur 0 — „nicht anfassen" und „kein Stück" sind dann dieselbe Eingabe (etwa der Bestand in der Buchmaske) |
| 3 · zwei Türen         | zweiter Endpunkt schreibt denselben Zustand | zweiter Ort für denselben Zustand: Komponenten-State neben dem Store, localStorage neben dem Backend (Multi-PC!)                                  |
| 5 · stille Fehler      | 200 ohne Wirkung                            | Ladefehler ohne Fehlerzustand — ein catch, das alten Inhalt stehen lässt und nichts anzeigt; Erfolgsmeldung aus der Eingabe statt aus der Antwort; ein Knopf, dessen Weg ohne Anfrage und ohne Meldung endet |
| 6 · Zeit               | Zeitzone, Tx-Fenster                        | Antwort-Reihenfolge: überholt die langsame Antwort die schnelle? Sequenznummer wie im bestellStore                                                  |
| 8 · Lebenszyklus       | Frist, Löschjob                             | Bediener- und Ansichtswechsel: welcher State muss beim Verlassen zurück auf Anfang — und welcher Code tut das wirklich?                           |
| 10 · Rückweg           | Weg zurück, am Ergebnis bewiesen            | Ein Knopf, dessen Wirkung nichts zurücknimmt (löschen, verwerfen, zusammenführen), fragt vorher (Rückfrage aus stores/bestaetigung.svelte.js), erst recht neben einem häufigen Knopf; was sich zurücknehmen lässt, fragt nicht (Auflage lösen) |
| 11 · geteilter Zustand | Wächter/Lader je Pfad                       | wer lädt den Store auf DIESEM Einstieg — und unmountet das Ergebnis seinen eigenen Lader? Prüft ein Wächter gegen die geladene Liste statt gegen den Datensatz, entfällt er, sobald der Datensatz nicht in ihr steht |

Die übrigen Fragen bis 14 (1, 4, 7, 9) gelten wörtlich auch vorn — Frage 4 heißt dort:
das Recht steuert das Menü UND die Route, nie nur eines von beiden. Die Fragen 15 bis 18
sind an der Oberfläche gestellt; am Server heißt 17 „welche Frist hat der Aufruf nach
außen, und was antwortet die Tür, wenn sie abläuft?" und 18 „prüft die Tür beim Schreiben,
ob der Stand noch der gelesene ist?". Frage 19 ist am Server gestellt.

---

## Testebenen — wofür welche

| Ebene                          | Beantwortet                          | Beispiel                               |
| ------------------------------ | ------------------------------------ | -------------------------------------- |
| Unit (pgxmock)                 | Stimmt die Go-Logik?                 | Ausleihlimit, Vormerkkonflikt          |
| **DB-Integration (echtes PG)** | Hält die DB die Invariante wirklich? | `chk_aussonderung_grund` lehnt NULL ab |
| e2e (Playwright)               | Funktioniert der Weg durch die App?  | Inventur-Verlust bucht korrekt aus     |

Die mittlere Ebene ist nicht ersetzbar: pgxmock kennt keine Constraints, und e2e läuft nur
Happy-Paths.

Die 🟡-Ausleihregeln prüfen Unit-Tests (`internal/service/ausleihe_am_leser_test.go`); die
🟢-Invarianten Integrationstests gegen echtes Postgres 18 im CI-Service-Container
(`internal/db/bedingung_*_pg_test.go`): Jede Verletzung wird provoziert und muss am erwarteten
Constraint scheitern, jeder gültige Wert muss durchgehen. Ohne Datenbank überspringen sie
sich; `TestDBTestsLaufenInCI` stellt sicher, dass das **in CI** nicht unbemerkt passiert.
`internal/db/migrationen_drift_test.go` hält die Liste der Migrationen in `schema.sql` gegen die
Dateien.

## Offene Arbeit

Offene Arbeit steht in [OFFEN.md](OFFEN.md).
