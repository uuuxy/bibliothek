# Benutzerhandbuch

Stand: 2027-01-02. Die Bedienung steht in der Hilfe im Programm, Menüpunkt _Hilfe_: je Aufgabe ein
Blatt mit den Schritten, den Meldungen und dem Recht, das sie verlangt. Sie öffnet beim Kapitel der
Seite, von der man kommt, und zeigt jedem die Blätter zu dem, was er darf. Gebucht wird dort nichts,
auch ein Scan nicht; zurück führt ein Klick auf den vorigen Menüpunkt, das Konto an der Theke ist dann
noch offen.

Dieses Handbuch nennt nur, was in keinem Blatt steht: Regeln im Einzelnen, Grenzen und was im
Hintergrund geschieht. Die fachlichen Regeln dahinter stehen im [Fachkonzept](FACHKONZEPT.md); dort
verweisen die §-Angaben hin.

---

## Öffentliche Seiten — ohne Anmeldung

- Beide tragen den Namen der Schule aus _Einstellungen → Schule_.
- **Katalog** (`https://<schule>/katalog`): höchstens 50 Treffer; gibt es mehr, steht die
  Gesamtzahl darüber. Vorn steht, wessen Titel mit den getippten Wörtern beginnt, wie an der
  Ausleihe. Je Titel stehen Cover und „N von M verfügbar“, dazu „Zurück bis“ mit dem Tag der nächsten
  Rückgabe, wenn keins frei ist. Vor der Suche stehen dort die Bücher der Monitorfolie _Neu eingetroffen_.
- **Schülerkonto** im Katalog, wenn es unter _Einstellungen → Ausleihe & Fristen_ eingeschaltet ist:
  Der Katalog beginnt dann mit der Anmeldung und geht nur mit den Zugangsdaten eines Schülers vom
  Schulportal auf; Lehrkräfte suchen in _Mein Portal_. Unter „Deine Ausleihen“ sehen Schüler ihre
  Bücher mit Barcode und dem Tag der Rückgabe und verlängern sie selbst, so oft und um so viele Tage, wie es
  dort unter dem Schalter steht. Jede Verlängerung zählt, auch eine an der Theke; nicht verlängern lässt sich,
  worauf ein anderes Kind wartet und wovon keins im Regal steht, was überfällig ist, ein Schulbuch und ein
  Gerät. In der Suche reservieren sie Bücher, auch wenn noch welche im Regal stehen, höchstens so viele, wie
  _Max. Ausleihen_ erlaubt. Eine Nachricht bekommt das Kind nicht; „Abholbereit bis“ steht unter „Deine
  Ausleihen“. Löscht es die Reservierung, verschwindet sie von der Liste „Für Schüler zurücklegen“; liegt das
  Buch schon im Abholfach, steht es danach unter „Zurück ins Regal“. Lässt der Server den Katalog nur im
  Schulnetz zu, geht auch das Schülerkonto nur dort. (§16.4)
- **Monitor** (`https://<schule>/monitor`): Buch des Monats hat die meisten Ausleihen in 30 Tagen.
  Schulbücher kommen nicht vor, Klassensätze an Lehrkräfte zählen nicht. Die Folie _Heute_ nennt
  Stunden und Klassen des Tages; der Hinweis aus dem Plan ist dort für alle lesbar. Der Monitor
  aktualisiert sich von selbst, überspringt leere Folien (Ferien) und lädt sich um 03:00 Uhr neu, um
  eine neue Fassung zu holen; eine Tastatur braucht er nicht. (§16)

---

## Suchen

Eine seitenübergreifende Suchleiste, die von jeder Verwaltungsseite aus zu Buch- oder Leserakte
springt, gibt es nicht. Gebucht wird nur an der Theke.

Namen findet jede Suche gleich: an der Theke, in Leserdatei, Mahnwesen und Abgängerliste, in der
Buchakte bei den Ausleihern und unter _Benutzer & Rechte_. Außer Teil und Reihenfolge zählen auch
Akzente, Ersatzschreibung („mueller“ findet Müller), Bindestrich, Apostroph und Leerzeichen nicht
(„annalena“ findet Anna-Lena). Eine gescannte Ausweisnummer findet den Leser auch unter
_Benutzer & Rechte_.

Titel findet jede Suche nach derselben Regel, auch in den Dialogen _Andere Auflage zuordnen_ und
_Titel zusammenführen_.

---

## Ausleihe (Theke)

**Vor dem ersten Scan: Der Scanner muss auf deutsche Tastatur gestellt sein.** Sonst tippt er
falsche Zeichen, zum Beispiel ß statt Bindestrich. Wie es geht, steht in der Anleitung des
Scanners; sonst hilft der Hersteller. Die Schritte für einen Datalogic-Scanner stehen als Beispiel
unter _Wenn etwas nicht geht_. Die Hilfe sagt es ganz oben in den Kapiteln _Erste Schritte_ und
_Ausleihe (Theke)_.

- **Der Scan landet immer im Scanfeld,** auch nach einem Klick in der Akte, und ersetzt dort, was schon
  getippt ist. Nur ein offenes Fenster und ein Feld, in dem gerade getippt wird, behalten die Tastatur.
- **In einem Fenster oder einer Maske** drückt ein Scan keinen Knopf und hängt sich an keinen Text. Ist das
  Feld für eine Nummer oder eine Bemerkung gedacht, nimmt es ihn an; sonst sagen Ton und Meldung, dass er
  nicht zählt und was zu tun ist. Im Bücherstapel und unter _Anfragen_ gilt jeder Scan einem Buch: Dort
  zählt er bei offenem Fenster auch in einer Bemerkung nicht.
- **Auf den übrigen Seiten** zählt ein Scan nur mit dem Cursor in einem Feld; sonst sagen Ton und
  Meldung, dass er nicht zählt. Das gilt auch für die Akte in der Leserdatei: Gebucht wird unter
  _Ausleihe_.
- **Beim Zusammenstellen einer Bestellung** legt ein Scan der ISBN das Buch gleich auf die Karte vor dem
  Warenkorb, wo auch immer der Cursor steht. Solange dort eines steht, zählt kein weiterer: erst _In den
  Warenkorb_ oder _Abbrechen_. Ist das Buch nicht eindeutig, bleibt die Trefferliste zum Antippen stehen.
- Steht in _Stammdaten bearbeiten_ etwas Ungespeichertes, bucht die Theke keinen Scan („Nicht
  gebucht: Erst die Eingaben in der Maske speichern oder verwerfen, dann erneut scannen.“), und
  Escape fragt vorher (_Verwerfen und weiter_).
