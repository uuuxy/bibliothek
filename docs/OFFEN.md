# Offene Arbeit

Stand: 09.12.2026

Oben der Fahrplan: je Schritt eine Zeile mit Kästchen, in der Reihenfolge der Arbeit. Die Nummer
in Klammern führt zu den Einzelheiten. Einen zweiten Ort für Offenes gibt es nicht; wie die Liste
geführt wird, steht am Ende.

---

## Fahrplan

### Etappe 1: am Schulserver

Der Echtbetrieb beginnt am Schulserver mit einer leeren Datenbank und der Altsoftware-Übernahme
(entschieden am 28.09.2026). R7, R8 und R9 sind Risiken aus [ARCHITEKTUR.md](ARCHITEKTUR.md)
11.1.

- [ ] Altsoftware-Übernahme am Schulserver mit dem Paket der Schule
  ([DEPLOYMENT.md](DEPLOYMENT.md), Abschnitt 9). (7.2)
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
- [x] An der Theke Namen tippen und ansehen, ob die Trefferliste mit der kürzeren Wartezeit
  beim Tippen unruhig wird. (5.206)
- [ ] In Excel für Windows eine kleine Leserliste anlegen und in jedem CSV-Format speichern, das
  „Speichern unter" anbietet; die Dateien gibst du mir. (7.10)

### Nebenbei

- [x] Verlorenes Gerät: „Verlust oder Schaden melden“ auch an der Gerätezeile der Leserakte. (5.202)
- [x] Drei Dialoge sperren ihren Knopf bei leerem oder falschem Feld, statt beim Klick am Feld zu
  sagen, was fehlt: Schaden melden, jeder `ui/EingabeDialog`, der Bescheid.
- [x] Weitere Stellen sperren ihren Knopf bei leerem Feld: vier Dialoge (Eigentum, Topf der
  Bestellung, Inventur starten, Storno einer Gebühr), drei Formulare, zwei Suchen; dazu nennt die
  Sperre der Ausleihe den fehlenden Grund in einem Kasten statt am Feld. Entscheiden, ob dieselbe
  Regel wie 5.203 gilt. (5.211)
- [x] Oberstufe zum Schuljahresbeginn: Schulbücher hält nur die Sperre von Hand auf, auch mit
  Büchern des Vorjahres; festgehalten in FACHKONZEPT 2.2. (5.181)
- [ ] Adressabgleich mit dem Webmail einrichten: Zugang eintragen, Probelauf, die Konten ohne
  Treffer ansehen. (5.182)
- [x] Vorschlag fürs neue Schuljahr: Eine Klasse, die das Vorjahr nicht kannte, steht hinter
  „Aufräumen“ statt hinter ihrem Jahrgang. (5.234)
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
- [x] Namen vereinheitlichen, zuletzt: Theke, Systematik, Benutzer, Ehemalige und `topf` sind
  gewählt; vor dem Umbau Bilder. (5.201)
- [x] Einstellungen → Datenverwaltung verkleinern: die alten Importe entfernen, die Übernahme nur
  zeigen, solange das Programm leer ist.
- [x] Den Weg über die `altsoftware.mdb` entfernen.
- [x] Leserakte: Cover der Ausleihen so groß, dass man das Buch erkennt, und die Zahl der Ausleihen
  rechts neben die Reiter.
- [x] Anmeldung: den Fokus ohne Verzögerung setzen; heute stört er zufällig die Browser-Tests. (5.213)
- [x] Fünf Vorschläge zur Vereinheitlichung am Code prüfen und das Ergebnis vorlegen. (5.214)
- [x] Verwaltungsprotokoll: entscheiden, ob auch die 23 Aktionen ohne Adresse des Arbeitsplatzes sie
  bekommen; FACHKONZEPT 10 und das Verzeichnis sagen sie für alle zu. (5.216)
- [x] „Verlust oder Schaden melden“ zu einer Ausleihe, die es nicht mehr gibt, antwortet mit 500. (5.215)
- [x] Firefox: Die scrollbare Liste auf „Signaturen“ bekommt beim Tabben den Fokusring von
  Firefox statt des M3-Rings; nur auf Auftrag, vorher Bild. (5.204)
- [x] Mahnbrief bei volljährigen Schülern: Er geht an „Eltern von …“, Bescheid und
  Ersatzforderung sprechen Volljährige selbst an.
