# Offene Arbeit

Stand: 18.12.2026

Oben der Fahrplan: je Schritt eine Zeile mit Kästchen, in der Reihenfolge der Arbeit. Die Nummer
in Klammern führt zu den Einzelheiten. Einen zweiten Ort für Offenes gibt es nicht; wie die Liste
geführt wird, steht am Ende.

---

## Fahrplan

### Etappe 1: am Schulserver

Der Echtbetrieb beginnt am Schulserver mit einer leeren Datenbank und der Übernahme aus der bisherigen Bibliothekssoftware
(entschieden am 28.09.2026). R7, R8 und R9 sind Risiken aus [ARCHITEKTUR.md](ARCHITEKTUR.md)
11.1.

- [ ] Am Schulserver einrichten: Netze der Schule für den Eingang ([DEPLOYMENT.md](DEPLOYMENT.md),
  Abschnitt 3), verschlüsselte Platte (7.13), Sicherung außer Haus (7.3, R8),
  Uptime-Signal (7.5, R9), Eigentumsvermerk der Etiketten (4.24), Frist bis zum Sperrbildschirm
  (9.9), Uhr für den Klartext-Rest ([DEPLOYMENT.md](DEPLOYMENT.md), Abschnitt 6). Danach
  nachsehen: Admin-Konten, Verbindung zur DNB (7.8).
- [ ] Abnahmen mit echten Daten. (7.7)
- [ ] Wiederherstellung an einem fremden Ziel proben, allein mit dem Pflegekonzept. (7.4, R7)

### Bei dir

Nur, was kein Test leisten kann.

- [ ] Unter Einstellungen → Lieferanten den Nachlass jedes Lieferanten ansehen; wer keinen gibt,
  bekommt 0 %. (5.276)
- [ ] Frage: Kleben Etiketten mit einer Nummer „B-…“ aus der Zeit am Testserver an Büchern? (7.2)
- [ ] Schulbücher, die in der bisherigen Bibliothekssoftware kein „LMF“ trugen, auf „Lernmittel“ umstellen. (7.2)
- [ ] Die Blätter des Programms einmal auf Papier ansehen. (7.10)
- [ ] Mit dem Scanner je ein Etikett aus der bisherigen Bibliothekssoftware, ein gedrucktes Etikett und eine ISBN mit Preiszusatz
  scannen. (7.10)
- [ ] Das Blatt mit den zwei Schlüsseln ausfüllen. (9.9, R7)
- [ ] In Excel für Windows eine kleine Leserliste anlegen und in jedem CSV-Format speichern, das
  „Speichern unter" anbietet; die Dateien gibst du mir. (7.10)

### Nebenbei

- [x] Bestellungen: Nachlass je Topf am Lieferanten, im Warenkorb, an der Bestellung, in Mail und
  Anschreiben; der Topf überall auf einen Blick, auch im Wareneingang. (5.273)
- [ ] Alte Stände und Texte auf GitHub bereinigen (Schritt 2), sobald die IT 7.11.2 oder neuer
  eingespielt hat; vorher deine Antwort auf die Frage zu den Texten. (5.277)
- [ ] Buchakte: Wer ein bestelltes Exemplar sperrt, verliert die Sperre beim Einbuchen; entscheiden, ob
  es dafür einen eigenen Stand „Bestellt“ gibt. (5.268)
- [x] CI: `internal/pdf` braucht unter `-race` bis nah an die zehn Minuten, die ein Paket hat;
  den größten Teil trägt ein Test der Etiketten. (5.278)
- [ ] Signaturen: Die Bücher einer Signatur sortieren noch nicht per Klick auf den Spaltenkopf;
  entscheiden, welche Spalten, damit die Tabelle bei 1280 px neben die Liste passt. (5.279)
- [x] Betriebsbereitschaft: Der Hinweis bei überfälligen Löschroutinen nennt die Container-Logs;
  entscheiden, ob er auf „Einstellungen → Fehler im Log“ zeigt. (5.280)

### Vielleicht einbauen

- [x] Zugangs- und Abgangsbuch: Die Barcodes aus der bisherigen Bibliothekssoftware eines Klassensatzes stehen einzeln statt als
  „erste – letzte“. (5.235)
- [ ] Zugangs- und Abgangsbuch am Bildschirm: Eine Zeile mit vielen verstreuten Barcodes zeigt höchstens
  drei Zeilen, der Rest zum Aufklappen. (5.235)
