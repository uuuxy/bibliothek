# Offene Arbeit

Stand: 25.11.2026

Oben der Fahrplan: je Schritt eine Zeile mit Kästchen, in der Reihenfolge der Arbeit. Die Nummer
in Klammern führt zu den Einzelheiten. Einen zweiten Ort für Offenes gibt es nicht; wie die Liste
geführt wird, steht am Ende.

---

## Fahrplan

### Etappe 1: am Schulserver

Der Echtbetrieb beginnt am Schulserver mit einer leeren Datenbank und der Altsoftware-Übernahme
(entschieden am 28.09.2026). R7, R8 und R9 sind Risiken aus [ARCHITEKTUR.md](ARCHITEKTUR.md)
11.1.

- [ ] Altsoftware-Übernahme am Schulserver mit der Sicherung der Schule
  ([DEPLOYMENT.md](DEPLOYMENT.md), Abschnitt 9). (7.2, 4.20)
- [ ] Am Schulserver einrichten: Netze der Schule für den Eingang ([DEPLOYMENT.md](DEPLOYMENT.md),
  Abschnitt 3), verschlüsselte Platte (7.13), Sicherung außer Haus (7.3, R8),
  Uptime-Signal (7.5, R9), Eigentumsvermerk der Etiketten (4.24), Frist bis zum Sperrbildschirm
  (9.9), Uhr für den Klartext-Rest ([DEPLOYMENT.md](DEPLOYMENT.md), Abschnitt 6). Danach
  nachsehen: Admin-Konten, Verbindung zur DNB (7.8).
- [ ] Abnahmen mit echten Daten. (7.7)
- [ ] Wiederherstellung an einem fremden Ziel proben, allein mit dem Pflegekonzept. (7.4, R7)

### Bei dir

Nur, was kein Test leisten kann.

- [ ] Die Blätter des Programms einmal auf Papier ansehen. (7.10)
- [ ] Mit dem Scanner je ein Altsoftware-Etikett, ein gedrucktes Etikett und eine ISBN mit Preiszusatz
  scannen. (7.10)
- [ ] Das Blatt mit den zwei Schlüsseln ausfüllen. (9.9, R7)
- [ ] In Excel für Windows eine kleine Leserliste anlegen und in jedem CSV-Format speichern, das
  „Speichern unter" anbietet; die Dateien gibst du mir. (7.10)

### Nebenbei

- [ ] Verlorenes Gerät: „Verlust oder Schaden melden“ auch an der Gerätezeile der Leserakte. (5.202)
- [ ] Funde der Durchsicht auf Uneinheitliches und der Gegenprüfung der letzten Änderungen
  einordnen und abarbeiten; neun sind am Code bestätigt. (5.201)
- [ ] Oberstufe zum Schuljahresbeginn: ein entspannter Übergang bei Ausleihe und Rückgabe, und ob
  überfällige Schulbücher dort zur Sperre führen sollen. (5.181)
- [ ] Adressabgleich mit dem Webmail einrichten: Zugang eintragen, Probelauf, die Konten ohne
  Treffer ansehen. (5.182)
- [x] Das Preisfeld im Warenkorb zeigt „7,9“ statt „7,90“. (5.200)
- [x] Den großen Ladekreis an den übrigen 29 Stellen erst nach 200 ms zeigen, wie in der
  Titel-Verwaltung. (5.198)
- [x] Bestellen ohne Topf (Spende, etwa des Fördervereins) als dritte Wahl im Warenkorb, mit
  eigener Liste im Zugangs- und im Abgangsbuch. (5.197)
- [x] Kleine Funde aus einer Durchsicht des Codes: 23 Stellen in fünf Gruppen, je Fund ein
  Commit mit einem Test, der am alten Code rot wird. (5.196)
- [x] Die übrigen Google-Seiten: acht Punkte entscheiden, vom Kopf der Buchakte als App bar bis
  zum Sperrhinweis an der Theke ([sweeps.md](sweeps.md), Abdeckung). (5.195)
- [x] Texte der Oberfläche wie die Meldungen des Servers setzen: ein einzelner Satz ohne Punkt,
  kein langer Strich. (5.185)
- [x] Große Überschriften (22 und 24 px): festlegen, welche normal und welche halbfett steht, und
  die 23 Stellen angleichen. (5.186)
