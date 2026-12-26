# Offene Arbeit

Stand: 26.12.2026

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
- [ ] Alte Stände und Texte auf GitHub bereinigen (Schritt 2): die Texte, sobald der Zugang sie ändern
  darf; die Stände nach deiner Antwort zur Mail-Adresse in den alten Commits. (5.277)
- [x] Buchakte: Wer ein bestelltes Exemplar sperrt, verliert die Sperre beim Einbuchen; entscheiden, ob
  es dafür einen eigenen Stand „Bestellt“ gibt. (5.268)
- [x] CI: `internal/pdf` braucht unter `-race` bis nah an die zehn Minuten, die ein Paket hat;
  den größten Teil trägt ein Test der Etiketten. (5.278)
- [x] Signaturen: Die Bücher einer Signatur sortieren per Klick auf Signatur, Titel und Autor. (5.279)
- [x] Betriebsbereitschaft: Der Hinweis bei überfälligen Löschroutinen nennt die Container-Logs;
  entscheiden, ob er auf „Einstellungen → Fehler im Log“ zeigt. (5.280)
- [x] Zugangs- und Abgangsbuch: Lehnt der Server den Zeitraum ab, bietet die Seite „Erneut
  versuchen“ an, und der neue Versuch wird wieder abgelehnt. (5.282)
- [x] Schulbuchliste: Die Zellen haben rund 1 mm Innenabstand statt 2 mm wie die anderen Blätter;
  zum Angleichen braucht die Spalte ISBN mehr Breite. (5.283)
- [x] Frühere Inventur löschen: Unter Dauerlast kam einmal ein Serverfehler; die Ursache nachstellen.
  (5.284)

### Vielleicht einbauen

- [x] Zugangs- und Abgangsbuch: Die Barcodes aus der bisherigen Bibliothekssoftware eines Klassensatzes stehen einzeln statt als
  „erste – letzte“. (5.235)
- [x] Zugangs- und Abgangsbuch am Bildschirm: Eine Zeile mit vielen verstreuten Barcodes zeigt höchstens
  drei Zeilen, der Rest zum Aufklappen. (5.235)
- [x] Gesuchte Bücher: Kontoauszug und Abgängerliste nennen ein gesuchtes Buch „überfällig“, die
  Buchakte zeigt kein „Gesucht“. (5.269)
- [ ] Gesuchte Bücher: Die Überfällig-Automatik an der Theke zählt ein gesuchtes Buch weiter mit.
  (5.270)
- [x] Kachel im Medienkatalog und Treffer an der Theke nennen nur die Signatur des Titels, nicht die
  eigenen der Exemplare. (5.271)
- [x] Bestellungen: Über dem Warenkorb, den alle teilen, steht „Deine Bestellung“. (5.272)
- [x] Wareneingang: Bucht man die Titel einer Bestellung einzeln ein, nennen die Meldung und
  „Etiketten drucken“ nur die Exemplare des letzten Klicks. (5.281)
- [x] Mein Portal, Reiter „Schulbücher“: Er führt auch Schulbücher auf, von denen es kein Exemplar gibt.
  (5.285)
- [x] Titelmaske: Ein neues Schulbuch steht nach dem Nachschlagen der ISBN auf „Bibliothek“. (5.286)
- [ ] Schülerkonto: Schüler sehen ihre Ausleihen und Fristen selbst. (5.287)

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

### 5.270 Überfällig-Automatik und gesuchte Bücher

Die Überfällig-Automatik an der Theke (`repository.ZaehleUeberfaelligeAusleihen`, FACHKONZEPT §2.2)
zählt ein gesuchtes Buch weiter mit: Beim Ausleihen eines Bibliotheksbuchs erscheint ihr Hinweis,
den man übergehen kann, beim Schulbuch nicht. Die Anzeige „Überfällig“ in der Leserdatei folgt
derselben Regel (`leser_liste.go`).

Vorschlag: beide lassen gesuchte Bücher aus (`sqlAusleiheNichtGesucht`).

Entschieden am 15.12.2026: vorerst so lassen. Nächster Schritt: bauen, wenn es gewünscht wird.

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