- [ ] Gesuchte Bücher: Kontoauszug und Abgängerliste nennen ein gesuchtes Buch „überfällig“, die
  Buchakte zeigt kein „Gesucht“. (5.269)
- [ ] Gesuchte Bücher: Die Überfällig-Automatik an der Theke zählt ein gesuchtes Buch weiter mit.
  (5.270)
- [ ] Kachel im Medienkatalog und Treffer an der Theke nennen nur die Signatur des Titels, nicht die
  eigenen der Exemplare. (5.271)
- [ ] Bestellungen: Über dem Warenkorb, den alle teilen, steht „Deine Bestellung“. (5.272)
- [ ] Wareneingang: Bucht man die Titel einer Bestellung einzeln ein, nennen die Meldung und
  „Etiketten drucken“ nur die Exemplare des letzten Klicks. (5.281)

### Termin

- [ ] Ab dem 20. Oktober 2027: Node 27, nach der Regel „immer die aktive LTS"
  ([PFLEGEKONZEPT.md](PFLEGEKONZEPT.md), Abschnitt 4).

---

## Einzelheiten

Beleg und nächster Schritt je Punkt. Die Nummern bleiben fest; Kommentare im Code nennen sie als
Herkunft.

### 4.24 Eigentumsvermerk auf neuen Etiketten

Neue Etiketten der Schülerbücherei tragen den Wortlaut der alten Etiketten aus der bisherigen Bibliothekssoftware (entschieden
am 28.09.2026). Er wird beim Einrichten unter Einstellungen → Schule eingetragen; ohne Eintrag
trägt ein neues Etikett keinen Vermerk.

### 5.235 Lange Barcode-Zeilen in Zugangs- und Abgangsbuch am Bildschirm

Eine Zeile des Bestandsbuchs trägt alle Barcodes eines Titels von einem Tag; fortlaufende ab drei
stehen als „erste – letzte“, die Etiketten aus der bisherigen Bibliothekssoftware nach ihrer
Exemplarnummer (`barcodeText` in `internal/bestandsbuch/zeilen.go`). Verstreute Nummern bleiben
einzeln, am ehesten im Abgangsbuch, wenn einzelne Bücher eines Satzes ausgesondert werden; eine
solche Zeile steht am Bildschirm über viele Zeilen.

Vorschlag, nur wenn eine solche Zeile auftaucht: am Bildschirm höchstens drei Zeilen, der Rest zum
Aufklappen. M3 Lists, Guidelines: „Limit supporting text to one to three lines“; „List items
containing other list items can expand and collapse“. Das Blatt bleibt vollständig. In `ui/` gibt
es kein Bauteil zum Aufklappen einer Zelle.

Entschieden am 15.12.2026: vorerst so lassen. Nächster Schritt: bauen, wenn es gewünscht wird.

### 5.268 Sperre an einem bestellten Exemplar

Wer ein bestelltes Exemplar in der Buchakte mit einer Sperre speichert, verliert sie beim Einbuchen.
Die Maske wählt für bestellte schon „Gesperrt“ vor, deshalb ist eine gewollte Sperre am Exemplar
nicht zu erkennen.

Vorschlag: in der Buchakte ein eigener Stand „Bestellt“.

Nächster Schritt: entscheiden, ob er gebaut wird, vorher mit Bild.

### 5.269 Gesuchte Bücher auf Kontoauszug, Abgängerliste und Buchakte

Ein gesuchtes Buch wird nicht gemahnt (FACHKONZEPT §3). Der Kontoauszug druckt es trotzdem fett als
„überfällig“ und zählt es im Satz „… überfällig. Bitte gib es so bald wie möglich zurück.“ mit
(`repository.LadeKontoauszugBuecher`, `internal/pdf/kontoauszug.go`); das Blatt geht an den Leser,
bei Abgängern über die Klassenleitung. Die Abgängerliste zählt es ebenso als überfällig
(`abgaenger_liste.go`). Die Buchakte zeigt im Reiter „Ausleiher“ kein „Gesucht“
(`AusleiherListe.svelte`), die Leserakte schon.

Vorschlag: auf dem Kontoauszug „gesucht seit …“ statt „überfällig“, im Satz nicht mitgezählt
(`sqlAusleiheNichtGesucht`); die Abgängerliste zählt wie der Kontoauszug; in der Buchakte der Chip
„Gesucht“ wie in der Leserakte (`ui/StatusChip`).