- [x] Doppelpunkt vor großem Anfang: am Server ein Satzende, in der Oberfläche nicht. Entscheiden,
  welche Regel für beide gilt. (5.187)
- [x] Klammern und Schrägstriche in den Texten der Oberfläche wie bei Google: Klammern nur für
  Begriffe und Quellen, kein Schrägstrich zwischen Wahlmöglichkeiten; am Server erledigt. (5.188)
- [x] Große Lernmittel-Etiketten im Druck-Center der Schule. (5.190)
- [x] Icons: Lucide durch Googles Material Symbols ersetzen, die letzte offene Seite der
  Abdeckungsliste ([sweeps.md](sweeps.md), Abdeckung der Google-Seiten). (5.191)
- [x] Klammern und Schrägstriche in den Texten von PDF und Mail des Servers wie in der
  Oberfläche. (5.192)
- [x] Klammern und Schrägstriche in den übrigen Texten des Servers: Meldungen,
  Betriebsbereitschaft, Protokoll und Beschriftungen. (5.194)
- [x] Datumsauswahl als eigener Kalender nach M3, gebaut nach den Icons
  ([sweeps.md](sweeps.md), Date pickers). (5.193)
- [x] Laufweite der Titel- und Label-Rollen auf Googles Werte bringen: Abschnitte in 16 px,
  Knöpfe, `text-xs`. (5.189)

### Termin

- [ ] Ab dem 20. Oktober 2027: Node 27, nach der Regel „immer die aktive LTS"
  ([PFLEGEKONZEPT.md](PFLEGEKONZEPT.md), Abschnitt 4).

---

## Einzelheiten

Beleg und nächster Schritt je Punkt. Die Nummern bleiben fest; Kommentare im Code nennen sie als
Herkunft.

### 4.20 Altsoftware-Schlagworte: die Verweise

Die Übernahme zählt die Verweise zwischen Schlagworten (`Verweise_Schlagworte`,
`Verweis_Zu_Schlagworte`), übernimmt sie aber nicht (`internal/altsoftware/schlagworte.go`); in der
Sicherung von 2010 sind beide leer. Hat die Sicherung von 2026 welche: an ihnen die Form ablesen
und die Übernahme bauen.

### 4.24 Eigentumsvermerk auf neuen Etiketten

Neue Etiketten der Schülerbücherei tragen den Wortlaut der alten Altsoftware-Etiketten (entschieden
am 28.09.2026). Er wird beim Einrichten unter Einstellungen → Schule eingetragen; ohne Eintrag
trägt ein neues Etikett keinen Vermerk.

### 5.181 Oberstufe: der Übergang zum Schuljahresbeginn

Aussage der Bibliothek: Die Oberstufe leiht ihre Schulbücher vor allem zu Beginn des neuen
Schuljahres aus. Der Übergang soll für die Oberstufe entspannt sein: Nicht alle haben ihre Bücher
dabei, und manche behalten ein Buch länger.

Stand im Programm: Schulbücher der Oberstufe haben den 31. Juli als Frist (FACHKONZEPT 2.1,
`internal/repository/lmf_stichtag.go`). Ein Schulbuch hält nur eine Sperre von Hand auf (Entscheidung der
Schule, FACHKONZEPT 2.2). Die Überfällig-Automatik zählt aber jede überfällige Ausleihe
außer Handapparat und Gerät, also auch Schulbücher (`repository.ZaehleUeberfaelligeAusleihen`):
Wer im September Bücher des Vorjahres noch hat, wird nach den Toleranztagen für Bücher der
Bibliothek gesperrt, für Schulbücher nicht.

Nächster Schritt: den Ablauf zum Schuljahresbeginn an der Theke durchgehen, dann entscheiden, ob
die Frist der Oberstufe oder die Zählung der Automatik sich ändert.

### 5.182 Adressabgleich mit dem Webmail einrichten

Konten aus Altsoftware tragen eine Platzhalter-Adresse (`…@altsoftware.invalid`); die Mails aus Mein
Portal an sie kommen nie an. Der Abgleich (ARCHITEKTUR 8.10, Einstellungen → Mail) trägt die
Adresse der Schule aus dem globalen Adressbuch ein, über das Kürzel oder den Namen.

