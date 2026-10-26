# Offene Arbeit

Stand: 27.10.2026

Oben der Fahrplan: je Schritt eine Zeile mit Kästchen, in der Reihenfolge der Arbeit. Die Nummer
in Klammern führt zu den Einzelheiten. Einen zweiten Ort für Offenes gibt es nicht; wie die Liste
geführt wird, steht am Ende.

---

## Fahrplan

### Etappe 1: vor dem Echtstart

Der Echtbetrieb beginnt am Schulserver mit einer leeren Datenbank und der Altsoftware-Übernahme
(entschieden am 28.09.2026). R7, R8 und R9 sind Risiken aus [ARCHITEKTUR.md](ARCHITEKTUR.md)
11.1.

- [ ] Generalprobe der Übernahme mit der Sicherung von 2026, sobald sie sich öffnen lässt.
  (7.2, 4.20)
- [ ] Eingang und Ausgang des Servers: Von außen ist nur die Seite der Lieferanten erreichbar,
  nach außen nur die Dienste, die das Programm braucht. (4.23)
- [ ] Am Schulserver einrichten: verschlüsselte Platte (7.13), Sicherung außer Haus (7.3, R8),
  Uptime-Signal (7.5, R9), Eigentumsvermerk der Etiketten (4.24), Frist bis zum Sperrbildschirm
  (9.9), Uhr für den Klartext-Rest ([DEPLOYMENT.md](DEPLOYMENT.md), Abschnitt 6). Danach
  nachsehen: Admin-Konten, Verbindung zur DNB (7.8).
- [ ] Abnahmen mit echten Daten. (7.7)
- [ ] Wiederherstellung an einem fremden Ziel proben, allein mit dem Pflegekonzept. (7.4, R7)
- [ ] Lasttest wiederholen, als letzter Schritt, wenn alle übrigen Änderungen drin sind. (7.14)

### Fehlerfälle der Oberfläche, Bereich für Bereich

Je Bereich jeder Knopf und jeder Scan, der mit dem Server oder dem Browser spricht, mit den fünf
Störfällen aus 5.106. Zuerst, was zählt, bucht, vermerkt oder verschickt.

- [x] Eine Fehlerantwort wird durch einen eigenen Satz ersetzt: 30 Stellen über den ganzen
  Bestand, mit Prüfregel. (5.106)
- [x] Ein gescheitertes Laden zeigt einen Leerzustand oder eine Entwarnung: 16 Stellen über den
  ganzen Bestand, eine davon an der Theke, mit Prüfregel. (5.106)
- [x] Theke: Ausleihe, Rückgabe, Schnellrückgabe, Warteschlange ohne Netz. (5.106)
- [ ] Mahnwesen, Bescheide und Schäden. (5.106)
- [ ] Druck-Center und Etiketten. (5.106)
- [ ] Leserakte. (5.106)
- [ ] Abgänger und Versand an die Klassenleitungen. (5.106)
- [ ] LMF-Plan, Lernmittel und Klassensätze. (5.106)
- [ ] Bestellungen und Lieferanten. (5.106)
- [ ] Importe: LUSD, Altsoftware, Bestand, Schuljahreswechsel. (5.106)
- [ ] Medienkatalog und Buchakte. (5.106)
- [ ] Inventur. (5.106)
- [ ] Einstellungen, Benutzer und Rechte. (5.106)
- [ ] Portal und öffentlicher Katalog. (5.106)
- [ ] Anmeldung, Sperre und Update-Hinweis. (5.106)
- [ ] Statistik, Protokoll und Betrieb. (5.106)

### Bei dir

Nur, was kein Test leisten kann.

- [ ] Entscheiden: Mit dem Löschen eines Titels oder eines Verlusts fällt eine Forderung aus ihrem
  Bescheid, und der Bescheid gilt als erledigt. Empfehlung: Sie bleibt, ohne Exemplar (Weg B).
  (5.107)
- [ ] Freigeben: Pull Request #759 schließen, die Speichergrenze beim Hochladen gibt es schon.
  (5.108)
- [ ] Im Ausweis-Designer eine Vorlage neu anwenden oder das gespeicherte Design hinter die
  gestrichelte Linie schieben und an beiden Kartendruckern eine Karte drucken. (7.10)
