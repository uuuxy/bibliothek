# Offene Arbeit

Stand: 27.11.2026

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

- [x] Verlorenes Gerät: „Verlust oder Schaden melden“ auch an der Gerätezeile der Leserakte. (5.202)
- [ ] Drei Dialoge sperren ihren Knopf bei leerem oder falschem Feld, statt beim Klick am Feld zu
  sagen, was fehlt: Schaden melden, jeder `ui/EingabeDialog`, der Bescheid. Entschieden: Fehler am
  Feld wie bei „Titel anlegen“; bauen. (5.203)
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
- [ ] Firefox: Die scrollbare Liste auf „Signaturen“ bekommt beim Tabben den Fokusring von
  Firefox statt des M3-Rings; nur auf Auftrag, vorher Bild. (5.204)
- [ ] Mahnbrief bei volljährigen Schülern: Er geht an „Eltern von …“, Bescheid und
  Ersatzforderung sprechen Volljährige selbst an. Entschieden: der Mahnbrief ebenso; bauen.
  (5.205)
- [ ] Suche an der Theke: nach dem letzten Tastendruck 150 statt 300 ms warten.
  Entschieden; bauen. (5.206)
- [ ] Medienkatalog: die Titelliste schlanker und nicht bei jedem Wechsel zwischen „Suche &
  Filter“ und „Titel-Verwaltung“ neu laden; entscheiden, ob. (5.207)
- [ ] Cover-Abgleich: eine ISBN, die kein Dienst kennt, nicht bei jedem Lauf neu fragen; am
  Testserver dieselben 693 Titel viermal am Tag. Entschieden: als `NOT_FOUND` vermerken; bauen.
  (5.209)
- [ ] Gedankenstrich in PDF, Mail und Protokoll des Servers: dieselbe Regel wie in
  Oberfläche und Meldungen. Entschieden; bauen. (5.210)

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

### 5.182 Adressabgleich mit dem Webmail einrichten

Konten aus Altsoftware tragen eine Platzhalter-Adresse (`…@altsoftware.invalid`); die Mails aus Mein
Portal an sie kommen nie an. Der Abgleich (ARCHITEKTUR 8.10, Einstellungen → Mail) trägt die
Adresse der Schule aus dem globalen Adressbuch ein, über das Kürzel oder den Namen.

Nächster Schritt: am Testserver und am Schulserver den Zugang eintragen und „Probelauf“ wählen.
Bleiben viele Konten ohne Treffer, an den Gründen ablesen, welche Schreibweise fehlt; Altsoftware
kennt keine Kürzel, dort zählt nur der Name.

### 5.203 Dialoge: gesperrter Knopf statt Fehlertext am Feld

ARCHITEKTUR, „Felder und Eingabe“: „Ein leeres Pflichtfeld sperrt den Knopf nicht: Der Klick nennt
am Feld, was fehlt“. Drei Dialoge sperren stattdessen: „Melden“ in `SchadenMeldenDialog` bei leerem
Grund und bei fehlendem Betrag, jeder `ui/EingabeDialog` über `gueltig` (darunter „Preis ändern“),
`BescheidDialog` bei fehlendem Betrag, dort mit Fehlertext am Feld. `sweeps.md` nennt dafür keine
Abweichung mit Grund.

Material 3, Dialogs (gelesen über r.jina.ai): „Disable confirming actions until a choice is made.
Dismissive actions are never disabled.“ (Actions; das Bild zeigt eine fehlende Pflicht-Auswahl)
und „Errors about the dialog fields should always appear inline where they occur … Show all errors
on the page at once so people can fix everything before trying again.“ (Error messages); für
Vollbild-Dialoge „Don't disable the confirmation button“. `ui/EingabeDialog` beruft sich auf den
ersten Satz. Was den Knopf heute sperrt (außer dem Senden):

- `SchadenMeldenDialog`, „Melden“: Grund leer, Betrag leer oder keine Zahl.
- `BescheidDialog`, „Bescheid erstellen“: kein Buch gewählt (eine Wahl), ein Betrag unter einem
  Cent (der Fehler steht schon am Feld), keine Frist, fehlende Angaben in den Einstellungen.
- `BestellPreisDialog`, „Preis ändern“: Preis leer, keine Zahl, über 99.999,99 oder unverändert.
- `ExemplarStandortDialog`: kein Standort und nicht „entfernen“.
- `SchlagwortPflegeDialog`: das Wort verletzt eine Regel der Pflege (Hinweis unter dem Feld).
- `LmfPlanFreieTage`: kein Datum. `LmfPlanVorrat`, „In den Plan“: keine Klasse.

Entschieden: Felder nach `verlangt` wie bei „Titel anlegen“ (der Knopf
bleibt bedienbar, der Klick nennt am Feld, was fehlt; `ui/EingabeDialog` gibt den Feldern dafür
`verlangt` mit); gesperrt bleiben nur die fehlende Wahl im Bescheid und die fehlenden Angaben, die
der Dialog nicht beheben kann. Offen dabei: was ein Klick auf „Preis ändern“ bei unverändertem
Preis tut (schließen oder am Feld sagen, dass sich nichts ändert).

### 5.204 Fokusring an scrollbaren Listen in Firefox