- [x] Suche an der Theke: nach dem letzten Tastendruck 150 statt 300 ms warten.
- [x] Medienkatalog: Die Titelliste bleibt, wie sie ist, auch das Neuladen beim Wechsel des
  Reiters; festgehalten in ARCHITEKTUR 11.5. (5.207)
- [x] Cover-Abgleich: eine ISBN, die kein Dienst kennt, nicht bei jedem Lauf neu fragen; am
  Testserver waren es viermal am Tag dieselben Titel.
- [x] Gedankenstrich in PDF, Mail und Protokoll des Servers: dieselbe Regel wie in
  Oberfläche und Meldungen.
- [x] Hilfe: die übrigen Kapitel am Programm prüfen, bebildern und zuschalten. (5.217)
- [x] Einstellungen → LMF-Aktionen: „Neues Rückgabedatum“ steht höher als „Klasse“ und der
  Knopf. (5.218)
- [x] Einstellungen → Ausleihe & Fristen: Der Hinweis zum Ferien-Leseclub verschweigt, dass
  Schulbücher ausgenommen sind. (5.219)
- [x] Theke ohne Netz: Das Band oben verdeckt einen Teil des Scanfelds. (5.220)
- [x] „Ja, unwiderruflich abschließen“ und „Mit anderem Titel zusammenführen“ brechen auf zwei
  Zeilen um. (5.221)
- [x] Berichte → Bestellberichte: Die Linie an der gewählten Art färbt die Trennlinie darunter. (5.222)
- [x] Die Skripte, mit denen die Bilder der Hilfe entstehen, ins Repository legen. (5.223)
- [x] Handbuch und Hilfe beschreiben dasselbe: entscheiden, was davon bleibt. (5.224)
- [x] Theke: Ein Ausweis, der bei Escape noch unterwegs ist, öffnet danach sein Konto. (5.225)
- [x] System-Logs → Theken-Auskunft: Ein bestelltes Buch steht als „Im Bestand“ da. (5.226)
- [x] Zwei Stellen setzen „Medienkatalog anzeigen“ voraus, ohne danach zu fragen. (5.227)
- [x] Bestellungen: Eine Suche ohne Treffer sagt nichts. (5.228)
- [x] Hilfe: Ein Zettel ist im schmalen Fenster rechts abgeschnitten. (5.229)
- [x] Ein Konto ganz ohne Recht sieht „Hilfe“ nicht und beginnt an der Theke. (5.230)
- [x] Einstellungen: Zwei Hinweise nennen nicht alle Ausnahmen. (5.231)
- [x] `leser_aendern.go` trägt zwei Themen: „Leser löschen“ zu den übrigen Türen des
  Papierkorbs. (5.232)
- [x] `anmelden.go` trägt drei Themen: Fehlversuchsbremse und „Sitzung verlängern“ in eigene
  Dateien. (5.233)
- [ ] Zugangs- und Abgangsbuch: Die Altsoftware-Barcodes eines Klassensatzes stehen einzeln statt als
  „erste – letzte“; entscheiden, ob die Kurzform auch für sie gilt. (5.235)
- [x] Dialoge: Beim Öffnen hat das Kreuz den Fokus, und sein Schildchen „Schließen“ erscheint auch
  nach einem Mausklick; nachlesen, wie Google es regelt, und mit Bildern entscheiden. (5.236)
- [x] Benutzer & Rechte: Liegt eine Zugangsanfrage vor, steht ihre Zeile über der Suchpille statt
  darunter. (5.237)
- [x] Etiketten-Vorschau: Die Hilfe nennt die Browser-Versionen, die das Programm braucht. (5.238)
- [x] Theke: Wer in der Leserakte eine abholbereite Vormerkung löscht, behält den Hinweis „liegt im
  Abholfach bereit, bitte direkt mitgeben“ bis zum nächsten Scan des Lesers. (5.239)
- [x] Hilfe: Die Bilder zu „Ohne Netz“ und „Nachbuchen“ zeigen das Band noch über dem Scanfeld;
  die Aufnahme `theke/b6.mjs` findet das Band nicht mehr. (5.240)
- [x] Mitarbeiter sehen „System“ nicht: Systematik & Schlagworte, Listenimport und Export,
  LMF-Plan und LMF-Aktionen haben eigene Rechte, die sie ab Werk nicht haben. (5.241)
- [x] Bestellungen: „Liste drucken“ über Klassensatz-Reservierungen und Meldungen. (5.242)
- [x] Benutzer & Rechte: „Zuständig für“ am Konto; Klassensätze und Meldungen zeigen nur den
  Bestand, für den das Konto zuständig ist. (5.243)