Entschieden am 15.12.2026: vorerst so lassen. Nächster Schritt: bauen, wenn es gewünscht wird.

### 5.270 Überfällig-Automatik und gesuchte Bücher

Die Überfällig-Automatik an der Theke (`repository.ZaehleUeberfaelligeAusleihen`, FACHKONZEPT §2.2)
zählt ein gesuchtes Buch weiter mit: Beim Ausleihen eines Bibliotheksbuchs erscheint ihr Hinweis,
den man übergehen kann, beim Schulbuch nicht. Die Anzeige „Überfällig“ in der Leserdatei folgt
derselben Regel (`leser_liste.go`).

Vorschlag: beide lassen gesuchte Bücher aus (`sqlAusleiheNichtGesucht`).

Entschieden am 15.12.2026: vorerst so lassen. Nächster Schritt: bauen, wenn es gewünscht wird.

### 5.271 Signatur auf Kachel und Theken-Treffer

Die Kachel im Medienkatalog (`BuchKarte.svelte`) und der Treffer der Titelsuche an der Theke
(`TitelTreffer.svelte`, `repository.FindeTitelUnscharf`) nennen nur die Signatur des Titels. Stehen
Exemplare unter einer eigenen Signatur, nennt nur der Kopf der Buchakte alle
(`signaturenDerExemplare`). Falsch ist die Kachel, wenn kein Exemplar mehr unter der Signatur des
Titels steht; dann hilft es, die Signatur des Titels in der Titelmaske zu ändern.

Vorschlag: alle Signaturen der Exemplare, die häufigste zuerst; bei zwei Signaturen wird der Text
gekürzt.

Entschieden am 15.12.2026: vorerst so lassen. Nächster Schritt: bauen, wenn es gewünscht wird.

### 5.272 Überschrift über dem geteilten Warenkorb

Die Bücherei hat einen Warenkorb, den alle teilen, die Bestellungen verwalten dürfen
([FACHKONZEPT.md](FACHKONZEPT.md) 7, „Warenkorb“). Darüber steht „Deine Bestellung“
(`BestellEntwurf.svelte`), als gehöre er dem angemeldeten Konto.

Nächster Schritt: eine Überschrift vorschlagen, die den geteilten Warenkorb nennt, mit Bild;
geändert wird sie nur auf Auftrag.

### 5.276 Nachlass der vorhandenen Lieferanten

Migration 212 trug jedem Lieferanten, der schon in der Liste stand, 12 % für die Lernmittelfreiheit
und 10 % für Schülerbücherei und Spende ein. Gibt einer keinen Nachlass, stehen bei ihm Summe der
Bestellung und Einkaufspreis der Exemplare zu niedrig, und die Mail nennt den Nachlass im Betreff.

Nächster Schritt: die Liste unter Einstellungen → Lieferanten einmal durchsehen und bei einem
Lieferanten ohne Nachlass 0 eintragen.

### 5.277 Alte Stände und Texte auf GitHub bereinigen

Schritt 1 ist online (cd183b442): Dateien und neue Texte nennen nur noch die „bisherige
Bibliothekssoftware“. Schritt 2 schreibt die alten Stände um und ersetzt die alten Texte auf GitHub
(23 Versionsbeschreibungen, 24 Issues und Pull-Requests, 14 Kommentare). Er ist vorbereitet und an
einer Kopie geprüft; die Unterlagen liegen außerhalb des Repositorys. Seit 7.11.2 (de03eef31) findet
das Update den Stand am Server auch nach dem Umschreiben.

- Offene Frage: Dürfen die alten Texte mit deinem GitHub-Zugang geändert werden? Empfehlung: ja.
- Reihenfolge: Die IT spielt 7.11.2 oder neuer ein, du meldest es, dann wird hochgeladen.
- Danach den Testserver einmal neu ausrichten ([DEPLOYMENT.md](DEPLOYMENT.md) 2.4). Alte Fassungen
  von Pull-Request-Seiten und geänderten Texten zeigt GitHub weiter, bis sein Support sie löscht;
  den Text an den Support schreibe ich.

Nächster Schritt: deine Antwort auf die Frage, dann deine Meldung, dass die IT eingespielt hat.

### 5.279 Sortieren im Regal unter Signaturen