- **Schnelle Scans** bucht die Theke der Reihe nach, auch bevor der vorige beantwortet ist; dieselbe
  Nummer zweimal hintereinander zählt einmal. Was nach einem Scan kommt, der nicht glatt durchging,
  steht rot unter dem Scanfeld, bis es noch einmal gescannt ist, ein anderer Ausweis kommt oder die
  Akte schließt (auch mit Escape). Ist der Scan davor gescheitert, stehen dort auch seine Nummer
  und der Grund; gebucht ist er nicht.
- **Die Nummer eines alten Etiketts eintippen:** Die Theke zeigt das Buch in der Trefferliste und bucht
  es erst mit dem Klick darauf, denn dieselbe Zahl kann auch ein Titel sein oder in einem Ausweis stehen.
  Der Scan bucht sofort. Ohne Netz findet sie die getippte Nummer nicht. (§1)
- Nach einem unbekannten Ausweis ist das Konto davor noch geöffnet.
- Die **Schnellrückgabe** endet auch, wenn sich die Theke von selbst leert.
- Die Warnzeile zu einer anderen Auflage kommt nur bei zusammengefassten Auflagen (§18.6).
- Die **Bemerkung** aus der Akte steht an der Theke nur mit _Leserdatei anzeigen_, Helfer sehen sie
  nicht. Auch eine alte steht da: Ist sie erledigt, leert man das Feld unter _Bearbeiten_ (§18.6).
- Nach dem **Sperrbildschirm** geht es mit dem eigenen Passwort weiter, auch nach dem Neuladen und
  wenn der Mailserver nicht erreichbar ist. Ein Scan am Sperrbildschirm zählt nicht als falsches
  Passwort.

---

## Anfragen

- **Scannen** braucht hier _Theke bedienen_ wie an der Ausleihe, ohne das Recht sagt es die Meldung. Ohne
  Netz wird nichts für später gemerkt: Ist der Server zurück, scannt man das Buch noch einmal.
- **Meldungen ohne Buch:** Ein Symbol statt des Covers heißt, zur Meldung ist kein Buch gespeichert (ohne
  Treffer der Suche gemeldet, oder der Titel ist gelöscht).
- **Gesuchte Bücher unter Meldungen** sieht nur, wer auch _Leserdatei anzeigen_ hat, in der Liste und in
  der Zahl am Menüpunkt: Die Zeile nennt den Leser (§4.4). Ihr _Abhaken_ fragt nach dem Ausgang;
  _Gefunden_ braucht _Theke bedienen_, _Nicht gefunden_ braucht _Schaden melden_, sonst steht die Wahl
  gesperrt im Fenster.

---

## Medienkatalog

- **Suche & Filter:** Auch eine lange LMF-Nummer findet den Titel ihres Exemplars. Sortiert wird nach dem Titel: Umlaute
  beim Grundbuchstaben, Zahlen nach ihrer Größe („Mathe 5“ vor „Mathe 10“), ein Artikel zählt mit
  („Die Räuber“ unter D). Mit einer Suche steht vorn, wessen Titel mit den meisten getippten Wörtern
  beginnt, wie in der Liste an der Ausleihe; eine getippte Zahl trifft nur als ganze Zahl („1“ nicht
  in „10“ oder „123“), und eine führende Null zählt nicht („2“ findet „02“). Die Titel-Verwaltung und der Dialog „Klasse & Bücher zuweisen“ suchen
  genauso. Ein Buch mit zusammengefassten Auflagen ist eine Karte mit der Summe
  aller Auflagen („Bestand aus 2 Auflagen: 16 Exemplare der 4. Aufl. · 2023, 42 Exemplare
  der 3. Aufl. · 2019“); die Titel-Verwaltung listet jede einzeln (§13).
- **Titel-Verwaltung, „Zuletzt geliehen“:** Der erste Klick auf den Spaltenkopf stellt die Ladenhüter
  nach oben: zuerst, was nie ausgeliehen war, der älteste Zugang vorn, dann die älteste Ausleihe.
  Gerade Verliehenes und ganz Gesperrtes (Präsenzbestand, nicht auffindbar) steht am Ende. Der zweite
  Klick stellt die jüngste Ausleihe nach oben; ein Klick auf „Titel“ ordnet wieder nach dem Titel. (§11)
- **Bücherliste:** Nach dem ersten Kästchen steht es an allen Karten, und ein Klick kreuzt an, statt
  die Akte zu öffnen. _Liste drucken_ nennt je Buch Titel, Autor, den Standort, wenn es nicht an
  seinem Platz nach der Signatur steht, und ob es zurzeit da, verliehen oder nicht ausleihbar (gesperrt
  oder reserviert) ist;
  über der Liste stehen die Suchwörter (§13). Stehen Exemplare unter einer eigenen Signatur, steht das
  Buch auch dort, mit diesen Exemplaren.
- **Themenliste:** Ein Thema ist ein Schlagwort. _Schlagwort hinzufügen_ in derselben Leiste gibt es
  allen angekreuzten Büchern; die Meldung zählt nur die, die es noch nicht hatten. Ein einzelnes Buch
  verliert es in _Titel bearbeiten_, das ganze Thema verschwindet unter _Systematik & Schlagworte_.
  Zum Anklicken steht es in _Mein Portal_ erst mit dem Haken „Filter im Portal“. (§13)
- **Buchakte:** Beim Kollegium steht statt der Klasse die Art („Lehrkraft“, „Fachbereich“). Beim
  Eigentum steht, woher die Angabe kommt (bisherige Bibliothekssoftware, von Hand, Bestellung oder Vorgabe aus dem Titel).
  Ein neues Exemplar erbt den Standort, wenn alle Exemplare des Titels denselben tragen; an der
  Ausleihe ändert der Standort nichts: Ein Titel ist Bibliothek oder Lernmittel, mit allen
  Exemplaren. Eine eigene Signatur (_Signatur ändern_) trägt ein Exemplar auf dem Etikett und in jeder
  Liste; die Signatur des Titels ändert sie nicht mehr. Kachel, Treffer an der Theke und die Titel
  eines Fachs in der Statistik nennen alle, unter denen Exemplare stehen, die häufigste zuerst.
- **Titel anlegen:** _Ist es dasselbe Medium?_ fragt die Maske, wenn ohne ISBN schon ein Titel mit
  demselben Autor gleich heißt.
