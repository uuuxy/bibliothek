# Kommandozeilen-Skripte und Werkzeuge

---

## 0. Reihenfolge beim Umstieg: die bisherige Bibliothekssoftware, dann LUSD — und nie umgekehrt

Die Importe hängen aneinander; die Reihenfolge steht sonst nur im Code:

1. **Bestand aus der bisherigen Bibliothekssoftware** (Abschnitt 1) — Titel und Exemplare mit Barcodes.
2. **Personen aus der bisherigen Bibliothekssoftware und -Ausleihen im selben Lauf** (`-personen -ausleihen`, Abschnitt 1).
   Die Ausleihen finden ihre Entleiher nur über eine Zuordnung im Speicher des laufenden
   Prozesses; ein späterer Ausleihlauf meldet alle als „ohne Entleiher". Das Paket (Abschnitt 1a),
   im Programm eingespielt, erledigt Bestand, Personen und Ausleihen in einem Lauf
   ([DEPLOYMENT.md](DEPLOYMENT.md), Abschnitt 9).
3. **LUSD-Import** (All_Inklusiv-Bericht, der einzige Export mit Schüleradresse). Er erkennt
   Schüler aus der bisherigen Bibliothekssoftware an Name + Geburtsdatum und übernimmt sie samt Klasse und Anschrift, statt
   sie doppelt anzulegen. Die Datei muss alle Klassen enthalten: Wer darin fehlt, wird
   Ehemaliger ([LUSD.md](LUSD.md) §2). Der Personenlauf aus der bisherigen Bibliothekssoftware kann das NICHT: nach einem LUSD-Import
   legt er jeden Schüler ein zweites Mal an — seine Wiederholungssperre zählt nur
   Zeilen aus der bisherigen Bibliothekssoftware.

Das Geburtsdatum ist die Brücke: Fehlt es in der bisherigen Bibliothekssoftware, ordnet der LUSD-Import allein über den Namen
zu, und bei zweien gleichen Namens gar nicht.

## 1. ALTSOFTWARE-Altbestand (`cmd/altsoftware-altbestand`)

An der Schule spielt das Programm das Paket ein (Abschnitt 1a, [DEPLOYMENT.md](DEPLOYMENT.md),
Abschnitt 9). `cmd/altsoftware-altbestand` liest dasselbe Paket am Arbeitsrechner: Der Trockenlauf zeigt
alles, was ankäme, auch die Standorte, und der Lauf schreibt es an der Oberfläche vorbei in eine
Datenbank. Das Passwort steht in `ALTSOFTWARE_PASSWORT`. Was dieser Abschnitt über die Übernahme sagt,
gilt für beide Wege.

```bash
# 1. Trockenlauf – liest und berichtet, schreibt nichts. Mit denselben Schaltern wie der
#    Lauf (etwa -personen -ausleihen): Dann nennt er auch Lesergruppen ohne Zuordnung.
go run ./cmd/altsoftware-altbestand -paket Uebernahme.altsoftware -trocken

# 2. Übernahme
go run ./cmd/altsoftware-altbestand -paket Uebernahme.altsoftware -db "$DATABASE_URL"
```

**Was übernommen wird**, steuern `-bestand` (Vorgabe an), `-personen` und `-ausleihen`
(Vorgabe aus). Die Vorgabe ist Absicht: Aus einem alten Stand legen Personen und Ausleihen
Schüler an, die längst nicht mehr an der Schule sind, und melden Bücher als verliehen, die im
Regal stehen. Für einen aktuellen Stand sind beide Schalter richtig. `-ausleihen` verlangt
`-bestand` und `-personen` im selben Lauf, weil die Ausleihen Buch und Leser über die Kennungen
dieses Laufs finden; sonst hält das Werkzeug an, bevor es schreibt.

**Barcodes:** `-barcodes altsoftware` (Vorgabe) schreibt den Wert, den ein Scanner vom
Buchetikett liest — eine **EAN-13**, nicht die daneben gedruckte Exemplarnummer:

```
7 6 8 8 7 0 0   0 1 2 3   5   1      Exemplar-Nr. 76887 → 7688700012351
└ Exemplarnr., ┘ └ Bibl.-Nr┘ │   └ Prüfziffer
  rechts auf 7    0123       └ Stellenzahl der Exemplarnummer
  Stellen genullt
```

