# Offene Arbeit

Stand: 02.12.2026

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
- [ ] Einstellungen → LMF-Aktionen: „Neues Rückgabedatum“ steht höher als „Klasse“ und der
  Knopf. (5.218)
- [x] Einstellungen → Ausleihe & Fristen: Der Hinweis zum Ferien-Leseclub verschweigt, dass
  Schulbücher ausgenommen sind. (5.219)
- [ ] Theke ohne Netz: Das Band oben verdeckt einen Teil des Scanfelds. (5.220)
- [ ] „Ja, unwiderruflich abschließen“ und „Mit anderem Titel zusammenführen“ brechen auf zwei
  Zeilen um. (5.221)
- [ ] Berichte → Bestellberichte: Die Linie an der gewählten Art färbt die Trennlinie darunter. (5.222)
- [ ] Die Skripte, mit denen die Bilder der Hilfe entstehen, ins Repository legen. (5.223)
- [ ] Handbuch und Hilfe beschreiben dasselbe: entscheiden, was davon bleibt. (5.224)
- [ ] Theke: Ein Ausweis, der bei Escape noch unterwegs ist, öffnet danach sein Konto. (5.225)
- [ ] System-Logs → Theken-Auskunft: Ein bestelltes Buch steht als „Im Bestand“ da. (5.226)
- [ ] Zwei Stellen setzen „Medienkatalog anzeigen“ voraus, ohne danach zu fragen. (5.227)
- [ ] Bestellungen: Eine Suche ohne Treffer sagt nichts. (5.228)
- [ ] Hilfe: Ein Zettel ist im schmalen Fenster rechts abgeschnitten. (5.229)
- [ ] Ein Konto ganz ohne Recht sieht „Hilfe“ nicht und beginnt an der Theke. (5.230)
- [ ] Einstellungen: Zwei Hinweise nennen nicht alle Ausnahmen. (5.231)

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

### 5.218 Datumsfeld neben Auswahl und Knopf steht zu hoch

In „LMF-Verlängerung für eine Klasse“ steht das Feld „Neues Rückgabedatum“ 22 px über „Klasse“ und
über dem Knopf: Die Zeile richtet alle am unteren Rand aus (`items-end`, `LMFVerlaengerung.svelte`),
und unter dem Datumsfeld steht noch „TT.MM.JJJJ“. Dieselbe Form haben die Zeilen mit Datumsfeld in
`Bestandsbuch.svelte` und `BescheidDialog.svelte`. Nächster Schritt: alle drei am Programm ansehen,
ein Bild vorher und nachher zeigen, dann überall gleich ausrichten.

### 5.220 Das Band verdeckt einen Teil des Scanfelds

`OfflineAnzeige.svelte` liegt mit `fixed top-0` über der Seite und schiebt sie nicht nach unten. An der
Theke verdeckt es den oberen Rand des Scanfelds. Google zum Banner (Material 2, Material 3 hat keins):
„sharing the same elevation as screen content“, es schiebt den Inhalt also. Nächster Schritt: ein Bild
vorher und nachher zeigen, dann auf Auftrag bauen. `use:resthoehe` misst aus der Oberkante und muss ein
Band darüber sehen ([sweeps.md](sweeps.md), „Messung, die eine Änderung darüber nicht sieht“).

### 5.221 Zwei Knöpfe brechen um

„Ja, unwiderruflich abschließen“ (Rückfrage der Inventur, `useInventur.svelte.js`) und „Mit anderem
Titel zusammenführen“ (Maske eines Titels, `TitelZusammenfuehren.svelte`). Google zu Knöpfen: „Don’t
truncate or wrap label text“ und „ideally 1–3 words“ (M3 Buttons, Guidelines). Vorschlag:
„Abschließen“ unter der Frage „Inventur abschließen?“ und „Zusammenführen“; das Fenster, das sich
dann öffnet, heißt weiter „Mit anderem Titel zusammenführen“. Nächster Schritt: ein Bild vorher und
nachher zeigen, dann auf Auftrag bauen.

### 5.222 Die Linie der gewählten Art färbt die Trennlinie

In `BestellBerichte.svelte` setzt die gewählte Zeile `border-primary`, die übrigen
`border-transparent`. Beide färben alle vier Kanten, also auch die Trennlinie der Liste aus `divide-y`:
Unter der gewählten Art ist sie blau, unter den übrigen unsichtbar. Vorschlag: nur die linke Kante
färben (`border-l-primary`, `border-l-transparent`). Nächster Schritt: ein Bild vorher und nachher
zeigen, dann auf Auftrag bauen.

### 5.223 Aufnahmeskripte der Hilfe

Die Bilder der Hilfe entstehen mit Skripten an einer Wegwerf-Instanz; die Skripte liegen nicht im
Repository. Ändert sich eine Seite, ist ihr Bild nur mit ihnen gleich wieder aufzunehmen. Nächster
Schritt: auf Auftrag nach `scripts/hilfe/` legen und in SCRIPTS.md beschreiben.

### 5.224 Handbuch und Hilfe beschreiben dasselbe

`HANDBUCH.md` und die Blätter der Hilfe beschreiben dieselben Abläufe; eine Änderung ist an beiden
Stellen nachzuziehen, und kein Test hält sie zusammen. Nächster Schritt: entscheiden, ob das Handbuch
auf das schrumpft, was in keinem Blatt steht.