Die Bücher einer Signatur (Systematik & Schlagworte → Signaturen) sortieren noch nicht per Klick.
Gebaut war es in f704c3649 (Ordnung am Server vor der Kappung von 500, fünf Köpfe, die Ordnung
bleibt auf dem Weg zurück aus der Buchakte) und ist im Commit danach zurückgestellt: Jeder
Sortierkopf ist 22 px breiter, und `signaturen.spec.js` („Signaturen bei 1280 px“) verlangt, dass
alle Spalten neben der Liste im Bild bleiben. Gemessen bei 1280 px: 562 px Platz; eine Signatur mit
14 Zeichen passt noch (2 px Luft), jedes weitere Zeichen kostet rund 9 px, die 24 Zeichen im Test
brauchen 646 px. Die Liste links ist für zehn Zeichen gebaut, mit „ / Mül“ sind es 16.

- Offene Frage: Sollen nur Signatur, Titel und Autor sortieren (Exemplare und Verliehen ohne
  Pfeil, das spart 44 px, Signaturen bis 19 Zeichen passen), und der Breitentest prüft mit einer
  Signatur in echter Länge statt mit 24 Zeichen? Empfehlung: ja.
- Andere Wege: die Liste links schmaler (sie ist bei 1280 px 390 px breit, mindestens 320), oder
  die Tabelle rollt bei langen Signaturen waagerecht.

Nächster Schritt: deine Antwort, vorher ein Bild.

### 5.281 Etiketten nach dem Einbuchen in mehreren Schritten

Nach dem Einbuchen meldet eine Snackbar „Eingebucht. N Exemplare brauchen noch ein Etikett.“ mit
dem Knopf „Etiketten drucken“ (`Bestellwesen.svelte`). Zahl und Druckauftrag umfassen nur die
Exemplare dieses Klicks. Bucht man zwei Titel einer Bestellung nacheinander ein, ersetzt die zweite
Meldung die erste samt Knopf, und der Druckauftrag hält nur die zweite Buchung; die übrigen
Exemplare stehen unter „Fehlende Etiketten“. Material 3 lässt eine Snackbar die vorige ersetzen,
wenn sie den neueren Stand trägt („a snackbar with updated information can immediately replace an
outdated snackbar“).

- Vorschlag: Meldung und Druckauftrag nehmen alle eingebuchten Exemplare derselben Bestellung ohne
  Etikett (`EtikettOffenBedingung`); was noch nicht geliefert ist, zählt nicht mit.

Nächster Schritt: deine Entscheidung, ob das gebaut wird.

### 7.2 Nach der Übernahme aus der bisherigen Bibliothekssoftware

1. Ob die Theke die kurze Nummer der Etiketten aus der bisherigen Bibliothekssoftware annehmen muss
   ([ARCHITEKTUR.md](ARCHITEKTUR.md) 11.5).
2. Exemplare mit LMF-Nummer: Am Testserver sind sie Sammelbestände, die Nummer klebt auf keinem Buch;
   fast alle ihre Titel stehen mit derselben ISBN in der bisherigen Bibliothekssoftware. Was dort fehlt und in der Schule steht,
   kommt über den Listenimport herein, der es ohne Etikett anlegt.
3. Etiketten mit `B-`-Nummern aus der Zeit am Testserver: Dort sind welche als gedruckt vermerkt, und
   die neue Datenbank vergibt ab `B-10001` neu. Klebt ein solches Etikett an einem Buch der Schule,
   bekäme ein anderes Buch dieselbe Nummer. Dann gehört `barcode_seq` über die höchste des
   Testservers, bevor die Schule neue Etiketten druckt:
   `SELECT max(substr(barcode_id, 3)::bigint) FROM buecher_exemplare WHERE barcode_id ~ '^B-[0-9]{1,15}$';` am
   Testserver, `SELECT setval('barcode_seq', <höchste>);` am Schulserver.
4. Schulbücher ohne „LMF“ in der bisherigen Bibliothekssoftware kamen als Bibliotheksbücher an ([SCRIPTS.md](SCRIPTS.md),
   Abschnitt 1a). Finden: Statistik, Bestand „Freihand“, Renner, „Alle anzeigen“ (bis 100 Titel).
   Umstellen: Titel-Verwaltung, Titel anklicken, „An der Schule“, „Lernmittel“. Laufende Ausleihen
   behalten ihre Frist.

### 7.3 Sicherung außer Haus

