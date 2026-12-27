# LUSD-Import — Schülerdaten ohne Schüler-ID

Stand: 2026-12-27. **Das eine Dokument zum LUSD-Import:** Was die Schule exportieren muss,
wie der Import Schüler wiedererkennt, was mit Ehemaligen passiert, und wie man eine falsche
Zuordnung repariert. Der Code steht in `internal/api/leser/lusd.go` und
`internal/repository/lusd_bestand.go`; die fachliche Kurzfassung im [Fachkonzept §8](FACHKONZEPT.md),
die Bedienung in der Hilfe (Einstellungen › LUSD & Versetzung), die Abnahme in der
[Abnahme-Checkliste §1](abnahme_checkliste.md). Womit der Import geprüft ist (bis zu 10.000 Schüler,
zehn Schuljahre am Stück), steht in §9.

**Für wen welcher Abschnitt:**

| Ich bin …                                                    | Lies           |
| ------------------------------------------------------------ | -------------- |
| Sekretariat / Schulleitung — „Was muss ich exportieren?"     | §1             |
| Admin, der den Import fährt                                  | §2, §3, §5, §6 |
| Bibliothek — „Ein Kind steht mit altem Ausweis an der Theke" | §5             |
| Datenschutz — „Was wird gespeichert, wann gelöscht?"         | §4, §7         |
| Entwicklung — „Wo steht was im Code?"                        | §8             |
| Wer wissen will, womit der Import geprüft ist                | §9             |

---

## 1. Was die LUSD liefern muss

Die LUSD (Lehrer- und Schülerdatenbank) ist das **führende System** für Schülerdaten
(Entscheidung 02.09.2026): Was sie liefert, überschreibt den Bestand, leere Felder lassen
den Bestand stehen. Handkorrekturen an Adressen überleben den nächsten Import nicht.