- **Bestand ändern:** Nach unten sondert die Maske nicht ausgeliehene Exemplare aus, die zuletzt
  angelegten zuerst; bestellte nie.
- **Schlagworte aus der DNB:** Bei einem vorhandenen Titel ohne Schlagworte kommen die Vorschläge
  beim Öffnen von selbst. Eingetragen wird nur, was jemand anklickt, und erst mit dem Speichern (§13).
- **Angaben aus der DNB:** Fehlen einem Titel mit ISBN Autor, Verlag oder Erscheinungsjahr, trägt das
  Programm sie im Hintergrund aus der DNB nach, ein Titel je Sekunde. Was dasteht, bleibt. Neue
  Angaben über vorhandene holt _Daten aus dem Internet aktualisieren_ neben der ISBN in der Maske des
  Titels; sie stehen dann im Formular und gelten erst mit dem Speichern.
- **Löschen:** Die Exemplare im Haus kommen mit dem Titel ins Abgangsbuch (§13).
- **Zusammenführen:** Der Titel mit ISBN bekommt alle Exemplare und die fehlenden Angaben.
  Verdoppelt sich in der Zeile „Danach“ die Zahl der Exemplare, standen dieselben Bücher an beiden.
- **Mehrjahresband** geht nur mit einer Spanne über mehr als einen Jahrgang (§2).
- **Bibliothek oder Lernmittel:** Führt die DNB ein neues Buch als Schulbuch, wählt die ISBN-Abfrage
  „Lernmittel“ vor (§7), nicht bei Lernhilfen und Lektüreschlüsseln. An einem vorhandenen Titel ändert
  sie die Art nicht.
- **Jahrgang:** Die ISBN-Abfrage schlägt ihn nur vor, wenn der Titel ihn als Schulstufe nennt
  („Klasse 7“, „Klassen 7–10“), nicht aus „Band 2“ oder „Green Line 5“. Bleiben beide Felder leer,
  ist der Jahrgang unbekannt: Der Titel liegt in keiner Inventur nach Klasse und steht im Portal
  unter keinem Jahrgang. Nur eines von beiden lässt sich nicht speichern.
- **Titel ohne Exemplar** stehen in keinem Katalog, keiner Trefferliste und nicht unter
  _Mein Portal → Schulbücher_; ein bestelltes Exemplar zählt schon.
- **Signatur:** Das Feld zeigt neben dem Vorschlag bis zu zwei Cover. Gewählt kommen die ersten drei
  Buchstaben des Nachnamens dazu („Kri / Bie“), bei einem Buch ohne Autor die des Titels ohne
  Artikel am Anfang; das Feld bleibt änderbar (§13).

---

## Druck-Center

- Das **Signatur-Etikett** für den Buchrücken ist ein Aufdruck, kein eigenes Format: Unter
  _Aufdruck_ „Signatur für den Buchrücken“ wählen, dazu den Bogen wie für die Barcodes. Regaladresse
  und Kürzel stehen mittig, jede Zeile in ihrer Hälfte des Etiketts, damit sie beim Umkleben auf dem
  Rücken liegen. Die _Schriftgröße der Signatur_ ist einstellbar (8 bis 48 pt, vorgegeben 14 pt);
  passt eine Zeile nicht aufs Etikett, steht sie kleiner. Es nimmt kein Exemplar von _Fehlende
  Etiketten_. Das große Lernmittel-Etikett trägt eine Ausleihtabelle.
- Für viele Bücher auf einmal wählt man im ersten Schritt _Ganzes Fach_ (alle Bücher des Fachs, in
  der Reihenfolge im Regal) oder einen _Nummernbereich_ (alle von der ersten bis zur letzten
  Nummer, etwa B-00100 bis B-00250 oder die Mediennummern aus der bisherigen Bibliothekssoftware). Die Nummern lassen sich
  tippen oder vom ersten und letzten Buch scannen. Ausgesonderte und noch bestellte Bücher fehlen;
  mehr als 5000 auf einmal gehen nicht.
- Die _Startposition_ rückt nach jedem Druck auf das nächste freie Feld des Bogens, auch nach
  Schüler-Etiketten auf demselben Bogen; der Stand liegt am Server, jeder Arbeitsplatz sieht ihn.
  Für einen neuen Bogen 1 eintragen. Die Schriftgröße der Signatur merkt sich das Programm je Bogen.
- _Aufdruck_ „Strichcode und Signatur“ oder „QR-Code und Signatur“ druckt beides in einem Gang: je
  Exemplar erst das Code-Etikett, im Feld dahinter die Signatur. Ein Titel ohne Signatur hält den
  Druck mit einer Meldung an.
  Die Vorschau ist das Druck-PDF selbst („Bogen 1 von 3 · 68 Etiketten“) (§9).
- Gedruckt wird über den Druckdialog des Browsers. Der Kartendrucker heißt dort unter Windows „XPS
  Card Printer“ (Datacard); „Microsoft XPS Document Writer“ schreibt nur eine Datei.

---

## Schuljahreswechsel (LMF-Plan)

- Je Art gibt es einen Plan pro Schuljahr. Die Eingangsjahrgänge der Bücherausgabe sind
  vorbelegt mit „5, 7“ (_Einstellungen → Ausleihe & Fristen_).
- **Entwurf:** auf jedem PC gleich, aber ohne Fristen. _Als PDF_ im Planer enthält den Entwurf, das
  Blatt für die Schulleitung. Ein Plan, der vorbei ist, steht nicht mehr darauf. Was noch nicht
  gespeichert ist, speichert der Knopf zuerst; bei einem veröffentlichten Plan fragt er vorher, weil
  dort jede Speicherung sofort gilt.
- **Das PDF ist immer ein Blatt.** Bei vielen Terminen rückt es enger zusammen und stellt Rückgabe und
  Ausgabe in zwei Spalten nebeneinander; weggelassen wird nie etwas.
- **Zeitraum:** Der Büchertausch endet in der 4. Stunde des letzten Tags, die Bücherausgabe beginnt
  in der 2. Stunde des ersten (beides vorbelegt).
- **Noch nicht im Plan:** Wer eine Klasse woanders haben will, zieht den Chip auf eine Zeile.
- Das Kollegium sieht in _Mein Portal → LMF-Plan_ nur den veröffentlichten Plan, der als nächster
  dran ist; sonst steht dort „Der nächste Plan folgt“. Die Spalte „Besonderheiten“ liest das ganze
  Kollegium, und das PDF wird weitergegeben: „Restbücher aus 9R2“ ist richtig, ein Name nicht.