- [x] Dialoge: Die Knöpfe rollen mit dem Inhalt, obwohl Google sie unten anheftet; Abweichung mit
  Grund in sweeps.md, Zeile Dialogs. (5.244)
- [x] Dialoge: Eine Ablehnung des Servers steht als Band über dem Formular; Google will Fehler
  eines Feldes am Feld und allgemeine Fehler als eigenen Dialog. (5.245)
- [x] Bestellungen: Ausgewählte Reservierungen und Meldungen druckt „Zettel drucken“, je Eintrag ein
  Blatt mit der Klasse für den zurückgelegten Stapel. (5.246)
- [x] Klassensatz-Reservierungen: Hinweis in einem Satz, Knopf „Bereitstellen“, das Bereitgestellte
  zugeklappt; der Chip zieht wie das Portal die Reservierungen desselben Titels davor ab, und die
  Bestätigung im Portal nennt, wer laut Server davor steht. (5.247)
- [x] Hilfe: Die Strecke `abschliessen` zeigt in Bildern und Beschriftungen den Knopf
  „Bereitstellen“. (5.248)
- [x] Klassensatz-Reservierungen: In „Zuletzt bereitgestellt“ fehlt der Name der Lehrkraft; die
  Liste liefert ihn schon (`angefordert_von`). (5.249)
- [x] Klassensatz für einen nur bestellten Titel: Die Obergrenze der Reservierung zählt Regal
  und Bestelltes. (5.250)
- [x] Druck-Center › Fehlende Etiketten: Die Kopfzeile der Tabelle bleibt beim Rollen nicht oben
  stehen. (5.251)
- [x] Datenverwaltung › Listenimport: Der Hinweis unter der Überschrift hat drei Sätze statt
  einem. (5.252)
- [x] Etiketten-Nachdruck: Eine Suche behält die Auswahl, der Wechsel der Stufe leert sie. Eine
  Regel für alle Listen mit Auswahlleiste festlegen. (5.253)
- [x] Wareneingang: Der Kopf einer Lieferung steht 24 px vom Rand, die Zellen darunter 16 px.
  (5.254)
- [x] Hinweise „… braucht das Recht …“: Kein Test hält die genannten Namen gegen die Liste der
  Rechte. (5.255)
- [x] Inventur › Fehlbestand: Scheitert „als gefunden markieren“, kommt die Fehlermeldung, das
  Kästchen bleibt aber angehakt. (5.256)
- [ ] Theke: Wird eine abholbereite Vormerkung in der Buchakte oder an einem anderen Platz
  gelöscht, nennt der Hinweis „liegt im Abholfach bereit“ das Buch weiter. (5.257)
- [ ] Dialoge: Sieben Dialoge melden eine gescheiterte Aktion noch mit der Snackbar statt mit einem
  eigenen Dialog und „Erneut versuchen“. (5.258)
- [ ] Oberfläche: Elf Pillen mit Text sind von Hand gebaut statt aus ui/StatusChip. (5.259)
- [ ] Hinweise: 18 Hinweise direkt unter einer Überschrift haben mehr als einen Satz, fünf davon in
  Dialogen. (5.260)
- [ ] Portal: Das Seitenblatt eines Schulbuchs setzt den Fokus weder beim Öffnen noch beim
  Schließen. (5.261)
- [ ] Medienkatalog: Der Hinweis „Neu laden zeigt ihn.“ nennt einen Knopf, den es dort nicht gibt.
  (5.262)
- [ ] Ladekreis: 84 von 99 Ladekreisen sagen dem Screenreader nur „Lädt“, nicht was lädt. (5.263)
- [ ] Buchakte › Vormerken: Die Schülersuche ist ein ui/Feld mit Knopf „Suchen“, kein
  ui/Suchfeld. (5.264)

### Termin

- [ ] Ab dem 20. Oktober 2027: Node 27, nach der Regel „immer die aktive LTS"
  ([PFLEGEKONZEPT.md](PFLEGEKONZEPT.md), Abschnitt 4).

---

## Einzelheiten

Beleg und nächster Schritt je Punkt. Die Nummern bleiben fest; Kommentare im Code nennen sie als
Herkunft.

### 4.24 Eigentumsvermerk auf neuen Etiketten