- [ ] Die Blätter des Programms einmal auf Papier ansehen. (7.10)
- [ ] Am Testserver nachsehen, ob unter `uploads/fotos` noch Fotos liegen. (7.8)
- [ ] Vor dem nächsten Update am Testserver nachsehen, ob außer dem Backend ein Container die
  Datenbank der Bibliothek anspricht. (7.8)
- [ ] Im Regal nachsehen, ob das Buch 2424 („Mathematik heute", Band 6) da ist; es ist seit dem
  17.09.2026 als Verlust ausgebucht. Liegt es dort: in der Buchakte den Status des Exemplars
  zurückstellen.
- [ ] Das Blatt mit den zwei Schlüsseln ausfüllen. (9.9, R7)
- [ ] In Safari unter Einstellungen → Entwickler „Entfernte Automatisierung erlauben" einschalten.
  Danach laufen die Durchgänge auch in Safari; der WebKit-Testbrowser zeichnet keine PDFs. (5.106)

### Termin

- [ ] Ab dem 28. Oktober 2026: Node 26, nach der Regel „immer die aktive LTS"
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

### 4.23 Erreichbarkeit von außen

Entschieden am 28.09.2026: Von außen ist nur die Seite der Lieferanten erreichbar, alles andere
nur aus dem Schulnetz, also auch nicht für Lehrkräfte von zu Hause.

**Zu bauen:** Caddy lässt von außen nur `/bestellung/<token>` mit den Dateien der Oberfläche,
`/api/public/bestellung/…` und `/health` (7.5) durch. Mehr braucht die Seite nicht: Das
CSRF-Cookie setzt der erste Abruf (`erneuereCSRFCookie` in `api/csrf.go`), und `/api/auth/me`
darf beim Laden scheitern. Das Zertifikat kommt von Let's Encrypt; ohne HTTPS schickt der Browser
das Sitzungs-Cookie nicht (`Secure` ist fest, ARCHITEKTUR.md T10). Danach in den Einstellungen
die öffentliche Adresse setzen und [ARCHITEKTUR.md](ARCHITEKTUR.md) 7 und 9 nachziehen.

**Vorher muss feststehen:** der Name des Servers im Internet (auch die Geräte der Schule nutzen
ihn, das Zertifikat gilt für den Namen), die Freigabe von Port 443, der Netzabschnitt des Servers
und die Absenderadresse, an der der Eingang das Schulnetz erkennt. Ausgehend braucht der Server
den Mailserver der Schule zum Anmelden (IMAP, Port 993, `auth/imap.go`) und den Server für den
Mailversand (SMTP, eingetragen unter Einstellungen → Mail; der Mailserver der Schule nimmt Port
587 und 25 an, [SECURITY.md](SECURITY.md)), DNB, Google Books und OpenLibrary
(`pkg/coverquelle`), Let's Encrypt für das Zertifikat, den Speicher der Sicherung außer Haus
(7.3) und für Updates GitHub, Docker Hub und die Paketquellen. Alles andere sperrt die Firewall
nach außen: Dann schickt auch Code, der mit einem Update hereinkommt, keine Daten an ein
beliebiges Ziel.

### 4.24 Eigentumsvermerk auf neuen Etiketten

Neue Etiketten der Schülerbücherei tragen den Wortlaut der alten Altsoftware-Etiketten (entschieden
am 28.09.2026). Er wird beim Einrichten unter Einstellungen → Schule eingetragen; ohne Eintrag
trägt ein neues Etikett keinen Vermerk.

### 5.106 Fehlerfälle der Oberfläche, Bereich für Bereich

Beleg: Drei Fehler traten nur im Fehlerfall auf, und kein Test konnte sie sehen (behoben in
29b2bbd0). Der Etikettenbogen vermerkte die Etiketten als gedruckt, wenn der Browser das Fenster
blockiert hatte; „Speichern" im Tab der Schüler-Etiketten brach nach einer Minute ab; die
Kontoauszüge der Abgänger meldeten „Error: Failed to load PDF". Der Browser der Browser-Tests hat
weder Popup-Blocker noch PDF-Betrachter, und ein Test geht meist den Weg, auf dem alles klappt.

Je Bereich geht jeder Knopf und jeder Scan, der mit dem Server oder dem Browser spricht, durch fünf
Störfälle, im Browser herbeigeführt (Chromium, Firefox, WebKit; Handgriffe in
[ARCHITEKTUR.md](ARCHITEKTUR.md) 8.14):

1. Der Server meldet einen Fehler: Steht seine Meldung da, auf Deutsch, und ist nichts als
   erledigt vermerkt?
2. Der Server antwortet langsam: Bleibt alles richtig, zählt ein Doppelklick doppelt?
3. Das Netz ist weg: Kommt eine deutsche Meldung, ohne halb erledigten Zustand?
4. Der Browser verweigert etwas (Fenster, Druckdialog, Kamera): Wird trotzdem etwas vermerkt?
5. Später oder ein zweites Mal (nach einer Minute, nach dem Neuladen, beim zweiten Versuch): Geht
   es noch, und zählt es nur einmal?

Jeder Fund wird mit einem Test behoben, der am alten Stand rot ist. Danach geht die Suche nach
derselben Form über den ganzen Bestand, und eine Prüfregel hält sie ([sweeps.md](sweeps.md)). Im
Raster stehen die Fragen bei 5 und 17 ([invarianten.md](invarianten.md)). Umfang: 179 Abrufe in
105 Dateien der Oberfläche, 225 Routen am Server.

Bekannt und offen:

- Der Aufrufer ersetzt den Grund des Servers noch einmal durch einen festen Satz oder eine
  Markierung: die Statistik (Übersicht und Liste, `statistikAbruf.svelte.js`), die Klassenwahl
  beim Klassensatz (`KLASSEN_LADEFEHLER`), der Vorschlag im Schadensdialog, die ISBN-Prüfung der
  Buchmaske (`frageWennVergeben`), „Titel öffnen" in der Titelverwaltung (`oeffneDetails`) und
  die Schlagworte in der Bestellung (`TrefferPruefungSchlagworte.svelte`). Der DNB-Vorschlag
  meldet bei jedem Fehler „Die DNB ist nicht erreichbar", auch wenn der Server „Keine gültige
  ISBN" antwortet.
- Druck-Center: Scheitert nach dem Druck der Vermerk „gedruckt", steht das nur in der Konsole
  (`vermerkeGedruckt` in `etikettenDruck.js`). Die Etiketten bleiben auf der Liste der fehlenden
  und werden womöglich doppelt gedruckt.
- Safari: Ob Safari die Dokumente mit Personendaten im Tab zeigt, ist nicht gemessen; der
  WebKit-Testbrowser zeichnet keine PDFs.

### 5.107 Forderung im Bescheid fällt mit ihrem Exemplar

Beleg, nachgestellt am 27.10.2026: ein Bescheid über eine Forderung von 12,00 €, danach der Titel
des Exemplars gelöscht (`LoescheTitel`). Die Positionen gehen von 1 auf 0, der Gesamtbetrag bleibt
12,00 €, der Status wird von „offen“ zu „erledigt“ (abgeleitet: kein offener Posten,
`bescheidHatOffenePosition`), und die Forderung ist weg; im Protokoll steht nur ihre Spur.
Dieselbe Form haben alle drei Wege, die Exemplare samt Forderungen löschen: ein Titel
(`LoescheTitel`), mehrere Titel (`LoescheTitelSamtAusleihen`) und die Verluste der Inventur
(`LoescheVerlusteEndgueltig`, dort nur bezahlte oder stornierte). Folge: Der Bescheid fällt aus
der Arbeitsliste des Mahnwesens, die Schuld aus dem Konto des Kindes, und der Nachdruck des
Briefs nennt den Betrag ohne eine Position. Die Regel, dass Forderungen mit ihrem
Titel fallen (06.09.2026), ist älter als die Bescheide (10.09.2026).

Zwei Wege:

- **A:** Das Löschen abweisen, solange eine Forderung des Titels oder des Exemplars in einem
  Bescheid steht; der Satz nennt die Referenznummer. Klein und ohne Migration, aber für diesen
  Fall gegen die Entscheidung vom 23.08.2026: „Beim Löschen eines Titels soll ALLES weg“.
- **B:** Die Forderung bleibt, ohne Exemplar und mit ihrer Beschreibung; Titel, Exemplare und
  Ausleihen gehen weiter ganz weg. Braucht eine Migration: `check_damage_item` verlangt heute
  genau einen Gegenstand (Exemplar oder Gerät); künftig darf er fehlen, wenn die Forderung in
  einem Bescheid steht. Akte, Schadensbrief und Bescheid lesen Forderungen schon mit `LEFT JOIN`, wie
  die zu einem Gerät. Ein gemeinsamer Helfer für alle drei Wege setzt vor Spur und Löschen
  `exemplar_id = NULL` für die Forderungen in einem Bescheid; ohne Migration scheitert er an
  `check_damage_item` (nachgestellt).

Empfehlung: B. Aufwand rund eine Stunde mit Migration, Test am alten Stand rot und Raster.

### 5.108 Pull Request #759 (Speichergrenze beim Hochladen)

Der automatische Vorschlag senkt an fünf Stellen in vier Dateien den Teil eines hochgeladenen
Formulars, den Go im Speicher hält, auf 1 MB (`ParseMultipartForm`). Begrenzt ist die Anfrage
dort schon vorher (`http.MaxBytesReader` mit derselben Grenze). gosec meldet die fünf Stellen
auch mit dem Vorschlag (G120, nachgestellt): Die Regel sieht nur den Aufruf an einer Anfrage,
nicht die Zahl, und ist deshalb in `scripts/gosec-gate.sh` mit Grund ausgenommen. Mit 1 MB läge
jede größere Datei als Zwischendatei auf der Platte, beim LUSD-Import samt Schülerdaten. Dazu
kommt `.jules/sentinel.md` als Beifang. Schließen mit Begründung ist ein Schreiben bei
GitHub und wartet auf die Freigabe.

### 7.2 Frisches Altsoftware-Backup

`altsoftware_sav.mdb` ist ein Stand von 2010: Es fehlen die offenen Ausleihen und alle Ausweisnummern
und Exemplare nach 2010, rund 1.350 Titel haben keine Signatur. Die Übernahme beschreibt
[SCRIPTS.md](SCRIPTS.md) (Abschnitte 0, 1 und 1b), was Altsoftware speichert,
[altsoftware_schema_befund.md](altsoftware_schema_befund.md).

**Die Sicherung öffnen.** Die Sicherungen vom 01. und 02.09.2026 sind verschlüsselte `.7z` mit je
einer `.bak` der SQL-Server-Fassung (Altsoftware-Handbuch, „Datensicherung mit SQL Server-Datenbank");
`mdb-export` liest sie nicht. Zum Zurückspielen braucht es „das Kennwort welches bei der
Installation des Servers erfasst wurde". Mit Kennwort: die `.bak` lokal in einen SQL Server
einspielen, die Tabellen aus SCRIPTS.md Abschnitt 1 als CSV ausgeben, Spaltennamen und
Datumsformate gegen den Importer prüfen. Ohne Kennwort blieben die Auswertungen von Altsoftware; ob
sie die nötigen Nummern tragen, ist nicht geprüft, und sie bräuchten einen neuen Importer.

**Was die Generalprobe beantworten muss** (SCRIPTS.md Abschnitt 1b; mit der Sicherung von 2010
bestanden):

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

Die Anleitung ([resilience_and_recovery.md](resilience_and_recovery.md), 2a, 2e und 2f) ist
erprobt. Offen ist die Probe durch die Vertretung allein mit dem Pflegekonzept (9.9); die
Wochenprobe im Container ersetzt sie nicht. Sie wartet auf den Schulserver und die benannte
Vertretung.

### 7.5 Externes Uptime-Signal

Fällt der Server ganz aus, meldet es niemand. Ein externer Monitor ruft alle 5 Minuten `/health`
ab ([DEPLOYMENT.md](DEPLOYMENT.md), Abschnitt 7.0); am Schulserver erst, wenn der Eingang aus 4.23
`/health` durchlässt.

### 7.7 Abnahmen

Ablauf in [abnahme_checkliste.md](abnahme_checkliste.md). Sie prüft echte Daten, also nur am
Schulserver, und erst nach der Altsoftware-Übernahme (7.2).

- Flows 1–3 mit dem Sekretariat: LUSD-Import, Versetzung (vor dem Schuljahreswechsel),
  Klassensatz erledigen. Dabei um Geburtsdatum und Eintrittsdatum im LUSD-Bericht bitten.
- Flow 4 entfällt: Die Altsoftware-Übernahme setzt den Etikett-Vermerk selbst
  (`internal/altsoftware/schreiber_bestand.go`).
- Flow 5: Selbstanmeldung einer Lehrkraft.

### 7.8 Am Server nachsehen

- Fotos aus der Zeit vor dem 13.06.2026 lägen unverschlüsselt im Volume; das betrifft nur den
  Testserver. `docker compose exec backend ls -la uploads/fotos`; liegen dort Dateien:
  `docker compose exec backend sh -c 'rm -f uploads/fotos/*.jpg'`.
- Die Datenbank hängt nur am eigenen Netz des Stacks (`intern` in `docker-compose.yml`). Spricht
  ein anderer Container sie über `caddy_global_net` an, verliert er beim nächsten `./update.sh`
  die Verbindung. Der Befehl nennt nur Namen, keine Werte; erwartet ist allein
  `bibliothek-backend`:
  `for c in $(docker ps --format '{{.Names}}'); do docker inspect "$c" --format '{{range .Config.Env}}{{println .}}{{end}}' | grep -q -E '@(postgres-db|bibliothek-db)' && echo "$c"; done`
- Sind die Admin-Konten deaktiviert?
- Erreicht der Server die DNB? Ohne sie bringt die ISBN-Abfrage keine Angaben und der
  Cover-Abgleich kein Cover:
  `docker exec bibliothek-backend sh -c 'wget -q -T 8 -O /dev/null "https://services.dnb.de/sru/dnb?version=1.1&operation=explain" && echo erreichbar || echo nicht erreichbar'`

### 7.10 Was nur ein Mensch am Gerät sieht

**Ausweise am Kartendrucker.** Der Drucker druckt; was näher als 3 mm am Rand stand, fehlte
unten. Im Druck-Center, Reiter „Schülerausweise", unter „Vorlage wählen …" eine Vorlage oder
„Standardwerte wiederherstellen" nehmen (beide stehen bündig an der gestrichelten Linie) oder
Text, Bilder und Strichcode des gespeicherten Designs selbst dahinter schieben (Farbflächen
dürfen bis an den Rand), dann in der Leserdatei zwei Leser ankreuzen, „Ausweise drucken", an
jedem der zwei Drucker. Erwartet: Nichts fehlt am Rand, die Nummer unter dem Strichcode steht
ganz auf der Karte. Die Lage messen
`frontend/src/lib/designer/kartenRand.test.js` (Standard-Design und Vorlagen) und
`frontend/e2e/ausweis-druckseite.spec.js` (Druckansicht), den Drucker nicht.

**Blätter auf Papier.** Die Tests messen Text und Lage auf der PDF-Seite (`pdf/orte_test.go`),
Rand und Maßstab des Druckers nicht. Je einmal drucken: einen Mahnbrief für einen Schüler mit
mindestens neun Büchern über der Frist (Anschrift im Fenster des Kuverts, Folgeseite mit
„Fortsetzung: …"), die Mahnliste an die Klassenleitung (Versand an eine eigene Adresse), die
Ersatzforderung aus der Leserakte, das Anschreiben im Anhang der Bestellmail und die
DSGVO-Auskunft.

### 7.13 Verschlüsselte Platte am Schulserver

Die Datenbank liegt auf der Platte des Servers im Klartext; verschlüsselt sind nur Fotos, das
Passwort des Mailversands und die Sicherungen ([datenschutz/nachweis.md](datenschutz/nachweis.md),
„Verschlüsselung"). Wer die Platte bekommt, bei Diebstahl, Austausch oder Entsorgung, liest alle
Daten der Schüler. Beim Einrichten des Schulservers die Platte verschlüsseln, danach den Nachweis
um den Satz ergänzen.

### 7.14 Lasttest vor dem Echtstart

Entschieden am 25.10.2026: Der Lasttest läuft vor dem Echtstart noch einmal, nach allen übrigen
Schritten der Etappe 1. Er findet, was kein Test von selbst findet: eine Tür, die einem fehlenden
Feld eine eigene Bedeutung gibt, etwa „fehlt die Klassenliste, gilt es für alle Klassen". Vorlage
sind die Läufe mit k6 gegen eine abgeschottete Kopie der Generalprobe in 1c86bc51
(Gleichzeitigkeit an demselben Buch, Stoßzeit, eine Stunde Dauerlast, Büchertausch-Tag) und am
Stand 26937182 (ein Schultag mit zehn Theken über sechs Stunden, mit Neustart des Servers und
einer Theke ohne Netz; Ergebnis in [ARCHITEKTUR.md](ARCHITEKTUR.md) 10.3), dazu die Rechte je
Rolle über alle Routen und kaputte Rümpfe an jeder Tür. Die Skripte kommen nicht ins Repository
(bf8f0580); fehlen sie, werden sie neu geschrieben, der Aufbau steht in ARCHITEKTUR 8.14.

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