- Die alten Texte dürfen mit deinem GitHub-Zugang geändert werden. Der Zugang, mit dem hier gearbeitet
  wird, darf Versionsbeschreibungen, Issues und Pull-Requests bisher nur lesen; zum Ändern braucht er
  Schreibrecht für „Contents“, „Issues“ und „Pull requests“. Die 23 Versionsbeschreibungen lassen sich
  dann sofort ersetzen, auch vor dem Umschreiben; die Ersatztexte liegen bei den Unterlagen.
- Umschreiben: Die umgeschriebene Fassung ist an einer Kopie geprüft. Der Inhalt von `main` und von
  jeder Version ab 7.11.0 ist derselbe wie vorher, und die Prüfung „nur vorwärts“ aus dem heutigen
  `update.sh` findet von jeder dieser Versionen aus ihren Stand wieder. GitHub lehnt das Hochladen ab: Die Commits
  bis Anfang November tragen die private Mail-Adresse des Autors, und das Konto sperrt Pushes, die sie
  veröffentlichen.
- Offene Frage: Soll die Adresse in diesen Commits durch die GitHub-Adresse des Kontos ersetzt werden?
  Der Name bleibt an jedem Commit. Empfehlung: ja. Sonst muss die Sperre in den Einstellungen des
  Kontos für das Hochladen abgeschaltet werden.
- Danach den Testserver einmal neu ausrichten ([DEPLOYMENT.md](DEPLOYMENT.md) 2.4); wer eine
  Arbeitskopie des Repositorys hat, klont neu. Alte Fassungen
  von Pull-Request-Seiten und geänderten Texten zeigt GitHub weiter, bis sein Support sie löscht;
  den Text an den Support schreibe ich.

Nächster Schritt: deine Antwort auf die Frage zur Adresse; für die Texte das Schreibrecht.

### 5.287 Schülerkonto

Beauftragt am 25.12.2026: Schüler melden sich an und sehen ihre ausgeliehenen Bücher mit Frist. Der
Vorschlag, noch nicht bestätigt:

- **Anmeldung** mit dem Zugang, den die Schüler an den Schulrechnern haben, am Verzeichnisdienst der
  Schule (`internal/auth/ldap.go`). Kein eigenes Passwort (A2) und keine Zeile in `benutzer`: Das
  Programm legt über die Schüler nichts Neues an.
- **Zuordnung** über Vorname, Nachname und Geburtsdatum wie beim LUSD-Import
  (`repository.LUSDSchluessel`); das Verzeichnis führt alle drei. Ohne eindeutigen Treffer kommt keine
  Liste, sondern der Hinweis auf die Bibliothek.
- **Sichtbar** sind nur die eigenen laufenden Ausleihen mit Frist (`LadeLaufendeAusleihen`,
  `ui/BuchZeile`), keine Forderung, keine Sperre, keine Bemerkung. Die Schüler bekommen eine eigene
  Sitzung, die nur diese eine Tür öffnet; neun Türen verlangen heute nur irgendeine Anmeldung, darunter
  die Live-Leitung.
- **Stufen:** 1. Server; 2. die Seite `/konto` und der Schalter dafür in den Einstellungen, ab Werk
  aus; 3. von zu Hause. Stufe 3 öffnet die Anmeldung zum Internet hin (A29) und braucht eine strengere
  Bremse und die Zustimmung der Stelle, die das Verzeichnis betreut.
- Erst an der Schule zu prüfen: ob Suchordner und Filter die Schüler treffen, ob das Dienstkonto das
  Geburtsdatum lesen darf und wie es im Verzeichnis geschrieben ist. Bisher sucht das Programm dort nur
  Personen mit einer Zeile in `benutzer`; ein Suchordner ohne die Schüler fiele deshalb nicht auf.

Zurückgestellt, bis das an der Schule geklärt ist. Nächster Schritt: die Antwort, ob es so gebaut wird.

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
   Abschnitt 1a). Finden: Statistik, Bestand „Bibliothek“, Renner, „Alle anzeigen“ (bis 100 Titel).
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
