# Benutzerhandbuch

Stand: 2026-11-20. Für Bibliothekspersonal, Sekretariat und Schulleitung — geschrieben aus
Sicht der Arbeit an der Theke, nicht aus Sicht des Codes. Die fachlichen Regeln dahinter stehen
im [Fachkonzept](FACHKONZEPT.md); dort verweisen die §-Angaben hin.

**Zwei Grundsätze, die überall gelten:**

- Es gibt **keine Passwörter** zu verwalten. Angemeldet wird mit dem Schul-Postfach
  (E-Mail + Mail-Passwort) oder, wo das Konto so eingestellt ist, mit dem Benutzernamen und
  Passwort des Schulnetzes (LDAP). Ist die Domain der Schule eingerichtet, genügt der Name vor
  dem @; den Rest ergänzt das Programm. Wer kein Konto hat, kann sich mit dem Postfach selbst
  anmelden und wird von der Bibliothek freigeschaltet (→ Benutzer & Rechte).
- **Jede Rolle sieht nur ihren Teil.** Lehrkräfte sehen nur _Mein Portal_, Helfer nur die
  Theke ohne Leserakten, Mitarbeitende den Thekenbetrieb, Admins alles.

---

## Öffentliche Seiten — ohne Anmeldung

| Adresse                    | Für wen                                                     | Zeigt                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| -------------------------- | ----------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `https://<schule>/katalog` | Schüler, Eltern, Kollegium — vom Handy, aus dem Klassenraum | Suche nach Titel, Autor, ISBN oder Schlagwort; Cover; „N von M verfügbar". Höchstens 50 Treffer — gibt es mehr, steht die Gesamtzahl darüber. Keine Ausleihdaten, keine Namen.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| `https://<schule>/monitor` | der Bildschirm vor der Bibliothek                           | Endlos-Slideshow: Buch des Monats (die meisten Ausleihen in 30 Tagen), Neu eingetroffen, Beliebt diese Woche (7 Tage). Gezählt werden Ausleihen — Klassensätze an Lehrkräfte zählen nicht. Keine Schulbücher (Lernmittel), nur Titel mit einem Exemplar im Haus — dieselbe Regel wie im Katalog. Buch des Monats und Neu eingetroffen nur mit Cover. Aktualisiert sich alle 5 Minuten von selbst; ist der Server beim Einschalten noch nicht da, versucht die Seite es alle 30 s erneut. Folien ohne Inhalt (Ferien) werden übersprungen. Um 03:00 Uhr lädt sich die Seite selbst neu und holt so neue Versionen — der Bildschirm braucht keine Tastatur. |

Beide Seiten haben keinen Menüpunkt. Die fertigen Adressen stehen unter
_Einstellungen → Erreichbarkeit & Alarme_ zum Kopieren. (§16)

---

## Suchen

Jede Seite hat **eine** Suchleiste oben links, Filter und Knöpfe stehen in der Zeile darunter.
Sie sucht, worum es auf der Seite geht: der Medienkatalog Bücher,
Leserdatei und Mahnwesen Menschen, die Inventur scannt. Eine seitenübergreifende
Suchleiste, die von jeder Verwaltungsseite aus zu Buch- oder Leserakte springt, gibt es
nicht. Gebucht wird nur an der Theke.

## Ausleihe (Theke)

**Vor dem ersten Scan: Der Scanner muss auf deutsche Tastatur eingestellt sein.** Ein
Datalogic-Scanner wird dafür auf „Country Mode = Germany" umgestellt; die Anleitungen des
Herstellers stehen im Netz, die Schritte unter _Wenn etwas nicht geht_. Auf amerikanischer
Tastatur tippt er den Bindestrich als ß: Das Programm liest die Nummer trotzdem richtig, jedes
andere Programm am Rechner (Editor, Tabelle) bekäme aber ß statt Bindestrich.

Der Startbildschirm nach der Anmeldung. **Ein Feld für alles:**

1. **Schülerausweis scannen** → die Theke öffnet sich: Foto, Klasse, Konto-Status mit dem
   offenen Betrag, entliehene Bücher, Vormerkungen; Gebühren stehen im eigenen Reiter.
2. **Buch scannen** → ausgeliehen. Frist wird automatisch berechnet (Lernmittel bis zum
   Donnerstag vor den Sommerferien, in der Oberstufe bis zum 31.07.; andere Medien nach Tagen
   oder, bei eingeschaltetem Ferien-Leseclub, bis
   zu dessen festem Rückgabedatum). Fällt eine Frist nach Tagen auf ein Wochenende, einen
   Feiertag oder in die Ferien, gilt der nächste Schultag. (§2)