---

## Leserdatei

- **Sortieren:** Ein Klick auf Name, Klasse, Geliehene Bücher oder Status ordnet die Liste, ein
  zweiter Klick dreht um. Geordnet werden Kollegium und Schüler gemeinsam; bei „Klasse“ steht
  das Kollegium am Ende, ohne Klick oben. „Status“ zeigt zuerst Überfällige, dann Gesperrte.
- **Art:** Sie entscheidet keine Rechte; für jede Art außer Schüler gilt dasselbe wie fürs
  Kollegium. Ein Fachbereich ist ein Sammelkonto der Kollegen des Fachs. Das Kollegium entsteht auch
  von selbst, sobald sich jemand über „Mein Portal“ anmeldet; wer mit der Schul-E-Mail angelegt
  wurde, steht danach nicht doppelt da.
- **Leser anlegen:** Freigeschaltet wird der Zugang zu „Mein Portal“ nur, wenn man auch _Benutzer &
  Rechte_ darf; sonst entsteht eine Zugangsanfrage.
- **DSGVO-Auskunft:** Über einen Kollegen nennt sie auch sein Zugangskonto, seine Wünsche und
  Reservierungen, seine Klassenleitungen und die Vorgänge, die er bearbeitet hat, ohne Angaben zu
  anderen Personen. Ein frei getippter Grund steht darin, wie er gespeichert ist. Die Auskunft über
  jemanden mit Zugang erstellt nur, wer auch _Benutzer & Rechte verwalten_ darf.
- Alle Blätter der Akte gehen in einem neuen Tab auf; gedruckt und gespeichert wird dort, in den
  Ordner „Downloads“ kommt nichts von selbst.
- **Ausweis:** Auf der Karte steht _Schülerausweis_, _Lehrerausweis_ (Lehrkraft und LiV) oder
  _Leserausweis_ (die übrigen). Eine Gültigkeit trägt nur der Schülerausweis: im Hauptschulzweig bis
  Ende Klasse 9, sonst bis Ende 10, ab Klasse 11 bis Ende 13. Neue Nummern beginnen mit `A-`, ältere
  Karten mit `S-` oder `L-` bleiben gültig; eine `A-`-Nummer vergibt das Programm nur einmal. Lässt
  sich das Ausweis-Design nicht laden, druckt das Programm nicht (_Nicht gedruckt, das Ausweis-Design
  ist nicht geladen_); der nächste Klick versucht es erneut.
- **Gerät verloren:** Taucht es wieder auf, holt _Wieder freigeben_ (Medienkatalog → Geräte) es in
  den Schrank zurück, und die Forderung ist storniert.
- **0 € im Verlust:** Keine Forderung, gebucht wird nur der Bestand (FACHKONZEPT §14). So trägt die
  Schule einen Verlust; eine Forderung über 0 € gibt es nicht.
- **Gesucht:** Eine zweite Meldung ersetzt die Notiz, der Tag der ersten bleibt. Gemahnt wird das Buch
  nicht, und auf Kontoauszug, Quittung und Ausleiher-Liste steht „gesucht seit …“ statt „überfällig“;
  die Hinweise an der Theke zählen es als überfällig aber weiter mit (§2.2). Die Notiz geht mit dem
  Leser, wie seine Lesehistorie.
- **Ehemalige:** Im Mahnwesen steht ein Ehemaliger, sobald eine Frist abgelaufen ist; läuft sie noch
  (Mehrjahresband), in der Akte das Rückgabedatum auf gestern setzen. Das heutige Datum gilt bis
  Mitternacht, dann steht er erst morgen dort.
- **Kollegen, die gehen:** _Als ehemalig markieren_ in der Akte stellt sie unter „Ehemalige“, und
  anmelden können sie sich nicht mehr. Ihre Bücher bleiben eingetragen; von selbst verschwindet ihr
  Eintrag nicht, er wird gelöscht, wenn alles zurück ist. _Wieder aktiv setzen_ öffnet den Zugang nur,
  wenn ihn das Markieren geschlossen hat. Mit Zugang geht beides nur mit _Benutzer & Rechte_.
- **Eine Klassenleitung geht:** Ist sie als ehemalig markiert, hat ihre Klasse keine mehr. Mahnliste
  und Kontoauszüge gehen für sie nicht per Mail hinaus, und die Betriebsbereitschaft nennt sie, bis unter
  _Einstellungen → Klassenleitungen_ jemand anderes steht. _Wieder aktiv setzen_ gibt der Person die
  Klasse zurück, solange dort niemand anderes steht. Erkannt wird sie an der Adresse ihres Zugangs: Ist
  für die Klasse eine andere Adresse derselben Person eingetragen, geht die Mahnliste weiter dorthin.
  Die Adresse ihres Zugangs nimmt auch die _Alternative Empfänger-E-Mail_ im Versandfenster nicht an.
- **Löschen:** Mit einem Kollegen fällt sein Zugang zu „Mein Portal“ (dann nur mit _Benutzer &
  Rechte_, ein Admin-Konto nur durch einen Admin). Ein Ehemaliger lässt sich kürzer als 180 Tage
  wiederherstellen, wenn seine Karenzzeit früher endet (§8).
- **Zusammenführen:** Schüler und Kollegen lassen sich nicht miteinander verschmelzen. **Wurde für den
  aufgelösten Datensatz schon ein Ausweis gedruckt, diese Karte einziehen:** Ihre Nummer findet danach
  niemanden mehr ([LUSD.md](LUSD.md) §5).

---

## Mahnwesen

- Die Liste zeigt zuerst die 50 am längsten Überfälligen, _Mehr laden_ die nächsten; das Häkchen über
  der Liste und _Liste drucken_ umfassen alle Treffer.
- **Sortieren:** Ein Klick auf einen Spaltenkopf ordnet die ganze Liste, auch unter _Schadensersatz_;
  ein zweiter Klick dreht um. „Schüler“ ordnet nach dem Nachnamen, „Status“ und „Stand“ zeigen zuerst,
  was am dringendsten ist. Die Forderungen ohne Bescheid bleiben über den Bescheiden.
- **Mahnbriefe** gehen ins Fensterkuvert, mit dem Text der Vorlage (_Einstellungen → Mail_). Wer 18
  oder älter ist, bekommt den Brief mit der Vorlage „Mahnbrief an volljährige Schüler“; ohne
  Geburtsdatum gilt ein Schüler als minderjährig. Fehlt die Anschrift, steht das im Adressfeld, und
  der Brief geht über das Kind. Auf den Brief kommt nur ein Buch, dessen Frist abgelaufen ist. Die
  Liste zeigt je Kind, wie oft und wann zuletzt gemahnt wurde („2× gemahnt, zuletzt 26.09.2026“); an
  die Zahl knüpft das Programm nichts.