### 5.225 Ausweis unterwegs, wenn jemand Escape drückt

Ist ein Ausweis gescannt und die Antwort noch nicht da, schließen Escape, „Akte schließen“ und die
Schnellrückgabe nur das Konto davor. Die Antwort öffnet danach das gescannte; kommt keine, wird der
Ausweis ohne Netz gemerkt. Das nächste Buch ginge an ihn. Bei gewöhnlicher Antwortzeit kommt Escape nicht
dazwischen, bei hängendem Server schon. Entschieden ist (Commit 49ffa173e), dass die Antwort auf ein Buch
die Theke auch nach Escape erreicht: Sonst scannte man es noch einmal. Vorschlag: nur den Ausweis
verwerfen, wie beim Leeren der Theke (`omniboxBuchung.svelte.js`); die Prüfung „Escape nimmt die alten
mit …“ (`omniboxScanReihe.test.js`) hält heute das Gegenteil fest. Nächster Schritt: entscheiden.

### 5.226 Theken-Auskunft zu einem bestellten Buch

`FindeThekenExemplare` kennt nur ausgesondert und im Bestand. Ein bestelltes Exemplar hat seine Nummer
schon und steht grün als „Im Bestand“ da; die Buchakte nennt es „Bestellt“ (`exemplarStatus.js`).
Vorschlag: dasselbe Wort im neutralen Ton. Nächster Schritt: auf Auftrag bauen.

### 5.227 Zwei Stellen setzen „Medienkatalog anzeigen“ voraus

Es trifft nur Konten, deren Rechte jemand einzeln vergibt; ab Werk hat jede Rolle mit „Bestellungen
verwalten“ oder „Medienkatalog bearbeiten“ auch `view_books`.

- Bestellungen: Das Fenster zu einem Treffer fragt die Schlagworte ab und bekommt zweimal 403; das Feld ist
  gesperrt und sagt „Konnten nicht geladen werden“ (`TrefferPruefungSchlagworte.svelte`). Vorschlag: ohne
  das Recht nicht fragen und das Feld weglassen.
- Druck-Center → Fehlende Etiketten: „an den Druck übergeben“ und „noch einmal drucken“ melden Erfolg, aber
  den Reiter „Buch-Etiketten“ gibt es für das Konto nicht (`EtikettenNachdruck.svelte`). Vorschlag: beide
  Knöpfe nur mit den Rechten des Reiters, wie in Buchakte, Buchmaske und Bestellungen.

Nächster Schritt: auf Auftrag bauen.

### 5.228 Bestellsuche ohne Treffer

„Titel suchen & hinzufügen“ zeigt nach einer Suche ohne Treffer nichts (`BestellSuche.svelte`); ob nichts
gefunden wurde oder die Suche abbrach, ist nicht zu sehen. Die übrigen Titelsuchen sagen es. Vorschlag:
„Kein Titel gefunden“ in der Liste unter dem Feld. Nächster Schritt: ein Bild zeigen, dann auf Auftrag
bauen.

### 5.229 Zettel der Hilfe im schmalen Fenster

Ein Zettel bricht nicht um (`whitespace-nowrap`, `HilfeStrecke.svelte`) und wird am Rand des Bilds
abgeschnitten, wenn er breiter ist. Gemessen am 02.12.2026 über alle 180 Zettel: bei 400 px ragt einer um
11 px hinaus („Bibliothek oder Lernmittel, dazu die Signatur“, Blatt „Titel anlegen“), bei 360 px um 51 px
und zwei weitere um 1 px, bei 320 px sind es sieben. Vorschlag: höchstens so breit wie das Bild, darin
umbrechen; an breiteren Fenstern ändert sich nichts. Nächster Schritt: auf Auftrag.

### 5.230 Konto ganz ohne Recht

Nimmt jemand einer Rolle alle Rechte, fehlt auch „Hilfe“ (`HILFE_RECHTE` verlangt mindestens eines), und das
Konto beginnt an der Theke, die es nicht hat. Ein Konto, dessen Rechte keine eigene Seite öffnen, soll in
der Hilfe beginnen. Vorschlag: „Hilfe“ für jedes angemeldete Konto. Nächster Schritt: entscheiden.

### 5.231 Zwei Hinweise in den Einstellungen

- Ausleihe & Fristen: Die Zeile am Schalter „Ferien-Leseclub“ nennt nur die Schulbücher, der Text hinter
  „Mehr“ auch, was Abgänger leihen. Vorschlag: „Neue Ausleihen, außer Schulbüchern und allem, was Abgänger
  leihen, laufen bis zum Ferienende statt bis zur Regelfrist“.
- Mahnwesen: „Geräte und Dauerleihen wie Laptops sind ausgenommen“ gilt nur dem Zählen. Die Sperre trifft
  auch das Ausleihen eines Geräts, aber keine Schulbücher und keine Lehrkräfte (`pruefeAusleihSperren`).
  Vorschlag: „Geräte und Dauerleihen wie Laptops zählen nicht mit. Schulbücher und Lehrkräfte sind von der
  Sperre ausgenommen.“

Nächster Schritt: auf Auftrag.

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
