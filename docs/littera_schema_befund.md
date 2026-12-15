# Littera-Altbestand: Schema-Befund

> Erhoben am 04.08.2026 aus einer Access-Sicherung mit `mdbtools`, ergänzt am Datenmodell einer
> Excel-Mappe aus SQL Server. Zählungen aus dem Bestand einer Schule stehen hier nicht.

## Die Quellen

| Datei | Inhalt |
|---|---|
| `littera_sav.mdb` | MS Access, 191 Tabellen: die Sicherung mit den Daten; wegen der Personendaten gelöscht |
| `littera.mdb`, `littera_bak.mdb` | MS Access, nur das Schema; die Kerntabellen sind leer |
| `ressourcen.mdb` | Ressourcen und Stammwerte |
| Excel-Mappe mit Datenmodell | die Tabellen einer Installation mit SQL Server ([SCRIPTS.md](SCRIPTS.md), Abschnitt 1a) |
| `LUSD-XML.xml` | **PGP-verschlüsselt**, kein XML — so nicht importierbar |

**Das Programm** ist LITTERA Windows (5.4), das Programm des Herstellers für Bibliotheken; darauf
bezieht sich auch das Handbuch. Eigens für Lernmittel gebaut ist es nicht. Schulen führen die
Lernmittel darin als Behelf mit: über die Signatur „LMF …" und über Verrechnungsgruppen (`LMF`,
`LMF-Oberstufe`). Das Handbuch nennt dazu einen Schalter „Lernmittelfreiheit verwenden", der eine
Verrechnungsgruppe mit dem Namen LMF anlegt. Das Lernmittel-Programm des Herstellers (LITTERA LM)
ist ein anderes; das Handbuch nennt es nur dort, wo beide Programme Leserdaten und Ausweise teilen.
Was es über Verleih, Gebühren und Löschen sagt, gilt für die Bibliothek.

### Datenstand — wichtig

Ein Import der Personen und Ausleihen aus einer alten Sicherung legt Schüler an, die die Schule
längst verlassen haben, und meldet Bücher als verliehen, die im Regal stehen. Deshalb sind
`-personen` und `-ausleihen` in `cmd/littera-altbestand` standardmäßig **aus** — der Bestand allein
ist unbedenklich.
Für einen aktuellen Export aus einer noch laufenden Littera-Installation sind beide
Schalter richtig; der Schreibpfad ist dafür gebaut und geprüft.

## Feldzuordnung (Kerntabellen)

### `Titel` → `buecher_titel`
`Buchungsnummer` (Schlüssel) · `Haupttitel` → `titel` · `Untertitel` → `untertitel` ·
`ISBN` → `isbn` · `Erscheinungsjahr` (Text!) · `Auflage` → `auflage` ·
`Medienart` (Long → Nachschlagetabelle) ·
`Verlag` (Long → Nachschlagetabelle, **kein Freitext**) · ohne eigenes Feld, deshalb bei den Angaben zur
Herkunft (`erweiterte_eigenschaften`, `littera_…`): `Annotation`, `Bemerkung`, `Fussnote`, `Ort`, `Umfang`,
`Reihe`, `Sprache`, `Beigaben`, `Rueckgabehinweis` · jede weitere Spalte in den Altdaten

**Systematik** (`Systematik_OG`, `Systematik_UG`, `Systematik_Zuordnung`): die Gruppen mit Kürzel und
Namen. Das Kürzel einer Untergruppe ist der erste Teil der Signatur (`Sig1`); an Obergruppen hängt kein
Buch. Die Übernahme schreibt Kürzel und Namen der Untergruppen als Namen der Signaturen
(`signatur_namen`, `internal/littera/schreiber_signaturen.go`). Wo sie vorher lief, trägt Migration 190
sie aus den Altdaten nach; beide kommen auf dasselbe (`schreiber_signaturen_pg_test.go`). Als Fächer
taugen die Gruppen nicht: Die Fächer des Programms sind die Auswahl im Buchformular.