`S3_ENDPOINT`, `S3_ACCESS_KEY`, `S3_SECRET_KEY` und `S3_BUCKET` sind leer; alle Sicherungen
liegen auf einer Platte. Einzutragen ist ein Speicher in der EU, Regeln in
[DEPLOYMENT.md](DEPLOYMENT.md), Abschnitt 1. Ein zweiter Rechner per Kopierbefehl oder eine
getauschte Platte leisten dasselbe außerhalb des Programms.

### 7.4 Wiederherstellung an einem fremden Ziel

Die Anleitung ([resilience_and_recovery.md](resilience_and_recovery.md), 2a bis 2c, 2e und 2f)
ist erprobt: 2f an einem frischen Klon, die übrigen am Entwicklungs-Stack mit denselben
Containern wie am Server. Offen ist die Probe durch die Vertretung allein mit dem Pflegekonzept (9.9); die
Wochenprobe im Container ersetzt sie nicht. Sie wartet auf den Schulserver und die benannte
Vertretung.

### 7.5 Externes Uptime-Signal

Fällt der Server ganz aus, meldet es niemand. Ein externer Monitor ruft alle 5 Minuten `/health`
ab ([DEPLOYMENT.md](DEPLOYMENT.md), Abschnitt 7.0); die Sperre am Eingang lässt `/health` durch
(Abschnitt 3).

### 7.7 Abnahmen

Ablauf in [abnahme_checkliste.md](abnahme_checkliste.md). Sie prüft echte Daten, also nur am
Schulserver, und erst nach der Übernahme aus der bisherigen Bibliothekssoftware (7.2).

- Flows 1–3 mit dem Sekretariat: LUSD-Import, Versetzung (vor dem Schuljahreswechsel),
  Klassensatz erledigen. Dabei um Geburtsdatum und Eintrittsdatum im LUSD-Bericht bitten.
- Flow 4: Selbstanmeldung einer Lehrkraft.
- Ohne Netz an einem Theken-Rechner der Schule: Netzkabel ziehen, einen Ausweis und zwei Bücher
  scannen, den Rechner neu starten, das Kabel wieder einstecken. Erwartet: Beide Buchungen kommen
  an. Setzt die Schul-IT die Rechner beim Neustart zurück, ginge die Warteschlange verloren; das
  sieht kein Test.

### 7.8 Am Server nachsehen

- Sind die Admin-Konten deaktiviert?
- Erreicht der Server die DNB? Ohne sie bringt die ISBN-Abfrage keine Angaben und der
  Cover-Abgleich kein Cover:
  `docker exec bibliothek-backend sh -c 'wget -q -T 8 -O /dev/null "https://services.dnb.de/sru/dnb?version=1.1&operation=explain" && echo erreichbar || echo nicht erreichbar'`

### 7.10 Was nur ein Mensch am Gerät sieht

**Etiketten am Scanner.** Die Tests tippen wie ein Handscanner (`scanneWieScanner`), wissen aber
nicht, was der Scanner der Schule bei EAN-13 mitschickt: Prüfziffer und Preiszusatz (P2/P5) sind
Einstellungen des Geräts. Je einmal scannen, zuerst im Editor, dann an Theke und Inventur: ein
Etikett aus der bisherigen Bibliothekssoftware an einem Buch (im Editor 13 Ziffern; Theke und Inventur finden das Buch), ein vom
Programm gedrucktes Etikett mit `B-` oder `LMF-`, den ISBN-Strichcode auf der Rückseite eines Buchs
mit fünfstelligem Preiszusatz (im ISBN-Feld beim Titel anlegen kommen 13 Ziffern an; `isbnFormen.js`
kennt nur 10 oder 13).