Neue Etiketten der Schülerbücherei tragen den Wortlaut der alten Altsoftware-Etiketten (entschieden
am 28.09.2026). Er wird beim Einrichten unter Einstellungen → Schule eingetragen; ohne Eintrag
trägt ein neues Etikett keinen Vermerk.

### 5.182 Adressabgleich mit dem Webmail einrichten

Konten aus Altsoftware tragen eine Platzhalter-Adresse (`…@altsoftware.invalid`); die Mails aus Mein
Portal an sie kommen nie an. Der Abgleich (ARCHITEKTUR 8.10, Einstellungen → Mail) trägt die
Adresse der Schule aus dem globalen Adressbuch ein, über das Kürzel oder den Namen.

Nächster Schritt: am Testserver und am Schulserver den Zugang eintragen und „Probelauf“ wählen.
Bleiben viele Konten ohne Treffer, an den Gründen ablesen, welche Schreibweise fehlt. Kürzel bringt
die Übernahme aus Altsoftware mit.

### 5.235 Lange Barcode-Zeilen in Zugangs- und Abgangsbuch

Eine Zeile des Bestandsbuchs trägt alle Barcodes eines Titels von einem Tag; fortlaufende ab drei
stehen als „erste – letzte“ (`barcodeText` in `internal/bestandsbuch/zeilen.go`). Fortlaufend
heißt dort: Die ganze Nummer steigt um eins, wie bei den Barcodes, die das Programm vergibt. Ein
Altsoftware-Barcode trägt die laufende Nummer vorn, dahinter Bibliotheksnummer, Länge und Prüfziffer
(`internal/altsoftware/barcode.go`). Zwei aufeinanderfolgende Altsoftware-Exemplare erkennt die Regel
deshalb nicht: Ein Klassensatz aus Altsoftware steht mit jedem Barcode einzeln da, am Bildschirm über
viele Zeilen und ebenso auf dem Blatt.

Vorschlag: `barcodeText` liest auch Altsoftware-Barcodes (gleiche Bibliotheksnummer, Exemplarnummer je
um eins höher). Das Blatt nennt weiter jede Nummer, nur kürzer; Bildschirm und Blatt ändern sich
zusammen.

Erst danach und nur, wenn eine Zeile mit vielen verstreuten Nummern auftaucht (am ehesten im
Abgangsbuch, wenn einzelne Bücher eines Satzes ausgesondert werden): am Bildschirm höchstens drei
Zeilen, der Rest zum Aufklappen. M3 Lists, Guidelines: „Limit supporting text to one to three
lines“; „List items containing other list items can expand and collapse“. Das Blatt bleibt
vollständig. In `ui/` gibt es kein Bauteil zum Aufklappen einer Zelle.

Nächster Schritt: entscheiden, ob die Kurzform für Altsoftware-Barcodes kommt.

### 5.257 Abholfach-Hinweis nach dem Löschen einer Vormerkung anderswo

Der Hinweis an der Theke („… liegt im Abholfach bereit, bitte direkt mitgeben“) steht in
`omniboxStore.abholbereit` und entsteht beim Scan des Ausweises. Beim Löschen in der Leserakte nimmt
`LeserVormerkungenKarte` das Buch heraus (`nimmAusDemAbholfach`, 5.239). Löscht jemand die
abholbereite Vormerkung in der Buchakte (`BuchakteVormerkungen.svelte`) oder an einem anderen
Platz, bleibt der Hinweis stehen: Die Buchakte ruft `nimmAusDemAbholfach` nicht, und
`VormerkungLoeschen` (`internal/api/theke/vormerkungen.go`) meldet das Löschen keinem anderen
Platz. Falsch buchen lässt sich dadurch nichts, beim Ausleihen prüft der Server die Vormerkung
(`pruefeVormerkungKonflikt`); der Hinweis nennt aber ein Buch, das nicht mehr bereitliegt.

Vorschlag: Die Buchakte nimmt das Buch beim Löschen ebenfalls aus dem Hinweis, wenn die Vormerkung
dem Leser an der Theke gehört. Für die anderen Plätze meldet der Server das Löschen über die
Live-Leitung, und die Theke führt den Hinweis nach.

Nächster Schritt: bauen, mit je einem Test für die Buchakte und für die Meldung an die anderen
Plätze.

### 5.258 Sieben Dialoge melden ihr Scheitern mit der Snackbar