- **Mail an die Klassenleitungen:** Sie zählt nicht als Mahnung. Nimmt der Mailserver die Mail an
  eine Klassenleitung nicht an, nennt die Rückmeldung die Klasse, und die übrigen bekommen ihre Mail;
  das gilt auch für die Kontoauszüge der Abgänger. Ehemalige stehen unter „Ehemalige“ statt unter
  ihrer früheren Klasse; an eine Klassenleitung geht für sie nichts, den Mahnbrief bekommen sie über
  die Auswahl. Zum neuen Schuljahr rücken die Klassenleitungen eine Stufe hoch, mit der Versetzung wie
  mit dem LUSD-Import, außer von 6 nach 7 und von 10 in die Oberstufe, wo die Klassen neu gebildet
  werden. Nennt die LUSD-Datei die Klassenleitungen, trägt der Import sie ein, auch die der
  Oberstufe ([LUSD.md](LUSD.md) §6). Bekommt eine Lehrkraft unter _Benutzer & Rechte_ eine andere
  Adresse, gehen die Mails ihrer Klassen dorthin.
- **Schadensersatz:** Erledigte Briefe stehen nur noch in der Akte. _Bescheid erstellen_ braucht keine
  Verlustmeldung vorher; es vergibt die Referenznummer (nie zweimal), setzt die Frist und öffnet den
  Brief, alles oder nichts.
- **Kommt ein abgerechnetes Buch doch zurück,** storniert auch _Gefunden_ im Fehlbestandsbericht der
  Inventur die Forderung. Liegt der Bescheid schon bei der Schulaufsicht (_Übergeben_), bleibt die
  Forderung offen, und der Hinweis sagt, die Aufsicht unverzüglich zu informieren.

---

## Abgänger

Abgänger sind die Abschlussklassen des laufenden Schuljahres (9H und das freiwillige 10H, 10R, 13).
Sie leihen bis zuletzt aus. Mit der gewählten Klasse und der
Suche lässt sich ein einzelner Kontoauszug nachdrucken. Eine Klasse, die mit keinem Jahrgang von 1
bis 13 beginnt (14A, eine Buchnummer im Feld Klasse, die Einführungsphase ET1 bis ET3), bleibt bei
„Klassen von Hand hochzählen“ stehen; die Vorschau dort nennt sie.

Ein Schüler, der die Schule **verlassen** hat, bleibt bis zum Ende der **Karenzzeit** (Vorgabe 90 Tage, ab Abgang
oder letzter Rückgabe, was später ist) gesperrt erhalten, damit sich eine falsche Zuordnung
reparieren lässt, und wird dann anonymisiert. Bleibt etwas dauerhaft offen, meldet die
Betriebsbereitschaft nach einem Jahr „Ehemalige mit offenen Vorgängen“: Buch als Verlust melden,
Forderung bezahlt oder storniert buchen, danach löscht das System von selbst (§8,
[LUSD.md](LUSD.md) §4).

---

## Bestellwesen

- **Töpfe:** Eine Spende läuft beim Händler wie die Schülerbücherei, mit deren Kundennummer und der
  Rechnung an die Schule; Anschreiben und Mail sagen „Spende“ (§7).
- **Bestellbedarf:** Hat nur ein Zweig oder Wahlfach das Buch, zählt derselbe Anteil der Kinder; eine
  Reserve gibt es nicht. Ein neues Lehrwerk erscheint erst nach seiner ersten Ausgabe. Zusammengefasste
  Auflagen stehen einmal da, mit der neuesten Auflage für den Warenkorb und der Aufschlüsselung
  darunter. Was _N hinzufügen_ in die Bestellung legt, trägt dort die Marke _Bestellbedarf N_. _Neue
  Auflage bestellen_ führt die neue Auflage als Lernmittel. Das Kästchen _Mehrjahresband_ kommt nicht
  aus der bisherigen Bibliothekssoftware; bis es gesetzt ist, fehlt ein solcher Band in der Rechnung der Jahre vor seiner Frist.
- **Schlagworte bei der Bestellung:** _Vorschläge aus der DNB_ sind Wörter, die es in der Liste schon
  gibt, _Neue Schlagworte aus der DNB_ kommen aus der Normdatei. Bei einem Titel aus dem eigenen
  Bestand ohne Schlagworte kommen die Vorschläge von selbst.
- **Kommt die Bestellmail nicht an,** ist die Bestellung trotzdem gespeichert. _Auf anderem Weg
  bestellt_ gibt es nur ohne Bestätigungs-Link; mit Link wird die Zusage nachgetragen.
- **Preis laut Rechnung:** Der neue Preis gilt für die Exemplare aus der Bestellung und die Summe und
  steht im Protokoll.
- **Zehn- oder dreizehnstellige ISBN** sind dieselbe Nummer: Das Programm speichert eine zehnstellige
  mit richtiger Prüfziffer dreizehnstellig und findet den Titel über beide Längen. Eine mit falscher
  Prüfziffer bleibt, wie sie ist, denn umgerechnet führte sie auf ein anderes Buch.

---

## Inventur

- Was während der Inventur an der Theke war oder neu dazukam, erwartet der Abschluss nicht. Ist ein
  verliehenes Buch im Regal reserviert, sagt der Scan „ins Abholfach legen“.
- Wie an der Theke zählt ein Scan auch nach einem Klick neben das Feld. Trifft er die Rückfrage vor dem
  Abschluss, bleibt sie offen, und eine Meldung sagt, dass das Buch nicht gezählt ist.
- _Verwerfen_ bucht nichts; der Bereich gilt dann nicht als geprüft (§6).
- Laufen zwei Inventuren zugleich, etwa für die Jahrgänge 5 und 6, reicht für ein Buch, das zu beiden
  gehört, ein Scan in einer von ihnen; die zuerst abgeschlossene lässt sich deshalb erst löschen, wenn
  auch die andere abgeschlossen ist.

---

## Berichte