Nächster Schritt: am Testserver und am Schulserver den Zugang eintragen und „Probelauf“ wählen.
Bleiben viele Konten ohne Treffer, an den Gründen ablesen, welche Schreibweise fehlt; Altsoftware
kennt keine Kürzel, dort zählt nur der Name.

### 5.201 Funde der Durchsicht auf Uneinheitliches

Eine Durchsicht des ganzen Programms auf Uneinheitliches (24./25.11.2026) brach mit dem Absturz
des Rechners um 03:33 ab; ihr Zwischenstand nennt 36 Punkte. Erledigt sind 15 (Titelsuche,
Namenssuche, Geburtsdatum, Vormerken, Statistik, Reservierung, Doku), entschieden ist das
verlorene Gerät (5.202). Die Gegenprüfung der letzten Änderungen ist abgeschlossen; ihre Funde
stehen unten, am Code nachgeprüft.

Am Code bestätigt:
- Mahnwesen, Reiter „Schadensersatz“: Suche, Klassenfilter und Werkzeugleiste stehen da, wirken
  aber nicht auf die Tabelle (`BescheideTabelle.svelte` liest weder Suche noch Klasse).
- Dauerleihen des Kollegiums bieten „Verlängern“ an (`LeserAusleihenListe.svelte` fragt nur
  `darfFristAendern`), obwohl eine Dauerleihe keine Frist hat.
- Ein Gerät, das ohne geöffneten Leser zurückkommt (auch in der Schnellrückgabe), bucht der
  Server als Fremdrückgabe, ein Buch als gewöhnliche Rückgabe. Jede Fremdrückgabe eines Geräts
  endet an der Theke mit Fehlerton und Fehlermeldung, obwohl sie gebucht ist
  (`omniboxAntwort.svelte.js` liest `daten.book.titel`).
- Läuft eine Abholfrist während einer Inventur ab oder wird die Vormerkung gelöscht, erwartet
  der Lauf das Buch im Regal: Das Freigeben aus dem Abholfach stempelt `letzte_bewegung_am`
  nicht. War das Regal schon gescannt, bucht der Abschluss es als Verlust.
- Die Geräteausleihe gibt dem Kollegium 14 Tage statt der Jahresfrist der Dauerleihe
  (`geraet.go`, beim Buch `ausleih_vorgang.go`). Ob Geräte ins Ausleihlimit zählen und ob der
  Ferien-Leseclub für sie gilt, ist nicht entschieden.
- Wettläufe bei gleichzeitigem Klicken: Ausleihe und Nachbuchen sperren die Leserzeile nur bei
  Schülern und lesen Sperre, Papierkorb und Anonymisierung danach nicht neu, das Gerät sperrt
  sie gar nicht; gegen den Papierkorb schützt die Sperre so nur in einer Richtung.
- Trägt ein Titel beim Öffnen schon Schlagworte und entfernt man alle, fragt
  `SchlagwortDnbVorschlag.svelte` die DNB doch von selbst.
- Die Gesamtsumme einer Bestellung hat keine Grenze gegen den Überlauf von `DECIMAL(10,2)`:
  sechs Positionen zu 200 Stück à 99.999,99 € enden mit 500 statt 400.
- Die Zeilengrenze beim Lesen einer CSV fehlt im Altsoftware-, Bestands- und LUSD-Import; die
  Rechte dafür haben ab Werk auch Leitung und Mitarbeiter.

Noch am Code zu prüfen:
- Vormerken in der Buchakte braucht neben `manage_vormerkungen` auch `view_students`.
- Die Buchakte zeigt bei einer Vormerkung weder „abholbereit“ noch die Abholfrist.
- Schlagworte im Bestellkorb: Lesen verlangt `view_books`, Anlegen `create_orders`.
- Der Monatstrend der Statistik rechnet in UTC: 0 bis 2 Uhr am Monatsersten zählt zum Vormonat.
- Der Papierkorb zeigt gelöschtes Kollegium als „Klasse unbekannt“, ohne „ohne Ausweis“.
- Klassensätze und Klassenlisten sortieren nach Codepunkt („Mathe 10“ vor „Mathe 5“).
- Die Geräteverwaltung zeigt Laden, leere Liste und Fehler anders als die übrigen
  Verwaltungsseiten.