Belegt an gescannten Büchern und an jedem Exemplar einer Sicherung; die Nummern hier sind
erfunden. Die Spalte `Barcode` der bisherigen Bibliothekssoftware ist dieselbe EAN-13, gesetzt für eine EAN-13-Schrift
(`7 *qjpöpö#-yxccv*` ergibt `7170000012334`). Die Übernahme nimmt deshalb diese Zeichenkette als Etikett (`altsoftware.etikettZiffern`)
und rechnet aus Exemplar- und Bibliotheksnummer (`altsoftware.EtikettBarcode`) nur, wenn sie
fehlt. Weichen beide ab (etwa Bibliotheksnummer 0 in der Spalte), gilt das Etikett, mit Vermerk im
Protokoll. Der Bestand bleibt
damit ohne Neubeklebung scannbar.
**Schlagworte:** Mit dem Bestand kommen alle
Schlagworte der Titel mit, aus den Tabellen `Schlagworte` und `Schlag_zuord`, geschrieben über
den Pfad des Buchformulars (`repository.SetzeSchlagworte`): Leerraum wird zusammengezogen,
dieselbe Schreibweise in anderer Groß- und Kleinschreibung ist dasselbe Wort, höchstens 300 je
Titel. Ein leeres oder zu langes Wort fällt weg, eine längere Liste wird gekürzt — beides mit
Vermerk im Protokoll; das Buch selbst kommt in jedem Fall an. Die Verweise
(`Verweise_Schlagworte`, `Verweis_Zu_Schlagworte`) kommen als Verweise mit: Das Programm führt je Verweis
ein Ziel, von mehreren gilt das zuerst erfasste. Ein Wort, das selbst an Titeln steht, bleibt
Schlagwort, eines ohne Ziel kommt nicht mit (`internal/altsoftware/schreiber_verweise.go`).
**Interessenkreise:** Die Tabellen `Interessenskreis` und `IntZuMed` kommen
als Schlagworte mit, hinter den Schlagworten des Titels und über denselben Pfad; ein gleichlautendes
Wort („U plus") zählt einmal. Eine Schule kann darin Zielgruppen führen (Sekundarstufe 1 und 2,
Lehrer, Referendare). Die Stufe ergibt die Jahrgangsspanne, wo die Signatur keine nennt. Alle sechs
Dateien sind Pflicht. Der Bericht führt die Schlagworte als eigenen Abschnitt mit Abgleich an der
Datenbank; die Interessenkreise stehen dort als eigene Zeile. **Fach:** Nennt die Signatur keins,
kommt es aus den Schlagworten, wenn sie genau ein Fach nennen; der Bericht zählt beide Herkünfte
unter „Bestand".
**Eigentum:** Der Bericht nennt unter „Bestand", wie viele Exemplare ihr Eigentum aus dem
Vermerk aus der bisherigen Bibliothekssoftware bekommen (Land, Schulträger, Spende), wie viele einen bekannten Vermerk ohne
Zuordnung tragen und wie viele einen unbekannten. Die letzten stehen einzeln im Protokoll, mit
Exemplarnummer und ohne Wortlaut; nachsehen in der bisherigen Bibliothekssoftware
(Tabelle `Exemplar`). Vermerke, die nur
eine Schule führt, etwa ihren Schulträger oder ihren Namen, nennt `altsoftware-paket` mit
`-vermerk 'Vermerk=Topf'` (mehrfach; Topf `land`, `schultraeger`, `spende` oder leer für bekannt
ohne Zuordnung). Im Programm stehen sie nicht, weil sie sagen, welche Schule es ist. Ein Exemplar
ohne Vermerk wird zur Spende, wenn seine Erwerbungsart eine ist: `altsoftware-paket -spende 901` (mehrfach)
nennt die Nummern aus der Tabelle `sonderwerte` der bisherigen Bibliothekssoftware. Der Bericht zählt diese Spenden für sich.
**Hinweise:** Rückgabehinweis, Ausleihtext und Bemerkung eines Exemplars und der Rückgabehinweis seines
Titels werden sein Hinweis beim Scannen („1 CD hinten im Buch“, `buecher_exemplare.hinweis`); die Theke
zeigt ihn bei Ausleihe und Rückgabe, die Buchakte an der Exemplarkarte. Sie sind Freitext und können
Personen nennen, und den Hinweis liest jeder mit `view_books` oder an der Theke; der Trockenlauf listet
sie. Über 255 Zeichen kürzt die Übernahme und vermerkt es im Protokoll.
**Weitere Angaben am Titel:** Reihe, Sprache, Umfang, Annotation, Beigaben, Erscheinungsort, Fußnote und
die übrigen Spalten, für die das Programm kein Feld hat, stehen nach der Übernahme unverändert bei der
Herkunft des Titels (`buecher_titel.erweiterte_eigenschaften`, Schlüssel `altsoftware_…`,
`internal/altsoftware/titelangaben.go`). Die Oberfläche zeigt sie nicht, bis auf Reihe und Sprache: Sie
kommen dazu in die Felder des Titels (FACHKONZEPT.md §13). In der bisherigen Bibliothekssoftware sind beide
Nummern; als Wort kommen sie mit, wenn die Mappe die Tabellen `Reihe` und `Sprache` trägt.
**Angaben am Leser:** Die Bemerkung kommt in das Feld der Akte, samt drei Info-Feldern der bisherigen Bibliothekssoftware, das
Telefon ebenso, beim Kollegium dazu das Geburtsdatum. Die E-Mail eines Schülers kommt als die seiner
Eltern, die einer Lehrkraft als Adresse ihres Kontos; was kein Feld findet (Praktikum, eine schon vergebene
Adresse, keine Adresse), bleibt in den Altdaten. Ebenso, was an einem Konto, das schon bestand, anders steht
(Name, Telefon, Bemerkung, Geburtsdatum, Adresse) oder nicht in die Spalte passt: Die Altdaten entscheiden
an der geschriebenen Zeile, was fehlt (`altsoftware.ladeStand`). Das Abgangsjahr rechnet dieselbe
Regel wie Handanlage und LUSD-Import (`repository.AbgaengerJahrAm`). Telefon und E-Mail der Schüler darf die Schule nur mit Einwilligung führen (SchDSV, Anlage 1,
1.5 und 1.15).
**Kürzel und Konten:** die bisherige Bibliothekssoftware hat kein Feld für das Kürzel einer Lehrkraft; es steht im Titel des
Lesers, sonst im zweiten Titel. Es wird die LDAP-Kennung ihres Kontos, und sie kann sich bei „Mein
Portal“ anmelden. Bei U-plus nicht: Es meldet sich mit der Schul-E-Mail am Mailserver an
(`leserart.HatLDAPKennung`). Ein Kürzel, das die bisherige Bibliothekssoftware bei zwei Personen führt oder das schon zu einem
anderen Konto gehört, bekommt niemand, mit Warnung im Protokoll. Die bisherige Bibliothekssoftware führt auch Kürzel von
Lehrkräften weiter, die gegangen sind: Wer eines davon neu bekommen hat und in der bisherigen Bibliothekssoftware ohne Kürzel
steht, meldet sich sonst am Konto des Vorgängers an. Die Konten deshalb vor der ersten Anmeldung unter
Benutzer & Rechte durchsehen. Wer am Server schon ein Konto hat (erkannt am Kürzel mit demselben
Nachnamen, sonst an der E-Mail, sonst am Namen), bekommt Ausweis und Ausleihen an dessen Leserzeile;
Rolle, Anmeldung, Adresse und ein Foto, das dort schon steht, bleiben (`internal/altsoftware/konten.go`,
`fotos.go`). Passen zwei Konten gleich gut, steht
die Person für sich, mit Warnung im Protokoll; zusammengeführt wird in der Akte.
**Frühere Ausleihen:** Aus `ExemplarHistorie` kommt jede zurückgegebene Ausleihe mit Buch, Leser,
Ausgabe und Rückgabe. Die bisherige Bibliothekssoftware führt manche ein zweites Mal ohne Rückgabe (dasselbe Buch, derselbe Leser,
derselbe Tag, auch zu einer noch laufenden); diese Zeile ist keine eigene Ausleihe und steht nur in den
Altdaten. Jede andere ohne Rückgabe endet mit der nächsten Ausgabe desselben Buchs. Eine Frist führt
die bisherige Bibliothekssoftware dort nicht, sie steht auf dem Tag der Rückgabe. Wessen
Leser es in der bisherigen Bibliothekssoftware nicht mehr gibt, der kommt ohne Person. Die Historie beginnt spät; was davor war,
steht nur am Exemplar (`LetztVerlVon`, `LetztVerlBis`). Diese letzte Ausleihe kommt ohne Person mit, wo
keine andere desselben Buchs so jung ist, sonst gälte das Buch als nie ausgeliehen. Danach gelten die Löschfristen des Programms
(Einstellungen → Datenschutz & Sitzung): In der ersten Nacht trennt der Lauf der Lesehistorie, was älter
ist, von der Person; soll sie bleiben, steht die Frist vor der Übernahme auf 0.
Zeiten führt die bisherige Bibliothekssoftware ohne Zeitzone, und die Übernahme liest sie als UTC
(`datumAus` in `internal/altsoftware/verleih.go`): Angezeigt steht eine Uhrzeit deshalb eine bis zwei
Stunden zu spät, ein Tag ohne Uhrzeit als 01:00 oder 02:00 Uhr. Übernommene Ausleihen tragen kein
Kennzeichen; die eingespielten Zeiten bleiben deshalb, wie sie sind.
**Ausgesonderte Bücher:** Aus `Abgang` kommt jedes Buch, das im Bestand war, in die Bestandsbücher
(`geloeschte_exemplare`), mit der Nummer seines Etiketts, dem Topf aus dem Vermerk oder der Regel des
Programms und einem der vier Gründe (`altsoftware.abgangsgrund`). Ohne Zugangsdatum steht es im Abgangsbuch,
aber in keinem Zugangsbuch.
**Bestellungen:** Aus `BestellungenMetaData` kommt jede Bestellung mit Bestelldatum in die
Bestellhistorie (`herkunft = 'altsoftware'`), ihre Exemplare hängen an ihr. Der Einzelpreis ist der nach
Rabatt, wie er in der Summe und am Exemplar steht; das Dokument nennt den Ladenpreis und die Prozente. Nennt
es für alle Zeilen denselben Rabatt in ganzen Prozent und ergeben die Zeilen damit die Summe, trägt der Server
beim Start Ladenpreis und Nachlass nach (`altsoftware.TrageBestellpreiseNach`). Auf
einen Titel zeigt eine Position nur über ein Exemplar derselben Bestellung, denn die bisherige Bibliothekssoftware vergibt die Nummer
eines ausgesonderten Buchs neu. Bei einer großen Bestellung schneidet die Mappe das Dokument ab
(32.767 Zeichen); die fehlenden Exemplare füllen die Zeile ihres Titels, der Rest bekommt eigene. Sie warten
auf keine Bestätigung, und eine Mail geht nicht hinaus. Was keine Bestellung hat, behält seinen Lieferanten am Exemplar; das
Zugangsbuch nennt ihn.
**Altdaten:** Alles, wofür das Programm kein Feld hat, kommt zeilengetreu mit
(`internal/altsoftware/altdaten.go`): was an einer Person hängt, in `leser.altdaten` (Auskunft, Anonymisierung
und Zusammenführen kennen die Spalte), alles andere als CSV in Teilen in die Tabelle `altdaten`. Dort
steht kein Leser: Wer was ausgeliehen hat, steht an der Ausleihe, die Hinweise stehen am Exemplar, und wer
in der bisherigen Bibliothekssoftware gearbeitet hat, kommt nicht mit. Nur die Bestelldokumente nennen Adresse und Nachricht dessen,
der bestellt hat, und ein Freitext an einem ausgesonderten Buch kann einen Namen tragen. Die Oberfläche zeigt die Altdaten nicht; gelesen werden sie in der Datenbank
(`SELECT inhalt FROM altdaten WHERE tabelle = 'Statistik' ORDER BY teil`).
**Standorte:** Jedes Exemplar kommt mit seinem
Standort an (`buecher_exemplare.standort`). Die bisherige Bibliothekssoftware führt ihn an zwei Stellen: am Exemplar
(`Sonderstandort`, etwa „Videoschrank") und am Titel, wo die Bibliothek ihn als dritten
Verfasser eingetragen hat (etwa „Bibliothek Klassensatz Regal 11", „LMF", „Schulseelsorge").
Der Vermerk am Titel gilt für jedes Exemplar des Titels ohne eigenen Sonderstandort und steht
nicht als Verfasser am Buch. Nennt er „LMF", kommt der Titel als Lernmittel an, auch ohne
LMF-Signatur. Ein Schulbuch ohne beides kommt als Bibliotheksbuch an: mit der Frist und dem
Ausleihlimit der Schülerbücherei, im öffentlichen Katalog und in der Statistik unter „Bibliothek“. Dort
steht es nach der Übernahme unter Renner → „Alle anzeigen“; umgestellt wird es am Titel unter „An der
Schule“. Der Trockenlauf listet jeden Wert beider Stellen mit seiner Zahl. Ein Vermerk
ist jeder Eintrag der dritten Verfasserstelle ohne Komma; darunter fällt auch ein Verfasser in
der Form „Vorname Nachname". Die Liste deshalb vor dem Lauf lesen und, was kein Standort ist, beim
Bauen des Pakets ausnehmen (`altsoftware-paket -kein-standort "Hörbuch"`, mehrfach möglich). Ein
ausgenommener Vermerk bleibt Verfasser, ein ausgenommener Sonderstandort kommt nicht mit. Die
Listen können Namen tragen: die bisherige Bibliothekssoftware schreibt beim Rundlauf einer Zeitschrift Nummer und Namen des
letzten Lesers in den Sonderstandort. Die Generalprobe (Abschnitt 1b) zeigt deshalb nur die Zahlen.

`-barcodes neu` vergibt stattdessen frische `B-XXXXX` aus `barcode_seq` — derselben
Sequenz, aus der die Anwendung ihre Barcodes zieht — und setzt voraus, dass jedes Buch
ein neues Etikett bekommt.

**Neue Nummer, neues Etikett:** Eine Nummer aus `barcode_seq` bekommt auch mit
`-barcodes altsoftware` jedes Exemplar, dessen Etikett schon ein anderes trägt („Barcode bereits
vergeben" im Protokoll), aus dem sich kein Etikett bilden lässt oder dessen Nummer zu lang für
die Spalte ist. Diese Exemplare legt der Lauf als ungedruckt an; sie
stehen im Druck-Center unter „Fehlende Etiketten", mit `-barcodes neu` alle. Bis das neue
Etikett klebt, liefert ein Buch mit doppeltem Etikett am Scanner die Nummer des Exemplars,
das die Nummer behalten hat.

**Etiketten einer anderen Anlage:** Eine neue Datenbank zählt ab `B-10001`. Klebt an einem Buch ein
Etikett, das der Testserver gedruckt hat, bekommt später ein zweites Buch dieselbe Nummer. Dann vor dem
nächsten Druck `barcode_seq` über die höchste dieser Nummern setzen: `SELECT setval('barcode_seq', …);`

Trägt die Tabelle `FremdBarcode` der bisherigen Bibliothekssoftware für ein Exemplar ein Ersatzetikett, gewinnt das
gegen die EAN-13 des Etiketts, auch wenn sich diese aus fehlender oder unlesbarer
Exemplarnummer gar nicht bilden ließe. Dasselbe gilt für Schülerausweise: `fremdlesernummer.csv`
ordnet einem Leser (`Leser` = Buchungsnummer) seine Kartennummer zu (`FremdNummer`). Die Karten
der Schule tragen den verschlüsselten Leserbarcode der bisherigen Bibliothekssoftware (`B` und elf Ziffern); die bisherige Bibliothekssoftware speichert
ihn nicht, sondern rechnet ihn beim Druck, und die Tabelle `FremdLeserNummer` ist dort leer. Die
Liste kommt deshalb aus dem Etikettendruck „Barcode – Leser“ aller Leser.
Beide Dateien sind optional; fehlen sie, rechnet der Import mit den Nummern aus der bisherigen Bibliothekssoftware.

**Zustand der Exemplare:** Der `Status` der bisherigen Bibliothekssoftware (Tabelle `Stati`, feste Nummern) entscheidet, wie ein
Exemplar ankommt (`internal/altsoftware/exemplarstatus.go`). „Bestellt“ und „noch nicht erschienen“
stehen im Wareneingang, ohne Etikett und ohne Zugang, bis sie dort eingebucht werden.
„Präsenzbestand“, „Reparatur“, „in Bearbeitung“, „nicht auffindbar“ und „bedingter Präsenzbestand“
kommen gesperrt an, die Notiz nennt den Grund; einen eigenen Präsenzbestand kennt das Programm
nicht, ein Scan an der Theke gibt auch diese Bücher wieder frei. „Bedarf erfasst“ ist eine
Bestellliste und kein Buch: Diese Exemplare kommen nicht mit, ihr Titel behält die Signatur. Ein
Status außerhalb der Liste kommt gesperrt an, mit Warnung im Protokoll. Eine offene Ausleihe geht
jedem Status vor. Bericht und Trockenlauf nennen die Zahlen unter „Zustand“.

**Fotos** stehen im Paket (Abschnitt 1a). Der Lauf verschlüsselt sie mit
`APP_ENCRYPTION_KEY` und legt sie über die Tür der Akte ab; ohne den Schlüssel hält er an. Ein Foto,
das sich nicht schreiben lässt, kostet keine Person und steht als Warnung im Protokoll.

**Härtung:** Der ganze Lauf ist eine Transaktion (`altsoftware.Lauf`): Bricht er ab, ist nichts
geschrieben, und er lässt sich nach der Ursache neu starten. Darin ein Savepoint je Datensatz
(`internal/uebernahme`), Postgres-Fehler nach SQLSTATE eingeordnet, Abwertungen (verworfene ISBN,
gekürztes Feld) getrennt von Ausfällen protokolliert nach `altsoftware_import.log`. Nach jedem Abschnitt
wird die gemeldete Zahl gegen den tatsächlichen Zeilenzuwachs gehalten. Zwei Läufe zugleich hält
eine Sperre der Datenbank auseinander.

**Wiederholung:** Ein zweiter Lauf wird abgelehnt — es gibt keinen natürlichen Schlüssel, an dem
Postgres die Dublette erkennen könnte. Geleert wird mit `scripts/bestand_leeren.sql` (Abschnitt 5): Es
nimmt Bücher, Leser, Fotos und Ausleihen und lässt Konten samt Ausweis, Rechte und Einstellungen stehen.
Wer ein Konto behält, bekommt beim nächsten Lauf seine Ausleihen an dessen Leserzeile zurück. Der andere
Weg ist eine neu angelegte Datenbank (entschieden am 28.09.2026, [DEPLOYMENT.md](DEPLOYMENT.md),
Abschnitt 9); sie verliert auch Konten und Einstellungen.

**Ersatznummern nach dem Leeren:** Wer keine verwendbare Ausweisnummer mitbringt, bekommt
`A-<Kennung aus der bisherigen Bibliothekssoftware>`. Das Leeren löscht die Zeile der Person, und eine gelöschte A-Nummer
vergibt das Programm nicht noch einmal (Migration 146) — der zweite Lauf gibt diesen Personen
`A-<Kennung aus der bisherigen Bibliothekssoftware>-2`. Karten, die nach dem ersten Lauf gedruckt wurden, gelten dann nicht
mehr. Nummern aus der bisherigen Bibliothekssoftware selbst (Lesernummer, Leserbarcode der Karte) betrifft das nicht:
Sie sind keine A-Nummern.

**Lehrkräfte** werden mit `aktiv = true` angelegt — die Ausweis-Abfrage der Omnibox
filtert darauf, eine inaktive Lehrkraft wäre am Scanner unauffindbar. Ohne Kürzel sperrt den
Login die Adresse: Anmeldung geht dann nur über IMAP gegen den Schul-Mailserver, und
`altsoftware-1234@altsoftware.invalid` gibt es dort nicht. `-lehrer-inaktiv` kehrt das um, macht die Karten
aber wertlos.

**Jeder Leser kommt an:** Praktikanten, Sekretariat, U-plus und die
Sammelkonten der Fachbereiche ins Kollegium (Ausleihen als Dauerleihe, keine Mahnung), jeweils
mit ihrer eigenen Art — Praktikum, Sekretariat, U-plus, Fachbereich. Praktikum und
Fachbereich bekommen kein Konto, nur die Leserzeile; Sekretariat und U-plus ein Konto mit
Platzhalter-Adresse wie eine Lehrkraft. „Im Ausland" kommt als Schüler mit der
Klasse `AUS`. Ein Schüler, dessen Klasse keinen Jahrgang nennt, bekommt das Abgangsjahr der
Handanlage (Kalenderjahr + 5) und eine Warnung. Eine Lesergruppe, die keiner Art zugeordnet
ist (etwa „Undefinierte Untergruppe"), **hält
den Lauf mit `-personen` an, bevor er etwas schreibt** — der Trockenlauf mit denselben
Schaltern endet dann ebenfalls mit 1 und nennt Gruppe, Personen- und Ausleihzahl. Zuordnen in
der bisherigen Bibliothekssoftware selbst (die Personen in ihre Gruppe setzen und neu ausgeben), beim Bauen des Pakets mit
`altsoftware-paket -gruppe 'Untergruppe=Art'` (mehrfach, Art wie in der bisherigen Bibliothekssoftware: Schüler, Abgegangen,
Lehrer …) oder, für eine neue Gruppenbezeichnung, in `artAusUntergruppe`
(`internal/altsoftware/leser.go`).

**Alles, was sich übernehmen lässt, kommt mit** (entschieden am 28.11.2026): Leser einer Gruppe ohne
Art kommen mit `-gruppe` als Schüler an, nicht als „Abgegangen“. Aktiv sind sie wie alle Schüler
aus der bisherigen Bibliothekssoftware bis zum LUSD-Import: Wer in dessen Datei fehlt, wird Ehemaliger (`sammleAbgaenger`,
`internal/lusd/klassifizierung.go`), und mit dem Abgang beginnt die Karenz. Wen die bisherige Bibliothekssoftware selbst als
abgegangen führt, der kommt gleich als Ehemaliger an wie nach einem Abgang im LUSD-Abgleich
(gesperrt, an der Theke nur Rückgabe, Klasse `ABG`). Auch die Standorte kommen alle mit.

**Woher die Art kommt** (`artDerGruppe`): In älteren Ständen steht sie in der Untergruppe
(„Schüler“, die Klasse in der Kurzbezeichnung). Heute steht in der Untergruppe die Klasse („05F1“)
und die Art in der Obergruppe (`Leser_OG`: Förderstufe, Realschulzweig, Gymnasialzweig,
Sekundarstufe II, Lehrer …); die Klasse kommt dann aus der Untergruppe, denn die Kurzbezeichnung
der Einführungsphase heißt „ET1“ statt „11T1“. Eine Klasse ohne Obergruppe erkennt der Lauf am
Namen: Jahrgang und Zweig („13T8“), „ET…“ (Einführungsphase) und „IKL…“ (Inklusionsklasse) sind
Schüler. Ein Leser ohne Vor- und Nachnamen und ohne Ausleihe kommt nicht mit; der Bericht zählt
ihn.

**Sperren:** Ein Schüler, den die bisherige Bibliothekssoftware sperrt (Sperrdatum `GesperrtAm`), kommt gesperrt an, über
die Tür der Akte, mit dem Grund „In der bisherigen Bibliothekssoftware gesperrt am TT.MM.JJJJ: Begründung“. Eine
Begründung ohne Sperrdatum sperrt nicht: Das Sperrkennzeichen der bisherigen Bibliothekssoftware (`Leser.Flags`, vierte
Stelle) steht nur an Lesern mit Datum. Kollegen sperrt das Programm nicht; ihre Sperre steht als
Warnung im Protokoll.

**Rückgabewerte:** 0 vollständig · 1 abgebrochen, nichts geschrieben · 2 unvollständig (Details im
Protokoll).
Nach dem schreibenden Lauf legt das Kommando sein Ergebnis in `system_einstellungen` ab
(`altsoftware_uebernahme_ergebnis`: Zeit, abgebrochen, vollständig, Zahl der Fehler und Warnungen,
Name des Protokolls; keine Namen). Die Betriebsbereitschaft nennt es eine Woche lang, die
Alarm-Mail meldet einen abgebrochenen oder unvollständigen Lauf, Warnungen mit dem Schalter
„Auch Warnungen mailen“. Ein Lauf, der vor dem Schreiben anhält, und ein Probelauf legen nichts ab.

### 1a. Das Paket: Excel, Etikettendruck und Fotos in einer Datei (`cmd/altsoftware-paket`)

Die Schule führt die bisherige Bibliothekssoftware mit SQL Server. Excel holt die Tabellen mit „Daten abrufen“ aus der
Datenbank ins Datenmodell der Mappe (Power Pivot, die Blätter bleiben leer). `cmd/altsoftware-paket`
liest dieses Datenmodell selbst (`internal/altsoftwareexcel`), dazu den Etikettendruck „Barcode – Leser“
aller Leser (PDF) und den gepackten Fotoordner, und baut daraus eine verschlüsselte Datei:

```bash
go run ./cmd/altsoftware-paket -mappe Mappe.xlsx -ausweise Etiketten.pdf -fotos Fotos.zip \
  -gruppe 'Gruppe ohne Art=Schüler' -vermerk 'Musterkreis=schultraeger' -kein-standort 'Hörbuch' \
  -spende 901 -ziel Uebernahme.altsoftware
```

- **Wo:** am Arbeitsrechner, nicht am Server. Gebraucht werden `pdftotext`, `pdftoppm` (poppler) und
  `zbarimg` (zbar); der Etikettendruck dauert einige Minuten.
- **Mehrere Mappen:** `-mappe` darf mehrfach stehen. Steht eine Tabelle in zweien, gilt die zuerst
  genannte.
- **Was entsteht:** jede Tabelle als CSV (`altsoftware.Quelltabellen`), ohne Kennwörter und Schlüssel, die
  Fotos als WebP, dazu die Zuordnungen des Aufrufs (`-gruppe`, `-vermerk`, `-kein-standort`, `-spende`).
  Weglassen lässt sich nichts; wer die Datei einspielt, entscheidet nichts. Verschlüsselt wie die
  Sicherungen (`internal/backupkrypto`). Eine gefüllte Tabelle der Mappe, die weder im Paket noch eine
  Sicht auf andere ist, nennt der Befehl als „ohne Platz“. Die Fassung des Pakets passt zu genau einer
  Fassung des Programms; ein Programm davor weist es ab.
- **Das Passwort** nennt der Befehl am Ende, es steht nirgends sonst. Es geht auf einem anderen Weg
  zur Schule als die Datei.
- **Ausweise:** Der Befehl hält an, wenn sich ein Etikett nicht eindeutig einem Strichcode zuordnen
  lässt, wenn zwei Leser denselben bekämen (der eigene war unlesbar, der nächste darüber gehört einem
  anderen Kind) oder wenn `FremdLeserNummer` in der bisherigen Bibliothekssoftware schon Nummern trägt. Ohne `-fotos` entsteht ein Paket
  ohne Fotos.
- **Prüfung:** Vor dem Schreiben öffnet er das Paket wieder und liest es wie die Übernahme;
  Lesergruppen ohne Art halten ihn an; unbekannte Eigentumsvermerke, Spenden, Hinweise, frühere
  Ausleihen, ausgesonderte Bücher und Bestellungen zählt er.
  `altsoftware-altbestand -paket … -trocken` zeigt den ganzen Trockenlauf, auch die Standorte und Hinweise.
- **Ausgabe:** Zählungen und Gruppennamen, kein Leser. Das Paket und seine Quellen tragen alle
  Schülerdaten: nie ins Repository (`scripts/git-hooks/keine-daten.sh`), und wie lange sie bleiben,
  legt das Löschkonzept der Schule fest ([datenschutz/nachweis.md](datenschutz/nachweis.md), B7).

**Einspielen** im Programm unter Einstellungen → Datenverwaltung → Übernahme aus der bisherigen Bibliothekssoftware
([DEPLOYMENT.md](DEPLOYMENT.md), Abschnitt 9).

### 1b. Generalprobe mit einem Paket (`scripts/generalprobe/`)

Spielt ein Paket in eine frische Datenbank ein und prüft das Ergebnis durch die Anwendung — der
Probelauf vor dem Umstieg. Läuft auf dem Arbeitsrechner, nicht am Server.

```bash
ALTSOFTWARE_PASSWORT=… scripts/generalprobe/generalprobe.sh Uebernahme.altsoftware
```

Was die Probe tut, in dieser Reihenfolge:

1. **Neuaufbau:** Image aus dem aktuellen Stand, leere Datenbank, das Backend legt sie selbst
   an; alle Migrationen müssen eingetragen sein.
2. **Abschottung, bevor Daten hineinkommen:** Das Backend hängt nur an einem Netz ohne Weg ins
   Internet (erreicht es doch eins, bricht die Probe ab). Anmeldung über die IMAP-Attrappe,
   keine Mail, kein S3, kein Cover-Abgleich.
3. **Auspacken:** Die Tabellen des Pakets liegen für die Vergleiche als CSV im Arbeitsverzeichnis
   (`paket_auspacken.go`), gelesen unabhängig vom Code der Übernahme.
4. **Übernahme über die Türen der Seite:** Das leere Programm bietet sie an, ein falsches Passwort
   und eine Übernahme ohne Probelauf weist es ab, der Probelauf schreibt nichts und nennt dieselben
   Zahlen wie die Übernahme, ein zweiter Versuch wird abgewiesen.
5. **Vergleich mit dem Paket:** jeder Titel, jedes Exemplar, jeder Leser, jede Ausleihe und jedes
   Foto ist angekommen; jede frühere Ausleihe, jedes ausgesonderte Buch und jede Bestellung steht da wie
   in der bisherigen Bibliothekssoftware, und zu jeder Tabelle jede Zeile und jede Spalte (`probe_alles.py`); kein Titel mit einem Nichtsortierzeichen, kein Titel
   mit Leerraum in Folge, die Auflage an jedem Titel wie in der bisherigen Bibliothekssoftware; das Protokoll nach Grund
   gezählt, ohne Werte.
6. **Theke,** über das interne Netz so angesprochen wie von der Oberfläche: Etikettenwerte je
   Stellenzahl der Exemplarnummer (aus der Spalte `Barcode` der bisherigen Bibliothekssoftware, unabhängig vom Code der
   Übernahme gelesen), Ausweis, Ausleihe und Rückgabe, Rückgabe eines in der bisherigen Bibliothekssoftware verliehenen
   Buchs, Buchliste für die Theke ohne Netz, Etikett-Nachdruck, Mahnwesen mit den Mahnbriefen
   aller Klassen (über „Mahnbriefe drucken", das die Mahnung dabei zählt), Leserdatei, Katalog und
   jedes Foto über die Nummer der Karte. Ausleihe und Rückgaben werden an der Datenbank belegt.
7. **Nachtsicherung** mit dem Code des Jobs (`nachtsicherung.go`, ohne S3 und Mail) und
   **Wiederherstellung** nach [resilience_and_recovery.md](resilience_and_recovery.md) 2a in
   eine Wegwerf-Datenbank: Einspielen mit `ON_ERROR_STOP`, Zeilen je Tabelle gegen den Dump
   (Schritt 7), Tabellen, Indizes und Trigger gleich, das Programm startet darauf.

**Voraussetzungen:** Docker, Go, Python 3, `psql` und `pg_dump` in Version 18; Port 5436 frei. Die
Probe braucht einige Minuten.

**Personendaten:** Tabellen, Protokoll und Dumps liegen nur in einem Arbeitsverzeichnis
(`mktemp`, nur für den eigenen Benutzer lesbar) und werden am Ende gelöscht, der Stack mit
`down -v`. Die Ausgabe nennt Zählungen und Nummern, keinen Namen. `--behalten` lässt beides zur
Durchsicht stehen und nennt die Befehle zum Löschen.

**Rückgabewerte:** 0 jede Prüfung bestanden · 1 eine Prüfung abgewichen oder abgebrochen.

**Die Probe läuft in keinem Prüflauf der CI.** Sie spricht die Türen der Anwendung selbst an
(`scripts/generalprobe/theke.py`, `uebernahme.py`); wer eine Route entfernt oder umbenennt, sucht
sie auch dort. Eine entfernte Route fällt dort erst beim nächsten Lauf der Probe auf. Die Probe
deshalb laufen lassen, bevor ein Stand als Beleg für die Übernahme dient.
Ebenso nur von Hand läuft der Test am echten Altbestand (`internal/altsoftware/altbestand_test.go`):
Mit `--behalten` liegen die Tabellen des Pakets im Arbeitsverzeichnis, und
`ALTSOFTWARE_CSV_DIR=<Arbeitsverzeichnis>/export go test ./internal/altsoftware/ -run TestEchterAltbestand`
prüft sie.

**Ergebnis am 28.11.2026** mit einem Paket aus einer Excel-Mappe: jede Prüfung bestanden. Was nicht
ankam, sind Widersprüche in der bisherigen Bibliothekssoftware: Exemplare ohne Titel und doppelt verliehene.

---

## 2. Datenbank-Backup (`internal/jobs/backup.go` / `scripts/backup.sh`)

Es gibt **drei Wege**; alle drei verschlüsseln über dieselbe Ableitung
(`internal/backupkrypto`, scrypt + AES-256-GCM).

|               | Automatisch (`internal/jobs/backup.go`)                            | Manuell (`scripts/backup.sh`)              | Vor jedem Deploy (`./update.sh`)               |
| ------------- | --------------------------------------------------------- | ------------------------------------------ | ---------------------------------------------- |
| Auslöser      | Täglich 02:30 via `internal/jobs/cron.go`                          | `./scripts/backup.sh`                      | Schritt 1 von `./update.sh`                    |
| Pipeline      | `pg_dump → gzip → AES-GCM`                                | `pg_dump → gzip → AES-GCM` (in EINER Pipe) | `pg_dump → gzip`, AES-GCM in Schritt 5         |
| Verschlüsselt | **ja** (`BACKUP_ENCRYPTION_KEY`)                          | **ja**                                     | **ja, nach gesundem Deploy**                   |
| Dateirechte   | 0600                                                      | 0600                                       | 0600                                           |
| Rotation      | 14 Nächte, dazu 12 Wochenstände                           | 7 Tage (`.enc`) / 2 Tage (Klartext)        | 30 Tage (`.enc`) / 2 Tage (Klartext)           |
| Dateiname     | `backup_<Zeitstempel>.sql.gz.enc`                         | `bibliothek_backup_<Datum>.sql.gz.enc`     | `vordeploy_<Zeitstempel>.sql.gz.enc`           |
| Ablage        | Volume `bibliothek_backups` (`/app/backups` im Container) | `./backups` auf dem Host                   | `./backups` auf dem Host                       |

`./scripts/backup.sh --nur-aufraeumen` räumt nur auf, nach denselben Fristen, und legt keine
Sicherung an. So ruft es die Uhr am Server ([DEPLOYMENT.md](DEPLOYMENT.md), Abschnitt 6).

Warum die Vorab-Sicherung erst in Schritt 5 verschlüsselt wird, wie beide Skripte den Rückweg
prüfen, bevor sie Erfolg melden, und was mit einem Klartext-Rest geschieht, steht in
[resilience_and_recovery.md](resilience_and_recovery.md), Abschnitt 1b; das Zurückholen in
Abschnitt 2.

---

## 3. Deployment (`./update.sh`)

**Der Weg, der benutzt wird.** Am Testserver `git pull && ./update.sh` — `git pull` zuerst und
getrennt, weil `update.sh` sich sonst in der gerade laufenden Fassung selbst aktualisiert. Am
Schulserver (`UPDATE_STAND=release` in der `.env`) nur `./update.sh`: Es wechselt selbst auf das
neueste Release ([DEPLOYMENT.md](DEPLOYMENT.md) §2.4).

Führt aus: Backup (siehe oben) → Code (Release oder `git pull`) → Datenbank-Image holen,
`docker compose build --pull`, Log des alten Backends nach `logs/`, `up -d` →
Gesundheitsprüfung (Docker-Status **und** `/health` im Container) → alte Backups und Logs
aufräumen. Bei Fehlschlag: Abbruch mit Rollback-Anleitung, die auf das eben erzeugte
Backup zeigt und auf den Commit des laufenden Images (`GIT_COMMIT`) — nicht auf HEAD, das
nach dem vorgezogenen `git pull` schon der neue Stand ist.

Gibt es noch keine Datenbank (Ersteinrichtung), entfällt das Backup, und `update.sh` macht den
Rest; einen zweiten Weg für die Einrichtung gibt es nicht. Gibt es sie und läuft sie nicht, bricht
`update.sh` ab, bevor es etwas tut, und nennt den Befehl zum Starten: Zurück geht es nur über das
Backup.

`./update_caddy.sh` schreibt die Caddy-Konfiguration des Testservers neu
(`/root/caddy/Caddyfile`, alle Dienste des Hosts); am Schulserver wird der Abschnitt der
Bibliothek daraus übernommen ([DEPLOYMENT.md](DEPLOYMENT.md), Abschnitt 3). Die neue Fassung prüft es mit `caddy validate`
im Container, bevor sie die laufende ersetzt, und lädt sie per `caddy reload`, ohne Caddy neu zu
starten. Der Abschnitt der Bibliothek trägt die Sperre für Anfragen von außen, die erst mit
`SCHULNETZ` greift ([DEPLOYMENT.md](DEPLOYMENT.md), Abschnitt 3).

### `scripts/stack-neu.sh` — dasselbe lokal, mit Beweis

```bash
./scripts/stack-neu.sh
```

Baut den Entwicklungs-Stack (`docker-compose.local.yml`) neu und **belegt**, dass der
Container danach den aktuellen Stand ausliefert. `docker compose up -d --build` bricht
bei einem fehlgeschlagenen Build zwar ab, lässt aber den **alten** Container
weiterlaufen — wer nur die letzte Ausgabezeile liest, sieht „Container Started" und
misst anschließend eine Fassung, die es im Repo nicht mehr gibt.

Der Beweis läuft über den Bundle-Hash: Vite hängt an jeden Bundle-Namen einen Hash über
den Inhalt. Stimmt der Name des ausgelieferten Bundles mit dem des lokalen Builds
überein, liefert der Container exakt diesen Stand. Zeitstempel und Image-IDs
beantworten die Frage **nicht** — sie ändern sich auch ohne Inhaltsänderung und bleiben
gleich, wenn ein Cache-Layer den alten Stand konserviert.

Das Skript bricht mit Exit 2 ab, solange `frontend/.e2e-hauptlieferant`
liegt — der Merkzettel einer laufenden E2E-Suite (`e2e/global-setup.js`). Ein Neubau
mittendrin zieht dem Lauf den Container unter den Füßen weg; die eine Hälfte der Specs
misst den alten, die andere den neuen Stand. Meist ist es eine **zweite Sitzung**, nicht
die eigene. Ist sicher kein Playwright mehr aktiv: Datei löschen oder `STACK_NEU_TROTZDEM=1`.

Das Skript legt denselben `GIT_COMMIT` ins Image wie `update.sh` auf dem Server, sodass
auch lokal jederzeit gilt:

```bash
docker exec bibliothek-backend-local printenv GIT_COMMIT
```

---

## 4. Paket-Utilities (`internal/pkg/`)

### `internal/pkg/csvutil`

CSV-Formel-Injection-Schutz (OWASP CWE-1236):

```go
import "bibliothek/pkg/csvutil"

safeRow := csvutil.EntschaerfeZeile([]string{titel, autor, ...})
```

Setzt Apostroph-Präfix bei Zellen die mit `= + - @ \t \r \n` beginnen.

### `internal/pkg/imageutil`

Decompression-Bomb-Guard:

```go
import "bibliothek/pkg/imageutil"

if err := imageutil.PruefeBildgroesse(daten); err != nil {
    // Bild zu groß oder ungültig
}
```

Liest nur den Bild-Header (`image.DecodeConfig`) — ohne volle RAM-Allokation. Limit: 50 Megapixel.

---

## 5. Übrige Skripte in `scripts/` (Kurzübersicht)

Die folgenden Skripte stehen hier kurz; der ausführliche Kommentar steht jeweils im
Dateikopf. Die Generalprobe (`scripts/generalprobe/`)
steht in Abschnitt 1b.

### Qualitäts-Gates (lokal, es gibt dafür keinen CI-Job)

| Skript                | Zweck                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| --------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `api_inventar.sh`     | Erzeugt `docs/api_inventar.md`: alle registrierten Go-Routen, alle `/api/`-Aufrufer im Frontend und den Abgleich in beide Richtungen (tote Handler / Geister-Aufrufe).                                                                                                                                                                                                                                                                                                                    |
| `deadcode_gate.sh`    | Gate gegen unerreichbaren Go-Code (`x/tools/cmd/deadcode`), Erreichbarkeit ab allen `main`-Paketen; nur von Tests erreichter Code zählt mit, begründete Ausnahmen stehen in `deadcode_baseline.txt`. Tote **Interface**-Methoden sieht das Werkzeug nicht — dafür läuft `tote_tueren_test.go` in jedem `go test`.                                                                                                                                                                         |
| `govulncheck-gate.sh` | Bekannte Schwachstellen in Go-Abhängigkeiten, aufrufbezogen — mit einer Ausnahmeliste, die sich nicht totstellen kann (`security/vuln-ausnahmen.json`; läuft im pre-push). Eine Ausnahme braucht Nachweis als Test im Repo und eine Wiedervorlage; das Gate wird von allein rot, wenn eine Schwachstelle NICHT in der Liste steht, wenn eine Wiedervorlage abgelaufen ist oder wenn ein Eintrag gar nicht mehr gemeldet wird (dann gibt es einen Fix und die Ausnahme gehört gelöscht).                                                                              |
| `gosec-gate.sh`       | Statische Sicherheitsanalyse des Go-Quelltexts mit gosec: trägt die feste Fassung, den Aufruf und die sechs ausgenommenen Regeln samt Grund; `go run` baut das Werkzeug selbst. Der Sicherheits-Prüflauf und der pre-push-Hook rufen dasselbe Skript. Ein Lauf, der keine geprüfte Datei nennt, gilt als Fehler.                                                                                                                                                                                                                                                     |
| `npm-audit-gate.sh`   | npm audit über die Abhängigkeiten der Oberfläche mit der Regel der Sicherheitsprüfung: rot bei HIGH und CRITICAL im ausgelieferten Programm (`--audit-level=high --omit=dev`), ein unerreichbarer Audit-Endpunkt ist Exit 2 statt rot. Der Sicherheits-Prüflauf (dort drei Anläufe) und der pre-push-Hook rufen dasselbe Skript.                                                                                                                                                                                                                                       |
| `tag-gate.sh`         | Das Tag-Gate: prüft für einen Commit, ob ALLE Pflicht-Prüfläufe grün sind — die Jobs aus `ci.yml` und die vier Security-Jobs. Eine Liste für Release (`release.yml`) und versioniertes Image (`docker-publish.yml`); jeder Lauf eines Namens zählt, ein fehlender Name ist ein Fehler. Am echten Commit nachstellbar: `GITHUB_REPOSITORY=uuuxy/bibliothek GITHUB_SHA="$(git rev-parse origin/main)" ./scripts/tag-gate.sh`. Die Liste hält `docs/umgebung_paritaet_test.go` gegen beide Workflows.                                                                  |
| `latest-setzen.sh`    | Hängt die beweglichen Namen des fertigen Pakets um: `latest` auf die höchste Version, `1.2` auf die höchste ihrer Reihe, nur vorwärts und ohne neu zu bauen. Letzter Schritt des Tag-Laufs in `docker-publish.yml`, der einzige Weg zu `latest` ([DEPLOYMENT.md](DEPLOYMENT.md), Abschnitt 8). An einer eigenen Registry nachstellbar: `PAKET=localhost:5000/probe ./scripts/latest-setzen.sh v1.2.3`. Reihenfolge im Workflow und Verhalten hält `docs/latest_setzen_test.go`. |
| `sonar_scan.sh`       | SonarQube-Analyse **inklusive beider** Coverage-Berichte (Go + Frontend-lcov; Schritt 2 erzeugt `npm run test:coverage` und bricht bei roten Frontend-Tests ab). Ein bloßer `sonar-scanner`-Aufruf lädt keine Coverage hoch — fehlende Coverage zählt dort als 0 %. Braucht `SONAR_TOKEN` in der Umgebung (nie als `-Dsonar.token=`, das stünde in `ps`). **Vorher `TEST_DATABASE_URL` setzen** — siehe unten, sonst misst der Lauf rund die Hälfte.                     |
| `kamera_probe.sh`     | Von Hand: hält der Theke über eine Videodatei einen echten Strichcode vor die Kamera, einmal mit dem Erkenner des Browsers und einmal ohne ihn (der Rückfall über ZXing, der Weg von Safari). Braucht den lokalen Stack, `ffmpeg` und ImageMagick. |
| `install-hooks.sh`    | Stellt `core.hooksPath` auf `scripts/git-hooks/`: commit-msg, pre-commit, pre-push.                                                                                                                                                                                                                                                                                                                                                                                                                  |
| `backup_krypto.sh`    | Kein eigenständiges Skript, sondern der gemeinsame Verschlüsselungs-Helfer von `backup.sh` und `update.sh` (`source`). Prüft, ob verschlüsselt werden kann, reicht Daten durch `cmd/encrypt-backup` im Backend-Container und beweist am fertigen `.enc` den Rückweg über `restore-backup`, **bevor** ein Klartext-Dump gelöscht wird.                                                                                                                                                     |
| `../security-scan.sh` | Sammel-Scan im **Repo-Root**: `gosec` (SAST), `trivy fs` (Abhängigkeiten/Konfiguration), OWASP-ZAP-API-Scan des lokalen Stacks (Port 8084) über alle registrierten Routen: Die Eingabe für ZAP baut das Skript aus `scripts/api_inventar.sh --routen`. Der ZAP-Teil braucht den laufenden Stack und Docker; mit `ADMIN_TOKEN` (Wert des Cookies `session_token` nach der Anmeldung am lokalen Stack) geht das Token als Cookie `session_token` mit, ohne läuft er unangemeldet — er ist kein stiller Durchläufer, sondern eine bewusste Sitzung. |

#### Warum die Coverage niedriger aussieht, als sie ist

Gemessen am 04.10.2026 an derselben Codebasis, nur der Go-Teil (Anweisungen):

| Lauf                                                   | Abdeckung  |
| ------------------------------------------------------ | ---------- |
| alle Pakete, ohne Datenbank                            | **42,8 %** |
| alle Pakete, mit `TEST_DATABASE_URL`                   | **84,9 %** |
| `internal/repository/` allein mit den Tests des eigenen Pakets  | **57,4 %** |
| `internal/repository/` mit den Tests aller Pakete (`-coverpkg`) | **85,1 %** |

Drei Messfehler, kein Codefehler:

1. **Die Dateien `*_pg_test.go` überspringen sich ohne Datenbank** — still, mit „ok" in
   der Ausgabe. Ihr Produktivcode zählt dann als ungedeckt; die Abdeckung fällt auf die Hälfte.
2. **`frontend/node_modules/flatted/golang/pkg/flatted/flatted.go`** ist eine fremde
   Go-Datei in einem JS-Paket. `go list ./...` führt sie als Projektpaket — Go kennt
   `node_modules` nicht als Sonderfall. 115 ungedeckte Zeilen im Profil.
   `sonar_scan.sh` filtert sie über `go list | grep -v node_modules`.
3. **Ohne `-coverpkg` rechnet Go einem Paket nur die Tests an, die in ihm selbst liegen.** Die
   Tests der Türen liegen in `internal/api/` und den Ordnern der Themen darunter und führen den Code
   in `internal/repository/` über den Router aus;
   eine neue Abfrage zählte so als ungetestet, obwohl ihr Test sie ausführt. `sonar_scan.sh`
   misst mit `-coverpkg` über alle Pakete. Im Profil steht ein Block
   dann je Testprogramm einmal; gedeckt ist er, sobald ein Eintrag ihn zählt.

**100 % sind kein Ziel und wären kein gutes.** Der Rest verteilt sich so: `cmd/*`
(sechs CLI-Werkzeuge, 0 %) und `internal/smtptest` (Testserver, wird von Tests benutzt
statt getestet) sind strukturell ungedeckt und sollen es bleiben. Das Quality Gate misst
deshalb **neuen** Code gegen 80 % — die richtige Frage ist nicht „wie hoch ist die Zahl",
sondern „ist das, was ich gerade geändert habe, abgesichert".

Echte Zahlen erzeugen:

```bash
docker run -d --name biblio-test-pg -e POSTGRES_PASSWORD=test \
  -e POSTGRES_DB=bibliothek_test -p 55432:5432 postgres:18-alpine
export TEST_DATABASE_URL="postgres://postgres:test@localhost:55432/bibliothek_test?sslmode=disable"
SONAR_TOKEN=sqp_… ./scripts/sonar_scan.sh
docker rm -f -v biblio-test-pg
```

Der DB-Name **muss** „test" enthalten (Sicherheits-Notbremse in `internal/pgtest/pgtest.go`
vor dem `DROP SCHEMA`).

Der Projektschlüssel steht in `sonar-project.properties`, der Token gehört zu diesem Projekt.
Für einen weiteren Lauf kein neues Projekt anlegen: Das Quality Gate vergleicht mit dem Stand
desselben Projekts, und ein neues meldet OK, ohne etwas geprüft zu haben.

### Datenbank-Helfer

| Skript                            | Zweck                                                                                                                                                                                                                                                                                                                                                                 | Vorsicht                                                                                                                                                                                                                                                                                      |
| --------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `seed_demo.sql`                   | Realistischer Demo-Datensatz für Pilot und Schulung.                                                                                                                                                                                                                                                                                                                  | Nur auf Test-/Demo-Datenbanken.                                                                                                                                                                                                                                                               |
| `entferne_demo_daten.sql`         | Entfernt den Datensatz aus `seed_demo.sql` von einem benutzten System: Schüler `DEMO-S-*`, Exemplare `DEMO-B-*` samt Ausleihen, Schäden, Bescheiden, Inventur-Verlusten und Protokollzeilen. Die Vorschau listet jede Verflechtung mit echten Daten einzeln (echtes Exemplar an Demo-Schüler verliehen, echter Schüler mit Demo-Exemplar in der Historie, Abholfach). | **Löscht Daten.** Vorher Backup. Ohne Schalter nur Vorschau (endet mit `ROLLBACK`); zum Löschen `-v ausfuehren=ja` (endet mit `COMMIT`). Den Block am Anfang von `seed_demo.sql` dafür nicht nehmen: Er bricht an Schäden ab und lässt Bescheide und Verluste ohne Bezug stehen.              |
| `bestand_leeren.sql`              | Nimmt einem benutzten Programm Bücher, Leser, Fotos und Ausleihen und lässt Konten samt Ausweis, Rechte, Einstellungen, Mail, Lieferanten, Bestellungen, Geräte, Klassen und LMF-Pläne stehen; danach läuft die Übernahme aus der bisherigen Bibliothekssoftware. Es hält an, wenn Schadensfälle oder Bescheide da sind oder eine Tabelle, die es nicht kennt. Test: `internal/altsoftware/bestand_leeren_pg_test.go`.| **Löscht Daten.** Vorher Sicherung; ohne `-v ausfuehren=ja` nur Vorschau.                                                                                                                                                                                                                     |
| `signatur_report.sql`             | Report zur Signatur-Harmonisierung nach Import aus der bisherigen Bibliothekssoftware (Migration 038).                                                                                                                                                                                                                                                                                               | Nur lesend.                                                                                                                                                                                                                                                                                   |
| `e2e_altlasten.sql`               | Entfernt den Bestands-Bodensatz der E2E-Suite (Titel, die mit `E2E ` oder `E2E-` beginnen, deren Exemplare und Ausleihen). Ohne Schalter nur Vorschau; zum Löschen `-v ausfuehren=ja`.                                                                                                                                                                                                   | **Löscht Daten.** Vorher Backup. Ohne Schalter nur Vorschau; zum Löschen `-v ausfuehren=ja` an den psql-Aufruf hängen. Die letzte Ausgabezeile sagt, was passiert ist.                                                                                                                        |

**Die Übersicht der Schüler vorführen:** Im Katalog sehen Schüler nach der Anmeldung ihre Bücher
mit dem Tag der Rückgabe und reservieren ([FACHKONZEPT.md](FACHKONZEPT.md) §16.4). Zum Zeigen genügt
`SCHUELERANSICHT=true` ([DEPLOYMENT.md](DEPLOYMENT.md)): Der Demo-Zugang unter der Anmeldung dort
(demo, Passwort demo) öffnet die Seite eines erfundenen Kindes. Cover haben dessen Bücher, soweit der Katalog
sie findet. Für die echte Anmeldung braucht die Instanz einen Verzeichnisdienst (`LDAP_*`) mit einem Eintrag, der heißt wie
ein Schüler der Leserdatei (`givenName`, `sn`, dazu die Klasse in `streetAddress`), und den Schalter
„Schülerkonto im Katalog“.

**Warum der Bestand von Hand aufgeräumt wird, Lieferanten aber automatisch:** Der globale
Teardown der E2E-Suite (`frontend/e2e/global-teardown.js`) räumt nach jedem Lauf
Lieferanten, Testbestellungen und Klassensatz-Reservierungen ab — dort kann ein zu weites
Muster wenig anrichten. Bestand und Ausleihen sind eine andere Klasse:
`ausleihen.exemplar_id` und `schadensfaelle.exemplar_id` stehen auf **RESTRICT**, ein
Löschen bräuchte also eine Kette über vier Tabellen, darunter die Ausleihhistorie. Eine
solche Kette automatisch nach jedem Lauf feuern zu lassen, ist das Aufgeräumtsein nicht
wert — ein Fehler im Zuschnitt löscht dort echte Daten. Gemessen am 12.08.2026: Ein
vollständiger Lauf hinterlässt rund 42 Titel, 75 Exemplare und 22 Ausleihen.

Benutzerkonten der Suite räumt die erzeugende Spec selbst weg
(`admin-mail-config.spec.js`, `afterAll`) — dort ist das Muster eindeutig und die
Fremdschlüssel stehen auf `SET NULL`.

### Einmal-Werkzeuge (`//go:build ignore`, per `go run` gestartet)

| Skript             | Zweck                                                                      |
| ------------------ | -------------------------------------------------------------------------- |
| `import_isbns.go`  | Nachträglicher ISBN-Import in bestehende Titel.                            |
| `monitor_stats.sh` | Protokolliert `docker stats` alle 15 Minuten über ~6 Stunden.              |

### Bilder der Hilfe (`scripts/hilfe/`)

Die Bilder der Hilfe (`frontend/src/lib/components/hilfe/bilder/`) und ihre Stellen (`felder.json`,
`strecken.json`) entstehen an einer Wegwerf-Instanz mit erfundener Welt. Ändert sich eine Seite, wird
ihr Bild hiermit neu aufgenommen. Bilder und Messungen liegen in `HILFE_ABLAGE` (Vorgabe
`/tmp/hilfe-aufnahme`), nie im Repository.

```bash
npm --prefix frontend run build
python3 scripts/hilfe/mailsenke.py 2526 /tmp/hilfe-mail.log &  # nimmt jede Mail an und verwirft sie
bash scripts/hilfe/frisch.sh alles                               # Port 8101, Container hilfe-lauf
export E2E_BASE_URL=http://localhost:8101 E2E_DB_CONTAINER=hilfe-lauf
node scripts/hilfe/aufnahme/a4.mjs mahnliste                     # ein Name; ohne Namen alle Aufnahmen des Skripts
python3 scripts/hilfe/aufnahme/bogen.py /tmp/hilfe-aufnahme mahnliste /tmp/bogen.png
python3 scripts/hilfe/uebernimm.py /tmp/hilfe-aufnahme frontend/src/lib/components/hilfe
(cd frontend && npx prettier --write 'src/lib/components/hilfe/*.json')
```

- `aufnahme/a1.mjs` bis `a5.mjs`: alle Kapitel außer der Theke. `k.mjs` nimmt Karten (Bild mit
  nummerierten Stellen) und Strecken (zum Durchklicken) auf und sucht jede Stelle am laufenden
  Programm; was fehlt, nennt die Ausgabe. Einen Sortierkopf nennt das Blatt „Nach … sortieren“; die
  Karte findet ihn auch, wenn die Liste schon nach ihm ordnet. `alles.sh` fährt alle Aufnahmen an
  frischer Instanz. Eine Aufnahme allein zeigt nicht immer dieselben Daten: Papierkorb,
  Schadensersatz, Zugangsbuch, die Ausleihen der Akte, `bildschirm`, `renner`, `abschliessen` und
  `titelloeschen` zeigen, was frühere Aufnahmen anlegen.
  Dann `alles.sh` fahren und nur die geänderten Karten übernehmen, mit ihren Namen als drittem
  Argument von `uebernimm.py` (`papierkorb,zugangsbuch`); für `abschliessen` genügen davor
  `a1.mjs reservieren` und `a1.mjs problem`. `abhaken` und `bestellen` sind dagegen
  einzeln an frischer Instanz aufgenommen, in der vollen Reihe steht dort eine Meldung mehr. Was gleich geblieben ist, kommt mit
  derselben Fassung von Pillow Byte für Byte gleich heraus; `git status` nennt danach genau die
  geänderten Bilder. Eine neue Aufnahme überschreibt die Karte in `felder.json` ganz. Was dort von Hand stand (welche
  Stelle markiert ist, auf welcher Seite die Zahl steht), gehört deshalb ins Aufnahmeskript: `ueber`
  und `ecken` von `karte()`. An bloßem Text (Reiter, Überschrift) steht die Zahl mit
  `ecken: 'daneben'` rechts neben dem Wort, auf der Ecke verdeckte sie den letzten Buchstaben; eine
  Überschrift über die ganze Breite setzt das Skript vorher auf die Breite ihres Worts (`a5.mjs`,
  „schuelerkonto“).
- Die Instanz liefert eine Kopie von `frontend/dist` aus. Nach einem neuen Build vor der nächsten
  Aufnahme wieder `frisch.sh`: Liegt die neue Kopie unter dem laufenden Programm, steht auf jeder
  Seite „Eine neue Fassung des Programms ist eingespielt“, auch im Bild.
- `theke/b1.mjs` bis `b7.mjs`: die Theke. Jede Aufnahme bucht wirklich und prüft an der Datenbank;
  vorher `frisch.sh` ohne „alles“. `theke/t.mjs` nimmt den Weg zu „Titel bearbeiten“ auf (die Maske
  selbst `a2.mjs titelmaske`), `theke/uebernimm.py` übernimmt die Theke.
- `cover.py`: erfundene Buchbilder. Ohne sie holte die Instanz Cover aus dem Netz, und solche Bilder
  gehören nicht ins Repository. Ändert sich ein Buchbild, werden alle Bilder neu aufgenommen, die es
  zeigen, auch mit kleinem Deckel in einer Liste oder an der Theke. `welt.sql`, `welt2.sql` und
  `aufnahme/welt3.mjs`: erfundene Leser, Bücher und Einstellungen.
- Vor dem Lauf darf kein anderer Browser-Test laufen. Die Maus steht oben rechts, links klappte das
  Menü auf. Deutsche Monatsnamen zeigt nur der volle Chromium (`AUFNAHME_KANAL=chromium`).
  `uebernimm.py` verkleinert breite Bilder auf 1792 px, das Blatt ist 896 px breit. Vor dem Übernehmen
  den Bogen ansehen.
- Beide `uebernimm.py` schreiben die JSON-Dateien mit einem Wert je Zeile; Prettier fasst kurze Listen
  zusammen. Ohne den Prettier-Schritt danach weist der Pre-Commit-Hook die Dateien ab.
- Ohne Verzeichnisdienst ist der Schalter „Schülerkonto im Katalog“ gesperrt. Für die Karte `eausleihe`
  bekommt die Instanz deshalb einen, den niemand fragt: `INSTANZ_ENV="LDAP_URL=ldaps://127.0.0.1:636
  LDAP_BIND_DN=CN=Dienst LDAP_BIND_PASSWORT=geheim LDAP_BASIS_DN=DC=schule LDAP_FILTER=(uid=%s)"` vor
  `frisch.sh`. Das Kapitel „Schülerkonto“ braucht keinen: Was die Anmeldung und die Türen dahinter
  antworten, gibt `a5.mjs` vor.
  Nur für diese eine Karte: Mit Verzeichnisdienst heißt das Feld der Anmeldung „E-Mail oder
  Benutzername“, und `anmelden` und `sperre` finden ihre Stelle nicht.
- Steht ein Fenster im Bild, nimmt `k.mjs` die ganze Seite auf und schneidet danach zu. Ein Ausschnitt
  schon bei der Aufnahme spiegelt am Rand die Unschärfe hinter dem Fenster, und Buchstaben stehen doppelt.
- Belegt ein anderes Programm den Datenbank-Port 55483, stellt `INSTANZ_DBPORT` ihn um
  (`INSTANZ_DBPORT=55485 bash scripts/hilfe/frisch.sh alles`); sonst scheitert der Container mit
  Exit 125.

## `pruefe_secrets.sh` — Konfigurationsprüfung vor dem Deploy

```bash
./scripts/pruefe_secrets.sh                 # nutzt ./.env
./scripts/pruefe_secrets.sh /root/bibliothek/.env
```

Liest eine `.env` und meldet die Fehlkonfigurationen, die **still** bleiben: bekannte
Default-Secrets aus dem Repository (auch die Beispielwerte aus `.env.example`), fehlender
`BACKUP_ENCRYPTION_KEY` (der nächtliche Job überspringt sich dann kommentarlos),
`IMAP_HOST=mock` (akzeptiert jedes Passwort), `APP_ENV` auf `local`, `development` oder
`test` (lässt Beispielwerte und `mock` gelten) und ausdrückliches
`ENFORCE_PROD_SECRETS=false`. Was das Skript meldet, hält `docs/pruefe_secrets_test.go` fest;
am Server läuft es nur von Hand.

Das Skript **ändert nichts**. Exit-Code 0 = sauber, 1 = kritischer Befund.

Bei einem Treffer auf `APP_ENCRYPTION_KEY` den Schlüssel **nicht einfach ersetzen** —
Schülerfotos und das SMTP-Passwort wären verloren. Der Weg mit Umschlüsselung steht in
[SECURITY.md](SECURITY.md#app_encryption_key-wechseln).