- Das **Zugangsbuch** nennt Eingangsdatum, Titel, Anzahl, Barcodes und Lieferant, das
  **Abgangsbuch** Datum, Titel, Signatur, Grund, Anzahl und Barcodes. Die Schulhalbjahre wechseln am
  15.3. und 15.9. Land, Schulträger und Spende stehen getrennt. Stückzahl und Ausdruck umfassen immer
  alle Zeilen, nicht nur die geladenen, und alle Barcodes, auch wo der Bildschirm nur die ersten zeigt
  („Alle … anzeigen“). Ist ein Topf gewählt, druckt „Ausdrucken“ nur ihn.
- Ein bestelltes Buch erscheint im Zugangsbuch erst nach dem Einbuchen im Wareneingang, mit dem Tag
  der Lieferung. Gelöschte Bücher bleiben in beiden Büchern, ein abgehefteter Ausdruck stimmt also
  auch danach. Was nicht auf dem Blatt steht, nennt es als Zahl darunter. Bücher ohne Bestellung und
  ohne Eigentumsangabe stehen im Zugangsbuch unter „ohne Zuordnung“, weil nicht belegt ist, aus
  welchem Geld sie bezahlt wurden (§13).
- Der **Schulbuch-Bestand** gilt für den Tag, an dem man ihn öffnet; einen früheren Stand gibt es nicht.
  Gedruckt wird er am 15.3. und 15.9. oder kurz danach. Die Aussonderungen darunter beginnen mit dem
  Halbjahr zum nächsten Stichtag, nach einem verspäteten Ausdruck fehlt also nichts (§13).
- Die **Bestellberichte** stehen in Blöcken je Topf mit eigener Summe und der Gesamtsumme darunter.
  Mit Preisen nennt jede Zeile Einzelpreis, Nachlass und den Betrag danach; zusammen ergeben die
  Zeilen die Summe der Bestellung. Ohne Preise im Bestellwesen zählen die Blätter Exemplare statt
  Euro. (§7)
- Die **Statistiken** sind der letzte Reiter. Überfällige Geräte stehen im Mahnwesen, nicht in der
  Verteilung nach Dauer. Ein **Ladenhüter** hat ein Exemplar im Bestand und keine offene Ausleihe.
  Auf der Karte stehen acht; alle stehen in der Titel-Verwaltung, sobald sie nach „Zuletzt geliehen“
  geordnet ist.
  Ein bestelltes Buch zählt erst zum Bestand, wenn es eingetroffen ist. (§11)
- **Jahresstatistik drucken** setzt ein Kalenderjahr neben das davor auf ein Blatt: Bestand, Zugänge,
  Abgänge, Ausleihen und, mit Preisen im Bestellwesen, die Ausgaben je Topf. „Gesamtbestand“ auf der
  Seite zählt auch die ausgesonderten Exemplare, „Exemplare im Bestand“ auf dem Blatt nur die
  vorhandenen. Ein späterer Druck desselben Jahres kann andere Zahlen nennen: Ein gelöschtes Buch
  nimmt seine Ausleihen mit, ein ausgesondertes und wiedergefundenes zählt nicht mehr als Abgang, und
  wechselt ein Titel zwischen Bibliothek und Lernmittel, wechseln seine Zahlen in allen Jahren mit. (§11)
- Die gestrichelte Linie im Monatsverlauf zählt die Ausleihen desselben Monats ein Jahr davor, die
  übernommenen früheren Ausleihen eingeschlossen. Unter **Fächer** stehen je Fach die Exemplare im
  Bestand, ihr durchschnittliches Alter ab dem Erscheinungsjahr, die Ausleihen im gewählten Zeitraum
  und die Ausleihen je Exemplar. Die Ausleihen eines
  ausgesonderten Exemplars zählen weiter, das Exemplar selbst nicht mehr; ein Fach ohne Exemplar im
  Bestand hat deshalb Ausleihen, aber keine Quote. Ein Klick auf ein Fach zeigt seine Titel mit
  Exemplaren und Ausleihen, die meistgeliehenen zuerst, auch die nie geliehenen; zusammen ergeben sie
  die Zahlen der Zeile. Das Druckersymbol neben „Fächer“ druckt die Tabelle in ihrer Ordnung, „Liste
  drucken“ auf der Seite eines Fachs alle Titel, auch die unter „Mehr laden“.

---

## System-Logs

Die Protokolle werden 24 Monate aufbewahrt (einstellbar). Die **Theken-Auskunft** (Recht
`audit_details`, ab Werk Admin und Leitung) findet ein Buch auch, wenn man sein altes Etikett
scannt oder die Nummer darauf abtippt, und nennt dann auch die Ausleihen aus der bisherigen
Bibliothekssoftware. Nach einer DSGVO-Tilgung nennt sie keine Person mehr. (§10)

---

## Systematik & Schlagworte

Im Alltag braucht man die drei Listen kaum: Eine neue Signatur entsteht im Feld am Buch oder bei der
Bestellung, ein Schlagwort beim Eintragen. (§13)

- **Signaturen:** Trägt ein Buch eine zweiteilige Aufschrift („LMF Deu 7 / Bie“), gehört es zum Teil
  vor dem Schrägstrich. Die Namen kommen aus der bisherigen Bibliothekssoftware mit.
- **Fächer:** Inventur und Statistik filtern danach; die Statistik zählt je Fach Bestand und Ausleihen.
- **Schlagworte:** Die Suche zeigt höchstens 200 Treffer und nennt, wie viele es sind.

---

## Benutzer & Rechte

- **Vier Rollen: Admin, Leitung, Mitarbeit, Helfer.** Helfer sehen die Theke ohne Leserakten und
  lesend den Bestand (Medienkatalog, Klassensätze, unter Berichte die drei Nachweise), Mitarbeitende den
  Thekenbetrieb, Admins alles. Die Leitung darf alles außer Benutzer & Rechte, dem
  Verwaltungsprotokoll und den Rechten der Einstellungen; unter _Einstellungen_ bedient sie LUSD & Versetzung, Datenverwaltung,
  LMF-Aktionen und Lieferanten. Der Grund: Wer Konten ändert, ändert
  E-Mail-Adressen, und die Adresse ist die Anmeldung. **Kollegium steht nicht in der Matrix:** Es ist
  der Ausgangszustand jeder Lehrkraft, die sich über „Mein Portal“ selbst anmeldet und freigeschaltet
  wird; wer mehr können soll, bekommt eine der vier Rollen (§12).
- **Ein Recht steht für eine Aufgabe.** Ansehen, Ändern, Löschen und Verschicken lassen sich einzeln
  vergeben. Bringt ein Update ein neues Recht, bekommt es jede Rolle, die die Aufgabe schon durfte:
  Niemand verliert oder gewinnt etwas, bis ein Admin ein Häkchen ändert.