M3 Dialogs: „General errors such as network issues preventing saving or submitting should appear
in a basic dialog when the confirming action fails.“ So halten es die Dialoge aus 5.245
(`dialogAnfrage.scheitert`) und Konten (`nichtGespeichert`). Sieben Dialoge mit `ui/Dialog` melden
eine gescheiterte Aktion noch mit der Snackbar und bieten kein „Erneut versuchen“: Topf der
Bestellung (`BestellMittelDialog`), Eigentum und Standort von Exemplaren
(`ExemplarEigentumDialog`, `ExemplarStandortDialog`), Klassensatz (`KlassensatzDialog`), Bescheid
(`bescheidFormular.svelte.js`), Storno einer Gebühr (`LeserGebuehrenKarte`, der Dialog schließt
auch nach einer Ablehnung) und Schaden melden (`SchadenMeldenDialog`, gemeldet in
`useLeserakte.meldeSchaden`).

Nächster Schritt: auf `dialogAnfrage.scheitert` umstellen wie in 5.245. Sichtbar, also vorher
Bilder.

### 5.259 Pillen mit Text von Hand statt ui/StatusChip

Elf Pillen mit Text sind von Hand gebaut (`rounded-full`, Container-Farbe, `px-2 py-0.5`):
`portal/PortalTrefferkarte` (vier, Verfügbarkeit), `leser/LusdUmbenennungen` (drei, „sicher“ und
„vermutlich“), `leser/AktiveLeserListe`, `portal/FachKarte` und `bestellungen/Warenkorb`
(Stückzahlen) sowie `inventur/lib/components/admin/KlassensatzKlassenwahl` (gewählte Klasse mit
Kreuz). Kreise ohne Text (`BuchKarteCover`, `BuchCoverUpload`, `HilfeStrecke`,
`monitor/FolieLmfHeute`) sind keine Pillen.

Nächster Schritt: je Stelle klären, ob ui/StatusChip passt; die gewählte Klasse mit Kreuz ist eher
ein Eingabe-Chip (M3 Chips). Sichtbar, also vorher Bilder. Eine Ratsche nur mit Zählstand, ihr
Detektor muss die Kreise ohne Text auslassen.

### 5.260 Hinweise mit mehreren Sätzen unter einer Überschrift

Die Hinweiszeile ist ein Satz unter der Überschrift (CLAUDE.md, Abschnitt 1); 05491210e kürzte
acht. 18 Hinweise haben mehr als einen Satz. In Dialogen: `KontoLoeschenDialog`,
`BestellMittelDialog`, `ExemplarEigentumDialog`, `SchadenMeldenDialog`, `BescheidDialog`. Auf der
Seite für den Händler drei (`BestellBestaetigung`). Dazu `AdressabgleichEinstellungen`,
`AltsoftwarePaket`, `BestaetigungEtiketten`, `ErreichbarkeitKategorie`, `MailKategorie`,
`SommerferienKategorie`, `LusdImport`, `SchuelerZusammenfuehren`, `Schuljahreswechsel` und
`LeserGebuehrenKarte`.

Offene Frage: Gilt „ein Satz“ auch für den Text in einem Dialog?

Nächster Schritt: nach der Antwort kürzen. Sichtbar, also vorher Bilder.

### 5.261 Seitenblatt ohne Fokus

`ui/Seitenblatt.svelte` setzt den Fokus weder beim Öffnen noch beim Schließen. Es steht an einer
Stelle, dem Blatt eines Schulbuchs im Portal (`portal/SchulbuchBlatt`).

Nächster Schritt: M3 Side sheets, Accessibility, lesen; dann den Fokus wie `ui/Dialog` hinein und
zurück an den Auslöser geben.

### 5.262 „Neu laden zeigt ihn.“ in der Katalogsuche

Findet die Katalogsuche ein Exemplar, dessen Titel in der Liste fehlt, sagt
`hinweisOhneTreffer` (`inventur/lib/exemplarImKatalog.svelte.js`): „Neu laden zeigt ihn.“ Einen
Knopf „Neu laden“ hat die Katalogsuche nicht. „Neu laden“ heißt im Programm der Knopf für eine neue
Fassung (`layout/NeueFassung`), „Aktualisieren“ der, der eine Liste neu holt (Logbuch,
Verwaltungsprotokoll, Fehler im Log, Mahnwesen; 45416872a).

Nächster Schritt: klären, was die Person tun soll (Seite neu laden oder Liste neu holen), und den
Satz danach benennen.

### 5.263 Ladekreise ohne Etikett

