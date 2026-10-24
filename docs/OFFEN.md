# Offene Arbeit

Stand: 24.10.2026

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
- [x] Eine Anmeldung gilt höchstens 10 Stunden nach der Passworteingabe, danach fragt der
  Sperrbildschirm nach dem Passwort. (5.96)
- [x] Eine gelungene Anmeldung leert den Zähler der Fehlversuche je Adresse nicht mehr. (5.97)
- [x] Betriebs-Compose: Datenbank im eigenen Netz, `APP_ENV` fest auf `production`. (5.98)
- [x] Die Live-Leitung endet mit der Anmeldung: abgemeldet, gesperrt oder nach der Höchstdauer.
  (5.99)
- [ ] Der Mahnversand an die Klassenleitungen lehnt einen Rumpf ohne Klassenliste ab, statt an
  alle Klassen zu verschicken. (5.100)
- [ ] Speichern der Mail-Einstellungen ohne Felder leert sie nicht mehr. (5.101)
- [ ] Ein Null-Zeichen in einer Eingabe bekommt 400 statt 500, an jeder Tür. (5.102)
- [ ] Am Schulserver einrichten: verschlüsselte Platte (7.13), Sicherung außer Haus (7.3, R8),
  Uptime-Signal (7.5, R9), Eigentumsvermerk der Etiketten (4.24), Frist bis zum Sperrbildschirm
  (9.9), Uhr für den Klartext-Rest ([DEPLOYMENT.md](DEPLOYMENT.md), Abschnitt 6). Danach
  nachsehen: Admin-Konten, Verbindung zur DNB (7.8).
- [ ] Abnahmen mit echten Daten. (7.7)
- [ ] Wiederherstellung an einem fremden Ziel proben, allein mit dem Pflegekonzept. (7.4, R7)

### Bei dir

Nur, was kein Test leisten kann.

- [x] Die Datei anlegen, die Vorschläge der Kollaborateure an deine Freigabe bindet, oder ihr
  Anlegen ausdrücklich freigeben. (7.11)
- [ ] Im Ausweis-Designer eine Vorlage neu anwenden oder das gespeicherte Design hinter die
  gestrichelte Linie schieben und an beiden Kartendruckern eine Karte drucken. (7.10)
- [ ] Die Blätter des Programms einmal auf Papier ansehen. (7.10)
- [ ] Am Testserver nachsehen, ob unter `uploads/fotos` noch Fotos liegen. (7.8)
- [ ] Vor dem nächsten Update am Testserver nachsehen, ob außer dem Backend ein Container die
  Datenbank der Bibliothek anspricht. (7.8)
- [x] Am Testserver nachsehen, gegen welchen Mailserver die Anmeldung prüft (`IMAP_HOST` in der
  `.env`) und ob dort echte Daten von Schülern liegen. (7.12)
- [ ] Im Regal nachsehen, ob das Buch 2424 („Mathematik heute", Band 6) da ist; es ist seit dem
  17.09.2026 als Verlust ausgebucht. Liegt es dort: in der Buchakte den Status des Exemplars
  zurückstellen.
- [ ] Das Blatt mit den zwei Schlüsseln ausfüllen. (9.9, R7)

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

### 5.100 Mahnversand ohne Klassenliste geht an alle Klassen

Gefunden am 24.10.2026 beim Lasttest mit k6 gegen eine abgeschottete Kopie der Generalprobe
(Altsoftware-Sicherung von 2010): Jede schreibende Route bekam kaputte Rümpfe.
`POST /api/mail/send-bulk-overdue` antwortete auf einen solchen Rumpf mit 200 und begann den
Lauf an alle überfälligen Klassen. `leseKlassenVersandAnfrage` (`api/mahnwesen/mahnlisten_versand.go`)
liest nachsichtig: Fehlt `klassen`, gilt der alte Vertrag „alle überfälligen Klassen an ihre
Klassenleitungen". Das gilt laut Kommentar für einen fehlenden Rumpf, trifft aber ebenso `{}`,
`null` und einen Rumpf mit fremden Feldern. Die Oberfläche schickt immer eine Auswahl
(`frontend/src/lib/stores/mahnwesenMail.svelte.js`). Erreichbar ist der Weg also nur über einen
Rumpf, den sie nicht schickt, etwa aus einer veralteten Fassung. Einstufung A nach Regel 4:
Mahnlisten gehen still an Klassenleitungen, die niemand gewählt hat. Bis zum Test, der am alten
Code rot wird, ist es ein Verdacht.

**Zu bauen:** Ohne `klassen` antwortet die Tür 400 „Keine Klasse ausgewählt" (die Meldung gibt
es für die leere Liste schon), fremde Felder lehnt sie ab. Vorher nachsehen, ob ein Test oder
Skript den alten Vertrag braucht (`grep -rn send-bulk-overdue`). Test: Rumpf `{}` gibt 400, und
der Versand läuft nicht an.

