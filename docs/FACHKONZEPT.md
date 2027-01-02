# Fachkonzept & Feature-Spezifikation

Beschreibt die funktionale Business-Logik der Bibliothekssoftware auf Basis der Go-Implementierung. Zielgruppe: Administratoren, Betreiber und Entwickler.

---

## 1. Zentrale Scanner-Omnibox (Theke)

Die Software nutzt an der Theke ein eingabefokussiertes Design für Ausleihe und Rückgabe. Ein
einziges Eingabefeld (Omnibox) verarbeitet alle Scans.

**Der Normalfall ist ohne Präfix.** Die Ausweise und Buchetiketten aus dem Altbestand der
bisherigen Bibliothekssoftware tragen nackte Nummern und dürfen nicht neu gedruckt werden; ein Scan wird
deshalb der Reihe nach aufgelöst:

```
Buch-Exemplar → Ausweis (Schüler wie Kollegium) → Volltextsuche im Katalog
```

Alle Leser stehen in einer Tabelle (Migration 125); eine Stufe sucht den Leser zum Ausweis,
gleich welcher Art (`verarbeiteOhneVorsilbe`). Das geht auf, weil die Formen verschieden sind: Buchetiketten liefern eine 13-stellige
EAN-13, Schülerausweise den verschlüsselten Leserbarcode der bisherigen Bibliothekssoftware („B“ und elf Ziffern). Die bisherige Bibliothekssoftware
kennt überhaupt keine Präfixe — sie hat getrennte Suchfelder, wir haben eines für alles.

**Präfixe sind eine Abkürzung**, kein Muss. Sie überspringen die Auflösung und sprechen
den Bereich direkt an:

- **`A-[Barcode]` (Leser):** Lädt das Konto eines Lesers (inkl. offener Ausleihen, Mahnungen und Sperren).
- **`S-[Barcode]`, `L-[Barcode]`:** dasselbe für die älteren Vorsilben; neu vergeben werden sie nicht.
- **`B-[Barcode]` (Buch-Exemplar):** Führt eine Aktion mit einem Buch aus.
- **`LMF-[Barcode]`:** dasselbe wie `B-`. Manche Lernmittel tragen ein Etikett, das so beginnt.
- **`G-[Barcode]` (Gerät):** Führt eine Aktion mit Hardware (z. B. Laptops, iPads) aus.

**Eine Vorsilbe für alle Ausweise: `A-`.** Eine Vorsilbe je Herkunft (`S-` aus Handanlage
und LUSD-Import, `L-` aus dem Personenlauf der Übernahme) behauptete etwas über die Person; wer
jemand ist, steht in den Stammdaten und nicht auf seinem Ausweis. Gelesen werden `S-` und
`L-` weiter: Es gibt Karten mit ihnen, und Nummern werden nicht recycelt.

Die Vorsilbe selbst BLEIBT, und der Grund ist nicht offensichtlich: **Ohne Netz ist sie
die einzige Information, an der die Theke einen Buchscan von einem Ausweisscan
unterscheiden kann.** Offline gibt es niemanden zu fragen. Die bisherige Bibliothekssoftware kommt ohne aus, weil
dort Nummer und Scanwert zwei verschiedene Dinge sind: Den Scanwert der Karte rechnet die bisherige Bibliothekssoftware
beim Druck aus Lesernummer und Bibliotheksnummer; dieses zweite Feld haben wir nicht.

**Der Bindestrich als ß:** Ein Handscanner mit amerikanischer Tastatur tippt an einem
Rechner mit deutscher jeden Bindestrich als ß; aus `S-10001` wird `Sß10001`. Jedes Feld, in das
gescannt wird, liest ein ß hinter einer Vorsilbe als Bindestrich, auch das zweite einer
LMF-Nummer: Theke, Inventur, Suchen und die Masken, die eine Nummer speichern (`normalisiereScan`
in `frontend/src/lib/utils/scanEinordnen.js`; beim Bearbeiten erst nach dem Vergleich mit dem
Stand vom Öffnen, `mitVereinheitlichterNummer`). In einer Nummer steht nie ein ß.

**Auf einem alten Etikett steht eine andere Nummer, als sein Strichcode trägt:** gedruckt die kurze
Mediennummer der bisherigen Bibliothekssoftware, codiert eine EAN-13, die mit ihr beginnt. Gespeichert ist
der Strichcode (`barcode_id`), und nur er geht zwischen Bildschirm und Server hin und her. Bildschirm und
Papier nennen die gedruckte Nummer (`altetikett.Aufdruck`, im Browser `aufgedruckteNummer`; Gate
`frontend-hygiene-buchnummer`), denn die dreizehn Ziffern findet am Buch niemand; ganz stehen sie in der
Bestandsliste als CSV, in der Datenauskunft als Datei und in den Protokollen. Gekürzt wird nur bis sechs
Stellen: Auf sieben oder acht rechnet sich auch etwa jede neunte EAN vom Hersteller zurück (ISBN, DVD,
Spiel), und die steht ganz auf der Packung. Eingetippt findet die gedruckte Nummer ihr Buch an der Theke, im
Medienkatalog, im Bücherstapel, in der Theken-Auskunft, in der Inventur und im Druck-Center
(`service.KandidatenZurNummer`, immer als letzter Versuch, damit jeder Scan bucht wie ohne sie). Tragen zwei
Exemplare dieselbe, etwa aus zwei Bibliotheken, wählt an der Theke ein Mensch; die Theken-Auskunft zeigt
beide, und die übrigen Felder finden keins. Von Hand lässt sie sich keinem zweiten Exemplar geben (409);
ist ein Exemplar unter der kurzen Nummer selbst gespeichert, gilt das auch für ihren Strichcode. Zwei
verschiedene Strichcodes mit derselben gedruckten Nummer nimmt die Buchakte an: Der Scan trifft jedes
Buch für sich.

**Ablauflogik:**

1. Wird ein Buch gescannt, _ohne_ dass ein Schüler/Lehrer aufgerufen ist, wird das Buch **zurückgegeben**.
2. Wird ein Schüler/Lehrer gescannt und danach Bücher gescannt, werden diese an die Person **ausgeliehen**.
3. War das Buch auf jemand anderen verbucht (Fremdrückgabe) oder abgeschrieben, gesperrt oder erst bestellt, nimmt der Scan es bei offenem Konto **nur zurück**; ausgeliehen wird es mit dem nächsten. Das sagen Blitz, Ton, Meldung und eine Zeile über dem Konto (`utils/nichtAusgeliehen.js`), und wartende Scans halten an. Liegt das Buch jetzt für jemand anderen bereit, nennt die Zeile das Abholfach statt des nächsten Scans, denn den lehnt der Server ab.

**Trägt niemand die Nummer,** antwortet der Server mit der Suche. Was das heißt, hängt daran, wer Enter
geschickt hat; die Theke erkennt den Scanner am Abstand der Tasten (`omniboxEingabe.svelte.js`):

- **Ein Scan ist gescheitert:** roter Rand, Fehlerton und der Grund im Balken, das Feld ist leer. Genannt wird
  die Nummer, die auf dem Etikett steht, auch wenn sein Strichcode länger ist; den Strichcode des
  Verlags nennt die Theke eine ISBN.
- **Getippter Text ist eine Suche:** Er bleibt mit seinen Treffern stehen. Zeigt die Liste zu einem
  Namen genau einen Leser und kein Buch, lädt Enter ihn; passt nichts, sagt es eine Meldung.
- **Scan über getipptem Text:** Gebucht wird genau die gescannte Nummer, der angefangene Text fällt weg
  (`scanErsetzt` in `utils/scanSchutz.js`). Zur Nummer zählt, was ohne eine Pause von mehr als 300 ms ankam
  (`SCAN_RUHE_MS`): Ein Scanner, der kurz stockt, verliert ihren Anfang nicht. Steht der Scan hinter einem
  Text, der eben erst getippt wurde, ist er gescheitert und meldet sich.
- **Eine getippte Nummer** geht erst zum Server und gilt erst danach als Suche: Sie kann zufällig in
  einem fremden Ausweis stehen, und Enter öffnete sonst dessen Konto, statt das Buch zu buchen. Auch
  danach lädt Enter nur den Leser, dessen ganze Ausweisnummer sie ist, mit oder ohne die Buchstaben
  davor (`gemeinterLeser` in `unbekannteNummer.js`); sonst ist sie gescheitert wie ein Scan. Eine ISBN
  öffnet ihre Liste.
- **Steht sie auf einem alten Etikett,** nennt die Liste das Buch in einer eigenen Gruppe (`exemplare` in
  `GET /api/search`, `trefferGruppen.js`). Gebucht wird erst, wenn es jemand wählt, und dann wie der Scan
  seines Etiketts: „1984“ kann auch ein Titel sein, und dieselben Ziffern stehen oft in einem Ausweis, denn
  die bisherige Bibliothekssoftware zählte Bücher und Leser beide ab 1. Ist die Zahl eine ganze
  Ausweisnummer, steht der Leser oben, und Enter öffnet ihn.

---

## 2. Ausleih-Regelwerk und Fristen

Das System unterscheidet zwischen verschiedenen Medien und Leihertypen:

### 2.1. Fristenberechnung