Firefox macht einen scrollbaren Bereich von sich aus zum Tab-Halt, auch wenn er Knöpfe enthält;
Chromium tut das nicht. Für ein `ul` ohne `tabindex` greift keine Regel des Fokusrings in
`frontend/src/styles/komponenten.css`, also zeichnet Firefox seinen eigenen Ring ohne Abstand.
Gemessen hat es `frontend/e2e/zustaende.spec.js` in Firefox an der Signaturliste
(`frontend/src/lib/components/signaturen/Signaturen.svelte`, `ul.overflow-y-auto`); die übrigen
Seiten waren ohne Abweichung. Abhilfe wäre eine Regel, die scrollbaren Bereichen den Ring der
Knöpfe gibt; sie ist sichtbar und kommt deshalb nur auf Auftrag.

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

### 5.205 Mahnbrief an Volljährige

`mahnbriefAnschrift` (`internal/pdf/mahnbrief.go`) setzt ins Fensterfeld immer „Eltern von
<Name>“, den Text liefert die Vorlage der Schule. Bescheid und Ersatzforderung wählen die Anrede
nach `repository.sqlVolljaehrig`: Volljährige werden selbst angeschrieben. Bei einem
volljährigen Schüler ginge der Mahnbrief damit an die Eltern, obwohl der Schüler selbst
ausgeliehen hat.

Entschieden: Der Mahnbrief schreibt Volljährige selbst an, wie der Bescheid.
Umfang: die Abfrage der Empfänger um `sqlVolljaehrig` ergänzen, die Anschrift ohne „Eltern von“,
und ein Text, der zu beiden passt, oder eine zweite Vorlage.

### 5.206 Wartezeit der Suche an der Theke

Die Omnibox wartet 300 ms nach dem letzten Tastendruck (`omniboxSuche.svelte.js`), der Katalog ohne
Anmeldung 400 ms (`OpacSuche.svelte`), Mein Portal und die Leserdatei 300 ms. Der Server braucht
für `GET /api/search` seit Migration 186 bei Titeln 3 bis 13 ms (lokal, 13.674 Titel), bei Lesern
an der Schule (rund 1.900) etwa 10 ms. Die Wartezeit ist damit der größte Teil bis zur Trefferliste.

Entschieden: 150 ms an der Theke. Nach dem Bau am Gerät tippen und ansehen, ob die
Liste beim Tippen unruhig wird.

### 5.207 Titelliste des Medienkatalogs

`GET /api/books` (gemessen lokal, 12.672 Titel): 60 ms Hauptabfrage, je 19 ms für Suchwörter und
Standorte (12.672 Kennungen als Parameter), 11 ms Sortieren, 10 ms JSON; 6,2 MB JSON, 0,52 MB über
das Netz. „Suche & Filter“ und „Titel-Verwaltung“ laden die Liste bei jedem Wechsel des Reiters
neu. Mögliche Schritte: die Kennungen als Binärwerte oder beide Nachlader nebeneinander (rund 30 ms),
Felder ohne Nutzen in der Liste weglassen (`stock` gleicht `gesamt`, `erweiterteEigenschaften` und
`schlagworte` sind immer leer), eine Liste für beide Reiter. Die ganze Liste im Browser ist
entschieden (ARCHITEKTUR 11.5).

Empfehlung: keinen Schritt, solange das Öffnen nicht langsam wirkt; der erste Schritt spart rund 30 ms.
Eine Liste für beide Reiter müsste nach jeder Änderung nachgeführt werden, heute zeigt jeder
Wechsel den Stand, auch den von anderen Plätzen. Nächster Schritt: entscheiden, ob und welcher
Schritt.

### 5.209 Cover-Abgleich fragt unbekannte ISBNs bei jedem Lauf

`verarbeiteCover` (`internal/service/cover.go`) setzt `FAILED`, wenn keine Quelle die ISBN kennt,
wie bei einem Ausfall aller Dienste, und `FAILED` kommt beim nächsten Lauf wieder dran (alle sechs
Stunden und nach jedem Neustart). ARCHITEKTUR 11.5 nennt das als bekannte Grenze, und
`TestVerarbeiteCover_SchreibtErgebnisUndStand` verlangt es („kein Dienst kennt die ISBN: FAILED“).
Gemessen im Log des Testservers über drei Tage: jeder Lauf 693 Titel, 0 gefunden, 693
gescheitert, je Lauf knapp sechs Minuten mit bis zu drei Anfragen je Titel an DNB, Google und
OpenLibrary.

Entschieden: „keine Quelle kennt die ISBN“ und eine ISBN, die keine ist, als `NOT_FOUND` vermerken;
`FAILED` nur, wenn keine Quelle erreichbar war. Nächster Schritt: bauen.

### 5.210 Gedankenstrich in den Texten des Servers außerhalb der Meldungen

Oberfläche (5.185) und Meldungen (STIL.md 11) setzen keinen Gedankenstrich; die vier Sätze des
Servers, die in der Oberfläche stehen, sind angeglichen. Für Klammern und Schrägstriche gilt die
Regel schon in PDF, Mail und Protokoll (5.192, 5.194), für den Strich nicht. Ihn tragen noch:
Fußnoten von Zugangs- und Abgangsbuch (`internal/pdf/zugangsbuch.go`, `abgangsbuch.go`), der
Titel des Bestellberichts (`bestellbericht.go`), die Auskunft nach Art. 15
(`internal/auskunft/blatt.go`, `blatt_protokoll.go`), zwei Kontexte im Protokoll
(`bescheid_rueckkehr.go`, `titel_loeschen.go`) und die Alarm-Mail der Betriebsbereitschaft. Die
übrigen Funde sind Log und Startfehler.

Entschieden: Die Regel gilt auch dort. Nächster Schritt: umformulieren wie unter 5.185.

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