### 5.101 Mail-Einstellungen: Speichern ohne Felder leert sie

Gefunden am 24.10.2026 im selben Lauf: `PUT /api/admin/settings/mail` mit einem Rumpf ohne ein
einziges bekanntes Feld antwortete 200. Danach waren Server, Port, Benutzer und Absender leer;
das Verwaltungsprotokoll zeigt `UPDATE_MAIL_SETTINGS` mit leeren Werten.
`MailEinstellungenSchreiben` (`api/system/mail_einstellungen.go`) liest mit `tuer.LeseAnfrage`
und speichert ein fehlendes Feld als leer. Die Oberfläche schickt alle Felder. Was der Versand
mit geleerten Einstellungen tut, ist nicht geprüft: Der Massenversand der Mahnlisten lief in der
Kopie danach noch an (`IstKonfiguriert`). Das vor dem Bau klären, davon hängt die Einstufung ab.

**Zu bauen:** strenges Lesen (`tuer.LeseAnfrageStreng`); Server und Port Pflicht, sonst 400.
Test: Rumpf ohne Felder gibt 400, die gespeicherte Einstellung bleibt.

### 5.102 Null-Zeichen in einer Eingabe gibt 500

PostgreSQL nimmt kein Null-Zeichen in Text an (`invalid byte sequence for encoding "UTF8":
0x00`, SQLSTATE 22021). Das Programm reicht die Eingabe durch und antwortet 500 statt 400. Am
24.10.2026 im selben Lauf gezählt, je Route ein Abruf mit Null-Zeichen in den üblichen
Abfragewerten, im Pfad und in den Textfeldern des Rumpfs: 21 Türen.

- **Lesend (15):** `/api/schueler`, `/api/books`, `/api/books/vorhanden`,
  `/api/buecher/titel/suche`, `/api/search`, `/api/public/opac/suche` (ohne Anmeldung),
  `/api/portal/lernmittel`, `/api/portal/lernmittel/export`,
  `/api/reservierungen/klassensatz/katalog`, `/api/schlagworte`, `/api/schlagworte/pflege`,
  `/api/exemplare/etiketten-offen`, `/api/audit/tresen-auskunft`,
  `/api/schueler/{barcode_id}/photo`, `/api/schueler/{id}/zusammenfuehren-kandidaten`.
- **Schreibend (6):** `POST /api/action`, `POST /api/buecher/aus-isbn`,
  `PUT /api/buecher/exemplare/{id}/barcode`, `PUT /api/buecher/titel/{id}/signatur`,
  `PUT /api/anliegen/{id}/erledigen`, `PUT /api/reservierungen/klassensatz/{id}/erledigen`.

Nachstellen: `GET /api/schueler?q=%00` als Admin. Eine gemeinsame Regel gibt es nicht; nur die
Übernahme der Barcodes entfernt Null-Zeichen (`internal/service/import_zeilen.go`). Einstufung
B: Der Server antwortet laut, der Fehlertext geht nicht hinaus, nichts wird gespeichert.

**Zu bauen:** eine Stelle am Eingang statt 21 einzelner. Pfad und Abfrage mit Null-Zeichen
bekommen 400, und ein Rumpf mit `\u0000` in einem Text ebenso, auch für Türen mit eigenem
Decoder. Die Kette steht in `api/router.go` (`baueKette`). Dazu ein Test, der jede registrierte
Route mit Null-Zeichen aufruft und 5xx verbietet; ein Gate zählt erst, wenn es am alten Code rot
war.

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