**Weg in der LUSD:** EXTRAS → BERICHTE → Individueller Bericht (immer XLSX). Der
verschlüsselte Export aus der bisherigen Bibliothekssoftware (`Altsoftware_Export.txt`) ist für dieses System unbrauchbar.
**Eine Schüler-ID enthält kein LUSD-Bericht** (offizielle Feldliste des HMKB, geprüft
26.08.2026; „Schueler_Schluessel" ist nur `Nachname,Vorname,Geburtsdatum`).

| Spalte im Bericht                                          | Pflicht      | Wofür                                                     |
| ---------------------------------------------------------- | ------------ | --------------------------------------------------------- |
| `Schueler_Vorname`, `Schueler_Nachname`                    | ja           | Name                                                      |
| `Klassen_Klassenbezeichnung`                               | ja           | Klasse (feste Schreibweise „05F1")                        |
| `Schueler_Geburtsdatum`                                    | **dringend** | der Zuordnungsschlüssel — ohne Datum nur Stufe „nur Name" |
| `Schueler_Eintritt_AktuelleSchule`                         | empfohlen    | **zweiter Schlüssel** gegen Namensänderungen (§3)         |
| `Schueler_Straße`, `Schueler_Postleitzahl`, `Schueler_Ort` | optional     | Anschrift für Mahnbrief und Ersatzforderung               |
| `Klassen_Klassenleitung`                                   | empfohlen    | Lehrkraft der Klasse, sie bekommt die Mahnliste (§6)      |

Mehr als diese neun Spalten braucht der Bericht nicht, und mehr soll er nicht enthalten: Jede
weitere (Konfession, Förderbedarf, Fehltage) verlässt die LUSD ohne Zweck. Die Datei darf 20 MB
groß sein: Mit neun Spalten wiegt sie bei 5.000 Schülern 0,3 MB, mit 150 Spalten und mehreren
Zeilen je Schüler knapp 17 MB (§9). `Schueler_Status` liest das Programm nicht: Wer in der Datei
steht, zählt als anwesend, auch ein Abgemeldeter.

Nicht gelesen (bewusst): `Ansprechpartner_Alle_*` — mehrere Kontakte je Schüler, Adresse
und Mail der Eltern wären ein Ratespiel („letzte Zeile gewinnt" = Großeltern). Eltern-Mail bleibt leer: Es gibt bewusst keine Eltern-Mahnmail (Datenschutz A3, 22.08.2026); wer
sie einführt, klärt vorher den Kontakt und ergänzt VVT und Datenschutzhinweis.

Formate: CSV (Komma/Semikolon; UTF-8, auch mit BOM, oder was Excel als „CSV" speichert: Windows-1252,
MS-DOS, Macintosh; bleibt die Kodierung unklar, weist der Import die Datei mit einer Anleitung ab;
ebenso bei einem Fragezeichen im Namen, das Excel beim Speichern als „CSV“ für Buchstaben wie ş oder
ł setzt, weil der Name den Schüler dann nicht mehr träfe)
oder XLSX; mehrere Blätter (eines je Klasse) werden als eine Tabelle gelesen, jede Zeile behält
darin eine eigene Nummer, und eine Meldung nennt Blatt und Zeile (`lusd.Fundstelle`);
Kopfzeilen in drei Stilen (`Vorname`, `Schueler_Vorname`, `SLR_Vorname`). Altes `.xls` wird mit
Anleitung abgewiesen. Fehlt in Zeilen Vorname, Nachname, Klasse oder Geburtsdatum, weist der Import
die ganze Datei ab und nennt alle diese Zeilen, ab der 21. nur ihre Zahl; ein Durchgang in der Datei
genügt dann.

**Die Klassen der Schule,** in der Schreibweise des Programms: Jahrgang 5 und 6 als Förderstufe
(„05F1") und Gymnasialzweig („05G1"); ab Jahrgang 7 die Zweige H, R und G („07H1", „10R2",
„10G4"); die Oberstufe als Tutorien („ET1", „12T1", „13T1"). Eine „10a" gibt es nicht.
Beispiele und Testdaten folgen diesem Schema (`scripts/seed_demo.sql`). Welche Klasse eine
Abschlussklasse ist, liest das Programm aus Jahrgang und Zweig
(`repository.AbschlussklasseSQL`): H ab 9, R ab 10, sonst 13.

## 2. Wie der Import Schüler wiedererkennt — drei Stufen

Die Datei entscheidet, die Vorschau nennt die Stufe im Banner:

| Stufe                   | Wann                                     | Sicherheit                                                |
| ----------------------- | ---------------------------------------- | --------------------------------------------------------- |
| **LUSD-ID**             | Datei hat eine ID-Spalte mit Werten      | sicher — kommt in der Praxis nicht vor                    |
| **Name + Geburtsdatum** | keine ID, Datum vorhanden                | der Regelfall; Datum muss in jeder Zeile stehen           |
| **nur Name**            | weder ID noch Datum (LANIS-Klassenliste) | Notweg; Namensgleiche werden nie zugeordnet, nur gemeldet |

Der Namensschlüssel beider Namensstufen ist die Normalform `suchnorm` (Migration 054;
Go-Zwilling `repository.suchnorm`, Parität geratscht): Müller ≡ Mueller ≡ MÜLLER,
Öztürk ≡ Oeztuerk. Mit lower+trim allein fände der Export „Anna Mueller" die Handanlage
„Anna Müller" nie (Neuanlage + „nicht im Export"). Fallen zwei
Bestandsschüler erst in der Normalform zusammen (Bauer/Baur) und trägt eine Zeile der Datei
diesen Schlüssel, meldet die Vorschau sie als mehrdeutig und fasst sie nicht an — weder
Zuordnung noch Abgang. Ohne eine solche Zeile fehlen beide wie jeder andere.

Der Abgleich sieht nur Schüler. Steht jemand auch im Kollegium, etwa ein Schüler, den die bisherige
Bibliothekssoftware als Helfer führte, legt der Import ihn als Schüler an und lässt den Eintrag im
Kollegium stehen; Name und Geburtsdatum sind nur unter Schülern eindeutig (Migration 219).

Gedächtnis `lusd_bestaetigt_am`: Jeder Import stempelt jede Zeile, die er im Export
wiedergefunden oder angelegt hat. Zu den **Ehemaligen** zählt, wer in der Datei fehlt und diesen
Stempel trägt oder aus der bisherigen Bibliothekssoftware kam (Marke `altsoftware:…` in `lusd_id`): die bisherige Bibliothekssoftware führt auch Schüler
als aktiv, die seit Jahren gegangen sind. Von Hand Angelegte ohne beides, etwa Gastschüler,
bleiben unangetastet („nicht im Export"; `istHandanlage` in `internal/lusd/klassifizierung.go`).

**Die Datei muss deshalb alle Klassen enthalten.** Fehlt eine, werden auch ihre Schüler zu
Ehemaligen; die Vorschau nennt sie vorher, ab 30 % verlangt der Server eine zweite Bestätigung
(§6). Die vollständige Datei holt sie in der Karenzzeit zurück (§4), mit Geburtsdatum von
selbst, ohne als Paar (§3).

**Ohne Geburtsdatum** zählt in der Stufe Name + Geburtsdatum der Name: Trägt ihn keine Zeile oder
nur eine jenseits eines Klassensprungs (unten), fehlt der Schüler. Trägt ihn eine Zeile, die der
Import einem anderen zuordnet oder die zwei meinen kann, bleibt er stehen („nicht abgleichbar"),
ebenso jede Handanlage ohne Datum. Passen zwei Zeilen dieses Namens zu seiner Klasse, sagt erst das
Geburtsdatum, welche ihn meint: Der Import fasst beide nicht an („mehrdeutig"). Das Datum in der Akte
nachtragen und die Datei noch einmal einspielen. Heißen zwei Akten ohne Datum gleich, hilft dasselbe.
Bleibt es liegen, kann es im neuen Schuljahr kippen: Liegt die eigene Akte des Schülers dann jenseits
eines Klassensprungs, wird sie ehemalig, und die nächste Datei trifft die seines Namensvetters. In der
Stufe LUSD-ID fehlt nur, wer eine LUSD-ID trägt.

**Klassensprung:** Trifft eine Zeile einen Bestandsschüler nur über den Namen (Stufe nur Name;
in der Stufe Name + Geburtsdatum ein Bestandsschüler ohne Datum) und liegt zwischen den Klassen
mehr als ein Jahrgang („10a" in der Akte, „05A" in der Datei), ordnet der Import nicht selbst
zu: Bei gleichem Namen ist das eher ein anderes Kind, etwa ein neuer Fünftklässler und ein
Gegangener aus der 10. Die Zeile wird Neuzugang, das Paar steht zur Entscheidung (§3), der
Bestandsschüler gilt als nicht im Export gesehen. Ein Jahrgang vor (Versetzung) oder zurück
(Wiederholung) ist kein Sprung. Den Jahrgang liest `repository.AbschlussJahrgang`
(Einführungsphase = 11); eine Klasse ohne Jahrgang (Q1, ABG) wird nicht geprüft. Name +
Geburtsdatum trägt über jeden Sprung (`internal/lusd/klassensprung.go`).

Was ohne Schüler-ID **nicht** von selbst geht: eine **Namensänderung** in der LUSD
(Schreibkorrektur, Umlaut, zweiter Vorname fällt weg, Adoption) oder ein **korrigiertes
Geburtsdatum**. Der Schlüssel findet dann niemanden; ohne §3 bis §5 hieße das Ehemaliger +
Neuanlage, und der Ehemalige ohne Bücher würde sofort anonymisiert. Die bisherige Bibliothekssoftware
hatte dasselbe Problem (Abgleich über Vorname + Zuname + Geburtsdatum, gedruckte
Abgängerliste zum Abhaken). Die Antwort darauf sind §3 bis §5.

## 3. Umbenennung erkennen: die Vorschau schlägt Paare vor

Aus den Neuzugängen **einer** Vorschau und den Ehemaligen oder den Bestandsschülern, die der
Lauf stehen lässt („nicht im Export", „nicht abgleichbar", etwa eine Handanlage), bildet der
Import Paare, die nach allem, was der Export sonst hergibt, dieselbe Person sind
(`internal/lusd/paarung.go`). Signale, absteigend nach Gewicht:

1. **Schuleintritt** (`Schueler_Eintritt_AktuelleSchule` → `schueler.schul_eintritt_am`,
   Migration 094) — übersteht jede Umbenennung. Ein „Neuzugang", dessen Eintritt Jahre
   zurückliegt, ist fast sicher keiner.
2. Geburtsdatum, Name (Vor- oder Nachname in der Normalform des Schlüssels, dazu ohne
   Bindestrich, Leerzeichen und Punkt; ein zweiter Vorname darf fehlen),
   Klasse (gleich oder Nachbarjahrgang: „05F1" ↔ „06F1"), Anschrift (Straße mit Hausnummer, in
   einem Feld oder in zweien, + PLZ).

| Einstufung     | Bedingung                                                                                         | Vorschau                    |
| -------------- | ------------------------------------------------------------------------------------------------- | --------------------------- |
| **sicher**     | Schuleintritt + Name, oder Schuleintritt + Geburtsdatum + Vorname; nicht im Modus nur Name        | vorangekreuzt               |
| **vermutlich** | Geburtsdatum + ein weiteres Signal; oder Name + Klasse/Anschrift bei abweichendem oder ohne Datum | angeboten, nicht angekreuzt |

Zwei Schutzregeln: Ein **abweichender Vorname bei gleichem
Geburtsdatum** ist ein Gegen-Signal — so sehen Zwillinge aus — und macht ein Paar nie
„sicher" (Grund nennt „Vorname abweichend, vielleicht ein Zwilling"). Bei **Gleichstand** zweier
Kandidaten mit exakt gleich starken Signalen wird kein Paar gebildet, statt zu raten;
die Zeile wird neu angelegt, und der Admin führt bei Bedarf über die Akte zusammen (§5).

Der **Admin** (Recht `import_students`) kreuzt an. Bestätigt heißt: derselbe Datensatz
übernimmt die Zeile (Name, Klasse, Geburtsdatum), gilt als bestätigt und behält UUID,
Ausweis-Barcode, Ausleihen und Historie. Nicht bestätigt: Die Zeile wird neu angelegt, der
Datensatz gilt als nicht im Export (Ehemaliger, außer bei einer Handanlage). Die Zahlen der
Vorschau folgen den Kästchen: Ein angekreuztes Paar zählt weder bei „Neue Schüler“ noch bei
„Ehemalige“ (`mitGewaehltenPaaren` in `lusdPaare.js`). Jeder Bestandsschüler
und jede Zeile stehen in höchstens einem Paar; bei Konkurrenz gewinnt das stärkere. Auch
Ehemalige **früherer** Läufe sind Kandidaten, solange sie nicht anonymisiert sind — dafür
gibt es die Karenzzeit (§4). Ein Ehemaliger ohne Geburtsdatum kommt nur so zurück, denn der Name
allein macht keinen Rückkehrer. Paare gibt es in beiden Namensmodi; im Modus nur Name trägt kein
Datum die Entscheidung, dort ist kein Paar vorangekreuzt. Im ID-Modus löst die LUSD-ID jede
Umbenennung selbst. Dazu kommen die Paare aus einem Klassensprung (§2), nie vorangekreuzt.

Der Server nimmt nur Paare an, die diese Vorschau selbst vorgeschlagen hat; eine fremde
Kombination wird mit 400 abgewiesen, nicht geraten.

## 4. Ehemalige: Karenzzeit statt sofortiger Anonymisierung

Wer in der Datei fehlt und keine Handanlage ist (§2), zählt zu den Ehemaligen:

| Zustand                                  | Was passiert                                                                                                      |
| ---------------------------------------- | ----------------------------------------------------------------------------------------------------------------- |
| offene Ausleihe oder unbezahlter Schaden | gesperrt, Name und Anschrift bleiben (Mahnung/Rechnung), Grund „Automatisierte Ehemaligen-Sperre" |
| nichts offen, Karenz > 0                 | **nur gesperrt**, derselbe Grund; der nächtliche Job anonymisiert nach Ablauf                                     |
| nichts offen, Karenz = 0                 | sofort anonymisiert, in derselben Form wie im nächtlichen Job (`repository.sqlAnonymisierung`)                    |

Der Grund nennt keinen Zustand, der sich ändert: „wegen offener Vorgänge" stünde nach der letzten
Rückgabe falsch in der Akte. Wer wieder im Export steht, ist kein Ehemaliger mehr, und die
automatische Sperre fällt, auch wenn noch ein Buch oder eine Forderung offen ist: Dafür gelten dann
dieselben Regeln wie für jeden anderen Schüler. Eine Sperre von Hand bleibt.

Die **Karenzzeit** steht in _Einstellungen → Datenschutz & Sitzung → Karenzzeit für Ehemalige_
(Vorgabe **90 Tage**, Schlüssel `abgaenger_karenz_tage`). Ihre Uhr läuft ab dem späteren
von zwei Zeitpunkten: `abgaenger_seit` (Migration 094: gesetzt beim ersten Abgang, nicht
verschoben bei weiteren Läufen, geräumt bei Rückkehr) und `letzter_vorgang_am` (Migration
137: letzte Rückgabe oder letzter Schadensabschluss). Den zweiten stempeln Trigger am Leser;
aus den Ausleihen gerechnet, ginge er verloren, sobald die Lesehistorie-Befristung eine
Ausleihe vom Leser trennt, und die Karenz würde kürzer als eingestellt. Import, nächtlicher Job
(`internal/jobs/cron_dsgvo.go`) und Selbstprüfung lesen **denselben** Schlüssel und rechnen mit
**demselben** Prädikat (`repository.PraedikatAnonymisierung`).

Warum 90 und nicht länger: Die endgültige Löschung (`FuehreAbgaengerLoeschungAus`, 30. Januar
des Folgejahres) bleibt unberührt und deckelt die Frist ohnehin. Warum nicht 0: In der
Karenz lässt sich eine falsche Zuordnung noch reparieren (§3 beim nächsten Lauf, §5 von
Hand). Ein anonymisierter Datensatz ist dafür verloren.

## 5. Reparatur von Hand: zwei Datensätze zusammenführen

Fällt eine Dublette erst später auf — das Kind steht mit dem alten Ausweis an der Theke und
gilt als gesperrter Ehemaliger — führt ein Admin (Recht `merge_students`, „Leser zusammenführen" — einzeln delegierbar) beide
Datensätze zusammen: **Leserakte → Stammdaten & Adresse → „Doppelter Datensatz?"**.

Paare, die das Programm selbst findet, stehen in der Leserdatei unter **„Vielleicht doppelt“**
(Recht `merge_students`); den Reiter gibt es nur, solange es Paare gibt. Je Paar eine Karte mit
beiden Datensätzen und zwei Knöpfen: „Nicht doppelt“ und „Zusammenführen“, das den Dialog unten
mit beiden öffnet; vorgewählt bleibt der ältere Datensatz. Die Erkennung
(`internal/lusd/doppelt.go`) nimmt die Signale der Paarung aus Abschnitt 3 und vergleicht
Schüler, die Nachnamen oder Geburtsdatum teilen; ein Namensteil muss gleich sein. Kein Paar
bilden zwei Ehemalige, zwei aktive von der LUSD bestätigte Datensätze, zwei verschiedene
LUSD-IDs und Anonymisierte. Die Liste zeigt höchstens 100 Paare, die stärksten zuerst.
„Nicht doppelt“ steht mit seinem Tag in `leser_nicht_doppelt`: Die Auskunft nennt den Tag, die
Tilgung löscht das Paar, und mit einem der beiden Leser fällt es (`ON DELETE CASCADE`). Ähnelt
das Ziel eines Zusammenführens danach dem anderen, fragt die Liste neu. Lehrkräfte vergleicht
die Erkennung nicht: Ihr Doppel entsteht an der Selbstanmeldung und steht bei den
Zugangsanfragen.

Regeln (`internal/repository/leser_zusammenfuehren.go`):

- Das **Ziel bleibt** (UUID, Ausweis-Barcode; hat es keinen Ausweis, übernimmt es den der
  Quelle). Faustregel: Es bleibt der Datensatz, dessen
  Ausweis das Kind in der Hand hat.
- Die **Quelle geht auf**: Ausleihen, Gebühren, Vormerkungen (haben beide denselben Titel
  vorgemerkt, bleibt die weiter fortgeschrittene — abholbereit vor wartend; lag auch für die
  andere ein Buch im Abholfach, bekommt es der Nächste in der Warteschlange; hat der eine ein
  Exemplar des Titels ausgeliehen, den der andere vorgemerkt hat, fällt die Vormerkung wie nach
  einer Ausleihe), Foto (das
  jüngere von beiden — es kommt nie aus der LUSD) und Protokollspuren wandern; danach
  wird die Zeile endgültig gelöscht — kein Papierkorb.
- **LUSD führend:** Stammdaten kommen vom Datensatz mit dem jüngeren `lusd_bestaetigt_am`;
  ein **aktiver** Datensatz schlägt dabei einen Ehemaligen (der Ehemalige ist der Stand, den
  die LUSD nicht mehr kennt — etwa wenn das umbenannte Kind von Hand neu angelegt wurde
  und der alte Datensatz wegen des Ausweises bleibt); leere Felder füllt der andere.
- Das Ziel ist danach aktiv, und eine automatische Ehemaligen-Sperre fällt, auch mit offenen
  Büchern oder Forderungen. Waren beide Ehemalige, bleibt das Ziel ein
  Ehemaliger, mit dem Abgangsjahr des führenden Datensatzes, dem früheren Abgang und seiner
  Sperre: Sonst fiele die Person aus Anonymisierung und Löschung. Eine **manuelle Sperre bleibt — auf beiden
  Seiten:** War die Quelle manuell gesperrt (Ausweis gestohlen, Hausverbot), trägt das
  Ziel danach diese Sperre mit ihrem Grund.
- Die Kandidatensuche im Dialog sieht **auch Ehemalige und Gesperrte** — die Aktivliste der
  Leserdatei blendet sie aus. Anonymisierte lassen sich nicht zusammenführen.
- **Rückweg:** In derselben Transaktion entsteht in `audit_log` (Tabelle `schueler`,
  Aktion `ZUSAMMENGEFUEHRT`, am Ziel) ein Eintrag mit den vollständigen Stammdaten der
  Quelle, dem Stand des Ziels davor und den Kennungen jeder gewanderten Zeile. Ein falsch
  bestätigtes Paar lässt sich daraus von Hand wieder trennen (Quelle neu anlegen, Zeilen
  zurückschlüsseln — `TestZusammenfuehren_RueckwegAusDemProtokoll` geht den Weg). Wird
  das Ziel später anonymisiert, ersetzt die Tilgung diesen Eintrag als Ganzes.
- Admin-Protokoll: `SCHUELER_ZUSAMMENGEFUEHRT` in `audit_logs` mit beiden Barcodes und den Zählern.

## 6. Der Ablauf beim Schuljahreswechsel

1. Sekretariat: Bericht über alle Klassen mit den Spalten aus §1 exportieren (Geburtsdatum und
   Schuleintritt!).
2. Admin: _Einstellungen → LUSD & Versetzung_ → Datei → **Vorschau laden**.
3. Banner lesen (Stufe), dann die drei Gruppen; was leer ist, fehlt:
   - **Zu klären** verlangt jemanden: zuerst die Paare unter „Vermutlich dieselbe Person“ prüfen und
     ankreuzen, dann Nicht abgleichbar, Doppelt in der Datei, Mehrdeutig und die Klassenleitungen
     ohne Konto (Nr. 7).
   - **Ändert sich** schreibt der Import: Neue, Zusammengeführt (Geburtsdatum/ID nachgetragen),
     Klassenwechsel, Rückkehrer, Ehemalige und die neuen und geänderten Klassenleitungen. Nach dem
     Import stehen hier auch die Paare, über sie ist dann entschieden.
   - **Bleibt**: Nicht im Export.
4. **Import finalisieren.** Ab 30 % Ehemaligen verlangt der Server die zweite Bestätigung
   (Massenabgang): beim ersten Import nach der Übernahme aus der bisherigen Bibliothekssoftware möglich, weil dort längst
   Gegangene als aktiv stehen, sonst fehlen der Datei vermutlich Klassen.
5. Gegenprobe: je Rubrik zwei, drei Schüler in der Leserdatei aufrufen.
6. Trug die Datei die Klassen des neuen Schuljahrs, ist der Wechsel damit fertig. Der Import
   erkennt ihn selbst (`internal/lusd/schuljahreswechsel.go`): Mehr als die Hälfte der Schüler,
   mindestens zehn, rückt genau einen Jahrgang auf. Es zählt, wen schon ein Abgleich bestätigt hat
   oder wer schon vor dem 1. August im Programm stand; so erkennt er ihn auch in der ersten
   Datei nach der Übernahme aus der bisherigen Bibliothekssoftware. Kommt diese Datei noch im Schuljahr der Übernahme, zählen
   die Schüler aus der bisherigen Bibliothekssoftware nicht, weil deren Klassen ein Jahr alt sein können. Er trägt den
   Wechsel ins Protokoll ein, und die Versetzung ist ein halbes Jahr gesperrt; sie setzte die
   Klassen ein zweites Mal hoch und machte die neuen Abschlussklassen zu Ehemaligen. Die Versetzung
   (auf der Seite „Klassen von Hand hochzählen“) ist der Notweg, nur wenn die Datei noch die alten
   Klassen trägt; die Datei mit den neuen Klassen berichtigt danach Sitzenbleiber und neu gebildete
   Klassen. Wer die Versetzung versehentlich ausgeführt hat, spielt die Datei mit den richtigen
   Klassen ein: Sie holt die Schüler zurück, die Klassenleitungen nur, wo sie eine nennt und der
   Import ihr Konto findet (Nr. 7).
7. Klassenleitungen: Sie rücken mit dem Wechsel auf, gleich ob der Import oder die Versetzung ihn
   macht (`repository.VersetzeKlassenleitungen`). Von 6 nach 7 und von 10 in die Oberstufe entfällt
   die Zuordnung, weil die Schule die Klassen neu bildet; die der Einführungsphase entfällt, sobald
   die Datei deren Schüler in die 12 setzt. Danach trägt der Import ein, wen die Datei nennt, bei
   jedem Lauf und auch in der Oberstufe (`internal/lusd/klassenleitungen.go`):
   - Die LUSD nennt nur den Namen. Der Import nimmt die Adresse des aktiven Kontos, dessen Name
     passt: genau, tolerant oder als Teil eines Doppelnamens, wie der Adressabgleich
     (`adressabgleich.FindeKonten`). Passt keins oder mehr als eins, ist das Konto nicht aktiv oder
     liegt seine Adresse nicht unter `SELBSTANMELDUNG_DOMAIN`, trägt er niemanden ein. Nur ein zweites
     Konto mit demselben Namen, das stillgelegt ist oder noch die Platzhalter-Adresse trägt, stört
     nicht: Es gehört derselben Person. Ein Konto aus
     der bisherigen Bibliothekssoftware mit Platzhalter-Adresse passt erst, wenn es die Adresse der Schule hat, von Hand oder
     aus dem Adressabgleich mit dem Webmail. Die Vorschau zeigt den Namen am Konto, nicht den der
     Datei: Eine Verwechslung fällt dort auf.
   - Was die LUSD nennt, ersetzt den Eintrag von Hand, auch den für eine Vertretung.
   - Ohne Konto bleibt der Eintrag, den es gibt, außer er gehört sicher einer anderen Lehrkraft
     (Vor- und Nachname verschieden): Dann entfällt er, sonst ginge die Mahnliste an die falsche.
   - Von Hand einzutragen bleiben unter _Einstellungen → Klassenleitungen_ die Klassen ohne Konto;
     fehlt der Datei die Spalte, sind es die 5. und 7. Klassen. Bis Jahrgang 10 nennt die
     Selbstprüfung jede Klasse ohne Lehrkraft. Das geschieht nach dem Import: Was vorher schon für
     das neue Jahr eingetragen ist, rückt mit auf.
8. Eine zweite Versetzung geht erst ein halbes Jahr nach dem letzten Wechsel; bis dahin nennt schon
   die Vorschau dessen Tag und Uhrzeit. Kommt nach _Ja, unwiderruflich ausführen_ keine
   Antwort, fragt die Seite selbst nach, ob er lief.

## 7. Datenschutz in einem Absatz

Neu gespeichert wird nur `schul_eintritt_am` (Datum, keine besondere Kategorie; bewusst
**nicht** Geburtsort oder Geschlecht — der Eintritt reicht für die Paarung und ist das am
wenigsten personenbezogene Feld). Es wird mit dem Datensatz anonymisiert und steht in der
Art.-15-Auskunft. Die Karenzzeit (Vorgabe 90 Tage) verlängert keine Aufbewahrung:
Wer offene Vorgänge hat, bleibt ohnehin stehen. Die Kandidatensuche und die Vorschau liegen
auf PII-Stufe 2 (kein Adressfeld in der Antwort, Gate `pii_antwort_pg_test.go`). Der Name der
Klassenleitung dient nur der Suche nach ihrem Konto: Gespeichert wird die Adresse des Kontos, die
Vorschau zeigt den Namen, das Protokoll nennt nur die Klasse.

## 8. Für die Entwicklung: wo steht was

| Frage                                                                | Datei                                                                                                                                                  |
| -------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Kopfzeilen, Aliase, Pflichtspalten                                   | `internal/lusd/spalten.go`                                                                                                                                  |
| Parsen, Modus-Erkennung, Dubletten in der Datei                      | `internal/lusd/datei.go`, `internal/lusd/quelle.go`                                                                                                        |
| Bestandsindex je Modus                                               | `internal/lusd/bestand.go`, `internal/repository/lusd_bestand.go`                                                                                                    |
| Klassifizierung (neu / Wechsel / Rückkehrer / Ehemalige / mehrdeutig) | `internal/lusd/klassifizierung.go`                                                                                                                         |
| Umbenennungs-Paare, Klassensprung                                    | `internal/lusd/paarung.go`, `internal/lusd/klassensprung.go`                                                                                                |
| Anwenden: Batch, Neuanlage, Ehemalige, Karenz                        | `internal/lusd/anwenden.go` (Reihenfolge und Regeln), `internal/repository/lusd_import.go` (die Anweisungen)                                                            |
| Lauf, Bremse des Massenabgangs                                       | `internal/lusd/lauf.go`                                                                                                                                |
| Schuljahreswechsel erkennen, Klassenleitungen rücken auf             | `internal/lusd/schuljahreswechsel.go`, `internal/repository/klassenleitung.go`                                                                         |
| Klassenleitungen aus der Datei, Suche des Kontos zum Namen           | `internal/lusd/klassenleitungen.go`, `internal/adressabgleich/namenssuche.go`                                                                         |
| Tür: Upload, Wahl des Admins, Audit                                  | `internal/api/leser/lusd.go`                                                                                                                                          |
| Zusammenführen                                                       | `internal/repository/leser_zusammenfuehren.go`, `internal/api/leser/leser_zusammenfuehren.go`                                                                             |
| Karenz-Prädikat, Job, Wächter                                        | `internal/repository/loeschfristen.go`, `internal/jobs/cron_dsgvo.go`, `internal/repository/loeschrueckstand.go`; Uhr: `migrations/137_letzter_vorgang_am_leser.sql`              |
| Oberfläche                                                           | `frontend/src/lib/components/leser/LusdImport.svelte`, `LusdVorschau.svelte`, `LusdUmbenennungen.svelte`, `lusdVorschauRubriken.js`, `lusdPaare.js`, `lusdKlassenleitungen.js`, `SchuelerZusammenfuehren*.svelte` |
| Tests, die den Jahreszyklus spielen                                  | `internal/api/leser/lusd_namensmodus_pg_test.go`, `internal/api/leser/lusd_umbenennung_pg_test.go`, `internal/api/leser/lusd_klassensprung_pg_test.go`, `internal/api/leser/lusd_unbestaetigt_paar_pg_test.go`, `internal/api/leser/lusd_altsoftware_abgang_pg_test.go`, `internal/api/leser/lusd_schuljahreswechsel_pg_test.go`, `internal/api/leser/lusd_klassenleitungen_pg_test.go`, `internal/repository/leser_zusammenfuehren_pg_test.go`, `internal/lusd/paarung_test.go`             |

Zwei Tests halten fest, was ein Umbau des Schreibens nicht verlieren darf.
`internal/api/leser/lusd_klassenwechsel_pg_test.go` prüft die Paarung: Jeder Schüler bekommt die Klasse, die
für ihn im Export steht, auch wenn viele in einem Lauf wechseln. Ein Test auf „die Klasse hat
sich geändert" bliebe grün, wenn jeder die Klasse seines Nachbarn bekäme.
`internal/api/leser/lusd_dublette_pg_test.go` schickt dieselbe ID zweimal in einer Datei: Der Schutz liegt
darin, dass jeder Neuzugang sofort geschrieben wird und die zweite Zeile ihn in derselben
Transaktion sieht; wer das Einfügen ans Ende der Schleife verschiebt, bricht den ganzen Import
ab. Die Stufe „nur Name" spielt `internal/api/leser/lusd_nurname_pg_test.go` durch.

Mit einer anderen Klasse und bei einem Rückkehrer rechnet der Abgleich das voraussichtliche
Abgangsjahr neu, wie die Änderung der Klasse von Hand (`repository.AbgaengerJahr`). Bleibt die
Klasse, bleibt ein von Hand gesetztes Jahr; eine andere Schreibweise derselben Klasse ist kein
Wechsel (`internal/repository/lusd_abgangsjahr_pg_test.go`).

Grenzen, die bleiben: Ohne Schüler-ID sind zwei Zeilen mit gleichem Namen **und** gleichem
Geburtsdatum in einer Datei eine Person (zusammengelegt, nicht „mehrdeutig"). Eine
Umbenennung **und** ein Umzug **und** ein Klassensprung im selben Jahr ohne Schuleintritt
im Bericht ergibt kein Paar — dann §5.

---

## 9. Geprüft in Schulgröße

Am 27.12.2026 lief der Import über seine Türen mit erfundenen Schülern. Der Bestand glich dem nach der
Übernahme aus der bisherigen Bibliothekssoftware: Schüler mit und ohne Geburtsdatum, alte Klassennamen
(„11T1“ statt „ET1“, „AUS“), längst Gegangene, Kollegium, offene Bücher und Geräte, Fotos, Forderungen.
Zwischen den Dateien buchte die Theke, und die Uhr lief weiter, auch über die Karenzzeit und den
30. Januar. Nach jeder Datei und jedem Nachtlauf verglich eine eigene Rechnung nach §2 bis §6 jede Akte,
jedes Buch, jede Sperre, jede Vormerkung, jede Klassenleitung und jedes angebotene Paar mit der Datenbank.

| Lauf                                                                                                              | Umfang                            | Ergebnis                                                                          |
| ----------------------------------------------------------------------------------------------------------------- | --------------------------------- | --------------------------------------------------------------------------------- |
| 1.200 Durchläufe mit 60 bis 219 Schülern in sieben Dateiformen                                                    | 19.417 Importe, 28.648 Nachtläufe | keine Abweichung; einmal die Akte eines Namensvetters (§2, zwei Akten ohne Datum) |
| Zehn Schuljahre mit gut 2.000 Schülern und knapp 70.000 Exemplaren, viermal, jedes Mal in einer anderen Dateiform | 380 Importe, 792 Nachtläufe       | keine Abweichung                                                                  |
| Fünf Schuljahre mit 5.000 Schülern und 89.000 Exemplaren                                                          | 46 Importe, 105 Nachtläufe        | keine Abweichung                                                                  |
| Erste Datei mit 10.000 Schülern und 125.000 Exemplaren                                                            | 1 Import                          | keine Abweichung                                                                  |
| Zwei Importe derselben Datei zugleich, daneben Scans und Ausleihen                                                | gut 2.000 Schüler                 | niemand doppelt angelegt, keine Buchung verloren                                  |
| Verbindung mitten im Import getrennt                                                                              | 12 Abbrüche                       | keine Spur; der nächste Lauf gelingt                                              |

**Am Ende der fünf großen Läufe** waren 13.207 Schüler da, 12.896 davon (98 %) mit derselben Akte und
demselben Ausweis wie am ersten Tag; kein offenes Buch wechselte den Leser. 311 standen auf einer
anderen Akte: 157 kamen erst nach der Karenzzeit zurück und waren schon anonymisiert (§4), bei 136 hatte
sich zu viel auf einmal geändert, fast immer Name und Geburtsdatum zugleich (§5), 18 waren doppelt
geführt oder von Hand gelöscht. 17.731 waren gegangen: 9.413 mit offenem Buch und vollem Namen, 8.143
anonymisiert oder gelöscht, der Rest in der Karenzzeit. Unterwegs sind sie 91.462-mal aufgerückt und
5.664-mal sitzen geblieben, haben 810-mal eine Klasse übersprungen und 5.405-mal Klasse oder Zweig
gewechselt, waren 2.307-mal lange krank, kamen 3.293-mal nach einer Pause zurück und zogen 5.538-mal um.

**Paare unter „Vermutlich dieselbe Person“:** 12.601 waren vorangekreuzt, keins davon falsch. Von 14.442
ohne Haken waren 1.408 falsch; deshalb liest der Admin jedes.

**Die erste Datei nach der Übernahme** ergab bei gut 2.000 Schülern rund zehn Neue, 280 Klassenwechsel,
700 Ehemalige (längst Gegangene, die noch als aktiv im Bestand standen), 20 Paare zum Ankreuzen, davon
vier oder fünf falsche, und zehn Mehrdeutige. Stehen dort Hunderte Neue, passen Datei und Bestand nicht
zusammen: nicht importieren.

**Versehen, die die nächste vollständige Datei heilt,** solange die Karenzzeit läuft (§4): In der Datei
fehlt eine Klasse; Mittel- und Oberstufe kommen als zwei Dateien nacheinander (die zweite macht die
Schüler der ersten zu Ehemaligen); die alte Datei kommt nach der neuen; dieselbe kommt zweimal; die
Versetzung lief vor der Datei. Eine Datei mit nur einem Jahrgang hält schon die Rückfrage zum
Massenabgang auf (§6).

**Klassenleitungen ohne die Spalte** rücken in Jahrgang 6, 8, 9, 10 und 13 mit auf; in 5, 7, der
Einführungsphase und 12 bleibt das Feld leer.

**Dauer und Speicher** auf dem Entwicklungsrechner, jeweils die erste Datei nach der Übernahme; der
Speicher kommt zum laufenden Programm dazu:

| Schüler   | Bericht                                | Datei   | Vorschau                                           | Import | Speicher        |
| --------- | -------------------------------------- | ------- | -------------------------------------------------- | ------ | --------------- |
| gut 2.000 | neun Spalten                           | 0,1 MB  | 0,2 s                                              | 0,8 s  | 32 MB           |
| gut 2.000 | 150 Spalten, mehrere Zeilen je Schüler | 7,3 MB  | 1,4 s                                              | 1,9 s  | 272 MB          |
| 5.000     | neun Spalten                           | 0,3 MB  | 0,9 s                                              | 2,0 s  | 45 MB           |
| 5.000     | 150 Spalten, mehrere Zeilen je Schüler | 16,7 MB | 3,5 s                                              | 4,6 s  | 602 MB          |
| 10.000    | neun Spalten                           | 0,6 MB  | 3,1 s                                              | 5,3 s  | 76 MB           |
| 10.000    | 150 Spalten, mehrere Zeilen je Schüler | 33,7 MB | abgewiesen, die Meldung nennt die Grenze von 20 MB |        |                 |

Entpackt wiegt ein Bericht mit 150 Spalten das Siebenfache; die Grenze dafür liegt bei 256 MB
(`internal/pkg/xlsxgrenze`).

**Eingebaute Fehler:** In den Code von Import, Nachtlauf, Zusammenführen und Klassenleitungen kamen
nacheinander 928 Fehler. 849 bemerken die Tests des Repositorys; die übrigen 79 ändern nichts, was
jemand sieht, oder betreffen den Weg mit LUSD-ID, die kein Bericht enthält. Acht grobe (Buch, Foto,
Ausweis, Klasse, Anschrift, Eintritt, Sperre, vertauschte Akten) bemerkte die Rechnung der Läufe, jeden
sofort.

Einen früheren Lauf mit 1.890 Schülern und zwei echten Exporten zeigt der Verlauf des Repositorys:
`git show 1bd5f001:docs/lusd-simulation-2026-09-02.md`.