- **Lernmittelfreiheit (LMF) - "Schulbücher":** Haben ein fixes Rückgabedatum, den Stichtag des laufenden (oder bei Sommer-Ausleihe des kommenden) Schuljahres: bis Jahrgang 10 den **Donnerstag vor den Sommerferien**, den letzten Tag des Büchertauschs, gerechnet aus den Sommerferien (§2.3); in der Oberstufe, die Rückgabe und Ausgabe an dieser Schule selbst organisiert, ohne Klasse mit Jahrgang und ohne bekannte Sommerferien den **31. Juli** (`internal/repository/lmf_stichtag.go`) — **es sei denn, der veröffentlichte LMF-Plan (§2.3) bestimmt sie:** Hat der Büchertausch des Schuljahres begonnen (erster Tag des Plans, gleich welche Klasse), gilt der Stichtag des FOLGENDEN Schuljahres — wer im Tausch oder danach ein Schulbuch bekommt, gibt es erst im nächsten Schuljahr zurück; für einen Schüler ohne Klasse gilt der Plan nicht. Davor ist der nächste Rückgabe-Termin der Klasse NACH dem Ausleihtag die Frist (`LMFAbfragen.LadeRueckgabeTerminLage`, nur einjährige Ausleihe).
- **Freihand-Bestand:** Was kein Lernmittel ist, hat eine Frist in Tagen ab der Ausleihe, keine starre Jahresfrist: Bücher 21 Tage (`frist_buch_tage`), Medien, deren Medientyp „CD", „DVD" oder „Audio" enthält, 7 Tage (`frist_medien_tage`). Beides sind Vorgaben, einstellbar unter Ausleihe & Fristen (§17; `berechneFrist` in `internal/service/frist.go`).
- **Ferien:** Eine Frist, die in Tagen zählt — Buch, Medium, Gerät, Verlängerung und die Abholfrist einer Vormerkung (§4.1) —, rückt auf den nächsten Schultag, wenn sie auf ein Wochenende, einen gesetzlichen Feiertag Hessens oder in die Ferien fällt (`lmfplan.Ferientabelle.Tagesfrist`, eine Rechnung für alle fünf). Die Ferien stehen als Tabelle im Programm: die Sommerferien nach dem KMK-Beschluss samt der Jahre, die die Schule selbst einträgt (`internal/pkg/lmfplan/sommerferien.go`), Herbst-, Weihnachts- und Osterferien nach den Terminen des Hessischen Kultusministeriums bis 2029/30 (`internal/pkg/lmfplan/uebrige_ferien.go`; zwei Jahre vor dem Ende warnt die Betriebsbereitschaft, „Ferien für Leihfristen"). Die beweglichen Ferientage der Schule stehen nicht darin. Nicht verschoben werden Stichtage (Lernmittel, LMF-Plan, Ferien-Leseclub), von Hand gesetzte Fristen und die Jahresfrist der Dauerleihe; der Stichtag der Oberstufe, der 31.07., liegt in jedem Jahr in den Sommerferien. Eine Ferien-Datei zum Hochladen gibt es nicht — die Termine stehen Jahre im Voraus fest. Das Werkzeug für „Bücher über die Sommerferien mitnehmen" ist der **Ferien-Leseclub** (Kategorie Ausleihe & Fristen, §17): aktiv + Zieldatum → jede Ausleihe eines Schülers außer Lernmitteln bekommt dieses feste Rückgabedatum, solange es nicht vorbei ist. Eine Ferien-Pause des Mahnwesens gibt es ebenfalls nicht: Das Mahnwesen wird nur von Hand bedient (entschieden am 06.09.2026).
- **Abgänger** (Abschlussklassen, `repository.IstAbschlussklasse`): Was kein Lernmittel ist, Buch,
  Medium oder Gerät, ist spätestens am letzten Schultag vor den Sommerferien fällig, mit denen sie
  gehen; wer danach noch ausleiht, bekommt das Ende des Tages. Der Ferien-Leseclub gilt für sie
  nicht, und eine Verlängerung geht nicht über diesen Tag hinaus (`service.VerlaengerteFrist`); endet
  die Frist schon dort oder ist der Tag vorbei, lehnen Theke und Schülerkonto sie mit dem Grund ab,
  und sie zählt nicht.
  Schulbücher behalten ihre Regel.
  Der Rückgabe-Termin der Klasse im LMF-Plan bestimmt diese Frist nicht: Ein zweiter Weg zur selben
  Frist (Plan nachschlagen, Ersatz ohne Termin, Nachziehen beim Veröffentlichen) wöge mehr als ein
  paar Tage früher; zum Büchertausch zeigt die Abgängerliste, wer noch etwas hat.
- **Lehrer (Handapparat):** Erhalten pauschal eine Frist von einem Jahr — `AddDate(1, 0, 0)`, also ein **Kalenderjahr**, nicht 365 Tage (im Schaltjahr sind es 366). Wie jede andere Frist läuft sie durch die eine Definition des Tagesendes, `schulzeit.TagesEnde`; eine zweite, rohe Berechnung gibt es bewusst nicht.
- **Verlängerungen:** Ausleihen können verlängert werden, es sei denn, eine Sperre am Leser hält sie an — nach der Regel der Theke (§2.2), beim Schulbuch also nur die Sperre von Hand. Forderung, Überfällig-Automatik und Ausleihlimit halten eine Verlängerung nicht an. Die neue Frist ist die Leihfrist für Bücher (`frist_buch_tage`), bei einem Gerät die Leihfrist der Geräte (`frist_geraete_tage`) wie bei seiner Ausleihe, gezählt ab dem späteren von alter Frist und heute, und rückt wie jede Tagesfrist auf den nächsten Schultag (`service.VerlaengerteFrist`). Wie oft, begrenzt an der Theke nichts; jede Verlängerung zählt aber an der Ausleihe mit (`ausleihen.verlaengerungen`), eine Frist von Hand und die Klassenverlängerung nicht. Im Schülerkonto verlängern Schüler selbst, mit eigener Obergrenze und eigener Zahl der Tage (§16.4). Die Leserakte schickt die Frist mit, die sie zeigt (`frist_bisher`); steht am Server schon eine andere, verlängert die Tür nicht noch einmal, antwortet mit 409 und nennt die jetzige. So verlängert ein zweiter Klick nach einer verlorenen Antwort nicht doppelt, ebenso ein zweiter Platz mit derselben alten Frist; ohne Angabe verlängert die Tür wie bisher. War die Frist schon vorbei, beginnen Mahnfolge und Überfällig-Sperre neu; die Verlängerung steht dann wie die Frist von Hand im Verwaltungsprotokoll („Überfällige Ausleihe verlängert“, mit bisheriger und neuer Frist).

### 2.2. Blockaden und Limits

- **Ausleihlimit:** Es gibt ein konfigurierbares Maximum an gleichzeitigen Ausleihen pro Schüler (LMF-Bücher ausgenommen). Geräte zählen nicht mit: Ein Gerät kann immer ausgeliehen werden; eine Sperre am Leser hält es wie beim Buch auf.
- **Sperren: ein Prüfweg für Buch, Gerät und Nachbuchen** (entschieden am 24.09.2026, `pruefeAusleihSperren` in `internal/service/ausleih_sperren.go`). Die Regel richtet sich danach, wer gesperrt hat:
  - **Sperre am Leser** — von Hand (Akte → „Schüler sperren", Begründung Pflicht) oder vom Programm für Ehemalige (Versetzung, LUSD-Import). An der Theke geht dann nur die Rückgabe. Aufgehoben wird sie in der Akte oder im Sperr-Dialog der Theke („Sperre aufheben"), beides mit dem Recht „Ausleihsperre setzen und aufheben“ (`lock_students`) über dieselbe Tür (`PATCH /api/admin/students/{id}/lock`); Aufheben nimmt beide Sperren weg.
  - **Hinweise** — eine unbezahlte Forderung, gleich aus welchem Topf (ein Konto je Leser), und die Überfällig-Automatik: ab `UeberfaelligSperreAbMedien` Medien, die länger als `UeberfaelligKarenzTage` überfällig sind; Geräte und Dauerleihen zählen nicht mit. Wer das Recht „Hinweise an der Theke übergehen“ (`override_warnings`) hat, übergeht sie einmalig („Einmalig ignorieren", `override_block`).
  - **Lernmittel** (Entscheidung der Schule vom 22.09.2026, Grundlage: Lernmittelfreiheit in Hessen): Beim Schulbuch hält nur die Sperre von Hand auf. Keine automatische Sperre, auch keine übergehbare — auch nicht die der Ehemaligen, und auch nicht bei der Verlängerung (entschieden am 28.09.2026). Dieselbe Regel fragen Einzelverlängerung und Frist von Hand (`PruefeSperreAmLeser`), Klassenverlängerung und LMF-Plan (`repository.sqlSchulbuchFristGehtMit`). Das gilt auch zum Schuljahresbeginn, wenn die Oberstufe die Schulbücher des Vorjahres erst nach ihrer Frist, dem 31. Juli, zurückgibt: Neue Schulbücher bekommt sie ohne Sperre und ohne Hinweis auf die überfälligen; hat sie dasselbe Buch noch, nennt die Theke es wie jedes Doppel (§18.6), ohne anzuhalten. Ein überfälliges Schulbuch zählt aber in der Überfällig-Automatik mit, die ein Bibliotheksbuch und ein Gerät anhält (übergehbar, siehe Hinweise), und es steht in der Mahnliste; gemahnt wird nur von Hand (§3). Was bei einem Ehemaligen schon überfällig ist, nehmen beide nicht mit: Er behält seine letzte Klasse, im nächsten Schuljahr heißen die Jüngeren so, und mit ihnen verschoben fiele er aus der Mahnliste.
  - **Kollegen** werden nie gesperrt (entschieden am 16.09.2026, bestätigt am 24.09.2026): keine Frist, keine Forderung, und der Knopf in ihrer Akte ist verschlossen. Eine ältere Sperre an ihrem Konto zählt nicht.
  - **Anonymisierte Datensätze** bekommen nichts, auch kein Schulbuch; ihre Sperre lässt sich nicht aufheben.
- **Protokoll:** Sperren und Aufheben stehen im Protokoll (`LESER_GESPERRT`, `LESER_ENTSPERRT`, mit dem Grund, der galt), das Übergehen eines Hinweises auch (`OVERRIDE_BLOCK`) — erst wenn die Ausleihe steht; weist danach noch das Ausleihlimit ab, steht dort nichts.
- **Den Sperrgrund** sieht an der Theke nur, wer `view_students` hat; sonst steht dort „Bitte an die Bibliotheksleitung wenden." (`ohneSperrgrund` in `internal/api/theke/eingabe.go`). Dasselbe gilt für die Antwort des Nachbuchens (`internal/api/theke/nachbuchen.go`); unter dem Schlüssel des Eintrags liegt das Ergebnis immer ohne den Freitext, weil eine wiederholte Portion unter einer anderen Anmeldung kommen kann. Die Nachbuch-Meldung nennt die Sperre ohne den Freitext (`meldungOhnePerson`): Sie überlebt die Löschung der Person, und den Grund liest, wer `view_students` hat, in deren Akte.
- **Die Anzeige „gesperrt"** in Leserdatei und Akte folgt demselben Paar wie die Theke: Sperre von Hand oder Sperre des Programms, beim Kollegium nie (`ausleiheGesperrt` in `frontend/src/lib/components/leser/sperrStatus.js`). Gate: `frontend/e2e/sperrstatus-eine-wahrheit.spec.js`. Ein Kind ohne Sperre, aber mit unbezahlter Forderung steht in der Leserdatei als „Forderung offen“, weil die Theke es bei einem Bibliotheksbuch oder Gerät anhält; Überfällig und Gesperrt gehen vor (`leserStatus`, `sqlStatusRang`, dieselben Fälle in `internal/repository/testdata/leser_status.json`).

---

### 2.3. LMF-Plan: Büchertausch vor und Bücherausgabe nach den Sommerferien

Zwei Pläne, zwei Zeitpunkte (entschieden am 06.09.2026 — „Rückgabe" und „Ausgabe" allein waren
unklar): **Büchertausch vor den Sommerferien** (`art = rueckgabe`): alle Klassen geben ab
und bekommen direkt die neuen Bücher; Abschlussklassen (`AbschlussklasseSQL`) und Klassen,
deren nächster Jahrgang ein Eingangsjahrgang ist (die 6er → 7H/7R/7G), geben **nur
zurück** (`nurRueckgabeSQL`). Der Vorschlag belegt den Vermerk dieser Zeilen mit „nur
Rückgabe" vor (`service.BelegeVermerkNurRueckgabeVor`); danach gehört der Text der Bibliothek, und Planer,
Portal und PDF zeigen den Vermerk.
**Bücherausgabe nach den Sommerferien** (`art = ausgabe`): nur die neu gebildeten Klassen
der **Eingangsjahrgänge** (Einstellung `lmf_eingangsjahrgaenge`, Vorgabe „5, 7",
`EingangsjahrgaengeAus`); der Vorschlag enthält nur sie. **Entwurf und Veröffentlichung**
(`lmf_plaene.veroeffentlicht_am`): Speichern legt einen Entwurf an — zentral,
aber unsichtbar für `GET /api/lmf-termine`, das Portal-PDF und `LMFAbfragen.LadeRueckgabeTerminLage`
(ein Entwurf setzt auch beim Ausleihen keine Frist);
`POST /api/lmf-plan/{art}/veroeffentlichen` stempelt ihn und koppelt die Fristen; danach
gilt jede Speicherung sofort. Das Entwurfs-PDF für die Schulleitung liefert
`GET /api/lmf-termine/entwurf/pdf` (edit_lmf_plan) aus den gespeicherten Plänen, die der Planer
zeigt: je Art dem neuesten, solange er nicht vorbei ist (`service.IstLMFPlanVorbei`); der Planer speichert
Ungespeichertes deshalb zuerst, bei einem veröffentlichten Plan nach einer Frage (`lmfplanPdf.js`). Klassen werden weder angelegt noch
gelöscht: Der Name im Plan registriert sich per Trigger im Vokabular, und
eine Klasse ohne aktive Schüler verschwindet von selbst aus jeder Liste — der Planer
markiert sie „ohne Schüler" (`klassen` = Klassen mit Schülern in der GET-Antwort). **Nach jedem
LUSD-Import passt der Server den neuesten Plan jeder Art selbst an** (`service.GleicheLMFPlaeneAb`),
und das gilt sofort, ohne „Plan speichern": Eine neue Klasse kommt hinter ihren Jahrgang, eine
Klasse, die der Import geleert hat, fällt heraus und eine Zeile ohne übrige Klasse mit ihr; eine
Zeile ohne Klasse („Aufräumen") bleibt. Eine Klasse, die schon vor dem Import keine Schüler hatte,
bleibt ebenso: „Andere Klasse eintragen" ist für Klassen, die es noch nicht gibt. Draußen bleibt, was die Regel der Art oder der Plan auslässt. Eine
feste Zeile bleibt, wie sie ist, die übrigen fließen um sie herum. Der Weg ist derselbe wie bei
„Plan speichern" (`service.SchreibeLMFPlan`: Zeiten, bei einem veröffentlichten Plan die Fristen,
das Signal an offene Planer); jede Änderung steht im Protokoll (`LMF_PLAN_ABGEGLICHEN`).
Verglichen wird wie im Planer: „05A" und „5a" sind dieselbe Klasse. Hat der Plan begonnen
(frühester Termin heute oder früher) oder rückte die Anpassung seinen Beginn dorthin (beim
Rückgabe-Plan rechnet die Verteilung vom Ende rückwärts), bleibt er unangetastet, sonst wanderten
vergangene Termine; dann setzt der Planer eine Klasse ohne Zeile beim Öffnen hinter ihren Jahrgang
(`lmfplanEinplanen.js`), gespeichert ist sie erst mit „Plan speichern". Scheitert die
Anpassung, bleibt der Import gültig und der Fehler wird gemeldet; der nächste Import holt die neuen
Klassen nach, eine geleerte bleibt „ohne Schüler" stehen. Fällt ein ganzer Jahrgang heraus, etwa
wenn zwischen Versetzung und Import der neuen Klassen importiert wird, kommen seine Klassen danach
hinter die letzte Klasse; den Platz hält eine feste Zeile. Die Oberstufe holt beim Büchertausch
„Oberstufe einplanen" dazu. Was draußen bleibt, steht nur im Planer über der Tabelle
(`LmfPlanVorrat.svelte`); das Portal zeigt den Plan, nicht die Lücken darin.

**Der Plan ist eine Reihenfolge, die der Server auf Schultage × Stunden verteilt,** keine Liste
einzeln angelegter Zeilen. Beim Büchertausch steht das Ende fest (Donnerstag vor den Sommerferien,
4. Stunde: „es endet immer am gleichen Tag“), und die Reihenfolge fließt rückwärts davor; bei der
Bücherausgabe steht der Beginn fest. Eine Zeile hat null bis viele Klassen; „Bücher setzen“ oder
„Nachzügler“ sind Zeilen ohne Klasse. Die Verteilung rechnet eine Stelle (`lmfplan.VerteileMit`,
`VerteileRueckwaerts`: Mo–Fr, Feiertage Hessen, freie Tage des Plans ausgespart, feste Plätze
umflossen); die Vorschau im Planer ist derselbe Aufruf, kein Zwilling in JavaScript. Die
Sommerferien kommen aus der Tabelle in `internal/pkg/lmfplan/sommerferien.go` (KMK bis 2030, ein
Test erinnert vor dem Ende).

Der **Vorschlag** für den nächsten Plan ist die Reihenfolge des Vorjahres (Klassennamen bleiben, die
Versetzung verschiebt Schüler); Klassen ohne Schüler fallen heraus, und eine neue Klasse steht darin
hinter ihrem Jahrgang wie im Planer (`service.lmfPlanNachbarZeile` und `nachbarZeile` in
`lmfplanZeilen.js` prüfen dieselben Fälle, `lmfplanZeilen.faelle.json`). Ohne Vorjahr
Abschlussklassen zuerst, dann Jahrgang absteigend. Jahrgang ab 11 oder ohne Ziffer gilt als
Oberstufe und bleibt draußen; was ein Plan bewusst auslässt, lässt auch der nächste aus. Speichern
im selben Schuljahr ersetzt den Plan, in einem anderen legt es einen neuen an; der alte bleibt.
Speichern und Verwerfen gelten nur für den Stand, den der Planer zeigt (sein Stempel
`aktualisiert_am` geht mit), sonst antwortet die Tür mit 409: Verwerfen zwei Plätze denselben
Entwurf, träfe der zweite sonst den Plan des Vorjahres. Portal und PDF zeigen nur den nächsten
veröffentlichten Plan, einen laufenden bis einschließlich zu seinem letzten Tag
(`LMFAbfragen.LadeNaechstenPlan`). Einzelne Termine haben keine eigene Route: Eine zweite Tür je
Zeile gäbe zwei Wahrheiten. Fundstelle: `internal/api/lernmittel/lmf_plan*.go` (alle
`edit_lmf_plan`), Seite _System → Schuljahreswechsel_; Tests
`internal/pkg/lmfplan/verteilung_test.go`, `internal/repository/lmf_termine_pg_test.go`,
`internal/api/lernmittel/lmf_termine_frist_pg_test.go`, `frontend/e2e/lmf-plan.spec.js`.

**Kopplung an die Fristen** (`internal/service/lmf_frist_kopplung.go`): Der Rückgabe-Termin einer Klasse ist die Frist ihrer Lernmittel. Beim Ausleihen
liest `bestimmeFrist` die Lage (`LMFAbfragen.LadeRueckgabeTerminLage`): Hat der Büchertausch
des laufenden Schuljahres heute oder davor begonnen — erster Tag des veröffentlichten
Rückgabe-Plans, gleich welche Klasse oder Zeile —, ist die Frist der Stichtag des folgenden
Schuljahres (Entscheidung 12.11.2026): Im Zeitraum des Tauschs holt niemand mehr ein Schulbuch
für das laufende Schuljahr. Das gilt für Klassen außerhalb des Plans, für Nachzügler, für ein
getauschtes oder nachgereichtes Buch und für ein Kind, dessen Termin noch bevorsteht. Davor ist
ein bevorstehender Rückgabe-Termin der Klasse die Frist (vor dem Stichtag; ein Mehrjahresband
bleibt beim Stichtag plus die verbleibenden Jahre, siehe unten). Ohne veröffentlichten Plan
gilt der Stichtag des laufenden Schuljahres. Beim Speichern eines Plans folgt
der Bestand (`service.KoppleLMFPlanFristen`): Zuerst bekommen die Schulbücher, die am oder nach
dem ersten Tag des Plans ausgegeben wurden, den Stichtag des folgenden Schuljahres
(`SetzeLernmittelFristAbTauschbeginn`; für einen Plan, der erst während des Tauschs
veröffentlicht wird oder dessen Beginn nach vorn rückt). Dann kehren Klassen, die aus dem Plan
fallen, zum Stichtag zurück — genau die Fristen, die auf ihrem alten Termin-Tag lagen —, jede Klasse des neuen
Plans bekommt ihren Termin (`SetzeLernmittelFristFuerKlassen`: Schüler außerhalb des
Papierkorbs, nicht anonymisiert, ohne Sperre von Hand — die Sperre der Ehemaligen zählt beim
Schulbuch nicht, §2.2 —; nur Lernmittel, nur Fristen im Schuljahr des Termins, Mahnstufe zurück).
Ausgabe-Pläne setzen keine Frist. PUT/DELETE melden `fristen_angepasst`.

### 2.4. Derselbe Stand an allen Arbeitsplätzen

Jede Änderung an einer laufenden Ausleihe geht sofort an alle Arbeitsplätze: Ausleihe und Rückgabe
(Theke, Nachbuchen, Inventur, Buch und Gerät), Verlängerung, Frist von Hand, Verlängerung einer Klasse,
Fristen aus dem LMF-Plan, Verlust oder Schaden, Bescheid, Mahndruck, das Zusammenführen zweier Leser
und das Löschen eines Titels mit verliehenen Büchern. Ebenso jede Änderung an Forderung oder Bescheid:
Bezahlt, Stornieren, Übergabe an die Aufsicht, die Rückkehr eines verlorenen Buchs oder Geräts und
„Verluste endgültig löschen“. Ebenso jede Änderung an einer Vormerkung: Anlegen, Löschen, das
Nachrücken nach einem Wareneingang, dem Schuljahreswechsel, dem Zusammenführen zweier Titel und dem
endgültigen Löschen eines Lesers, die Rückgabe an einen Wartenden (Theke, Nachbuchen, Inventur), der
Verfall der Abholfrist und jedes Buch, das aus dem Abholfach fällt: Aussondern, Sperren, ein kleinerer
Bestand, Schaden, Verlust in der Inventur, das Löschen des Titels, der Papierkorb, das Zusammenführen
zweier Leser und der LUSD-Abgleich, dazu „Im Regal“ an einem nicht abgeholten Buch (§4.1). Jede offene Akte lädt je Vorgang einmal, auch wenn er dreißig
Bücher trifft: Die Meldung nennt den Leser, und trifft der Vorgang zwei bekannte Leser (Rücknahme beim
Vorbesitzer beim Nachbuchen, Zusammenführen), geht je eine an beide. Trifft er Leser, die die Tür nicht
kennt, geht eine Meldung ohne Leser an jede offene Akte und keine daneben. Gemeldet wird nur, wenn sich
etwas geändert hat; ohne zu zählen melden der kleinere Bestand (genau zu zählen hieße, das Ergebnis durch
drei Schichten zu reichen) und die Übernahme aus der LUSD (sie ändert Klassen, Namen, Fristen und
Vormerkungen auf einmal). Die Meldung nennt weder Namen noch Buch.

- **Wer nachlädt:** die offene Leserakte (Theke und Leserdatei), die Mahnliste, die Abgängerliste und die
  Listen unter „Anfragen“ („Für Schüler zurücklegen“, „Zurück ins Regal“, „Klassensätze“, „Meldungen“;
  `anfragen/liveListe.svelte.js`), diese auch alle 30 Sekunden wie ihre Zahl im Menü; die Mahnliste
  nicht nach einer Ausleihe, sie macht nichts überfällig. Nennt die Meldung einen Leser,
  lädt nur seine Akte; trifft der Vorgang mehrere (Klasse, Plan, Mahndruck, Titel, Abholfach), jede offene,
  ebenso nach der Rückkehr eines Verlusts, deren Leser die Tür nicht kennt. Die Mahnliste lädt die
  Forderungen und Bescheide des Reiters „Schadensersatz“ mit.
  Katalog und Buchakte laden nicht nach: Die Meldung müsste das Buch nennen, und mit der Kennung des
  Lesers ergäbe das eine Lesehistorie neben der befristeten. Auch die Liste der Leserdatei lädt nicht
  nach: Ihr Status („Forderung offen“, „Gesperrt“) ist der vom Öffnen, von der letzten Suche oder vom
  Schließen einer Akte. Entschieden wird in der Akte, und die ist aktuell.
- **Vormerkungen:** Die offene Leserakte zeigt die Warteliste neu. Der Hinweis „liegt im Abholfach
  bereit“ an der Theke nimmt heraus, was laut Warteliste nicht mehr bereitliegt; was neu
  bereitliegt, nennt er erst beim nächsten Scan des Ausweises, denn der Scan wählt enger aus (kein
  verliehenes Exemplar, höchstens fünf Titel). Gelöscht wird eine Vormerkung in Leser- und Buchakte
  über denselben Weg (`utils/vormerkungLoeschen.js`), der den Hinweis am eigenen Platz sofort
  nachführt.
- **Niemand verliert eine Eingabe:** „Stammdaten bearbeiten“ hält das Nachladen an, bis die Maske
  zugeht; offene Dialoge und Häkchen bleiben. Akte und Mahnliste laden still nach: Scheitert es, bleibt
  der alte Stand ohne Meldung stehen, und die Leitung holt ihn nach. Gibt es den Leser nicht mehr oder
  fehlt das Recht, geht seine Akte mit allem zu, was darüber offen ist.
- **Nach einem eigenen Scan** gilt das Stehenlassen nicht: Scheitert das Laden dann, nennt die Akte den
  Fehler. Die alte sähe aus, als wäre nichts gebucht.

## 3. Mahnwesen

Das Mahnwesen kennt eine Frage: Welche offenen Bücher von Schülern sind über die Frist
(`rueckgabe_frist`)? Kollegen werden nicht gemahnt, eine Dauerleihe wird nicht überfällig.

- **Liste:** `GET /api/mahnwesen` nennt je Klasse und Schüler die offenen Bücher mit abgelaufener Frist. Die Reiter „Akut fällig" (bis 14 Tage) und „Eskaliert" (darüber) teilen sie nach der längsten Überschreitung je Schüler; gerechnet wird in der Oberfläche (`berechneMahnstufe`). Ehemalige stehen als eigene Gruppe am Ende (`ehemalige` in der Antwort), gleich welche Klasse sie zuletzt trugen: Der Klassenname gehört nach der Versetzung einem anderen Jahrgang. Die Gruppe hat keine Klassenleitung; der Mahnlauf lässt sie aus. Unter demselben Namen führen sie der Reiter „Schadensersatz“ und die Ausleiher eines Titels in der Buchakte (`repository.sqlKlasseOderEhemalige`): Beide lassen sich nach Klasse filtern.
- **Was hinausgeht:** der Mahnbrief je Schüler aus der Auswahl („Mahnbriefe drucken", `POST /api/admin/mahnungen/bulk-print`): ein Brief an die Eltern für das Fensterkuvert mit Anschrift und dem Text der Vorlage `MAHNUNG_ELTERN`; einen volljährigen Schüler schreibt er selbst an, mit der Vorlage `MAHNUNG_VOLLJAEHRIG`, wie Bescheid und Ersatzforderung (`sqlVolljaehrig`, ohne Geburtsdatum minderjährig). Ehemalige bekommen ihn wie alle über die Auswahl. Daneben, ohne zu zählen: je Klasse eine Mail an die Klassenleitung mit einem Blatt je Kind („Alle anmahnen", `POST /api/mail/send-bulk-overdue`) und der Ausdruck der Liste als Tabelle („Liste drucken"), als PDF aus der geladenen Liste (`utils/mahnlisteDruck.js`). Die Mail endet mit dem Namen der Schule, ebenso die mit den Kontoauszügen der Abgänger. Ist eine Klasse gewählt, hakt der Versanddialog nur sie vor, hier wie bei den Kontoauszügen der Abgänger (`ui/KlassenVersandDialog`, `vorwahl`). Beide Knöpfe wirken auf die Mahnliste und stehen im Reiter „Schadensersatz“ nicht.
- **Mahnstufe:** Nur der Druck der Mahnbriefe zählt sie (`ErhoeheMahnstufe`), höchstens einmal je Kalendertag der Schule und nur für ein Buch, das auf dem Brief steht: das offene Buch eines Schülers mit abgelaufener Frist. Ein zweiter Druck am selben Tag liefert den Brief und zählt nicht. Rückt die Frist in die Zukunft (Verlängerung, Termin aus dem LMF-Plan, Datum von Hand), fällt sie auf null. Sie steht an der Ausleihe (`ausleihen.mahnstufe`, `letztes_mahndatum`). Die Mahnliste zeigt je Schüler die höchste Zahl und den jüngsten Tag über seine Bücher („2× gemahnt, zuletzt 26.09.2026"), das Fenster für den Bescheid je Buch; eine aus der bisherigen Bibliothekssoftware übernommene Mahnstufe hat keinen Tag. Das Programm knüpft weder eine Gebühr noch eine Sperre an sie.
- **Gesuchte Bücher:** Ein Buch, das laut Leser zurückgegeben, aber weder zurückgebucht noch im Regal ist, meldet die Bibliothek in der Leserakte als gesucht (§14). Solange mahnt das Programm es auf keinem Weg: nicht in der Liste, nicht in der Mail an die Klassenleitung, nicht im Mahnbrief und in seiner Mahnstufe, nicht in den Zahlen des Mahnwesens und nicht im Bescheid (`repository.sqlAusleiheNichtGesucht`). Ebenso wenig heißt es auf Papier überfällig: Kontoauszug, Quittung und Ausleiher-Liste drucken hinter der Frist „gesucht seit …“, der Satz unter dem Kontoauszug zählt es nicht mit, und die Abgängerliste führt es als offen, nicht als überfällig. Im Schülerkonto (§16.4) steht „Gesucht“ statt „Überfällig“. Die Überfällig-Automatik an der Theke (§2.2) zählt es weiter mit.
- **Rechte:** Die Liste sehen und drucken verlangt `view_dunning` („Mahnwesen anzeigen“). Mahnbriefe drucken und der Mahnlauf verlangen `send_dunning` („Mahnungen versenden“): Der Druck zählt die Mahnung, der Lauf verschickt.
- **Sperre und Geld:** Was ein Kind an der Theke anhält, steht in §2.2 (überfällige Bücher nach Zahl und Dauer, offene Forderung, Sperre von Hand). Eine Forderung entsteht mit einer Verlust- oder Schadensmeldung und dem Bescheid (§14); Mahngebühren gibt es nicht.

---

## 4. Vormerkungen und Klassensatz-Reservierungen

Ein Schüler lässt sich ein einzelnes Buch zurücklegen, eine Lehrkraft stellt sich für ihre Klasse an.

Auf dem Bildschirm heißt beides „Reservieren“ (entschieden): Das Buch liegt wirklich bereit, wie eine
reservierte Karte an der Kasse, und das Wort sagt an der Theke, im Katalog und in „Mein Portal“ dasselbe.
Im Code, in der Datenbank und in diesem Dokument ist die Vormerkung die eines Schülers und die Reservierung
die einer Klasse, denn sie folgen verschiedenen Regeln.

Was daraus für die Bibliothek zu tun ist, steht unter „Anfragen“, im Menü gleich unter „Ausleihe“
(entschieden): je Sache ein Reiter, „Reservierungen“ (§4.1), „Klassensätze“ (§4.2) und „Meldungen“ (§4.4),
jeder mit dem Recht seiner Listen und der Zahl dessen, was dort wartet. Am Menüpunkt steht die Summe; wer
keins der drei Rechte hat, sieht ihn nicht. „Bestellungen“ ist der Einkauf beim Händler (§7) und trägt
keine Zahl.

### 4.1. Einzel-Vormerkungen

- **Vormerken heißt zurücklegen lassen** (entschieden): Es geht auch, wenn das Buch im Regal steht. Vorgemerkt wird in der Buchakte oder vom Schüler selbst im Schülerkonto des Katalogs (§16.4). Vormerken können nur Schüler (entschieden am 24.09.2026): Die Oberfläche bietet zum Vormerken nur Schüler an, und die Tür lehnt einen Kollegen mit 409 ab (`ErrVormerkungNurFuerSchueler`). Ebenso einen Ehemaligen und einen Leser im Papierkorb (`ErrVormerkungNurFuerAktive`): Die Oberfläche sucht unter den aktiven Schülern, und wer geht, holt nichts ab (siehe unten).
- **Steht das Buch im Regal,** gehört ab dem Vormerken eins davon dem Schüler: „Verfügbar“ zählt überall eins weniger, und unter Anfragen → Reservierungen steht es in der Liste „Für Schüler zurücklegen“ (Recht `manage_vormerkungen`, älteste Vormerkung zuerst; gefiltert nach „Zuständig für“, §12.2). Jemand holt das Buch und scannt es, gleich auf dieser Seite oder an der Theke ohne offene Akte. Damit liegt es im Abholfach wie nach einer Rückgabe, und die Zeile ist weg.
- **Ein Scan unter „Anfragen“** zählt in jedem Reiter wie an der Theke ohne offene Akte, auch wenn dort noch eine offen steht: Ausgeliehen wird hier nie. Ein verliehenes Buch nimmt er zurück, ein Ausweis öffnet die Akte an der Theke. Ohne Netz bucht er nichts und sagt das, denn für wen das Buch ist, weiß nur der Server.
- **Zurückgelegt wird irgendein Exemplar** (entschieden): Am Regal sieht niemand nach einer Nummer. Die Liste nennt Klasse, Name, Signatur und wie viele Exemplare im Regal stehen, keine Nummer; zugeordnet wird mit dem Scan. Warten mehrere, bekommt es, wer zuerst vorgemerkt hat, und das Fenster nennt ihn.
- **„Liste drucken“** (entschieden) druckt dieselben Vormerkungen zum Mitnehmen ans Regal (`utils/zuruecklegenDruck.js`): nach Signatur statt nach Alter, damit man das Regal einmal abgeht, je Zeile Titel, Standort, Klasse und ein Kästchen für den Stift. Den Namen trägt das Blatt nicht, denn es bleibt leicht liegen; für wen das Buch ist, sagt das Fenster beim Scannen. Die Seite selbst zeigt weiter die älteste zuerst.
- **Eine Zuordnung für alle Stellen** (`repository.sqlVorgemerktImRegal`): Die wartenden Schüler, die abholen dürfen, bekommen der Reihe nach je ein Exemplar aus dem Regal. Verfügbar ist, was übrig bleibt; wer keins abbekommt, wartet auf das nächste, das zurückkommt. Katalog, Suche, Buchakte, die Liste, ihre Zahl im Menü und das Verlängern (§16.4) lesen diese Zuordnung.
- **Das letzte gibt die Theke niemand anderem:** Warten vor dem Leser der offenen Akte mindestens so viele Schüler, wie Exemplare im Regal stehen, leiht der Scan nicht aus. Das Buch geht ins Abholfach des Ersten, und die Theke zeigt „Achtung! Reserviert!“ (`verarbeiteFreiesAmLeser`). Bleibt die Liste liegen, verliert der Schüler das Buch also nicht. Das Nachbuchen fragt das nicht: Das Buch ist schon aus dem Haus, und der Wartende bekommt das nächste.
- **Rückgabe-Match:** Wird ein Exemplar dieses Titels zurückgegeben, prüft das System, ob eine Vormerkung vorliegt. Ebenso, wenn es ohne Rückgabe in den Bestand kommt: im Wareneingang, beim Scan eines gesperrten, bestellten oder verlorenen Buchs an der Theke, mit „Verfügbar“ in der Buchakte und mit „Gefunden“ im Fehlbestandsbericht (`repository.bedieneWartendenMitEingang`). Die Theke zeigt dann dasselbe Fenster „Achtung! Reserviert!“ wie bei der Rückgabe, die übrigen Stellen das Fenster „Ins Abholfach legen“ (`ui/AbholfachDialog`). Das Nachbuchen teilt nichts zu: Es bucht, was der Scan ohne Netz getan hat, und an der Theke sah niemand einen Hinweis. Neue Exemplare aus der Bestandskorrektur der Buchmaske („Aktueller Bestand“) gehen ins Regal und bedienen keinen Wartenden: Beim Speichern klebt noch auf keinem ein Etikett (`etikett_gedruckt` bleibt falsch), das Fenster nennte eine Nummer, die auf keinem Buch steht. Sie stehen wie jedes Buch im Regal gleich auf der Liste „Für Schüler zurücklegen“.
- **Abholbereitschaft:** Das Buch wird nicht freigegeben, sondern direkt dem wartenden Schüler zugeteilt (Status `abholbereit`). Es landet physisch im Bereitstellungsregal.
- **Abholfrist** (entschieden am 28.09.2026): Das Buch liegt drei Tage bereit, gerechnet ab der Zuteilung — bei der Rückgabe oder wenn der Nächste nachrückt. Fällt das Ende auf ein Wochenende, einen Feiertag oder in die Ferien, gilt wie bei der Leihfrist der nächste Schultag, bis Tagesende (`repository.BestimmeAbholfrist`, §2.1). Kommt ein Buch kurz vor den Ferien zurück, liegt es also bis nach den Ferien bereit. Eine Einstellung dafür gibt es nicht. Danach verfällt die Vormerkung gleich nach Mitternacht beim Lauf zur vollen Stunde (lief der Server da nicht, bei seinem Start), und das Buch geht an den Nächsten in der Warteschlange (`LasseAbgelaufeneVerfallen`).
- **Nicht abgeholt:** Wartet niemand mehr, liegt das Buch weiter im Abholfach. Es ist verfügbar, und unter Anfragen → Reservierungen steht es in der Liste „Zurück ins Regal“ (Recht `manage_vormerkungen`, gefiltert nach „Zuständig für“, §12.2; ohne solche Bücher ist die Liste nicht da). Ebenso ein Buch, dessen Vormerkung gelöscht ist, dessen Schüler gegangen ist oder ein anderes Exemplar genommen hat. Jemand stellt es zurück und klickt auf „Im Regal“, oder er scannt es, auf der Seite oder an der Theke ohne offene Akte (Rückgabe ohne Leser). Merkt vorher jemand den Titel vor, bleibt es gleich für den Ersten in der Warteschlange im Abholfach, mit neuer Abholfrist (`teileAusDemAbholfachZu`). Wer an die Reihe kommt, ohne neu vorzumerken, etwa weil seine Sperre aufgehoben ist, bekommt es mit dem Klick oder dem Scan, spätestens mit dem Lauf zur vollen Stunde. Dass es noch dort liegt, sagt `abholfach_freigegeben_am`: gleich `letzte_bewegung_am`, solange sich das Exemplar seit der Freigabe nicht bewegt hat (`sqlExemplarNochImAbholfach`). Jede Ausleihe, Rückgabe und Sperre beendet es damit von selbst.
- **Anderes Exemplar genommen:** Nimmt der Schüler ein Exemplar aus dem Regal statt des bereitgelegten, ist seine Vormerkung erfüllt. Das bereitgelegte bekommt der Nächste in der Warteschlange und bleibt im Fach; die Theke nennt Nummer und Nachrücker. Wartet niemand, nennt sie die Nummer, und das Exemplar geht zurück ins Regal (`repository.RueckeNachMitExemplar`). Dieser Satz steht außer in der Meldung als Zeile über dem Konto, bis das Exemplar gescannt wird oder ein anderer Leser kommt (`utils/ausgabeHinweise.js`, §18.6). Die Ausleihe ist richtig: Die Theke blitzt grün, und wartende Scans laufen weiter.
- **Wer geht, holt nichts ab:** Macht der LUSD-Abgleich oder der Schuljahreswechsel einen Schüler zum Ehemaligen, enden seine Vormerkungen (`repository.LoescheVormerkungenUndRueckeNach`). Kommt er in den Papierkorb, verliert er nur, was im Abholfach liegt; die Vormerkung wartet weiter, denn aus dem Papierkorb kommt man zurück, und die Warteliste am Titel nennt ihn solange nicht (`gibAbholfachFrei`). In beiden Fällen bekommt der Nächste das Exemplar sofort, nicht erst nach der Abholfrist.
- _Schutz:_ Es ist technisch unmöglich, dass ein Schüler ein Buch vormerkt, das er aktuell selbst ausleiht (Vermeidung von Monopolisierung).

### 4.2. Klassensatz-Reservierungen

**Reservieren heißt Anstellen, nicht Sperren** (entschieden am 16.08.2026):

- Eine Lehrkraft reserviert in „Mein Portal“ Titel + Klasse + Anzahl. Die einzige
  harte Grenze: nicht mehr, als die Bibliothek besitzt oder bestellt hat; ausgesonderte
  Exemplare zählen nicht. Bis die bestellten Bücher da sind, zeigt die Liste der Bibliothek an
  der Reservierung rot „nur 0 verfügbar“.
- Die Reservierung **blockiert nichts** — weder Exemplare noch Rückgaben. Sie ist ein
  Arbeitsauftrag an die Bibliothek und reiht sich in eine **sichtbare Warteschlange**
  ein (älteste zuerst).
- Das Portal zeigt bestehende Reservierungen **vor** dem Klick am Treffer
  („28 reserviert für 8a“) und verrechnet sie mit dem Regal
  („28 reserviert · 2 rechnerisch frei“ — das OPAC-Abzeichen „N von M verfügbar“ sinkt
  durch eine Reservierung nicht, weil sie nichts bucht). Übersteigt die Wunschanzahl
  die rechnerisch freie Zahl, warnt das Formular vor dem Absenden („Reicht aktuell
  nicht — du stellst dich hinter 8a an“); wer trotzdem reserviert, erfährt in der
  Bestätigung, hinter wem sein Satz an der Reihe ist.
- **Gesucht wird im Katalog des Kollegiums** (`GET /api/reservierungen/klassensatz/katalog`,
  Recht `create_reservations`; `internal/api/portal/katalog_kollegium.go`): dieselbe Abfrage wie der
  öffentliche Katalog (§16.1, `repository.FindeImKatalog`), aber mit
  `repository.SQLKollegiumSichtbar` — jeder Titel mit einem Exemplar, das nicht ausgesondert ist.
  Das schließt Lernmittel ein und Titel, deren Exemplare bestellt und noch nicht eingetroffen
  sind: Reserviert werden vor allem Schulbücher, und der öffentliche Katalog verbirgt sie.
  Ein Titel, von dem nichts im Regal steht und etwas bestellt ist, trägt am Treffer
  „N bestellt" und lässt sich reservieren; stehen Exemplare im Haus und sind weitere bestellt,
  steht „N bestellt" neben dem Bestand. Zur Tür gehört der Filter nach Schlagwort
  (`?schlagwort_id=`, Liste über `…/katalog/filter`, §13); gibt es mehr als 50 Treffer, sagt
  das Portal über den Kopf `X-Treffer-Gesamt` „50 von 312 Treffern. Ein Suchwort grenzt ein.“
- Die Bibliothek arbeitet die Schlange unter Anfragen → Klassensätze ab: je Zeile vorn das Cover,
  betont die Klasse, Anfragende(r) mit Namen und was der Zeile
  im Regal bleibt: der verfügbare Bestand abzüglich der offenen Reservierungen desselben
  Titels davor („N verfügbar“, mit Reservierungen davor „N frei nach 11t4“, rot, wenn es nicht
  reicht). Portal, Liste und Druckblatt rechnen dafür an einer Stelle
  (`utils/klassensatzSchlange.js`); die Antwort auf eine neue Reservierung nennt, wer beim
  Speichern davor stand (`davor`): Wer reserviert hat, nachdem das Portal die Warteschlange geladen
  hat, steht so trotzdem in der Bestätigung.
  „Bereitstellen“ (Recht `handle_requests`, wie die Liste selbst) fragt im Fenster nach einer Notiz für
  die Bereit-Mail (wie „Abhaken“, §4.4) und beendet den Vorgang nach der physischen Übergabe — die Ausleihe selbst
  läuft über die normalen Wege (Theke je Schüler oder Lehrer-Handapparat).
  „Liste drucken" druckt die offenen Reservierungen in derselben Reihenfolge, je Zeile ein
  Kästchen zum Abhaken mit dem Stift.
  Wer Reservierungen auswählt, bekommt unten die Leiste „Zettel drucken“: je Reservierung ein Blatt
  für den zurückgelegten Stapel, oben groß die Klasse, darunter Titel, Anzahl, wer wann angefragt
  hat und die Notiz. Nach dem Druck ist nichts mehr ausgewählt. Solange etwas ausgewählt ist,
  steht oben kein „Liste drucken“.
  Liste, Zahl im Menü und Bereitstellen gelten nur für den Bestand, für den das Konto zuständig
  ist (§12.2, „Zuständig für“); einen Eintrag außerhalb lehnt der Server mit 403 und Grund ab.
  Die Schlange im Portal (`…/klassensatz/offen`) zeigt der Lehrkraft weiter alle.
- **Die Abschluss-Notiz hat zwei Rückwege neben der Bereit-Mail** (scheitert die Mail oder
  fehlt die Adresse, bliebe die Zusage sonst unsichtbar): Die Theke zeigt „Zuletzt bereitgestellt“ (die jüngsten zehn,
  mit Notiz und Abschlussdatum, zugeklappt unter der offenen Liste), und das Portal zeigt der Lehrkraft unter
  „Bereitgestellt“ die EIGENEN abgeschlossenen Reservierungen samt „Bibliothek: …“
  (`GET /api/reservierungen/klassensatz/eigene`, dasselbe Muster wie beim Anliegen).
  Abgeschlossene stehen dort noch 30 Tage, erledigte Meldungen (§4.4) ebenso, danach verschwinden sie aus
  dem Portal; offene bleiben. Die Zahl steht unter _Einstellungen → Datenschutz & Sitzung → Erledigte
  Anliegen anzeigen_ (`anliegen_anzeige_tage`; bei 0 stehen sie dort, bis sie gelöscht sind). Gelöscht wird
  erst nach `anliegen_tage` (Vorgabe 365).
  „Deine Reservierungen“ im Portal meint die eigenen — die Warteschlange
  aller bleibt als Chip an den Suchtreffern sichtbar.

### 4.3. Klassensatz-Übersicht: zwei Quellen, zwei Bedeutungen von „Klasse“

Die Übersicht (`LadeKlassensatzGruppen`, `internal/repository/klassensaetze.go`) beantwortet die
Alltagsfrage „welche Bücher hat diese Klasse?“ — gebraucht vor allem für Nachzügler, die
mitten im Jahr dazukommen. Sie speist sich aus zwei Quellen, die verschieden altern:

- **Handliste (`class_books`, Quelle `hand`)** hängt am **Klassennamen**. „Die 7R2 liest
  Mathe 7“ gilt für jede künftige 7R2, deshalb lässt die Versetzung sie bewusst stehen
  (`internal/api/leser/schuljahreswechsel.go`). Sie veraltet nicht von selbst und muss von Hand
  gepflegt werden — dafür sieht sie auch Gruppen unter fünf Kindern.
- **Aus Ausleihen (Quelle `ausleihe`)** hängt an den **Kindern**: bei jedem Aufruf neu
  gerechnet über `klassen_normkey(schueler.klasse)`, nie gespeichert. Halten mehr als die
  Hälfte der aktiven Kinder einer Klasse und mindestens `KlassensatzMindestLeser` (5)
  dasselbe Lernmittel (`ist_lernmittel`), ist es ihr Klassensatz. Bücher der Bibliothek kommen
  nur über die Handliste, sonst stünde jede gemeinsam ausgeliehene Lektüre da. Gezählt werden die Klassen mit einem Jahrgang von 1
  bis 13 (`repository.JahrgangSQL`), auch die Einführungsphase, deren Name nicht mit einer Zahl
  beginnt: ET1 ist Jahrgang 11 und steht vor 12T1.

**Die Ableitung wandert mit den Menschen, die Handliste bleibt am Namen:** Nach dem Büchertausch
zeigt die abgeleitete Liste die neuen Bücher der 7R2 sofort unter _07R2_ (richtig für den
Nachzügler), nach der Versetzung ohne Zutun unter _08R2_; dazwischen stehen beide untereinander
(`internal/repository/klassensatz_ableitung_pg_test.go`).

Ein Titel erscheint je Klasse **einmal**, unabhängig von der Zahl der Exemplare; die
Leserzahl steht als Abzeichen an der Kachel. Ist ein Titel von Hand zugeordnet UND
abgeleitet, gewinnt `hand`.

**Auflagen (§13).** Die Ableitung zählt am Buch, nicht an der Auflage (`COALESCE(werk_id, id)` wie
der Bestellbedarf); sonst verschwände ein Klassensatz, der auf zwei Auflagen verteilt ist. Die
Kachel zeigt die Auflage, die die meisten Kinder haben, bei Gleichstand die neueste; der
Bestellbedarf zeigt dagegen die neueste, weil sie bestellt wird. Eine Zuordnung von Hand deckt das
ganze Buch ab. Haben Kinder eine andere Auflage als die der Kachel, trägt sie die Aufschlüsselung
(`auflagen`, die meisten zuerst; `internal/repository/klassensatz_auflagen_pg_test.go`).

### 4.4. Meldungen der Lehrkräfte

Bewusst schlank, kein Ticketsystem (entschieden am 18.08.2026):

- **Die Meldung, dass etwas nicht stimmt** („die 8G3 hat die falschen Bücher bekommen"). In
  „Mein Portal“ steht „Problem melden" am Treffer der Suche: Das Buch ist dann gewählt,
  sein Titel steht in der Meldung; dazu Klasse/Kurs und was nicht stimmt. Findet die
  Suche nichts, steht „Problem melden" ohne Buch unter „Keine Titel gefunden"; dort nennt die
  Lehrkraft selbst, worum es geht, und was im Suchfeld steht, ist als Vorgabe eingetragen. Die
  Beschreibung ist Pflicht, im Formular und am Server (`internal/api/portal/anliegen.go`). Am Treffer
  gemeldet, trägt die Meldung außer dem Text den Titel (`lehrer_anliegen.titel_id`). Gibt es ihn beim
  Absenden oder später nicht mehr, bleibt die Meldung mit ihrem Text.
- **Vorn in der Zeile steht das Buch, nicht die Klasse** (`ui/BuchZeile`): in den Meldungen, den
  Büchern für Schüler (§4.1), den Klassensätzen (§4.2) und den eigenen Listen des Portals das Cover, ohne Buch ein Symbol im
  selben Platz. Gesucht wird das Buch, im Regal wie beim Büchertausch; welche Klasse es will, steht
  betont am Anfang der zweiten Zeile. Was eine Lehrkraft meldet, bricht um und wird nicht gekürzt: Es
  steht nur in dieser Liste.
- **Einen Buchwunsch gibt es nicht.** Gemeint wäre damit in aller
  Regel eine Reservierung („Markl 2 für die 8G3"); sie geht über die Suche (§4.2), die auch
  Lernmittel und bestellte Titel findet. `POST /api/anliegen` nimmt nur Meldungen an.
  Ältere Wünsche stehen in der Liste der Bibliothek, bis sie abgehakt sind.
- Die Bibliothek arbeitet die Liste unter Anfragen → Meldungen in
  Ruhe ab: Meldungen stehen über den Wünschen, je die ältesten zuerst. **Abhaken**
  (Recht `handle_reports`, wie die Liste selbst) schließt das Anliegen und schickt der Lehrkraft automatisch eine Mail — mit der
  optionalen Notiz („bestellt, kommt Anfang September"). Nach der Notiz fragt ein kleines Fenster
  (`anfragen/NotizDialog`); es nennt Buch, Klasse, Lehrkraft und ihren Text, denn es verdeckt die Zeile.
  Scheitert das Absenden, bleibt es mit der Notiz offen. Ein Doppelklick von zwei
  Arbeitsplätzen löst keine zweite Mail aus (gleiches Muster wie die
  Klassensatz-Bereit-Mail).
- Die Lehrkraft sieht ihre Meldungen samt Status und Erledigungs-Notiz im Portal, unter der
  Suche neben ihren Reservierungen, eine erledigte so lange wie eine abgeschlossene Reservierung (§4.2).
  Einen eigenen Reiter dafür gibt es nicht.
- „Liste drucken" druckt die offenen Meldungen wie auf dem Bildschirm, die Wünsche unter
  eigener Überschrift, je Zeile ein Kästchen zum Abhaken mit dem Stift.
- Wer Meldungen auswählt, bekommt unten die Leiste „Zettel drucken“: je Meldung ein Blatt für den
  zurückgelegten Stapel, oben groß die Klasse, ohne Klasse die Lehrkraft, darunter Titel, wer wann
  gemeldet hat und der Text der Meldung. Solange etwas ausgewählt ist, steht oben kein „Liste
  drucken“.
- Liste, Zahl im Menü und Abhaken gelten nur für den Bestand, für den das Konto zuständig ist
  (§12.2, „Zuständig für“); eine Meldung ohne Buch aus dem Katalog sehen alle.
- **Gesuchte Bücher stehen mit in der Liste** (§14), an der Stelle ihrer Meldung und mit dem Chip
  „Gesucht“: das Buch, Klasse und Name des Lesers, das Exemplar, seit wann gesucht wird, und die
  Notiz. Der Titel öffnet die Buchakte, der Name die Leserakte. „Abhaken“ fragt an einem gesuchten
  Buch im Fenster (`anfragen/GesuchtAbhaken`) nach dem Ausgang, denn ein Haken allein ließe offen, wo
  das noch verliehene Buch ist: „Gefunden“ ist vorgewählt und bucht die Rückgabe über die Tür der
  Theke (`POST /api/action` ohne geöffneten Leser, Recht `perform_actions`; wartet jemand auf das
  Buch, nennt „Ins Abholfach legen“ den Wartenden), „Nicht gefunden, verloren“ fragt im selben Fenster
  Grund und Ersatzbetrag und meldet den Verlust wie „Verlust oder Schaden melden“ (`report_damage`).
  Eine Wahl ohne ihr Recht steht gesperrt im Fenster. Erledigt ein anderer Platz die Zeile, bleibt das
  Fenster mit dem Eingetragenen stehen; beide Ausgänge fragen darum erst nach ihr und buchen nur, wenn
  sie noch offen ist. Sonst nähme die Tür der Theke das Buch dem ab, der es inzwischen ausgeliehen hat.
  Die Zeile verschwindet, sobald das Buch zurückgebucht oder als verloren gemeldet ist, auf welchem Weg
  auch. Weil die Zeile einen Leser nennt, sehen sie nur Konten mit `view_students`, in der Liste wie
  in der Zahl am Menüpunkt; die Zuständigkeit gilt wie für die Meldungen. Gedruckt stehen sie bei den
  Meldungen, die Überschrift heißt dann „Meldungen der Lehrkräfte und gesuchte Bücher“; einen Zettel
  gibt es für sie wie für jede Meldung, ohne Klasse steht oben der Ausleiher.
- Bewusst NICHT gebaut: Prioritäten, Kommentar-Threads, Genehmigungsketten,
  Deckungsprüfung — erst nachrüsten, wenn der Alltag sie vermisst.

---

## 5. Geräteausleihe (Hardware)

- **Verwaltung** im Medienkatalog, Bereich „Geräte“ (kein eigener Menüpunkt —
  ausgebucht wird ohnehin an der Theke): anlegen (Barcode zwingend mit `G-`-Präfix,
  sonst findet der Scan an der Theke das Gerät nicht), Liste mit aktuellem Ausleiher,
  Zubehör- und Stammdaten-Pflege, Defekt-Schalter (`ist_ausleihbar`).
- **Checklisten-Zwang an der Theke:** Trägt ein Gerät Zubehör (kommaseparierte Liste),
  unterbricht der Scan mit einem Bestätigungs-Dialog, der jedes Teil nennt —
  bei Ausleihe UND Rückgabe. Erst „Alles vollständig“ schickt den Scan mit
  Bestätigung erneut; Abbrechen bucht nichts.
- **Fristen:** „Leihfrist Geräte“ (`frist_geraete_tage`, Vorgabe 14 Tage), auf das Tagesende in
  der Schul-Zeitzone normalisiert wie Buch-Fristen; im Ferien-Leseclub wie ein Buch bis zu dessen Datum. Eine Verlängerung rechnet mit derselben Leihfrist (§2.1). Lehrkräfte leihen Geräte
  als Dauerleihe mit der Jahresfrist wie beim Buch.
- **Zustands-Sperre:** Defekte (`ist_ausleihbar = false`) und ausgesonderte Geräte
  verweigern die Ausleihe an der Theke.
- **Sperren des Lesers:** derselbe Prüfweg wie beim Buch (§2.2). Die Hinweise lassen
  sich auch am Gerät übergehen; die Zubehör-Liste reicht das Übergehen weiter, und
  protokolliert wird erst mit der Ausleihe.
- Fehlendes Zubehör bei der Rückgabe: Das Personal bricht im Dialog ab.
- **Verlust oder Schaden:** „Verlust oder Schaden melden“ an der Gerätezeile der Leserakte
  beendet die Ausleihe. Das Gerät bleibt in der Geräteverwaltung und ist nicht ausleihbar:
  beschädigt steht es dort als defekt und lässt sich nach der Reparatur wieder freigeben,
  verloren steht es als verloren; taucht es wieder auf, holt _Wieder freigeben_ es in den Schrank
  zurück und storniert die Forderung „nicht zurückgegeben“ wie die Rückkehr eines Buchs
  (`repository.holeVerlorenesGeraetZurueck`, Eintrag im Logbuch). Die Forderung entsteht wie
  beim Buch mit dem eingetragenen Betrag, beim Kollegium nicht; bezahlt wird in der Akte. Auf den
  Bescheid des Landes kommt ein Gerät nicht.

---

## 6. Inventur-System

Die Inventur findet im laufenden Betrieb statt, ohne dass die Bibliothek zwingend schließen muss.

- **Session-basiert:** Jede Inventur erhält einen Bereich — die ganze Bibliothek, eine Signatur oder Fach und Klasse (im Code `scope`) — und läuft in einer eigenen Session (`inventur_sessions`). Eine Signatur, die es gibt, meint nur ihre Bücher („Eng“ nicht auch „Eng 3“); jede andere Eingabe meint alle, die so beginnen („LMF“). Das entscheidet der Beginn der Inventur und steht am Lauf (`scope_genau`). Mehrere Mitarbeiter können mit Handscannern parallel inventarisieren, ohne sich gegenseitig zu überschreiben. Ein Buch, das zu zwei zugleich offenen Läufen gehört (ein Band für die Jahrgänge 5 und 6), muss nur in einem gescannt werden; ein Lauf, der vor dem Beginn des anderen abgeschlossen war, zählt dafür nicht. Ein abgeschlossener Lauf, dessen Scans ein offener noch mitzählt, lässt sich erst nach dessen Abschluss löschen (409).
- **Fehlmengen-Ausbuchung:** Wird die Session beendet (`Finish`), vergleicht das System alle gescannten Exemplare mit dem theoretischen Bestand in diesem Bereich.
- **Erwartet ist, was seit dem Beginn im Regal stehen musste:** vorhanden und ausleihbar, nicht für eine Vormerkung im Abholfach, beim Beginn nicht verliehen und seitdem weder verliehen noch zurückgegeben, entsperrt, wieder aufgenommen oder neu angelegt (`repository.InventurBereich`, eine Bedingung für Zählung und Abschluss). Ein Buch beim Schüler kann niemand scannen, eins im Abholfach sucht niemand im Regal, auch keins, das niemand abgeholt hat und das noch dort liegt (§4.1); ein Buch, das erst während der Inventur ins Regal kam, beweist nicht gescannt keinen Verlust. Nicht erfasst ist ein Titel, dessen Signatur, Fach oder Jahrgang während der Inventur in den Bereich wechselt: Seine ungescannten Bücher bucht der Abschluss als Verlust, und sie stehen im Fehlbestandsbericht wie jedes übersehene Buch; ein Kreuz unter „Gefunden" oder ein Scan an der Theke holt sie zurück. Eine Liste der erwarteten Bücher beim Beginn, die den Fall schlösse, ist bewusst nicht gebaut: Er braucht eine solche Änderung genau während der Inventur, und der Bericht fängt ihn auf.
- Fehlende erwartete Exemplare erhalten automatisch den Status `VERLUST`. Fortschritt („gefunden / erwartet") und Rückfrage vor dem Abschluss zählt der Server nach derselben Bedingung (`ZaehleStand`); die Rückfrage nennt die Zahl, die der Abschluss bucht. Ein gescanntes Buch, das der Abschluss nicht erwartet (gesperrt, verliehen), zählt nicht als gefunden.
- **Fehlbestandsbericht:** Der Abschluss schreibt seine Verluste mit (`inventur_verluste`), als Liste zum Nachsuchen. Kommt ein Buch zurück, über „Gefunden“ im Bericht, an der Theke, beim Nachbuchen oder in der Buchakte, steht es dort als gefunden (`repository.verbucheRueckkehr`).
- **Verliehenes Buch im Regal:** Der Scan bucht es zurück wie die Theke, über denselben Dienst (`AusleihDienst.NimmZurueck`: Ausleihe beenden, Vormerkung bedienen, Protokoll, Meldung an die Arbeitsplätze). Ist der Titel vorgemerkt, sagt die Karte „ins Abholfach legen"; einen Alarm, der das Scanfeld sperrt wie an der Theke, gibt es hier nicht, weil der nächste Scan schon eintrifft. Wer an der Theke nicht zurücknehmen darf (`perform_actions`), bekommt nur den Hinweis.

---

## 7. Bestellwesen und Wareneingang

Die Software verwaltet Bedarfe und Lieferungen:

- **Bestellbedarf:** Ein Schulbuch steht auf der Liste, wenn sein Bestand nicht für die Kinder reicht,
  die es im nächsten Schuljahr brauchen; die Menge ist der Unterschied (`fehlen`), und das Plus der
  Zeile legt genau sie in den Warenkorb. Eine feste Schwelle oder Reserve gibt es nicht. **Bedarf:**
  Welcher Jahrgang ein Buch braucht, zeigen die Ausleihen dieses Schuljahres, offen oder zurückgegeben;
  das Schuljahr einer Ausleihe ist das ihrer Frist, so zählt der Büchertausch im Juni die alten Bücher
  weiter und die neuen erst im nächsten Schuljahr. Ein Mehrjahresband zählt, solange das Kind in seiner
  Spanne ist. Je Jahrgang gilt im nächsten Schuljahr derselbe Anteil wie heute, gerechnet auf die
  Kinder, die aus dem Jahrgang darunter nachrücken (ohne Abschlussklassen, `AbschlussklasseSQL`); hat
  der Jahrgang darunter kein Kind (Jahrgang 5), gilt die Zahl von heute. So zählt ein Buch für einen
  Zweig oder ein Wahlfach mit seinem Anteil; ein neues Lehrwerk kommt erst nach seiner ersten Ausgabe
  in die Rechnung, es wird ohnehin in genügender Zahl bestellt. **Bestand:** alle nicht ausgesonderten
  Exemplare, auch verliehene und bestellte; gezählt werden nur Lernmittel. Die Antwort von
  `GET /api/bestellungen` trägt neben den Zeilen die Zahl der aktiven Kinder (`kinder`), der Kinder mit
  einem Schulbuch in diesem Schuljahr (`kinder_mit_schulbuch`) und `ausgeschaltet`; daran unterscheidet
  die Seite „Kein Schulbuch fehlt“ von „Noch keine Grundlage“ und „Bestellbedarf ausgeschaltet“, und
  der Kopf nennt, mit wie vielen Kindern gerechnet wurde, denn ohne Ausgabe über das Programm ist der
  Bedarf zu niedrig. Auflagen desselben Werks bilden eine Zeile, gezeigt wird die neueste, weil sie
  bestellt wird (§13). Die Bestellliste als PDF liest dieselbe Quelle (`bestellbedarfMitEinstellungen`).
  Die Liste lädt beim Öffnen und auf das Signal `bestellstand` neu, das schon vor der Bestellmail
  hinausgeht: Was ein anderer Platz bestellt, verlässt den gemeinsamen Warenkorb, und auf dem alten
  Stand stünde es hier wieder als fehlend da.
  Belegt: `internal/repository/bestellbedarf_schuelerzahl_pg_test.go`,
  `internal/api/bestellung/bestellbedarf_test.go`, `internal/api/bestellung/bestellbedarf_pdf_pg_test.go`,
  `BedarfZeile.test.js`, `BestellEntwurf.test.js`, `frontend/e2e/auflagen-bestellbedarf.spec.js`.
- **Warenkorb:** Die Bücherei hat einen Warenkorb, den alle teilen, die Bestellungen verwalten dürfen
  (`create_orders`); er liegt auf dem Server (`GET`/`POST /api/warenkorb`,
  `PATCH`/`DELETE /api/warenkorb/{id}`, Tabelle `warenkorb`). Ein Titel steht darin höchstens einmal:
  Ein zweites Hineinlegen zählt die Menge dazu, höchstens 200 Exemplare je Titel wie in der Bestellung;
  Topf und ein schon erfasster Preis bleiben. Der DNB-Ladenpreis füllt nur einen leeren Preis, auch
  wenn er später ankommt. Jede Änderung meldet sich den übrigen
  Fenstern (`warenkorb`); ändern zwei Plätze dieselbe Zeile zugleich, gilt die letzte Änderung. Eine
  Bestellung nimmt ihre Titel in ihrer Transaktion heraus, scheitert sie, bleiben sie liegen. Bestellt
  wird nur, was so im Warenkorb liegt: Hat ein anderer Platz einen Titel inzwischen bestellt,
  herausgenommen oder Menge oder Topf geändert, weist der Server die Bestellung ab (409), nichts geht
  an den Händler, und das Fenster lädt den Warenkorb neu. Gehen Bestellungen für mehrere Töpfe hinaus,
  nennt eine Meldung am Ende, was aus jeder geworden ist. Vor dem Bestellen wartet das Fenster, bis seine Änderungen
  angekommen sind; scheitert eine, bestellt es nicht und zeigt wieder den Stand des Servers. Solange
  eine Änderung unterwegs ist, fragt der Browser vor dem Neuladen oder Schließen nach. Ein
  gelöschter Titel nimmt seine Zeile mit; beim Zusammenführen zweier Titel zählt die Zeile der Quelle
  wie ein zweites Hineinlegen beim Ziel und meldet sich ebenso. Das Fenster des Bestellwesens zeigt ihn beim Öffnen und auf
  die Signale `warenkorb` und `bestellstand`; er überdauert Neuladen, Abmelden und den Wechsel des
  Arbeitsplatzes. Lieferant und der Haken „Barcodes mitschicken“ gehören dem Fenster. Belegt:
  `internal/api/bestellung/warenkorb_pg_test.go`, `internal/repository/warenkorb_pg_test.go`,
  `internal/api/katalog/titel_zusammenfuehren_signal_pg_test.go`,
  `frontend/src/lib/stores/warenkorb.test.js`, `frontend/src/lib/stores/bestellStore.test.js`.
- **Scannen beim Bestellen:** Ein Scan der ISBN legt das Buch gleich auf die Karte vor dem Warenkorb, mit
  Handscanner und Kamera; zu prüfen bleiben Signatur, Art und Menge. Kennen Katalog und DNB das Buch, gilt
  der Titel des Katalogs. Bei mehreren Ausgaben und bei einem Etikett statt der ISBN bleibt die Trefferliste
  stehen: Zu einer Etikettnummer nennt die DNB fremde Bücher, und übernommen stünde eines davon im Katalog.
  Solange die Karte offen ist, zählt kein weiterer Scan; ihr Buch wäre fort, ohne im Warenkorb zu stehen.
  Belegt: `frontend/src/lib/components/bestellungen/scanTreffer.test.js`,
  `frontend/src/lib/components/bestellungen/BestellSuche.scan.test.js`, `frontend/e2e/scan-ohne-feld.spec.js`.
- **Barcodes mitschicken:** Ein Haken je Bestellung, keiner am einzelnen Buch. Vorbelegt ist er nur
  beim Hauptlieferanten, weil er die Bücher selbst beklebt; wer bei einem anderen Händler Etiketten
  mitschicken will, setzt ihn von Hand. Eine Wahl von Hand gilt für diesen Lieferanten, bis die
  Bestellung durch ist. Ohne den Haken geht nur die Bestellung hinaus; die Exemplare entstehen
  trotzdem mit Nummer, und ihre Etiketten druckt die Schule. Belegt:
  `frontend/src/lib/stores/bestellStore.test.js`, `BestellZusammenfassung.test.js`.
- **Eine Bestellung = ein Topf:** Jede Bestellung trägt, aus welchen Mitteln sie bezahlt wird — Lernmittelfreiheit (Land), Schülerbücherei (Schulträger) oder Spende (ohne Topf, etwa Geld des Fördervereins; Migration 182). Der Händler gewährt darauf verschiedene Nachlässe, und die Rechnungen gehen getrennte Wege; beide gehen an die Schule (Auskunft der EDV-Servicestelle für Schulbibliotheken, 10.09.2026). Der Warenkorb gruppiert seine Positionen nach dem Vorschlag aus `ist_lernmittel`, eine Position lässt sich in jeden anderen Topf schieben (falsch gekennzeichneter Titel, Spende), und „Bestellung auslösen" erzeugt je Gruppe eine Bestellung an denselben Händler, je mit eigener Mail und eigenem Anschreiben. Vorher fragt ein Fenster mit Lieferant, Exemplaren, Summe und der Adresse, an die die Mail geht, denn sie lässt sich nicht zurückholen; hinaus geht nur, was es zeigte. Es nennt Adresse, Topf, Exemplare und Summe in Zeilen, bei mehreren Töpfen Exemplare und Summe je Topf. Haben Titel keinen Preis, steht ihre Zahl neben der Summe, im Fenster und unter „Gesamt“, denn sie zählen darin als 0,00 € (`ohnePreisSatz`). Unter Einstellungen › Bestellwesen lässt es sich abschalten („Vor dem Senden fragen“, Vorgabe an); dann sendet der Knopf sofort, was nach dem Abgleich im Warenkorb steht. Hat ein anderer Platz den geteilten Warenkorb geändert, solange es offen war, und sei es nur ein Titel, den es nicht nennt, geht nichts hinaus, und die Snackbar sagt „Nicht gesendet, der Warenkorb hat sich inzwischen geändert“. Die Snackbar danach nennt je Topf, was der Server meldet, und die reservierten Barcodes; gingen mehrere Bestellungen hinaus, steht vorn ihre Gesamtzahl („30 Exemplare bestellt.“), denn sonst hält man die Zahl des ersten Topfs für die der ganzen Bestellung (`frontend/src/lib/components/bestellungen/bestellMeldung.js`). Eine Spende gilt beim Händler, auf dem Etikett und beim Ersatz wie die Schülerbücherei (`mitteltopf.WieSchuelerbuecherei`): dieselbe Kundennummer, die Rechnung an die Schule, derselbe Eigentumsvermerk und kein Bescheid; eigen sind ihr Vermerk und ihre Liste im Zugangs- und im Abgangsbuch. Der Vermerk steht in der Betreffzeile und im Text des Anschreibens (`internal/pkg/mitteltopf`) und in der Händler-Mail (Platzhalter `{{.Mittel}}`; fehlt er in der Vorlage, setzt der Versand den Vermerk vor den Gruß). Die Händler-Mail beginnt mit einem Kasten aus Topf und Geldquelle, Nachlass, Anzahl der Titel und Exemplare und der Kundennummer mit der Bitte, die Rechnung mit diesem Vermerk auszustellen; sie endet mit dem Namen der Schule (Platzhalter `{{.Schule}}`, Migration 217) und geht als Text und als HTML hinaus (`service.SetzeKasten`). Wie der Händler an die Etiketten kommt, sagen Mail und Anschreiben nach derselben Entscheidung (`etikettenWeg`): Der Bogen liegt bei, sie stehen hinter dem Link, oder es gibt keine, dann fällt kein Wort davon (Migration 218). Ihr Betreff nennt den Nachlass hinter dem Topf (Platzhalter `{{.Nachlass}}`, Migration 213; fehlt er in der Vorlage, hängt der Versand ihn an), ebenso das Anschreiben und die Seite hinter dem Link. Ein Lieferant kann eine zweite Kundennummer für die Schülerbücherei führen; sie gilt auch für die Spende. Ebenso trägt er je Topf einen Nachlass in Prozent (Buchpreisbindungsgesetz § 7 Abs. 2 und 3): einen für die Lernmittelfreiheit (vorbelegt 12) und einen für Schülerbücherei und Spende (vorbelegt 10; Migration 212). Getippt wird der Ladenpreis; die Position behält ihn. Der Einkaufspreis eines Exemplars ist der Ladenpreis nach Abzug, auf den Cent gerundet (`betrag.Cent.NachNachlass`); die Summe der Bestellung ist die ihrer Zeilen, je Zeile Menge mal Ladenpreis nach Abzug, einmal auf den Cent gerundet (`betrag.Cent.ZeileNachNachlass`). So rechnet eine Rechnung ihre Zeilen (EN 16931, Regeln BR-DEC-23 und BR-CO-10: der Zeilenbetrag mit höchstens zwei Nachkommastellen, die Summe gleich der der Zeilen), und so rechnete die bisherige Bibliothekssoftware ihre Bestellsumme (Migration 215). Die Bestellung hält ihren Satz fest (`bestellungen_verlauf.nachlass`); Bestellungen von vor dem Nachlass tragen keinen und behalten ihre Beträge. Warenkorb und Zusammenfassung nennen je Topf den Satz des gewählten Lieferanten und die Summe danach, „Gesamt“ zählt diese Summen. Welcher Topf welchen Satz nimmt, sagt nur der Server (`nachlass_je_topf` in der Liste der Lieferanten und im Kopf des Bestelldetails, aus `Lieferant.NachlassJeTopf`); gerundet wird in der Oberfläche wie im Server (`frontend/src/lib/components/bestellungen/nachlass.js`, dieselben Fälle in `internal/pkg/betrag/testdata/nachlass.json`). Im Wareneingang steht hinter dem Händler der Topf, denn ein gemischter Warenkorb ergibt zwei Bestellungen beim selben Händler am selben Tag. Alt-Bestellungen sind zugeordnet, wo es aus den Positionen eindeutig war; gemischte stehen als „ohne Zuordnung". Im Fenster der Bestellsuche wählt man die Art des Buchs, Bibliothek oder Lernmittel, wie in der Titelmaske; daraus folgt der vorgeschlagene Topf. Führt die DNB ein Buch als Schulbuch, das noch nie bestellt war, ist Lernmittel vorgewählt (`lernmittel_vorschlag` der Bestellsuche); am Titel steht es erst mit „In den Warenkorb“, sonst stünde jede abgebrochene Auswahl als Schulbuch im Portal. Als Schulbuch zählt ein Satz mit der Sachgruppe S, dessen Warengruppe des Buchhandels, wenn er eine nennt, die der Schulbücher ist (81): Die Sachgruppe allein tragen auch Lernhilfen, Lektüreschlüssel und Lehrerbände (`internal/katalogdienste/dnb_schulbuch.go`; gemessen am 22.12.2026 an Sätzen der DNB ab 2018: vorgewählt bei 430 von 544 Titeln aus Schulbuchreihen, bei 3 von 283 Lernhilfen und bei keinem von 246 anderen; die Sachgruppe allein träfe 250 der Lernhilfen). _Titel anlegen_ wählt nach der ISBN-Abfrage ebenso vor (`lernmittelVorschlag` von `GET /api/lookup/{isbn}`), solange niemand die Art gewählt hat; weil sie dort unter dem Rand des Fensters steht und ein Lernmittel ohne Signatur speichert, sagt ein Satz unter der ISBN, dass vorgewählt ist. Wer auf _Speichern_ klickt, bevor die DNB antwortet, speichert die Art, die dasteht; fehlt Titel oder Signatur oder lehnt der Server ab, ist nichts gespeichert, und die Vorauswahl bleibt. Der Topf einer bestehenden Bestellung lässt sich im Bestelldetail mit Pflicht-Grund korrigieren (`PUT /api/bestellungen/{id}/mittel`, protokolliert im Verwaltungsprotokoll mit Topf, Kundennummer und Nachlass vorher und nachher); mit dem Topf wechseln Kundennummer und Nachlass des Lieferanten für den neuen Topf, und Einkaufspreise und Summe werden neu gerechnet. Der Dialog nennt je Topf den Satz, den die Bestellung bekäme (`nachlass_je_topf` im Kopf des Bestelldetails); einer Bestellung von vor dem Nachlass fehlt er, und der Dialog sagt, dass Summe und Nachlass bleiben. Die Mail, die beim Händler ist, ändert sich dadurch nicht; mit dem Haken „Händler per Mail informieren“ bekommt er eine kurze Mail mit neuem Topf, Nachlass und Kundennummer (`service.TopfwechselMail`). Ändert der Wechsel den Eigentumsvermerk auf den Etiketten, nennt sie die neuen: Wartet die Bestellung auf die Bestätigung über ihren Link, zeigt der Link sie schon, und die Mail verweist auf den zuletzt verschickten („Neuen Link erzeugen“ macht den aus der Bestellmail ungültig), damit der Händler weiter dort bestätigt; sonst hängen die neuen Bögen an, in den Formaten der Bestellmail (`ladeNeueEtiketten`). Den Haken nimmt die Tür nur bei einer Bestellung an, deren Mail hinausging (`per_mail_hinaus`: nicht aus der Übernahme, kein gescheiterter Versand). Scheitert die Mail, bleibt die Änderung, und die Antwort sagt es (`haendler_informiert`). Belegt: `internal/api/bestellung/bestellung_mittel_pg_test.go`, `internal/api/bestellung/bestellsuche_pg_test.go` (Vorschlag „Lernmittel“), `internal/api/bestellung/bestellung_topfmail_pg_test.go`, `internal/service/bestellmail_nachlass_test.go`, `internal/service/bestellmail_gruss_test.go`, `internal/service/bestellmail_etiketten_test.go`, `internal/api/bestellung/bestellmail_anhaenge_test.go`, `internal/db/haendlermail_nachlass_migration_pg_test.go`, `internal/db/haendlermail_schule_migration_pg_test.go`, `internal/db/haendlermail_bogen_migration_pg_test.go`, `internal/service/bestellung_nachlass_pg_test.go`, `internal/api/bestellung/lieferant_nachlass_pg_test.go`, `internal/api/bestellung/bestellanschreiben_test.go` (Inhaltsstrom des Anschreibens), `internal/db/bestellung_mittel_nachtrag_pg_test.go`, `internal/api/bestellung/bestellung_mittel_korrektur_pg_test.go`.
- **Was der Leitfaden Lernmittelfreiheit zur Bestellung sagt:** Die Schule vermerkt schon auf der Bestellung, ob sie Lernmittel oder Bücher der Schülerbücherei kauft (9.4.3), denn den Nachlass für Lernmittel gibt es nur auf Sammelbestellungen von Büchern, die im Eigentum des Landes bleiben (9.4.2). Unterlagen zur Rechnung sind zehn, zur Lieferung sechs Jahre aufzubewahren (10.4). Eine Vereinbarung, einen Teil der Mittel für Lehrmittel auszugeben (13), gibt es für diese Schule nicht; wer eine Position in einen anderen Topf schiebt, berichtigt nur die Zuordnung.
- **Exemplare entstehen beim BESTELLEN, nicht beim Eintreffen:** Mit dem Absenden legt das System die Exemplare samt Barcode-Nummern an und markiert sie als „Im Zulauf". Nur so kann der Barcodebogen mit der Bestellung mitgehen. Der Wareneingang bucht diese Exemplare später frei — er erzeugt sie nicht. Einbuchen verlangt das Recht „Lieferungen einbuchen“ (`receive_deliveries`, `POST /api/bestellungen/bulk-receive`). Ab Werk hat es, wer Bestellungen verwalten darf (`create_orders`); getrennt vergeben bucht ein, wer das Paket auspackt, ohne bei Händlern zu bestellen. Nach dem Einbuchen bleibt der Wareneingang offen, für die nächste Lieferung; die Meldung bietet „Etiketten drucken“ an.
- **Hauptlieferant** (Lieferantenverwaltung, ein Schalter; höchstens ein Händler, die Datenbank erzwingt es): Er ist im Bestellformular vorausgewählt, beklebt die Bücher selbst und bekommt statt der reinen Bestellmail einen Link (nächster Punkt). Seine Exemplare entstehen als etikettiert und stehen nicht auf der Nachdruck-Liste, solange der Haken „Barcodes mitschicken“ gesetzt ist. Ein Merkmal statt drei Schaltern, weil alle drei Folgen denselben Händler beschreiben (`IstHauptlieferant` in `internal/repository/lieferant.go`). Wird ein anderer Händler Hauptlieferant, ist der bisherige ein gewöhnlicher; alle anderen Lieferanten bekommen nur die Bestellmail.
- **Bestätigungs-Link an den Hauptlieferanten:** Mit der Bestellmail kommt ein Link auf eine Seite
  ohne Anmeldung, auf der der Lieferant die Etiketten dieser Bestellung klein oder groß druckt (wie im
  Mailanhang) und die Bestellung **einmalig** bestätigt. Die Bestätigung kommt ohne Mail an:
  Bestellhistorie, geöffnete Bestellung und Wareneingang zeigen denselben Chip (`BestellStandChip`):
  „Mail nicht versendet“, „Bestätigt“ mit Tag, „Wartet auf Händler“ oder „Noch nicht bestätigt“; der
  Altbestand ohne Bestellung trägt keinen. „Noch nicht bestätigt“ steht an einer Bestellung, deren Mail
  scheiterte und aus der trotzdem ein Exemplar eintraf, und an einer, deren Mail ohne öffentliche
  Adresse ohne Link hinausging: Der Händler hat den Link nie bekommen, also
  zählt sie im Kopf der Bestellhistorie nicht zu den wartenden (`sqlBestelllinkNichtErhalten`). Bestätigt der Händler oder trägt die Bibliothek die Zusage nach, wechselt der Stand in
  allen offenen Fenstern von selbst, ohne Meldung, und ein Bildschirmleser liest den Wechsel vor (WCAG
  4.1.3); was bei unterbrochener Leitung geschah, holt das Fenster beim Wiederaufbau nach, ein
  gescheitertes Holen nach höchstens 15 Sekunden. Ebenso nach „Erneut senden“.
- **Bestellmail nicht versendet:** Scheitert die Mail an den Lieferanten oder fehlt der Mailserver, ist
  die Bestellung trotzdem gespeichert; die Bestellhistorie nennt „Mail nicht versendet“, die Bestellung
  den letzten Versuch und den Knopf „Erneut senden“ (`create_orders`). Der erneute Versand schickt
  dieselbe Mail aus der gespeicherten Bestellung an die heutige Adresse des Lieferanten; Betreff, Text
  und Dateinamen der Anlagen nennen weiter den Tag der Bestellung. Mit Bestätigungsschritt bekommt sie einen neuen Link, der alte wird ungültig; ohne öffentliche Adresse geht
  sie ohne Link, und an der Bestellung steht keiner mehr als gültig. Ohne den Vermerk lässt sich
  nichts erneut senden, damit keine Bestellung doppelt beim Händler ankommt. Der Vermerk gilt, bis der
  Händler bestätigt, die Bibliothek seine Zusage nachträgt oder ein Exemplar aus der Bestellung den
  Wareneingang durchläuft; dass der Link in der gescheiterten Mail stand, nennt die Bestellung auch nach
  der Lieferung. Hat der Händler auf anderem Weg bestellt, entfernt „Auf anderem Weg bestellt“ den
  Hinweis nach einer Rückfrage, ohne zu senden (entschieden am 07.10.2026; Protokoll), nur an
  Bestellungen ohne Bestätigungs-Link, mit Link wird die Zusage nachgetragen. Danach lässt sich die
  Bestellung nicht mehr aus dem Programm senden; die Rückfrage sagt das, ihr Fokus steht auf
  „Abbrechen“. „Gesamtanzahl Exemplare“ in der Mail ist die bestellte Menge, auch für Positionen ohne
  Vorab-Barcode.
  - _Klein:_ Bogen für vorgestanztes Etikettenmaterial. Der Lieferant **wählt das Bogenraster selbst** (Avery Zweckform L7160 3×7, Avery Zweckform 3475 3×8, Avery Zweckform 3650 4×13, HERMA 4609 / 4273 / 5052 4×14, HERMA 4610 / 4461 4×10, HERMA 4615 / 4464 3×8, HERMA 4677 3×7) — er druckt auf sein eigenes Material, und davon gibt es verschiedene. Gespeichert wird das gewählte Raster mit der Bestätigung; die Bestellhistorie nennt nur klein oder groß.
  - _Groß:_ Lernmittel-Etikett mit Ausleihtabelle, **vier Stück auf einem A4-Blatt** (2×2, mit Schnittlinien) — wird ausgeschnitten, nicht auf vorgestanztes Material gedruckt. Die Bestätigung erscheint automatisch in der Bestellhistorie und ist dort von einem manuellen Nachtrag aus der Bibliothek unterscheidbar. Voraussetzung ist die **Öffentliche Adresse** in den Einstellungen — fehlt sie, geht die Bestellung ohne Link raus; an ihr steht dann, dass keiner unterwegs ist, und dort entsteht er, sobald die Adresse eingetragen ist. Sicherheitszuschnitt: 256-Bit-Token, in der Datenbank nur als Hash, 21 Tage gültig (Vorgabe; einstellbar unter Bestellwesen, `bestelllink_gueltigkeit_tage`, ein laufender Link behält sein Ablaufdatum), jederzeit durch einen neuen ersetzbar (der alte stirbt dabei). Details in [SECURITY.md](SECURITY.md).
- **Historie zeigt die neuesten 200 Bestellungen** (Grenze serverseitig, max. 500). Die Kennzahlen im Kopf rechnet der Server (`/api/bestellhistorie/uebersicht`), nicht die gekürzte Liste, damit aus einer Teilsumme keine vermeintliche Gesamtsumme wird. Die **Ausgaben** (ohne Preiserfassung: die bestellten Exemplare) gelten im **laufenden Kalenderjahr** und tragen die Jahreszahl; aufgeteilt wird auf die Töpfe, aus denen in diesem Jahr bestellt wurde. Das Geld der Töpfe gilt je Haushaltsjahr, und Haushaltsjahr ist das Kalenderjahr (§ 2 Abs. 2 Hessische Landeshaushaltsordnung); die Grenzen sind die des Jahresberichts, in der Zeitzone der Schule. Frühere Jahre zeigt der Jahresbericht. Die wartenden Bestätigungen und die Zahl, an der die Liste erkennt, dass sie gekürzt ist, zählen alle Bestellungen. Eine Bestellung, deren Mail nicht rausging, zählt nicht zu den wartenden, sondern für sich (`mails_gescheitert`), wie der Chip ihrer Zeile: Der Händler kennt sie nicht. Ohne die Grenze lieferte die Historie auf einer gewachsenen Datenbank 2,45 MB in 3,9 Sekunden, mit ihr 0,10 MB in 0,17 Sekunden.
- **Nach Topf getrennt:** Der Bestellbericht (`GET /api/bestellhistorie/bericht`) steht in Blöcken — Lernmittelfreiheit (Land), Schülerbücherei (Schulträger), Spende (ohne Topf), zuletzt die Alt-Bestellungen ohne Zuordnung —, je mit eigener Summe und der Gesamtsumme darunter; `mittel=` beschränkt ihn auf einen Topf, und die Überschrift nennt ihn. Mit Preisen nennt jede Zeile Einzelpreis, Nachlass der Bestellung und den Betrag danach, je Zeile gerundet wie die Summe, sodass die Spalte in der Summe aufgeht; eine Bestellung von vor dem Nachlass trägt einen Strich. Eine Bestellung aus der Übernahme trägt die Summe der bisherigen Bibliothekssoftware. Nennt ihr Dokument für alle Zeilen denselben Rabatt in ganzen Prozent und ergeben die Zeilen damit, je Zeile gerundet, diese Summe, trägt sie wie eine Bestellung aus dem Programm Ladenpreis und Nachlass; der Server trägt beides beim Start nach (`altsoftware.TrageBestellpreiseNach`, belegt in `internal/altsoftware/bestellpreise_pg_test.go`), nicht aber in einer Zeile, die seit der Übernahme geändert wurde. Sonst trägt sie je Zeile den Preis eines Exemplars nach Rabatt, und die Spalte kann um bis zu einen halben Cent je Buch von der Summe abweichen. Die Historie filtert serverseitig nach Topf (`GET /api/bestellhistorie?mittel=land|schultraeger|spende`), ein unbekannter Wert ist 400; einen Filter für Bestellungen ohne Topf gibt es nicht, jede Bestellung wird mit Topf angelegt. `/api/bestellhistorie/uebersicht` liefert die Kennzahlen zusätzlich je Topf (immer alle vier, auch mit Null); der Kopf der Historie zeigt sie, sobald mehr als ein Topf Bestellungen hat. Bericht und Historie lesen den Parameter über dieselbe Stelle (`internal/repository/mittel_filter.go`).
- **Preis laut Rechnung:** Den Ladenpreis einer Position ändert, wer bestellen darf, jederzeit nach der Bestellung (`PUT /api/bestellungen/{id}/positionen/{position_id}/einzelpreis`, „Preis ändern" in der Bestellung). Mit ihm ändern sich in einer Transaktion (`repository.AenderePositionspreis`) der Einkaufspreis der Exemplare dieses Titels aus der Bestellung (der Ladenpreis nach dem Nachlass der Bestellung), die Summe der Bestellung und der Listenpreis des Titels, der Neupreis für Ersatz ist; ein Preis von null lässt den Listenpreis stehen. Unter dem Ladenpreis nennt der Dialog den Preis je Exemplar nach dem Nachlass der Bestellung. Eine Bestellung aus der Übernahme, deren Dokument keinen eindeutigen Satz nennt (`herkunft` gesetzt, `nachlass` leer), trägt die Preise nach Rabatt und die Summe ihres Dokuments: Dort heißt das Feld „Preis je Exemplar“, der Listenpreis bleibt, und die Summe ändert sich um die Zeile (Menge mal Unterschied), denn neu gerechnet wiche sie in jeder Zeile ab, deren Preis je Buch gerundet ist. Der Eintrag `BESTELLPREIS_GEAENDERT` im Protokoll nennt alten und neuen Preis und, wenn er sich ändert, den Listenpreis davor. Anlass: Der Preis beim Bestellen stammt oft vom Fachbereich und ist manchmal veraltet, und der Händler rechnet mit dem neuen Preis ab. Beim Bestellen aus dem Warenkorb wird der Ladenpreis zum Listenpreis eines Titels, der keinen hat (`repository.ErgaenzeListenpreise`); ein erfasster bleibt, auch 0.
- **Preise sind optional:** Ist „Preise erfassen" aus, arbeitet das ganze Bestellwesen ohne Geldbeträge — kein Preisfeld, keine Betragsspalten, Berichte zählen Exemplare statt Euro zu summieren.

---

## 8. LUSD-Synchronisation & Datenschutz (DSGVO)

### 8.1. Der LUSD-Import

Die LUSD ist das führende System für Schülerdaten; der Import überschreibt Namen, Klassen und
LUSD-IDs. Wie er Schüler ohne Schüler-ID wiedererkennt (drei Stufen, die die Datei bestimmt),
welche Dateien und Kopfzeilen er liest, wie er Umbenennungen paart und wie zwei Datensätze von
Hand zusammengeführt werden (`merge_students`), steht in [LUSD.md](LUSD.md) §1 bis §5. Hier steht,
was dort fehlt:

- In der Stufe Name + Geburtsdatum ist das Datum in jeder Zeile Pflicht; fehlt es, bricht der
  Import ab, statt still zu überspringen. Bestandsschüler ohne Geburtsdatum gleicht er über den
  Namen ab: Trägt ihn keine Zeile oder nur eine jenseits eines Klassensprungs, wird der Schüler
  Ehemaliger; eine Handanlage und wer über den Namen allein nicht zu entscheiden ist, bleiben stehen
  („nicht abgleichbar“). Im ID-Modus übernimmt der Import Bestandsschüler ohne ID (Handanlage und
  Übernahme aus der bisherigen Bibliothekssoftware, `lusd_id='altsoftware:…'`) über Name und Geburtsdatum, statt sie zu verdoppeln.
  Die Marke ist keine LUSD-ID: Akte, Suche und Auskunft zeigen sie nicht, die Akte lässt die
  richtige nachtragen, und beim Zusammenführen geht eine LUSD-ID vor (`repository.sqlLUSDID`).
  Blätter ohne Kopfzeile (Deckblatt) überspringt er, die Spaltenfolge darf je Blatt abweichen.
- **Klassen-Vokabular:** Jede Klasse steht genau einmal in `klassen`; Schüler, Bücherlisten,
  Klassenleitungen und LMF-Termine verweisen darauf, Schreibvarianten („5 a“, „05A“) laufen per
  Trigger auf denselben Eintrag. Die Anzeigeform ist fest: Jahrgang zweistellig, Rest groß
  („05F1“); Sonderwerte (`lehrer` als Handapparat-Entleiher, `ABG` für einen Ehemaligen aus der
  bisherigen Bibliothekssoftware, dessen letzte Klasse nicht bekannt ist) und Kursnamen bleiben, wie
  sie sind. Die Klasse einer Klassensatz-Reservierung ist Freitext: Ein Tippfehler im Portal legt keine
  Klasse an, und eine Lehrkraft kann einen Kurs eintragen.
- **Handanlage:** Das Geburtsdatum ist Pflicht (Oberfläche und Tür), denn es ist die einzige
  Brücke zum späteren Import; ohne Datum entstünde ein Duplikat.
- **Klassenleitungen:** Nennt die Datei zu den Klassen die Lehrkraft, trägt der Import sie ein; er
  nimmt nur die Adresse eines aktiven Kontos der Schule, dessen Name als einziger passt, und ersetzt
  damit den Eintrag von Hand ([LUSD.md](LUSD.md) §6).
- **Kontaktdaten:** Anschriften und Eltern-Mails, soweit die Datei sie trägt, dienen ausschließlich
  Rechnung und Mahnung. Ein gefüllter Exportwert überschreibt den Bestand, ein leerer lässt ihn
  stehen; Handkorrekturen überleben den nächsten Import nicht (Entscheidung 02.09.2026).

### 8.2. DSGVO und Lösch-Routinen (Ehemalige)

- Fehlt ein Schüler im LUSD-Export, gehört er zu den **Ehemaligen** (`ist_abgaenger = true`), wenn
  ein früherer Export ihn bestätigt hat oder er aus der bisherigen Bibliothekssoftware kam: Er ist weg. Nur von Hand Angelegte
  bleiben stehen ([LUSD.md](LUSD.md) §2). Ein Ehemaliger behält seine letzte Klasse, nach dem Import
  wie nach der Versetzung. „Abgänger“ heißen nur die Abschlussklassen, die noch da sind
  (Abgänger-Ansicht, §8.x); der Code sagt für beide „abgaenger“.
- **Karenzzeit und Sperre:** Ein Ehemaliger wird gesperrt, nicht sofort anonymisiert; der nächtliche
  Job anonymisiert ihn nach der Karenzzeit (`abgaenger_karenz_tage`, Vorgabe 90 Tage, 0 = sofort),
  sofern nichts offen ist. Uhr (`repository.sqlKarenzUhr`), Gründe der Sperre und warum 90 Tage:
  [LUSD.md](LUSD.md) §4. Die
  Sperre lässt sich in der Akte aufheben (§2.2); ein späterer Import sperrt den Ehemaligen nicht
  wieder, denn er behandelt nur aktive Schüler als neue Ehemalige (`sammleAbgaenger`), und die
  Karenz läuft unabhängig von der Sperre weiter. Die endgültige Löschung ab dem 30. Januar des
  Folgejahres trifft nur anonymisierte Datensätze; im Cron läuft die Anonymisierung deshalb vor der
  Löschung (`fuehreNaechtlicheDSGVOAus`).
- **Was die Anonymisierung leert** (Stammdaten, Foto, Ausweisnummer → `ANON-…`, die Spuren in den
  Neben-Tabellen) und die übrigen Lösch-Läufe stehen in [SECURITY.md](SECURITY.md), „Automatisierte
  Löschroutinen“; eine `A-`-Nummer bleibt als bloße Zahl ohne Person gesperrt (§12).
- **Kollegen** (entschieden): Durch die LUSD kommen nur Schüler; wer das Kollegium
  verlässt, wird in der Akte von Hand als ehemalig markiert („Als ehemalig markieren“, Recht „Leser
  bearbeiten“) und ebenso zurückgesetzt („Wieder aktiv setzen“). Er steht danach mit dem Jahr unter
  „Ehemalige“. Seine Bücher bleiben eingetragen, gesperrt und gemahnt wird er weiter nicht, und
  anonymisiert wird er nicht von selbst: Er bleibt, bis ihn jemand löscht.
- **Der Zugang folgt dem Abgang:** Wer als ehemalig markiert ist, hat keinen offenen Zugang. Das
  Markieren setzt das Konto auf inaktiv und beendet seine Sitzungen; „Wieder aktiv setzen“ öffnet es,
  wenn das Markieren es geschlossen hatte (`benutzer.mit_abgang_deaktiviert`), ein schon vorher
  inaktives bleibt zu. Solange die Person ehemalig ist, öffnet auch Benutzer & Rechte das Konto nicht,
  und ein neues entsteht über die Schul-E-Mail nicht. Hat jemand einen Zugang, gilt für beides die
  Regel des Löschens: nur mit „Benutzer & Rechte verwalten“, ein Admin-Konto nur durch einen Admin,
  der eigene Eintrag nie.
- **Keine Liste der Klasse an Ehemalige:** Ist die Klassenleitung als ehemalig markiert, hat die Klasse
  keine, bis jemand anderes eingetragen ist: Mahnliste und Kontoauszüge gehen für sie nicht hinaus, unter
  Einstellungen → Klassenleitungen fehlt sie, und die Selbstprüfung nennt sie. Gespeichert bleibt die
  Zuordnung, damit „Wieder aktiv setzen“ sie zurückgibt. Erkannt wird die Person an der Adresse ihres
  Kontos (`adresseEinesEhemaligenSQL`); eine eingetragene Adresse, die zu keinem Konto gehört, bekommt
  weiter Post. Dieselbe Prüfung gilt für die Adresse, die im Versanddialog statt der Klassenleitung
  genannt wird: Gehört sie einem Ehemaligen, geht nichts hinaus, und die Tür sagt den Grund (409).
- **Papierkorb:** Löschen in der Akte (Recht „Leser löschen“; bei einem Kollegen mit Zugang zu „Mein
  Portal“ zusätzlich „Benutzer & Rechte verwalten“, für ein Admin-Konto ein Admin) legt den Leser in
  den Papierkorb; Ausleihhistorie und Name bleiben für ein Zurückholen. Nach 180 Tagen löscht ihn der
  nächtliche Lauf endgültig, einen Schüler in derselben Nacht vorher anonymisiert; offene Ausleihen
  und unbezahlte Forderungen halten beides. Eine Schadensmeldung aus einer Akte, die beim Löschen noch
  offen stand, legt an ihn keine Forderung an (409); erst nach dem Zurückholen. Für einen Ehemaligen im Papierkorb läuft die Karenz weiter
  und kann früher enden; der Löschdialog sagt deshalb „bis zu 180 Tage“.
- **Ehemalige auf einmal löschen:** Unter „Ehemalige“ lassen sie sich ankreuzen und zusammen in den
  Papierkorb legen (`DELETE /api/schueler`). Wer noch Bücher oder Geräte hat, geht nur mit dem eigenen
  Kästchen der Rückfrage mit, und das verlangt zusätzlich „Leser endgültig löschen“
  (`manage_students_admin`, ab Werk Admin und Leitung): Jede offene Ausleihe wird dabei als Verlust
  gebucht wie mit „Verlust oder Schaden melden“, aber ohne Forderung (§14). Unbezahlte Forderungen
  halten das Löschen weiter auf; ein Aktiver mit Büchern bleibt, wie er ist.
- **Lesehistorie ist befristet** (entschieden am 29.09.2026): Eine zurückgegebene Ausleihe verliert
  ihren Leser nach der Frist, Schülerbücherei 1 Tag, Lernmittel 730 Tage, 0 = aus; Gründe, Quellen
  und Ausnahmen in [SECURITY.md](SECURITY.md), „Automatisierte Löschroutinen“. Schülerprofil und Titel-Historie zeigen ältere
  Ausleihen als „anonym“; ein später bemerkter Schaden an einem Buch der Bücherei lässt sich keinem
  Ausleiher mehr zuordnen. Dieselbe Frist der Schülerbücherei nimmt der Protokollzeile einer
  Vormerkung, die mit ihrem Titel gelöscht wurde, den Leser
  (`repository.praedikatLesehistorieVormerkspur`); die Zeile einer gelöschten Forderung behält ihn.

---

### 8.x Abgänger-Ansicht und Kontoauszug

Die Abgänger-Ansicht (`/abgaenger`) zeigt die **Abschlussklassen mit noch offenen Ausleihen**:
H-Zweig ab Jahrgang 9 (9H, auch das freiwillige 10H), R-Zweig ab 10, sonst ab 13 —
`repository.AbschlussklasseSQL`, dieselbe Regel, mit der die Versetzung Ehemalige markiert und
ihre Klassenleitungs-Zuordnung entfernt (Paar-Gate `TestAbgaengerliste_UndVersetzungSehenDieselbeMenge`,
Regel-Tabelle `TestAbschlussklasseSQL_Regel`). Eine Klasse, die mit keinem Jahrgang von 1 bis 13
beginnt (14A, eine Buchnummer im Feld Klasse, die Einführungsphase ET1 bis ET3), ist keine
Abschlussklasse: Die Versetzung lässt ihre Schüler stehen und nennt sie in der Vorschau. Sie sind noch an der Schule (`ist_abgaenger = false`)
und leihen weiter aus. Sichtbar ist die Liste in der **Saison 01.05.–31.07.** (fester Wert,
`internal/api/mahnwesen/abgaenger_fenster.go`; `Server.Uhr` nur für Tests): außerhalb antwortet `GET /api/abgaenger`
mit `fenster.offen = false` und leerer Liste, der Druck mit `404`, der Versand mit `409`. Je Klasse
lässt sich ein **Kontoauszug** drucken (`ladeAbgaengerKontoauszuege`) oder per Mail an die
Klassenleitung schicken (`POST /api/abgaenger/mail`); die Empfängeradresse kommt aus den
Klassenleitungen (§17, Einstellungen → Klassenleitungen), Klassen ohne Zuordnung werden im Versand-Dialog als „keine E-Mail"
markiert, statt still übersprungen zu werden.

Wer weg ist (`ist_abgaenger = true`: laut LUSD, durch die Versetzung oder als Kollege von Hand
markiert), steht in der Leserdatei unter „Ehemalige" (`GET /api/schueler?status=ehemalige`,
`LeserAbfragen.LadeEhemaligenListe` — dieselbe Liste und Serversuche wie „Aktive Leser" mit umgekehrtem
Vorzeichen), mit seiner Art und der Zahl seiner offenen und überfälligen Bücher, auch ohne Bücher: ein
Schüler, bis er anonymisiert wird, ein Kollege, bis ihn jemand löscht. Eine anonymisierte Zeile steht in keiner Liste und findet auch die Suche der
Theke nicht (`FindeUnscharf`); sie wartet nur auf die endgültige Löschung. Im
Mahnwesen steht er, sobald die Frist eines Buchs abgelaufen ist (`MahnwesenAbfragen.LadeUeberfaelligeNachKlasse`),
in der Gruppe der Ehemaligen (§3); das Mahnwesen kennt nur die Frist.

## 9. Druck-Center und Ausweise

Das Druck-Center hat vier Reiter (`DruckCenter.svelte`): _Buch-Etiketten_, _Fehlende
Etiketten_, _Ausweise je Klasse_ und _Ausweis-Design_.

- **Buch-Etiketten:** PDF-Bögen mit Strichcode (Code 128) oder QR-Code für vorgestanzte
  Etikettenbögen, in den drei Rastern aus §7, mit Startposition für einen angebrochenen
  Bogen (`POST /api/print/labels`). „Etiketten drucken" in der Maske eines Titels öffnet
  diesen Reiter mit dem Titel und seinen Exemplaren, wie der Etikett-Knopf der Exemplarkarte.
  Statt des Codes druckt „Aufdruck: Signatur für den Buchrücken“ die Signatur auf denselben
  Bögen (`alsSignatur`), wie in der bisherigen Bibliothekssoftware: jede Zeile mittig in ihrer Hälfte des Etiketts, damit sie
  beim Umkleben auf dem Rücken liegt. Dieser Druck nimmt kein Exemplar von _Fehlende Etiketten_.
  „Strichcode und Signatur“ (`mitSignatur`) legt je Exemplar das Code-Etikett und im Feld dahinter
  die Signatur auf den Bogen; ein Titel ohne Signatur sperrt den Auftrag. Die Schriftgröße der
  Signatur wählt, wer druckt (`signaturSchrift`, 8 bis 48 pt, vorgegeben 14 pt); sie sinkt, wenn
  eine Zeile nicht in ihre Hälfte des Etiketts oder in seine Breite passt.
  Nach jedem Druck hält der Server je Bogenformat das nächste freie Feld fest und, wenn eine
  Signatur darauf stand, ihre Schriftgröße (Tabelle `etikettenboegen`); Druck-Center und
  Schülerdatei setzen damit die Startposition, für Buch- und Schüler-Etiketten gemeinsam
  (`GET /api/print/etikettenboegen`). Die Vorschau holt dasselbe PDF ohne `merken` und zählt
  nicht, ebenso das Muster des Ausweis-Designers. Eine Zahl von Hand gilt bis zum nächsten Druck.
  Für viele Bücher auf einmal wählt der erste Schritt statt eines Titels ein ganzes Fach oder einen
  Bereich von Exemplarnummern (`GET /api/exemplare/etiketten-auswahl`, `?fach=` oder `?von=&bis=`).
  Beide nehmen nur Exemplare im Bestand (`SQLExemplarImBestand`: nicht ausgesondert, nicht im
  Zulauf); ein Fach steht in der Reihenfolge des Regals wie die Liste der Inventur (Signatur,
  Titel, Nummer), ein Bereich nach der Zahl hinter dem Vorsatz, so dass „B-100“ B-00100 trifft. Ein
  übernommenes Exemplar trägt den Strichcode seines alten Etiketts; im Bereich zählt die Mediennummer,
  die darauf gedruckt ist, ohne Vorsatz (`altetikett.Dekodiere`). Eine Grenze darf
  gescannt sein, auch als Strichcode eines solchen Etiketts (`service.ExemplarKandidaten`); beide Grenzen sind von
  derselben Art, die größere vorn wird getauscht. Mehr als ein Druckauftrag fasst
  (`MaxBuchEtiketten`, 5000) lehnt die Tür ab. Die Auswahl liegt dann im Druckauftrag wie eine
  Lieferung aus dem Wareneingang.
- **Fehlende Etiketten:** die Exemplare, deren Etikett noch nicht gedruckt ist
  (`etikett_gedruckt = false`, §13), auch bestellte, die noch nicht eingetroffen sind: Ihre
  Etiketten druckt das Druck-Center auch vor dem Einbuchen (§20). Ihre Zahl steht am Menüpunkt und
  am Reiter.
- **Das große Lernmittel-Etikett** mit Ausleihtabelle entsteht mit der Bestellung, als
  Mailanhang an den Hauptlieferanten und auf der Seite des Händlers (§7), und für Bücher aus
  jedem Topf: Wer druckt, wählt die Größe, auch für einen Klassensatz der Schülerbücherei oder
  einer Spende. Den Eigentumsvermerk wählt es nach dem Topf des Exemplars. Aufbau von oben nach unten (`internal/pdf/etikett_lernmittel.go`): Schulname, Titel, Anschaffungsjahr mit
  Signatur, Strichcode, Exemplarnummer, Eigentumsvermerk, darunter die Tabelle Schuljahr ·
  Name des Schülers · Klasse · Zustand mit sechs Zeilen zum Ausfüllen von Hand.
- **Nachdruck für ein Buch aus der bisherigen Bibliothekssoftware** (entschieden am 30.09.2026): das Etikett dieses
  Programms, Code 128 mit den 13 Ziffern des alten Strichcodes, darunter die Nummer, die auf dem alten
  Etikett steht (§1). Ein Nachbau ist es nicht; Scanwert und Nummer sind dieselben. Der Etikett-Knopf der Exemplarkarte steht bei jeder
  Nummer außer den Platzhaltern `AUTO-…` und `SYS-…` und übergibt an das Druck-Center.
- **Lernmittel mit LMF-Nummer** (entschieden am 22.10.2026): Jedes Exemplar trägt eine kurze
  Nummer wie in der bisherigen Bibliothekssoftware, auch ein Lernmittel mit LMF-Nummer (`LMF-`, ISBN-13, laufende Nummer).
  Die LMF-Nummer bleibt als altes Etikett am Exemplar (`lmf_barcode`): Das Etikett scannt weiter,
  an der Theke, im Medienkatalog, in der Inventur und in der Theken-Auskunft. Die Bestandsliste
  als CSV nennt sie in der Spalte „LMF-Nummer": Bis zum Überkleben fände ein anderes Programm
  das Buch nur über sie. Das Druck-Center
  zeigt und druckt die kurze Nummer aus `barcode_seq` ohne Rückfrage; ist ein Etikett kaputt, wird
  es neu gedruckt und überklebt. Als Nummer eines Exemplars nimmt die Datenbank keine LMF-Nummer
  an; der Barcode-Editor nennt die Ablehnung.
- **Ausweis-Design:** Der Reiter ist der Designer — Vorlagen, Vorder- und
  Rückseite, Elemente wie Name, Gültigkeit, Logo, Passbild, Strichcode und Farbfläche. Das
  Design gilt für alle Arbeitsplätze: Es liegt am Server (`/api/ausweis-layout`), speichern
  verlangt `edit_card_layout`. Wer dieses Recht nicht hat, sieht den Designer gesperrt und kann
  ihn ansehen und testdrucken. **Sicherer Rand:** Die Kartendrucker der Schule (Datacard Sigma DS1
  und DS2) drucken bis an den Rand, lassen dort aber einen schmalen weißen Streifen frei; für
  Strichcodes verlangt Datacard 6,3 mm Abstand zum Rand. Der Designer zeigt 3 mm innen eine
  gestrichelte Linie, die nicht mitdruckt (`designer/kartenRand.js`); verschieben lässt sich
  weiter bis an den Rand. Beim Ziehen rastet eine Kante ein, die ihrer Linie auf 1 mm nahe kommt,
  beim Strichcode an der Grenze seiner Striche, die die Linie dann zeigt; weiter gezogen läuft
  das Element frei darüber hinaus. Steht ein Element zu nah am Rand, ist die Linie rot, und der
  Satz unter der Karte nennt den Grund; Farbflächen und Motive über die ganze Breite zählen
  nicht. Die Linie folgt dem Rand eines Textfelds in Material 3: Outline, beim Einrasten Primary
  in doppelter Stärke, sonst Error (`designer/randLinie.js`). Was in Standard-Design und Vorlagen außen steht, steht bündig an der
  Linie, damit alle denselben Rand haben; ein Strichcode unten steht 0,3 mm darüber, so enden
  seine Striche 6,3 mm über der Kante (`designer/kartenRand.test.js`). **Der Designer legt fest,
  wie gedruckt wird, die Leserdatei, wer.** Die
  Betriebsart ist _Karte_ (Kartendrucker, Druck aus dem Browser) oder _Etikett_
  (Klebeetiketten mit Name, Klasse und Strichcode als PDF vom Server,
  `POST /api/print/schueler-etiketten`; die Anfrage trägt nur Kennungen, die Namen holt der
  Server). Das Passbild kommt aus der Theke (§18.2; die LUSD liefert keine) oder mit der Übernahme aus der bisherigen Bibliothekssoftware, die Aufschrift
  richtet sich nach der Art des Lesers (§12.3). Einen A4-Bogen mit acht Karten zum Ausschneiden
  gibt es nicht (§20).
- **Ausweise je Klasse:** Klasse wählen, und die Ausweise all ihrer Schüler gehen in den Druck,
  als Karte oder auf dem Etikettenbogen ab einem wählbaren Feld, wie unter _Ausweis-Design_
  eingestellt. Wer keine Ausweisnummer hat, fällt heraus; die Zeile unter der Auswahl nennt, wie
  viele Schüler es sind und wie vielen die Nummer fehlt. Gedruckt wird über denselben Baustein
  und mit derselben Steuerung wie in der Leserdatei (`ausweisdruck.svelte.js`,
  `AusweisDruckSteuerung.svelte`): Warnung ohne Ablaufjahr, erstes Feld des Bogens, Druckknopf.
  Einzelne Schüler druckt die Leserdatei.

Wie die Karte auf Bildschirm und Papier gezeichnet wird und wie die Wege zum selben Etikett
zusammengehalten werden, steht in [ARCHITEKTUR.md](ARCHITEKTUR.md) 8.9.

---

## 10. System-Audit & Protokollierung

Um Nachvollziehbarkeit bei sensiblen Schuldaten zu garantieren, gibt es ein Audit-Log:

- Jede administrative Aktion (Benutzer gelöscht, Schadensfall storniert, Leser gesperrt oder entsperrt) wird in der Tabelle `audit_logs` mit `Akteur`, `Zeitstempel`, `IP` und Vorher-/Nachher-Details protokolliert. Sperren und Entsperren heißen dort `LESER_GESPERRT` und `LESER_ENTSPERRT`, das Markieren eines Kollegen als ehemalig und das Zurücksetzen `LESER_EHEMALIG` und `LESER_WIEDER_AKTIV` (§8.2).
- Das Audit-Log ist **append-only als Konvention**: Kein Bedien- oder Codepfad ändert oder löscht Einträge außer der DSGVO-Tilgung (siehe unten). Einen Trigger, der jede Änderung sperrt, gibt es nicht, weil die Löschpflicht (Art. 17) das Protokoll ändern muss, um den Personenbezug zu entfernen.
- Die Daten dienen der Fehlerbehebung und DSGVO-Rechenschaftspflicht.
- **Theken-Auskunft** (`internal/api/system/theken_auskunft.go`): der EINE
  zweckgebundene Leseweg in die Detail-Spalte des fachlichen Audit-Logs. Ein
  zurückgebrachtes Buch, dessen Exemplar (oder ganzer Titel) gelöscht ist, wäre sonst
  niemandem mehr zuzuordnen, obwohl das Protokoll es weiß. Zu einem Exemplar, das es noch
  gibt, nennt sie dessen Ausleihen aus der Ausleihtabelle, auch die aus der bisherigen
  Bibliothekssoftware übernommenen, die das Protokoll nicht kennt; je Exemplar gilt eine
  Quelle, kein Vorgang steht doppelt. Zuschnitt bewusst eng:
  nur Barcode-Suche, eigenes Recht `audit_details` (ab Werk Admin und Leitung), Stufe 2 der
  PII-Matrix, jeder Abruf wird selbst mit IP protokolliert (`TRESEN_AUSKUNFT`). Alle
  drei Löschwege (Exemplar ausbuchen, Verlust-Löschen, Titel löschen) hinterlassen
  dafür je Exemplar einen Barcode-Snapshot; nach DSGVO-Tilgung oder
  Lesehistorie-Befristung zeigt auch dieser Weg bewusst nichts mehr.
- **Aufbewahrungsfrist:** Auch Protokolle brauchen ein „wie lange“ —
  IP-Adressen und Bearbeiter-Bezüge sind personenbezogen (Speicherbegrenzung, Art. 5).
  Ein nächtlicher Job (03:00 UTC, nach dem Backup um 02:30 UTC) löscht Einträge beider Tabellen jenseits
  der Frist aus `audit_aufbewahrung_monate` (Vorgabe 24 Monate, Untergrenze 6 gegen
  Fehlkonfiguration) und hinterlässt die Löschung selbst als eine Meta-Zeile mit den
  Zahlen — sonst sähe eine spätere Prüfung nur ein Protokoll mit unerklärlicher
  Vorderkante.

---

## 11. Statistiken & Dashboards

Für die Schulleitung und Bibliotheks-Administration zählt das System, ganz, nur „Bibliothek“ (was kein
Lernmittel ist) oder nur „Lernmittel“:

- Bestand, aktuell verliehen, Zirkulationsquote, Wiederbeschaffungswert; Ausleihen pro Monat;
  Überfällige Bücher nach Dauer in vollen Tagen wie im Mahnwesen (überfällige Geräte stehen dort).
- Hitlisten: Renner (meistausgeliehen) mit Detailseite und Filter; Ladenhüter, alle davon in der
  Titel-Verwaltung.

Der Zeitraum (Alle, Schuljahr, Monat) gilt für Renner und Fächer und steht deshalb an deren Karte. „Verluste &
Schäden“ zählt seit Beginn, der Verlauf die letzten zwölf Monate, alles andere den heutigen Stand.

Gezählt werden Ausleihen, nicht Personen. Eine Auswertung je Jahrgang oder Klasse und eine
Warnübersicht für Schäden und Mahnungen gibt es nicht. Auf Papier kommen die Jahresstatistik, die
Fächer und die Titel eines Fachs.

---

### 11.x Jahresstatistik

„Jahresstatistik drucken“ setzt ein Kalenderjahr neben das davor auf ein Blatt: Exemplare im Bestand
am letzten Tag, Zugänge, Abgänge mit den verlorenen und beschädigten, Ausleihen, jeweils nach
Bibliothek und Lernmitteln, dazu die Ausgaben je Topf. Es gilt das Kalenderjahr, weil das Geld der
Töpfe und die Deutsche Bibliotheksstatistik nach ihm rechnen. Das laufende Jahr zählt bis heute, das
davor ganz; beide Stichtage stehen auf dem Blatt.

Das Blatt zählt wie die übrigen Nachweise (`internal/repository/jahresstatistik.go`): Zugänge und
Abgänge wie Zugangs- und Abgangsbuch, die Ausgaben wie der Bestellbericht, der Bestand von heute ist
der aktive Bestand der Kennzahlen. Ein gelöschtes Exemplar zählt bis zu seinem Abgang mit, seine
Ausleihen sind mit ihm gelöscht. Ein Exemplar ohne Zugangstag gehörte von Anfang an zum Bestand, ein
ausgesondertes ohne Abgangstag zählt in keinem Jahr. Kommt ein ausgesondertes zurück, war der Abgang
ein Irrtum und zählt auch im alten Jahr nicht mehr; ob ein Buch Bibliothek oder Lernmittel ist, sagt
der Titel von heute. Ein Strich heißt, in der Tabelle wie in den Kacheln: In diesem Jahr ist davon
nichts verzeichnet. Die Ausgaben stehen nur darauf, wenn das Bestellwesen Preise führt und das Konto
Bestellungen sehen darf (`view_orders`).

---

### 11.x Renner und Ladenhüter

Zwei Listen (Abfragen in `internal/repository/statistik.go`): **Renner** sind die
meistausgeliehenen Titel des gewählten Zeitraums; **Ladenhüter** sind Titel, die seit mehr als zwei
Jahren nicht mehr ausgeliehen wurden — oder nie, wenn ihr erstes Exemplar vor mehr als zwei Jahren
ins Haus kam (`zugang_am`). Nie ausgeliehene stehen vorn, nach dem Zugang. Es zählen die Ausleihen
aller Exemplare, auch der ausgesonderten. Mit einem endgültig gelöschten Exemplar verschwinden seine
Ausleihen; den Tag der letzten behält der Titel (`letzte_ausleihe_geloeschter`, Migration 203). Keine
Angabe gibt es zu einem schon in der bisherigen Bibliothekssoftware ausgesonderten Exemplar und zu einem vor dieser Migration
gelöschten: Bleibt vom Titel nur ein jüngeres Exemplar, steht er als nie ausgeliehen da. Ein Titel ohne
Exemplar im Bestand ist schon ausgesondert, einer mit offener Ausleihe in Gebrauch (Mehrjahresband);
beide stehen nicht unter den Ladenhütern. Das `?limit=`-Argument ist serverseitig gedeckelt. Beide Listen
enthalten keine Schülerdaten — sie zählen Ausleihen, nicht Ausleiher (siehe PII_MATRIX).

Die Karte zeigt je acht. „Alle anzeigen“ führt bei den Rennern auf ihre Detailseite
(`/statistiken/renner`), die sich nach Fach und Signatur filtern und nach Titel und Autor
durchsuchen lässt, bei den Ladenhütern in die Titel-Verwaltung, nach „Zuletzt geliehen“ geordnet:
Wer Ladenhüter sucht, will sie ansehen und löschen, und das geht dort. Geordnet statt gefiltert,
weil Ladenhüter in einem alten Bestand die meisten Titel stellen; ein Filter blendete kaum etwas
aus. Zuerst steht, was nie ausgeliehen war, der älteste Zugang vorn, dann die älteste Ausleihe.
Gerade Verliehenes und ganz Gesperrtes (Präsenzbestand, nicht auffindbar) steht am Ende: Es ist nicht
auszusondern.

Unter „Fächer“ steht je Fach auch das Alter der Exemplare im Bestand: ihr Durchschnitt in Jahren ab dem
Erscheinungsjahr des Titels. Es zeigt, wo sich das Aussondern lohnt. Titel ohne Erscheinungsjahr zählen
dabei nicht mit.

Unter „Fächer“ öffnet ein Fach dieselbe Detailseite als Liste seiner Titel (`?fach=`, leer für die
Titel ohne Fach): die mit Exemplaren im Bestand oder Ausleihen im Zeitraum, gezählt wie die Zeile des
Fachs, sodass sie zusammen deren Zahlen ergeben. Sie kommt ungekappt, weil sie gedruckt wird; der
Bildschirm zeigt zuerst 50.

Ein Klick auf einen Titel öffnet die Buchakte, und der Pfeil dort führt in die Statistik zurück. Die
Statistik verlangt `view_stats`, Buchakte und Titel-Verwaltung `view_books`: Wer das nicht hat,
sieht den Titel als Text und bei den Ladenhütern kein „Alle anzeigen“.

## 12. Authentifizierung & Rollenmodell (RBAC)

Der Zugang zum System ist strikt reglementiert und wird durch ein Role-Based Access Control (RBAC) System gesteuert.

### 12.1. Login & Sicherheit

- **Verfahren:** E-Mail und Passwort **gegen den Mailserver der Schule (IMAP)** oder, je Konto eingestellt, LDAP-Kennung oder E-Mail und Passwort **gegen den Verzeichnisdienst (LDAP)**, nie gegen die eigene Datenbank: Eine Passwortspalte gibt es nicht; wer ein Konto anlegt, setzt eine Adresse, die auf dem Schulserver existiert. Gesucht wird zuerst das Konto, dann fragt der Server, den es nennt ([ARCHITEKTUR.md](ARCHITEKTUR.md) 6.1, A2, A30). Ist `SELBSTANMELDUNG_DOMAIN` gesetzt, genügt der Name vor dem @; der Server ergänzt die Domain, und die Anmeldeseite nennt sie unter dem Feld. Für die Dauer einer Anmeldung hält der Server einen Prüfwert des Passworts, damit die Sperre auch bei einem Ausfall des Mailservers aufgeht ([SECURITY.md](SECURITY.md)).
- **Folge für die Kontoverwaltung:** Die E-Mail **ist** die Identität, bei einem LDAP-Konto auch die LDAP-Kennung. Wer die Spalte `benutzer.email` oder `benutzer.ldap_kennung` schreiben darf, übernimmt damit ein Konto; ein Rechte-Audit, das nur auf `rolle` schaut, sieht diesen Weg nicht.
- **Anmeldeverfahren je Konto:** Unter Benutzer & Rechte steht an jedem Konto „Anmeldung über“: Mailserver der Schule (Vorgabe) oder Verzeichnisdienst mit der LDAP-Kennung, dem Namen, den die Person beim Anmelden tippt (etwa ihr Kürzel). Die Rolle kommt aus dieser Verwaltung, nicht aus Gruppen des Verzeichnisses.
- **Sitzung:** ein JWT im HttpOnly-Cookie; zu jeder Anmeldung gehört eine Zeile in `sitzungen`, und der Server liest bei jeder Anfrage, ob sie gesperrt ist (`internal/auth/sitzungen.go`). Gesperrt ist sie auch 10 Stunden nach der letzten Passworteingabe, gleich wie oft das Token dazwischen erneuert wurde; das Passwort am Sperrbildschirm beginnt die 10 Stunden neu.
- **Inaktivität:** Nach 5 Minuten ohne Bedienung leert sich die Theke (kein geladener Schüler mehr), nach 15 Minuten kommt der Sperrbildschirm — Entsperren mit dem eigenen Passwort oder Abmelden. Beide Fristen stehen in den Einstellungen („Datenschutz & Sitzung", 0 = aus). Die Sitzung läuft dabei weiter, der Server sperrt sie aber: Bis das Passwort eingegeben ist, beantwortet er keine Anfrage, auch nicht nach dem Neuladen oder in einem neuen Tab (entschieden am 01.10.2026). War das Programm länger zu als die Frist, fragt es beim Öffnen nach dem Passwort (entschieden am 29.12.2026). Ist der Mailserver nicht erreichbar, schließt das Passwort der Anmeldung trotzdem auf.
- **Brute-Force-Schutz:** Fehlversuche werden je Eingabe und Adresse gezählt und sperren die Anmeldung für eine Weile ([SECURITY.md](SECURITY.md)).
- **Selbstanmeldung des Kollegiums (`SELBSTANMELDUNG_DOMAIN`, `internal/auth/selbstanmeldung.go`):** damit niemand das ganze Kollegium vorab von Hand anlegt. Meldet sich ein Postfach der eingetragenen Schuldomain an, das noch kein Konto hat, entsteht ein **inaktiver** Eintrag mit Rolle `kollegium` (Name aus `vorname.nachname@…` geraten, `zugang_beantragt_am` gesetzt, Audit-Zeile `SELBSTANMELDUNG`); die Lehrkraft liest „Zugang beantragt. Die Bibliothek muss ihn noch freischalten.“, kein Fehlversuch wird gezählt. Unter Benutzer & Rechte steht der Eintrag als „Zugang beantragt“ mit Zähler oben; „Aktiv“ setzen schaltet frei, danach sieht die Person nur „Mein Portal“ und „Hilfe“. Ein Antrag verfällt nicht von selbst (entschieden am 22.09.2026): Er bleibt sichtbar, bis jemand freischaltet oder löscht; ein stiller Verfall nähme eine echte Anfrage weg, ohne dass sie je jemand gesehen hätte. Wird das aus Datenschutzgründen anders gewollt, gehört die Frist zu den Löschfristen, nicht als Sonderregel hierher. IMAP beantwortet „wer bist du“, nicht „darfst du rein“ — die Freischaltung bleibt bewusst bei der Schule (ein Schülerpostfach derselben Domain würde sonst ebenfalls hereinkommen). Ist die Variable leer, ist der Weg zu: richtige Zugangsdaten enden dann in „Anmeldung fehlgeschlagen“, die Selbstprüfung meldet das als Warnung. Wer in Bibliothek oder LMF mitarbeitet (Mitarbeiter, Helfer), wird weiterhin von Hand angelegt.

### 12.2. Vier Rollen und ein Grundzustand

**Der Admin vergibt vier Rollen** — Admin, Leitung, Mitarbeiter, Helfer —, deren genaue
Rechte (z.B. `view_students`, `manage_settings`, `perform_actions`) er in der Rechte-Matrix
einstellt. **Kollegium ist keine davon**, sondern der Grundzustand jeder Lehrkraft; es steht
unten als Nummer 5, weil es technisch derselbe Enum-Wert ist, und aus keinem anderen Grund.

Als Spalte der Rechte-Matrix neben Leitung und Mitarbeiter sähe Kollegium aus wie eine Stufe
in einer Rangfolge. Es ist keine: Jede Lehrkraft
meldet sich über „Mein Portal" selbst an, wird freigeschaltet und ist damit erst einmal
niemand Besonderes. Eine Rolle bekommt nur, wen der Admin an seiner E-Mail-Adresse dazu
erhebt. Was das Kollegium darf, steht deshalb fest in `internal/db/rechte_vorgabe.go` und ist kein Schalter je
Schule — das ist eine Produktentscheidung.

**Ein Recht trägt eine Aufgabe** (entschieden): Was zwei Personen getrennt tun könnten, sind
zwei Rechte. Ein abgetrenntes Recht übernimmt beim Update je Rolle den Wert des Rechts, aus dem es
hervorgeht (`internal/db/rechte_vererbung.go`); niemand gewinnt oder verliert etwas, bis ein Admin ein
Häkchen ändert. Zusammen bleibt, was getrennt nichts schützt:

- **Ansehen und Drucken** derselben Liste, Akte oder Karte: Wer sie sieht, druckt sonst das Fenster.
- **Verlängern und Fristen ändern** (`extend_loans`): Beides setzt den Rückgabetag.
- **Mahnbriefe drucken und Mahnlauf** (`send_dunning`): Beides ist die Mahnung und zählt sie.
- **Leser löschen und zurückholen** (`delete_students`): Das Zurückholen macht nur das Löschen rückgängig.
- **LMF-Plan und LMF-Aktionen** (`edit_lmf_plan`): Termine und Fristen desselben Schuljahreswechsels.
- **Konten anlegen und Rollen geben** (`manage_users`): Ein Konto ohne Rolle gibt es nicht; die
  Rechte-Matrix ändert nur ein Administrator.
- **Schule und Ausleihregeln** (`manage_school_settings`) und **Technik** (`manage_settings`): je ein Satz
  Felder, den dieselbe Person pflegt, die Leitung der Bibliothek oder die IT.

1. **Admin (`admin`):** Uneingeschränkter Zugriff auf alle Systembereiche, Einstellungen, Audits und Datenschutz-Routinen.
2. **Leitung (`leitung`, Migration 121/122):** Die Rechte des Admins **minus** die Rechte der Konten (`manage_users`, `view_admin_log`) und der Einstellungen (`manage_settings`, `manage_school_settings`, `assign_class_teachers`, `edit_card_layout`, `edit_mail_templates`, `view_system_status`, `import_altsoftware`) — die Rolle für die Person, die die Bibliothek führt, ohne die Systempflege zu übernehmen.

   **Das Soll wird abgeleitet, nicht abgeschrieben:** Migration 122 erzeugt die Zeilen aus den Admin-Zeilen und setzt die Ausnahmen auf `false`; eine abgeschriebene Liste liefe beim nächsten neuen Recht auseinander, und niemand merkte es (Gate `internal/db/rolle_leitung_test.go`, [ARCHITEKTUR.md](ARCHITEKTUR.md) A12).

   **Warum ausgerechnet `manage_users` fehlt:** Mit dem Recht ändert man die E-Mail-Adresse eines Kontos, und die Anmeldung erkennt eine Person allein an ihrer E-Mail. Die Rechtevergabe wäre damit der Weg in jedes Konto der Anlage. Der Admin kann das Recht erteilen; ein Admin-KONTO bleibt der Leitung auch dann verschlossen (`internal/api/benutzer/admin_schutz.go`).
3. **Mitarbeiter (`mitarbeiter`):** Das Personal für das Tagesgeschäft. Hat Zugriff auf die Scanner-Omnibox, Buchkatalog, Mahnwesen und Leserdatei, darf aber keine Systemeinstellungen ändern. Ab Werk ohne den LMF-Plan samt den LMF-Aktionen (`edit_lmf_plan`), ohne die Pflege unter _Systematik & Schlagworte_ (`edit_systematik`, `edit_keywords`), ohne Listenimport und Export (`import_export_books`, `export_books`) und ohne „Mein Portal“ (`create_reservations`); das gibt der Admin unter Benutzer & Rechte (entschieden). So sieht ein Mitarbeiter das Menü _System_ nicht, solange er weder „LUSD-Import“ noch „Lieferanten verwalten“ hat; beide hat er ab Werk. Wer Bücher pflegt, ändert damit nicht von selbst die Termine der Schule, die Ordnung des Bestands oder viele Titel auf einmal. Klassensatz-Reservierungen bereitstellen (`handle_requests`) und Meldungen der Lehrkräfte abhaken (`handle_reports`) darf er ab Werk, auch ohne „Bestellungen verwalten“: Wer der Lehrkraft die Bereit-Mail schickt, bestellt deshalb nicht bei Händlern (entschieden). Jede der Listen dort hängt an ihrem eigenen Recht, nicht an „Bestellungen anzeigen“: die Bücher für Schüler an `manage_vormerkungen`, die Klassensätze an `handle_requests`, die Meldungen an `handle_reports`. Wer nur eine abarbeitet, sieht unter _Anfragen_ nur diese; Bestellungen mit Preisen und Lieferanten sieht er nicht.
4. **Helfer (`helfer`):** siehe unten.
5. **Kollegium (`kollegium`) — der Grundzustand, keine vergebene Rolle:** Zugang zu „Mein Portal“ mit fünf Reitern: _Reservieren & Melden_ (suchen, Klassensatz reservieren, ein Problem melden; darunter die eigenen Reservierungen und Meldungen, §4.2 und §4.4), _Deine Ausleihen_ (was auf die angemeldete Person gerade ausgeliehen ist, Bücher und Geräte, dieselbe Liste wie in ihrer Leserakte, nur zum Lesen; gleiche Titel vom selben Tag in einer Zeile, ohne Rückgabedatum, weil Ausleihen an das Kollegium keine Frist haben), _Klassensätze_ (welche Klasse hat welche Bücher — Handliste `class_books` plus live aus den Ausleihen abgeleitet: mehr als die Hälfte der Klasse und mindestens `KlassensatzMindestLeser` Kinder halten dasselbe Lernmittel (`ist_lernmittel`); `LadeKlassensatzGruppen`, Quelle `hand`/`ausleihe`, nie gespeichert), _LMF-Plan_ (Rückgabe- und Ausgabetermine je Klasse, §2.3) und _Schulbücher_ (Suche über Titel, ISBN, Autor und Fach; Filter Jahrgang und Schulzweig; je Fach eine aufklappbare Zeile mit Exemplaren, Titeln und Verliehenen; Export je Fach als **PDF** mit Coverbildern, Jahrgang, Schulzweig und Zähldatum; nur Titel mit `ist_lernmittel`; Portal-Routen `/api/portal/lernmittel[/export]`). Erteilt ist ein einziges Recht, `create_reservations`: Suche (Katalog des Kollegiums, §4.2), Reservierung, Anliegen und die eigenen Ausleihen laufen über `create_reservations`; die Klassensatz-Sicht hängt an einer eigenen Portal-Route (`/api/portal/klassensaetze`), für die die Anmeldung genügt — bewusst kein `view_books`, das der Rolle den ganzen Medienkatalog öffnen würde. Nichts davon zeigt Daten anderer Personen: Wessen Ausleihen _Deine Ausleihen_ zeigt, sagt allein die Anmeldung.

   **„Mein Portal“ hängt am Recht `create_reservations`, nicht an der Rolle** (entschieden): Eine Lehrkraft, die in Bibliothek oder LMF mitarbeitet und deshalb als Mitarbeiter angelegt ist, sieht das Portal, sobald der Admin den Mitarbeitern „Mein Portal nutzen“ gibt, und reserviert dort für die eigene Klasse; ab Werk ist es für sie zu (Migration 199). In der Seitenleiste steht es ohne eigene Überschrift direkt über „Hilfe“, für jede Rolle an derselben Stelle, auch für den Admin (entschieden).

   **Die Tabelle der Rechte entscheidet auch an der Route:** `role_permissions` steuert das Menü und `verlangeRecht`; ein Recht zu viel ist keine Frage der Anzeige. Das Kollegium hält nur `create_reservations`. Wer einer Lehrkraft gezielt mehr geben will, tut das unter Benutzer & Rechte — Migrationen laufen nur einmal, eine spätere Vergabe wird nicht zurückgedreht.

**Helfer (`helfer`):** Stark limitierte Rolle für studentische Hilfskräfte oder Eltern. Theken-Ansicht (Omnibox) für Ausleihe und Rückgabe, dazu **lesender Katalogzugriff** (entschieden am 30.07.2026): Ein Helfer an der Theke ist die erste Anlaufstelle für „Habt ihr Band 3 noch da?" und musste die Frage sonst weiterreichen. Die Grenze zur Akte zieht weiterhin `view_students`.

   **Ein Helfer braucht ein Postfach auf dem Schul-Mailserver oder ein LDAP-Konto** (§12.1); einen Code- oder Barcode-Anmeldeweg gibt es nicht. Wer eine Hilfskraft aufnimmt, lässt zuerst das Postfach anlegen und trägt die Person dann unter System → Benutzer & Rechte mit der Rolle „Helfer“ ein.

   Erteilt sind genau drei Rechte (`internal/db/rechte_vorgabe.go`): `perform_actions` (Scannen, Ausleihe, Rückgabe), `view_books` (Katalog) und `view_stock_books` (Zugangsbuch, Abgangsbuch, Schulbuch-Bestand). Erreichbar sind damit Ausleihe, Medienkatalog, Klassensätze, unter Berichte diese drei Nachweise, und die Hilfe. Die Pflege-Aktionen auf diesen Seiten hängen an eigenen Rechten (`edit_books`, `edit_copies`, `delete_books` …) und bleiben dem Helfer verborgen. In der Titel-Verwaltung öffnet ihm ein Titel die Buchakte statt der Maske. Nach dem Scan eines Ausweises zeigt die Theke, was die Antwort des Servers trägt: Name, Klasse, Ausweisnummer und Sperre. Die Akte mit Ausleihen und Gebühren bleibt zu, und die Akte eines Titels zeigt nur die Exemplare (`view_students` öffnet beides, `manage_vormerkungen` die Warteliste). Gebucht wird trotzdem, jede Buchung nennt eine kurze Meldung.

   **Welche Seiten eine Rolle erreicht, entscheidet `darfSehen()` in `frontend/src/lib/menue.js` — und nur diese Funktion.** Der Router fragt dieselbe; eine zweite Liste liefe beim nächsten Wechsel eines Rechts auseinander, und ein Menüpunkt führte beim Klick wortlos an die Theke zurück. Wer eine Rolle oder ein Recht ändert, fasst deshalb `menue.js` an und sonst nichts. Abgesichert durch `e2e/menue-fuehrt-irgendwohin.spec.js`, das für Helfer, Mitarbeiter und Lehrkraft jeden sichtbaren Menüpunkt anklickt.

   **Welche Aktion jemand sieht, entscheidet das Recht der Route, nicht die Rolle.** Am Server hängt jede Route an einem Recht, keine an einer Rolle; die Oberfläche fragt deshalb `hatRecht(Benutzer, Recht)` aus `menue.js` mit demselben Recht, das die Route verlangt. Ein Rollenvergleich an dieser Stelle machte den Schalter in der Rechte-Matrix wirkungslos: Der Server erlaubte, der Knopf fehlte — oder umgekehrt. Ratsche: `frontend/src/lib/frontend-hygiene-rechte.test.js`, mit den begründeten Ausnahmen. Der Menüpunkt „Einstellungen" ist ein Sammelpunkt über Kategorien mit verschiedenen Rechten (§17): Er öffnet sich mit jedem Recht, das eine Kategorie verlangt (`ALLE_KATEGORIE_RECHTE`, Gate `menue.test.js`). Dass eine Rolle etwas nicht darf, zeigt deshalb die Antwort 403 des Servers und nicht ein fehlender Menüpunkt.

**„Zuständig für“ steht am Konto, nicht an der Rolle** (entschieden): Die Rolle
sagt, was jemand darf; das Konto sagt, für welchen Bestand. So trennt auch Googles Admin-Konsole
die Rolle von ihrer Zuweisung („so they can perform management tasks for an organizational unit“,
support.google.com/a/answer/6129577). Drei Kästchen im Dialog „Benutzer bearbeiten“ unter
„Sieht Reservierungen und Meldungen für“: Bibliotheksbücher, Lernmittel bis
Jahrgang 10, Lernmittel der Oberstufe (`benutzer.zustaendig`, Migration 200). Ab Werk sind alle
drei an, damit niemand beschnitten wird; jede Schule teilt selbst ein. Eines bleibt mindestens
an: Ohne Bereich sendet der Dialog nicht und sagt es unter den Kästchen, und der Server lehnt
eine leere Liste ab. Den Bereich eines Eintrags bestimmt der Titel, nicht der Standort: kein Lernmittel ist
Bibliotheksbuch, ein Lernmittel ab Jahrgang 11 (`lmfLetzterJahrgangMittelstufe`) Oberstufe, eines
bis Jahrgang 10 Lernmittel bis 10. Ein Lernmittel ohne Jahrgang oder über beide Stufen und eine
Meldung ohne Titel sehen alle Konten. Es filtert unter _Anfragen_ die Bücher für Schüler, die
Klassensätze und die Meldungen samt ihrer Zahl im Menü (§4.1, §4.2, §4.4; `repository/zustaendig.go`).

**Lehnt der Server eine Angabe des Kontos ab, steht sein Satz an ihrem Feld**: eine ungültige
oder vergebene E-Mail, ein Vor- oder Nachname nur aus Leerzeichen, eine vergebene Ausweisnummer
oder die Nummer eines Buchs, eine fehlende oder vergebene LDAP-Kennung unter dem Feld; die eigene
Rolle, das eigene Anmeldeverfahren und das Abschalten des eigenen Kontos unter Auswahl oder
Schalter. Der Fokus geht dorthin, und der Satz steht, solange das Feld die abgelehnte Angabe
trägt. Die Antwort nennt dafür das Feld (`feld`, `apierrors.AntworteFeldFehler`), auch wenn eine
Regel der Anfrage greift (`tuer.LeseAnfrage`). Alles andere, auch ein fehlendes Netz, meldet der
Dialog „Nicht gespeichert“ mit „Erneut versuchen“; das Formular bleibt mit den Eingaben offen, und
die Liste dahinter lädt neu, weil der Server ohne Antwort schon gewirkt haben kann (M3 Dialogs,
Error messages). Kommt die Antwort erst, wenn das Formular zu ist oder ein anderes Konto zeigt,
schließt sie nichts und setzt keinen Satz an dessen Felder: Eine abgelehnte Angabe steht dann mit
dem Namen des Kontos über der Liste, wie nach dem Löschen; sonst nennt „Nicht gespeichert“ das
Konto, und „Erneut versuchen“ schickt, was gesendet war. Scheitert das Löschen eines Kontos,
solange die Rückfrage offen ist, nennt der Dialog „Nicht gelöscht“ den Grund, etwa offene
Ausleihen im Handapparat, und „Erneut versuchen“ löscht noch einmal.

### 12.3. Leserdatei: eine Tabelle, sieben Arten (Migration 123–125)

**Rolle und Art sind zwei verschiedene Fragen.** Die Rolle (§12.2) sagt, was jemand im
Programm DARF. Die Art sagt, WER an der Theke Bücher bekommt. Ein Mensch kann beides haben,
eines von beidem oder keines: Eine Lehrkraft ohne Konto steht in der Leserdatei und darf
nichts im Programm; ein Admin muss nicht in der Leserdatei stehen.

Schüler und Kollegium stehen in einer Tabelle `leser` mit der Spalte `art`:

| Art           | Wort in der Oberfläche | Woher                                                              |
| ------------- | ---------------------- | ------------------------------------------------------------------ |
| `schueler`    | Schüler                | LUSD-Import oder von Hand                                          |
| `lehrkraft`   | Lehrkraft              | Selbstanmeldung („Mein Portal"), Handanlage, Bestand aus der bisherigen Bibliothekssoftware       |
| `liv`         | LiV                    | von Hand, oder eine Lehrkraft wird dazu umgestellt                 |
| `praktikum`   | Praktikum              | von Hand, Bestand aus der bisherigen Bibliothekssoftware („Praktikant", „Praktikantin")           |
| `sekretariat` | Sekretariat            | von Hand, Bestand aus der bisherigen Bibliothekssoftware („Sekretärin")                           |
| `uplus`       | U-plus                 | von Hand, Bestand aus der bisherigen Bibliothekssoftware („U-plus", die Vertretungskräfte)        |
| `fachbereich` | Fachbereich            | von Hand, Bestand aus der bisherigen Bibliothekssoftware („Fachbereich …", Sammelkonto des Fachs) |

Die Art entscheidet **keine Rechte**; ausleihen darf jeder aktive Leser. Ändern lässt sie
sich nur innerhalb des Kollegiums: Ein Schüler kommt aus der LUSD und bleibt Schüler, in
beide Richtungen (`chk_leser_lusd_anonymisierung_nur_schueler`).

**Die Sonderkonten** (entschieden am 30.09.2026): Praktikum, Sekretariat, U-plus
und Fachbereich sind die Lesergruppen, die die bisherige Bibliothekssoftware neben Klassen und Lehrern führt. Sie stehen
als Art da und nicht als zweites Feld daneben — eine Gruppe neben der Art hätte Paare wie „LiV
und Sekretariat" erlaubt und eine Pflegeseite gebraucht. Das Programm unterscheidet an jeder
Stelle nur `art = 'schueler'` gegen den Rest; für die vier gilt deshalb alles, was für das
Kollegium gilt (Dauerleihe, keine Mahnung, keine Forderung). Praktikum und Fachbereich haben
**kein Zugangskonto** (`leserart.HatKonto`): Ein Fachbereich ist keine Person, sondern ein
Sammelkonto, das die Kollegen des Fachs benutzen; ein Praktikant leiht aus, braucht aber
„Mein Portal" nicht. U-plus hat ein Zugangskonto, aber **keine LDAP-Kennung**
(`leserart.HatLDAPKennung`): Es meldet sich mit der Schul-E-Mail am Mailserver an, und auch die
Übernahme aus der bisherigen Bibliothekssoftware macht sein Kürzel nicht zur Kennung.

**`schueler` ist eine Sicht**, keine Tabelle: `WHERE art = 'schueler'`
mit `WITH CHECK OPTION`. Das trägt die alte Bedeutung weiter — Klassenlisten,
LUSD-Abgleich, Mahnlauf und die DSGVO-Löschfristen lesen sie und bekommen das Kollegium
nicht zu sehen. Die Kehrseite ist eine eigene Bugklasse; sie steht in
[sweeps.md](sweeps.md) („Schreibpfad gegen gefilterte Sicht").

**Eine Maske für jeden.** Akte und Formular zeigen für jede Art dieselben Felder an
derselben Stelle. Einem Kollegen sind verschlossen, und zwar nicht aus Geschmack:
Klasse und Abgangsjahr (eine Klasse hat nur ein Schüler, und das Abgangsjahr leitet der
Server aus ihr ab), die LUSD-Kennung (die Datenbank verbietet sie einem Nicht-Schüler) sowie
Anschrift und Eltern-E-Mail: Für das Kollegium führt das Programm keine Anschrift
(`chk_leser_anschrift_nur_schueler`). Geburtsdatum, Telefon, Bemerkung und
Ausweisnummer stehen jedem offen. Beim Kollegen fragt das Programm nicht nach dem Geburtsdatum; ein
eingetragenes oder aus der bisherigen Bibliothekssoftware übernommenes lässt sich in der Akte wieder löschen (beim Schüler nicht, es ist der Schlüssel des LUSD-Abgleichs); eine
Ausweisnummer hat jeder mit freigeschaltetem Zugang, das Programm vergibt sie. Nur die zwei Felder des
Zugangs stehen, wo die Art sie bekommt: die Schul-E-Mail bei Lehrkraft, LiV, Sekretariat und U-plus,
die LDAP-Kennung bei Lehrkraft, LiV und Sekretariat. Schüler, Praktikum und Fachbereich bekommen
keinen Zugang, bei ihnen fehlen beide ganz; ein gesperrtes Feld dafür erklärte in ihrer Maske
nichts. Besteht schon ein Konto, zeigt die Akte, was daran steht.

**Die Schul-E-Mail ist beim Anlegen von Lehrkraft, LiV, Sekretariat und U-plus Pflicht.**
Bei Praktikum und Fachbereich muss sie leer bleiben — dort entsteht kein Konto, weder beim
Anlegen noch beim Nachtragen in der Akte (`api.pruefeEmailZurArt`). Die Adresse ist keine
Kontaktangabe, sondern der Schlüssel: Mit ihr entsteht sofort das Anmeldekonto, und weil der
Anmeldeweg eine Zugangsanfrage nur anlegt, wenn zu der Adresse GAR KEIN Konto existiert,
findet die spätere Selbstanmeldung genau diesen Eintrag. Ohne sie stand die Person danach
zweimal in der Leserdatei — Ausweis und Ausleihen am ersten Eintrag, die Anmeldung am
zweiten. Freigeschaltet wird das Konto nur, wenn der Anlegende `manage_users` hat; sonst
entsteht eine Zugangsanfrage wie bei der Selbstanmeldung. Die Adresse steht dabei an genau
EINER Stelle, am Konto (`benutzer.email`, `UNIQUE lower(email)`) — eine zweite Spalte an der
Leserzeile gibt es bewusst nicht. Die Akte liest sie vom Konto; fehlt sie, lässt sie sich dort
nachtragen, ändern lässt sie sich nur in „Benutzer & Rechte" (`internal/api/leser/leser_schul_email.go`).

**Lehnt der Server beim Anlegen eines Lesers eine Angabe ab, steht sein Satz an ihrem Feld** wie
bei den Konten (§12.2): eine ungültige, fremde oder schon vergebene Schul-E-Mail, eine vergebene
Ausweisnummer oder die Nummer eines Buchs, Klasse und Geburtsdatum (`feld` in der Antwort).
Wechselt die Art danach zu Schüler, Praktikum oder Fachbereich, fällt das Feld samt Satz weg, und
die Adresse geht nicht mit; bei U-plus ebenso die LDAP-Kennung. Was
fehlt, steht nach „Speichern“ an jedem Feld auf einmal. Ein Doppeleintrag (beim Schüler Name und
Geburtsdatum, beim Kollegium der Name) betrifft kein Feld allein; ihn meldet wie jeden anderen
Fehler der Dialog „Nicht angelegt“ mit „Erneut versuchen“.

**Ausweise:** Alle Leser ziehen ihre Nummer aus einem Nummernkreis, und
alle neuen Nummern tragen die Vorsilbe `A-` (§1). Eine `A-`-Nummer vergibt das Programm nur
einmal, auch nachdem sie verschwunden ist — endgültig gelöscht, anonymisiert, zusammengeführt,
geleert oder umgeschrieben: Die Tabelle `ausweisnummern_ausgeschieden` hält sie
als bloße Zahl fest, ohne Person, und der Generator zählt über sie hinweg. Eine alte Karte
findet danach an der Theke niemanden. Von Hand bleibt eine frühere Nummer eintragbar, etwa die
alte Karte eines Schülers, der zurückkommt. Die Aufschrift der gedruckten Karte
richtet sich nach der Art — „Schülerausweis", „Lehrerausweis" (Lehrkraft und LiV) oder
„Leserausweis" (die Sonderkonten); eine Gültigkeit trägt nur
der Schülerausweis, weil ein Ausweis im Kollegium mit keinem Schuljahr abläuft. Ihr Jahr rechnet
das Programm bei jedem Druck aus der Klasse (`internal/ausweis`), der Tag ist der 31.07., das
Ende des Schuljahres: im Hauptschulzweig bis zum Ende von Jahrgang 9, in der übrigen Mittelstufe
bis zum Ende von 10, auch im Gymnasialzweig, weil offen ist, wer in die Oberstufe geht. Ab
Jahrgang 11 ist jede Klasse Oberstufe, gleich wie sie heißt, und bekommt einen neuen Ausweis bis
zum Ende von 13. Lässt sich aus der Klasse nichts ableiten, wird nichts geraten; in der Akte ist
das Jahr für einen Druck änderbar.

---

## 13. Katalogisierung & Medienverwaltung

Das System bietet umfassende Werkzeuge zur Pflege des Buchkatalogs:

- **Titel ohne Exemplar stehen in keinem Katalog** (Antwort der Schule auf die Sichtung vom
  16.09.2026): Katalogliste (`GET /api/books`), Theken-Suche, Aktionssuche der Omnibox und der
  Portal-Reiter „Schulbücher“ samt PDF zeigen nur Titel mit mindestens einem nicht ausgesonderten
  Exemplar, der Zulauf zählt als vorhanden; ein Prädikat, `repository.sqlTitelHatExemplar`. Bei
  zusammengefassten Auflagen genügt im Portal-Reiter das Exemplar einer Auflage. Der Titel bleibt in
  der Tabelle, sonst legte ihn jemand ein zweites Mal an: Die Titel-Verwaltung erreicht ihn über
  „Ohne Exemplare“ (`?bestand=ohne`, dasselbe Prädikat verneint). Öffentlicher Katalog und Monitor
  haben eine engere Regel (`OeffentlichSichtbar`: kein Lernmittel, kein Zulauf); _Mein Portal_ zeigt
  auch Lernmittel und bestellte Titel (§4.2).
  - **Anlegen:** Trägt die ISBN schon ein Titel, antwortet die Dublettenkontrolle mit 409 und nennt ihn
    (`vorhanden`), beim Anlegen und beim Ändern. Die Maske fragt schon bei der Eingabe der ISBN, mit
    derselben Abfrage wie das Speichern (`GET /api/books/vorhanden`), und bietet „Vorhandenen Titel
    öffnen?“ an; dort wird der Bestand eingetragen. Für eine vergebene ISBN werden die Katalogdienste
    nicht gefragt. Lässt sich der Katalog nicht fragen, arbeitet die Maske weiter, und das Speichern
    prüft noch einmal.
  - **Ohne ISBN:** Pflicht ist der Titel, die ISBN darf fehlen (Zeitschriften, Spiele, alte Bücher; die
    Übernahme aus der bisherigen Bibliothekssoftware lässt falsche und doppelte Nummern weg). Beim Ändern prüft die Tür die ISBN nur,
    wenn sie sich ändert. Beim Anlegen ohne ISBN nennt sie einen Titel mit gleichem Titel, Autor und
    Auflage (409 mit `gleicherTitel`); die Maske fragt „Ist es dasselbe Medium?“, weil Hefte und Bände
    gleich heißen, und legt nach „Anderes Medium“ an.
  - Ein neues Buch beginnt mit einem Exemplar; steht dort 0, sagen Hinweis und Meldung, dass der Titel
    nur unter „Ohne Exemplare“ steht. Mit der Kamera scannt man die ISBN im Feld der Maske; einen
    eigenen Knopf oder ein zweites Fenster dafür gibt es nicht.
  - Belegt: `internal/repository/titel_bestand_pg_test.go`, `titel_ohne_exemplar_pg_test.go`,
    `internal/api/katalog/dublette_nennt_den_titel_pg_test.go`, `buch_vorhanden_pg_test.go`,
    `titel_ohne_isbn_pg_test.go`, `frontend/e2e/buch-anlegen-auffindbar.spec.js`, `buch-ohne-isbn.spec.js`
    und die Tests der Maske in `frontend/src/inventur/lib/` (`buch_speichern`, `AdminBuchAktionen`,
    `IsbnFeld`, `BuchFormular`, `buchFormularRegeln`).
- **Mehrjahresband** (Antwort der Schule auf die Sichtung vom 16.09.2026): Das Kästchen am Titel (nur
  bei Lernmitteln) lässt das Buch beim Kind bis zum Ende von `jahrgang_bis` der Spanne „Im Unterricht
  von … bis“; eine zweite Zahl gibt es nicht. Die Frist ist der Stichtag des Schuljahres, in dem das
  Kind `jahrgang_bis` beendet (`internal/service/frist.go`); der Rückgabetermin der Klasse geht das Buch
  nichts an. Hat der Büchertausch begonnen, rechnet die Frist vom folgenden Schuljahr aus, und eines
  der Jahre steckt in diesem Sprung. Der Schalter gilt nur an einem Lernmittel mit einer Spanne über
  mehr als einen Jahrgang, an beiden Türen (`internal/repository/titel_spanne.go`) und in der Datenbank
  (`chk_mehrjahresband_spanne`). Belegt: `internal/service/lmf_frist_termintag_pg_test.go`,
  `internal/repository/mehrjahresband_am_titel_pg_test.go`.
- **Jahrgang am Titel: „unbekannt“ ist eine eigene Angabe** (entschieden am 24.09.2026): „Im Unterricht von Jahrgang … bis“ ist ganz eingetragen oder gar nicht; ohne Eintrag ist der Jahrgang unbekannt (`jahrgang_von` und `jahrgang_bis` NULL). Eine Vorgabe gibt es nicht, sonst wäre ein Titel ohne Angabe von einem für diese Jahrgänge nicht zu unterscheiden. Die Inventur nach Klasse und der Filter „Jahrgang“ im Portal treffen nur Titel mit Spanne. Regel an beiden Türen: `repository.PruefeJahrgangsSpanne`, in der Datenbank `chk_jahrgang_spanne`. Eine „Klasse“ am Titel gibt es nicht (entschieden am 08.10.2026: Was die Zahl meinte, war nicht belegt, und mehrjährige Bände trugen ein einziges Jahr). In der Maske geht „bis“ mit „von“ mit, solange es leer ist oder dieselbe Zahl zeigt. Jeder Weg, auf dem ein Jahrgang ins Programm kommt, schreibt die Spanne: Die Übernahme aus der bisherigen Bibliothekssoftware liest sie aus Signatur („LMF Bio 7“) und Interessenkreis („Sekundarstufe 1“ → 5 bis 10), der Listenimport die Spalte „klasse“ als N bis N, und die ISBN-Abfrage schlägt eine Spanne nur vor, wenn der Titel sie eindeutig als Schulstufe nennt („Klasse 7“, „Klassen 7–10“, „5./6. Schuljahr“), nicht bei „Band 2“, „Level 9“, einer Grenze („ab Klasse 5“), einer Aufzählung oder einer Zahl außerhalb von 5 bis 13 (`stufenAusText`, die Fälle in `internal/katalogdienste/fach_und_jahrgang_test.go`); die Maske trägt nur beide Zahlen zusammen ein. Gemessen am 08.10.2026 an 1.216 Titeln, die die DNB zu den Stufenwörtern liefert: 259 bekommen eine Spanne, 337 einen einzelnen Jahrgang. Belegt außerdem: `internal/api/katalog/jahrgang_vorgabe_pg_test.go`, `internal/repository/jahrgang_unbekannt_pg_test.go`, `internal/repository/inventurlauf_pg_test.go`, `internal/api/katalog/isbn_suche_test.go`, `internal/api/portal/schulbuecher_pg_test.go`, `frontend/e2e/feld-roundtrip.spec.js`, `frontend/e2e/portal-schulbuecher.spec.js`, `isbnAbfrage.test.js`, `BuchEingabefelderKategorisierung.jahrgang.svelte.test.js`.
- **Auflagen eines Schulbuchs:** Eine neue Auflage ist ein eigener Titel mit eigener ISBN (andere
  Seitenzahlen), und jedes Exemplar bleibt an seiner Auflage. Auflagen desselben Buchs lassen sich
  zusammenfassen, nur Lernmittel: Sie tragen dieselbe `werk_id` (Tabelle `werke`, ohne Namen; jede
  Ansicht zeigt die neueste Auflage), gelesen über `COALESCE(werk_id, id)`. Geschrieben wird nur in
  `internal/repository/auflagen.go`, nicht beim Speichern der Titelmaske: Gehören zwei Titel schon zu
  verschiedenen Büchern, werden alle zu einem; ein Werk mit weniger als zwei Titeln fällt weg, auch
  wenn ein Titel gelöscht wird. „Die neueste Auflage“ ist das jüngste Erscheinungsjahr, bei gleichem
  oder fehlendem Jahr die zuletzt angelegte (`repository.sqlNeuesteAuflageZuerst`). Zusammenfassen und
  Lösen verlangen `edit_books`.
  - **Titelmaske:** Der Abschnitt _Auflagen_ steht bei jedem Lernmittel und bei jedem Titel, der
    schon zu einem Buch gehört, sonst ließe er sich nicht lösen. Lösen fragt nicht nach, weil es sich
    zurücknehmen lässt und nichts löscht. _Andere Auflage zuordnen_ findet auch Titel ohne Exemplar,
    denn eine alte Auflage hat oft keins mehr, und sagt vor dem Klick, wenn weitere Auflagen mitkommen.
  - **Neue Auflage bestellen** (Zeilenmenü im Bestellbedarf): Die ISBN holt den Titel aus dem Katalog
    oder der DNB; erst die Bestätigung führt ihn als Lernmittel, fasst ihn mit der Zeile zusammen und
    legt ihn in den Warenkorb („Der Besteller legt das Werk an“, entschieden am 23.09.2026; Recht
    `create_orders`).
  - **Gezählt wird am Buch:** im Bestellbedarf (§7), in der Klassensatz-Übersicht (§4.3), im
    Medienkatalog (eine Kachel je Buch, oben die getroffene oder die neueste Auflage, Bestand als
    Summe, Aufschlüsselung beim Zeigen; erst die Anzeige fasst zusammen, weil Titel-Verwaltung und
    Zuordnen-Dialog jede Auflage einzeln brauchen, `buecherJeBuch`) und im Portal-Reiter
    „Schulbücher“ (die Fach-Zahlen zählen Bücher; das PDF setzt unter den Titel, was bestellt ist,
    und die Aufschlüsselung; `auflagenBeschriftung` in `internal/pdf/schulbuecher.go` ist der Zwilling
    der Browser-Regel, beide lesen die Prüffälle aus `auflagenText.faelle.json`).
  - **An der Theke:** Bekommt ein Kind eine andere Auflage, als Kinder seiner Klasse sie gerade haben
    (nur offene Ausleihen aktiver Kinder), trägt die Antwort `auflagen_hinweis`: Klasse und Auflagen
    mit der Zahl der Kinder, keine Namen. Die Theke blitzt orange und zeigt die Zeile über dem Konto
    (entschieden am 25.09.2026: wie die Fremdrückgabe, kein Dialog; §18.6). Gefragt wird nach dem
    Commit; ein Fehler dabei hält die Buchung nicht auf.
  - **Dieselbe ISBN in der anderen Länge:** Eine zehnstellige ISBN mit richtigem Prüfzeichen wird an
    jeder Tür dreizehnstellig gespeichert (`isbn_normalform`, in Go `isbnutil.Normalform`); Titelsuche,
    Maske und Suchfelder finden beide Längen. Mit falschem Prüfzeichen bleibt sie zehnstellig und wird
    mit keiner anderen gepaart: Die Rechnung führte auf die ISBN-13 eines anderen Buchs.
  - **Keine Vorschlagsliste zum Zusammenfassen:** Am Testserver standen am 25.09.2026 nur zwei
    Lernmittel mit gleichem Titel und Verlag, und höchstens eines der beiden hatte Exemplare;
    zusammengefasst wird deshalb beim Nachbestellen und von Hand. Die Zählung sah nur gleiche Titel,
    eine Neuauflage unter geändertem Titel nicht.
  - Belegt: die Tests mit „auflage“ im Namen (Go, Vitest, `frontend/e2e/auflagen-*.spec.js`), dazu
    `KlassenBuchKachel.test.js`, `BuchKarte.test.js`, `startseiten_api.test.js`, `BestellSuche.test.js`,
    `internal/api/portal/schulbuecher_pg_test.go`, `internal/pdf/schulbuecher_test.go` und für die
    ISBN-Längen `internal/pkg/isbnutil/normalform_test.go`, `internal/repository/isbn_normalform_pg_test.go`,
    `internal/api/katalog/isbn_eine_laenge_pg_test.go`.
- **Titel zusammenführen** (entschieden am 22.10.2026): Steht dasselbe Buch zweimal im Katalog, etwa einmal ohne und einmal mit ISBN angelegt, macht die Titelmaske einen Titel daraus (Knopf _Zusammenführen_, Dialog _Mit anderem Titel zusammenführen_; eigenes Recht `merge_books`, denn danach fehlt einer der beiden). Es bleibt der Titel mit ISBN, hat der andere keine, der offene; der Dialog fragt nicht danach (entschieden am 23.10.2026). Regeln in `internal/repository/titel_zusammenfuehren.go`: Der bleibende behält Kennung und Angaben, was ihm fehlt, füllt der andere auf, auch die ISBN (leer heißt unbekannt, außer beim Schulzweig, wo leer „für alle Zweige“ heißt; ist einer ein Lernmittel, ist es der bleibende auch; der Mehrjahresband kommt mit dem Jahrgang). Exemplare samt Ausleihen, Vormerkungen (von zweien desselben Lesers bleibt die fortgeschrittenere, sonst die ältere), Reservierungen, Bestellpositionen, Meldungen, Schlagworte und Klassenzuordnungen wandern; war der andere Titel Auflage eines Buchs, tritt der bleibende an seine Stelle. Hat ein Leser den einen Titel vorgemerkt und ein Exemplar des anderen ausgeliehen, fällt die Vormerkung wie nach einer Ausleihe, und ein Buch, das sie im Abholfach hielt, geht an den Nächsten (`loescheErfuellteVormerkungenUndRueckeNach`). Ein freies Exemplar des einen Titels geht danach nicht ins Abholfach für den, der auf den anderen wartet: Still zugeteilt hieße die Vormerkung abholbereit, während das Buch im Regal steht. Es steht auf der Liste „Für Schüler zurücklegen“ (§4.1). Das Protokoll hält beide Stände und alle gewanderten Zeilen (`TITEL_ZUSAMMENGEFUEHRT`). Tragen beide eine ISBN, sind es zwei Ausgaben: 409 mit dem Hinweis auf _Andere Auflage zuordnen_. Die Vorschau läuft durch denselben Weg und nimmt ihn zurück; sie nennt den Titel danach mit ISBN und Zahl der Exemplare, und eine verdoppelte Zahl zeigt, dass beide dieselben Bücher trugen. Belegt: `internal/repository/titel_zusammenfuehren_pg_test.go`, `titel_zusammenfuehren_felder_test.go`, `internal/api/katalog/titel_zusammenfuehren_pg_test.go`, `TitelZusammenfuehrenDialog.test.js`, `zusammenfuehrenVorschau.test.js`, `BuchFormular.zusammenfuehren.svelte.test.js`, `frontend/e2e/titel-zusammenfuehren.spec.js`.
- **Fächer & Signaturen:** Ein Buch trägt ein Fach (`systematik_kategorien`) und eine Signatur, die Aufschrift auf dem Buchrücken. Zur Signatur gehört ein Name (`signatur_namen`): Er kommt aus der bisherigen Bibliothekssoftware mit oder entsteht beim Anlegen, auch im Feld am Buch und bei der Bestellung. Welche Signaturen es gibt, sagen die Titel, die eigenen Signaturen von Exemplaren und diese Namen zusammen. Die DNB liefert weder Signatur noch Fach; das Fach schlägt das Programm aus dem Text des Titels vor (`automatischeKategorisierung` in `internal/katalogdienste/fach_und_jahrgang.go`), die Übernahme aus der bisherigen Bibliothekssoftware leitet es aus Signatur und Schlagworten ab (siehe unten).
- **Signatur am Exemplar:** Ein Exemplar kann unter einer anderen Signatur stehen als sein Titel, etwa
  fünf von dreißig im Klassensatz-Regal (`buecher_exemplare.signatur`, Migration 204). Ohne eigene trägt
  es die des Titels und folgt ihr, wenn die Titelmaske sie ändert; eine eigene bleibt dabei stehen. Wo
  das Programm nach Signatur sucht, sortiert, zählt oder druckt, gilt die des Exemplars
  (`repository.sqlExemplarSignatur`): Etikett, Theke, Signaturen-Liste und Regalansicht (ein Titel steht
  unter jeder Signatur, die eines seiner Exemplare trägt, mit den Exemplaren dort; ein ausgesondertes
  zählt dort nicht mehr), Suche, Inventur nach
  Signatur, Zugangs- und Abgangsbuch, Bestandsexport und Bücherliste. Geändert wird sie in der Buchakte
  und im Bücherstapel für die markierten Exemplare (_Signatur ändern_, `PUT /api/exemplare/signatur`, Recht
  `edit_copies` wie Standort und Eigentum). Das Feld schlägt vor wie das Feld „Signatur“ der Titelmaske; das Kästchen
  _Signatur des Titels nehmen_ nimmt die eigene weg, eine Eingabe gleich der des Titels ebenso. Alter und
  neuer Wert stehen im Protokoll. Stehen die Exemplare im Bestand unter mehreren Signaturen, nennt der
  Kopf der Akte jede mit ihrer Zahl („Pa / Fri: 25 Exemplare · KS 11 / Fri: 5 Exemplare“), unter einer
  nur sie; die Karte eines Exemplars nennt nur eine eigene. Die Kachel im Medienkatalog und der
  Treffer an der Theke nennen dieselben Signaturen ohne die Zahlen, die häufigste zuerst („Pa / Fri ·
  KS 11 / Fri“), die Kachel über alle Auflagen des Buchs; was nicht in den Platz passt, nennt die
  Sprechblase (`signaturenDesBuchs` in `frontend/src/lib/utils/exemplarSignaturen.js`). Ebenso die
  Titel eines Fachs in der Statistik, am Bildschirm und im Ausdruck (`signaturenDerZeile`). Am Handy
  steht die Signatur in der Kachel über dem Bestand, wenn beide nicht nebeneinander passen; eine
  Sprechblase gibt es am Finger nicht, die ganze Signatur zeigt die Akte. Die bisherige
  Bibliothekssoftware führt die Signatur am Exemplar: Die
  Übernahme gibt dem Titel die häufigste und jedem Exemplar mit einer anderen diese als eigene.
  Bedienung: Hilfe, Blatt „Buchakte: Exemplare“. Belegt: `internal/repository/exemplar_signatur_pg_test.go`,
  `internal/api/katalog/exemplar_signatur_pg_test.go`, `internal/altsoftware/schreiber_pg_test.go`,
  `ExemplarSignaturDialog.test.js`, `BuchakteKopf.signatur.test.js`, `ExemplarZustand.test.js`,
  `exemplarSignaturen.test.js`, `BuchKarte.test.js`, `OmniboxTreffer.test.js`,
  `frontend/e2e/exemplar-signatur.spec.js`.
- **Standort am Exemplar:** Der Standort sagt, wo ein Exemplar steht, wenn nicht an seinem Platz nach
  der Signatur („Bibliothek, Regal 3B“); er gehört zum Exemplar. Ein neues Exemplar erbt ihn, wenn alle
  Exemplare des Titels im Bestand denselben tragen (`repository.sqlGeerbteTexte`, eine Regel für
  jeden Weg, der ein Exemplar anlegt). Die Übernahme aus der bisherigen Bibliothekssoftware bringt ihn je Exemplar mit. Geändert wird
  er ohne Pflicht-Grund, weil er auf keine Rechnung und kein Papier wirkt; alter und neuer Wert stehen
  im Protokoll (`internal/repository/exemplar_freitext.go`, ein Schreibweg für beide Stellen): in der
  Buchakte und im Bücherstapel für die markierten Exemplare, in der Titelmaske für alle. Ihr Feld „Standort“ neben der
  Signatur zeigt den Ort, wenn alle Exemplare im Bestand denselben tragen (dieselbe Bedingung wie das
  Erbe); sonst bleibt es leer und nennt darunter die Aufteilung. Ein geänderter Wert gilt beim Speichern
  für alle Exemplare, die nicht ausgesondert sind, auch für bestellte und für die, die dasselbe
  Speichern mit dem Bestand anlegt; leer nimmt ihn allen. Beim Anlegen eines Titels bekommen die neuen
  Exemplare ihn wie bei der Übernahme ohne Protokolleintrag. Ohne Exemplar lehnt das Speichern ab,
  statt den Wert still zu verwerfen. Die Exemplarliste der Maske nennt ihn nicht, weil das Feld ihn
  schon nennt (Wie Google: Drive zeigt den Ort an jeder Datei nur in Ansichten, die Dateien aus
  verschiedenen Ordnern mischen). Die Bestandsliste nennt ihn je Exemplar. Am Titel steht nur der Ort,
  wenn alle Exemplare im Bestand dort stehen, sonst an jedem Ort die Zahl mit dem Wort („Keller:
  28 Exemplare · Lehrerschrank: 2 Exemplare“): Eine nackte Zahl hinter „Regal 3B“ läse sich als Teil
  des Ortes. Eine Regel (`standortZeile` in `utils/standorte.js`) für Titel-Verwaltung, Buchakte,
  Feld „Standort“ und Bücherliste. Bedienung: Hilfe, Blätter „Buchakte: Exemplare“ und „Titel
  bearbeiten: An der Schule“.
- **Hinweis beim Scannen:** Was die Theke wissen muss, wenn sie das Buch in der Hand hat („1 CD hinten
  im Buch“). Er steht am Exemplar (`buecher_exemplare.hinweis`, höchstens 255 Zeichen) und geht dieselben
  Wege wie der Standort: Das Feld der Titelmaske gilt für alle Exemplare, neue erben ihn unter derselben
  Bedingung, jede Änderung steht mit altem und neuem Wert im Protokoll. An einem einzelnen Exemplar
  ändert ihn der Status-Dialog der Buchakte. Er ist kein Zustand: Sperren, Aussondern und die Rückkehr
  lassen ihn stehen, anders als die Notiz. Die Theke zeigt ihn bei Ausleihe und Rückgabe (§18.6), die
  Exemplarkarte und die Bestandsliste nennen ihn. Die Übernahme aus der bisherigen Bibliothekssoftware
  bringt Rückgabehinweis, Ausleihtext und Bemerkung als Hinweis mit; an Daten, die eine ältere Fassung
  übernommen hat, füllt ihn Migration 220 aus der Herkunft. Belegt:
  `internal/api/katalog/titel_exemplartexte_pg_test.go`, `internal/api/katalog/exemplar_hinweis_pg_test.go`,
  `internal/api/theke/hinweis_am_exemplar_pg_test.go`, `internal/repository/exemplar_freitext_erben_pg_test.go`,
  `internal/db/hinweis_am_exemplar_migration_pg_test.go`.
- **Bücherstapel:** Bücher verschiedener Titel nacheinander scannen und zusammen umstellen oder löschen,
  etwa beim Aussortieren oder wenn ein Regal umzieht. Den Reiter im Medienkatalog hat nur, wer Exemplare
  bearbeiten oder löschen darf (`edit_copies`, `delete_copies`). Die Leiste mit _Signatur ändern_, _Standort
  ändern_, _Eigentum ändern_ und _Löschen_ ist die der Buchakte, mit denselben Türen, Rechten, Gründen und
  Protokolleinträgen.
  - Jedes gescannte Buch steht mit Haken oben in der Liste, ein zweites Mal gescannt weiter nur einmal.
    Was keinen Haken mehr hat, weil es erledigt oder abgewählt ist, geht mit dem nächsten Scan: So beginnt
    ein neuer Stapel, ohne dass jemand den alten leeren muss. Was der Server nicht löscht, etwa ein
    verliehenes Buch, behält den Haken, und die Meldung nennt den Grund.
  - _Stapel leeren_ rechts über der Liste ist für Bücher, die gescannt, aber nicht bearbeitet sind: Sie
    behalten sonst den Haken und wären bei der nächsten Aktion dabei. Es leert nur die Liste und fragt
    nicht nach (wie die Download-Liste von Chrome); „Rückgängig“ in der Meldung legt die Bücher mit ihren
    Haken zurück, unter die seither gescannten.
  - Gehören die Bücher zu verschiedenen Titeln, wechselt _Signatur ändern_ nur das Regal: Was nach dem
    Schrägstrich auf dem Etikett steht, behält jedes Buch; steht da nichts, gilt das Kürzel aus Autor und
    Titel (`kuerzelDesBuchs`, `kuerzel` in `PUT /api/exemplare/signatur`).
  - Kein Buch fehlt still: Scans während einer Anfrage warten (`utils/scanReihe.svelte.js`, dieselbe Reihe
    wie in der Inventur), und eine unbekannte Nummer, ein ausgesondertes Buch oder ein Scan in ein offenes
    Fenster melden sich mit Ton.
  - Der Stapel bleibt liegen, wenn zwischendurch jemand an der Theke steht, und geht mit dem Abmelden
    (`stores/buecherstapel.svelte.js`).
  - Bedienung: Hilfe, Blatt „Bücherstapel“. Belegt: `Buecherstapel.test.js`,
    `internal/api/katalog/buecherstapel_pg_test.go`, `frontend/e2e/buecherstapel.spec.js`.
- **Bücherliste:** In „Suche & Filter“ angekreuzte Bücher kommen als Liste aufs Papier, nach Signatur
  geordnet, mit ihrem Namen als Zwischenüberschrift. Die Zeilen kommen aus der geladenen Katalogliste
  (`utils/buecherlisteDruck.js`), dieselben Zahlen wie auf den Kacheln; das Blatt setzt der Server wie
  bei Mahnliste und Fehlbestand (`utils/listenDruck.js`). Ein Buch in mehreren Auflagen ist ein Kreuz und
  eine Zeile; tragen die Auflagen oder einzelne Exemplare verschiedene Signaturen, steht es an jeder, mit
  den Zahlen und Standorten der Exemplare dort (`signaturen` in `GET /api/books`).
  _verliehen_ steht nur, wenn ein Exemplar verliehen ist (`verliehen` in `GET /api/books`): Ein Titel,
  dessen Exemplare gesperrt oder für Schüler zurückgelegt und vorgemerkt sind, hat ebenso wenig ein freies, und
  auf seine Rückgabe wartet man vergeblich; er heißt _nicht ausleihbar_. Verteilen sich die Exemplare auf mehrere
  Plätze, nennt der Standort an jedem die Zahl. Die Auswahl steht in `inventur/lib/buecherAuswahl.svelte.js`:
  Sie überlebt eine andere Suche und einen anderen Reiter, aber nicht das Verlassen des Medienkatalogs.
  Unter der Überschrift stehen die Suchtexte, unter denen angekreuzt wurde; eine Nummer (Barcode, ISBN) ist
  kein Thema. Belegt: `buecherlisteDruck.test.js`, `buecherAuswahl.test.js`,
  `KatalogSuche.buecherliste.test.js`, `frontend/e2e/buecherliste.spec.js`,
  `internal/repository/titel_liste_verliehen_pg_test.go`.
- **Titel ändern: nur die genannten Felder:** `PUT /api/books/{id}` schreibt am Titel nur die Felder, die die Anfrage nennt; ein Feld, das fehlt, bleibt, wie es ist (`titelFelder` und `sqlTitelAendern` in `internal/repository/titel_aendern.go`, `leseAenderung`). Die Maske schickt nur, was geändert wurde. Haben zwei Plätze denselben Titel offen, überschreibt keiner, was er nicht angefasst hat; ändern beide dasselbe Feld, gilt der spätere Eintrag (§20). Ein neues Feld am Titel braucht einen Eintrag in `titelFelder`. Belegt: `internal/repository/titel_aendern_test.go`, `frontend/e2e/buchmaske-zwei-plaetze.spec.js`.
- **Systematik & Schlagworte** (`edit_systematik` für Signaturen und Fächer, `edit_keywords` für
  Schlagworte): Signaturen, Fächer und Schlagworte stehen als drei Reiter
  unter System, nicht im Medienkatalog und nicht in den Einstellungen: Gepflegt werden sie ein paar Mal im
  Jahr, und sie bestimmen nicht, wie das Programm arbeitet. Im täglichen Weg fehlen sie nicht: Eine
  Signatur und ein Schlagwort entstehen am Buch und bei der Bestellung, und „Suche & Filter“ findet die
  Bücher einer Signatur. Wer Bücher nur ansehen darf (Helfer), hat den Punkt nicht. Jeder
  Reiter folgt seinem Recht; Signaturen und Fächer verlangen dazu `view_books`, denn Fächer und die Bücher
  einer Signatur liest der Server nur damit. Eine Signatur umbenennen oder löschen und ein Fach von
  Hand anlegen, umbenennen oder löschen geht nur dort. Belegt: `menue.test.js`, `Systematik.test.js`,
  `Medienkatalog.test.js`, `frontend/e2e/signaturen.spec.js`, `frontend/e2e/rundgang-rechte.spec.js`.
- **Hilfe:** die letzte Zeile der Seitenleiste. Sie öffnet das Kapitel der Seite, von der man kommt, und zeigt
  nur die Blätter, deren Rechte der Benutzer hat. Eine Zeile mit eigenem Recht fehlt ohne dieses Recht;
  bleibt keine übrig, fehlt das Blatt („Das Schuljahr: was wann dran ist“). Die Suche verlangt jedes Wort der
  Frage: Was jemand anders nennt als der Text, etwa „Referendar“ statt LiV, steht als Suchwort am Blatt (Zeile
  `~` in `hilfe/text/`), nicht als Synonymliste im Code. „Erste Schritte“, „Suchen und finden“ und „Wörter erklärt“
  hat jeder, deshalb steht die Zeile bei jedem angemeldeten Konto, auch ganz ohne Recht; ein Konto, dessen
  Rechte keine eigene Seite öffnen, beginnt dort. Aufgenommen ist nur, was am
  laufenden Programm geprüft ist. Der Text steckt in der Oberfläche
  und kommt nicht vom Server, damit „Ohne Netz weiterarbeiten“ auch ohne Netz zu lesen ist; die Bilder lädt
  der Browser, wenn jemand ein Blatt öffnet. „Wer darf das?“ nennt das Recht und keine Rolle: Welche Rolle es
  hat, kann ein Admin ändern. Ein Scan in der Hilfe landet in ihrer Suche und bucht nichts, das Konto an der
  Theke bleibt offen. Belegt: `hilfeInhalt.test.js`, `Hilfe.test.js`, `frontend/e2e/hilfe.spec.js`.
- **Schlagworte:** frei eintragbar, mehrere je Titel, mit Vorschlägen aus dem Bestand (beim Öffnen
  die 500 häufigsten, beim Tippen die Treffer über alle Wörter). Buchformular, Bestellkorb und die
  Auswahl in „Suche & Filter“ schreiben über einen Pfad, `repository.SetzeSchlagworte`: Leerraum wird
  zusammengezogen, Doppelte fallen, höchstens 300 Wörter je Titel (Die bisherige Bibliothekssoftware führt
  bis zu 282) und 80 Zeichen je Wort, das Eingabefeld sperrt an denselben Grenzen (`ui/ChipFeld`,
  `internal/repository/schlagworte_grenzen_zwilling_test.go`).
  Gehen zwei Titel ineinander auf, können es mehr als 300 sein: Keins fällt weg, und die Liste lässt sich
  danach kürzen, aber nicht verlängern.
  Eine vorhandene Schreibweise gewinnt, denn die Identität eines Worts ist seine Kleinschreibung
  (eindeutiger Index auf `lower(wort)`).
  - **Pflege** im Reiter _Schlagworte_ (`edit_keywords`): Gesucht wird am Server über Wörter
    und Verweise, höchstens 200 Zeilen je Antwort mit der Zahl der Treffer (Die bisherige Bibliothekssoftware bringt tausende Wörter mit).
    Umbenennen und Zusammenführen ändern alle Titel auf einmal und lassen die alte Schreibweise
    wahlweise als **Verweis** stehen (Pflichtfeld `alte_als_verweis`, das Kästchen steht auf
    „behalten“). Ein Verweis leitet eine Schreibweise auf ein Wort („Tierfantasy“ → „Fantasy“); wer ihn
    am Titel einträgt, bekommt das Ziel. Löschen nimmt ein Wort aus allen Titeln, Verweise darauf
    fallen mit, einzeln oder mehrere, alle oder keins. Die Datenbank hält die Regeln der Verweise per
    Trigger mit Sperre: kein Verweis auf sich selbst, keine Kette, kein Titel an einem Verweis, kein
    Verweis als Filter.
  - **Themenliste:** Ein Thema ist ein Schlagwort. _Schlagwort hinzufügen_ gibt es in „Suche & Filter“
    allen angekreuzten Büchern auf einmal, an allen Auflagen (`PUT /api/buecher/titel/schlagwort`,
    `edit_books`); ihre übrigen Schlagworte bleiben. Die Seite zeigt nur Titel mit Exemplar: Eine
    bestellte, noch nicht gelieferte Auflage bekommt das Wort nicht mit. Eine zweite Art von Liste
    gibt es nicht: Unter dem Wort findet jede Suche die Bücher wieder, es steht über der gedruckten
    Bücherliste und auf Wunsch als Filter in _Mein Portal_. Alle oder keiner, höchstens 1.000 Titel auf einmal
    (`repository.SetzeSchlagwortAnTiteln`). „Rückgängig“ in der Meldung nimmt es nur den Titeln, die es
    dabei bekommen haben. Vorbild sind die Labels in Gmail: ankreuzen, oben das Label wählen.
  - **Suche:** Medienkatalog, öffentlicher Katalog und _Mein Portal_ finden einen Titel auch über seine
    Schlagworte und die Verweise darauf, seine Reihe und seine Fremdsprachen (unten), als Teilstring ohne
    Rücksicht auf Groß- und Kleinschreibung;
    ein Wort nur aus Ziffern trifft wie in Titel, Autor, Fach und Signatur nur als ganze Zahl,
    führende Nullen nicht gezählt („2“ findet „02“).
    Die Regel steht einmal in `internal/repository/schlagworte_suche.go` und löst ein Wort auf wie der
    Schreibpfad (`coalesce(verweis_auf, id)`): als Bedingung am Server und als Wörter je Titel in der
    Katalogliste (`suchwoerter`), weil „Suche & Filter“ im Browser sucht.
  - **Filter im Portal:** Die markierten Wörter stehen in _Mein Portal → Reservieren & Melden_ als
    Filter-Chips unter der Suche (eins wählbar, ein zweiter Klick nimmt es zurück), nur solche, zu
    denen der Katalog des Kollegiums einen Titel zeigt. Gefiltert wird über `schlagwort_id` (§4.2):
    ohne Suchtext alle Titel des Worts, mit Suchtext die, die beides treffen. Der öffentliche Katalog
    nimmt nur einen Suchtext.
  - **Vorschläge aus der DNB:** Entsteht ein Titel beim Bestellen neu aus der DNB, gleicht der Server die Gattungsbegriffe (655 $a) und die freien Verlagswörter (653 $a ohne Vorsatz wie „(Zielgruppe)“) gegen die eigene Liste ab (`repository.ladeSchlagworteAusStichwoertern`). Vorgeschlagen wird nur ein ganzes Wort, das schon ein Titel trägt, direkt oder über einen Verweis, sonst schlüge „Kriegsende“ „Krieg“ vor. Dazu kommen die Schlagwörter der Gemeinsamen Normdatei (MARC 600–651 mit `$2 gnd`) in der Schreibweise der Liste („Kafka <Franz>“, „Geschichte <1918-1933>“), gesucht unter beiden Formen; was die Liste nicht kennt, steht in eigener Zeile als _Neue Schlagworte aus der DNB_, nie vorbelegt: Die Normdatei ist ein festes Vokabular ohne Werbewörter, Verlagswörter kommen nur über die Liste. Eingetragen wird nur, was jemand anklickt, denn ein Satz nennt etwa „Deutsch“ für die Sprache. Für vorhandene Titel und im Buchformular gilt dieselbe Regel (`repository.LadeSchlagwortVorschlagAusDNB`, `GET /api/schlagworte/dnb-vorschlag?isbn=`): Die Tür fragt nur die DNB und schreibt nichts; angeboten wird nur, was der Titel noch nicht trägt, und nur zum Hinzufügen, Wort für Wort. Trägt ein vorhandener Titel kein Schlagwort, fragt die Oberfläche die DNB beim Öffnen von selbst, einmal je Fenster (`SchlagwortDnbVorschlag`, `vonSelbst`); trägt er welche, auf Knopfdruck. Gemessen am 30.09.2026 an Stichproben des Katalogisats: Von 50 Bücherei-Titeln ohne Schlagwort bekämen 26 einen Vorschlag; von 60 Titeln mit Schlagworten aus der bisherigen Bibliothekssoftware hätte die DNB für 26 weitere Wörter, im Median zwei bis drei je Titel. Kein Abgleich über den ganzen Katalog (entschieden am 30.09.2026).
  - **Aus der bisherigen Bibliothekssoftware:** Die Übernahme bringt alle Schlagworte der Titel mit (über
    `repository.SetzeSchlagworte`, [SCRIPTS.md](SCRIPTS.md) Abschnitt 1) und leitet das Fach aus ihnen
    ab, wo die Signatur keins nennt und die Schlagworte genau eins (`lmf.FachAusSchlagworten`);
    die Verweise kommen als Verweise mit (`internal/altsoftware/schreiber_verweise.go`). Die
    Interessenkreise der bisherigen Bibliothekssoftware kommen als
    Schlagworte hinter denen des Titels (entschieden am 30.09.2026): Zielgruppen wie „Lehrer“ oder
    „Sekundarstufe 2“, die die Bücherei als Filter in _Mein Portal_ markieren kann; ihre Stufe ergibt
    die Jahrgangsspanne, wo die Signatur keine nennt, das Fach nie.
  - Belegt: die Tests mit „schlagwort“ im Namen (Go, Vitest, Playwright), dazu
    `internal/api/portal/katalog_kollegium_pg_test.go`, `portalSuche.svelte.test.js`,
    `internal/katalogdienste/dnb_stichwoerter_test.go`, `internal/katalogdienste/dnb_nur_dnb_test.go`,
    `BuchEingabefelder.test.js` und `BestellSuche.test.js`.
- **Reihe und Sprache:** zwei Textfelder am Titel (`reihe`, `sprache`, Migration 221). Eigene Suchfelder oder
  Filter gibt es nicht; jede Suche nach Büchern findet darüber, „einfach deutsch“ die Reihe, „türkisch“ die
  Bücher auf Türkisch, auch die zweisprachigen.
  - **Deutsch als Sprache zählt nicht:** Fast jeder Titel ist deutsch, „deutsch“ fände sonst das ganze Haus
    statt der Bücher zum Fach (`fremdsprachen` in der Datenbank). Der öffentliche Katalog nennt die Sprache
    deshalb auch nur an Büchern, die nicht rein deutsch sind.
  - **Eine Schreibweise:** Die Datenbank ordnet die Sprachen an jeder Tür, „deutsch-türkisch“ wird
    „Deutsch, Türkisch“ (`sprachen_normalform`). Die Reihe steht ohne Bandnummer.
  - **Woher:** aus der Übernahme, bei neuen Titeln mit der ISBN aus der DNB (MARC 041 $a und 490 $a), die
    Sprache auch aus Google Books. Nennt die DNB als Reihe nur den Verlag („Carlsen“ von Carlsen), bleibt
    das Feld leer. Der Listenimport liest beide Felder nicht; der Abgleich mit der DNB trägt sie nach.
  - Belegt: `internal/db/reihe_und_sprache_migration_pg_test.go`,
    `internal/repository/titel_reihe_sprache_pg_test.go`, `internal/service/angaben_reihe_sprache_pg_test.go`,
    `internal/katalogdienste/dnb_reihe_sprache_test.go`, die geteilten Fälle in `titelsuche.faelle.json`,
    `OpacSuche.test.js`.
- **Automatische Cover-Synchronisation:** Ein Hintergrund-Worker (`Cover-Sync`) sucht über ISBNs automatisch in externen Buch-APIs (z.B. Google Books) nach Buchcovern, lädt diese herunter und speichert sie datensparsam im WebP-Format.
- **Angaben aus der DNB ergänzen:** Fehlen einem Titel mit ISBN Autor, Verlag, Erscheinungsjahr oder Sprache, trägt ein Lauf im Hintergrund sie aus der DNB nach, dazu die Reihe, wenn sie fehlt (allein ist sie kein Grund zu fragen, die meisten Titel gehören zu keiner): beim Start und alle sechs Stunden, jeweils nach dem Cover-Abgleich, ein Titel je Sekunde (`internal/service/angaben.go`). Er füllt nur leere Felder; was dasteht, bleibt, wie in der bisherigen Bibliothekssoftware mit „nur Datenfelder ohne eigenen Eintrag übernehmen“. Neue Angaben über vorhandene holt der Knopf neben der ISBN in der Maske des Titels, wo sie vor dem Speichern zu sehen sind. Gefragt wird nur die DNB: Das Tageskontingent von Google Books teilt das Programm mit der Theke, und einen Untertitel liefert die DNB nicht getrennt. Preis, Fach und Jahrgang ergänzt der Lauf nicht: Der Preis der DNB ist ein Vorschlag, Fach und Jahrgang sind aus dem Titel geschätzt. Hat die DNB zu einer ISBN geantwortet, steht diese ISBN am Titel (`angaben_abgleich_isbn`, Migration 210), und erst eine neue ISBN fragt wieder. War die DNB nicht erreichbar, fragt der nächste Lauf; weist sie ab oder ist sie dreimal in Folge nicht erreichbar, hört der Lauf auf. Belegt: `internal/service/angaben_pg_test.go`.
- **Übernahme aus der bisherigen Bibliothekssoftware:** eine verschlüsselte Datei mit allem, was die bisherige Bibliothekssoftware führt (`POST /api/import/altsoftware-paket`, Recht `import_altsoftware`), eingespielt unter Datenverwaltung; gebaut am Arbeitsrechner ([SCRIPTS.md](SCRIPTS.md), Abschnitt 1a). Erst der Probelauf, der die ganze Übernahme durchläuft und zurücknimmt, dann die Übernahme derselben Datei; beide im Hintergrund, der Stand steht auf der Seite. Nur in ein Programm ohne Bücher, Schüler und Ausleihen, in einer Transaktion (`internal/service/uebernahme.go`). Die Seite zeigt sie deshalb nur, solange das Programm leer ist, ein Lauf arbeitet oder ein Ergebnis dasteht (`Datenverwaltung.test.js`). Bestellte Exemplare kommen im Wareneingang an, nicht auffindbare und Präsenzbestand gesperrt mit Notiz. Hinweise der bisherigen Bibliothekssoftware am Exemplar („1 CD“) stehen in der Notiz. Was eine Spende ist, entscheidet, wer das Paket baut. Wer nur die Übernahme darf, erreicht die Seite mit `import_altsoftware` allein. Hat die Datenbank die Tabellen nach dem Probelauf aufgeräumt, hält sie sie während der Übernahme noch für leer; der Lauf lässt sie deshalb jede Zeile über einen Index suchen (`altsoftware.planeUeberIndexe`).
- **Listenimport** (`POST /api/books/import`, Recht `import_export_books`): Er verlangt nur ISBN und Stückzahl und legt neue Exemplare mit frischen Nummern aus `barcode_seq` an, in der Reihenfolge der Liste — ohne Etikett, `etikett_gedruckt = false`, also auf der Nachdruck-Liste. Einen neuen Titel legt er als „Bibliothek“ an, auch ein Schulbuch; „Lernmittel“ ist danach in der Titelmaske zu wählen. Nennt die Liste ein Buch zweimal, gelten Titel und Autor der ersten Zeile, und die Stückzahlen zählen zusammen. Eine Zeile ohne ISBN legt er nicht an und zählt sie als fehlgeschlagen, auch wenn in der Spalte ein Strich oder „keine“ steht; eine ganz leere übergeht er. Sein Knopf steht in der Datenverwaltung (`ListenImport.svelte`, E2E `datenverwaltung-importe.spec.js`). Weil er additiv ist, benennt das Widget jeden Lauf mit einem Idempotenz-Schlüssel je Dateiauswahl (`X-Idempotency-Key`, `internal/api/katalog/listenimport_schluessel.go`, Tabelle `idempotency_keys` wie bei den Theken-Aktionen): Nach einer verlorenen Antwort holt der zweite Klick das Ergebnis des ersten Laufs ab, statt die Exemplare doppelt anzulegen; solange der Lauf noch offen ist, antwortet der Server 409. Der Pfad steht in der 5-Minuten-Liste der Langläufer (`internal/api/anfrage_frist.go`).
- **Exemplarnummern — eine Quelle:** Jede Nummer, die das System selbst vergibt, kommt aus `barcode_seq` (Präfix `B-`, `internal/repository/barcode_vergabe.go`, mit Bestandsabgleich gegen von Hand eingetippte Nummern), in einer Form: `B-` und mindestens fünf Ziffern, eine längere Zahl steht ganz da (`B-100000`): Bestellwesen, Handvergabe in der Exemplarkarte, Übernahme aus der bisherigen Bibliothekssoftware, Bestandskorrektur in der Buchmaske („Aktueller Bestand") und Listenimport. Eine Nummer wird nie umgeschrieben oder recycelt — sie klebt physisch am Buch. Vorhandene `SYS-`/`AUTO-`-Exemplare (Platzhalter älterer Nummernkreise) bleiben deshalb, wie sie sind, und zeigen in der Exemplarkarte „Barcode scannen". Das Feld „Aktueller Bestand" nimmt höchstens 5.000 an, ebenso eine Zeile des Listenimports, wo eine größere Zahl als leer gilt (`repository.HoechsterBestandJeTitel`); eine Liste oder eine Bestellung legt zusammen höchstens 200.000 Exemplare an, geprüft vor der ersten Nummer, und keine Vergabe zieht mehr Nummern (`repository.HoechstensNummernJeVergabe`): Eine ISBN im Feld „Bestand" zöge sonst Millionen Nummern, die der Server nicht im Speicher hält und die verbraucht blieben. Belegt: `internal/api/katalog/barcode_vergabe_pg_test.go`, `internal/repository/bestandskorrektur_nummernkreis_pg_test.go`, `internal/repository/barcode_vergabe_grenze_test.go`, `internal/api/katalog/titel_aendern_test.go`, `internal/api/katalog/listenimport_zeilen_test.go`, `internal/api/bestellung/bestellung_abgelehnt_pg_test.go`.

- **Titel löschen:** ein Weg für einen und für mehrere Titel, `DELETE /api/books` mit Titeln, Grund
  und den bestätigten verliehenen Exemplaren (`repository.TitelAbfragen.LoescheTitel`); Buchakte,
  Buchmaske und Mehrfachauswahl öffnen denselben Dialog (`components/buchakte/titelLoeschen.js`). Er
  fragt nach dem Grund für die Exemplare im Haus: „Alter Bestand“ (vorgewählt: In der bisherigen Bibliothekssoftware stand der
  größte Teil der Abgänge mit Grund unter „Alter Bestand“, „veraltet“ und „al“, und M3 verlangt bei
  Radio-Buttons eine Vorauswahl),
  „Beschädigt“, „Verlust“, „Falsch angelegt“. Freitext gibt es nicht: die bisherige Bibliothekssoftware hatte 22 Schreibweisen
  für vier Bedeutungen, ein Viertel ohne Grund, und das Abgangsbuch filtert nach dem Grund. Die Gründe
  stehen in `frontend/src/lib/utils/aussonderungsgruende.js`, ihr Text in
  `internal/repository/aussonderungsgrund.go`; beide prüfen gegen `aussonderungsgruende.faelle.json`,
  der Go-Test auch gegen die CHECK-Bedingungen. Verliehene Exemplare nennt der Dialog mit Leser und
  Klasse: Ohne Kästchen bleiben sie beim Leser und ihr Titel, bis sie zurück sind; erst ein eigenes
  Kästchen löscht sie mit, und der Knopf nennt dann die Zahl aller Exemplare. Ein zweiter Dialog wäre
  unsicherer, sein Bestätigungsknopf stünde, wo eben geklickt wurde (M3, Dialogs). Der Server löscht
  nur verliehene Exemplare, die der Dialog bestätigt hat; wurde eines danach ausgeliehen, bleibt sein
  Titel oder das Löschen endet mit 409. „Exemplar löschen“ in der Buchakte fragt nach demselben Grund
  und verweist bei einem verliehenen Exemplar auf „Verlust oder Schaden melden“; ein nur bestelltes nimmt
  sein Satz vom Abgangsbuch aus, auch im Bücherstapel (`buchakte/exemplareLoeschen.js`). Belegt:
  `internal/api/katalog/titel_loeschen_pg_test.go`, `internal/repository/titel_loeschen_samt_ausleihen_pg_test.go`,
  `internal/repository/aussonderungsgrund_zwilling_pg_test.go`.
- **Zugangsbuch** (Menüpunkt „Berichte“): Welche Exemplare in einem Zeitraum in den Bestand
  kamen, mit Eingangsdatum, Titel, Anzahl, Barcodes und Lieferant, wie der Leitfaden
  Lernmittelfreiheit es verlangt (11.2; die Inventarnummer ist der Barcode). Eine Zeile fasst
  zusammen, was in allen Spalten gleich ist (im Abgangsbuch: derselbe Tag, derselbe Grund); fortlaufende
  Barcodes ab drei stehen als „von – bis“, die Etiketten aus der bisherigen Bibliothekssoftware nach
  ihrer Exemplarnummer; auf dem Blatt laufen sie um, statt gekürzt zu werden (`internal/bestandsbuch`).
  Am Bildschirm zeigt eine Zeile höchstens drei Zeilen Barcodes, „Alle … anzeigen“ klappt den Rest auf
  (`components/bestand/BestandsbuchBarcodes.svelte`, `frontend/e2e/abgangsbuch.spec.js`). Ohne gewähltes
  Datum steht das vorige Schulhalbjahr da, weil „zu Beginn
  jedes Schulhalbjahres ein Ausdruck der Neuanschaffungen des vorhergehenden Halbjahres“ gedruckt wird
  (Leitfaden Lernmittelfreiheit, 11.5); jede Seite trägt „Seite x von y“. Zugangs- und Abgangsbuch
  teilen Bauteil und Abschnitts-Bildung (`components/bestand/Bestandsbuch.svelte`,
  `internal/api/katalog/bestandsbuch.go`). Am Bildschirm zeichnet ein Abschnitt je 50 Zeilen nach „Mehr
  laden“, weil ein Listenimport Zehntausende Zugänge an einem Tag anlegen kann; Stückzahl und Ausdruck
  umfassen immer alle; ist ein Topf gewählt, trägt das Blatt nur ihn (`?topf=`, leer = „ohne Zuordnung“).
  Der Topf kommt aus einem Beleg, nicht aus dem Titel: Eigentum am Exemplar,
  sonst die Bestellung (`repository.exemplarTopfBelegtSQL`); ohne beides steht ein Exemplar unter „ohne
  Zuordnung“ (Altbestand ohne Vermerk aus der bisherigen Bibliothekssoftware, Handanlage, Bestandskorrektur). **Das Zugangsdatum ist
  die Lieferung, nicht die Bestellung** (`zugang_am`): Ein Trigger setzt es, sobald ein Exemplar in den
  Bestand kommt (Wareneingang, Freigeben, Zurückholen); im Zulauf steht es in keinem Zugangsbuch. Ohne
  Bestellung ist es der Tag der Anlage, bei der Übernahme aus der bisherigen Bibliothekssoftware das Datum aus der bisherigen Bibliothekssoftware. Ein später
  ausgesondertes oder gelöschtes Exemplar bleibt im Zugangsbuch; Titel löschen und „Verluste endgültig
  löschen“ legen beim Löschen seine Zeile für beide Bücher an (`geloeschte_exemplare`,
  `repository.loescheExemplareMitBuchzeile`). Der Lieferant ist der der Bestellung, sonst der, den die bisherige Bibliothekssoftware
  am Exemplar führte. Die in der bisherigen Bibliothekssoftware ausgesonderten Bücher stehen mit in beiden Büchern; wo die bisherige Bibliothekssoftware kein
  Zugangsdatum kennt, nur im Abgangsbuch. Belegt: `internal/api/katalog/zugangsbuch_pg_test.go`,
  `internal/repository/zugangsdatum_pg_test.go`, `frontend/e2e/zugangsbuch.spec.js`.
- **Abgangsbuch** (Menüpunkt „Berichte“): Welche Exemplare in einem Zeitraum aus dem Bestand
  gingen, mit Datum, Titel, Signatur, Grund (Alter Bestand, Beschädigt, Verlust, Falsch angelegt;
  `internal/repository/aussonderungsgrund.go`), Anzahl und Barcodes. Ein Abgang ist nur, was im Bestand
  war: Ein bestelltes Exemplar, das nie eintraf und gelöscht oder ausgesondert wurde, steht in keinem
  der beiden Bücher (`sqlIstAbgang`). Ein gelöschtes Exemplar steht am Tag des Löschens darin, ein schon
  ausgesondertes mit Tag und Grund von damals. Die Statistik zählt nur, was im Bestand ist oder war
  (`repository.sqlWarImBestand`); Verluste, Verlustquote und Wiederbeschaffungswert folgen der Grenze
  des Abgangsbuchs und zählen wie dieses gelöschte Exemplare mit (`geloeschte_exemplare` trägt dafür
  Einkaufspreis und Art des Titels). Die Quote teilt durch alles, was im Bestand war; der Gesamtbestand
  nennt die Exemplare im System. Vorbelegt ist das laufende Schulhalbjahr mit
  den Stichtagen der Bestandskartei (15.3. und 15.9.). Der Zeitraum wird am Server bestimmt, damit
  Bildschirm und Ausdruck denselben meinen, und umfasst höchstens ein Jahr (entschieden am 16.10.2026):
  Jede Zeile steht in der Antwort, weil jemand den Nachweis unterschreibt; mehrere Jahre gehen als
  mehrere Ausdrucke (`bestandsbuchZeitraum`). Drei Abschnitte mit eigener Stückzahl, Land,
  Schulträger und Spende, weil die Finanzen der Töpfe getrennt geführt werden; der Topf folgt dem Eigentum wie am
  Etikett (`repository.ExemplarTopfSQL`). Das Blatt kommt über `GET /api/bestand/abgangsbuch/pdf`. **Was
  nicht darauf steht, steht darunter:** Was sich keinem Zeitraum zuordnen lässt (Abgänge ohne Datum,
  Löschungen ohne Buchzeile), nennt das Abgangsbuch als Zahl, statt Vollständigkeit zu behaupten. Das
  Datum setzt ein Trigger am Zustandswechsel, nicht jeder Aussonder-Weg. Wer ausgesondert hat, nennt das
  Abgangsbuch nicht; das steht mit Weg und Grund im Protokoll, auf jedem Weg (Status in der Buchakte,
  kleinerer Bestand, Abschluss der Inventur, Verlust oder Schaden; `repository.protokolliereAussonderung`).
  Belegt: `internal/api/katalog/abgangsbuch_pg_test.go`, `internal/api/katalog/bestandsbuch_tuer_pg_test.go`,
  `internal/api/katalog/abgangsdatum_pg_test.go`, `internal/repository/titel_loeschen_bestand_pg_test.go`,
  `internal/repository/eigentum_bestandsbuch_pg_test.go`, `internal/api/system/statistik_verlust_pg_test.go`,
  `internal/api/aussondern_protokoll_pg_test.go`, `frontend/e2e/abgangsbuch.spec.js`.
- **Schulbuch-Bestand** (Menüpunkt „Berichte“, entschieden): der Ausdruck der Bestandskartei. Der
  Leitfaden Lernmittelfreiheit verlangt ihn „mindestens jeweils zum 15.3. und 15.9. eines Jahres“,
  aufzubewahren „bis zum jeweils nächsten“ (11.5), mit Stand, Aussonderungen, Ausleihe und Rücklauf
  (11.3). Blatt und Bildschirm zeigen je Fach die Schulbücher mit Exemplaren, verliehen und verfügbar,
  so wie es heute ist, darunter die Aussonderungen. Gezählt wird wie in „Mein Portal → Schulbücher“
  (`repository.LadeLernmittelTitel`): nur, was im Bestand ist, ein bestellter Titel ohne Exemplar fehlt.
  Was weder verliehen noch verfügbar ist (gesperrt, vorgemerkt, im Abholfach), steht als Zahl dabei,
  damit die Summe aufgeht. Die Aussonderungen sind die Zeilen des Abgangsbuchs, aber nur Schulbücher,
  auch gelöschte, ohne Trennung nach Topf; ob ein gelöschtes eines war, trägt seine Zeile
  (`geloeschte_exemplare.ist_lernmittel`, ohne diese Angabe der Topf des Landes). Sie beginnen mit dem
  Halbjahr zum nächstgelegenen Stichtag (`schulzeit.NachweisBeginn`): Wer erst nach dem 15.3. druckt,
  bekommt das vergangene Halbjahr mit, nicht nur die Tage seither; wer davor druckt, dem fehlen die
  Tage bis zum Stichtag, deshalb nennt die Hilfe den Tag selbst oder danach. Einen Zeitraum wählt hier
  niemand; für andere gibt es das Abgangsbuch, und nur dort steht die Zahl der Abgänge ohne Datum:
  Seit das Programm das Datum selbst setzt, kommt keiner mehr dazu. Das Blatt trägt keine Titelbilder,
  es ist ein Nachweis zum Abheften. Recht `view_stock_books`. Belegt:
  `internal/api/katalog/schulbuchbestand_tuer_pg_test.go`, `internal/pdf/schulbuchbestand_test.go`,
  `internal/pkg/schulzeit/halbjahr_test.go`, `frontend/e2e/schulbuch-bestand.spec.js`.

---

## 14. Schadensmanagement

- **Eine Forderung entsteht, wenn jemand in der Leserakte ein verliehenes Buch als verloren oder
  beschädigt meldet** („Verlust oder Schaden melden“, `POST /api/damage/report`, Recht „Schaden
  melden“, `report_damage`).
  Die Inventur legt keine an, sie bucht nur Bücher aus dem Regal aus (§6). Offene Forderungen halten
  die DSGVO-Löschung eines Schülers auf und lassen sich als PDF-Rechnung drucken („Ersatzforderung“
  in der Akte), soweit sie auf keinem Bescheid stehen: Für die übrigen gilt der Bescheid, und stehen
  alle darauf, ist der Knopf gesperrt.
- **0 € heißt keine Forderung.** Wer in „Verlust oder Schaden melden“ 0 € einträgt, bucht nur den
  Bestand, wie beim Kollegium (`repository.SchadensAbfragen.Melde`): So trägt die Schule einen
  Verlust, etwa ein gesuchtes Buch, das nicht wieder auftaucht. Eine Forderung über 0 € bliebe offen,
  die Theke meldete sie, und die Löschfrist des Schülers wartete auf sie. Der Satz oben im Dialog sagt
  es, sobald 0 € im Feld steht. Der Bescheid bucht Verluste weiter mit seinem Betrag.
- **Gegen einen Kollegen entsteht KEINE Forderung.** „Verlust oder Schaden melden" steht in seiner
  Akte und bucht, was den Bestand angeht — das Exemplar wird ausgesondert, die Ausleihe endet, eine Vormerkung
  darauf wird gelöst —, aber ohne Schadensfall. Grund: Der Weg einer Forderung endet im Schadensersatz-Bescheid,
  und der ist ein Schreiben an Erziehungsberechtigte; er braucht Klasse und Anschrift, die von einer Lehrkraft
  nirgends stehen. Ersatz von einer Lehrkraft zu verlangen ist Sache der Schulleitung gegenüber dem Dienstherrn
  und dort auch nur bei Vorsatz oder grober Fahrlässigkeit.
- **Ein gesuchtes Buch ist kein Schaden.** Sagt der Leser, er habe das Buch zurückgegeben, und es ist
  weder zurückgebucht noch im Regal, wählt die Bibliothek in „Verlust oder Schaden melden“ die dritte
  Möglichkeit, „Laut Schüler zurückgegeben, nicht gefunden“ (beim Kollegium „Laut Ausleiher …“), und
  trägt eine Notiz ein; einen Betrag gibt es dabei nicht (`POST /api/ausleihen/{ausleihe_id}/gesucht`,
  Recht `report_damage`). Die Ausleihe bleibt bestehen, eine Forderung entsteht nicht, und Leserakte
  und Buchakte zeigen an der Zeile „Gesucht“. Das Buch wird nicht gemahnt (§3) und steht unter „Meldungen“ (§4.4),
  bis es zurückgebucht oder als verloren gemeldet ist; beides beendet die Ausleihe und geht dort auch
  über „Abhaken“ (§4.4). Eine zweite
  Meldung ersetzt die Notiz, der Tag der ersten bleibt. Ein Gerät wird nicht gesucht, die Wahl fehlt
  dort. Die Notiz steht an der Ausleihe und im Protokoll am Exemplar und geht mit dem Leser: mit der
  Frist der Lesehistorie und beim Löschen.
- **Ein verlorenes Buch oder Gerät bleibt verloren**, auch wenn danach ein Schaden an einer früheren
  Ausleihe gemeldet wird: Nur so bringen „Gefunden“ im Fehlbestandsbericht und „Wieder freigeben“ in der
  Geräteverwaltung es in den Umlauf zurück und stornieren die Forderung „nicht zurückgegeben“.
- **Auch beim Löschen eines Ehemaligen samt Büchern oder Geräten entsteht keine Forderung** (§8.2): Wer
  ihn löscht, schreibt sie ab, statt sie zu fordern; gebucht wird, was den Bestand angeht.
- **Gelöscht ist gelöscht, auch im Bescheid:** Wer einen Titel löscht, nimmt die Forderungen
  seiner Exemplare mit, auch eine, die schon in einem Schadensersatz-Bescheid steht; „Verluste
  endgültig löschen" nach der Inventur nimmt die bezahlten und stornierten mit. Der Bescheid behält
  Nummer und Gesamtbetrag, verliert die Position und gilt danach als erledigt
  (`repository.bescheidHatOffenePosition`). Eine offene Forderung hinterlässt ihre Spur im
  Protokoll (`internal/repository/titel_loeschen_spur.go`). Ein verliehenes Exemplar geht nur mit, wenn der
  Mensch es im Löschdialog bestätigt (Abschnitt 13, „Titel löschen").
- **Was ein Buch heute noch wert ist, steht am Exemplar** (`internal/pkg/ersatzwert`): Die Buchakte
  zeigt den Ersatzwert samt Herleitung („3. Verleihjahr → 60 % von 24,90 €“). Für ein Buch des Landes
  gilt die Staffel der Arbeitshilfe nach dem Verleihjahr: 1→100 % des Kaufpreises, danach vom
  Neupreis 2→80 %, 3→60 %, 4→40 %, 5→20 % und 6+→10 %. Das Verleihjahr ist die Zahl der Schuljahre
  mit einer Ausleihe oder, wenn das mehr ist, die der Schuljahre im Bestand (`ersatzwert.Verleihjahr`),
  denn vom Altbestand fehlen die ersten Ausleihen. Für ein Buch der Schülerbücherei gilt der Neuwert
  ohne Altersabschlag: Die Benutzungsordnung der Schule verlangt zuerst Ersatz, sonst Geld in Höhe des
  Neuwerts, und so viel kostet der Ersatz heute. Wem ein Buch gehört, sagt die Regel des Etiketts
  (`repository.ExemplarTopfSQL`), nicht `ist_lernmittel`: Eine Lektüre aus LMF-Mitteln gehört dem Land.
  Ein beschädigtes Exemplar trägt einen Prozentwert für seinen Zustand (`zustand_abwertung_prozent`, im
  Zustands-Dialog der Buchakte, nicht an der Theke): Er wirkt nach der Staffel und mindert jeden
  künftigen Ersatzbetrag in beiden Töpfen, zieht das Buch aber nicht aus dem Verkehr. Grundlage ist der
  heutige Listenpreis oder, mit der Einstellung „Immer mit dem Einkaufspreis rechnen“ (Kategorie
  Schadensersatz), der damals bezahlte; die Herleitung nennt, welcher galt, und unterscheidet „kein
  Listenpreis hinterlegt“ von „so eingestellt“. In jedem Fall ein Vorschlag, den der Mensch bestätigt
  oder überschreibt; ohne Preis bleibt das Feld bei 0 mit einem Satz, der es sagt.
- **Wohin gezahlt wird, steht in der Rechnung** (`internal/pdf/zahlungsweg.go`): Für ein
  Buch des Landes (Eigentum nach `repository.ExemplarTopfSQL`) nennt sie die Zahlstelle und
  die Bankverbindung aus den Einstellungen — dieselbe Angabe wie im Schadensersatz-Bescheid. Für ein Buch der
  Schülerbücherei steht dort, dass der Weg des Schulträgers noch nicht hinterlegt ist; er ist
  eine offene Frage an den Träger. Trägt eine Rechnung beides, stehen beide Wege mit ihrer
  Teilsumme da. Bar in der Bibliothek zu zahlen ist für Landeseigentum die Ausnahme mit
  Quittung, nicht der Weg, den die Rechnung vorsieht.
- **Erledigt wird eine Gebühr in der Leserakte** auf genau zwei Wegen:
  **„Bezahlt“** (Barzahlung an der Theke) oder **„Stornieren“** mit Pflicht-Begründung
  (Erlass, Buch wiedergefunden, Kulanz). Beides verlangt das Recht „Forderungen
  verwalten“ (`manage_claims`) — bewusst nicht die Theken-/Helfer-Rolle. Der Betrag im
  revisionssicheren Audit-Eintrag
  stammt immer aus der Datenbank, nie aus der Anfrage; eine bereits erledigte Gebühr
  meldet dem zweiten Bearbeiter einen Konflikt (409) statt einer Doppelbuchung. Die getippte
  Begründung steht an der Forderung und im Eintrag; mit der Anonymisierung oder dem
  endgültigen Löschen des Lesers fällt sie an beiden Stellen, Betrag und Zeitpunkt bleiben.
  Stornierte wie bezahlte Gebühren geben Schülerlöschung, LUSD-Abgleich und Ausleihe
  wieder frei; die DSGVO-Auskunft weist Stornierungszeitpunkt und -grund transparent aus.

### 14.1 Der Schadensersatz-Bescheid

Gibt ein Schüler ein Lernmittel nicht oder unbrauchbar zurück, setzt die Schule den Ersatz mit einem
förmlichen Bescheid fest, denn das Buch gehört dem Land. Grundlage sind der Leitfaden
Lernmittelfreiheit (12.4 bis 12.7) und aus dem Jahr 2014 die Verfahrensbeschreibung, die Arbeitshilfe
und das verbindliche Musteranschreiben; das Muster nennt eine Stelle, die es seit 2015 nicht mehr
gibt. Die Bedienung steht in der Hilfe, Blatt „Schadensersatz-Bescheid erstellen“, was immer gelten
muss, in [invarianten.md](invarianten.md) §7, was fehlt, in [ARCHITEKTUR.md](ARCHITEKTUR.md) 11.5.

- **Nur für Bücher des Landes:** Der Brief kennt einen Wortlaut und ein Konto, die des Landes. Ein
  Buch der Schülerbücherei lehnt der Server darauf ab (409).
- **Für genau einen Schüler** (entschieden am 10.09.2026), aus dem Mahnwesen oder aus der Akte: Jeder
  Betrag ist Ermessen, jede Nummer unwiderruflich. Der Reiter „Schadensersatz“ zeigt die unerledigten
  Briefe und die Forderungen ohne Brief; seine Zahl zählt, was bei der Schule liegt.
- **Betrag:** Vorgeschlagen ist der Ersatzwert. Trägt die Forderung schon einen Betrag, gilt dieser
  („Bei der Meldung eingetragen“); der Betrag im Bescheid steht danach auch an der Forderung.
- **Referenznummer:** Schulamtsbereich, Kassenjahr (das Jahr der Frist), Schulnummer und laufende
  Nummer, je vier Stellen. Gezählt wird je Topf und Kassenjahr (`schadensersatz_nummern`).
- **Erstellen** schreibt Nummer, Frist, Empfänger und Absender in einer Transaktion und bucht jedes
  noch ausgeliehene Buch als Verlust (`bucheVerluste`); sonst forderte der Brief Geld für ein Buch,
  dessen Ausleihe weiterläuft. Jeder Druck, auch der erste, liest das Gespeicherte.
- **Nach Ablauf der Frist** gehen Original und Buchungsbeleg an die Schulaufsicht, die den Anspruch
  durchsetzt; eine Kopie bleibt in der Schule. „Übergeben“ hält das fest, nie von selbst.
- **Kommt das Buch zurück,** storniert das Programm die Forderung (`verbucheRueckkehr`). Liegt der
  Brief schon bei der Aufsicht, bleibt sie offen, und die Theke sagt, dass die Aufsicht unverzüglich
  zu informieren ist.
- **Das Geld** gehört auf das Konto des Landes, und die Schule bekommt es erstattet; bar angenommenes
  leitet sie binnen 14 Tagen weiter. Geld des Schulträgers gehört nie auf dieses Konto.
- **Der Wortlaut steht fest im Code** (`internal/pdf/bescheid.go`, eine Konstante je Absatz): Einer
  frei bearbeitbaren Vorlage könnte unbemerkt ein Satz fehlen, und ohne den Schlussabsatz ist der
  Bescheid fehlerhaft.
- **Wird der Schüler gelöscht,** bleiben Nummer und Betrag als Beleg ohne Person; über die Nummer lässt
  sich eine Zahlung zuordnen.
- **Rechte:** Erstellen und Übergeben verlangen `issue_notices` („Bescheide erstellen“), denn der
  Bescheid ist ein Verwaltungsakt. Bezahlt und storniert bucht `manage_claims`, das ist Kasse.

Belegt: `internal/api/schaden/bescheid_pg_test.go`, `internal/api/schaden/eigentum_bescheid_pg_test.go`,
`frontend/e2e/schadensersatz-bescheid.spec.js`.

---

## 15. Selbstprüfung der Betriebsbereitschaft

Erreichbar unter **System → Einstellungen → Kategorie „Betriebsbereitschaft“** (Recht `view_system_status`,
`GET /api/admin/system/betriebsbereitschaft`). Die Seite beantwortet **eine** Frage:
_Was ist eingerichtet, aber nicht in Betrieb?_

Der Anlass ist eine Fehlerart: Eine Funktion ist fertig und verdrahtet und tut nichts, weil eine
Einstellung fehlt, ohne Fehler, Statuscode oder Logeintrag.

**Geprüft werden dreiundzwanzig Bereiche** (`internal/bereitschaft`), darunter Auslagerung der
Backups, Geheimnisse, Schlüssel und Bestand (lässt sich je verschlüsselter Spalte ein Wert mit dem
laufenden `APP_ENCRYPTION_KEY` entschlüsseln, für die Wiederherstellung mit neuer `.env`), Anmeldung,
vertraute Proxys, Bestell-Bestätigungslink, Mailversand, Demo-Daten aus `seed_demo.sql` und
Admin-Konten. Einige mit eigener Regel:
- **Lieferanten:** Reste der drei Beispiel-Lieferanten früher Fassungen sind kritisch, denn eine
  Bestellung an so einen Eintrag ginge an die Beispiel-Adresse und meldete „gesendet“.
- **Rechte-Vorgabe:** Abgleich von `role_permissions` gegen die Vorgabe im Code; der Seed fasst
  bestehende Zeilen nie an. Eine Abweichung ist nur eine Warnung, weil sie eine Entscheidung des
  Admins sein kann.
- **Klassen-Zuordnung:** Klassen bis Jahrgang 10 ohne Lehrkraft, verwaiste Zuordnungen und Bücherlisten
  ohne Klasse; in der Oberstufe braucht eine Klasse keine, auch wenn die LUSD dort eine nennt.
- **Ehemalige mit offenen Vorgängen** seit mehr als einem Jahr: Der Vorgang schützt sie vor
  Anonymisierung und Löschung, Name und Anschrift blieben sonst auf Dauer. Warnung mit Abhilfe
  („Verlust melden, Forderung bezahlen oder stornieren“), kein Automatismus.
- **Schadensersatz-Bescheid:** welche Pflichtangaben fehlen, mit derselben Prüfung, mit der das
  Erstellen abweist; Warnung, weil ohne Bescheid-Bedarf nichts ausfällt.
- **Übernahme aus der bisherigen Bibliothekssoftware:** das Ergebnis des schreibenden Laufs, aus dem Programm oder vom Befehl
  (`altsoftware_uebernahme_ergebnis`), eine Woche
  lang kritisch bei Abbruch oder Lücke, danach erledigt, damit eine hingenommene Lücke nicht täglich
  meldet.
- **Schreibrecht in den Ordnern:** Der Server legt bei jedem Aufruf in den Ordnern für Cover und
  Backups eine Datei an und löscht sie wieder. Darf er das nicht, etwa weil ein Ordner root gehört,
  ist das kritisch: Kein Cover lässt sich holen oder hochladen, die Sicherung scheitert. Bei
  abgeschalteter Sicherung zählt nur der Ordner der Cover.

Jeder Befund nennt **Befund**, **Folge** und **Abhilfe**, ohne die letzte landete die Meldung auf einem
Zettel statt in der `.env`, dazu eine **Stufe**: `ok`, `warnung` (läuft, aber nicht wie gedacht) oder
`kritisch` (löst die Alarm-Mail aus). Bewusst nur drei, eine feinere Skala liest niemand. Was sich
nicht lesen ließ, ist eine Warnung und nie in Ordnung. Die Seite
behebt nichts; die Urteile sind eine reine Funktion über eine eingesammelte Lage
(`internal/bereitschaft/bereitschaft.go`).

**Ignorieren:** Ein Punkt, den die Schule kennt und so lassen will, soll nicht täglich mailen.
„Ignorieren“ (Recht `manage_settings`, dasselbe wie für die Alarm-Empfänger;
`PUT /api/admin/system/betriebsbereitschaft/ignoriert`) stellt ihn still: Er wird weiter geprüft und
steht blasser mit dem Datum hinter den offenen, zählt aber nicht als offen, und die Alarm-Mail nennt
ihn nicht. Ist es „Nächtliches Backup“, schweigt auch der Hinweis über jeder Seite. Still bleibt der
ganze Bereich, auch ein anderer Mangel darin. Drei Grenzen (`internal/bereitschaft/ignoriert.go`):
- Ignoriert ist die Stufe, die beim Klick dastand. Wird aus der Warnung ein kritischer Befund, meldet
  er sich wieder.
- Ist der Punkt in Ordnung, endet das Ignorieren mit dem nächsten Lauf des Wächters. Tritt er später
  wieder auf, ist er ein neuer Mangel. So hält es auch das Security Command Center von Google
  („indefinitely until a finding no longer matches the configuration“).
- Die Fehler im Log lassen sich nicht ignorieren.

Der Stand liegt in `system_einstellungen` (`bereitschaft_ignoriert`); wer es wann getan hat, steht im
Protokoll der Verwaltung.

**Der Wächter meldet sich selbst:** Kritische Befunde gehen per Mail, solange sie bestehen, 3 Minuten
nach jedem Start und danach täglich; ohne neuen Punkt geht die Mail erst 23 Stunden nach der letzten
wieder hinaus ([ARCHITEKTUR.md](ARCHITEKTUR.md) 8.10). Empfänger sind die Adressen aus Einstellungen →
Erreichbarkeit & Alarme (`alarm_empfaenger`); ist das leer, alle aktiven Admin-Konten mit zustellbarer
Adresse, denn ein Alarm, der niemanden erreicht, ist keiner. Der Fußtext nennt, an wen die Mail ging. Warnungen mailt
er nur mit dem Schalter „Auch Warnungen mailen“ (`alarm_warnungen`, Vorgabe aus), sonst stünde
Dauerrauschen in der Mail; dazu zählt der abgewiesene LUSD-Abgleich (ohne Namen). Auf Spielwiesen
(`APP_ENV=local/development/test`) schweigt er, denn die lokale `.env` zeigt auf den echten
Schul-SMTP.

**Fehler im Log** stehen auf einer eigenen Seite darunter (`GET /api/admin/system/fehler-im-log`,
`view_system_status`): Die Betriebsbereitschaft nennt Zustände, das Log Ereignisse. Gezählt werden die
Zeilen der Stufe ERROR je Meldung über 24 Stunden, eine fehlgeschlagene Anfrage je Route; Warnungen
zählt der Server getrennt, die Seite zeigt sie nicht ([ARCHITEKTUR.md](ARCHITEKTUR.md) 8.11). Einen
Absturz, einen harten Abbruch und einen Ausfall des Rechners meldet der nächste Start; Update und
Neustart melden nichts. Schon eine Fehlerzeile ist ein Grund für die Mail: bis zu dreißig Meldungen
einzeln, je mit erster und letzter Zeit und der ganzen letzten Zeile samt Feldern (bei einem Panic mit
Stack, höchstens 4000 Zeichen), damit sich ein Fehler beheben lässt, ohne das Log am Server zu lesen.
Das Log nennt Personen mit ihrer Kennung, nicht mit Namen ([STIL.md](STIL.md), Abschnitt 11);
Mailadressen stehen in der Mail nur mit ihrer Domain. Jede einzelne Zeile zeigt der Befehl in
[DEPLOYMENT.md](DEPLOYMENT.md), „Fehler im Log finden“.

---

## 16. Öffentliche Seiten (ohne Anmeldung)

Drei Adressen sind bewusst **vor** dem Login-Zweig eingehängt (`App.svelte`): Sie rendern, ohne
dass jemand angemeldet ist, und sie liefern Titeldaten, am verliehenen Buch dazu den Tag der Rückgabe — nie
Ausleiher, nie Namen, nie Klassen (Nachweis: `docs/PII_MATRIX.de.md`, Zeilen zu `/api/public/opac/suche`,
`/api/public/opac/neu`, `/api/monitor/slides`, `/api/public/bestellung/*`). Eigene Angaben zeigt nur das Schülerkonto im
Katalog; ist es eingeschaltet, beginnt er mit der Anmeldung (§16.4). Keine der drei Seiten hat einen Menüpunkt; ihre
Adressen stehen unter _Einstellungen → Erreichbarkeit & Alarme_ zum Kopieren.

### 16.1 Katalog (OPAC) — `/katalog`

Für Schülerinnen, Schüler und Kollegium, mit eingeschaltetem Schülerkonto nur für Schüler nach der
Anmeldung (§16.4): Suche nach Titel, Autor, ISBN, Schlagwort, Reihe oder Fremdsprache (die eine
Titelsuche des Programms, `repository.sqlTitelTrifft`; ein Verweis findet sein Schlagwort, §13;
`internal/api/portal/opac.go`), Trefferkarte mit Cover, Reihe, Sprache (nur am Buch, das nicht rein
deutsch ist) und „N von M verfügbar"; am Cover steht „Verfügbar“, „Ausgeliehen“, „Reserviert“, wenn
alles, was da ist, für andere zurückliegt, oder, wenn alle Exemplare gesperrt sind, „Nicht ausleihbar“.
Gezählt werden nur ausleihbare, nicht ausgesonderte Exemplare ohne offene Ausleihe, die weder für eine
Vormerkung im Abholfach liegen, solange die Abholfrist läuft, noch im Regal für einen Schüler
zurückzulegen sind (§4.1); so zählen Katalog, Suche, Klassensätze und Lernmittel
(`repository.SQLBestandVerfuegbar`, `sqlFilterVerfuegbar`), mit denselben Bedingungen, mit denen die
Theke das Exemplar einem anderen verweigert. Die Buchakte nennt ein Exemplar im Abholfach „Im Abholfach“
statt „Verfügbar“. Was aus dem Regal zurückzulegen ist, nennt ihr Kopf als Zahl („2 reserviert“); am
Exemplar steht „Reserviert“ erst, wenn keins mehr übrig ist, denn vorher ist es irgendeins. Welche Titel
überhaupt erscheinen, regelt die **gemeinsame Sichtbarkeitsregel der öffentlichen Seiten**
(`repository.OeffentlichSichtbar`, für Katalog und Monitor dieselbe): kein Lernmittel
(`buecher_titel.ist_lernmittel`) und mindestens ein Exemplar im Haus (nicht ausgesondert, nicht nur
bestellt). Maximal 50 Treffer; der Kopf `X-Treffer-Gesamt` nennt, wie viele es insgesamt sind, und die
Seite sagt dann „50 von N Treffern. Ein Suchwort grenzt ein.“ statt „50 Treffer“.
Das Suchfeld ist scannertauglich (Enter löst die Suche aus). Nach einem Update steht mit der
nächsten Suche über dem Suchfeld der Hinweis „Neu laden", wie in der Verwaltung (§16.2).
„Mein Portal“ sucht mit derselben Abfrage über eine eigene Tür hinter der Anmeldung, die
auch Lernmittel und bestellte Titel zeigt (§4.2).

- **Neu eingetroffen:** Solange niemand sucht, stehen dort die Bücher der gleichnamigen Folie des
  Monitors (§16.2, `GET /api/public/opac/neu`), in denselben Kacheln wie die Treffer. Mit der ersten
  Antwort der Suche treten die Treffer an ihre Stelle, mit dem leeren Feld kommen sie zurück. Die Seite
  holt sie wie der Monitor alle fünf Minuten neu; gibt es keine oder antwortet der Server nicht, bittet
  sie um ein Suchwort.
- **Rückgabetag:** Ist kein Exemplar frei, nennt die Kachel den Tag, bis zu dem das nächste zurück sein
  soll („Zurück bis …“, `repository.sqlFilterZurueckBis`): die früheste Frist der verliehenen
  Exemplare, die noch nicht vorbei ist. Dauerleihen, gesuchte und gesperrte Exemplare zählen nicht. Ist
  jede Frist vorbei, steht nur „Ausgeliehen“ da: Wann ein überfälliges Buch kommt, weiß niemand. Bei
  wem es ist, sagt der Katalog nie; der Hinweis oben heißt deshalb „DSGVO-konform · Keine Namen
  sichtbar“. Mit eingeschaltetem Schülerkonto entfällt er (§16.4).
- **Am Handy:** Zwei Bücher stehen nebeneinander, unter 360 px Breite (kleines Gerät, vergrößerte
  Anzeige) eins. Titel, Autor, Reihe und Sprache laufen dort über so viele Zeilen, wie sie brauchen; am
  Rechner enden sie nach zwei Zeilen oder einer, und den ganzen Titel zeigt die Sprechblase.

### 16.2 Bibliotheks-Monitor — `/monitor`

Für einen Bildschirm im Flur oder in der Bibliothek: eine Endlos-Slideshow aus drei Folien, an
einem Tag des LMF-Plans aus vier (`internal/repository/oeffentlich.go` baut die Folien,
`internal/api/portal/monitor.go` liefert sie aus, `Monitor.svelte` zeigt sie). Auf die drei
Folien mit Büchern kommt nur, was die gemeinsame Sichtbarkeitsregel der öffentlichen
Seiten (§16.1) zulässt — **kein Lernmittel, mindestens ein Exemplar im Haus**. Ohne sie
wäre auf einem Bestand, der zum größten Teil aus Schulbüchern besteht, das Mathebuch der 7
„Buch des Monats".

| Folie                   | Regel                                                                                                                                                               |
| ----------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Buch des Monats**     | der Titel **mit Cover**, der in den letzten **30 Tagen** am häufigsten ausgeliehen wurde; gibt es keinen, der zuletzt eingetroffene Titel mit Cover |
| **Neu eingetroffen**    | die zehn Titel mit Cover, deren erstes Exemplar der Bücherei zuletzt ins Haus kam (`zugang_am`); am selben Tag der zuletzt angelegte zuerst. Exemplare aus LMF-Mitteln zählen nicht, auch wenn ihr Titel nicht als Lernmittel gekennzeichnet ist (`exemplarTopfBelegtSQL`). Mit ihnen öffnet auch der Katalog (§16.1) |
| **Beliebt diese Woche** | die fünf Titel mit den meisten Ausleihen der letzten **7 Tage** — auch ohne Cover (Platzhalter-Kachel)                                                  |
| **Heute Bücherausgabe** / **Heute Büchertausch** | nur an einem Tag mit Zeilen im veröffentlichten LMF-Plan (§2.3): je Zeile Stunde, Klassen und Vermerk; welcher Plan gilt, entscheidet dieselbe Regel wie im Portal (`LMFAbfragen.LadeNaechstenPlan`). Die Folie steht vorn im Kreis; an jedem anderen Tag gibt es weder Folie noch Punkt |

Gezählt werden **Ausleihen, ohne Dauerleihen**. Ein Klassensatz an eine Lehrkraft sind 30
Ausleihzeilen und null freiwillige Leser; er hätte sonst beide Folien beherrscht. Nach Lesern lässt
sich nicht zählen: Die Lesehistorie trennt eine Ausleihe der Schülerbücherei einen Tag nach der
Rückgabe von ihrem Leser (§8), gezählt würde dann fast nur, was gerade noch ausgeliehen ist.

Alle Folien sind im Raster eines Fernsehers gezeichnet, 864 × 450 dp innerhalb des Rands
(Google TV, Layouts: „Always design at MDPI resolution at 960px * 540px"), und wachsen mit dem
Bildschirm, auf Full HD auf das Doppelte; „Neu eingetroffen" behält dabei alle zehn Cover in
einer Reihe. Der Vermerk aus dem Plan steht auf der Folie „Heute" für jeden im Flur lesbar.

Auf „Buch des Monats" und „Neu eingetroffen" kommen Titel ohne Cover bewusst nicht vor — eine
Folie ohne Bild ist auf einem Flurbildschirm wertlos. „Beliebt" zeigt sie mit Platzhalter, sonst
wäre die Liste kürzer, ohne dass jemand etwas gewinnt. Die Seite braucht keine Bedienung und
keine Anmeldung; sie hat nur einen einzigen Lese-Endpunkt (`GET /api/monitor/slides`, öffentlich,
siehe SECURITY.md). Katalog und Monitor urteilen über denselben Titel gleich — das hält
`internal/api/portal/monitor_pg_test.go` fest.

**Kiosk-Verhalten** (`frontend/src/lib/monitor/monitorTakt.svelte.js`, mit gestellter Uhr geprüft):
Folienwechsel alle 15 s, Cover-Lauf alle 2,5 s auf „Neu eingetroffen". Die Daten werden **alle
5 Minuten nachgeladen**; solange noch nichts da ist (Server nach einem Stromausfall noch nicht
oben), wird alle 30 s neu versucht. Ein neuer Stand erscheint erst mit dem nächsten Folienwechsel,
nicht unter den Augen des Betrachters; scheitert ein Abruf, bleibt der alte Stand stehen. **Leere
Folien werden übersprungen** — in sechs Wochen Sommerferien hat „Beliebt diese Woche" keine
Ausleihe, und ein Bildschirm, der ein Drittel der Zeit „Keine Daten verfügbar" zeigt, wird
abgeschaltet; sind alle drei leer, bleibt die aktuelle stehen. **Einmal täglich um 03:00 Uhr lädt
sich die Seite selbst neu** — ein Bildschirm ohne Tastatur navigiert nie, und erst ein Neuladen
holt ein Update vom Server; ohne den Neustart bekäme der Monitor ein Deploy erst mit, wenn jemand
den Stecker zieht. Die Theke lädt sich nicht von selbst neu, sobald an ihr gearbeitet wurde (sie
darf sich nie mitten in einer Ausleihe erneuern), auch nicht hinter der Sperre: Dort stehen
Eingaben, die sich nicht als ungespeichert melden. Nach einem Update steht über dem Inhalt der
Hinweis „Neu laden". Ein Fenster, das nach dem Update öffnet, startet gleich mit der neuen Fassung.

### 16.3 Bestellbestätigung durch den Händler — `/bestellung/<token>`

Der Link aus der Bestellmail (§7). Der Händler sieht die Positionen, druckt bei Bedarf die
Etiketten und bestätigt; der Token steht im Pfad und wird deshalb nie protokolliert (Fund
„Geheimnis im Pfad landet im Log"). Sicherheitszuschnitt in SECURITY.md.

### 16.4 Schülerkonto — „Deine Ausleihen“ im Katalog

Schüler melden sich im Katalog an, sehen ihre Ausleihen mit dem Tag der Rückgabe, verlängern sie und
merken selbst vor. Es ist keine eigene Seite: Neben „Bücher suchen“ steht der Reiter „Deine Ausleihen“
(`frontend/src/lib/components/katalog/`, `internal/api/portal/schuelerkonto.go`).

- **Einschalten:** _Einstellungen → Ausleihe & Fristen → Schülerkonto im Katalog_
  (`schuelerkonto_aktiv`), ab Werk aus. Ohne Verzeichnisdienst (`LDAP_URL`) ist der Schalter
  verschlossen und das Schülerkonto aus. Dann ist der Katalog für alle offen und zeigt keine Reiter, und
  die Türen antworten 404.
- **Der Katalog beginnt mit der Anmeldung.** Vorher steht dort nichts, auch keine Suche; danach geht alles
  ohne neue Abfrage. Das ist ein Weg für alle: Erst suchen und sich zum Vormerken doch anmelden, wären zwei.
  Der Preis: Wer sein Passwort nicht weiß, sucht hier nicht, und das Kollegium kommt nicht hinein.
  Lehrkräfte suchen in „Mein Portal“ (§4.2). Einen Weg an der Anmeldung vorbei gibt es auch dann nicht, wenn
  das Programm das Kind nicht eindeutig in der Leserdatei findet, der Verzeichnisdienst nicht antwortet oder
  das Netz nach 50 falschen Passwörtern gesperrt ist. Sagt der Server nicht, ob es das Schülerkonto gibt,
  öffnet der Katalog ohne Anmeldung.
- **Anmeldung** mit Benutzername und Passwort des Schulportals am Verzeichnisdienst der Schule, auf derselben
  Seite wie beim Personal (`components/auth/AnmeldeKarte.svelte`). Das Programm legt dafür kein Konto an
  und speichert weder Passwort noch Zeitpunkt. Läuft sie nach einer Stunde beim Vormerken ab, klickt das Kind
  nach der neuen noch einmal auf „Reservieren“: Wartete das Buch auf sie, stünde es auf dem Namen des Nächsten
  am Rechner.
- **Zuordnung über Name und Klasse:** Eine gemeinsame Kennung haben Verzeichnisdienst und Leserdatei
  nicht, ein Geburtsdatum liefert er nicht. Unter den aktiven Schülern mit dem Nachnamen muss genau
  einer passen (`service.FindeSchuelerkonto`). Die Vornamen sind gleich, oder eine Seite lässt weitere
  weg („Mia“ und „Mia Sophie“); Bindestrich und Leerzeichen zählen gleich, „Anna“ und „Anna-Lena“ sind
  zwei Namen. Die Klasse ist dieselbe oder derselbe Zug im Nachbarjahrgang: Nach den Sommerferien nennt
  der Verzeichnisdienst schon die neue Klasse, die Leserdatei bis zum LUSD-Import die alte. Passt
  keiner oder passen zwei, gibt es keine Liste, sondern die Bitte, in die Bibliothek zu kommen: Geraten
  sähe ein Kind die Bücher eines anderen.
- **Grenzen der Zuordnung:** Wer in einen anderen Zug oder in die Oberstufe wechselt, kommt erst nach
  dem LUSD-Import wieder hinein. Passt der eigene Eintrag eines Kindes nicht, weil er fehlt, im
  Papierkorb liegt oder eine andere Klasse oder andere Vornamen nennt, und passt zugleich der eines
  Namensvetters, öffnet sich dessen Konto; ohne Geburtsdatum lässt sich das nicht erkennen. Als
  derselbe Name zählt dabei, was der Import gleichsetzt („Müller“ und „Mueller“, aber auch „Michael“
  und „Michal“).
- **Sichtbar** sind Name, Klasse, die laufenden Ausleihen mit Barcode, Frist und der Zahl ihrer
  Verlängerungen, „Gesucht“ an einem gesuchten Buch (§3) und die eigenen Vormerkungen. Der Barcode ist die Nummer, die auf dem Buch steht, wie in der
  Leserakte und auf der Mahnung (§1); zwei gleiche Bücher stehen deshalb in zwei Zeilen. Auf einem
  LMF-Etikett steht eine andere (§9). An einer Vormerkung steht keiner: Zurückgelegt wird irgendein Exemplar (§4.1). Keine
  Forderung, keine Sperre, keine Bemerkung, nichts Zurückgegebenes.
- **Verlängern:** „Verlängern“ steht an der Zeile, wenn es geht, dazu „noch 2-mal verlängerbar“; sonst
  steht dort der Grund. Wie oft und um wie viele Tage, stellt die Schule ein (_Einstellungen → Ausleihe &
  Fristen_: `max_verlaengerungen_schueler`, Vorgabe 2, höchstens 20; `frist_verlaengerung_tage`, Vorgabe
  21). Bei 0 verlängert nur die Theke, und die Zeile sagt nichts dazu. Der Server urteilt beim Klick noch
  einmal, unter der Sperre der Leserzeile (`service.VerlaengereEigeneAusleihe`), und rechnet wie die
  Theke ab der bisherigen Frist (§2.1). Es geht nicht:
  - beim Schulbuch und beim Gerät,
  - wenn ein anderer Schüler auf den Titel wartet, der ihn auch abholen dürfte und für den keins im Regal
    steht („ein anderes Kind wartet darauf“),
  - wenn die Frist vorbei ist: Das Verlängern begänne das Mahnen neu, das entscheidet die Theke,
  - wenn es oft genug war („schon 2-mal verlängert“); jede Verlängerung zählt, auch eine an der Theke,
    und eine übernommene Ausleihe beginnt bei 0,
  - bei einer Sperre am Leser und bei einem gesuchten Buch. Beides heißt wie beim Gerät nur „nur an der
    Theke verlängerbar“: Der Katalog nennt keine Sperre,
  - für Abgänger über den letzten Schultag vor den Sommerferien hinaus („länger geht es vor den Ferien
    nicht“).
- **Vormerken:** „Reservieren“ steht unter jedem Titel, den die Bibliothek zurücklegen oder auf den das Kind
  warten kann: Eins steht im Regal, ist verliehen, liegt im Abholfach oder ist bestellt
  (`repository.sqlExemplarErwartbar`). Sind alle gesperrt, wartete es vergeblich. Es gelten die
  Regeln der Theke (§4.1), dazu drei: Der Titel steht im Katalog (kein Lernmittel, §16.1), auf ein
  Exemplar lässt sich warten, und mehr Vormerkungen, als ein Schüler Bücher ausleihen darf (Einstellung
  „Max. Ausleihen“), hat niemand; die an der Theke angelegten zählen mit
  (`VormerkungsAbfragen.LegeEigeneAn`). Was danach geschieht, ist dasselbe wie bei jeder Vormerkung:
  Fenster an der Theke, Abholfach, Abholfrist.
- **Löschen** kann ein Schüler nur eigene Vormerkungen. Lag das Buch schon im Abholfach, bekommt es
  der Nächste; wartet niemand, ist es wieder frei und steht auf der Liste „Zurück ins Regal“, wie nach
  dem Ablauf der Abholfrist (§4.1).
- **Keine Nachricht an das Kind:** „Abholbereit bis …“ steht unter „Deine Ausleihen“ und am Treffer der
  Suche.
- **Rechner für alle:** Abgemeldet ist, wer auf „Abmelden“ klickt, die Seite verlässt oder neu lädt oder
  fünf Minuten nichts eingibt. Der Nächste beginnt mit einer leeren Anmeldung, auch wenn ihre Felder halb
  ausgefüllt waren, und danach mit einer leeren Suche. Oben und in der Meldung nach dem Vormerken steht der
  Name („Reserviert für Mia Muster“).
- **Schüleransicht zum Vorführen:** Auf einem Server mit `SCHUELERANSICHT=true`
  ([DEPLOYMENT.md](DEPLOYMENT.md)), ab Werk aus, beginnt der Katalog immer mit der Anmeldung. Darunter
  steht ein Demo-Zugang (Benutzername demo, Passwort demo), mit dem Satz, dass er im normalen Programm
  nicht zu sehen ist. Er öffnet den Katalog als erfundenes Kind; der Kopf trägt „Demo mit erfundenen Daten“.
  Verlängern und Vormerken gehen, aber es antwortet der Browser, auch auf die Anmeldung
  (`frontend/src/lib/components/katalog/beispielkonto.js`): Zum Server geht nur die Suche des offenen
  Katalogs, und neu geladen ist alles wie am Anfang. Jeder andere Zugang geht wie sonst an den
  Verzeichnisdienst. Eine Tür am Server hat die Ansicht nicht.

---

## 17. Einstellungen — die 16 Kategorien

Erreichbar unter _System → Einstellungen_ (`/einstellungen`, `components/einstellungen/kategorien.js`).
Jede Kategorie wird **einzeln** gespeichert: `PUT /api/einstellungen` nimmt nur die Felder dieser
Kategorie (`repository.EinstellungenPatch`, jedes Feld ein Zeiger); ein nicht gesendetes Feld
bleibt unangetastet — Prinzip „nil = unverändert" —, und ein Auftrag ohne ein einziges Feld
ist 400. Ein Speichern des ganzen Formulars hätte bei jeder Kategorie die Felder der anderen
mit Leerwerten überschrieben.

Die Felder der Einstellungen teilen sich zwei Rechte: „Schule und Ausleihregeln einstellen“
(`manage_school_settings`) öffnet Schule, Ausleihe & Fristen, Mahnwesen, Bestellwesen,
Schadensersatz und die Sommerferien, „Technik einstellen“ (`manage_settings`) Datenschutz & Sitzung,
Erreichbarkeit & Alarme, Postausgang, Webmail-Abgleich und Sicherung. Alles andere hat sein eigenes
Recht, die Spalte rechts nennt es. `PUT /api/einstellungen` lässt beide Rechte mit Feldern herein und
prüft jedes Feld gegen sein Recht (Kennzeichen `recht` in `EinstellungenPatch`); fehlt eines, ist
der Auftrag 403, und nichts wird gespeichert.

| #   | Kategorie                   | Inhalt                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | Recht                                                           |
| --- | --------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------- |
| 1   | **Schule**                  | Name, Anschrift und zwei Eigentumsvermerke fürs Etikett: Lernmittel (leer = Vorgabe) und Schülerbücherei, für Bücher aus Mitteln des Schulträgers (leer = kein Vermerk)                                                                                                                                                                                                                                                                                                                                                                                                                                                             | `manage_school_settings`                                        |
| 2   | **Ausleihe & Fristen**      | Tage je Buch / je Medium / je Gerät (Vorgabe 21, 7 und 14), Ausleihlimit je Schüler (Vorgabe 5), Eingangsjahrgänge (`lmf_eingangsjahrgaenge`, Vorgabe „5, 7"), Ferien-Leseclub, Schülerkonto im Katalog (`schuelerkonto_aktiv`, Vorgabe aus, §16.4), dazu, wie oft und um wie viele Tage Schüler dort selbst verlängern (`max_verlaengerungen_schueler`, Vorgabe 2; `frist_verlaengerung_tage`, Vorgabe 21)                                                                                                                                                                                                                                                                      | `manage_school_settings`                                        |
| 3   | **Mahnwesen**               | automatische Ausleihsperre: ab wie vielen überfälligen Medien und nach wie vielen Toleranztagen (`max_overdue_items`, `max_overdue_days`), ohne Geräte und Dauerleihen                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | `manage_school_settings`                                        |
| 4   | **Klassenleitungen**        | Klasse → E-Mail der Klassenleitung (`klassen_lehrer_mapping`); Empfänger für Sammel-Mahnlauf und Abgänger-Kontoauszüge; kommt aus der LUSD-Datei oder von Hand und rückt zum Schuljahreswechsel mit auf, mit der Versetzung wie mit dem LUSD-Import ([LUSD.md](LUSD.md) §6); zieht mit, wenn das Zugangskonto dieser Adresse eine andere bekommt, und fällt mit ihm, danach meldet die Selbstprüfung die Klasse ohne Klassenleitung; die Adresse eines Ehemaligen gilt nicht (§8.2)                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | `assign_class_teachers`                                         |
| 5   | **Bestellwesen**            | Bedarfswarnung an/aus (Schulbücher, deren Bestand nicht für die Kinder im nächsten Schuljahr reicht, §7), Preise erfassen, Rückfrage vor dem Senden einer Bestellung (`bestellrueckfrage_aktiv`, Vorgabe an), Gültigkeit des Bestätigungs-Links für den Händler in Tagen (`bestelllink_gueltigkeit_tage`, Vorgabe 21)                                                                                                                                                                                                                                                                                                           | `manage_school_settings`                                        |
| 6   | **Lieferanten**             | Händler mit E-Mail und Kundennummer; genau **einer** ist Hauptlieferant und wird im Bestellformular vorausgewählt                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | `manage_suppliers`                                              |
| 7   | **Schadensersatz**          | Angaben für den Schadensersatz-Bescheid: Nummer des Schulamtsbereichs und Schulnummer (Teil der Referenznummer), Aufsichtsbehörde (Name und Anschrift), Name der Schulleitung, Geschäftszeichen, Bearbeiter, Durchwahl (freiwillig), Zahlstelle und Bankverbindung (vorbelegt aus dem Musterschreiben), Zahlungsfrist in Tagen ab Briefdatum (Vorgabe 28); Schalter **„Immer mit dem Einkaufspreis rechnen"** (`ersatzwert_immer_kaufpreis`): aus gilt ab dem zweiten Verleihjahr der Listenpreis (Arbeitshilfe des Landes), ohne erfassten Listenpreis ersatzweise der Einkaufspreis; an gilt immer der Einkaufspreis              | `manage_school_settings`                                        |
| 8   | **Datenschutz & Sitzung**   | Löschfristen (Lesehistorie 1 Tag, Lernmittel-Historie 730 Tage, Anliegen 365 Tage, Audit 24 Monate), wie lange Erledigtes in „Mein Portal“ steht (Vorgabe 30 Tage, §4.2), Karenzzeit für Ehemalige (Vorgabe 90 Tage, §8.2), Theke leeren nach _n_ Minuten (Vorgabe 5), Sperrbildschirm nach _n_ Minuten (Vorgabe 15)                                                                                                                                                                                                                                                                                                                | `manage_settings`                                               |
| 9   | **Erreichbarkeit & Alarme** | öffentliche Adresse (Basis für Bestätigungs-Link, Katalog- und Monitor-Adresse; leer = keine Links), Alarm-Empfänger (leer = alle aktiven Admins mit zustellbarer Adresse)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | `manage_settings`                                               |
| 10  | **Mail**                    | SMTP-Postausgang mit Verbindungstest, Test-Mail; bei jeder Mail steht im Postfach der Name der Schule als Absender; zweiter Absender mit Häkchen, welche Mails über ihn gehen: Mails aus Mein Portal (ab Werk), Mahnlisten und Abgänger-Auszüge an die Klassenleitungen, Bestellmails; alle anderen, und ohne Adresse alle, gehen über den Postausgang; **Adressen aus dem Webmail**: Zugang zum Roundcube der Schule, monatlicher Abgleich mit dem globalen Adressbuch, der Konten mit Platzhalter-Adresse ihre Adresse der Schule einträgt (Probelauf und Knopf „Jetzt abgleichen“); **Mail-Vorlagen** `MAHNUNG_ELTERN` (gedruckter Elternbrief: `{{.Vorname}} {{.Nachname}} {{.BuchListe}} {{.Frist}}`), `MAHNUNG_VOLLJAEHRIG` (derselbe Brief an einen volljährigen Schüler) und `BESTELLUNG_HAENDLER` (Bestellmail: `{{.Datum}} {{.Kundennummer}} {{.AnzahlTitel}} {{.AnzahlExemplare}} {{.BestaetigungsLink}} {{.LinkGueltigBis}} {{.Mittel}} {{.Nachlass}} {{.Schule}}`) — Platzhalter je Typ, Gate `mail_vorlagen_platzhalter_test.go`. Die SMTP-Daten aus der `.env` werden nur beim ersten Start übernommen; danach gilt die Datenbank | `manage_settings` / `edit_mail_templates` (nur die Vorlagen)    |
| 11  | **LMF-Aktionen**            | Massenverlängerung: alle offenen Lernmittel-Ausleihen **einer Klasse** auf ein neues Rückgabedatum (`POST /api/ausleihen/global-extend-lmf`), mit Rückfrage vor dem Ausführen. Verlängert wird nur, was früher fällig ist; ein Band für mehrere Jahre behält seine Frist, ein überfälliges Buch eines Ehemaligen auch (§2.2). Ein Datum in der Vergangenheit oder mehr als 13 Jahre voraus weist der Server ab                                                                                                                                                                                                                                                                                                                                                                                                   | `edit_lmf_plan`                                                 |
| 12  | **Datenverwaltung**         | Übernahme aus der bisherigen Bibliothekssoftware (Paketdatei, nur mit `import_altsoftware` und nur im leeren Programm), Listenimport (ISBN + Stückzahl, §13), Daten exportieren (Katalog als CSV), **Offline-Sicherungen einspielen** (siehe §18.4)                                                                                                                                                                                                                                                                                                                                                                | `import_altsoftware` / `import_export_books` / `export_books`       |
| 13  | **LUSD & Versetzung**       | LUSD-Abgleich (§8), auch der Weg ins neue Schuljahr; als Notweg „Klassen von Hand hochzählen“, wenn die Datei noch die alten Klassen trägt ([LUSD.md](LUSD.md) §6); die Sommerferien für den LMF-Plan (§2.3) (Rechte: import_students, promote_students bzw. für die Sommerferien manage_school_settings)                                                                                                                                                                                                                                                                                                                          | `import_students` / `promote_students` / `manage_school_settings`|
| 14  | **Sicherung**               | Schalter „Jede Nacht selbst sichern“ (`sicherung_an`), Vorgabe aus: Der Server der Schule wird selbst gesichert. An: Nachtsicherung, Kopie außer Haus, Restore-Probe (§15). Aus: keine eigene Sicherung, keine Probe, ältere Stände werden nach der Aufbewahrung gelöscht (`internal/jobs/sicherung_aus.go`), die Selbstprüfung nennt das ohne Befund                                                                                                                                                                                                                                                                                        | `manage_settings`                                               |
| 15  | **Betriebsbereitschaft**    | Selbstprüfung (§15)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | `view_system_status`                                            |
| 16  | **Fehler im Log**           | Fehlermeldungen des Servers aus den letzten 24 Stunden (§15)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | `view_system_status`                                            |

---

## 18. Theke: Ergänzungen zur Omnibox (§1)

### 18.1 Kamera als Barcode-Scanner

Der Handscanner ist der Normalfall. Zusätzlich kann die Kamera des Geräts scannen
(`ThekenKamera.svelte`), gedacht für Laptops oder Tablets ohne Scanner. Sie liest mit dem Erkenner des
Browsers; hat er keinen, lädt beim Einschalten `html5-qrcode` nach (`barcodeErkennung.js`). Der Schalter
sitzt im Omnibox-Feld und in den Suchfeldern von Medienkatalog, Bücherstapel, Leserdatei und Bestellungen.

### 18.2 Passbild per Webcam

In der Theke lässt sich ein Passbild aufnehmen (`WebcamAufnahme.svelte`,
`POST /api/schueler/{id}/photo`). „Foto aufnehmen“ hält das Kamerabild an; den Rahmen im
Hochformat 4:5 verschiebt man und zieht ihn an einer Ecke größer oder kleiner, wie beim Profilbild
im Google-Konto (`PassbildZuschnitt.svelte`). Er beginnt am hellen Ausschnitt des Suchers, wird
nicht kleiner als ein Viertel davon, und nur sein Inhalt wird zum Passbild. Das Bild wird
**verschlüsselt** gespeichert (`schueler_fotos.foto_encrypted`, AES). Aufnehmen verlangt das Recht
`upload_photos`, ausgeliefert wird es nur mit `view_students`.

### 18.3 Theke leeren und Sperrbildschirm

Nach `theke_leeren_minuten` ohne Eingabe (Vorgabe 5) schließt sich die offene Leserakte,
nach `sperre_minuten` (Vorgabe 15) erscheint der Sperrbildschirm — die Anwendung steht dann
ausgeblendet dahinter; entsperrt wird mit dem Passwort, nicht mit Maus oder Tastatur. Beides ist
Datenschutz an einer Theke, an der Schüler mitlesen können (Kategorie Datenschutz & Sitzung).
Das Abmelden leert die Theke ebenso, dazu die Mahnliste und die Bescheide; eine offene Rückfrage gilt
als nicht beantwortet, die letzte Meldung geht, und der Medienkatalog beginnt vorn, ohne Kreuze,
Suchwort und den zuletzt geöffneten Titel, ebenso das Druck-Center ohne den liegen gebliebenen
Etikettenbogen und die Bestellung ohne Suchwort.
Das nächste Konto beginnt auf seinem ersten Bildschirm wie nach dem Laden der Seite, nicht auf dem
des vorigen, auf welchem Weg auch immer abgemeldet wurde. Kommt die Antwort auf einen Scan oder eine Suche erst danach an, öffnet sie keine
Akte, keine Rückfrage und keine Trefferliste mehr; was der Server gebucht hat, bleibt gebucht, und ein
Buch, das den Server nicht erreicht hat, geht mit dem Leser oder Ausweis vom Scan in die Warteschlange.

Der Server sperrt die Anmeldung mit: Neuladen oder ein neuer Tab zeigen wieder den
Sperrbildschirm, und hinter ihm liefert der Server keine Daten. Erreicht ihn die Sperre nicht
(Neustart, kurzer Ausfall), fragt der Bildschirm jede Minute noch einmal, bis er sie bestätigt.
Alle Fenster eines Browsers sperren und öffnen gemeinsam; wird in einem gearbeitet, sperrt
keines. Wer aus dem Programm in den Katalog oder zum Monitor wechselt, wird nach derselben Frist
gesperrt, gerechnet ab der letzten Bedienung im Programm; „Zurück" zeigt dann den Sperrbildschirm.
Das Fenster zu schließen meldet nicht ab: Innerhalb der Frist geht das Programm beim Öffnen ohne
Passwort wieder auf, danach beginnt es mit dem Sperrbildschirm. Ebenso, wenn der Rechner länger
geschlafen hat als die Frist. Schlief er kürzer, aber länger als die Frist der Theke, ist sie vor der
ersten Eingabe leer: Das nächste Buch geht nicht an den Leser, der davor dastand.
Ist der Mailserver der Schule nicht erreichbar, schließt das Passwort trotzdem auf — der Server
prüft es dann gegen einen Wert, den er sich bei der Anmeldung gemerkt hat und beim Abmelden löscht.

Denselben Sperrbildschirm zeigt der Server 10 Stunden nach der letzten Passworteingabe, auch
mitten in der Arbeit; er nennt dann diesen Grund („Gesperrt nach 10 Stunden"). Eine offene Maske
bleibt dahinter stehen, und wer gerade auf „Speichern" geklickt hat, klickt nach dem Aufschließen
noch einmal: Gespeichert wurde nichts. Die Frist ist nicht einstellbar; sie deckt den längsten
Schultag mit einer Stunde Puffer.

### 18.4 Die Theke ohne Verbindung

Fällt die Verbindung aus, geht der Betrieb an der Theke weiter. Was dabei geschieht:

**Scannen.** Jeder Scan wird auf dem Theken-Rechner eingeordnet, wie es sonst der Server tut
(`scanEinordnen.js`, der Zwilling von `omnibox.go`): `B-…` und `LMF-…` sind Bücher,
`A-…`/`S-…`/`L-…` sind Ausweise, `G-…` sind Geräte. Eine nackte Ziffernfolge entscheidet die
Buch-Barcode-Liste, die der Rechner bei jeder Anmeldung holt (`GET /api/action/buchbarcodes`,
nur Buchnummern, keine Personendaten); ein Etikett aus der bisherigen Bibliothekssoftware wird dafür aus der EAN-13
zurückgerechnet. Die gedruckte Nummer eines solchen Etiketts (§1) findet nur der Server. Steht die Nummer nicht auf der Liste, ist sie ein Ausweis, wenn sie die Form
eines alten Ausweises aus der bisherigen Bibliothekssoftware hat („B“ und elf Ziffern, verschlüsselter Leserbarcode der bisherigen Bibliothekssoftware);
sonst gilt der Scan als **unklar** und wird nicht gebucht — wer hier riete, schriebe das
nächste Buch einer fremden Person zu.

**Personen.** Ein ohne Netz gescannter Ausweis wird als NUMMER gemerkt; die folgenden Bücher
tragen sie, der Server löst sie beim Nachbuchen auf. Vor jedem weiteren Buch fragt die Theke
den Server nach dem gemerkten Ausweis; erreicht sie ihn nicht, geht das Buch mit der Nummer in
die Warteschlange und nie ohne Person hinaus, denn der Server läse es als Rückgabe. Personendaten
liegen bewusst nicht auf dem Rechner — eine Namenssuche gibt es ohne Netz deshalb nicht. Ein
unklarer Scan lässt den Merker fallen: Ab dann wird nichts mehr zugeordnet, bis ein eindeutiger
Ausweis kommt. Escape und das Leeren der Theke lassen ihn fallen wie ein offenes Konto. Ein
anderer Ausweis ersetzt ihn erst, wenn der Server ihn annimmt; nach einem unbekannten bleibt er
stehen wie online das Konto davor.

**Warteschlange.** Die Scans liegen in einer lokalen IndexedDB (`offlineWarteschlange.js`) mit
Scan-Zeitpunkt und Idempotenz-Schlüssel. Ein Band oben zeigt den Zustand; die Theke wird dabei
nicht verdeckt, und ohne Netz sperrt auch der Inaktivitäts-Wächter nicht (aufgeschlossen wird
am Server, und der ist dann nicht erreichbar). Dasselbe gilt, wenn nur das Programm am Server oder
seine Datenbank steht: Der Browser meldet dann weiter Netz, deshalb fragt der Wächter vor dem Sperren
den Server (`/health`) und ohne Antwort jede Minute noch einmal. Fällt der Server erst aus, wenn schon
gesperrt ist, bleibt es dabei, bis er zurück ist; der Sperrbildschirm sagt es. Dasselbe gilt für einen
Rechner, der über die Frist hinaus schlief: Seine erste Eingabe sperrt sofort, auf eine Antwort des
Servers kann sie nicht warten. Geleert wird die Theke weiter. War die Sperre fällig, wenn die Verbindung
zurückkommt, überträgt der Rechner erst die Warteschlange und sperrt dann. Wer seither an der Theke
gescannt hat, wird nicht gesperrt.

Die Warteschlange teilen sich alle Fenster des Browsers: Jedes zeigt, was wartet, auch nach dem
Neuladen auf der Anmeldeseite, fragt vor dem Schließen nach und schickt es vor seinem nächsten Scan
hinaus.

**Nachbuchen.** Kommt die Verbindung zurück, schickt der Rechner die Warteschlange in Portionen an
`POST /api/action/nachbuchen`, spätestens mit dem nächsten Scan und vor ihm: Überholte die Rückgabe
eines Buchs seine wartende Ausleihe, stünde es danach bei dem Kind, das es abgegeben hat. Der Server
bucht die Wirklichkeit: Lag das Buch bei jemand anderem, nimmt er es dort zurück und leiht es neu
aus; lag es schon vor dem Besuch bei der Person selbst, nimmt er es zurück wie am Netz (der Rechner
schickt mit, wie lange sie schon an der Theke stand); eine Rückgabe hinter einer neueren Buchung
weist er ab. Gebucht wird mit dem Scan-Zeitpunkt (höchstens der Serverzeit), und jeder Schlüssel
genau einmal. Ohne Anmeldung ruht das Nachbuchen: Wer mitten darin abmeldet, beendet es nach der
Portion, die schon unterwegs ist; was deren Antwort zu prüfen gibt, sagt dann nur die Meldung
(unten). Mit der nächsten Anmeldung eines Kontos mit Theken-Recht geht hinaus, was wartet; ein Konto
ohne das Recht liest im Band, dass es dafür eine andere Anmeldung braucht.

**Meldungen.** Jede Abweichung vom Scan hält der Server fest, und bei einer gebuchten Wirkung, was
noch zu tun ist: das Buch ins Abholfach legen, ein reserviertes zurück ins Regal, die Aufsicht
informieren. Am Netz sagt es die Theke beim Scan; ohne Netz, und wenn die Antwort einer Buchung am
Netz nicht ankam, sagt es nur diese Meldung, auch dass ein abgeschriebenes Buch am Netz nur zurückkam
und die Ausleihe noch fehlt (dort leiht erst der nächste Scan aus). Sie nennt nicht, für wen das Buch
ist, und bei einer Sperre nicht den Grund: Sie bleibt stehen, auch wenn die Person gelöscht wird. An der Theke steht
dafür am Band ein Knopf mit der Zahl der offenen Meldungen; dahinter die Liste mit Zeitpunkt,
Buch, Person, Ergebnis und Grund, quittierbar mit „Erledigt". Die Zahl gehört jeder Theken-Rolle
(`perform_actions`), die Liste verlangt `view_students` — sie nennt Namen und Klassen. Offene
Meldungen erscheinen nach 14 Tagen als Warnung in der Betriebsbereitschaft; quittierte werden
nach der Lesehistorie-Frist gelöscht, spätestens nach 30 Tagen.

**Sicherung.** Bleibt ein Arbeitsplatz dauerhaft ohne Verbindung, lässt sich seine Warteschlange
als Datei sichern und an einem anderen Rechner unter _Datenverwaltung → Offline-Sicherungen
einspielen_ nachbuchen. Der Idempotenz-Schlüssel wandert mit: Dieselbe Datei zweimal eingespielt
bucht nichts doppelt. Sichern kann jeder, auch ohne Anmeldung; einspielen dort wie im Band nur, wer
an der Theke buchen darf (`perform_actions`), denn gebucht wird unter dem Konto, das beim Übertragen
angemeldet ist.

Nicht im Umfang: Anmelden ohne Server, Schülerdaten auf dem Rechner, Geräteausgabe ohne Netz,
Umbuchen im Online-Weg und die scannende Person im Protokoll (nachgebucht wird unter dem Konto,
das beim Übertragen angemeldet ist).

Gehalten von den Browser-Tests `frontend/e2e/theke-ohne-netz-*.spec.js` und
`theke-gleicher-schluessel.spec.js`, am Stack mit abgeschaltetem Netz und gestellter Uhr.

### 18.5 Selbstanmeldung fürs Kollegium

Wer sich mit einem Postfach der Schuldomäne (`SELBSTANMELDUNG_DOMAIN`) anmeldet und noch kein
Konto hat, bekommt einen **inaktiven** Eintrag; anmelden kann er sich damit nicht. Die
Anfrage erscheint unter _Benutzer & Rechte → Benutzer_ in einer Zeile unter der Suche und wird dort freigeschaltet
(`internal/auth/selbstanmeldung.go`). Ohne diesen Weg müsste das ganze Kollegium vorab von Hand angelegt
werden — was niemand tut. Die Freischaltung bleibt auch mit der Anmeldung über LDAP: Sie betrifft nur
Personen ohne Konto, denn LDAP fragt nur für ein vorhandenes Konto; Lehrkräfte aus der Übernahme
haben ein freigeschaltetes Konto mit ihrem Kürzel (`internal/altsoftware/schreiber_personen.go`).

### 18.6 Hinweise beim Scannen von Büchern

Trägt das Exemplar einen Hinweis (§13, „Hinweis beim Scannen“), zeigt ihn die Theke bei der Ausleihe, bei
jeder Rückgabe und wenn ein abgeschriebenes Buch zurückkehrt. An der Buchung ändert er nichts: Es blitzt
grün, und wartende Scans gehen weiter. In der Schnellrückgabe steht kein Konto da; dort nennt die Zeile
unter dem Scanfeld nur das letzte Buch und geht mit dem nächsten Scan.

Nach der Buchung eines Schulbuchs an einen Schüler fragt der Dienst drei Dinge
(`AusleihDienst.verarbeiteAusleihe`); keines hält die Ausleihe auf, und ein Fehler dabei landet
im Log:

- **Doppelt** (`doppelt_hinweis`, `repository.ZaehleBuchBeimKind`): Das Kind hat ein weiteres
  Exemplar desselben Buchs offen, auch in einer anderen Auflage (`COALESCE(werk_id, id)`). Die Zeile
  nennt, wie oft es das Buch jetzt hat (`doppelt_anzahl`).
- **Sonst niemand in der Klasse** (`klassen_hinweis`, `repository.FindeBuchFremdInKlasse`):
  Mehr als die Hälfte der Klasse, mindestens fünf Kinder, hat Schulbücher für das Schuljahr, und
  kein anderes davon hat dieses Buch. Klasse und Schwelle sind die der Klassensatz-Übersicht
  (§4.3). Verglichen wird nur mit Schulbüchern desselben Schuljahres, gelesen an der Frist:
  Beim Büchertausch hat die Klasse noch die alten Bücher, während die neuen ausgehen, und ab dem
  ersten Tag des Tauschs gilt jedes neue Schulbuch dem nächsten Schuljahr (§2.3). So bekommt das
  erste Kind mit dem neuen Buch keinen Hinweis, und ein altes Buch im neuen Stapel fällt auf.
  Die Oberstufe fragt es nicht, dort lernen Kurse statt Klassen. Vor der Hälfte und beim
  zweiten Kind mit demselben falschen Buch bleibt es still; ein Wahlfach (Latein, Ethik) bekommt
  beim ersten Kind nach der Hälfte einmal einen Hinweis, der nicht stimmt.
- **Andere Auflage** (`auflagen_hinweis`, §13).

Die Theke zeigt je Hinweis eine Zeile über dem Konto, mit dem Titel (`utils/ausgabeHinweise.js`,
`OmniboxThekeHinweise.svelte`). Bei diesen dreien blitzt sie orange und hält die Reihe wartender Scans
an wie bei der Fremdrückgabe. Die Zeilen stehen, bis ein anderer Leser geladen oder das Konto geschlossen wird:
Beim Bücherstapel kommt der nächste Scan nach einer Sekunde, eine Zeile bis zum nächsten Scan
läse niemand. Wer das Buch zurücknimmt (erneut scannen), nimmt seine Zeilen mit. „jetzt zweimal“ gilt
dem Buch über alle Auflagen: Gibt das Kind eines davon zurück, gleich welches, zählt die Zeile herunter
und geht, wenn es nur noch eines hat. Eine Snackbar
ginge nicht: „Only one snackbar may be displayed at a time" (M3, Snackbar, Guidelines), und sie
verschwindet von selbst. Belegt: `internal/repository/buch_in_klasse_pg_test.go`,
`internal/api/theke/auflagen_theke_pg_test.go`, `frontend/src/lib/stores/omniboxAusgabeHinweise.test.js`,
`frontend/e2e/auflagen-theke.spec.js`.

**Bemerkung zum Leser** (entschieden): Trägt die Akte eine Bemerkung (§12.3), steht sie an der Theke als
Zeile über dem Konto, solange es offen ist, mit demselben Symbol wie der Hinweis am Exemplar. „Ladekabel
vom Laptop fehlt noch“ muss sehen, wer gleich ausleiht, nicht erst, wer die Stammdaten aufschlägt. Sie
hält nichts an und verlangt keinen Klick. Der Text kommt aus der Akte, die die Theke ohnehin lädt; ohne
`view_students`, ab Werk bei Helfern, gibt es deshalb auch die Zeile nicht. Auch eine alte Bemerkung
steht da, etwa eine aus der bisherigen Bibliothekssoftware: Erledigtes löscht man in der Akte. Belegt:
`frontend/src/lib/components/omnibox/OmniboxAktiverLeser.test.js`,
`frontend/e2e/bemerkung-theke.spec.js`.

---

## 19. Barrierefreiheit

Die Anwendung ist auf WCAG 2.1 AA gebaut; geprüft wird das mit zwei Browser-Gates.

**Was geprüft wird.**

- **`e2e/barrierefreiheit-axe.spec.js`:** axe-core mit den Regeln WCAG 2.0/2.1 A und AA über
  Anmeldung, Katalog, jede Monitor-Folie und alle 15 internen Hauptansichten, je im
  **Anfangszustand**; Reiter, Dialoge und Unteransichten werden nicht mitgescannt. Dazu
  `<html lang="de">`, genau ein `<main>`, eine Überschrift je Seite, Skip-Link als erstes Fokusziel.
  Gescannt wird mit „Bewegung reduzieren“, weil axe mitten in einer Einblendung gemischte Farben liest.
- **`e2e/barrierefreiheit-dialog.spec.js`:** Ein Dialog nimmt den Fokus, hält ihn über 25 Tab und 5
  Shift+Tab und gibt ihn bei Escape an den Auslöser zurück; Tabellen tragen Beschriftung und `scope`;
  `prefers-reduced-motion` setzt Animationen auf 0 s.

Keine dieser Prüfungen ersetzt einen Durchgang mit einem Screenreader (NVDA, VoiceOver); der hat
nicht stattgefunden.

**Was gebaut ist,** in Bauteilen statt in Seiten: die Fokusfalle (`ui/fokusFalle.js`) in jedem Dialog,
im Sperrbildschirm und in den zwei Theken-Alarmen (`OmniboxSperrHinweis`, `OmniboxVormerkungHinweis`,
als `alertdialog`); `ui/Tabelle.svelte` mit Pflicht
zur `beschriftung` (Ratsche `frontend-hygiene-tabellen`) und `scope`; Skip-Link und das eine `<main>`
mit unsichtbarer `h1` aus dem Menü (`layout/SkipLink.svelte`, `layout/Hauptbereich.svelte`), denn sichtbare Seitenköpfe bleiben abgeschafft. Rahmen von Feld,
Select und Suchfeld stehen in der Rolle `outline` (4,5:1 auf Weiß) statt `outline-variant` (1,7:1),
weil WCAG 1.4.11 für Bedienelemente 3:1 verlangt. Meldungen pausieren unter Maus und Fokus (2.2.1),
Fehler sind `role="alert"`, die Omnibox führt per `aria-activedescendant` durch die Treffer. Zeile und
Kachel sind keine Knöpfe: Der Name bzw. Titel öffnet die Akte, im Medienkatalog das Cover.

**Bekannte Lücken (offen, keine davon im Gate versteckt):**

- Der Ausweis-Designer (Zeichenfläche `designer/CanvasFlaeche`) ist Maus- und Touch-Arbeit ohne
  Tastaturweg.
- Die PDFs (gofpdf) sind ungetaggt — HTML-Druckweg oder begründete Ausnahme, offen
  ([ARCHITEKTUR.md](ARCHITEKTUR.md) 11.5).
- Nicht gescannte Zustände (Reiter, Dialoge, Unteransichten) können weitere Verstöße tragen;
  gemessen sind sie nicht.

Regel für neue Oberfläche: Ein interaktiver Container (Zeile, Kachel) enthält keine weiteren
Bedienelemente — der Name oder Titel ist der Knopf. Farben kommen nur aus den Rollen in
`frontend/src/styles/rollen.css`; Palettenklassen wie `slate-*` trägt die Oberfläche nicht mehr
(`frontend/src/lib/frontend-hygiene-farben.test.js`).

---

## 20. Bewusst nicht gebaut

Was vorgeschlagen, zum Teil gebaut und dann verworfen wurde. Der Code zeigt es nicht; ohne
diese Liste käme derselbe Vorschlag wieder. Je Zeile: was, wann entschieden, warum nicht.
Technische Alternativen stehen in [ARCHITEKTUR.md](ARCHITEKTUR.md) 4.3.

| Was | Entschieden | Warum nicht, und was gilt |
| --- | --- | --- |
| **Zahlen oder Kacheln auf dem Ruhebildschirm der Theke** (überfällig, Abholfach, Klassensätze, Meldungen) | 02.09.2026, gebaut mit `34f4d409`, entfernt mit `347647a7` | „Überfällig" ist im Schuljahr immer groß, hinter dem Abholfach stand keine Liste, die übrigen Zahlen standen schon als Abzeichen im Menü. Die Theke zeigt im Ruhezustand nur das Scanfeld; Zahlen stehen in Statistik, Mahnwesen und Anfragen |
| **Sperre für den zweiten Scan desselben Buchs an der Theke** | 06.10.2026 (`1b727ab0`) | Sie hätte nur den doppelten Scan gefangen und den gewollten zweiten Scan verweigert; die bisherige Bibliothekssoftware hat sie auch nicht. Stattdessen klingt eine Ausleihe anders als eine Rückgabe (`726ffc19`); den Stand hält `frontend/e2e/theke-schnellrueckgabe.spec.js` |
| **Eigene oder einstellbare Farbe für die Ausleihe, Schalter für die Töne der Theke** | 06.10.2026 | Ausleihe und Rückgabe bleiben grün, der Unterschied liegt im Ton |
| **Eigene Uhr für die Schnellrückgabe** | 06.10.2026 | Sie endet mit dem Leeren der Theke (Einstellungen → Datenschutz & Sitzung); eine zweite Frist gibt es nicht |
| **Farben je Fach** | 06.10.2026 | Die Oberfläche trägt nur die Farbrollen; ein Titel ohne Cover zeigt einen neutralen Platzhalter (`ui/BuchCover`) |
| **Auswahlfelder für „von" und „bis" am Jahrgang des Titels** | 08.10.2026, am Bild der Maske | Tippen ist schneller: „7 bis 10" sind im Zahlenfeld vier Tasten, im Auswahlfeld acht, und dessen Liste zeigt sechs von zehn Einträgen. Die zwei Zahlenfelder bleiben, „bis" geht mit „von" mit |
| **Enddatum am Leser** | 30.09.2026 (`7f09a055`) | Wer das Kollegium verlässt, wird dann als ehemalig markiert (§8.2); ein Datum im Voraus pflegt niemand |
| **Meldung, wenn zwei Plätze dasselbe Feld eines Titels ändern** | 06.10.2026 (`283eb6eb`) | Die Maske schickt nur geänderte Felder; damit verliert niemand, was er nicht angefasst hat. Ändern beide dasselbe Feld, gilt der spätere Eintrag (`frontend/e2e/buchmaske-zwei-plaetze.spec.js`) |
| **Seite zum Umbenennen, Zusammenlegen und Löschen von Klassen** | 30.09.2026 (`2cbf5ffc`) | Die Klasse wird an den Eingabestellen ausgewählt statt getippt; falsche Klassen entstehen so nicht, und die Klassen selbst kommen aus der LUSD |
| **Sammelseite „Schuljahreswechsel"** mit LMF-Plan, Abgängern und LUSD/Versetzung als Reitern | 05.09.2026 | Sie stand einen Abend und verwirrte. Der LMF-Plan steht unter System → Schuljahreswechsel, die Abgänger unter Verwaltung, LUSD und Versetzung in den Einstellungen (`frontend/src/lib/menue.js`) |
| **Unterteilung der Ausleihliste der Leserakte nach Bücherei und Lernmittel** | 01.10.2026 | Abgelehnt; das Kennzeichen „Lernmittel" an der Zeile bleibt |
| **Anzahl je Titel im Wareneingang, für Teillieferungen** | 14.12.2026, am Bild | Lieferungen kommen in der Regel vollständig. Kommt erst ein Teil, bucht der Scan an der Theke genau die Bücher ein, die da sind; ihre Etiketten druckt das Druck-Center auch vor dem Einbuchen. Aus einer Zahl wüsste das Programm bei beklebt gelieferten Büchern nicht, welche Nummern im Karton lagen |
| **Mail an den Besteller, wenn der Händler bestätigt** | 01.11.2026 | Der Stand steht im Programm (Bestellhistorie, Wareneingang, geöffnete Bestellung), und die Bestellung merkt sich nicht, wer bestellt hat |
| **Zugang ohne Mailserver für Tester** | 08.09.2026, gebaut mit `61579dab`, zurückgenommen mit `96299161` | Er wurde nicht mehr gebraucht. Angemeldet wird nur gegen den Mailserver der Schule ([ARCHITEKTUR.md](ARCHITEKTUR.md) A2); die fertige Fassung liegt im ersten Commit |
| **A4-Bogen mit acht Ausweisen zum Ausschneiden** | 24.08.2026 (`d64eb7c2`) | Als Notbehelf gedacht, im Alltag ohne Nutzen. Gedruckt wird auf dem Kartendrucker oder als Klebeetikett mit Name, Klasse und Strichcode (§9) |
| **Feld „Beschreibung / Klappentext" am Titel, Klappentext aus der DNB** | 22.09.2026 (keine Übernahme); Feld entfernt am 03.10.2026 (`ecd784d4`, Migration 156) | Ein Klappentext gehört dem Verlag; frei nutzbar sind die Titeldaten und die Normdaten der DNB. Das Feld zeigte nur die Maske „Titel bearbeiten", und es war leer |
| **Google Books als Quelle für Titeldaten streichen** | 24.09.2026 | Die Reihenfolge bleibt DNB, Google Books, OpenLibrary (`internal/katalogdienste/katalogdienste.go`). Für Schlagworte wird nur die DNB gefragt (§13) |
| **Nachbau des Etiketts aus der bisherigen Bibliothekssoftware beim Nachdruck** | 30.09.2026 (`3aebd294`) | Scanwert und gedruckte Nummer sind dieselben. Nachgedruckt wird das Etikett dieses Programms (§9) |
| **Reihe neuer Nummern ohne Exemplar im Druck-Center** („Neue Barcodes" ab einer Start-Ziffer, auch aus `barcode_seq` gezogen) | 22.10.2026 | Jede Nummer entsteht mit ihrem Exemplar: bei der Bestellung (§7), in der Maske des Titels und bei der Übernahme aus der bisherigen Bibliothekssoftware. Eine Nummer, die nur auf Papier steht, gehört keinem Exemplar, und eine Bestellung könnte sie ein zweites Mal vergeben |
| **Seitenzahlen, die über alle Ausdrucke des Zugangsbuchs weiterlaufen** („fortlaufend paginiert" im Leitfaden Lernmittelfreiheit, 11.5) | 29.10.2026 | Jeder Ausdruck steht für sich |
| **Sprung zum heutigen Tag im LMF-Plan von Mein Portal** | 28.11.2026 | Nach dem Sprung stünden Reiter, Überschrift, Spaltenköpfe und „Als PDF“ über dem Bild, und eine haftende Leiste ist hier nicht gewollt. Gebraucht würde er nur an wenigen Ausgabe- und Tauschtagen; der Plan ist nach Datum sortiert, und die Zeilen von heute sind farbig hinterlegt. Auch kein Knopf „Heute“ |
| **Die Ablehnung des Nachbuchens beim Abmelden aus dem Band nehmen** (§18.4) | 03.12.2026 | Ihr Satz stimmt danach weiter: Die Vorgänge warten unverändert auf diesem Rechner, denselben Stapel lehnt der Server wieder ab, und der Rat darin („mit dem Bibliotheks-Konto anmelden“, „Bibliothek verständigen“) gilt an der Anmeldemaske und für ein Konto ohne Buchungsrecht genauso. Sie fällt mit der nächsten Anmeldung, die an der Theke buchen darf (`offlineSync.init`) |
| **Die Zeile einer überfälligen Ausleihe rot färben** | 04.12.2026 | Material 3 kennt für eine Listenzeile keinen Fehlerzustand, Rot ist für Fehler; Google Classroom, Koha, Microsoft Planner und Todoist färben das Datum. Nach dem Büchertausch wäre oft die ganze Liste rot. Überfällig steht am Datum: rot, mit Zeichen. Überfällige Ausleihen in der Leserakte nach oben zu stellen, wie Google Tasks, ist vorerst auch nicht gewünscht |
| **Medientyp frei eintippen** (Eingabefeld mit Vorschlägen aus dem Bestand, wie beim Standort) | 15.12.2026 | Verschriebene Namen würden eigene Typen („Spiele“ neben „Spiel“), und die Leihfrist hängt am Namen (§2.1). Die Titelmaske bietet eine feste Liste, geschrieben wie die Tabelle aus der bisherigen Bibliothekssoftware „Medienart“ (`MEDIENTYP_BASIS` in `BuchEingabefelder.svelte`); ein fehlender Typ kommt auf Zuruf hinzu. Ein Typ aus der Übernahme, den die Liste nicht kennt, bleibt am Titel und steht in dessen Liste |
| **Abgleich mit Antolin** (Hinweis bei Ausleihe und Rückgabe, wenn es zum Buch ein Quiz gibt, wie in der bisherigen Bibliothekssoftware) | 15.12.2026, entfernt mit `050885583` und Migration 034 | Die Schnittstelle, die der Abgleich las, liefert seit dem Umzug zu Westermann kein JSON mehr (`migrations/034_drop_antolin.sql`) |
| **Selbstausleihe** (ein eigener Platz, an dem Schüler ohne Theke ausleihen und zurückgeben; in der bisherigen Bibliothekssoftware ein Zusatzmodul) | 15.12.2026 | Ausgeliehen und zurückgegeben wird an der Theke |
| **Medienpakete** (ein Buch mit CD oder DVD als ein Stück ausleihen) | 15.12.2026 | Zubehör führt das Programm nur an Geräten (`geraete.zubehoer`) |
| **Zeitschriftenumlauf** (ein Heft geht der Reihe nach durch das Kollegium) | 15.12.2026 | „Zeitschrift“ gibt es als Medientyp, einen Umlauf nicht |
| **Farbige Signaturetiketten** (eine Farbe je Fach, wie in der bisherigen Bibliothekssoftware die Buchrückenfarbe einer Systematikgruppe) | 16.12.2026, entfernt mit Migration 209 | Nicht gebraucht; die Signatur steht schwarz auf dem Etikett |
| **Ausgleich für den Drucker beim Etikettendruck** (Versatz in Millimetern je Drucker und freie Randreihen wie in der bisherigen Bibliothekssoftware, oder mehr Abstand der Schrift zum Rand des Etiketts) | 16.12.2026 | Der Etikettendruck an der Schule sitzt ohne Ausgleich. Einen Versatz stellt man zuerst am Drucker ein (Menü je Papierfach, etwa bei HP und OKI); gegen „An Seite anpassen“ im Druckdialog hilft nur „Tatsächliche Größe“. Am vollen Bogen mit langem Titel reicht die Schrift auf HERMA 4609 und 4610 bis 0,6 mm an Blattrand und Schnitt, auf HERMA 4615 oben bis 3,0 mm an den Blattrand, auf Avery Zweckform 3650 bis 0,7 mm an den Schnitt; viele Drucker lassen am Blattrand rund 4 mm frei. Fehlen auf einem Probedruck Buchstaben am Rand oder verrutscht er, kommt die Frage wieder |
| **Eigener Stand „Bestellt“ für ein Exemplar in der Buchakte** (damit eine Sperre an einem bestellten Exemplar das Einbuchen übersteht) | 20.12.2026 | Nicht komplizierter machen. Ein bestelltes Exemplar steht in der Buchakte auf „Gesperrt“, weil es noch nicht da ist; das Einbuchen gibt es frei und leert seine Notiz (`repository.BucheZulaufEin`), auch wenn es jemand von Hand gesperrt hat. Wer ein neues Buch zurückhalten will, sperrt es nach dem Einbuchen |
| **Andere Überschrift als „Deine Bestellung“ über dem geteilten Warenkorb** (`BestellEntwurf.svelte`) | 20.12.2026 | Bleibt. Dass den Warenkorb alle teilen, die bestellen dürfen, sagt die Hilfe, Blatt „Bestellen“ (§7, „Warenkorb“) |
| **Schadensersatz-Bescheid per E-Mail oder App, mit den Namen der Eltern oder an eine zweite Anschrift** | 09.09.2026 | Das Verfahren verlangt einen förmlichen Brief „An die Erziehungsberechtigten“. Namen braucht er nicht, die LUSD liefert eine Anschrift, und mehr Daten der Eltern zu speichern widerspräche der Datensparsamkeit. Den Brief an einen getrennt lebenden Elternteil schreibt die Schule von Hand (§14.1) |
| **Bescheid nach Ablauf der Frist von selbst übergeben und das Buch von selbst aussondern** (aus der Anforderungsliste zum Mahnverfahren) | 09.09.2026 | Forderung und Bestand änderten sich über Nacht, ohne dass es jemand sieht. „Übergeben“ klickt ein Mensch; ausgesondert ist das Buch schon seit der Meldung oder dem Bescheid (§14.1) |
| **Zweiter, frei eingestellter Satz für die Abwertung** (10 % je Jahr oder je Ausleihe, aus derselben Liste) | 17.09.2026 | Dasselbe Buch hätte zwei Beträge, einen davon im Bescheid. Es gilt die Staffel der Arbeitshilfe; einstellbar ist, von welchem Preis sie rechnet (§14) |

An anderer Stelle beschrieben, weil die Entscheidung dort zum Ablauf gehört: keine
seitenübergreifende Suchleiste ([HANDBUCH.md](HANDBUCH.md), „Suchen"), kein Buchwunsch und kein
Ticketsystem für Meldungen (§4.4), keine Mahnung an Lehrkräfte (Hilfe, Blatt „Lehrkräfte“ unter
„Ausleihe (Theke)“), keine Mahnung per E-Mail an Eltern ([LUSD.md](LUSD.md) §1), kein Sortiertitel aus
der bisherigen Bibliothekssoftware, keine Liste der erwarteten Bücher
beim Beginn einer Inventur (§6), keine Ausgabe von Lesern und Ausleihen für ein anderes Programm
([PFLEGEKONZEPT.md](PFLEGEKONZEPT.md) §8).