- Auf der Seite Signaturen widersprechen sich zwei Hinweise über die Herkunft der Vorschläge.
- Namen: Kiosk, Theke und Ausleihe für denselben Platz; Abgänger und Ehemalige im LUSD-Abgleich;
  Sachgruppen und Systematik; Meldungen und Anliegen; vier Wörter für „ohne Ausweis“;
  „Schüler ausgewählt“ in der Leserdatei auch für Lehrkräfte; „Systembenutzer“; `topf` und
  `mittel` im Paket `schaden`; 400 statt 409 bei doppelter Ausweisnummer.

Nächster Schritt: je Punkt am Code prüfen und nach Regel 4 einordnen; A sofort, B gebündelt, C
nach ARCHITEKTUR 11.5.

### 5.202 Verlorenes Gerät melden

Ein Gerät, das nicht zurückkommt, lässt sich nicht aus der Ausleihe buchen: Die Leserakte bietet
„Verlust oder Schaden melden“ nur an Büchern, `meldeSchaden` weist eine Geräteausleihe ab
(`ErrAusleiheOhneBuch`), die Geräteverwaltung kann nur sperren. Die offene Ausleihe hält das
Löschen des Lesers auf.

Entschieden am 25.11.2026: „Verlust oder Schaden melden“ an der Gerätezeile. Die Ausleihe endet,
das Gerät ist ausgesondert, verloren wie beschädigt: Ob sich ein beschädigtes Gerät reparieren
lässt, weiß niemand. Eine Forderung entsteht nur mit eingetragenem Betrag.

Die Datenbank sieht eine Forderung für ein Gerät vor (`check_damage_item`); der Bescheid-Dialog
zeigt eine Forderung ohne Exemplar heute als Buch der Schülerbücherei (`BescheidPositionen.svelte`).

Nächster Schritt: `meldeSchaden` für Geräte (der Bescheid nimmt weiter nur Bücher), die
Forderung mit Gerät in den Listen und im Bescheid-Dialog, Knopf und Dialog in der Leserakte;
Bilder vor dem Push.

### 7.2 Frisches Altsoftware-Backup

`altsoftware_sav.mdb` ist ein Stand von 2010: Es fehlen die offenen Ausleihen und alle Ausweisnummern
und Exemplare nach 2010, rund 1.350 Titel haben keine Signatur. Die Übernahme beschreibt
[SCRIPTS.md](SCRIPTS.md) (Abschnitte 0, 1 und 1b), was Altsoftware speichert,
[altsoftware_schema_befund.md](altsoftware_schema_befund.md).