`ui/Ladekreis` trägt als Vorgabe das Etikett „Lädt“. 84 von 99 Ladekreisen behalten es; 15 sagen,
was lädt („Signaturen laden“, „Schadensersatz lädt“). M3 Loading indicator, Accessibility:
„Loading indicator labels should explain which items are loading“.

Nächster Schritt: zählen, wie viele allein stehen (in einem Knopf sagt die Beschriftung, was
läuft), und dort ein Etikett setzen. Nur für den Screenreader, am Bildschirm ändert sich nichts.

### 5.264 Schülersuche beim Vormerken

`buchakte/BuchakteVormerken.svelte` sucht Schüler über ein `ui/Feld` mit dem Etikett „Schüler
suchen“ und einen Knopf „Suchen“, nicht über `ui/Suchfeld`. Die Suchfeld-Ratsche sieht das Wort
im Etikett nicht (docs/sweeps.md, Landkarte).

Nächster Schritt: klären, ob ui/Suchfeld hier passt. Sichtbar, also vorher Bilder.

### 7.2 Altsoftware-Übernahme mit frischem Paket

Die Schule führt Altsoftware mit SQL Server. Ihre Daten kommen als Excel-Mappe, deren Datenmodell
(Power Pivot) die Tabellen trägt, dazu der Etikettendruck „Barcode – Leser“ aller Leser mit den
Ausweisnummern und der Fotoordner. `cmd/altsoftware-paket` baut daraus eine verschlüsselte Datei, das
Programm spielt sie ein: Probelauf, dann Übernahme ([SCRIPTS.md](SCRIPTS.md), Abschnitt 1a,
[DEPLOYMENT.md](DEPLOYMENT.md), Abschnitt 9). Beides ist mit den Daten der Schule an einer
Wegwerf-Datenbank durchgegangen, im Browser über die Seite; Theke, Mahnbriefe, Fotos, Nachtsicherung,
Wiederherstellung und Löschlauf danach ohne Abweichung. Was Altsoftware speichert, steht in
[altsoftware_schema_befund.md](altsoftware_schema_befund.md).

1. Am Schulserver das Paket einspielen. Vorher die Programmfassung mit der Seite einspielen und, falls
   dort schon Bücher oder Leser stehen, `scripts/bestand_leeren.sql` ausführen: Konten und
   Einstellungen bleiben ([DEPLOYMENT.md](DEPLOYMENT.md), Abschnitt 9). Das Paket aus frischen Quellen
   bauen (Excel-Mappe, Etikettendruck und Fotos vom selben Tag). Nach der Übernahme, bevor sich das
   Kollegium anmeldet, die Kürzel ausgeschiedener Lehrkräfte unter Benutzer & Rechte durchsehen. Vor der
   Übernahme die Karenzzeit für Ehemalige einstellen
   (Einstellungen → Datenschutz & Sitzung, höchstens 3650 Tage): Wen Altsoftware als abgegangen führt, den
   anonymisiert das Programm sonst 90 Tage danach, und es soll nichts gelöscht werden. Die Frist legt
   die Schule fest ([datenschutz/nachweis.md](datenschutz/nachweis.md), B7). Ebenso die Fristen der
   Lesehistorie auf derselben Seite: Die früheren Ausleihen kommen mit, und was älter ist als die Frist,
   verliert in der ersten Nacht seine Person (0 = nie).
2. Ob die Theke die kurze Nummer der Altsoftware-Etiketten annehmen muss
   ([ARCHITEKTUR.md](ARCHITEKTUR.md) 11.5).
3. Exemplare mit LMF-Nummer: Am Testserver sind sie Sammelbestände, die Nummer klebt auf keinem Buch;
   fast alle ihre Titel stehen mit derselben ISBN in Altsoftware. Was dort fehlt und in der Schule steht,
   kommt über den Listenimport herein, der es ohne Etikett anlegt.
4. Etiketten mit `B-`-Nummern aus der Zeit am Testserver: Dort sind welche als gedruckt vermerkt, und
   die neue Datenbank vergibt ab `B-10001` neu. Klebt ein solches Etikett an einem Buch der Schule,
   bekäme ein anderes Buch dieselbe Nummer. Am Umstiegstag, vor der Übernahme, `barcode_seq` über die
   höchste des Testservers setzen; dann muss niemand die Regale absuchen:
   `SELECT max(substr(barcode_id, 3)::bigint) FROM buecher_exemplare WHERE barcode_id ~ '^B-[0-9]{1,15}$';` am
   Testserver, `SELECT setval('barcode_seq', <höchste>);` am Schulserver.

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