- **Mahnwesen und Forderungen:** _Mahnwesen anzeigen_ (Liste sehen und drucken), _Mahnungen versenden_,
  _Bescheide erstellen_, _Forderungen verwalten_ (bezahlt, storniert) und _Ausleihen verlängern und
  Fristen ändern_. So meldet jemand einen Schaden, ohne eine Forderung erlassen zu können.
- **Bestand:** _Titel bearbeiten_ ändert die Angaben eines Buchs, _Exemplare bearbeiten_ Barcode,
  Zustand, Signatur, Standort und Eigentum der einzelnen Bücher. Löschen ist getrennt: _Titel löschen_,
  _Exemplare löschen_, _Titel zusammenführen_, _Verluste endgültig löschen_. Eine Grenze bleibt: In der
  Titelmaske stehen auch die Zahl der Exemplare und ihr Standort; wer die Zahl senkt, sondert Bücher
  aus, und ein neuer Standort gilt für alle.
- **Versetzung, DSGVO-Auskunft und endgültiges Löschen sind eigene Rechte:** _Versetzung durchführen_,
  _DSGVO-Auskunft geben_ und _Leser endgültig löschen_ (dazu gehört, Ehemalige mit offenen Büchern
  ohne Forderung auszubuchen). Ab Werk haben sie Admin und Leitung; wer dem Sekretariat die
  Versetzung gibt, gibt ihm damit weder das endgültige Löschen noch die Auskunft über jeden Leser.
- **Die Einstellungen:** _Schule und Ausleihregeln einstellen_ (Schule, Ausleihe & Fristen, Mahnwesen,
  Bestellwesen, Schadensersatz, Sommerferien), _Ausweis-Design bearbeiten_, _Klassenleitungen
  eintragen_, _Technik einstellen_ (Datenschutz & Sitzung, Erreichbarkeit & Alarme, Postausgang,
  Adressen aus dem Webmail, Sicherung), _Mail-Vorlagen bearbeiten_, _Systemzustand ansehen_
  (Betriebsbereitschaft, Fehler im Log) und _Daten aus der bisherigen Bibliothekssoftware übernehmen_. Ab Werk hat sie nur der
  Admin; wer dem Sekretariat die Klassenleitungen gibt, gibt ihm damit weder Mailserver noch
  Löschfristen.
- **Sperren, Hinweise und Schäden:** _Ausleihsperre setzen und aufheben_ (in der Akte und im Fenster
  der Theke), _Hinweise an der Theke übergehen_ (einmalig, für diese eine Ausleihe) und _Schaden
  melden_ („Verlust oder Schaden melden“). _Leser bearbeiten_ ändert Stammdaten und Abgangsjahr und
  markiert Kollegen als ehemalig; wer eine Adresse korrigieren darf, hebt damit keine Sperre auf.
- **Bestellungen:** _Bestellungen verwalten_ legt Bestellungen an und bestätigt sie, ändert den Preis
  laut Rechnung und verschickt die Bestellmail. _Lieferungen einbuchen_ („Einbuchen“ im Wareneingang)
  und _Lieferanten verwalten_ sind eigene Rechte; wer nur das Paket auspackt, bucht ein, ohne bei
  Händlern zu bestellen.
- **Anfragen:** _Für Schüler zurücklegen_ und _Zurück ins Regal_ hängen an _Reservierungen verwalten_, die
  Klassensätze an _Klassensätze bereitstellen_, die Meldungen an _Meldungen erledigen_. Wer nur eines davon
  hat, sieht unter _Anfragen_ nur diesen Reiter; _Bestellungen anzeigen_ öffnet keinen davon.
- Die LDAP-Kennung eines Admin-Kontos ändert nur ein Admin, das eigene Anmeldeverfahren nur eine andere
  Person mit Administratorrechten.
- Verlässt jemand die Schule, wird die Person in der _Leserdatei_ als ehemalig markiert; damit ist ihr
  Konto inaktiv. Hier lässt es sich erst wieder aktiv setzen, wenn sie es auch dort ist.

---

## Einstellungen

- **Lieferanten:** Es gibt höchstens einen Hauptlieferanten.
- **Schadensersatz:** _Immer mit dem Einkaufspreis rechnen_ aus heißt der heutige Listenpreis (so
  verlangt es die Arbeitshilfe), an heißt der Preis, den die Schule damals bezahlt hat.
- **Datenverwaltung:** Der Listenimport legt Titel samt Exemplaren mit B-Nummern an, in der Reihenfolge
  der Liste und höchstens 5.000 je Titel und 200.000 je Liste; ein zweiter Klick mit derselben Datei legt
  nichts doppelt an. Eine Zeile ohne ISBN legt er nicht an und zählt sie als fehlgeschlagen.
- **Sicherung:** Vorgabe ist aus, weil der Server der Schule selbst gesichert wird. An heißt
  verschlüsselte Nachtsicherung mit wöchentlicher Probe; aus heißt, ältere Stände werden nach der
  Aufbewahrung gelöscht.
- **Fehler im Log** zeigt auch einen Absturz des Servers (§15).

---

## Mein Portal (Kollegium)

- **Reservieren & Melden:** Die Suche findet auch bestellte, noch nicht eingetroffene Bücher („N
  bestellt“), höchstens 50 Treffer, die Gesamtzahl steht darüber. Vorn steht, wessen Titel mit den
  getippten Wörtern beginnt, wie an der Ausleihe. Unter „Keine Titel gefunden“ ist im
  Formular von „Problem melden“ das Gesuchte schon eingetragen.
- **Erledigtes verschwindet von selbst:** Bereitgestellte Klassensätze und erledigte Meldungen stehen noch
  30 Tage da (_Einstellungen → Datenschutz & Sitzung → Erledigte Anliegen anzeigen_; bei 0, bis sie gelöscht
  sind). Gelöscht werden sie erst nach _Erledigte Anliegen aufbewahren_. Offenes bleibt stehen.
- **Deine Ausleihen:** dieselbe Liste wie in der Leserakte der Person. Fehlt dort ein Buch, ist es auf
  einen anderen Eintrag ausgeliehen: Steht die Person zweimal in der Leserdatei, kommt es mit dem
  Zusammenführen dazu (_Leserdatei → Vielleicht doppelt_); was auf einen Fachbereich ausgeliehen ist,
  steht nur bei ihm.