**Blätter auf Papier.** Die Tests messen Text und Lage auf der PDF-Seite (`internal/pdf/orte_test.go`),
Rand und Maßstab des Druckers nicht. Je einmal drucken: einen Mahnbrief für einen Schüler mit
mindestens neun Büchern über der Frist (Anschrift im Fenster des Kuverts, Folgeseite mit
„Fortsetzung: …", ein Strichcode vom Brief an der Theke gescannt), die Mahnliste an die
Klassenleitung (Versand an eine eigene Adresse, ein Strichcode vom Blatt gescannt), die
Ersatzforderung aus der Leserakte, das Anschreiben im Anhang der Bestellmail und die
DSGVO-Auskunft.

**Eine CSV aus Excel für Windows.** Durch alle Türen bis in die Datenbank liefen bisher nur Dateien
aus Excel für Mac ([sweeps.md](sweeps.md), „Prüfung der Prüfungen", Punkt 13). Excel für Mac
schrieb anders, als eine Tabelle über Excel sagt; was Excel für Windows schreibt, hat noch kein Lauf
gesehen. Die Liste: drei Schüler mit Nachname, Vorname, Klasse, Straße, PLZ und Ort, mit Umlauten
und ß in Namen und Straßen. Die Dateien gehen denselben Weg wie die aus Excel für Mac.

### 7.13 Verschlüsselte Platte am Schulserver

Die Datenbank liegt auf der Platte des Servers im Klartext; verschlüsselt sind nur Fotos, das
Passwort des Mailversands und die Sicherungen ([datenschutz/nachweis.md](datenschutz/nachweis.md),
„Verschlüsselung"). Wer die Platte bekommt, bei Diebstahl, Austausch oder Entsorgung, liest alle
Daten der Schüler. Beim Einrichten des Schulservers die Platte verschlüsseln, danach den Nachweis
um den Satz ergänzen.

### 9.9 Pflegekonzept und Datenschutz-Nachweis

Beide Entwürfe stehen ([PFLEGEKONZEPT.md](PFLEGEKONZEPT.md),
[datenschutz/nachweis.md](datenschutz/nachweis.md)).

- **Das Blatt bei der Schule** (PFLEGEKONZEPT.md 7.3, Vorlage im Anhang): die zwei Schlüssel in
  einem Passwortmanager und als Papier im verschlossenen Umschlag im Tresor der Schule, nie per
  E-Mail.
- **Die Frist bis zum Sperrbildschirm:** Gewünscht sind 8 Stunden ohne Bedienung (01.10.2026).
  Am Schulserver unter Einstellungen → Datenschutz & Sitzung 480 Minuten eintragen (Vorgabe 15);
  der Nachweis nennt dann die Zahl der Schule (Abschnitt 5, „Zugang"; Beschluss B4). Die Theke
  leert sich weiter nach 5 Minuten.
- **Die Probe** der Vertretung: 7.4.

---

## So wird die Liste geführt

1. **Kästchen stehen nur im Fahrplan,** abgehakt im Commit, der den Schritt erledigt; abgehakte
   Zeilen fallen bei der nächsten Durchsicht weg. In den Einzelheiten wird Erledigtes gelöscht.
   Datum und Begründung stehen in der Commit-Nachricht, ein Archiv gibt es nicht. Die Nummer
   eines gelöschten Punkts wird nicht wieder vergeben. Die Reihenfolge im Fahrplan wird bei jeder
   Änderung mitgepflegt.
2. **Hier steht nur Arbeit, die einer von uns beiden tun kann:** am Programm, an den Servern, auf
   GitHub. Keine Fragen an Dritte und kein Warten auf ihre Antworten oder auf eine neue Fassung
   einer Bibliothek (die schlägt Dependabot vor). „Bei dir" nur, was kein Test leisten kann.
3. **Neues kommt nur hierher:** als Zeile im Fahrplan und mit Beleg unter einer Nummer, kein
   Issue, kein anderes Dokument. Eine Frage steht hier, bevor die Antwort kommt; die Antwort
   bekommt „Entschieden am …" und fällt weg, sobald sie umgesetzt ist.
   [ARCHITEKTUR.md](ARCHITEKTUR.md) 11.5 nimmt nur, was eine Entscheidung trägt oder erst mit
   einem Anlass zum Fehler wird; ein Fehler, der sich lösen lässt, steht hier.
4. **Vor jedem Fund die Frage: „Kann das still jemandem schaden?"**
   - **A:** Kann still ein falsches Ergebnis für einen echten Menschen erzeugen (doppelte
     Mahnung, Daten beim falschen Empfänger, verlorene Eingabe, ein Gate, das nicht rot werden
     kann). Sofort, mit eigenem Commit und einem Test, der am alten Code rot wird; bis dahin
     heißt der Fund „Verdacht".
   - **B:** Meldet sich laut oder ist Unordnung ohne Wirkung nach außen. Hier notieren, gebündelt
     abarbeiten.
   - **C:** Umbenennungen, Stilfragen, Umbauten ohne Anlass. Nur mit Anlass; steht in
     ARCHITEKTUR.md 11.5.
5. **Ein Fund, ein Commit.** Was beim Reparieren zusätzlich auffällt, kommt hierher.