**Auflage** (Text 50): Litteras Feld, wie es dasteht; keine Angabe ist länger als 50 Zeichen. Eine
Bücherei kann darin dreierlei führen: die Auflagenbezeichnung („2. Aufl.", „Sonderausg."), bei
Zeitschriften die Heftnummer („34 / 2010") und eine eigene Nummer. Die Übernahme ändert den Wortlaut
nicht. Sie nimmt Leerraum am Rand weg, macht aus Leerraum in Folge ein Leerzeichen und kürzt auf die
Spaltenbreite von 50 Zeichen, mit Vermerk im Protokoll.

Titel, Untertitel und Verfasser kommen ohne Litteras Nichtsortierzeichen: Aus „¬Die¬ schwarze
Katze" wird „Die schwarze Katze" (`littera.ohneNichtsortierzeichen`). Das Zeichen steht an Titeln
und an wenigen Verfassern, in den übrigen Tabellen der Übernahme nicht. Litteras Sortiertitel
(`HaupttitelSort`) steht nur in den Altdaten: Die Titelliste ordnet nach dem Titel, wie er dasteht.

Leerraum in Folge liest die Übernahme mit, wie er in Littera steht; die Datenbank speichert
Titel, Untertitel, Autor und Verlag mit einem Leerzeichen zwischen den Wörtern
(`titeltext_normalform`, Migration 160, an jeder Tür). Es kommen zwei bis vier Leerzeichen in Folge
vor („La  Peste") und ein geschütztes Leerzeichen hinter „/" oder „:".

### `Exemplar` → `buecher_exemplare`
`Buchungsnummer` (Schlüssel) · `Titel` (FK) · `Barcode` → `barcode_id` ·
`Zugangsdatum` → `erworben_am` · `Preis` · `Status` (Long) · `Sig1` + `Sig2` (siehe unten) ·
`Eigentumsvermerk` und `Erwerbungsart` → `eigentum` (siehe unten) · `Rückgabehinweis`, `AusleihText`
und `Bemerkung` → `zustand_notiz` (siehe unten)

**Status** (Long, benannt in der Tabelle `Stati`): Die zehn Nummern sind fest, alte und neue Stände
führen dieselben: 1 Verfügbar, 2 Verliehen, 3 Bestellt, 4
Präsenzbestand, 5 Reparatur, 6 in Bearbeitung, 7 noch nicht erschienen, 8 nicht auffindbar, 9
bedingter Präsenzbestand, 10 Bedarf erfasst. Einzelne Exemplare tragen 0, das in der Liste fehlt.
Was im Programm daraus wird, steht in [SCRIPTS.md](SCRIPTS.md), Abschnitt 1.

**Eigentumsvermerk** (Text 50, Wertehilfe): Littera führt hier, wem das Exemplar gehört. Übernommen
wird nur ein bekannter Vermerk (`internal/littera/eigentum.go`, entschieden am 29.09.2026): „Land
Hessen" setzt `eigentum = 'land'`, der Förderverein `'spende'` (Topf Spende, Migration 182),
Bibliothek und Dauerleihgabe kommen nur als Wortlaut mit. Was nur eine Schule führt, ihren
Schulträger und ihren Namen, nennt der Aufruf (`littera-paket -vermerk`, [SCRIPTS.md](SCRIPTS.md), Abschnitt 1).
Ohne Topf gilt die Faustregel. Einen Eigentümer außerhalb der drei Töpfe kennt das Programm nicht:
Bücher Dritter behalten den Wortlaut, den die Buchakte zeigt, und einzelne Titel lassen sich dort
zuordnen (_Eigentum ändern_). Der Wortlaut steht in `erweiterte_eigenschaften` unter
`littera_eigentumsvermerk`. Ein unbekannter Wert kommt nicht mit und steht im Protokoll mit
Exemplarnummer, ohne Wortlaut: Er kann ein Personenname sein. Am meisten bewirkt der erste Wert:
„Land Hessen" steht auch an Exemplaren ohne LMF-Signatur; die Faustregel ordnete sie dem Schulträger
zu (`repository.ExemplarTopfSQL`), die Übernahme dem Land, nach dem Leitfaden „Lernmittelfreiheit
in Hessen", Ziffern 2.1 und 9.4.2.

**Erwerbungsart** (Long, benannt in der Tabelle `sonderwerte`): wie das Exemplar in den Bestand kam.
Die niedrigen Nummern bringt Littera mit (6 Kauf, 9 Zur Ansicht), weitere legt jede Schule selbst an,
auch die der Spende. Welche eine Spende ist, nennt deshalb der Aufruf (`littera-paket -spende`): Ein
Exemplar dieser Art bekommt `eigentum = 'spende'`, wenn es keinen Eigentumsvermerk trägt. Ein Vermerk
geht vor, auch ein unbekannter oder einer ohne Topf: Er nennt den Eigentümer, die Erwerbungsart nur,
wie das Buch ins Haus kam. An manchem Exemplar steht „Land Hessen" neben der Spende.

**Hinweise** (`Rückgabehinweis`, `AusleihText`, `Bemerkung`, Text): Die beiden ersten zeigt Littera an
der Theke („1 CD", „Lösungsheft im Buch"), sie sind meist gleich. Die Bemerkung kann alles enthalten,
auch wer das Exemplar hat oder gespendet hat. Sie kommen in die Notiz des Exemplars
(`internal/littera/hinweis.go`), jeder Text einmal und hinter dem Grund einer Sperre; der
Wortlaut steht auch in `erweiterte_eigenschaften` unter `littera_hinweis`, denn die Notiz leert das
Programm, wenn ein gesperrtes oder verlorenes Exemplar zurückkehrt. Die Theke zeigt sie nicht.

### `Leser` → `leser` — hier ist Vorsicht nötig

`Lesernummer` · `Vorname` · `Nachname` · `Geburtsdatum` · `Anmeldedatum` · Adressfelder
(**DSGVO: nur übernehmen, was gebraucht wird**)

**Das Foto** nennt `Leser.Fotodateiname`: eine JPEG-Datei mit einer Kennung als Namen, in einem
Ordner neben der Datenbank. Das Paket bringt sie mit ([SCRIPTS.md](SCRIPTS.md), Abschnitt 1a).

**Die Klasse steht nicht am Leser.** Sie kommt über `Leser.Lesergruppe` →
`Leser_UG.KurzBez` (`10G4`, `06G3`, `05F1` = Jahrgang + Zweig + Zug); `Leser_UG.Obergruppe`
→ `Leser_OG.Obergruppe` liefert den Schulzweig (Förderstufe, Hauptschul-, Realschul-,
Gymnasialzweig).

Die naheliegende Quelle `LeserSchueler` (mit `Jahrgang`, `Abgang`, `Klassenlehrer`) ist **komplett leer** — alle Werte 0. Nicht darauf bauen.

**Die Weiche steht in den Daten, sie muss nicht geraten werden:**
`Leser_UG.Untergruppe` unterscheidet die Personengruppen. Umgesetzt in `LeserArt`:

| Untergruppe | Art | Ziel |
|---|---|---|
| `Schüler`, **`Sekundarstufe II`**, `Im Ausland` | `ArtSchueler` | `schueler` |
| `Lehrer`, `Lehrerin` | `ArtLehrkraft` | `benutzer` mit Rolle `kollegium` (bis Migration 069: `lehrer`) |
| `Referendar`, `Referendarin` | `ArtLiV` | Kollegium, Personenart `liv` |
| `Abgegangen` | `ArtAbgegangen` | `schueler` als Ehemaliger wie ein Abgang im LUSD-Abgleich (`repository.SperreAbgaenger`: gesperrt, Uhr der Karenz, Jahr der Übernahme), Klasse `ABG` |
| `Praktikant`, `Praktikantin` | `ArtPraktikum` | Kollegium, Art `praktikum`, ohne Konto; Ausleihen als Dauerleihe |
| `Sekretärin` | `ArtSekretariat` | Kollegium, Art `sekretariat`, mit Konto; Ausleihen als Dauerleihe |
| `U-plus` | `ArtUPlus` | Kollegium, Art `uplus`, mit Konto; Ausleihen als Dauerleihe |
| `Fachbereich …` | `ArtFachbereich` | Kollegium, Art `fachbereich`, ohne Konto; Ausleihen als Dauerleihe |
| alles andere (`Undefinierte Untergruppe`, `IMPORT`) | `ArtUnbekannt` | **Lauf hält an, bevor er schreibt** |

`Sekundarstufe II` ist der Fall, den man leicht übersieht: eine eigene Untergruppe,
aber die Oberstufenklassen (11T1, 12T3, 13T5) sind selbstverständlich Schüler.
`Im Ausland` kommt mit der Littera-Klasse `AUS`; die richtige Klasse trägt der LUSD-Import
nach. Aus `AUS` lässt sich kein Abgangsjahr ablesen, es gilt das Jahr, das die Anwendung für
jede Klasse ohne Jahrgang einsetzt (`repository.AbgangsjahrOhneKlasse`), mit einer Warnung im
Protokoll. `U-plus` sind Vertretungskräfte. Die Littera-Gruppe steht als Art an der Leserzeile
(Migration 153).

Jeder Schüler hat eine Klasse (für einen Schüler ist `klasse` Pflicht,
`chk_leser_schueler_pflichtfelder` an `leser`). Eine Gruppe ohne Zuordnung wird
**nicht** geraten und nicht ausgelassen: Ausgelassen fehlten ihre Ausleihen, und die Bücher
stünden als verfügbar im Regal. Der Lauf nennt Gruppe, Personen- und Ausleihzahl und hält
an, im Trockenlauf wie im echten Lauf (`OhneZuordnung`, Entscheidung vom 28.09.2026);
zugeordnet wird in Littera selbst oder in `artAusUntergruppe`.

Feldbelegung: Nachname, Vorname, Geburtsdatum und Adresse sind fast überall gefüllt, das
Anmeldedatum zum Teil, **eMail so gut wie nie**, das Abmeldedatum nie. Die Mahnung per E-Mail hat
aus dieser Quelle also praktisch keine Grundlage. Das Kürzel einer Lehrkraft steht in `Titel`, bei
einzelnen in `Titel2`; wo beide sich unterscheiden, passt `Titel` zum Namen.

**Lesernummern und Exemplarnummern** zählt Littera getrennt, beide ab 1: Jede Lesernummer ist
zugleich eine Exemplarnummer. Littera unterscheidet an der Maske, in die gescannt wird, nicht an der Zahl. Frei gewordene
Nummern kann es wieder vergeben (Einstellung „freie Nummern wieder vergeben"); eine
Lesernummer kann also früher einer anderen Person gehört haben. Hier kommt eine A-Nummer nicht
wieder (Migration 146), und Ausweis und Buch unterscheidet die Form des Scanwerts
([FACHKONZEPT.md](FACHKONZEPT.md) §1).

### `Verleih` → `ausleihen`
`Exemplar` (FK) · `Leser` (FK) · `Verleihdatum` · `Rückgabedatum` (Frist) ·
`IstRückgabedatum` (tatsächlich) · `Zurückgegeben` (Boolean) · `Mahnungen`

`Mahnungen` kommt als Mahnstufe der Ausleihe mit.

## Die Signatur — betrifft die Umstellung von Migration 060

Littera führt die Signatur **am Exemplar, nicht am Titel**, und **zweiteilig**:

* `Exemplar.Sig1` — die Regaladresse: `LMF Bio 11`, `LMF Deu 6`, `Ea`, `Ga`
* `Exemplar.Sig2` — das Kürzel des Titels darin: `Lin`, `Nat`, `Bos`, `Bär`

Zusammen ergibt das die Aufschrift vom Buchrücken: `LMF Deu 7 / Bie`.

`Sig1` ist praktisch vollständig belegt.

Zwei Folgerungen:

1. **Gleich anfangen heißt nicht zusammengehören.** `Sig1` ist das Kürzel einer Untergruppe, und
   zwei Gruppen können gleich beginnen, ohne etwas miteinander zu tun zu haben (`Eng`, `Eng 3`). Eine
   Signatur, die es gibt, meint deshalb nur sich: in der Liste, beim Öffnen und als Bereich einer
   Inventur (`repository.InventurBereich.Genau`, entschieden am 30.11.2026). Was es als Signatur nicht
   gibt (`LMF`), meint in der Inventur alle, die so beginnen; die Grenze ist das Leerzeichen
   (`repository.signaturPraefixBedingung`).

2. **Unser `buecher_titel.signatur` liegt am Titel — Littera am Exemplar.** Bei weniger als einem
   Prozent der Titel mit Signatur unterscheiden sich die Exemplar-Signaturen untereinander (den
   Platzhalter `0` verwirft `SignaturAus`). Für sie nimmt `signaturJeTitel` den häufigsten Wert und
   meldet den Titel als abweichend, statt still den ersten zu nehmen.

**Jedes Exemplar behält seine eigene Signatur:** Sie steht in `erweiterte_eigenschaften` unter
`littera_signatur`, auch wo der Titel die häufigste bekommen hat. Ein Exemplar mit einer anderen als
der häufigsten trägt sie außerdem als eigene in `buecher_exemplare.signatur` (Migration 204,
`eigeneSignatur`); dort gilt sie für Etikett, Suche, Inventur und Listen.

**Was am Titel ankommt:** beide Teile, die Aufschrift des Buchrückens („LMF Deu 7 / Bie").
Nach der Übernahme stehen an den Titeln viele verschiedene Aufschriften mit wenigen Regaladressen;
die meisten Aufschriften gehören zu genau einem Titel.

**Liste und Vorschläge nennen die Regaladresse** (entschieden am 07.10.2026) und ihren Namen. Der
Reiter „Signaturen" (Systematik & Schlagworte), die Vorschläge im Feld „Signatur" (Buchformular, Bestellkorb) und
die Auswahl der Inventur lesen `GET /api/signaturen`; die Liste fasst nach dem Teil vor dem ersten
„ / " zusammen (`repository.sqlSignaturRegaladresse`, der Trenner ist
`repository.SignaturTrenner`, mit dem `SignaturAus` die Aufschrift zusammensetzt). Am Titel
bleibt die ganze Aufschrift, die Bücher der Signatur zeigen sie. Littera baut die zweite Zeile in der
Vorgabe aus den „3 Anfangsbuchstaben des Verfassers" (Handbuch, „Generierung der Signatur"), und
`Sig2` trägt fast immer genau drei Zeichen. `Sig1` enthält den Trenner nie, `Sig2` manchmal („PoWi /
Ich"): Geteilt wird deshalb am ersten. Ein Schrägstrich ohne Leerzeichen in `Sig1` („Pa/KL",
„DvD/Sp") trennt nicht.

**Die Regaladresse kommt aus dem Bestand, das Kürzel aus dem Verfasser** (entschieden am
23.11.2026): Die Signatur klebt am Buch, und nach ihr steht es im Regal. Für einen neuen Titel
bietet das Feld die Regaladressen an, die an den Titeln des Bestands stehen (`GET
/api/signaturen`, im Buchformular und im Bestellkorb über `SignaturWahl.svelte`), und legt eine an, die
es noch nicht gibt; aus der Gattung der DNB wird keine gebildet. Wer eine Regaladresse wählt, bekommt wie in Littera
die ersten drei Buchstaben des Nachnamens dazu („Sk / Bie", `signaturMitKuerzel`), schon beim
Bestellen, und kann die Aufschrift danach ändern. Den Nachnamen liest das Feld nur aus der Form
„Nachname, Vorname"; sonst bleibt es bei der Regaladresse: Littera nimmt dort mal den Namen, mal den
Titel. Ein Buch ohne Autor bekommt die ersten drei Buchstaben oder Ziffern des Titels, ohne Artikel am
Anfang (die, die Littera in `HaupttitelSort` übergeht), der erste groß. Ein Fach
liest die Übernahme nur aus einer Lernmittel-Signatur (`lmf.Zerlege`), sonst aus den
Schlagworten.

## Der Standort — am Exemplar und am Titel

* `Exemplar.Sonderstandort` (Text 255, mit Wertehilfe; `Sonderstandortkurz` trägt denselben
  Wert). Handbuch: Das Exemplar steht „nicht am gewöhnlichen Platz im Regal", etwa im
  `Videoschrank` oder `Lehrerschrank`. Die Tabelle `SonderStandorte` ist leer.
* Am Titel trägt die Bibliothek den Standort als Person ein, an der Stelle des dritten
  Verfassers: in `Personen_Zuordnung` die vierte Stelle von `Flags`, im Export der Titelliste
  MAB 108a. Dort stehen die fünf Vermerke aus `bestandsmarken` und eigene wie
  `Bibliothek Klassensatz Regal 10` oder `Schulseelsorge`.
* Einzelne Einträge dieser Stelle sind keine Standorte, sondern Verfasser ohne Komma, eine Reihe
  oder ein Herausgeber. An der Stelle stehen außerdem Verfasser in Katalogform; sie bleiben
  Verfasser.
* Der Vermerk `LMF` steht auch an Titeln ohne LMF-Signatur. Die Übernahme nimmt einen Titel mit
  diesem Vermerk als Lernmittel, auch ohne LMF-Signatur.
* Beim Rundlauf einer Zeitschrift schreibt Littera Nummer und Namen des letzten Lesers in den
  Sonderstandort (Handbuch, „Exemplar bleibt beim letzten Leser des Rundlaufes").

Umsetzung: `internal/littera/standort.go`, Bedienung in [SCRIPTS.md](SCRIPTS.md), Abschnitt 1.

## Das Werkzeug: `internal/littera`

`internal/littera` liest die Tabellen aus dem Paket (CSV, geschrieben von `internal/litteraexcel`),
bildet auf die echten Spaltennamen ab und ist ohne Datenbank testbar. Der Lauf gegen die echten
Dateien hängt an `LITTERA_CSV_DIR` (wie die PG-Tests an `TEST_DATABASE_URL`).

### Spalten-Zuordnung für den vollständigen Import — alle geklärt

Die Kartennummern stehen in keiner Tabelle: Littera rechnet den verschlüsselten Leserbarcode beim
Druck. Sie kommen aus dem Etikettendruck „Barcode – Leser“ (SCRIPTS.md, Abschnitt 1).

* **Autoren — erledigt.** `Titel.Verfasserangabe` ist nur bei etwa jedem vierten Titel
  brauchbar gefüllt. Die gepflegte Quelle sind `Personen` + `Personen_Zuordnung`,
  wobei **`Funktion = 0` den Verfasser** bezeichnet (1 = Illustrator, 2 = Herausgeber …
  stehen in `Personen_Funktionen`; die 0 fehlt dort, sie ist die Vorgabe). Damit steigt
  die Abdeckung auf mehr als vier von fünf Titeln, nach Abzug der Bestandsvermerke (siehe unten).
  Mehrfachverfasser sind der Normalfall und werden in Erfassungsreihenfolge mit
  `; ` verbunden, nicht alphabetisch: Der Erstgenannte ist der Hauptverfasser.
* **Medienart — erledigt** (`leseMedienarten`, gleiche Bauart wie `Verlag`).
* **Leser — erledigt** (`leseLeser`, `leseLesergruppen`, `nurArt`): Einordnung nach
  `LeserArt`, Klasse aus `Leser_UG`.
* **Abgangsjahr — erledigt** (`repository.AbgaengerJahrAm`). `schueler.abgaenger_jahr`
  ist NOT NULL, Litteras `Abmeldedatum` aber nie gefüllt — der Wert wird aus der Klasse gerechnet,
  mit der Regel von Handanlage, LUSD-Import und Versetzung: Die Abschlussklassen sind **9H, 10R und 13**,
  die Einführungsphase (`ET1`) zählt als Jahrgang 11. Die Förderstufe rechnet
  bewusst mit dem längsten Weg (13): Solange der Schüler da ist, steht das Jahr nur im
  Profil; als Ehemaligen markieren ihn Versetzung und LUSD-Import, und beide setzen dann das
  tatsächliche Jahr — ein zu spätes kostet nichts, ein zu frühes stünde falsch in der Akte. Wer
  abgegangen ist, trägt das Jahr der Übernahme, wie ein Abgang im LUSD-Abgleich.
  Eine Klasse ohne Jahrgang („AUS") bekommt das Jahr der Handanlage (Kalenderjahr + 5,
  `repository.AbgangsjahrOhneKlasse`) und eine Warnung im Protokoll.
* **Ausleihen — erledigt** (`leseAusleihen`, `NurOffene`, `OhneExemplar`, `OhneFrist`). Littera kennt von
  einer Frist nur den Tag; sie läuft wie jede andere bis zu dessen Ende (`schulzeit.TagesEnde`).
* **Schreibpfad nach Postgres — erledigt** (`cmd/littera-altbestand`, siehe unten).

## Der Schreibpfad

Die Härtung steht in `internal/uebernahme`. Bedienung: `docs/SCRIPTS.md`. Erprobt ist er in der
Generalprobe (`scripts/generalprobe/`, frische Datenbank aus den Migrationen). Abgewertet kommen an:
doppelte ISBN, ungültige Prüfziffer, Frist vor dem Verleihdatum, Ausleihe ohne Verleihdatum (es gilt
der Tag der Rückgabe, sonst der Übernahme), Platzhalter-Mail, leerer
Haupttitel, Klasse ohne Jahrgang, Ersatz-Barcode, Ersatz-Ausweis. Ausfälle sind Doppelbelegungen und
Ausleihen auf ein Exemplar, das es nicht gibt. Jede Zeile steht mit ihrem Littera-Schlüssel im
Protokoll.

### Das Etikett ist entschlüsselt

`Exemplar.Barcode` ist keine Nummer, sondern die Zeichenkette für den Etikettendruck:
`7 *qjpöpö#-yxccv*` (erfunden). Die Ziffern liegen auf zwei Tastaturreihen (`qwertzuiop` und
`asdfghjklö` stehen beide für 1–9 und 0), dahinter Bibliotheksnummer, Länge und
Prüfzeichen. Aufgelöst in `littera.barcodeInhalt`; das Ergebnis stimmt mit der Spalte
`Exemplarnummer` überein.

Damit steht fest, dass die vorhandenen Etiketten die Exemplarnummer tragen, und der Bestand
bleibt ohne Neubeklebung scannbar. Scans in der Bibliothek zeigten, dass
der Strichcode eine EAN-13 liefert (Nummer rechts auf 8 Stellen genullt,
Bibliotheksnummer, Stellenzahl, Prüfziffer). Die Übernahme schreibt diese EAN-13 nach
`buecher_exemplare.barcode_id`: Die Spalte `Barcode` ist dieselbe EAN-13 in der Setzform
einer EAN-13-Schrift und wird als Etikett übernommen (`littera.etikettZiffern`); aus Exemplar- und Bibliotheksnummer
rechnet `littera.EtikettBarcode` sie nur, wenn sie fehlt. Steht ein Exemplar nur mit der
kurzen Nummer im System, rechnen die Theke und die Suche im Medienkatalog den Scan auf sie
zurück (`dekodiereLitteraEtikett`, für den Katalog über `service.ErkenneExemplar`).
`-barcodes neu` ist nicht nötig. Ein neues Etikett brauchen nur
Exemplare, deren Etikett schon ein anderes trägt ([SCRIPTS.md](SCRIPTS.md), Abschnitt 1).

**Lernmittel mit „LMF" im Strichcode:** Manche Lernmittel tragen im Strichcode „LMF" und eine
lange Nummer; an der Theke bestätigt: Sie buchen. In Littera steht „LMF" weder in der Spalte
`Barcode` noch in `Exemplarnummer`, nur in `Sig1`; woher diese Etiketten stammen, ist nicht belegt.
Sie haben die Form „LMF-", ISBN-13, dreistellige laufende Nummer (`LMF-9783060158423-001`);
das Programm vergibt diese Form nirgends, neue Exemplare bekommen `B-`. Die Theke und die Suche
im Medienkatalog schlagen eine solche Nummer nach, wie sie gescannt wird, und `LMF-` ist eine
Vorsilbe für Bücher wie `B-`: am Server (`internal/service/omnibox.go`) und ohne Netz
(`BUCH_VORSILBEN` in `frontend/src/lib/utils/scanEinordnen.js`);
`internal/service/vorsilben_zwilling_test.go` hält beide gleich. Sie ist kein Rest eines
Titelzusatzes „LMF-" und bleibt. Ein Exemplar mit LMF-Nummer trägt eine kurze Nummer, die
LMF-Nummer steht in `buecher_exemplare.lmf_barcode` (Migrationen 166 und 167): Theke, Nachbuchen, Medienkatalog, Inventur, Theken-Auskunft (auch nach dem
Löschen), die Suche unter „Fehlende Etiketten" und das Nummernfeld des Druck-Centers finden das
Exemplar über das alte Etikett (`repository.FindeExemplar`). Als Nummer eines Exemplars nimmt
die Datenbank keine LMF-Nummer an (Migration 168).

### Zwei Fallen im Schreibpfad

**Im Autorenfeld stehen auch Standortvermerke.** In `Personen` stehen neben Namen
auch Standortvermerke — `Buchbestand Bibliothek`, `Bibliothek`, `Klassensatz/Bibliothek`, `LMF`,
`U plus`. Littera kann sie nicht unterscheiden; die Tabelle hat außer dem Namen kein Merkmal. Ohne
Filter stünde bei den meisten Titeln ein Regalvermerk mitten in der Autorenangabe („Shaw, George Bernard; Buchbestand
Bibliothek"). `bestandsmarken` nimmt sie heraus, auch aus dem Freitext `Verfasserangabe`.

**Zweistellige Geburtsjahre landen sonst in der Zukunft.** Go legt die Jahrhundertgrenze bei
zweistelligen Jahren fest auf 69. Für Ausleihdaten stimmt das, für Geburtsdaten nicht: Eine
Lehrkraft des Jahrgangs 1968 käme als 2068 an. `geburtsdatumAus` holt jedes Datum in der Zukunft um ein Jahrhundert zurück.

### Was NICHT übernommen wird

Kennwörter und Schlüssel (`littera.GeheimeSpalten`) und wer in Littera gearbeitet hat (Zugriff, Benutzer).
Aus den Tabellen der Vorgänge fällt der Leser: Wer was ausgeliehen hat, steht an der Ausleihe. Alles
andere kommt mit, und was kein Feld hat, in die Altdaten ([SCRIPTS.md](SCRIPTS.md), Abschnitt 1).

Für die E-Mail der Schüler führt das Programm die der Eltern; wem die in Littera gehört, steht dort nicht.
Die Anschrift kommt mit: Mahnung und Rechnung brauchen sie, nicht jeder Bericht der LUSD führt sie, und Ehemalige stehen in keinem. Straße und
Hausnummer stehen in Littera in einem Feld und kommen so in die Straße. Eine Anschrift aus der LUSD
ersetzt sie; nennt sie eine andere Straße ohne eigene Hausnummer, fällt die alte Nummer mit, auch eine
von Hand abgetrennte (`repository.AendereLUSDBestand`, ebenso beim Zusammenführen).
Das Geburtsdatum kommt mit, weil `unique_schueler_name_gebdatum` nur dann greift: Ohne es
legt der spätere LUSD-Import dieselben Schüler ein zweites Mal an.

Salden und Verrechnung der Leser werden keine Forderung im Programm; sie stehen in den Altdaten. Sperren
kommen mit ([SCRIPTS.md](SCRIPTS.md), Abschnitt 1).

Lehrkräfte bekommen einen unzustellbaren Platzhalter unter `.invalid` (RFC 2606) statt
einer erfundenen Adresse unter der Schuldomäne — die ginge irgendwann an eine echte,
fremde Person. Und sie werden **aktiv** angelegt: Die Ausweis-Suche der Theke findet nur
aktive Leser, und anmelden kann sich mit der Platzhalter-Adresse niemand, weil die Anmeldung
über das Schul-Postfach läuft. `-lehrer-inaktiv` kehrt das um; die Karten gelten dann an der
Theke nicht.