- **Schulbücher:** Gezählt wird nur, was als Lernmittel geführt ist; zusammengefasste Auflagen sind eine
  Zeile. Ein Buch, das nur bestellt ist, steht mit da und trägt „30 bestellt“ statt des Bestands,
  ebenso ein Fach, von dem noch nichts da ist. Im PDF steht „30 bestellt“ unter dem Titel, auch wenn
  schon Exemplare da sind. Den **Schulzweig** pflegt die Bibliothek am Buch: Leer heißt „gilt für
  alle Zweige“, solche Bücher erscheinen unter jedem Zweig-Filter; die bisherige Bibliothekssoftware
  hat ihn nicht mitgeliefert. Der Kopf des PDF nennt den Ausschnitt. Ein Coverbild von außerhalb
  erscheint im PDF nicht, gedruckt wird nur, was auf dem Server liegt.

---

## Darstellung

Solange niemand _Dunkles Design_ schaltet, folgt das Programm dem Rechner (so, wie Windows oder macOS
eingestellt ist). Ausdrucke, die Etiketten-Vorschau und die Ausweiskarte im Designer bleiben hell,
weil sie Papier zeigen.

**Blätter und Listen** gehen als PDF in einem neuen Tab auf; gedruckt und gespeichert wird dort. Oben
stehen Name und Anschrift der Schule (_Einstellungen → Schule_), unten die Seitenzahl; ohne Namen steht
dort „Schulbibliothek“. Die Mails an Klassenleitungen und Händler enden mit demselben Namen, und bei
jeder Mail steht er im Postfach als Absender.

**Tabellen ordnen:** Ein Klick auf einen Spaltenkopf ordnet die Tabelle nach dieser Spalte, ein
zweiter dreht die Reihenfolge um; der Pfeil am Kopf zeigt, wonach sie steht. Ohne Pfeil gilt die
Reihenfolge der Seite, etwa die dringendsten zuerst. Ausweisnummer, Barcode und ISBN ordnen nicht, sie
findet die Suche. Im Zugangs- und Abgangsbuch ordnet nur das Datum, auf- oder absteigend, und bei den
Büchern einer Signatur ordnen Signatur, Titel und Autor, nicht die beiden Zahlen. Wo die
Reihenfolge selbst die Sache ist (Reservierungen, LMF-Plan, Protokolle), ordnet kein Kopf. Ausdrucke
behalten ihre eigene Ordnung: das Buch die seine, der Fehlbestand die Signatur. Die fehlenden
Etiketten kommen in der Reihenfolge der Liste auf den Bogen, ebenso Ausweise als Karten; Etiketten
aus der Leserdatei bleiben in der gewohnten Reihenfolge: Kollegium, Klasse, Name.

---

## Bedienung ohne Maus

Geprüft ist die Tastatur an den Stellen, die das Browser-Gate misst (§19). **Escape** gibt den Fokus
an die Stelle zurück, von der er kam. In Listen öffnet der **Name** (Schüler) beziehungsweise der
**Titel** (Buch, Reiter Signaturen) die Akte; in einem Textfeld markiert Strg+A weiter den Text. Wer im
Betriebssystem „Bewegung reduzieren“ eingestellt hat, sieht keine Ein- und Ausblendungen. Meldungen
am unteren Rand bleiben auch stehen, solange der Fokus darauf liegt. An der Theke hält das Scanfeld
den Fokus — das ist gewollt, der Scanner tippt blind. Steht der Sperr-Dialog („Ausleihe
blockiert“), bleibt er bei einem weiteren Scan stehen; gebucht wird nichts, und der Fehlerton kommt. Ein
Durchgang mit einem Screenreader hat nicht stattgefunden.

---

## Wenn etwas nicht geht

- **„Eine neue Fassung des Programms ist eingespielt“:** Erst abschließen, was offen ist (eine
  Ausleihe, eine Maske mit Eingaben), dann einmal _Neu laden_ klicken. Ein Rechner, der nach dem
  Update eingeschaltet wird, startet gleich mit der neuen Fassung.
- **Scanner tippt ß statt Bindestrich** (im Editor erscheint „Sß10001“ statt „S-10001“): Er steht
  auf amerikanischer Tastatur. Umgestellt wird er nach seiner Anleitung oder mit Hilfe des
  Herstellers. Bei Datalogic zum Beispiel auf den Seiten 17 und 18 der
  [Kurzanleitung von Datalogic](https://www.datalogic.com/upload/marketlit/manuals/quickscan/820072414.pdf#page=25)
  (QuickScan QM21X1, „Quick Reference Guide“, PDF) nacheinander _ENTER/EXIT PROGRAMMING MODE_,
  _Country Mode = Germany_ und noch einmal _ENTER/EXIT PROGRAMMING MODE_ scannen; geklappt hat es,
  wenn er einen hohen und vier tiefe Töne gibt und neu startet. Die Einstellung liegt im Scanner,
  nicht am Rechner; das Programm liest den Bindestrich auch vorher, andere Programme am Rechner erst
  danach. Ausdrucken für den eigenen Betrieb erlaubt die Anleitung in ihrem Impressum; ins Programm
  kommt sie nur als Link, weil sein Code öffentlich ist.
- **Ein Kind liest „nur an der Theke verlängerbar“:** Es ist ein Gerät, das Buch ist als gesucht gemeldet
  oder das Kind gesperrt; das Schülerkonto nennt den Grund nicht. Er steht in der Leserakte. (§16.4)
- **Ein Kind kommt nicht in sein Schülerkonto** („wir finden dich nicht eindeutig in der Leserdatei“):
  Name und Klasse müssen in der Leserdatei stehen wie im Schulportal; ein zweiter Vorname darf auf
  einer Seite fehlen. Nach den Sommerferien trifft es Kinder, die in einen anderen Zug oder in die
  Oberstufe gewechselt sind, bis zum LUSD-Import. Zwei Kinder mit demselben Namen in derselben Klasse oder
  im selben Zug des Nachbarjahrgangs kommen beide nicht hinein. Steht dort „Benutzername oder Passwort
  stimmt nicht“, gelten die Zugangsdaten vom Schulportal, die Bibliothek kann sie nicht ändern; ein
  Passwort, das noch nie geändert oder an einem Schulrechner benutzt wurde, kennt mancher
  Verzeichnisdienst für andere Programme noch nicht.
- **Netz weg:** Die Theke bleibt bedienbar und sperrt sich nicht. Namen suchen geht nicht, weil auf dem
  Theken-Rechner keine Personendaten stehen.