3. **Dasselbe Buch erneut scannen** → zurückgegeben. Ein Buch ohne geöffnete Theke scannen →
   wird sofort zurückgebucht, auch wenn es auf jemand anderen verbucht war
   („Fremdrückgabe", mit Hinweis).
4. **Namen tippen** statt scannen: Vorschläge erscheinen beim Tippen, Klick öffnet die Theke.

**An jeder Buchzeile:** Verlängern · Zurückgeben · Verlust oder Schaden melden (Grund, Ersatzbetrag —
die Forderung steht danach in der Akte unter _Gebühren & Schäden_, der Bescheid ist ein eigener
Schritt).

**Der Scan landet immer im Scanfeld**, auch nach einem Klick auf einen Reiter oder einen Knopf
der Akte. Nur ein offenes Fenster (etwa „Gebühr wirklich stornieren?") und ein Feld, in dem gerade getippt
wird, behalten die Tastatur.

**Escape** schließt die Akte und leert das Scanfeld. Steht der Fokus in einem anderen Feld, ist
eine Liste aufgeklappt oder ein Fenster offen, schließt Escape nur dieses. Hält die Akte
ungespeicherte Stammdaten, fragt die Theke vorher (_Verwerfen und weiter_).

**Ein Scan beantwortet keine Rückfrage:** Steht „Ausleihe blockiert",
„Achtung! Vorgemerkt!" oder „Zubehör prüfen" offen, bleibt das Fenster bei einem Scan stehen.
Der Scan wird nicht gebucht und meldet sich rot mit Fehlerton. Erst das Fenster mit Maus oder
Tastatur beantworten, dann erneut scannen.

**Offene Stammdaten halten die Theke an:** Ist in der Akte _Stammdaten bearbeiten_ offen und
etwas eingegeben, aber nicht gespeichert, bucht die Theke keinen Scan, auch keinen Ausweis. Sie
meldet sich rot mit Fehlerton: „Nicht gebucht: Erst die Eingaben in der Maske speichern oder
verwerfen, dann erneut scannen." Ein Scan in ein Feld der Maske, etwa eine neue Ausweisnummer,
landet in diesem Feld. Bucht ein anderer Platz für denselben Leser, bleibt die Maske stehen; die
Akte zeigt es nach dem Schließen. Die Schnellrückgabe fragt vorher (_Verwerfen und weiter_).

**Schneller scannen, als das Programm antwortet:** Die Theke bucht die Scans
der Reihe nach, auch wenn der nächste kommt, bevor der vorige beantwortet ist — erst der
Ausweis, dann die Bücher an diesen Leser. Dieselbe Nummer noch einmal, bevor sie gebucht ist,
zählt nicht. Geht ein Scan nicht glatt durch (er scheitert, eine Rückfrage geht auf oder ein
Hinweis erscheint über dem Konto), bucht die Theke nicht, was danach schon gescannt war: Die
Nummern stehen rot unter dem Scanfeld („Gescannt und NICHT gebucht, bitte erneut scannen: …"),
mit Fehlerton, bis zum nächsten Scan. Wird das Fenster neu geladen oder geschlossen, solange
noch ein Scan auf die Antwort wartet, fragt der Browser vorher.

**Am Ton ist zu hören, was gebucht wurde:** Eine Ausleihe klingt mit zwei
Tönen abwärts; eine Rückgabe und ein gescannter Ausweis klingen mit denselben zwei Tönen
aufwärts. Klingt es beim Zurücknehmen abwärts, ist das Buch ausgeliehen worden: Erneut scannen
nimmt es zurück. Ein Scan, der nichts gebucht hat (unbekannte Nummer, abgelehnte Buchung),
meldet sich rot mit Fehlerton. Nach einem unbekannten Ausweis ist das Konto
davor noch geöffnet: Ein Buch, das jetzt gescannt wird, geht an dieses Konto.

**Ein Stapel vom Rückgabetisch** geht über die **Schnellrückgabe**: den Knopf
rechts neben dem Scanfeld anklicken, dann die Bücher scannen. Jedes verliehene Buch wird
zurückgebucht, und die Meldung nennt, bei wem es war. Ein Konto erscheint nicht, ausgeliehen
wird nichts; ein Buch, das nicht verliehen war, meldet sich rot mit Fehlerton. Ohne sie öffnet
die erste Rückgabe das Konto ihres Lesers, und ein Buch aus dem Regal ginge an ihn. Die
Schnellrückgabe endet mit einem zweiten Klick, mit Escape, mit einem gescannten Ausweis und
nach der Frist, nach der sich die Theke von selbst leert.

**Die Theke warnt von selbst:**

- Beim **Ausgeben von Schulbüchern** blitzt die Theke orange, und über dem Konto steht eine
  Zeile, wenn etwas nicht zur Klasse passt. Die Ausleihe ist trotzdem gebucht; wer das Buch
  zurücknehmen will, scannt es noch einmal, dann verschwindet auch seine Zeile. Die Zeilen
  bleiben stehen, bis das nächste Kind geladen oder das Konto geschlossen wird, so dass man sie
  auch beim schnellen Stapel noch lesen kann. Drei Fälle (§18.6, §13):
  - Das Kind hat das Buch schon: _‹Vorname› hat „Mathematik 8" jetzt zweimal_.
  - Kein anderes Kind der Klasse hat das Buch, obwohl schon mehr als die Hälfte ihre Bücher
    hat, zum Beispiel _„Mathematik 7" hat sonst niemand in der 08G1. 19 von 28 Kindern haben
    ihre Schulbücher schon._ Gezählt werden nur Bücher für dasselbe Schuljahr; beim
    Büchertausch zählen die alten Bücher der Klasse also nicht mit. Vor der Hälfte kommt dieser
    Hinweis nicht, in der Oberstufe nie. Bei einem Wahlfach wie Latein kann er beim ersten Kind
    einmal kommen, obwohl alles stimmt.
  - Ein Schulbuch in einer anderen Auflage, als Kinder der Klasse sie haben (nur bei Auflagen,
    die in der Titel-Verwaltung zusammengefasst sind), zum Beispiel _„Mathe 7" ist 4. Aufl. ·
    2023, eine andere Auflage als in der 07B: 12 Kinder haben 3. Aufl. · 2019_. Andere Auflagen
    haben andere Seitenzahlen.
- Kommt ein **vorgemerktes** Buch zurück, erscheint ein roter Hinweis: nicht ins Regal, die
  nächste Leserin wartet. Das Buch liegt drei Tage für sie bereit; fällt das Ende auf ein
  Wochenende oder in die Ferien, bis zum nächsten Schultag. (§4)
- Ein **gesperrter** Ausweis wird angehalten — mit dem hinterlegten Grund. Dann geht nur die
  Rückgabe. Wer das Recht „Leser bearbeiten“ hat, hebt die Sperre im Dialog auf („Sperre aufheben"),
  und das Buch geht raus. Das gilt für die Sperre von Hand und für die, die das Programm
  Ehemaligen setzt. (§2.2)
- Eine **offene Forderung** oder zu viele überfällige Bücher halten Schülerbücherei und Geräte
  an. Wer das Recht „Leser bearbeiten“ hat, übergeht das einmalig („Einmalig ignorieren").
- Ein **Schulbuch** geht trotzdem raus — die Lernmittelfreiheit lässt keine automatische Sperre
  zu, und darum fragt die Theke dabei auch nicht nach. Nur eine Sperre von Hand hält auch das
  Schulbuch an. Dasselbe gilt fürs Verlängern: an der Buchzeile, für die ganze Klasse
  (_LMF-Aktionen_) und mit den Terminen des Büchertauschs. (§2.2)
- **Kollegen** werden nie angehalten.
- **Überfällige** Bücher sind an der Ausleihzeile gekennzeichnet.

**Außerdem:** Geräte (iPads, Taschenrechner, Beamer) laufen über dieselbe Theke, mit
Zubehör-Checkliste beim Scan (§5) · Kamera als Ersatz für den Handscanner (Knopf neben dem
Feld) · Passbild per Webcam · Ausweis drucken, Kontoauszug, DSGVO-Auskunft als PDF (§18).

Nach 5 Minuten ohne Eingabe schließt sich die Akte, nach 15 Minuten der Sperrbildschirm —
beides einstellbar (_Datenschutz & Sitzung_). Außerdem fragt der Sperrbildschirm 10 Stunden nach
der letzten Passworteingabe wieder nach dem Passwort, auch mitten in der Arbeit („Gesperrt nach
10 Stunden"); nicht einstellbar. Weiter geht es mit dem eigenen Passwort, auch
nach dem Neuladen der Seite und auch dann, wenn der Mailserver der Schule gerade nicht
erreichbar ist. Was getippt und noch nicht gespeichert war, steht nach dem Aufschließen noch
da, an derselben Stelle. _Abmelden und als andere Person anmelden_ fragt vorher, wenn dabei
etwas verloren ginge, ebenso _Abmelden_ in der Seitenleiste (_Verwerfen und abmelden_). Ein Scan am Sperrbildschirm oder an der Anmeldung zählt nicht als falsches
Passwort: Der Bildschirm meldet „Scan erkannt", erst das eingetippte Passwort schließt auf.

---

## Medienkatalog

- **Suche & Filter**: ein Feld für Titel, Autor, Fach, Klasse, Signatur und Schlagwort;
  Kartenansicht mit Cover und Signatur. Ein Barcode, gescannt oder getippt, zeigt den
  Titel des Exemplars, auch über das alte Altsoftware-Etikett und ein Etikett mit langer LMF-Nummer; über den
  Karten steht dann, zu welchem Titel das Exemplar gehört. Ein Verweis findet sein Schlagwort: „Tierfantasy"
  findet die Bücher mit „Fantasy", wenn es unter _Einstellungen → Schlagworte_ so
  eingetragen ist. Dasselbe gilt für die Suche der Titel-Verwaltung, den öffentlichen
  Katalog und _Mein Portal_. Die Liste steht nach dem Titel, hier wie in der
  Titel-Verwaltung: Umlaute bei ihrem Grundbuchstaben („Ökologie" bei O), Zahlen nach ihrer
  Größe („Mathe 5" vor „Mathe 10"). Ein Artikel am Anfang zählt mit: „Die Räuber" steht
  unter D.
- **Buchakte** (Klick auf eine Karte): Exemplare mit Status, aktuelle Ausleiher, Vormerkungen
  (Warteliste mit Schüler-Suche), Historie. Wo bei einem Schüler die Klasse steht, steht beim
  Kollegium die Art, etwa „Lehrkraft" oder „Fachbereich". Das Drucksymbol an einem Exemplar
  (bei Nummern mit `B-`) legt sein Etikett ins Druck-Center; gedruckt wird dort auf dem
  gewählten Bogen, bei einem angebrochenen ab dem Startfeld. An jedem Exemplar steht, **was es
  heute noch wert ist**, samt Herleitung („3. Verleihjahr → 60 % von 24,90 €"). Ist ein Buch
  beschädigt, tragen Sie im Zustands-Dialog einen Prozentwert ein (z. B. 20 % für einen
  Wasserschaden): Er mindert jeden künftigen Ersatzbetrag, zieht das Buch aber nicht aus
  dem Verkehr. Erfasst wird das nach der Rückgabe hier, nicht an der Theke. (§14)
  Darunter steht, **wem das Exemplar gehört** — Land oder Schulträger — und woher die Angabe
  kommt: laut Altsoftware, von Hand gesetzt, aus der Bestellung oder als Vorgabe aus dem Titel
  (Lernmittel → Land). Danach richten sich der Vermerk auf dem Etikett, die Bestandsbücher
  und beim Schadensersatz, an wen gezahlt wird und nach welcher Regel der Betrag
  vorgeschlagen wird. Ändern: Exemplare ankreuzen (in der Leiste unten auch _Alle
  auswählen_), dann _Eigentum ändern_ — Land, Schulträger oder _Vorgabe_ (nimmt die Angabe am
  Exemplar wieder weg), mit Grund; jede Änderung steht im Protokoll. Einen Altsoftware-Vermerk,
  den das Programm nicht zuordnet (etwa „Förderverein"), zeigt die Zeile mit an.
  Steht ein Exemplar nicht an seinem Platz nach der Signatur, nennt die Karte seinen
  **Standort** (etwa „Bibliothek, Regal 3B"). Ändern: Exemplare ankreuzen, dann _Standort
  ändern_ — das Feld schlägt die Standorte vor, die im Bestand schon vorkommen; _Standort
  entfernen_ nimmt die Angabe weg. Im Kopf der Akte und in der Titel-Verwaltung stehen die
  Standorte der Exemplare mit ihrer Zahl, etwa „Bibliothek, Regal 3B (2)". Ein neues Exemplar
  erbt den Standort, wenn alle Exemplare des Titels im Bestand denselben tragen — beim Erhöhen
  des Bestands, beim Listenimport und bei einer Bestellung. Tragen sie verschiedene oder trägt
  eines keinen, kommt es ohne Standort an. An der Ausleihe ändert der Standort nichts: Ein
  Titel ist Bibliothek oder Lernmittel, mit allen Exemplaren; auch die Exemplare eines
  Schulbuchs, die in der Bücherei stehen, werden wie Lernmittel verliehen.
- **Titel-Verwaltung**: neuen Titel anlegen (die ISBN-Eingabe holt die Angaben zum Buch — vor
  dem Speichern prüfen; die Signatur trägt man selbst ein, das Feld bietet die Signaturen des
  Bestands an), bearbeiten, Cover tauschen,
  Exemplare aussondern (Alter Bestand, Beschädigt, Verlust, Falsch angelegt). Die Maske beginnt mit der ISBN
  und den Angaben zum Buch. Pflicht ist der Titel; die ISBN darf fehlen, etwa bei einer
  Zeitschrift, einem Spiel oder einem alten Buch. Heißt beim Anlegen ohne
  ISBN schon ein Titel mit demselben Autor gleich, fragt die Maske _Ist es dasselbe Medium?_:
  _Titel öffnen_ führt zum vorhandenen Titel, dort kommt das Exemplar dazu; _Anderes Medium_
  legt den Titel an (ein anderes Heft, ein anderer Band). Darunter steht die Gruppe _An der Schule_: die Wahl _Bibliothek |
  Lernmittel_, die Signatur, Fach, Schulzweig, der Jahrgang („von" und „bis"), das
  Mehrjahresband und die anderen Auflagen. Bestand und Zähldatum stehen unter _Exemplare_,
  über der Liste; der Standort steht am Exemplar und wird in der Buchakte geändert. Wird der Bestand nach oben
  korrigiert, legt das System die fehlenden Exemplare mit regulärer B-Nummer an; sie
  stehen danach im Druck-Center unter _Fehlende Etiketten_. Wird er verringert, fragt die Maske mit beiden Zahlen nach; ausgesondert
  werden zuerst nicht ausgeliehene Exemplare, bestellte nie. Das Feld zählt die Exemplare im
  Bestand ohne die bestellten und wird nur gespeichert, wenn es geändert wurde; leer
  gelassen, bleibt der Bestand. Hat inzwischen ein anderer Platz Exemplare angelegt oder
  ausgesondert, lehnt das Speichern ab, und das Feld zeigt den neuen Stand.
  **Schlagworte aus der DNB:** Holt die ISBN Titel und Autor,
  stehen unter _Schlagworte_ die Wörter, die die DNB zu dieser ISBN nennt, zum Anklicken — wie
  beim Bestellen als _Vorschläge aus der DNB_ und _Neue Schlagworte aus der DNB_. Bei einem
  Titel, den es schon gibt, holt sie der Knopf _Vorschläge aus der DNB holen_ unter dem Feld.
  Angeboten wird nur, was der Titel noch nicht trägt; eingetragen wird nur, was jemand anklickt,
  und erst mit dem Speichern. Kennt die DNB die ISBN nicht oder ist sie nicht erreichbar, steht
  das in einem Satz darunter. (§13)
  **Schließen:** Das Kreuz oben links schließt die Maske. Ist etwas eingegeben und nicht
  gespeichert, fragt sie vorher: _Bleiben_ lässt die Eingaben stehen, _Verwerfen_ schließt ohne
  sie. Ebenso fragt sie, wenn man bei offener Maske einen anderen Menüpunkt oder Reiter wählt
  (_Verwerfen und weiter_); beim Schließen oder Neuladen des Fensters fragt der Browser.
- **Löschen:** _Titel löschen_ in der Buchakte und in der Maske, in der Titelliste _Löschen_
  für mehrere angekreuzte Titel, fragt nach dem Grund; vorgewählt ist _Alter Bestand_, dazu
  _Beschädigt_, _Verlust_ und _Falsch angelegt_. Die Exemplare im Haus kommen mit diesem Grund
  ins Abgangsbuch. Ist ein Exemplar verliehen, nennt der Dialog, wer es hat: Es bleibt beim Leser,
  und der Titel bleibt, bis es zurück ist. Erst wer _Auch diese … Exemplare löschen_ ankreuzt,
  löscht auch die verliehenen; der Knopf nennt dann die Zahl aller Exemplare. Ein einzelnes
  Exemplar löschen Sie in der Buchakte am Exemplar, ebenfalls mit Grund. Ist ein verliehenes
  Buch verloren, melden Sie das in der Leserakte unter _Verlust oder Schaden melden_. (§13)
- **Auflagen** (bei Lernmitteln): Eine neue Auflage eines Schulbuchs ist
  ein eigener Titel mit eigener ISBN, denn die Seitenzahlen sind andere. In der Maske steht
  in der Gruppe _An der Schule_ die Angabe _Andere Auflagen_: _Andere Auflage zuordnen_ sucht unter den
  Lernmitteln — auch unter Titeln, von denen kein Exemplar mehr da ist — und fasst die
  gewählte mit dieser zusammen; gehört sie schon zu weiteren Auflagen, kommen die mit, und
  der Dialog sagt das vorher. Das Symbol am Ende einer Zeile löst eine Auflage wieder. Jede
  Auflage behält ihre ISBN, ihre Exemplare und deren Etiketten. In _Suche & Filter_ ist ein
  so zusammengefasstes Buch eine Karte: oben die Auflage, die die Suche getroffen hat — nach
  einer gescannten ISBN genau diese, sonst die neueste —, als Bestand die Summe aller
  Auflagen und darunter „Bestand aus 2 Auflagen: 4. Aufl. · 2023 (16), 3. Aufl. · 2019
  (42)". Die Titel-Verwaltung listet jede Auflage einzeln. (§13)
- **Dasselbe Buch zweimal:** Steht ein Buch zweimal im Katalog, etwa einmal aus einer Liste ohne
  ISBN und einmal aus dem Bestands-Import mit ISBN, macht _Mit anderem Titel zusammenführen_ in
  der Maske einen Titel daraus: anderen Titel suchen, antippen, _Zusammenführen_. Der Titel mit
  ISBN bleibt; hat der andere keine, bleibt der offene. Er bekommt alle Exemplare und die
  Angaben, die ihm fehlen; ist einer der beiden ein Lernmittel, ist er es danach auch. Eine
  Zeile sagt vorher, wie er danach aussieht, mit der Zahl der Exemplare: Verdoppelt sie sich,
  standen dieselben Bücher an beiden Titeln. Der andere Titel ist danach gelöscht. Tragen beide
  eine ISBN, sind es zwei Ausgaben, und dafür gibt es _Andere Auflage zuordnen_. Den Knopf hat,
  wer Titel löschen darf.
  (§13)
- **Mehrjahresband**: Bei einem Lernmittel heißt die Spanne „Im Unterricht von Jahrgang …
  bis". Bleibt das Buch über diese Spanne beim Kind, statt am Rückgabetermin der Klasse
  zurückzukommen, setzt man darunter den Haken bei „Mehrjahresband"; der Hinweis darunter rechnet
  mit: „Bleibt beim Kind bis zum Ende von Jahrgang 9." Die Frist ist dann der Stichtag des
  Schuljahres, in dem das Kind diesen Jahrgang beendet — ein Kind der 7 gibt ein Buch „7 bis
  9" nach drei Schuljahren zurück. Der Haken geht nur mit einer Spanne über mehr als
  einen Jahrgang. (§2)
- **Jahrgang**: Der Jahrgang eines Titels steht in zwei Feldern, „von" und „bis". Die meisten
  Schulbücher gelten
  für ein Jahr: Wer in „von" eine 7 tippt, hat dieselbe Zahl in „bis". „bis" geht mit, solange
  es leer ist oder dieselbe Zahl zeigt wie „von"; ein eigener Wert bleibt stehen (7, Tab, 10
  ergibt „7 bis 10"). Die Titel-Verwaltung nennt den Jahrgang in der Spalte „Jahrgang" („7",
  „7–10"), die Buchakte im Kopf, die Karten der Klassenzuweisung als Marke („Jg. 7"). Die
  ISBN-Abfrage schlägt den Jahrgang nur vor, wenn der Titel ihn als Schulstufe nennt: einen
  einzelnen („Klasse 7", „7. Schuljahr") oder eine Spanne („Klassen 7–10", „5./6. Schuljahr");
  aus „Band 2" oder einer bloßen Zahl („Green Line 5") macht sie keinen. Eine Liste mit der
  Spalte „Klasse" trägt den Jahrgang als „von … bis" ein. (§2)
- **Jahrgang ohne Eintrag**: Bleiben „von" und „bis" leer, ist der Jahrgang des Titels
  unbekannt. Ein solcher Titel
  liegt in keiner Inventur nach Klasse und steht im Portal unter keinem Jahrgang; ohne
  Filter erscheint er. „von" und „bis" gehören zusammen: Nur eines von beiden
  lässt sich nicht speichern. (§2)
- **Titel ohne Exemplar** stehen in keinem Katalog und in keiner Trefferliste — weder im
  Portal noch an der Theke (ein bestelltes Exemplar zählt schon). Sie sind
  aber nicht weg: In der Titel-Verwaltung schaltet der Umschalter _Mit Exemplaren | Ohne
  Exemplare_ auf die Aufräumsicht. Dort bekommt so ein Titel Exemplare, oder er wird
  gelöscht. Auf der Bestellliste steht er ohnehin, sein Bestand liegt unter jeder Schwelle.
- **Geräte**: anlegen mit Modell, Seriennummer, Barcode `G-…` und Zubehör-Checkliste. Beim
  Bearbeiten bleibt der Barcode fest, er klebt am Gerät; Modell, Seriennummer, Zubehör und
  Zustandsnotiz lassen sich ändern, eine fehlende Seriennummer auch nachtragen.

## Signaturen

Sachgruppen (Kürzel + Bezeichnung, z. B. _Jug_ – Jugendliteratur) pflegen und Regale per
Präfixsuche durchsehen („Jug" findet „Jug Her", „Jug Pre" …). Trägt ein Buch eine zweiteilige
Aufschrift wie „LMF Deu 7 / Bie" — so kommen die Signaturen aus Altsoftware —, fasst die Liste
nach dem Teil vor „ / " zusammen; am Titel und im Regal steht die ganze Aufschrift. Dasselbe
gilt für die Vorschläge im Feld _Signatur_ und für die Auswahl der Inventur. Wer dort auf einen
Vorschlag zeigt, sieht daneben bis zu zwei Cover von Titeln unter dieser Signatur. (§13)

## Druck-Center

Vier Reiter: **Buch-Etiketten** (Format, Startposition auf dem Bogen, Titel aus dem Katalog
oder aus einer Klasse; als Format auch das große Lernmittel-Etikett mit der Ausleihtabelle, vier
je A4-Blatt zum Ausschneiden, nicht für Bücher der Schülerbücherei) · **Fehlende Etiketten** (alle Exemplare, die noch keins haben — die
Zahl steht als Badge in der Navigation) · **Ausweis-Design** (Designer für Vorder- und
Rückseite; bis zur gestrichelten Linie druckt der Kartendrucker sicher, Text, Bilder und
Strichcode gehören innerhalb, Farbflächen dürfen bis an den Rand. Beim Ziehen rastet ein Element
an der Linie ein, weiter gezogen läuft es darüber hinaus; steht etwas zu nah am Rand, wird die
Linie rot, und der Satz unter der Karte sagt warum) · **Ausweise je Klasse** (Klasse wählen;
die Zeile darunter nennt, wie viele Schüler es sind und wie vielen die Ausweisnummer fehlt. Wer
keine hat, wird nicht gedruckt. Gedruckt wird direkt im Reiter, als Karte oder auf dem
Etikettenbogen ab einem wählbaren Feld, je nachdem, was unter _Ausweis-Design_ eingestellt ist;
einzelne Schüler druckt die Leserdatei). Der Druck läuft
über den Browser-Druckdialog. Der Kartendrucker erscheint dort unter Windows als XPS-Drucker
(Treiber „XPS Card Printer" von Datacard); „Microsoft XPS Document Writer" schreibt nur eine Datei. Die Vorschau der Buch-Etiketten ist das Druck-PDF selbst und zeigt
den ersten Bogen, genau wie er gedruckt wird; darunter steht, wie viele es werden („Bogen 1 von 3
· 68 Etiketten"). Mit Strichcode wie mit QR-Code trägt jedes Etikett Schulname, Titel, Jahr und
Signatur, Nummer und Eigentumsvermerk; auf dem kleinen Bogen „Standard 52“ entfallen Jahr und
Vermerk. (§9)

## Klassensätze

Welche Klasse hat welche Lektüre? Klasse suchen, _Klassensatz anlegen_ öffnet den Dialog:
Bücher auswählen, Zielklasse wählen, speichern. Zur Wahl stehen die Klassen der Schüler und
die Klassen, die schon eine Buchliste haben; eintippen lässt sich eine Klasse nicht — neue
Klassen kommen mit dem LUSD-Abgleich. Der Papierkorb an einer Klasse löscht nur ihre Buchliste. Reservierungen aus dem Kollegium stehen im Bestellwesen
(→ _Klassensatz-Reservierungen_). (§4)

Die Auswahl unter dem Suchfeld zeigt einen Zweig (G, R, H, F) oder _Nur Oberstufe_ (ET, 12T,
13T); einen einzelnen Jahrgang zeigt das Suchfeld, etwa mit „12T".

Die Liste ergänzt sich von selbst: Hat mehr als die Hälfte einer Klasse
(mindestens fünf Kinder) denselben Titel ausgeliehen, erscheint er bei der Klasse mit dem
Abzeichen _aus Ausleihen · n Leser_ — Schulbuch wie Lektüre, live aus den Ausleihen
gerechnet, nirgends gespeichert. Die von Hand gepflegte Liste bleibt unverändert; beim
_Bücher verwalten_ sind nur die handgepflegten Titel vorgewählt, ein abgeleiteter lässt sich
per Haken übernehmen. Gibt die Klasse die Bücher zurück, verschwindet das Abzeichen wieder.
Das Kollegium sieht dieselben Einträge in _Mein Portal → Klassensätze_.

Auflagen desselben Buchs, die in der Titel-Verwaltung zusammengefasst sind, zählen zusammen:
Haben 4 Kinder die 4. und 2 die 3. Auflage, ist das ein Buch mit 6 Lesern.
Die Kachel zeigt die Auflage, die die meisten Kinder haben. Haben Kinder der Klasse eine andere
Auflage als die der Kachel, steht darunter in Orange _Auflagen in der Klasse_ mit jeder Auflage
und der Zahl der Kinder — die der Kachel mit „diese Auflage". Andere Auflagen haben andere
Seitenzahlen; die Theke warnt beim Ausleihen ebenfalls. (§13)

**Die Klasse kommt von den Kindern, nicht vom Namen:** Die abgeleiteten Einträge fragen bei jedem Aufruf, welche
Klasse in der Schülerliste steht und was deren Kinder gerade ausgeliehen haben. Beim
Büchertausch im Juni hat die 7R2 also schon die Bücher der 8 — sie stehen bis zu den Ferien
unter _07R2_, weil die LUSD die Kinder erst danach hochschiebt. Ist die Versetzung gelaufen,
steht dieselbe Liste unter _08R2_, ohne dass jemand etwas umträgt; die nachrückende Klasse
erscheint im selben Moment mit ihren eigenen Büchern unter _07R2_. Für den Nachzügler, der
mitten im Jahr dazukommt, zeigt die Übersicht damit immer das, was seine Klasse tatsächlich
hat. **Handgepflegte Einträge wandern nicht mit** — die hängen am Klassennamen („die 7R2
liest Mathe 7" gilt für jede künftige 7R2) und bleiben stehen, bis jemand sie ändert. In den
Wochen zwischen Tausch und Versetzung stehen deshalb beide untereinander: der alte
Handeintrag und der neue mit dem Abzeichen _aus Ausleihen_.

## Schuljahreswechsel (LMF-Plan)

Menü _System → Schuljahreswechsel_ (der Plan wird ein- bis zweimal im Jahr gebraucht und
steht deshalb nicht dauerhaft im Bibliotheks-Menü). Abgänger bleiben
unter _Verwaltung_, der LUSD-Abgleich mit Versetzung unter _Einstellungen →
LUSD & Versetzung_.

Die frühere Excel-Liste der Schule als zwei Pläne, zwei verschiedene Dinge zu verschiedenen
Zeiten:

- **Büchertausch vor den Sommerferien:** Alle Klassen geben die alten Schulbücher ab und
  bekommen direkt die neuen. Abschlussklassen und Klassen, die zum neuen Schuljahr neu
  gebildet werden (die 6er, die auf die Zweige H, R, G verteilt werden), geben **nur
  zurück** — der Vorschlag belegt bei ihnen die Besonderheiten mit „nur Rückgabe" vor;
  der Text gehört dann der Bibliothek und lässt sich ändern oder löschen.
- **Bücherausgabe nach den Sommerferien:** Nur die neu gebildeten Klassen bekommen ihre
  Bücher — die **Eingangsjahrgänge** (_Einstellungen → Ausleihe & Fristen_, Vorgabe
  „5, 7"). Der Vorschlag für diesen Plan enthält nur sie; alle anderen Klassen bleiben
  draußen.

**Der Plan ist eine Reihenfolge von Klassen, die das Programm auf Schultage und Stunden verteilt:**
Abschlussklassen zuerst, dann jeder Schultag Stunde 1 bis 6, eine Klasse je Stunde, die
Reihenfolge läuft über die Tage weiter; Wochenenden und die hinterlegten Ferien fallen aus.
Wochentag und Datum tippt niemand mehr — im Excel standen sie zweimal falsch.

- Oben _Büchertausch vor den Sommerferien_ / _Bücherausgabe nach den Sommerferien_
  umschalten; je Art gibt es einen Plan pro Schuljahr. Rechts _Als PDF_, _Plan verwerfen_,
  _Veröffentlichen_ (nur bei einem Entwurf), _Plan speichern_. Die Leiste bleibt beim
  Scrollen oben stehen. Ist der Plan gespeichert, sagt ein Satz darunter, ob das Kollegium
  ihn schon sieht („Entwurf, noch nicht veröffentlicht", „Veröffentlicht am …"); beim
  Vorschlag steht dort keiner.
- **Entwurf und Veröffentlichen:** _Plan speichern_ legt einen
  **Entwurf** an — zentral gespeichert, auf jedem PC gleich, aber für das Kollegium
  unsichtbar: nicht im Portal, nicht im PDF des Portals, und es werden keine Fristen
  gesetzt. _Als PDF_ im Planer enthält den Entwurf — das ist das Blatt für die Abnahme
  durch die Schulleitung. _Veröffentlichen_ speichert den aktuellen Stand und gibt ihn
  frei; ab dann sieht das Kollegium den Plan, beim Büchertausch werden die Termine die
  Fristen der Klassen, und jede weitere Speicherung gilt sofort. Einen zweiten Entwurf neben dem veröffentlichten Plan gibt es nicht — der Plan
  des nächsten Schuljahres ist ein neuer Plan und beginnt wieder als Entwurf. Arbeiten zwei
  Plätze zugleich am Plan, speichert nur, wer den neuesten Stand vor sich hat: Hat ein anderer
  Platz inzwischen gespeichert, lehnt _Plan speichern_ ab, die eigenen Änderungen bleiben
  stehen, und der Hinweis darüber bietet _Neu laden und verwerfen_ an.
- **Das PDF ist immer EIN Blatt.** Ein voller Plan bricht nicht auf eine zweite Seite
  um: Bis rund vierzig Terminen sieht das Blatt aus wie das gewohnte
  Excel; darüber rückt der Satz enger zusammen und stellt ab etwa sechzig Terminen
  Rückgabe und Ausgabe nebeneinander in zwei Spalten (dort steht der Wochentag abgekürzt).
  Reicht eine Spalte für einen Abschnitt nicht, geht er mit „(Fortsetzung)" und eigenem
  Tabellenkopf daneben weiter. Es wird nie etwas weggelassen.
- **Zeitraum** (je Art verschieden): Der **Büchertausch endet am
  Donnerstag vor den Sommerferien in der 4. Stunde** — _Letzter Tag_ und _Ende am letzten
  Tag_ sind aus der Ferientabelle Hessen (KMK-Beschluss, bis 2030 hinterlegt) vorbelegt,
  die Reihenfolge läuft rückwärts davor; wo sie beginnt, zeigt die erste Zeile der Tabelle.
  Kommen Klassen dazu, beginnt der Plan früher; das Ende bleibt. Die **Bücherausgabe beginnt** —
  _Erster Tag_ (vorbelegt: erster Schultag nach den Ferien), _Beginn am ersten Tag_
  (vorbelegt 2. Stunde, wie im Plan 2026: Montag 10.08., 2. Stunde). Dazu
  _Stunden je Tag_ (Vorgabe 6). Fehlt ein Jahr in der Ferientabelle, sagt ein Satz unter _Zeitraum_ das,
  und der Tag wird von Hand eingetragen. **Die Sommerferien pflegt die Schule selbst:**
  _Einstellungen → LUSD & Versetzung → Sommerferien_ zeigt die Jahre
  des Programms und nimmt weitere auf (Beginn und Ende, Quelle
  kmk.org/service/ferienregelung); ein eigener Eintrag für ein Programmjahr gilt vor dem
  Programm. Zwei Jahre vor dem letzten bekannten Jahr warnt _Einstellungen →
  Betriebsbereitschaft_ („Ferientabelle") und zeigt auf diese Einstellung. Darunter die
  **freien Tage**: Wochenenden und
  die gesetzlichen Feiertage Hessens (Fronleichnam!) überspringt der Plan von selbst;
  bewegliche Ferientage, pädagogische Tage und Brückentage trägt man mit Datum und Grund
  ein — Chip _Tag freihalten_ in der Spalte _Freie Tage_ neben den drei Feldern, dann
  ein kleines Fenster mit Datum und Grund. Die Zeile _Übersprungen: …_ nennt jeden Werktag im
  Plan-Zeitraum, der ausfällt, mit Grund — so ist ein fehlender Donnerstag in der
  Tabelle erklärt.
- **Reihenfolge**: die bekannte Tabelle, nur bearbeitbar. Eine Linie steht nur zwischen zwei
  Tagen. Zeilen mit der Maus ziehen; der Griff ⠿ links erscheint, sobald die Maus auf der
  Zeile steht; verschoben wird nur so. Im Menü ⋮ der Zeile: _Mit der
  Zeile davor zusammenlegen_ legt zwei Klassen in eine Stunde („10R1/10R2"; die Klassen
  stehen dann als Chips mit ×), _In einzelne Stunden trennen_ macht daraus wieder zwei,
  _Zeile davor einfügen_ setzt eine Zeile ohne Klasse („Bücher setzen", „Nachzügler",
  „Aufräumen" — sie braucht einen Vermerk), _Klasse aus dem Plan nehmen_, _Zeile entfernen_.
  Die **Besonderheiten** stehen als Text in der Zeile: Ein Klick öffnet das Feld, Enter oder
  ein Klick daneben übernimmt, Escape stellt den Text von vorher wieder her; einer Zeile
  ohne Klasse steht das Feld rot offen, bis ein Text darin steht. Wochentag, Datum und
  Stunde rechnet der Server bei jeder Änderung neu (Vorschau), gespeichert wird erst mit
  _Plan speichern_.
- **Fester Platz** (im Menü ⋮: _Datum und Stunde festlegen_): Die Klasse mit dem
  Ausflug bekommt Datum und Stunde von Hand — vorbelegt mit ihrem bisherigen Platz —, die
  übrigen Zeilen fließen um sie herum und lassen die belegte Stunde aus. _Festen Platz
  lösen_ gibt die Zeile dem Fluss zurück. Feste Plätze gelten für diesen Plan; der
  Vorschlag fürs nächste Jahr bringt sie nicht mit.
- **Noch nicht im Plan** (direkt über der Tabelle): die Klassen, die
  keine Zeile haben und für die keine Regel gilt — die neue Klasse nach dem LUSD-Import.
  _06F4 einplanen_ setzt sie **an ihren Platz**: hinter die letzte Klasse desselben
  Jahrgangs und Zweigs (06F4 hinter 06F3), sonst hinter den Jahrgang, sonst ans Ende;
  die Tabelle springt dorthin und hebt die Zeile kurz hervor. Wer sie woanders will,
  zieht den Chip auf eine Zeile — die Klasse landet davor. _Andere Klasse eintragen_
  öffnet ein kleines Fenster für einen Namen, den es noch nicht gibt („07G1" vor dem
  August-Import). Was Regel oder gespeicherter Plan bewusst auslassen — die Oberstufe,
  die Rückgabe und Ausgabe an dieser Schule selbst organisiert —, steht eingeklappt
  hinter _11 Klassen bleiben draußen_ und lässt sich von dort genauso einplanen.
- **Klassen ohne Schüler** („ohne Schüler" an der Klasse): eine Klasse aus dem Vorjahr, die es nicht mehr gibt, oder eine vor dem
  LUSD-Import getippte. Klassen muss niemand anlegen oder löschen — ein Name im Plan
  registriert sich selbst, und eine Klasse ohne aktive Schüler verschwindet von allein
  aus jeder Liste. Nach dem LUSD-Import zeigt das Schild an der Klasse, was übrig blieb: raus damit,
  oder es kommt noch. Neue Klassen mit Schülern erscheinen unter _Noch nicht im Plan_.
- **Vorjahr als Vorlage**: Ist der letzte Plan vorbei, beginnt der nächste mit dessen
  Reihenfolge und Auslassungen; neue Klassen hängen hinten an. Ganz ohne Vorjahr gilt die
  Regel: Abschlussklassen zuerst, dann Jahrgang absteigend, Oberstufe unten, am Ende die Zeilen „Nachzügler" und „Aufräumen" wie im Plan der Schule.

Das Kollegium sieht den **veröffentlichten** Plan in _Mein Portal → LMF-Plan_, für alle
gleich und immer auf dem aktuellen Stand, und zwar nur den, der als nächster dran ist: bis
einschließlich zum letzten Tag des Büchertauschs diesen, ab dem Tag danach die Ausgabe nach den
Sommerferien. Ist der nächste Plan noch nicht veröffentlicht, steht dort „Der nächste Plan folgt“.
Die Zeilen von heute sind farbig hinterlegt, damit man sofort sieht, welche Klassen dran sind.
_Als PDF_ liefert denselben Plan als die gewohnte Liste (Wochentag, Datum, Stunde, Klassen,
Besonderheiten — so, wie sie im Planer eingetragen sind), ohne Hervorhebung.

**In die Spalte „Besonderheiten" gehört kein Schülername.** Was dort steht, liest das ganze
Kollegium im Portal und steht im PDF, das weitergegeben und ausgedruckt wird — der Plan ordnet
Klassen und Stunden, nicht einzelne Kinder. „Nachzügler" oder „Restbücher aus 9R2" ist richtig,
ein Name daneben nicht.

**Der Termin einer Klasse beim Büchertausch ist die Frist ihrer Schulbücher.** Beim
Veröffentlichen (und bei jeder Speicherung eines veröffentlichten Plans)
folgen die offenen Schulbuch-Ausleihen der Klassen (die Meldung nennt die Zahl).

**Ab dem ersten Tag des Büchertauschs gilt jedes neu ausgegebene Schulbuch dem nächsten
Schuljahr:** Die Frist ist der Stichtag des folgenden Schuljahres, für jedes Kind — auch aus
einer Klasse, die nicht im Plan steht, als Nachzügler, für ein getauschtes oder nachgereichtes
Buch und vor dem Termin der eigenen Klasse. Vor dem Büchertausch bekommt ein neues Schulbuch
den Termin seiner Klasse. Das Programm kennt den Büchertausch nur aus dem **veröffentlichten**
Plan; wird er erst während des Tauschs veröffentlicht oder rückt sein Beginn nach vorn,
bekommen die seitdem ausgegebenen Schulbücher die Frist nachträglich.

Fällt eine Klasse aus dem Plan oder wird er verworfen, gehen die Fristen an den allgemeinen
Stichtag zurück (bis Jahrgang 10 der Donnerstag vor den Sommerferien, in der Oberstufe der
31.07.); Schulbücher aus dem Tausch
bleiben beim nächsten Schuljahr, und eine von Hand gesetzte Frist bleibt stehen. Nicht
angefasst: gesperrte Schüler, mehrjährige Ausleihen und Ausgabe-Pläne. (§2.3)

## Leserdatei

Die Leserdatei führt **alle, die Bücher bekommen können** — Schüler und Kollegium in einer
Liste.

- **Wer steht hier drin?** Schüler kommen aus der LUSD. Das Kollegium entsteht entweder von
  selbst, sobald sich jemand über „Mein Portal" anmeldet, oder Sie legen es mit _Neuer
  Leser_ an. Wer wer ist, steht als **Art** in der Akte: Schüler, Lehrkraft, LiV, Praktikum,
  Sekretariat, U-plus oder Fachbereich. Die Art entscheidet keine Rechte; ausleihen darf
  jeder aktive Leser, und für jede Art außer Schüler gilt dasselbe wie für das Kollegium.
  Praktikum und Fachbereich haben keinen Zugang zu „Mein Portal". Ein Fachbereich ist ein
  Sammelkonto, das die Kollegen des Fachs benutzen. Eine Ausleihe an das Kollegium ist eine
  Dauerleihe: Sie wird nicht überfällig und nicht gemahnt. In der Akte steht statt des
  Rückgabedatums „Dauerleihe", in der Liste der Ausleiher einer Buchakte und auf Ausdrucken
  „ohne Frist".
- **Reiter**: _Aktive Leser_, _Ehemalige_ und (mit dem Recht zum Löschen)
  _Papierkorb_.
- **Suche** über den ganzen Bestand (Name, Klasse, Ausweisnummer). Zeile anklicken → Akte.
- **Akte**: drei Reiter — _Ausleihen & Vormerkungen_, _Gebühren & Schäden_ und _Stammdaten &
  Adresse_. Aus der Leserdatei öffnet sie auf _Stammdaten & Adresse_, aus Mahnliste und
  Abgängern auf _Ausleihen & Vormerkungen_, aus dem Reiter _Schadensersatz_ des Mahnwesens auf
  _Gebühren & Schäden_. Links stehen bei jedem Leser der Konto-Status und darunter _Offene
  Forderungen_: _keine_ oder der Betrag in Rot — in jedem Reiter.
  Für jeden dieselben Felder
  an derselben Stelle. Im Kollegium sind drei davon verschlossen, weil sie ihm nicht
  gehören: Klasse, Abgangsjahr und LUSD-Kennung. Geburtsdatum, Ausweisnummer,
  Anschrift und Eltern-E-Mail stehen jedem offen. Beim Kollegen bleiben Geburtsdatum,
  Anschrift und Eltern-E-Mail meist leer; eine Ausweisnummer hat jeder mit freigeschaltetem
  Zugang.
  Die Art lässt sich innerhalb des Kollegiums umstellen, etwa von LiV auf Lehrkraft; über
  die Schüler-Grenze geht sie nicht — ein Schüler kommt aus der LUSD und bleibt Schüler.
  **Bearbeiten:** Der Pfeil _Zurück_ oben links schließt die Maske. Ist etwas eingegeben und
  nicht gespeichert, fragt sie vorher: _Bleiben_ lässt die Eingaben stehen, _Verwerfen_ schließt
  ohne sie. Ebenso fragt sie, wenn man bei offener Maske einen anderen Menüpunkt wählt
  (_Verwerfen und weiter_); beim Schließen oder Neuladen des Fensters fragt der Browser.
- **Dokumente** in der Akte: Ausweis drucken, Kontoauszug, Ersatzforderung (nur bei offenem
  Schaden), DSGVO-Auskunft. Die Ersatzforderung gibt es nur beim Schüler, Kontoauszug und
  DSGVO-Auskunft für jeden Leser (im Kontoauszug eines Kollegen steht „ohne Frist“ statt eines
  Datums); beim Kollegen nennt sie auch sein Zugangskonto, seine
  Wünsche und Reservierungen im Portal, seine Klassenleitungen und die Vorgänge, die er selbst
  bearbeitet hat — mit Zeitpunkt und Handlung, ohne Angaben zu anderen Personen. Die Vorgänge
  aus dem Protokoll stehen in Worten auf dem Blatt (Ausleihe, Rückgabe, Sperre, Stornierung),
  mit Buchtitel und Nummer, Grund und Betrag; welches Konto gebucht hat, steht nicht darauf.
  Ein frei getippter Grund steht da, wie er gespeichert ist: das Blatt vor dem Aushändigen
  durchlesen. Die Auskunft
  über jemanden mit Zugang erstellt nur, wer zusätzlich _Benutzer & Rechte verwalten_ darf; sonst
  fehlt der Knopf in dieser Akte. Gibt es für das
  Kind einen Schadensersatz-Bescheid, steht im Reiter _Gebühren & Schäden_ die Liste
  **Schadensersatz-Bescheide**: Referenznummer, Positionen, Betrag, Briefdatum, Frist, Zustand
  und _Nachdruck_ (derselbe Brief mit derselben Nummer).
  Kontoauszug, Ersatzforderung, DSGVO-Auskunft und Bescheid gehen in einem neuen Tab auf,
  ebenso die Mahnbriefe und die Kontoauszüge der Abgänger. Gedruckt und gespeichert wird dort
  über die Knöpfe des Browsers; in den Ordner „Downloads" des Rechners kommt nichts von selbst.
- **Ausweis drucken**: Auf der Karte steht, was sie ist — _Schülerausweis_, _Lehrerausweis_
  (Lehrkraft und LiV) oder _Leserausweis_ (Praktikum, Sekretariat, U-plus, Fachbereich). Die
  Gültigkeit („Gültig bis 31.07. …") trägt nur der Schülerausweis; ein Ausweis im Kollegium
  läuft mit keinem Schuljahr ab. Das Jahr rechnet das Programm aus der Klasse: im
  Hauptschulzweig bis Ende Klasse 9, sonst bis Ende 10, ab Klasse 11 bis Ende 13. In der Akte
  lässt es sich für diesen einen Druck ändern. Neue Ausweisnummern beginnen
  mit `A-`; ältere Karten mit `S-` oder `L-` bleiben gültig und werden weiter gelesen. Eine
  `A-`-Nummer vergibt das Programm nur einmal: Wird eine Person gelöscht oder anonymisiert,
  bekommt niemand sonst ihre Nummer, und ihre alte Karte findet an der Theke niemanden.
  Gedruckt wird mit dem Design aus _Druck-Center → Ausweis-Design_. Lässt es sich gerade nicht
  laden, druckt das Programm nicht und meldet _Nicht gedruckt, das Ausweis-Design ist nicht
  geladen_; der nächste Klick versucht es erneut. Dasselbe gilt für _Ausweise drucken_ in der
  Leserdatei und unter _Druck-Center → Ausweise je Klasse_.
- **Gebühren & Schäden** (eigener Reiter; die Zahl daran nennt die offenen Forderungen): offen /
  bezahlt / storniert; _Bezahlt_ bucht aus, _Stornieren_ verlangt einen
  Grund. Steht eine offene Forderung noch auf keinem Brief, gibt es hier _Bescheid erstellen_
  (derselbe Dialog wie im Mahnwesen). (§14)
- **Verlust oder Schaden melden** an der Ausleihzeile beendet die Ausleihe und legt die Forderung an.
  Das Kind steht danach nicht mehr in der Mahnliste, sondern im Mahnwesen unter _Schadensersatz_.
  Der Brief an die Eltern ist der nächste, eigene Schritt.
- **Sperren** verlangt eine Begründung — sie steht danach an der Theke. **Sperre aufheben**
  nimmt jede Sperre weg, auch die, die das Programm Ehemaligen setzt. Beides steht im
  Protokoll. Einen Kollegen sperrt man nicht; der Knopf ist bei ihm grau.
- **Leser anlegen** per Formular. Der Dialog fragt zuerst nach der **Art des Lesers**
  (Auswahlliste). Klassenweise legt man Schüler besser über den LUSD-Import an
  (_Einstellungen → LUSD & Versetzung_).

  Bei Lehrkraft, LiV, Sekretariat und U-plus ist die **Schul-E-Mail Pflicht**. Sie ist keine
  Kontaktangabe, sondern der Schlüssel: Mit ihr entsteht zugleich der Zugang zu „Mein
  Portal", und die Person steht später nicht doppelt da, wenn sie sich selbst anmeldet.
  Freigeschaltet wird der Zugang nur, wenn Sie auch _Benutzer & Rechte_ dürfen; sonst
  entsteht eine Zugangsanfrage, die ein Admin freischaltet. Eine **Rolle** vergibt dieses
  Formular nie. Bei Praktikum und Fachbereich ist das Feld verschlossen: Es entsteht nur der
  Eintrag in der Leserdatei, auf den an der Theke ausgeliehen wird.
- **Stapelaktionen**: Klasse auswählen → Ausweise oder Etiketten für alle drucken.
- Reiter **Ehemalige** (wer die Schule verlassen hat) und **Papierkorb**. Die Liste
  der Ehemaligen nennt je Person die offenen und die überfälligen Bücher. Wer nichts mehr offen
  hat, bleibt bis zum Ende der Karenzzeit darin stehen; danach ist der Eintrag anonymisiert und
  verschwindet aus der Liste und aus der Suche. Im Mahnwesen steht
  ein Ehemaliger unter „Ehemalige", sobald die Frist eines Buchs abgelaufen ist; läuft sie noch
  (etwa bei einem Mehrjahresband), in der Akte an der Ausleihe das Rückgabedatum auf heute
  setzen. Löschen in
  der Akte verlangt den Namen zur Bestätigung und legt die Person in den Papierkorb. Mit einem
  Kollegen fällt dabei sein Zugang zu „Mein Portal"; hat er einen, löscht ihn nur, wer auch
  _Benutzer & Rechte_ darf, ein Admin-Konto nur ein Admin. Sonst ist der Knopf abgeschaltet,
  und der Grund steht daneben. Im Papierkorb lässt sich die Person bis zu 180 Tage lang
  wiederherstellen; danach wird sie endgültig gelöscht. Ein Ehemaliger wird schon mit dem Ende seiner Karenzzeit
  anonymisiert, wenn sie früher abläuft. _Endgültig löschen_ im Papierkorb wirkt sofort und
  braucht ein eigenes Recht (DSGVO-Kette, §8).
- **Doppelter Datensatz?** (Recht „Leser zusammenführen", ab Werk Admin und Leitung; unten im Reiter _Stammdaten & Adresse_): Steht dieselbe
  Person zweimal in der Kartei, beide Datensätze zusammenführen. Der Grund ist je nach Art
  ein anderer, und er steht im Dialog: beim Schüler eine Namensänderung in der LUSD, die
  der Export ohne Schüler-ID nicht wiedererkannt hat; beim Kollegen ein Eintrag von Hand,
  der sich später selbst angemeldet hat. Schüler und Kollegen lassen sich **nicht**
  miteinander verschmelzen — Lehrkraft und LiV schon. Es
  bleibt der Datensatz, dessen Ausweis das Kind in der Hand hat; Ausleihen, Gebühren und
  Historie des anderen wandern hinüber, vom Foto bleibt das jüngere. Die Suche im Dialog
  findet auch Ehemalige und Gesperrte. **Wurde für den aufgelösten Datensatz schon ein
  Ausweis gedruckt, diese zweite Karte einziehen und vernichten:** Ihre Nummer findet an der
  Theke danach niemanden mehr, und das Programm vergibt sie nicht noch einmal.
  ([LUSD.md](LUSD.md) §5)

## Mahnwesen

Register **Alle · Akut fällig (bis 14 Tage) · Eskaliert**, Filter nach Klasse.

**Mahnbriefe:** Kinder anhaken (alle über das Kästchen im Tabellenkopf), dann _Mahnbriefe
drucken_. Je Kind kommt ein Brief an die Eltern für das Fensterkuvert, mit dem Text der Vorlage
(_Einstellungen → Mail_). Fehlt die Anschrift, steht das im Adressfeld, und der Brief geht über
das Kind mit. Der Druck zählt die Mahnung, höchstens einmal am Tag je Buch; ein zweiter Druck
am selben Tag, etwa nach einem Papierstau, liefert den Brief noch einmal und zählt nicht. Die
Liste zeigt je Kind, wie oft und wann zuletzt gemahnt wurde („2× gemahnt, zuletzt 26.09.2026"),
das Fenster für den Bescheid je Buch; an die Zahl knüpft das Programm nichts. Ein Mahnbrief
entsteht nur für ein Buch, dessen Frist abgelaufen ist; wurde ein Buch zwischen dem Laden der
Liste und dem Druck verlängert, steht es nicht auf dem Brief.

_Mahnbriefe drucken_ und den Mahnlauf bietet die Seite nur an, wenn die Rolle _Bestellungen
verwalten_ darf (→ Benutzer & Rechte). Mit _Leserdatei anzeigen_ allein lässt sich die Liste
ansehen und drucken.

**Sammel-Mahnlauf** per Mail an die Klassenleitungen (Klassen wählen, Empfänger prüfen, dann
senden): Jede Klassenleitung bekommt ein Blatt je Kind zum Austeilen. Solange der Lauf
versendet, ist _Alle anmahnen_ gesperrt und zeigt einen Ladekreis; einen zweiten Lauf, auch
von einem anderen Platz, weist das Programm ab, bis der erste fertig ist. **Liste drucken** druckt
die Mahnliste als Tabelle, je Buch eine Zeile mit Klasse, Kind, Buch, Frist und Zahl der
Mahnungen — so, wie Reiter, Klassenfilter und Suche sie gerade zeigen, geordnet nach Klasse und
Name. Mail und Liste zählen nicht. Lehrkräfte werden nie angemahnt. Wer die Schule verlassen hat,
steht in der Liste unter „Ehemalige" statt unter seiner früheren Klasse. Er bekommt den Mahnbrief
wie alle über die Auswahl; an eine Klassenleitung geht er nicht. Welche Klasse an welche
Lehrkraft geht, steht unter _Einstellungen → Klassenleitungen_. Diese Liste wird dort von Hand
gepflegt, die LUSD liefert sie nicht, und an die Klassenleitungen geht nur, was jemand von Hand
sendet (Mahnlauf, Abgänger-Kontoauszüge).
Die Versetzung rückt die Zuordnungen eine Stufe hoch, außer von 6 nach 7 und von 10 in die
Oberstufe: Dort bildet die Schule die Klassen neu, und die Zuordnung wird neu eingetragen. (§3)
Die Oberstufe (ET, 12T, 13T) hat keine Klassenleitung; die Betriebsbereitschaft erwartet für
ihre Klassen keinen Eintrag.

**Zwei Fragen, vier Reiter.** _Alle · Akut fällig · Eskaliert_ fragen, wer Bücher zu spät hat.
Der vierte Reiter **Schadensersatz** fragt, wer Geld schuldet: Sobald für ein Kind ein Verlust
oder Schaden gemeldet ist, steht es dort, mit einem Stand und dem nächsten Schritt je Zeile:
_Bescheid noch nicht erstellt_ → _Bescheid erstellen_; _Frist läuft_ → abwarten; _Frist
abgelaufen_ → _Übergeben_ (Original und Buchungsbeleg an die Aufsicht); _übergeben_ → nichts
mehr zu veranlassen; _Rückgabe nach Übergabe_ → die Aufsicht informieren. Die Zahl am Reiter ist,
was bei der Schule liegt. Erledigte Briefe (bezahlt, storniert) stehen nur noch in der Akte.

**Schadensersatz-Bescheid:** In der Mahnliste genau einen Schüler auswählen und _Schadensersatz-
Bescheid_ drücken; außerdem _Bescheid erstellen_ im Reiter _Schadensersatz_ oder in der Akte im
Reiter _Gebühren & Schäden_. Der Dialog zeigt die überfälligen Bücher des Kindes und seine offenen
Forderungen mit einem Betragsvorschlag nach der Staffel der Schule samt Herleitung; Beträge sind
änderbar, Zeilen abwählbar. Eine Verlustmeldung je Buch ist vorher nicht nötig: _Bescheid
erstellen_ bucht die gewählten Bücher als Verlust (die Ausleihe endet, das Kind verschwindet aus
der Mahnliste), vergibt die Referenznummer (nie zweimal), setzt die Frist als Datum und öffnet den
Brief; alles zusammen oder nichts. Ist ein Buch inzwischen zurück oder schon gemeldet, weist der
Dialog ab, ohne eine Nummer zu verbrauchen — neu öffnen genügt. _Nachdruck_ ist immer derselbe
Brief, auch nach einem Umzug. Die Angaben für den Brief stehen in den Einstellungen unter
_Schadensersatz_; fehlen sie, sagt der Dialog welche.

**Kommt ein abgerechnetes Buch doch zurück:** Wird ein Buch mit offener Forderung „nicht
zurückgegeben" an der Theke gescannt, storniert die Theke die Forderung („Buch reaktiviert.
Die Forderung über … € wurde storniert — das Buch ist zurück."). Dasselbe gilt für _Gefunden_ im
Fehlbestandsbericht der Inventur. Liegt der Bescheid dazu schon bei der Schulaufsicht
(_Übergeben_), storniert die Anwendung nichts: Sie zeigt den Hinweis, dass die Aufsicht
unverzüglich zu informieren ist, und die Forderung bleibt offen.

## Abgänger

Abgänger sind die Abschlussklassen des laufenden Schuljahres — 9H (und das freiwillige 10. Hauptschuljahr), 10R und 13 —, also die Kinder, die zum Schuljahresende gehen. Sie
sind noch an der Schule und leihen bis zuletzt aus. Die Regel ist dieselbe wie bei der
Versetzung; eingestellt wird nichts, die Klasse weiß es. Eine Klasse, die mit keinem Jahrgang von
1 bis 13 beginnt (etwa 14A oder eine Buchnummer im Feld Klasse), versetzt der Schuljahreswechsel
nicht; seine Vorschau nennt sie, damit man sie vorher berichtigt.

Die Liste zeigt **vom 1. Mai bis 31. Juli** die Abgänger, die **noch Bücher haben** — zum
Einsammeln vor der Entlassung. Kontoauszüge drucken oder an die Klassenleitungen mailen;
wer alles zurückgegeben hat, verschwindet. Außerhalb dieser Zeit steht hier nur der
Hinweis mit den Daten.

**Gedruckt wird, was die Liste zeigt:** mit gewählter Klasse nur diese, mit einer Suche nur
die Gefundenen. So lässt sich auch ein einzelner Kontoauszug mit Freigabezeile nachdrucken —
Namen suchen, drucken. Der Versand per Mail bleibt klassenweise, und wie beim Mahnlauf läuft
er nur einmal zur Zeit.

Wer die Schule dann **verlassen** hat (Versetzung: Abschlussklasse; LUSD-Import: fehlt im
neuen Export), steht nicht mehr hier, sondern in der Leserdatei unter _Ehemalige /
Archiv_ — mit offenen Büchern zusätzlich im Mahnwesen. Er bleibt bis zum Ende der
**Karenzzeit** (Vorgabe 90 Tage; _Einstellungen → Datenschutz & Sitzung_) als gesperrter
Datensatz erhalten — Zeit, eine falsche Zuordnung noch zu reparieren — und wird danach
automatisch anonymisiert. Bleibt ein Buch oder eine Forderung dauerhaft offen, meldet
_Einstellungen → Betriebsbereitschaft_ nach einem Jahr „Ehemalige mit offenen Vorgängen": In der
Akte das Buch als Verlust melden, dann die Forderung bezahlt oder storniert buchen — danach
löscht das System von selbst. Weder der Buch-Barcode noch die Ausweisnummer des Kindes wird
danach neu vergeben. Die Karenz läuft ab dem **späteren**
Zeitpunkt: dem Abgang oder der letzten Rückgabe beziehungsweise Schadensregulierung. Wer
erst lange nach dem Abgang zurückgibt, hat damit trotzdem die volle Karenz. Die endgültige Löschung ab dem 30. Januar des Folgejahres trifft nur Datensätze, die die Karenz durchlaufen haben, also schon anonymisiert sind (§8).
(§8, [LUSD.md](LUSD.md) §4)

## Bestellwesen

Fünf Reiter: **Bestellbedarf** (Schulbücher, deren Bestand nicht für die Kinder im nächsten
Schuljahr reicht — automatisch; das Plus legt die fehlende Menge in den Warenkorb, Lieferant wählen, Bestellung geht als Mail mit Bestätigungs-Link raus; der
Warenkorb zeigt zwei Abschnitte _Lernmittelfreiheit · Land_ und _Schülerbücherei ·
Schulträger_ — je Abschnitt geht eine eigene Bestellung an den Händler, eine Position lässt
sich per Knopf in den anderen Abschnitt schieben; im Bestelldetail lässt sich der Topf einer
Bestellung nachträglich mit Grund korrigieren) ·
**Wareneingang** (Positionen einbuchen → Etiketten; der Kopf jeder Bestellung
nennt ihren Stand: bestätigt, wartet auf den Händler oder Mail nicht versendet; bestätigt der
Händler, wechselt der Stand hier und in der Bestellhistorie von selbst) · **Bestellhistorie** (Detail, Status,
Händlerbestätigung; Filter _Mittelherkunft_ nach Topf oder „ohne Zuordnung", die Kennzahlen
im Kopf zusätzlich je Topf, sobald mehr als ein Topf Bestellungen hat) · **Klassensatz-
Reservierungen** (Warteschlange aus dem Kollegium; _Abschließen_ schickt die Bereit-Mail) ·
**Meldungen** (Meldungen aus dem Portal, darunter ältere Wünsche; _Abhaken_ mit
Notiz an die Lehrkraft).
Lieferanten und Hauptlieferant stehen in den Einstellungen. (§7)

**Kommt die Bestellmail nicht an:** Scheitert der Versand oder ist kein
Mailserver eingerichtet, ist die Bestellung trotzdem gespeichert. In der Bestellhistorie steht
dann in der Spalte _Stand_ „Mail nicht versendet", in der Bestellung der Knopf _Erneut senden_.
Ist ein Exemplar aus der Bestellung eingebucht, entfällt der Hinweis von selbst.
Hat der Händler die Bestellung auf anderem Weg bekommen (Telefon, eigene Mail), nimmt _Auf
anderem Weg bestellt_ den Hinweis nach einer Rückfrage weg, ohne zu senden; danach lässt sich
die Bestellung nicht mehr aus dem Programm senden. Diesen Knopf gibt es nur an Bestellungen ohne
Bestätigungs-Link; mit Link wird stattdessen die Zusage des Händlers nachgetragen. (§7)

**Preis laut Rechnung:** Rechnet der Händler anders ab als bestellt, etwa mit einem Rabatt oder
einem neuen Preis, steht in der geöffneten Bestellung unter dem Preis jedes Buchs _Preis ändern_.
Das gilt jederzeit, auch lange nach der Bestellung. Der neue Preis gilt auch für die Exemplare
dieses Buchs aus der Bestellung und für die Summe der Bestellung; die Änderung steht im
Protokoll. (§7)

**Wie der Bestellbedarf rechnet:** Jede Zeile nennt _Bestand / Bedarf_. Bestand sind alle
Exemplare, die nicht ausgesondert sind, auch die verliehenen und die schon bestellten. Bedarf
sind die Kinder, die das Buch im nächsten Schuljahr brauchen: Das Programm sieht an den
Ausleihen dieses Schuljahres, in welchem Jahrgang das Buch ist, und rechnet mit den Kindern, die
in diesen Jahrgang nachrücken. Hat heute nur ein Zweig oder ein Wahlfach das Buch, zählt derselbe
Anteil. Für Jahrgang 5 gilt die Zahl der heutigen 5er. Eine Reserve gibt es nicht. Über der
Liste steht, mit den Schulbüchern von wie vielen Kindern gerechnet wurde; sind es deutlich
weniger als alle, wurden Schulbücher nicht über das Programm ausgegeben, und der Bedarf ist zu
niedrig. Ein neues Lehrwerk erscheint erst, wenn es einmal ausgegeben ist. (§7)

**Auflagen im Bestellbedarf:** Sind Auflagen eines Schulbuchs in der
Titel-Verwaltung zusammengefasst (siehe _Auflagen_ bei der Titel-Verwaltung), steht das Buch
im Bestellbedarf einmal. Gezählt werden Bestand und Kinder aller Auflagen zusammen; die Zeile zeigt die
neueste Auflage — sie kommt in den Warenkorb —, und darunter steht, woraus die Zahl besteht
(„Bestand aus 2 Auflagen: 4. Aufl. · 2023 (30), 3. Aufl. · 2019 (0)"). Das Filterfeld findet
die Zeile auch über die ISBN einer älteren Auflage. Die Bestellliste als PDF nennt die ISBN der
neuesten Auflage und rechnet die Menge mit der Summe.

**Neue Auflage bestellen:** Gibt es ein Schulbuch nur noch in einer neuen Auflage, steht im Menü
der Zeile (⋮) _Neue Auflage bestellen …_. Die ISBN der neuen Auflage eingeben oder scannen und
_Suchen_: Der Titel kommt aus dem Katalog oder, wenn es ihn noch nicht gibt, aus der DNB und
wird angezeigt. _Zuordnen und bestellen_ fasst ihn mit der Zeile zu einem Buch zusammen, führt
ihn als Lernmittel und legt ihn in den Warenkorb; danach steht das Buch mit beiden Auflagen in
der Liste.

Über _Titel suchen & hinzufügen_ kommen auch Titel dazu, die es noch nicht gibt; vor dem
Warenkorb steht ein Fenster mit Signatur, Schlagworten, der Frage „Lernmittel?" und der Menge.
Die Suche fragt den eigenen Bestand und die DNB. Antwortet die DNB nicht, steht oben in der
Trefferliste _Die DNB ist nicht erreichbar. Bitte später erneut versuchen._; die Liste zeigt
dann nur den eigenen Bestand, und ein Titel, der darin fehlt, kann der DNB trotzdem bekannt sein.
Entsteht der Titel dabei neu aus der DNB, stehen unter den Schlagworten die Wörter, die der
DNB-Satz nennt und die es unter _Einstellungen → Schlagworte_ schon gibt (auch über einen
Verweis), als _Vorschläge aus der DNB_: Ein Klick übernimmt eines; eingetragen wird nur, was
jemand übernommen hat. Darunter stehen die Schlagwörter der Normdatei der
DNB, die es in der Liste noch nicht gibt, als _Neue Schlagworte aus der DNB_ — Personen in der
Schreibweise der Liste („Kafka <Franz>"). Ein Klick übernimmt auch hier; mit dem Warenkorb kommt
das Wort in die Liste. Stand der Titel schon im Katalog, holt der Knopf _Vorschläge aus der DNB
holen_ unter den Schlagworten dieselben Vorschläge — nur die Wörter, die der Titel
noch nicht trägt.

**Dieselbe ISBN, zehn- oder dreizehnstellig:** Auf dem Titelblatt älterer
Bücher steht die zehnstellige ISBN, auf dem Buchrücken die dreizehnstellige. Für das Programm
ist es dieselbe Nummer. Es speichert eine zehnstellige ISBN mit richtiger Prüfziffer
dreizehnstellig und findet den Titel über beide Längen: in der Maske _Titel anlegen_, bei _Titel
suchen & hinzufügen_ und _Neue Auflage bestellen_, in den Importen und in den Suchfeldern. Steht
das Buch schon im Katalog, wird kein zweiter Titel angelegt. Eine zehnstellige Nummer mit
falscher Prüfziffer bleibt, wie sie eingegeben wurde, und gilt als eigene Nummer: Umgerechnet
führte sie auf ein anderes Buch.

## Inventur

_Inventur starten_ → Umfang wählen (komplett, eine Signatur, Fach/Klasse) →
scannen; Fortschrittsbalken. Gezählt wird, was der Abschluss erwartet: Ein gesperrtes Buch im
Regal zählt nicht mit, und die Rückfrage vor dem Abschluss nennt genau die Zahl, die als verloren
gebucht wird. Ein Buch, das laut Programm verliehen ist und im Regal gescannt wird, bucht der Scan
zurück wie die Theke; ist es vorgemerkt, sagt die Karte „ins Abholfach legen". Wer an der Theke
nicht zurücknehmen darf, bekommt nur den Hinweis. Was während der Inventur an der Theke war oder
neu eingetragen wurde, erwartet der Abschluss nicht und bucht es nicht als verloren. **Achtung:** _Inventur abschließen_ bucht alles Ungescannte im
Umfang als Verlust; danach stehen diese Bücher im Fehlbestandsbericht, auch später unter
_Frühere Inventuren_. Ein Buch, das sich doch findet, holt ein Kreuz unter _Gefunden_ zurück,
ebenso ein Scan an der Theke. _Liste drucken_ im Bericht druckt die Exemplare, die noch fehlen, in der
Reihenfolge der Signaturen, mit ganzem Titel und einem Kästchen zum Abhaken; gefundene und
endgültig gelöschte nennt das Blatt nur als Zahl. Laufende Inventuren können fortgesetzt oder
verworfen werden. Verwerfen bucht nichts: Unter _Frühere Inventuren_ steht der Lauf dann als
„verworfen", ohne Fehlbestand — der Bereich gilt nicht als geprüft. _Frühere Inventuren_ zeigt
die zehn jüngsten, _Mehr laden_ die nächsten zehn. Über das Menü ⋮ einer Zeile → _Löschen_
verschwindet eine frühere Inventur mit ihrem Fehlbestandsbericht; die Bücher darin bleiben als
verloren gebucht und stehen weiter im Abgangsbuch. (§6)

---

## Statistiken

Bestand, aktuell verliehen, Zirkulationsquote, Wiederbeschaffungswert; Ausleihen pro Monat;
Überfällige nach Dauer; **Renner** (meistausgeliehen) und **Ladenhüter** (seit über zwei Jahren
nicht ausgeliehen, mit Exemplar im Bestand und ohne offene Ausleihe) mit Detailseite und Filter. Ohne Schülernamen — die Statistik zählt
Ausleihen, nicht Personen. Ein bestelltes Buch zählt erst zum Bestand, wenn es eingetroffen
ist. (§11)

## Bestandsbücher

Zwei Reiter, beide mit einem Blatt zum Ausdrucken und Abheften: **Zugangsbuch** (welche
Exemplare in einem Zeitraum in den Bestand gekommen sind — Eingangsdatum, Titel, Anzahl,
Barcodes, Lieferant) und **Abgangsbuch** (welche hinausgegangen sind — Datum, Titel, Signatur,
Grund, Anzahl, Barcodes). Eine Zeile fasst die Exemplare eines Titels von einem Tag zusammen;
fortlaufende Barcodes stehen als „von – bis“. Vorbelegt ist beim Zugangsbuch das vorige Schulhalbjahr, weil es zu Beginn
eines Halbjahres für das vorige ausgedruckt wird, beim Abgangsbuch das laufende; die Stichtage
sind der 15.3. und der 15.9., beide Datumsfelder lassen sich überschreiben. Jede Seite des
Zugangsbuchs trägt „Seite x von y". Ein Zeitraum umfasst höchstens ein Jahr
(sonst: _Der Zeitraum darf höchstens ein Jahr umfassen_): Ein Schuljahr vom 15.9. bis 14.9.
geht, mehrere Jahre gehen als mehrere Ausdrucke. Land und Schulträger stehen getrennt,
jeweils mit eigener Stückzahl. Am Bildschirm zeigt jeder Abschnitt zuerst 50 Zeilen, _Mehr
laden_ zeigt die nächsten 50; die Stückzahl und der Ausdruck umfassen immer alle.

Ein bestelltes Buch erscheint im Zugangsbuch erst, wenn Sie es unter _Bestellungen →
Wareneingang_ eingebucht haben — mit dem Tag der Lieferung, nicht dem der Bestellung.
Was noch im Zulauf steht, gehört nicht in den Nachweis: Es liegt noch beim Händler. Ein
bestelltes Buch, das nie geliefert wurde und das Sie in der Buchakte löschen, steht in keinem
der beiden Bücher und zählt in der Statistik nicht als Verlust.

**Gelöschte Bücher bleiben in beiden Büchern.** Löschen Sie einen Titel oder nach der Inventur
einen Verlust endgültig, steht jedes Buch, das im Bestand war, weiter im Zugangsbuch, mit seiner
Lieferung, und im Abgangsbuch, mit dem Tag des Löschens. War es schon ausgesondert, behält es Tag
und Grund von damals; ein abgehefteter Ausdruck stimmt also auch nach dem Löschen noch.

**Was nicht auf dem Blatt steht, steht ausdrücklich darunter:** Exemplare, die vor der
Einführung der Bestandsbücher ausgesondert wurden, tragen kein Abgangsdatum — ihre Zahl
nennt der Ausdruck, statt Vollständigkeit zu behaupten. Im Zugangsbuch stehen Bücher ohne hinterlegte
Bestellung und ohne Eigentumsangabe am Buch unter „ohne Zuordnung", weil nicht belegt ist,
aus welchem Geld sie bezahlt wurden. Bücher aus Altsoftware mit dem Vermerk „Land Hessen" oder dem
des Schulträgers stehen im jeweiligen Abschnitt. (§13)

## Bestellberichte

Monatsbericht, Jahresbericht und Lieferantenabrechnung als PDF; in Blöcken je Topf mit
eigener Summe und der Gesamtsumme darunter, über _Mittelherkunft_ auch für nur einen Topf.
Ohne Preise im Bestellwesen zählen die Blätter Exemplare statt Euro und heißen
entsprechend. (§7)

## System-Logs

_Allgemeines Logbuch_ (jede Buchung) und _Verwaltungsprotokoll_ (wer hat wann was geändert).
Aufbewahrung 24 Monate, einstellbar. Dritter Reiter **Theken-Auskunft** (eigenes Recht
`audit_details`, ab Werk Admin und Leitung): Ein Buch liegt auf der Theke, sein Exemplar ist
längst gelöscht — die Barcode-Suche zeigt, was das Protokoll dazu noch weiß (Titel,
letzte Ausleihen), auch wenn der Titel komplett gelöscht wurde. Jede Abfrage wird
selbst protokolliert; nach DSGVO-Tilgung zeigt auch dieser Weg nichts mehr. (§10)

## Benutzer & Rechte

Reiter **Benutzer** (anlegen, bearbeiten, deaktivieren; **Zugangsanfragen** aus der
Selbstanmeldung freischalten) und **Rollen & Rechte** (Matrix; Änderungen wirken sofort auf
Menü und Schnittstelle).

**Anmeldung über** legt je Konto fest, wer das Passwort prüft: der _Mailserver der Schule
(IMAP)_ oder der _Verzeichnisdienst (LDAP)_. Für LDAP tragen Sie die **LDAP-Kennung** ein, den
Namen der Person im Verzeichnis (etwa ihren Anmeldenamen im Schulnetz); mit ihm oder mit der
E-Mail meldet sie sich an. Die Kennung öffnet das Konto wie die E-Mail; die Kennung eines
Admin-Kontos ändert nur ein Admin, das eigene Anmeldeverfahren nur eine andere Person mit
Administratorrechten. Das eigene Konto lässt sich nicht löschen; der Papierkorb in dieser Zeile ist
abgeschaltet.

Die **Ausweisnummer** eines freigeschalteten Zugangs vergibt das Programm. Leeren Sie das Feld,
bekommt die Person die nächste freie Nummer — die alte Karte gilt dann nicht mehr, ein neuer
Ausweis ist zu drucken.

**Löschen entfernt den Zugang, nicht die Person.** Wer einen Ausweis trägt, steht nach dem Löschen
des Benutzers weiter mit Namen in der Leserdatei, und die Karte gilt an der Theke weiter; Dialog
und Meldung sagen es. Verlässt jemand die Schule, löschen Sie die Person deshalb in der
_Leserdatei_: Der Zugang geht dabei sofort mit, der Eintrag nach 180 Tagen aus dem Papierkorb.

**Vier Rollen vergeben Sie hier: Admin, Leitung, Mitarbeit, Helfer.** Die Leitung darf
alles, was der Admin darf, außer zwei Dingen: Benutzer & Rechte und die Einstellungen, die
das Recht „Einstellungen verwalten" verlangen (Schule, Ausleihe & Fristen, Mahnwesen, Mail und
sechs weitere). Unter _Einstellungen_ bedient sie LUSD & Versetzung, Datenverwaltung,
LMF-Aktionen, Lieferanten und Schlagworte.
(Der Grund ist nicht Misstrauen: Wer Benutzerkonten ändert, ändert auch E-Mail-Adressen —
und die Adresse ist die Anmeldung.)

**Kollegium steht nicht in der Matrix, und das ist Absicht.** Es ist keine Rolle, sondern
der Ausgangszustand jeder Lehrkraft: Sie meldet sich über „Mein Portal" mit ihrer
Schuladresse selbst an, Sie schalten sie frei, und damit sieht sie den Bestand, merkt vor,
meldet Fehler und leiht an der Theke auf ihren Namen. Das sind erst einmal alle. Wer mehr
können soll, bekommt von Ihnen eine der vier Rollen. Was das Kollegium darf, ist fest
eingebaut und je Schule nicht verstellbar. (§12)

## Einstellungen

17 Kategorien, jede einzeln speicherbar (§17):

| Kategorie               | Wofür                                                                                                                                                                                                                                                                                                                                                                                         |
| ----------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Schule                  | Name, Anschrift, Eigentumsvermerk auf Etiketten                                                                                                                                                                                                                                                                                                                                               |
| Ausleihe & Fristen      | Tage je Buch/Medium, Limit je Schüler, Eingangsjahrgänge, Ferien-Leseclub (festes Rückgabedatum über die Ferien)                                                                                                                                                                                                                                                                               |
| Mahnwesen               | automatische Sperre: ab wie vielen überfälligen Medien, nach wie vielen Tagen                                                                                                                                                                                                                                                                                                                 |
| Klassenleitungen        | Klasse → Klassenleitung (Empfänger für Mahnlauf und Abgänger-Kontoauszüge)                                                                                                                                                                                                                                                                                                                    |
| Bestellwesen            | Bedarfswarnung, Preise erfassen                                                                                                                                                                                                                                                                                                                                                                |
| Lieferanten             | Händler, Kundennummern, genau ein Hauptlieferant                                                                                                                                                                                                                                                                                                                                              |
| Schlagworte             | Wörter am Titel umbenennen und zusammenführen (alle Titel ändern sich mit), löschen — auch mehrere auf einmal: vorn auswählen, unten „Löschen“ —, Verweise für andere Schreibweisen („Tierfantasy“ → „Fantasy“), Filter-Markierung fürs Portal. Die Suche oben findet jedes Wort und jeden Verweis; gezeigt werden höchstens 200 Treffer, und die Zeile darunter sagt, wie viele es sind                                                                                                                                                |
| Schadensersatz          | Angaben für den Schadensersatz-Bescheid: Schulamtsbereich und Schulnummer (Teil der Referenznummer), Aufsicht, Schulleitung, Geschäftszeichen, Zahlstelle und Bankverbindung, Zahlungsfrist (Vorgabe 28 Tage); **„Immer mit dem Einkaufspreis rechnen"** — aus gilt der heutige Listenpreis (so verlangt es die Arbeitshilfe), an immer der Preis, den die Schule damals bezahlt hat                                                                                                                                                                                 |
| Datenschutz & Sitzung   | Löschfristen, Abgänger-Karenzzeit, Theke leeren, Sperrbildschirm                                                                                                                                                                                                                                                                                                                              |
| Erreichbarkeit & Alarme | öffentliche Adresse (Basis für Bestätigungs-Link, Katalog, Monitor), Alarm-Empfänger, Schalter „Auch Warnungen mailen“                                                                                                                                                                                                                                                                        |
| Mail                    | Postausgang mit Verbindungstest und zweitem Absender: Angehakt wird, welche Mails über ihn gehen (Mails aus Mein Portal, Mahnlisten und Abgänger-Auszüge an die Klassenleitungen, Bestellmails), alle anderen gehen über den Postausgang, ohne Adresse alle; Adressen aus dem Webmail: Zugang zum Roundcube der Schule, damit Konten aus Altsoftware am Ersten jedes Monats ihre Adresse der Schule bekommen („Probelauf“ zeigt vorher, wer welche bekäme); zwei Vorlagen: Elternbrief zur Mahnung (gedruckt) und Bestellmail an den Händler                                                                                                                                                                                             |
| LMF-Aktionen            | alle Lernmittel einer Klasse auf ein neues Datum verlängern                                                                                                                                                                                                                                                                                                                                   |
| Datenverwaltung         | Katalog-Import (Altsoftware; bringt die Schlagworte an Titel, die noch keine tragen), „Bestand mit vorhandenen Nummern“ (CSV mit Kopfzeile, übernimmt die Nummern; ein Buch mit LMF-Nummer bekommt eine kurze, sein altes Etikett scannt weiter), Listenimport (ISBN + Stückzahl → neue Titel samt Exemplaren mit B-Nummern, höchstens 5.000 je Titel und 200.000 je Liste; ein zweiter Klick mit derselben Dateiauswahl legt nichts doppelt an, eine neue Auswahl ist ein neuer Lauf), „Fehlende Cover laden“, Katalog-Export (Bestandsliste als CSV, eine Zeile je Exemplar: Titel, Autor, Verlag, ISBN, Jahr, Kategorie, Barcode, Zustand, Signatur, Schlagworte, Eigentum, Standort, LMF-Nummer des alten Etiketts), Offline-Sicherungen einspielen |
| LUSD & Versetzung       | LUSD-Abgleich, Versetzung zum Schuljahresende, Sommerferien für den LMF-Plan                                                                                                                                                                                                                                                                                                                  |
| Sicherung               | Schalter „Jede Nacht selbst sichern“, Vorgabe aus, weil der Server der Schule selbst gesichert wird; an: verschlüsselte Nachtsicherung mit wöchentlicher Probe, aus: ältere Stände werden nach der Aufbewahrung gelöscht                                                                                                                                                                      |
| Betriebsbereitschaft    | Selbstprüfung: eingerichtet, aber nicht in Betrieb? (§15)                                                                                                                                                                                                                                                                                                                                     |
| Fehler im Log           | Was ist im Betrieb schiefgegangen? Die Fehlermeldungen des Servers aus den letzten 24 Stunden, je Meldung mit Anzahl, letzter Uhrzeit und Ursache, auch ein Absturz des Servers (§15)                                                                                                                                                                                                         |

Ist in der offenen Kategorie etwas eingegeben und nicht gespeichert, auch in einem ihrer
Formulare (Postausgang, Vorlagen, Lieferanten, Klassenleitungen, Sommerferien), fragt die Seite,
bevor man eine andere Kategorie oder einen anderen Menüpunkt wählt: _Bleiben_ lässt die
Eingaben stehen, _Verwerfen und weiter_ wechselt ohne sie. Beim Schließen oder Neuladen des
Fensters fragt der Browser.

## Mein Portal (Kollegium)

Lehrkräfte sehen genau diesen Bereich: **Reservieren & Melden** (Bestand mit Verfügbarkeit
und Warteschlange; Klassensatz reservieren mit Klasse oder Kurs, Anzahl, Datum — das Feld ist
Freitext und legt keine Klasse an. Die Suche findet die Bücher der Bücherei und die
Schulbücher, auch Titel, die bestellt und noch nicht eingetroffen sind; am Treffer steht dann
„N bestellt", auch neben dem Bestand im Haus, und reservieren lässt er sich schon. Am Treffer
stehen zwei Aktionen: „Klassensatz reservieren" und „Problem melden"; die Meldung nennt dann
dieses Buch. Unter dem Suchfeld steht links in einer eigenen Zeile „Problem melden" ohne Buch,
auch während gesucht wird: Das Formular klappt darunter auf und fragt, worum es geht; was im
Suchfeld steht, ist dort schon eingetragen. Solange nichts gesucht wird, stehen unter der Suche die eigenen Reservierungen
und Meldungen mit ihrem Stand und der Antwort der Bibliothek. Unter dem Suchfeld stehen
die Schlagworte, die die Bibliothek unter _Einstellungen → Schlagworte_ als Filter markiert
hat: Ein Klick zeigt alle Titel des Worts, zusammen mit einem Suchwort nur die, die beides
treffen; ein zweiter Klick nimmt den Filter zurück. Gezeigt werden höchstens 50 Treffer — gibt
es mehr, steht die Gesamtzahl darüber) · **Klassensätze** der
eigenen Klassen · **LMF-Plan** (Rückgabe- und Ausgabetermine je Klasse,
für alle gleich, als PDF; → _LMF-Plan_) · **Schulbücher** (für die Fachsprecher: aufgebaut wie die
Klassensätze, nur nach Fach statt Klasse. Oben Suche (Titel, ISBN, Autor, Fach) und die
Filter Jahrgang und Schulzweig (der Filter Jahrgang zeigt nur Bücher, an denen ein Jahrgang
eingetragen ist); darunter je Fach eine Zeile mit Exemplaren, Titeln und
Verliehenen, die sich zu den Cover-Kacheln der Bücher aufklappt. Beim Zeigen nennt das Cover
Fach, Titel und ISBN; ein Klick auf eine Kachel öffnet rechts ein Blatt mit dem Bestand und der
ISBN zum Kopieren (am Handy über die ganze Breite); das Kreuz, Escape oder ein zweiter Klick
schließt es. Dasselbe Blatt zeigen die Kacheln unter **Klassensätze**. „Als PDF" sitzt an
jedem Fach und druckt genau dieses Fach mit der aktuellen Filterung: eine Zeile je Buch
mit Coverbild, Titel, Autor, ISBN, Jahrgang, Schulzweig, Zähldatum und den Zahlen. Die
Spalte **Gezählt** erscheint nur, wenn in der Auswahl überhaupt schon gezählt wurde. Im Kopf steht,
welcher Ausschnitt es ist — ein gefilterter Ausdruck ist sonst nicht von der vollen Liste
zu unterscheiden. Gezählt wird nur, was am
Titel als Lernmittel geführt ist. Ein Buch in mehreren Auflagen, die in der Titel-Verwaltung
zusammengefasst sind, ist eine Kachel und eine PDF-Zeile: die Zahlen sind
die Summe, darunter steht „Bestand aus 2 Auflagen: 4. Aufl. · 2023 (16), 3. Aufl. · 2019
(42)", und die Fach-Zeile zählt es als einen Titel. Den **Schulzweig** pflegt die Bibliothek am Buch: In der
Buchmaske erscheint das Feld, sobald „Lernmittel" gewählt ist; leer heißt „gilt für
alle Zweige" — solche Bücher erscheinen deshalb unter **jedem** Zweig-Filter, und die
Auswahl „Ohne Schulzweig" zeigt umgekehrt nur sie. Altsoftware hat den Zweig nie mitgeliefert,
der Altbestand ist also zunächst ohne. Ein Buch, dessen Coverbild von außerhalb kommt
(Deutsche Nationalbibliothek, Google Books), erscheint im PDF ohne Bild: gedruckt wird nur,
was auf dem Server liegt).
(§12, Rolle Kollegium)

---

## Darstellung

Unten in der Seitenleiste schaltet **Dunkles Design** das Programm an diesem Rechner dunkel und
wieder hell. Solange niemand schaltet, folgt es dem Rechner (so, wie Windows oder macOS
eingestellt ist). Die Wahl gilt in diesem Browser an diesem Rechner, nicht an den anderen
Arbeitsplätzen. Ausdrucke, die Etiketten-Vorschau und die Ausweiskarte im Designer bleiben hell,
weil sie Papier zeigen.

## Bedienung ohne Maus

Die Hauptbildschirme lassen sich mit der Tastatur bedienen — geprüft an den Stellen, die
das Browser-Gate misst (§19): Das erste **Tab** auf jeder Seite landet auf „Zum Inhalt
springen" (überspringt die Seitenleiste), **Tab** wandert durch Felder und Knöpfe,
**Enter/Leertaste** löst aus, **Escape** schließt den obersten Dialog und gibt den Fokus an
die Stelle zurück, von der er kam. In Listen öffnet der **Name** (Schüler) beziehungsweise
der **Titel** (Buch, Signaturen-Regal) die Akte. In Listen mit Kästchen wählt **Strg+A**
(Mac: **Cmd+A**) alle Zeilen und **Umschalt+Klick** alle Zeilen bis zum zuletzt geklickten
Kästchen; in einem Textfeld markiert Strg+A weiter den Text.
Wer im Betriebssystem „Bewegung reduzieren" eingestellt hat, sieht keine Ein- und
Ausblendungen. Meldungen am unteren Rand bleiben stehen, solange die Maus oder der Fokus
darauf liegt. An der Theke hält das Scanfeld den Fokus — das ist gewollt, der Scanner tippt
blind. Steht der Sperr-Dialog („Ausleihe blockiert"), liegt der Fokus auf „Abbrechen": Ein
weiterer Scan bricht dort ab, statt eine Sperre aufzuheben oder zu übergehen.

Was nicht ohne Maus geht: die Zeichenfläche des Ausweis-Designers (§19, Bekannte Lücken) und
die Reihenfolge im LMF-Planer, die nur das Ziehen am Griff ändert. Ein
Durchgang mit einem Screenreader hat nicht stattgefunden.

## Wenn etwas nicht geht

- **Bestellung geht ohne Link raus / Katalog-Adresse fehlt** → _Erreichbarkeit & Alarme_:
  öffentliche Adresse eintragen.
- **Mahnliste kommt bei niemandem an** → _Klassenleitungen_: Klasse hat keine Lehrkraft.
- **Rote Meldung „Kein Backup"** → _Betriebsbereitschaft_ öffnen; dort steht je Punkt, was
  fehlt und wie es zu beheben ist.
- **Hinweis „Eine neue Fassung des Programms ist eingespielt"** → Nach einem Update arbeitet ein
  offenes Fenster noch mit dem alten Programm. Erst abschließen, was offen ist (eine Ausleihe,
  eine Maske mit Eingaben), dann _Neu laden_. Der Knopf zeigt „Wird geladen …“, bis das neue
  Programm da ist, und lädt dann einmal neu; ein Klick genügt. Ein Fenster, an dem noch niemand
  gearbeitet hat, lädt sich selbst neu.
- **„Bitte erlaube Popups, um das PDF zu öffnen."** → Der Browser hat den neuen Tab blockiert;
  gedruckt und gezählt ist nichts. In der Adresszeile für diese Seite Pop-ups erlauben und noch
  einmal klicken.
- **Scanner tippt ins Leere** → einmal ins Scanfeld klicken; die Theke holt den Fokus nach
  jedem Scan selbst zurück.
- **Scanner tippt ß statt Bindestrich** (im Editor erscheint „Sß10001" statt „S-10001") → Der
  Scanner steht auf amerikanischer Tastatur. Das Programm liest die Nummer trotzdem richtig, andere
  Programme am Rechner nicht. Stell den Scanner um: In seiner Kurzanleitung (Datalogic QuickScan QM21X1, „Quick
  Reference Guide", Seiten 17 und 18) nacheinander _ENTER/EXIT PROGRAMMING MODE_, _Country Mode =
  Germany_ und noch einmal _ENTER/EXIT PROGRAMMING MODE_ scannen. Geklappt hat es, wenn er einen
  hohen und vier tiefe Töne gibt und neu startet. Die Einstellung liegt im Scanner, nicht am
  Rechner.
- **Netz weg** → weiterarbeiten. Oben erscheint ein schmales Band, die Theke bleibt bedienbar,
  und der Bildschirm sperrt sich nicht. Scanne wie sonst: erst den Ausweis, dann die Bücher.
  Beides wird auf diesem Rechner gemerkt und gebucht, sobald die Verbindung zurück ist — du musst
  dafür nichts tun. Der Ausweis zeigt ohne Netz keinen Namen; das Band nennt die Nummer, die es
  sich gemerkt hat.
  - Meldet die Theke **„nicht eindeutig"**, kennt sie die Nummer nicht (ein sehr neues Buch, ein
    fremder Aufkleber). Dieser Scan ist NICHT gebucht — notiere ihn auf Papier.
  - **Namen suchen** geht ohne Netz nicht: Auf dem Theken-Rechner stehen keine Personendaten.
  - **Geräte** lassen sich ohne Netz nicht ausgeben oder zurücknehmen.
  - Muss der Rechner aus, bevor die Verbindung zurück ist: **„Sicherung speichern"** im Band, die
    Datei später unter _Datenverwaltung → Offline-Sicherungen einspielen_ übernehmen. Zweimal
    einspielen schadet nicht.
- **Nach einem Netzausfall: „x Buchungen aus dem Nachbuchen brauchen einen Blick"** → Der Server hat beim Nachbuchen
  etwas anders gebucht, als es gescannt wurde — das Buch lag bei jemand anderem, oder eine
  Rückgabe kam zu spät. Öffne **Meldungen**, sieh die Zeilen durch und setze jede mit „Erledigt"
  ab, um die du dich gekümmert hast. Steht der Knopf nicht da, fehlt das Recht, Schülerdaten zu
  sehen — dann bitte die Bibliothek ansprechen.