**Die Sicherung der Schule.** Sie hat kein Kennwort. Die verschlüsselten `.7z` auf dem
Arbeitsrechner sind eine Testdatenbank des Medienzentrums mit unbekanntem Kennwort; sie zählen
nicht. Ist die Sicherung eine `altsoftware.mdb` (Altsoftware mit Access), übernimmt
`scripts/altsoftware_uebernahme.sh` sie direkt. Ist sie eine `.bak` (Altsoftware mit eigenem SQL Server,
Handbuch „Datensicherung mit SQL Server-Datenbank"), fehlt der Schritt davor: die `.bak` in einen
SQL Server im Container einspielen, die Tabellen aus SCRIPTS.md Abschnitt 1 als CSV ausgeben,
Spaltennamen und Datumsformate gegen den Importer prüfen.

**Was die Übernahme mit der Sicherung der Schule beantworten muss** (Probelauf und Bericht von
`scripts/altsoftware_uebernahme.sh`; mit der Sicherung von 2010 in der Generalprobe bestanden):

1. Ist `FremdLeserNummer` gefüllt? Sonst muss jeder Ausweis neu gedruckt werden; der Lauf trägt
   dann die Lesernummer als Ausweisnummer ein.
2. Kommen die offenen Ausleihen, die Ausweisnummern nach 2010 und das Geburtsdatum mit, die
   Brücke zum LUSD-Abgleich?
3. Etiketten: `ALTSOFTWARE_CSV_DIR=… go test ./internal/altsoftware/` vergleicht den EAN-13 jedes
   Etiketts mit der Rechnung (`pruefeEtiketten`).
4. Lesergruppen ohne Zuordnung halten den Lauf an; die Bücherei ordnet sie in Altsoftware zu, bevor
   die Sicherung für den Umstieg gezogen wird.
5. Standorte: Die Zahl der Vermerke liegt in der Größe der Titelliste vom Juni 2026 (678); bei
   null hat `Personen_Zuordnung.Flags` eine andere Form. Verfasser ohne Komma und Leser aus einem
   Zeitschriften-Rundlauf mit `-kein-standort` ausnehmen. Entscheiden, ob „Buchbestand
   Bibliothek" und „Bibliothek" als Standort mitkommen.
6. Sperren und Salden (`Leser.GesperrtAm`, `Leser.Saldo`) übernimmt der Lauf nicht: zählen, dann
   entscheiden, ob Nachtragen von Hand genügt.
7. Die Verweise der Schlagworte (4.20), und ob die Theke die kurze Nummer der Altsoftware-Etiketten
   annehmen muss ([ARCHITEKTUR.md](ARCHITEKTUR.md) 11.5).
8. Lernmittel mit LMF-Etikett: Hängt der Bestands-Import (Kombi-CSV) ihre Exemplare an den Titel
   aus Altsoftware, oder entsteht ein zweiter Titel desselben Buchs? Am Testserver stehen
   „Natur und Technik - Biologie 7 - 10 Berl…" (Liste vom Juni, ohne ISBN, mit 245678) und
   „Natur und Technik - Biologie 7/10" (ISBN 9783060158423, nur das Exemplar mit dem Etikett
   `LMF-9783060158423-001`) nebeneinander; die ISBN-Suche findet nur den zweiten. Die 4.065
   LMF-Exemplare kamen dort in einem einzigen Lauf an 130 Titel. Zeilen, deren Zustand
   „Sammelbestand, kein Einzeletikett" nennt (dort bei „Red line"), legt der Bestands-Import als
   etikettiert an; solche Bücher fehlen dann unter „Fehlende Etiketten". Klären, ob sie über den
   Listenimport kommen, der sie ohne Etikett anlegt.
9. Etiketten mit `B-`-Nummern aus der Zeit am Testserver: Die neue Datenbank vergibt ab `B-10001`
   neu. Klebt ein solches Etikett an einem Buch, das am Schulserver nicht mit dieser Nummer
   hereinkommt, bekäme ein anderes Buch dieselbe Nummer. Am Testserver zählen:
   `SELECT count(*), max(substr(barcode_id, 3)::bigint) FROM buecher_exemplare WHERE barcode_id ~ '^B-[0-9]{1,15}$' AND etikett_gedruckt;`
   Gibt es welche, kommen diese Bücher vor jeder neuen Nummer mit ihrer Nummer herein, oder
   `barcode_seq` beginnt über der höchsten.

**Am Umstiegstag:** in der Reihenfolge aus SCRIPTS.md Abschnitt 0, auf einer neu angelegten
Datenbank (entschieden am 28.09.2026); vorher das Löschkonzept gegenüber Altsoftware
([datenschutz/nachweis.md](datenschutz/nachweis.md), Abschnitt 10, B7).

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
Schulserver, und erst nach der Altsoftware-Übernahme (7.2).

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
Altsoftware-Etikett an einem Buch (im Editor 13 Ziffern; Theke und Inventur finden das Buch), ein vom
Programm gedrucktes Etikett mit `B-` oder `LMF-`, den ISBN-Strichcode auf der Rückseite eines Buchs
mit fünfstelligem Preiszusatz (im ISBN-Feld beim Titel anlegen kommen 13 Ziffern an; `isbnFormen.js`
kennt nur 10 oder 13).

**Blätter auf Papier.** Die Tests messen Text und Lage auf der PDF-Seite (`internal/pdf/orte_test.go`),
Rand und Maßstab des Druckers nicht. Je einmal drucken: einen Mahnbrief für einen Schüler mit
mindestens neun Büchern über der Frist (Anschrift im Fenster des Kuverts, Folgeseite mit
„Fortsetzung: …"), die Mahnliste an die Klassenleitung (Versand an eine eigene Adresse), die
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
