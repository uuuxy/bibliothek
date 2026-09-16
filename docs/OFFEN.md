# Offene Arbeit

Stand: 16.09.2026

**Die eine Liste.** Hier steht alles, was noch zu tun, zu prüfen oder zu entscheiden ist — Code,
Betrieb und Schule. Einen zweiten Ort gibt es nicht: Das Befund-Register (`docs/befunde.md`) und
die Issues #593, #594, #597, #598, #599 und #600 sind am 13.09.2026 hierher umgezogen. Erledigtes
wird gelöscht, nicht archiviert (Peter, 15.09.2026): Die Geschichte steht in den
Commit-Nachrichten, in `git log -p docs/OFFEN.md` und in den geschlossenen Issues.

Andere Dokumente erklären (Konzept, Anleitung, der Katalog der Bugklassen in
[sweeps.md](sweeps.md)), führen aber keine eigene Offen-Liste.

---

## Was jetzt dran ist — in einfachen Worten (Stand 16.09.2026)

Mehr als diesen Block muss niemand lesen, um zu wissen, was als Nächstes kommt. Alles darunter
ist die ausführliche Fassung mit Begründungen; sie ändert nichts an dieser Reihenfolge.

1. **Peter, 10 Minuten: den GitHub-Token von heute widerrufen** (github.com → Settings →
   Developer settings → Tokens → den Eintrag vom 15.09. löschen), dann im Terminal
   `gh auth login` mit dem Browser. Der Token stand im Chat-Verlauf.
2. **Peter, 30 Minuten: die Offline-Theke einmal echt ausprobieren.** Am Stack das Netz
   kappen, an der Theke drei, vier Bücher scannen, Netz wieder an, nachsehen, ob alle Buchungen
   angekommen sind und ob die Theke sagt, was sie nicht annehmen konnte. Das ist der Nachweis
   für Stufe 1. Den Nachweis für Stufe 2 (Anfragen direkt an den Server) führe ich selbst.
3. **Peter, vier kurze Antworten** (Abschnitt 5.16, am Ende): Wie lange darf ein Kollege
   ein Buch behalten? Soll seine Ausleihhistorie nach einer Frist gelöscht werden? Soll er
   gemahnt werden? Ich habe überall gelassen, wie es war — ein Jahr, nein, nein. Dazu die
   vierte aus dem Rasterdurchgang (5.17): Soll ein Kollege für ein verlorenes Buch zahlen?
   Heute entsteht die Forderung, steht aber in keiner Übersicht.
4. **Peter, 15 Minuten: einmal durch die Leserdatei gehen** (Abschnitt 5.16). Sie ist
   fertig: Der Menüpunkt heißt jetzt „Leserdatei“ und führt Schüler und Kollegium in
   einer Liste, ein Kollege hat eine Akte mit seinen Büchern, die Theke findet ihn über
   den Namen, und „Neuer Leser“ fragt zuerst, wer das ist. Sieh dir an, ob die Wörter
   stimmen und ob dir etwas fehlt. Was ein Kollege bewusst NICHT hat, steht in 5.16.
5. **Peter, ein Wort: Freigabe für Stufe 3 des Offline-Baus.** Stufe 2 (der Server) ist am
   15.09.2026 gebaut; Stufe 3 ist die Theke selbst — das Band statt des Vollbilds, keine
   Sperre ohne Netz, das Nachsenden über die neue Tür und die Meldungsliste.
6. **Erst wenn ein echter Schadensersatz-Bescheid ansteht:** die kleinen Punkte aus 5.2 (Frist
   ohne Grenze, Kassenjahr) — vorher braucht sie niemand.
7. **Liegt bei anderen (Abschnitt 8):** Anfragen an Schule, Schulamt und Schulträger. Hier ist
   nichts zu tun außer nachzufragen, wenn nichts kommt.

Ein Punkt daneben, der niemanden aufhält, aber nicht liegen bleiben darf: Ein heute
geschriebener Test über den LUSD-Import ist nicht in Git (5.17, Fund 1) — er müsste committet
werden, sobald klar ist, wer an ihm arbeitet.

Alles andere in dieser Datei — die B-Punkte in Abschnitt 5, die Beobachtungen in 6, die
Betriebspunkte in 7 — schadet niemandem, wenn es liegen bleibt, und wird gebündelt erledigt,
wenn gerade nichts Dringenderes ansteht.

---

## So wird die Liste geführt

Vor jedem Fund steht dieselbe Frage — nicht „ist das hässlich?", sondern **„kann das still
jemandem schaden?"**

|       | Kategorie                                                                                                                                                                                            | Umgang                                                               |
| ----- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------- |
| **A** | Kann **stillschweigend** ein falsches Ergebnis für einen echten Menschen erzeugen: doppelte Mahnung an Eltern, Daten beim falschen Empfänger, verlorene Eingabe, ein Gate, das nicht rot werden kann | **Sofort**, eigener Commit, eigener Test, eigene Deploy-Entscheidung |
| **B** | Fehler, der sich **laut** meldet, oder Unordnung ohne Wirkung nach außen: totes Codestück, wackeliger Test, Doppelung                                                                                | Hier notieren, gebündelt abarbeiten                                  |
| **C** | „Wenn ich schon mal hier bin" — Umbenennungen, Stilfragen, Refactorings ohne Anlass                                                                                                                  | Nur mit Anlass und Zeit                                              |

1. **Ein Fund = ein Commit.** Was beim Reparieren zusätzlich auffällt, kommt hierher, nicht in
   denselben Commit.
2. **Kategorie A wird belegt, nicht behauptet:** ein Test, der am alten Code rot wird. Bis ein
   Fund nachgestellt ist, heißt er „Verdacht".
3. **Neues kommt nur hierher** — Funde, Fragen an Peter, Betriebspunkte. Kein Issue, kein anderes
   Dokument. Eine Frage steht hier, bevor die Antwort kommt.
4. **Erledigt heißt:** hier löschen — Datum und Begründung stehen in der Commit-Nachricht, ein
   Archiv gibt es nicht. Eine Antwort bekommt „Entschieden am … (Peter)" und fällt weg, sobald
   sie umgesetzt ist.
5. **Die Reihenfolge** wird bei jeder Änderung mitgepflegt.

---

## Reihenfolge

1. **Abschnitt 2** Offline-Betrieb der Theke: Stufen 1 und 2 sind gebaut; jetzt die Nachweise
   am Stack (2.3), dann Peters Freigabe für Stufe 3 (die Ausweis-Formen aus **5.15** entscheidet
   Peter dabei mit).
2. **5.16** Leserdatei und Rolle Leitung: gebaut. Offen sind nur noch Peters Blick auf den
   Stand und seine drei Antworten zum Betrieb (Frist, Historie, Mahnung).
3. **5.1** Schäden und Benutzer.
4. **5.5–5.9**, **5.12**, **5.14** und die B-Punkte aus **5.15** kleine B-Commits.
5. Mahnverfahren: Vor dem ersten echten Bescheid **5.2** und **4.5** (E4), dann **4.4** (E6) und
   **5.13** Stufe 3 (5.3).
6. Nach der Antwort zu E5 (**8.3**): **5.4**.
7. Übrige Entscheidungen aus Abschnitt 4 gesammelt; **5.10**, **5.11** und Abschnitt 6 nur mit
   Anlass.

**Parallel bei Peter:** Abschnitte 7 und 8 — zuerst S3 (7.3), das Altsoftware-Backup (7.2), die
Anfragen E1, E2, E5 (8.1–8.3), B3 und B4 (8.5) und ein Termin für die Abnahmen (7.7). Einen echten LUSD-Import erst nach der
Altsoftware-Übernahme (7.2).

---

## 1. Sofort (Kategorie A)

Nichts offen (Stand 15.09.2026).

---

## 2. Laufende Arbeit: Offline-Betrieb der Theke

**Ziel (Peter, 13.09.2026):** Bei einem Verbindungsabbruch geht der Betrieb an der Theke normal
weiter.

**Entschieden am 13.09.2026 (Peter):**

- Offline werden alle Buchformen gespeichert: `B-…`, nur Ziffern (auch EAN-13), `LMF-…`.
- Ein offline gescannter Schülerausweis kommt in die Warteschlange; die folgenden Bücher werden
  ihm zugeordnet, der Server löst ihn beim Nachbuchen auf. Keine Schülerdaten auf dem Rechner.
  Sperren prüft der Server beim Nachbuchen und meldet Abgelehntes mit Barcode.
- (a) An der Theke ein nicht blockierendes Band statt des Vollbilds; Scannen geht weiter.
- (b) Lehrerausweis und geladene Lehrkraft werden offline wie ein Schüler zugeordnet; die Bücher
  gehen beim Nachbuchen als Handapparat an die Lehrkraft.
- (c) Beim Nachbuchen wird die Wirklichkeit gebucht: Lag das Buch noch bei jemand anderem, dort
  zurücknehmen und neu ausleihen; beim selben Schüler nichts umkehren; beides steht im
  Nachbuch-Bericht, nichts verschwindet still.
- (d) 502/503/504 gelten wie ein Netzausfall.
- Arbeitsweise: in Stufen — (1) vorhandene Fehler, (2) Server, (3) Theke, Warteschlange und Band.
  Je Stufe Rot-Test am alten Code, volle Suite mit Postgres, Nachweis am Stack und im Browser,
  dann Peters Freigabe.

**Entschieden am 13.09.2026 (Peter), zweite Runde:**

- Nach einem Neuladen ohne Netz bleibt die Anmeldemaske der Rückfall. Die gespeicherten
  Offline-Scans bleiben auf dem Rechner und werden nach der nächsten Anmeldung mit Netz
  nachgebucht.
- Nachbuch-Meldungen liegen am Server, sichtbar nur mit dem Recht `view_students` (nicht für
  Helfer). Erledigte werden nach der Lesehistorie-Frist gelöscht, höchstens nach 30 Tagen. Offene
  erscheinen nach 14 Tagen als Warnung in der Betriebsbereitschaft. Beim Zusammenführen wandern
  sie mit.
- Gebucht wird mit dem Scan-Zeitpunkt, höchstens der Serverzeit: Ausleih- und Rückgabedatum,
  Frist, Mahnwesen und Lesehistorie rechnen ab dem Scan.
- Ohne Netz sperrt die Theke nicht; geleert wird sie weiter nach 5 Minuten. Kommt das Netz zurück
  und war länger als 15 Minuten niemand da, sperrt sie sofort.
- „Sicherung speichern" bleibt auch auf Anmeldemaske und Sperrbildschirm sichtbar; eingespielt wird
  nur angemeldet.
- Ziffernfolgen: Der Rechner hält eine Liste aller Buch-Barcodes (keine Personendaten, bei der
  Anmeldung aktualisiert). Steht eine Ziffernfolge darauf, ist sie ein Buch; sonst gilt sie als
  unklar und sperrt die Zuordnung, bis ein eindeutiger Ausweis kommt.

**Daraus abgeleitet** (Entscheidung (c) und heutiges Verhalten der Online-Theke):

- Beim Vorbesitzer wird immer zurückgenommen. Scheitert die neue Ausleihe an Sperre, Limit oder
  Vormerkung, wird nur sie als nicht gebucht gemeldet.
- Hat ein abgebrochener Online-Versand schon eine Rücknahme gebucht, holt das Nachbuchen die
  fehlende Ausleihe nach (unter Wächter und Schranken).
- `B-` und `LMF-` werden auch ohne geladene Regeln oder Buchliste gespeichert.
- `/api/action/batch` bleibt eine Version länger bestehen, für Theken-Tabs mit altem Stand.

**Maßstab:** Nicht die Zahl der Randfälle entscheidet, sondern ob an der Theke je ein Buch bei
einem Kind liegt, das im System frei ist, oder umgekehrt. Alles, was das verhindert, gehört hinein.
Alles andere kann warten, bis es im Betrieb vorkommt.

**Stand 15.09.2026:** Stufe 1 ist gebaut — sieben Commits `0fa4b5a3`, `18b4887e`, `44615c42`,
`08312c87`, `65f9a998`, `6fe6ba8b`, `23ca498c`, je ein Rot-Test am alten Code, volle Suite mit
Postgres, Lint und Frontend-Gates grün (Einzelheiten in den Commit-Nachrichten). Abweichungen
vom Plan: Der Warteschlangen-Eintrag behält `id` als Schlüssel (der keyPath des bestehenden
IndexedDB-Schemas, keine Migration); die Absicht heißt `ausleihe`/`rueckgabe` wie die Antworttypen
des Servers; ein Stapel-Eintrag, dessen Buchung gerade läuft, bekommt 503 (nicht 409), damit der
Sync ihn liegen lässt.
**Stand abends:** Stufe 2 (der Server) ist gebaut und gepusht, die CI ist grün.
**Stand spät:** Die Tür-Funde aus dem Rasterdurchgang sind behoben — der Bewegungsstempel läuft
nie rückwärts, die Tür liest die Antwort unter dem Schlüssel und legt ihre Ergebnisse ab, sie
rechnet den Uhrversatz des Rechners heraus, die Barcode-Liste führt auch ausgesonderte Exemplare,
und die Theke hat eine Rückrechnung der Altsoftware-Etiketten mit denselben Prüffällen wie der Server
(Einzelheiten in den Commit-Nachrichten).
**Nächster Schritt:** Nachweise am Stack für Stufe 1 (von Hand, echter Chrome) und Stufe 2
(Anfragen an die Tür, 2.3); dann Peters Freigabe für Stufe 3.

### 2.1 Was heute fehlt (am Code gelesen 13.09., nachgeprüft 14.09.2026)

1. Offline werden nur `B-`-Barcodes gespeichert (`omnibox.svelte.js`, `speichereOfflineAktion`).
   Alles andere, auch `LMF-`, Ziffern und Ausweise, meldet „Netzwerkfehler" und wird verworfen.
2. Ein Ausweis ohne Netz wird nicht geladen; die folgenden Bücher gehen an die vorher geladene
   Person. Mit geladener Lehrkraft wird ein Buch als Rückgabe eingereiht (nur `activeStudent`
   entscheidet; `activeTeacher` wird ignoriert, obwohl der Stapel-Endpunkt `active_teacher_id`
   kennt).
3. Person und Absicht werden erst NACH der hängenden Anfrage gelesen (Timeout 10 s in
   `apiFetch.js`). Escape oder „Theke leeren" in dieser Zeit: Das Buch geht als Rückgabe ohne
   Person in die Warteschlange. Ein Scan-Zeitpunkt wird nicht festgehalten; `offlineQueue.js`
   schreibt den Zeitpunkt des Einreihens.
4. In die Warteschlange kommt jeder `TypeError`, auch einer aus der Auswertung einer gelungenen
   200-Antwort (`verarbeiteAktionsErgebnis` liegt im selben `catch`). Der Eintrag trägt denselben
   Idempotenz-Schlüssel; solange der Server-Cache den Schlüssel hält (24 h, `jobs/cron.go`),
   kommt die alte Antwort zurück, danach wird neu gebucht.
5. Beim Nachbuchen gilt als erledigt: `success`, jeder 4xx außer 429, und „Server nannte den
   Index nicht" (`!result`). Der Antworttyp wird nicht mit der Absicht verglichen. Ein zweiter
   Scan desselben Buchs beim selben Kind wird zur Rückgabe; ein Buch, das noch bei jemand anderem
   steht, wird dort nur zurückgenommen (`handleForeignReturn`, bewusst kein Umbuchen).
6. Ein liegengebliebener Eintrag (5xx, 429) wird ohne Pause sofort erneut gesendet
   (`while (navigator.onLine)` in `offlineSync.svelte.js`). Antworten ab 500 werden serverseitig
   nicht gespeichert, 4xx schon.
7. Der Nachbuch-Bericht ist ein Toast mit dem Grund des ersten abgelehnten Eintrags. Er
   verschwindet mit dem Toast.
8. Nach 25 s ohne SSE-Signal legt sich ein Vollbild über die Theke (`App.svelte`,
   `heartbeatOk`). 502/503/504 gelten nicht als offline. Es gibt drei voneinander unabhängige
   „offline"-Begriffe: Herzschlag (Vollbild), `navigator.onLine` (rosa Band oben und
   Einreih-Entscheidung), Versandfehler je Anfrage (Einreih-Entscheidung).
9. Nach 15 Minuten ohne Eingabe sperrt die Theke per `setTimeout`, ohne Netz-Abfrage; entsperren
   geht nur über `POST /login`. „Theke leeren" nach 5 Minuten.
10. „Sicherung speichern" (`OfflineIndicator.svelte`) hängt strukturell schon außerhalb von
    Anmeldemaske und Sperrbildschirm, zeigt sich aber nur bei Zähler > 0, und der Zähler wird erst
    nach der Anmeldung geladen. Nach Neuladen ohne Anmeldung: kein Knopf.
11. `enqueueOfflineAction`, `loadQueue` und `dequeueOfflineAction` schlucken jeden IndexedDB-Fehler;
    die Theke meldet danach „gespeichert" mit Erfolgston, das Band zeigt 0.
12. Idempotenz (`api/action.go`): Antwort wird nach der Arbeit mit dem Request-Context
    gespeichert; bricht der Aufrufer ab, geht das Speichern verloren. Keine Reservierung vor der
    Arbeit. Zwei Anfragen mit demselben Schlüssel: gleichzeitig fängt der Unique-Index die zweite
    (gleicher Ausleiher → bestehende Ausleihe); kommt die zweite NACH dem Commit der ersten und vor
    dem Speichern der Antwort, wird sie zur Rückgabe.
13. Rückholen eines ausgesonderten Exemplars (`holeExemplarZurueck`) läuft in einer eigenen
    Transaktion mit Commit VOR Sperre, Limit und Vormerkung. Zwilling ohne `VerbucheRueckkehr`:
    `MarkiereVerlustAlsGefunden` (Inventur).
14. Der Online-Pfad sperrt `schueler`, dann die Ausleihe (`FOR UPDATE`), nie das Exemplar. Die
    Schranken-Zählungen laufen über `s.pool`, nicht über `tx`. Die Uhr ist je Service
    (`s.heute()`), nicht je Aufruf; die Handapparat-Frist nimmt an zwei Stellen rohes `time.Now()`.
    `ausgeliehen_am` ist ein DB-Default, `rueckgabe_am` wird mit `CURRENT_TIMESTAMP` geschrieben.
    `check_return_date` (23514) ist im Ausleihpfad nicht gemappt → 500.

### 2.2 Der Bau in drei Stufen, 17 Commits

Je Stufe: Rot-Test am alten Code, volle Suite mit Postgres, Nachweis am frisch gebauten Stack und
im Browser, dann Peters Freigabe.

Ratschen, die jeder Commit im Blick hat: 200 Zeilen je Frontend-Datei (`App.svelte` steht auf
genau 200, `Omnibox.svelte` mit 282 im Bestand und darf nicht wachsen); kein SQL in `api/`
(`schichtung_test.go`); `offlineImport.test.js` pinnt die Signatur von `enqueueOfflineAction`;
`omniboxOffline.test.js` ist heute nur durch den Fehler aus Commit 2 grün (der `apiClient.post`-Mock
liefert `undefined`, der TypeError kommt aus `res.ok`); `offlineSync.test.js` pinnt „4xx fliegt raus".

#### Stufe 1 — vorhandene Fehler (7 Commits, je ein Fund)

1. **Schnappschuss beim Scan.** `submitAction` hält vor dem Versand fest: Absicht (Ausleihe,
   Rückgabe), Person (Schüler ODER Lehrkraft), Scan-Zeitpunkt. Der Warteschlangen-Eintrag wird ein
   Objekt (`{art, barcode, schueler_id, lehrer_id, gescannt_am, key}`), `enqueueOfflineAction`
   nimmt es entgegen. `offlineImport.test.js` wird einmal auf das Objekt umgestellt, nicht dreimal.
   Format 1 (alte Sicherungen: `{action_type, barcode_id, schueler_id, timestamp}`) bleibt lesbar.
   Rot-Test: Anfrage hängt, Store-Person wird geleert, Timeout → Eintrag trägt die Person vom Scan.
2. **Nur ein gescheiterter Versand wird eingereiht.** Der `catch` um `verarbeiteAktionsErgebnis`
   reiht nicht ein. Der Mock in `omniboxOffline.test.js` wird auf einen echten Versandfehler
   umgestellt (`apiClient.post.mockRejectedValue(new TypeError('Failed to fetch'))`); das ist der
   Beweis, dass der Test vorher die falsche Sache maß. Rot-Test: 200 mit `{type:'teacher'}` ohne
   `teacher` → Fehlerbanner, keine Warteschlange.
3. **„Buch zurückgeben" im Profil ist offline eine Rückgabe.** `onReturnClick` übergibt die
   Absicht aus Commit 1. Rot-Test: Doppelklick offline → zwei Rückgaben, keine Ausleihe.
4. **Lehrkraft geladen: Offline-Buch ist eine Handapparat-Ausleihe.** Der Eintrag trägt
   `lehrer_id`, `baueBatchPayload` sendet `active_teacher_id` (der Stapel-Endpunkt kennt es
   heute schon). Rot-Test am Payload.
5. **Ein Fehler der Warteschlange heißt nicht „gespeichert".** `enqueueOfflineAction` wirft weiter;
   die Theke meldet „NICHT gespeichert — Buch zurücklegen" mit Fehlerton. `loadQueue` liefert bei
   Fehler nicht `[]`, sondern wirft; das Band zeigt „Warteschlange nicht lesbar" statt 0.
   Rot-Test: IndexedDB wirft.
6. **Erledigt ist nur, was der Server wie gescannt gebucht hat.** Die `!result`-Failsafe fällt
   (Schweigen des Servers ist kein Erfolg). Passt der Antworttyp nicht zur Absicht (Ausleihe
   gescannt, `rueckgabe` gebucht), wird der Eintrag ausgebucht UND gemeldet, mit Barcode und
   beiden Typen; er blockiert nicht. 4xx wird weiter ausgebucht und gemeldet. 5xx und 429 bleiben
   liegen, aber die Runde endet dort, statt sofort erneut zu senden; der nächste Anlauf kommt mit
   dem nächsten `online`-Ereignis oder nach einer Minute. (Das Blockieren der Warteschlange am
   ersten `wiederholen`-Eintrag kommt erst in Stufe 3 mit der neuen Tür, die den Fall
   `bereits_ausgeliehen` kennt; vorher hätte ein legitimer Fall die Warteschlange gesperrt, ohne
   dass es einen Ort gäbe, ihn aufzulösen.)
7. **Idempotenz hält.** Die Antwort wird mit `context.WithoutCancel` gespeichert (Vorbild
   `mahnwesen_bulk_mail.go`); der Schlüssel wird vor der Arbeit reserviert (Zeile mit Marker,
   `response_data` bekommt eine unterscheidbare Form oder wird nullbar mit `status_code = 0`);
   ein zweiter Aufruf auf einen reservierten Schlüssel wartet oder antwortet 409 `in_arbeit`.
   Antworten ab 500 werden weiter nicht gespeichert. Rot-Test (Postgres): zweite Anfrage mit
   demselben Schlüssel NACH dem Commit der ersten und VOR dem Speichern der Antwort → heute
   Rückgabe, danach dieselbe Ausleihe. Der 24-Stunden-Ablauf bleibt; die Nachbuch-Tür (Stufe 2)
   deckt spätere Wiederholungen über den Wächter ab.

#### Stufe 2 — Server: gebaut am 15.09.2026

Fünf Commits, alle Gates grün, jeder mit Rot-Probe am alten Code. Was jetzt steht:

- **Rückholen als Baustein** — Umlauf und Forderung in der Transaktion des Aufrufers; der
  Fund im Fehlbestandsbericht nutzt denselben Baustein (vorher stand das UPDATE zweimal da).
- **Migration 116, Bewegungsstempel** — `ausleihen.erfasst_am` (Scan-Zeitpunkt) und
  `buecher_exemplare.letzte_bewegung_am`, von den Schreibern gesetzt. Sperrreihenfolge
  Schüler → Ausleihe → Exemplar steht in [invarianten.md](invarianten.md).
- **Migration 117, Nachbuch-Meldungen** — jede Abweichung vom Scan bleibt mit Barcode,
  Grund und Beteiligten stehen, bis jemand sie quittiert. Liste und Quittieren mit
  `view_students`, Zähler fürs Band mit `perform_actions`. Quittierte fallen nach der
  Lesehistorie-Frist, höchstens 30 Tage; offene meldet die Betriebsbereitschaft nach
  14 Tagen. Personenspalten wandern beim Zusammenführen, werden getilgt und stehen in der
  Auskunft.
- **`POST /api/action/nachbuchen`** — 1–50 Einträge und die Sendezeit des Rechners
  (`gesendet_am`, Pflicht), je Eintrag eine Transaktion. Scan-Zeitpunkte werden um den
  gemessenen Uhrversatz umgerechnet (Antwort `uhr_versatz_sekunden`), höchstens Serverzeit.
  Wächter gegen veraltete Scans. Unter dem Idempotenz-Schlüssel liest die Tür die gespeicherte
  Antwort: online schon gebucht → `bereits_gebucht`; online nur die Fremdrückgabe → Ausleihe
  ab der Rückgabe nachholen; eigene Ergebnisse werden abgelegt und einer Wiederholung
  zurückgegeben. Rücknahme beim Vorbesitzer vor dem Savepoint, Schranken über die
  Transaktion des Eintrags. Ein Serverfehler beendet den Aufruf nicht — der Eintrag
  bekommt „wiederholen" und bleibt auf dem Rechner.
- **`GET /api/action/buchbarcodes`** — die Barcodes aller Exemplare, auch ausgesonderter,
  bewusst ohne LIMIT (begründet im Kopfkommentar), mit Stand-Merker aus Anzahl und
  jüngster Änderung; unverändert antwortet der Server 304. Gepackt, weil Caddy nicht
  komprimiert. Keine Personendaten.

**Offen aus Stufe 2:** der Nachweis am Stack (2.3, Server-Hälfte) — die curl-Fälle gegen
`/nachbuchen`, `docker stop` der Datenbank während eines Laufs und `pg_stat_activity` beim
Nachbuchen von 200 Einträgen. Die PG-Tests decken die Fälle fachlich ab; der Nachweis
zeigt sie am laufenden Stack.


#### Stufe 3 — Theke (5 Commits)

13. **Ein Band statt Vollbild und rosa Leiste; ohne Netz keine Sperre.** Das Vollbild fällt
    (macht in `App.svelte` Platz), `OfflineIndicator` wird das eine Band: Zustand, Zähler,
    „Sicherung speichern", Zugang zur Meldungsliste. Ein Prädikat `verbindungFehlt` in
    `offlineSync` vereint die drei Begriffe: `navigator.onLine === false`, Herzschlag älter als
    25 s, letzter Versand mit Netzfehler, Timeout oder 502/503/504 (abzweigen vor
    `handleActionHttpError`). `idleLock` sperrt nicht, solange `verbindungFehlt`; kommt die
    Verbindung zurück und war länger als 15 Minuten niemand da, sperrt es sofort. Geleert wird
    weiter nach 5 Minuten. Der Zähler kommt direkt aus IndexedDB, auch ohne Anmeldung. Der
    Sperrbildschirm (`aria-modal`, Fokusfalle) lässt den Knopf per Tastatur erreichbar. axe-Gate
    misst den Zustand „Band sichtbar" (`context.setOffline(true)` wie in
    `abmelden-ohne-antwort.spec.js`). `idleLock.test.js` bekommt den Fall „ohne Netz keine Sperre".
14. **Sync über die Nachbuch-Tür.** Portion 25, Frist 20 s, Einträge nach Scan-Zeitpunkt; die
    Runde endet beim ersten `wiederholen`, alles andere wird ausgebucht und gemeldet;
    `bereits_gebucht` wie ein Erfolg (Typvergleich wie Stufe 1, Commit 6). Jede Portion trägt
    `gesendet_am` von derselben Uhr wie `gescannt_am`. Springt die Uhr des Rechners zwischen Scan
    und Versand (Zeitabgleich nach der Netzrückkehr), verfälscht der Sprung die Umrechnung —
    beim Bau eine Uhr wählen, die nicht springt, oder den Sprung mitschicken. Sicherungen
    (Format 2 mit Zeitstempel und Absicht; Format 1 weiter lesbar) werden gemeinsam eingespielt,
    ein `startSync()` für alle Dateien. `/api/action/batch` bleibt eine Version.
15. **Offline alle Buchformen und Ausweise.** Die Buchliste wird nach der Anmeldung geholt
    (`starteHintergrundAbrufe`, `perform_actions`, ETag) und lokal gehalten, ohne Personenbezug.
    `B-` und `LMF-` gelten auch ohne Liste; ein 13-stelliges Altsoftware-Etikett wird zuerst
    zurückgerechnet (`frontend/src/lib/altsoftwareEtikett.js`, gebaut, Prüffälle gemeinsam mit dem
    Server); Ziffernfolge auf der Liste = Buch (die Liste führt auch ausgesonderte); `S-`/`L-` = Ausweis
    (Merker; Person geleert; folgende Bücher tragen den Ausweis-Barcode); unklar = Zuordnung
    gesperrt bis zum nächsten eindeutigen Ausweis. Geräte offline mit Meldung abgewiesen. Nach
    Rückkehr der Verbindung: beim nächsten Buchscan den Merker-Ausweis online auflösen, dann normal
    buchen. Dieser Commit kommt NACH 14: Vorher hätte der alte Stapel-Sync einen Ausweis-Eintrag
    als Ausweis-Lookup gebucht und die folgenden Bücher als Rückgabe.
16. **Meldungsliste** hinter dem Band, nur angemeldet, nicht gesperrt, mit `view_students`;
    „Theke leeren" schließt sie (Eintrag in `thekeLeeren.js`). Quittieren; Zähler an allen
    Arbeitsplätzen über SSE. Neues Bauteil, eigene Datei.
17. **Doku:** HANDBUCH („Theke ohne Verbindung"), FACHKONZEPT 18.4, PII-Matrix, invarianten
    (Sperrreihenfolge), VVT und Datenschutzhinweis (Meldungen mit Frist; kurzzeitige Speicherung
    von Ausweis- und Buchnummern am Theken-Rechner), Rückweg-Anleitung und OFFEN.md.

### 2.3 Nachweis am Stack (je Stufe, echter Chrome)

- Stufe 1: DevTools-Drosselung 20 s, Schüler laden, Buch, Escape → IndexedDB trägt den Schüler.
  Offline „zurückgeben" im Profil → Rückgabe. Lehrkraft laden, Buch → Handapparat. IndexedDB
  blockiert → „NICHT gespeichert". Zwei Sicherungen einspielen → ein Stapel. Zwei parallele
  Anfragen mit einem Schlüssel gegen `/api/action` → eine Ausleihe.
- Stufe 2: curl mit Cookie gegen `/nachbuchen`: Umbuchung, Doppelscan, gesperrter Ausweis,
  Rückgabe vor älterer Ausleihe (409 `veraltet`), abgebrochener Online-Versand mit gleichem
  Schlüssel (Ausleihe nachgeholt), verloren gemeldetes Buch (Forderung endet, Hinweis in der
  Meldung), zwei parallele Aufrufe auf ein Exemplar, ein Online-Scan parallel zum Nachbuchen
  desselben Kindes (kein Deadlock); `docker stop` der Datenbank → 503 → Eintrag bleibt;
  `pg_stat_activity` beim Nachbuchen von 200 Einträgen (eine Verbindung je Eintrag).
- Stufe 3: Netz aus, Bücher aller Formen und zwei Ausweise scannen, ein Band, kein Vollbild,
  20 Minuten warten ohne Sperre, Netz an → Sperre; anmelden, nachgebucht, Meldungen an einem
  zweiten Browser; Format-1-Sicherung eines anderen Rechners einspielen.

### 2.4 Nicht im Umfang

Anmeldung ohne Server · Schülerdaten auf dem Rechner · Umbuchen im Online-Weg · Geräte offline ·
Rückbau von `/api/action/batch` (nächste Version) · scannende Person im Protokoll (nachgebucht wird
unter dem beim Sync angemeldeten Konto; steht in der Doku).

### 2.5 Was die Prüfung am 14.09.2026 am ersten Entwurf geändert hat

- Commit 6 blockiert die Warteschlange nicht mehr in Stufe 1: Ein legitimer Fall (Ausleihe
  gescannt, Server bucht Rückgabe) hätte jeden Rechner gesperrt, ohne Ort zur Auflösung bis
  Stufe 3. Er meldet; blockiert wird erst mit der neuen Tür.
- Der Rot-Test zu Commit 7 muss die Form „zweite Anfrage nach dem Commit der ersten" haben; die
  gleichzeitige Form fängt heute schon der Unique-Index.
- Stufe 2 in der Reihenfolge 8 → 9 (Migration) → 10 (Meldungen) → 11 (Tür) → 12: Die Tür braucht
  den Bewegungsstempel und die Meldungstabelle; im ersten Entwurf kamen beide nach ihr.
- „Rücknahme bleibt, neue Ausleihe scheitert" in EINER Transaktion braucht einen Savepoint; der
  erste Entwurf hätte beim Rollback die Rücknahme mitgenommen.
- Der Wächter braucht die Ausnahme „gleicher Idempotenz-Schlüssel", sonst weist er genau den
  Eintrag ab, den die Ableitung oben („abgebrochener Online-Versand") nachholen will.
- Sperrreihenfolge festgelegt (Schüler, Ausleihe, Exemplar): Online sperrt das Exemplar heute
  nie; „Exemplar sperren → Wächter" als erster Schritt hätte gegen den Online-Scan einen Zyklus
  gebaut.
- Uhr je Aufruf statt je Service, Repository-Funktionen mit Datum, beide Handapparat-Fristen,
  23514-Mapping, Schranken über `tx`: fehlten im ersten Entwurf.
- Stufe 3: 15 (neue Formen) nach 14 (neue Tür); ein Band statt zwei; das Netz-Signal für die
  Sperre ist benannt; Format-1-Sicherungen bleiben lesbar; `App.svelte` und `Omnibox.svelte`
  stehen an der 200-Zeilen-Ratsche.
- Der Nachbuch-Bericht war nie ein Bericht, sondern ein Toast (2.1, Punkt 7).
- Antworten ab 500 werden heute schon nicht gespeichert; die befürchtete Endlosschleife am
  gecachten 5xx gibt es nicht, nur das pausenlose Wiederholen (2.1, Punkt 6).

---

## 3. Theke — vor dem Offline-Bau (Kategorie B)

Nichts offen (Stand 15.09.2026); die Nummer bleibt, weil Abschnitt 4 auf 3.4 verweist.

---

## 4. Entscheidungen (Peter)

Die Nummern bleiben fest. Beantwortete Fragen wandern in den Punkt, der sie umsetzt (4.1 → Abschnitt
2, 4.2 → 3.4) oder fallen weg, sobald sie umgesetzt sind.

### 4.3 `ziel_jahrgang`: bauen oder streichen

`ziel_jahrgang` (mehrjährige Ausleihe) wird in `internal/service/loan_rules.go` gelesen, aber von
keinem Code geschrieben; die Fristregel verzweigt auf einen Wert, der immer 0 ist. Die Frist am
Rückgabetermin ist entschieden (1.4). **Frage:** Feld pflegbar machen oder streichen?

### 4.4 E6: Nach der Übergabe an die Schulaufsicht

Bleibt der Schüler gesperrt und die Forderung offen, bis das Sekretariat „bezahlt laut
Finanzbericht" bucht — oder gilt die Übergabe schulseitig als erledigt? **Vorschlag (Konzept):**
Sperre bleibt, Löschblockade fällt. **Wann:** sobald ein erster echter Bescheid absehbar ist;
blockiert 5.3. Einzelheiten in [mittel_konzept.md](mittel_konzept.md), Abschnitt 6.

### 4.5 E4: Feld „Listenpreis" am Titel

Für die Staffel ab dem 2. Verleihjahr. Der Bescheid-Handler übergibt heute als Neupreis 0
(`api/bescheid_handler.go`); die Staffel nimmt dann ersatzweise den Kaufpreis, der Dialog zeigt
„Kaufpreis (kein Neupreis hinterlegt)". Ein Mensch bestätigt den Betrag. **Vorschlag (Konzept):**
optionales Feld; der Vorschlag nimmt den Listenpreis, sonst den Einkaufspreis, und sagt, welchen.
**Wann:** vor dem ersten echten Bescheid — sonst beantwortet der erste Bescheid für ein Buch ab
dem 2. Verleihjahr die Frage still mit „Kaufpreis". Der Staffel-Vorschlag im Schadensdialog (5.4)
übernimmt die Antwort später.

### 4.6 E7 und E8 bestätigen

Kein E-Mail- oder App-Versand der Bescheide; keine Eltern-Namen und keine zweite Anschrift im
Datenbestand. Beides ist so gebaut. **Vorschlag:** bestätigen.

### 4.7 Sechs Umgebungsvariablen, die Compose nicht durchreicht

`ALLOWED_ORIGIN`, `RATE_LIMIT`, `SENTRY_DSN`, `IMAP_PORT`, `SMTP_ALLOW_INSECURE_TLS` und
`SMTP_ALLOW_PLAINTEXT` liest der Server; `docker-compose.yml` reicht keine davon durch, im
Container gilt also immer die eingebaute Vorgabe. Die beiden `SMTP_ALLOW_*` führte das Register
als Werkzeug-Variablen — der Server liest sie in `mailservice/versand.go`. Auf dem Server am
13.09.2026 im Container leer.
**Frage:** Je Variable: Ist die Vorgabe gewollt? Sonst durchreichen. `SENTRY_DSN` bleibt leer
(Datenschutz A6). **Danach:** Ratsche in 5.10.

### 4.8 Etiketten-Altbestand nachtragen?

30.676 echte Exemplare zählen auf dem Server als „Etikett offen" (13.09.2026). Es gibt zwei Wege
mit verschiedener Bedingung: das Druck-Center („Fehlende Etiketten" → „Altbestand aufräumen",
`POST /api/exemplare/etiketten-altbestand`, mit Vorschau und Stichtag; Abnahme-Flow 4) und
`scripts/repair_altbestand_etiketten.sql` (alles ohne `B-`, also auch jedes `LMF-`-Exemplar). Ob
das Skript schon einmal lief, ist nicht belegt. Beides ist nicht umkehrbar.
**Frage:** Nachtragen, und über welchen Weg? Tragen die LMF-Exemplare ein Etikett? **Wann:** vor
Abnahme-Flow 4; kommt eine neue Altsoftware-Übernahme (7.2), erst danach.

### 4.9 Security-Jobs im Release-Gate

Die Pflichtliste in `.github/workflows/release.yml` enthält keinen der Security-Jobs
(govulncheck, gosec, npm audit, Trivy); ein Tag auf einen Commit mit rotem Trivy erzeugt trotzdem
das Release; für das Image siehe 5.10. **Frage:** aufnehmen oder begründet so lassen? Bei Ja prüft
`docs/umgebung_paritaet_test.go` auch `security-scan.yml`. **Wann:** vor dem nächsten Release.

### 4.10 Zwei offene Jules-PRs

#621 (CTE für die Klassensatz-Verfügbarkeit; laut Messung vom 13.09.2026 langsamer als die
bestehende Abfrage, nicht wiederholt) und #620 (`title` an gesperrten Knöpfen des Planers). Dazu
die Remote-Branch des geschlossenen PR #611. **Vorschlag:** beide schließen, Branch löschen.

### 4.11 Topf auf der Bestätigungsseite und den großen Etiketten

Der Händler bekommt am selben Tag zwei gleich aussehende Links; auch zu einer
Schülerbücherei-Bestellung werden die großen Lernmittel-Etiketten „Eigentum des Landes"
angeboten. **Frage:** Nennt die Bestätigungsseite den Topf? Große Etiketten nur bei `land`?

### 4.12 Karenz gegen Lesehistorie

Die Uhr vor der Anonymisierung rechnet ab der letzten Rückgabe über `ausleihen.schueler_id`, die
der Lesehistorie-Lauf trennt. Ist die Karenz länger eingestellt als die Lesehistorie, wird früher
anonymisiert als eingestellt. Es gibt zwei Lesehistorie-Fristen: Schülerbücherei (Vorgabe 90 Tage)
und Lernmittel (`lesehistorie_lernmittel_tage`, Vorgabe 730); mit den Vorgaben (Karenz 90) ohne
Wirkung. **Frage:** Soll die Einstellung Karenz ≤ beide Lesehistorie-Fristen erzwingen, oder
speichert die Uhr ihren Zeitpunkt selbst (eigene Spalte)? **Vorschlag:** erzwingen, der kleinere
Eingriff.

### 4.13 Abgänger-Druck und die Suche

Zwei Kommentare sichern zu „Was auf dem Bildschirm steht, steht auf dem Papier";
`GET /api/abgaenger/pdf` kennt aber nur `klasse`, die Suche filtert im Browser. **Frage:** Folgt
der Druck der Suche (neuer Parameter, dieselbe Auswahl zweimal), oder bleibt er klassenweise
(dann fallen die zwei Kommentare)? Ohne Antwort wird nichts gebaut.

### 4.14 Cover im Kollegiums-Portal (`AnliegenWidget`)

Tabelle und API tragen `isbn` und `titel_id` am Anliegen schon; nur das Wunsch-Formular schickt
sie nicht mit. Am 05.09.2026 entschieden: Arbeitslisten der Bibliothek bleiben ohne Cover.
**Frage:** Gilt das auch für die eigene Liste der Lehrkraft, oder bekommt das Wunsch-Formular
eine Buchauswahl?

### 4.15 Freitext bezahlter Schadensfälle nach der Anonymisierung

Beim Anonymisieren wird `schadensfaelle.beschreibung` nicht geleert. **Frage:** Soll der
Freitext dabei fallen?

### 4.16 Routen ohne Aufrufer

Laut API-Inventar (`docs/api_inventar.md`, erzeugt am 13.09.2026) ruft weder das Frontend noch ein
Skript im Repo diese Routen auf: `PUT /api/books/{id}/cover`, `POST /api/books/{id}/refresh-cover`,
`POST /api/buecher/exemplare/{id}/schadensnotiz`, `POST /api/buecher/exemplare/{id}/aussondern`
und `POST /api/buecher/exemplare/{id}/defekt` (dahinter `MarkCopyDefekt`, siehe 5.1). Ein Grep
schließt Aufrufer außerhalb des Repos nicht aus. **Frage:** je Route streichen oder in der
Oberfläche anbieten?

### 4.17 Echte Schülerdaten auf dem Hetzner-Server?

[datenschutz_offene_punkte.md](datenschutz_offene_punkte.md) nimmt an, der Hetzner-Server trage
nie echte Schülerdaten; er ist aber die einzige laufende Instanz. Ob echte LUSD-Schülerdaten dort
liegen, ist nicht gemessen. **Nächster Schritt:** Messung (7.8), dann Doku oder Datenlage
angleichen. Bezug: 8.5 (B5, B6).

---

## 5. Abarbeitbar (Kategorie B)

### 5.1 Schäden und Benutzer

- `DeleteUser` (`repository/audit_users.go`) prüft offene Schäden nicht: `benutzer_id` steht auf
  `ON DELETE SET NULL`, `check_damage_responsible` erlaubt beide Bezüge leer — eine offene
  Forderung verliert still ihren Verantwortlichen. Nahe A. **Schritt:** Löschen verweigern wie
  bei aktiven Ausleihen.
- `MarkCopyDefekt` (`repository/damage.go`) trägt ohne Schüler die klickende Bearbeiterin als
  Verantwortliche der Forderung ein. **Schritt:** zusammen mit dem Punkt davor klären, wer in
  `benutzer_id` steht; je ein Commit. Die Route dazu
  (`POST /api/buecher/exemplare/{id}/defekt`) ruft im Repo niemand auf (4.16) — dort zuerst
  entscheiden.
- Der Idempotenz-Schlüssel einer Bestellung überlebt eine Änderung des Warenkorbs
  (`orderStore.svelte.js`, `api/order_service.go`). Ging die Antwort verloren, wird der geänderte
  Warenkorb still zur alten Bestellung. Nahe A. **Schritt:** Schlüssel bei jeder Änderung neu
  vergeben.

### 5.2 Bescheid — vor dem ersten echten Bescheid

- Das Kassenjahr ist das Jahr der Frist (ein Dezember-Brief zählt ins Folgejahr).
- Die Frist ist serverseitig unbegrenzt; eine vergangene Frist macht den Bescheid sofort
  übergabefähig.
- Der Nachdruck liest Bank, Aufsicht, Schulanschrift, Geschäftszeichen und Schulleitung live aus
  den Einstellungen; das Gate `TestBescheidNachdruck_BleibtDerselbeBrief` ändert nur die
  Schüleranschrift. Ein Schnappschuss ist eine Schema-Erweiterung.
- `scripts/tabula_rasa.sql` leert `schadensersatz_nummern` nicht; die Bescheide fallen über
  `TRUNCATE … schueler … CASCADE` mit. Nach Tabula rasa sind alle Bescheide weg, der Nummernkreis
  läuft weiter. Vorher festlegen, ob genau das gewollt ist (Nummern nie recyceln).
- Der Elternbrief je Schadensfall (`GET /api/schadensfaelle/{id}/pdf`, `api/pdf.go`) prüft ebenfalls
  nicht, ob die Forderung auf einem Bescheid steht, und verlangt „bar in der Bibliothek". Die
  Oberfläche öffnet ihn seit dem 15.09.2026 nicht mehr (Mahnverfahren Stufe 1); über die Adresse
  bleibt er erreichbar. Fällt mit dem Entfernen der Altbriefe (5.4) weg, sonst vorher denselben
  Filter wie bei der Ersatzforderung.
- **Drei weitere Kalendertage in der Zeit der Datenbank (UTC), gefunden am 16.09.2026** beim
  Fix der Bescheid-Frist (die rechnet seitdem mit `sqlSchulHeute` in `repository/bescheid.go`).
  Bis 2 Uhr Berliner Zeit ist dort noch der Vortag:
  - Volljährigkeit im Bescheid-Vorschlag (`geburtsdatum <= CURRENT_DATE - INTERVAL '18 years'`,
    `repository/bescheid.go`): Am 18. Geburtstag gilt das Kind bis 2 Uhr noch als minderjährig.
  - Mahnlauf „höchstens einmal am Tag" (`letztes_mahndatum::date < CURRENT_DATE`,
    `api/mahnwesen_bulk.go`): Der Tag wechselt um 2 Uhr statt um Mitternacht.
  - „Heute zurückgegeben" im Mahnwesen (`DATE(rueckgabe_am) = CURRENT_DATE`,
    `repository/mahnwesen_repo.go`): Rückgaben zwischen 0 und 2 Uhr zählen zum Vortag.
  Je Stelle ein Commit mit demselben Zonen-Test wie `bescheid_frist_schulzeit_pg_test.go`.

### 5.3 Folgen der Übergabe (nach 4.4)

`POST /api/bescheide/{id}/uebergeben` setzt heute nur Status und Zeitpunkt
(`repository/bescheid.go`). Offen:

- Übergabe-PDF (Original und Sammelliste).
- Die Gates der Übergabe-Folgen.

### 5.4 Schadensersatz Teil A, Etappen 3 und 4 (nach 8.3)

Konzept: [mittel_konzept.md](mittel_konzept.md), Abschnitt 4.7.

- **Kreis-Rechnung:** zweite Variante des Renderers (Nummernkreis `SB-Jahr-lfd`, Frist, Tabelle,
  Hinweis auf Ersatzbeschaffung, Zahlungsweg aus den Einstellungen; ohne Referenznummer im
  Landesformat, ohne Rechtsbehelfsbelehrung). Solange die Bankverbindung des Schulträgers fehlt,
  steht sichtbar „(Bankverbindung des Schulträgers nicht hinterlegt)". Warnung in der
  Betriebsbereitschaft. Topf in die Referenznummer, sonst kollidieren Land und Kreis an der
  UNIQUE-Spalte. Heute lehnt der Server jeden Topf außer `land` mit 409 ab.
- **Altbriefe entfernen:** Elternbrief `pdf/schadensfall.go` ← `api/pdf.go`
  (`GenerateDamagePDFHandler`) ← Route in `api/routes_students.go` ← `useStudentProfile.svelte.js`;
  Rechnung `pdf/rechnung.go` ← `api/print.go` ← `GET /api/print/rechnung/{schueler_id}` in
  `api/routes_system.go` ← Knopf in `StudentProfileActions.svelte`; dazu
  `api/print_rechnung_pg_test.go` und `elternbrief_generiert*`. Der Eltern-Mahnbrief bleibt.
- **`DamageReportModal`:** Staffel-Vorschlag mit Herleitung statt Startwert 15 €, kein
  automatisches PDF-Fenster.
- **Doku:** FACHKONZEPT Abschnitt 3 (Mahnwesen ohne Bescheid) und 14 (PDF-Rechnung, Barzahlung am
  Tresen); SECURITY und VVT-Entwurf mit dem Zweck „Schadensersatz-Bescheid". Den VVT-Satz
  vorziehen, bevor die Schule den Entwurf beschließt (8.5).
- **Release** beim Abschluss.

### 5.5 Bestand, Katalog, Druck

- Massenlöschen `DELETE /api/books` hängt an `edit_books`, Einzellöschen an `delete_books`.
- `DeleteBooks` liest die Spuren vor der Transaktion.
- Titel-Etiketten drucken ausgesonderte Exemplare mit (`api/labels.go`).
- Buchetiketten haben keinen Ersatz für Zeichen außerhalb cp1252; ş und ł werden zum Punkt
  (`api/label_pdf.go`).
- Die Barcode-Höhe des Ausweises ist im Druck fest (`CardFace.svelte`).
- Die ISBN ist nur je Schreibweise eindeutig (mit oder ohne Bindestrich); ein CHECK auf den
  Jahrgang fehlt, „Jahrgang unbekannt" ist von der Vorgabe nicht zu unterscheiden. Erst Dubletten
  und Jahrgänge am Server messen (Einzeiler für Peter), dann Schema.

### 5.6 Schüler und LUSD

- Das Bearbeiten-Formular schickt das alte `abgaenger_jahr` mit, ein Klassenwechsel rechnet es
  nie neu. Vor der Versetzungs-Abnahme (7.7).
- Das Schülerfoto per Barcode wird auch für Schüler im Papierkorb ausgeliefert
  (`api/photo_serve.go`).
- Purge-Fehler kommen immer als 409 (`api/student_deleted.go`).
- LUSD: Zwei Zeilen mit gleichem Namen und Geburtsdatum, aber verschiedenen Klassen werden still
  zu einer Person; die Meldung „mehrdeutig" fehlt (dokumentierte Grenze). Vor der LUSD-Abnahme als
  Hinweis in der Vorschau.
- **Personen zwischen Schülern und Kollegium umtragen (Peter, 15.09.2026: selten, später).** Wer
  in der falschen Liste steht oder vom Schüler zur Lehrkraft wird, zieht mit Ausleihen, Schäden und
  Ausweisnummer um (wie Migration 072), kein reines Auswahlfeld: Ein Kollegiumsmitglied in der
  Schülertabelle gälte beim LUSD-Abgleich als Abgänger. Vorhanden: eine Ausweisnummer je Person
  über beide Tabellen (Migration 118) und die Personenart Lehrkraft/LiV im Kollegium (Migration
  119, nur in der Benutzerverwaltung sichtbar). Der Altsoftware-Lauf übergeht weiter Praktikanten,
  Sekretariat und „Im Ausland" (`internal/altsoftware/leser.go`).
- **Leserdatei und Rolle Leitung:** entschieden am 15.09.2026 spät, der Plan in Stufen steht in
  **5.16** und wartet auf Peters Freigabe. Kollegium bleibt unverändert: Selbstanmeldung über den
  Portal-Link, vormerken, Fehler melden, Bestand ansehen, kein Ausleihen im Portal.

### 5.7 Bestellwesen

- Der Wareneingang gruppiert nach Datum und dem aus `zustand_notiz` abgeleiteten Lieferanten statt
  nach `bestellung_id`: zwei Töpfe am selben Tag ergeben eine Gruppe, ohne Vorab-Barcode
  „Unbekannter Lieferant", das Datum ohne Schulzeitzone.
- Mail-Datum und Link-Frist stehen in Serverzeit.

### 5.8 LMF und Statistik

- Steht eine Klasse zweimal im Plan, nennen Ausleihe und Massenabgleich zwischen den Terminen
  verschiedene Fristen.
- Die Statistik hat keine Sequenznummer (eine langsame Antwort kann eine schnellere überholen) und
  keinen Fehlerzustand: Ein Query-Fehler ergibt eine leere Liste ohne Logzeile (`api/stats.go`).

### 5.9 Oberfläche

- Escape in einem offenen Select schließt den ganzen Dialog: `ui/Select.svelte` ruft nur
  `preventDefault`, `escapeSchliesst.js` prüft das nicht.
- Der Stift der Katalog-Kachel: `BuchKarte.svelte` sagt „öffnet die Akte",
  `e2e/cover-aendern.spec.js` sagt „öffnet die Titel-Verwaltung". Im Browser messen, einen
  Kommentar berichtigen.
- Eine Sperre am Gerät meldet „ausleihe für diese/n Schüler/in ist gesperrt: Gerät ist aktuell
  gesperrt", obwohl kein Schüler betroffen ist: `ErrBlocked` (`internal/service/loan.go`) trägt den
  Schülertext, `internal/service/device_service.go` hängt die Gerätemeldung an. Offen seit
  `3899cf18`.
- Schülerakte: Scheitert der Abruf des Kopfes (`GET /api/schueler/{id}` in 503 oder Netzfehler),
  bleibt die Akte leer — `StudentProfile.svelte` hat nach `{:else if st.profile}` kein `{:else}`.
  Die drei Listen daneben vermerken ihren Ausfall seit dem 15.09.2026 (1.5); der Kopf ist der
  verbliebene Eintrag in `fehlerausgang.test.js`. Ein `{:else}` mit `LadeFehler` braucht Platz:
  die Datei steht an der Größen-Ratsche (244 Zeilen). Gefunden beim Bau von 1.5.

### 5.10 Gates und Werkzeuge

- Keine Ratsche „Go liest, Compose reicht nicht durch" (nach 4.7); `docs/compose_variablen_test.go`
  prüft nur die Gegenrichtung.
- Die Schema-Gegenrichtung ist blind für UNIQUE, Teilindizes und RESTRICT; die Schema-Parität
  vergleicht Funktionen nur am Namen.
- Mindestens zehn Ratschen haben keine Zeile in der Landkarte von [sweeps.md](sweeps.md), u. a.
  `docs/werkzeuge_im_image_test.go`, `docs/compose_variablen_test.go`,
  `frontend-hygiene-dialoge/-ladekreis/-schalter/-tabellen.test.js`; Regel 7 hat keine Ratsche.
- Kein Gate gegen unbegrenzte Listen-Endpunkte.
- `api/search_debug_test.go` hat eine feste DSN auf die Entwicklungs-DB und einen Skip ohne Guard.
- Kein Rückweg für ältere Sicherungen beim Wechsel des `BACKUP_ENCRYPTION_KEY`;
  `cmd/rotate-encryption-key`, `cmd/altsoftware-import` und `cmd/seed` haben keine Tests. Vor einem
  Schlüsselwechsel oder der Altsoftware-Übernahme.
- `prettier --check` und `gofmt -l` laufen nur im pre-commit-Hook, nicht in CI.
- Das versionierte Image fragt keinen CI-Check ab: `.github/workflows/docker-publish.yml` prüft beim
  v-Tag nur das Muster und ob der Commit auf `main` liegt; ein Tag auf roter CI erzeugt
  `ghcr.io/uuuxy/bibliothek:x.y.z`, nur das Release (`release.yml`) bleibt aus. Die Produktion baut heute
  selbst (`update.sh`, `docker compose up -d --build`); ein Deploy aus dem Image wäre betroffen.
  Am Code geprüft am 13.09.2026. **Schritt:** das Image-Workflow dieselbe Pflichtliste abfragen
  lassen, mit Ratsche in `docs/umgebung_paritaet_test.go`.

### 5.11 Doku

- `abnahme_checkliste.md` spricht im Kopf von vier Flows, es sind fünf.
- Der Kopfkommentar von `frontend/e2e/m3-bauform.spec.js` nennt unter „Was dieses Gate nicht
  sieht" elf Overlays, die `Modal.svelte` nicht benutzen (StudentLockModal, DamageReportModal,
  WebcamCapture, OmniboxBlockAlert, …). Seit dem Durchgang bis zum 07.09.2026 (`dc99bad2`)
  nutzen mindestens `StudentLockModal` und `DamageReportModal` das Bauteil. Die Liste am Code
  nachziehen.
- HANDBUCH: Hinweis, dass im Vermerk des LMF-Plans keine Schülernamen stehen — er erscheint im
  Portal des ganzen Kollegiums und im PDF.
- `FACHKONZEPT.md` (zwei Stellen) und `invarianten.md` nennen `RueckgabeTerminFuerKlasse`, die
  `d3e86287` entfernt hat; nur Abschnitt 2.3 wurde angepasst.
- **Server-Pfad:** `DEPLOYMENT.md` (vier Stellen), `SECURITY.md`, `SCRIPTS.md` und der
  Kopfkommentar von `scripts/pruefe_secrets.sh` sagen `/opt/bibliothek`; auf dem Server liegt
  der Stack in `/root/bibliothek` (`cd /opt/bibliothek` → „No such file or directory", Peter am
  15.09.2026, `docker compose exec` aus `~/bibliothek` lief). Jede kopierte Anleitung scheitert
  am ersten Befehl. **Schritt:** die sieben Stellen auf `/root/bibliothek` — oder, falls Peter
  den Stack nach `/opt` umzieht, umgekehrt; bis zur Entscheidung ist die Doku falsch, nicht der
  Server.

### 5.13 Mahnverfahren: Stufe 3 (nach 4.4)

Das Modell seit dem 15.09.2026 (Stufen 1 und 2): Die Reiter „Alle ·
Akut fällig · Eskaliert" fragen „Wer hat Bücher zu spät?", der Reiter „Schadensersatz" fragt „Wer
schuldet Geld?". Solange das Buch als ausgeliehen gilt, steht das Kind links; sobald ein Verlust
oder Schaden gebucht ist, rechts — mit genau einem Stand und einem nächsten Schritt je Zeile. Der
Bescheid entsteht direkt aus den überfälligen Büchern; der Brief bucht ihren Verlust.

- **Stufe 3**: Folgen der Übergabe (5.3): Übergabe-PDF und Sammelliste für das Schulamt; E6 (4.4).
- Offen aus Stufe 2: Staffelbetrag als Vorschlag im `DamageReportModal` (5.4) — der Weg über die
  Akte fragt den Betrag weiter ohne Vorschlag.

### 5.12 Review der Commits vom 11.–14.09.2026 (14.09.2026)

Rund 85 Commits, von vier getrennten Prüfungen gelesen, die A-Funde selbst am Code nachgeprüft.
Ein A-Fund (1.5), sonst B und C; die Fixes selbst waren richtig, die Funde sind Nachbarn.

- **Rückkehr eines abgeschriebenen Buchs (`e9ac79e6`):** Im Zweig „reserviert für dasselbe
  Kind" ist die Reaktivierung committet, danach läuft `HandleUnifiedCheckout`; scheitert die an
  der Sperre (offene Forderung nach `uebergeben`), geht der Fehler zurück und die Antwort mit
  „Schulaufsicht informieren" wird verworfen. Merker und Liste stehen, der Satz an der Theke
  nicht. Nicht nachgestellt — und nicht nachstellbar: Der Zweig ist seit `daf6b370` (16.06.2026)
  ohne Schreiber, siehe 5.14 (tote Tür „Reserviert für:").
- **`bescheid_rueckkehr.go`:** Stornierungsgrund „Rückgabe am …" mit rohem `time.Now()`; im
  Container (UTC) zwischen 0 und 2 Uhr das Vortagsdatum. `schulzeit.Jetzt()` wie die Schwester in
  `order_pdf.go`.
- **Wächter „Ehemalige mit offenen Vorgängen" (`fa4a2113`):** Nur der Grundausdruck `AbgangSeit`
  ist mit der Löschuhr vereint; die Löschuhr rechnet zusätzlich `GREATEST(…, max(rueckgabe_am),
  max(Schadensfall))`. Ohne Außenwirkung, aber eine dritte Formulierung derselben Frage.
- **Lehrerportal, eigene Anliegen (`dfc9913a`):** Beim ERSTEN Laden ist der „alte Stand" leer;
  503 → kein Abschnitt, kein Zähler → das gestern geschickte Anliegen scheint verloren und wird
  doppelt geschickt. Dieselbe Klasse, die der Commit für drei andere Listen behoben hat.
- **Demo-Löschskript (`566b9fe3`):** löscht Schäden ECHTER Schüler auf Demo-Exemplaren mit, auch
  bezahlte und solche auf einem Bescheid (die Vorschau zeigt sie, das Skript sperrt nicht). Am
  13.09. auf dem Server mit Vorschau 0/0/0 gelaufen, also ohne Wirkung; vor einem zweiten Lauf
  eine Sperre „auf Bescheid → Abbruch" einbauen.
- **Zweiter Cover-Schreibpfad (`ddee5802` nicht mitgezogen):** `update_cover_handler.go` setzt
  `cover_url`, ohne das alte Upload-Cover zu löschen, und meldet ein unbekanntes Buch als 500.
  Gleiche Reihenfolgefrage in `cover_aktualisierung.go`, `endpunkte_cover_retry.go`,
  `cover_service.go`.
- **ISBN-Dublette (`260b1436`):** Der UNIQUE-Constraint fängt nur zeichengleiche Dubletten;
  geprüft wird auf einer bereinigten Kopie, gespeichert der Rohwert. `9783123456789` und
  `978-3-12-345678-9` sind zwei Titel. Ob das Frontend vor dem Senden bereinigt, ist ungeprüft.
- **Ersatzforderung (`436de459`):** Die neue 404-Begründung kommt als roher JSON-Body in den
  Toast (`useStudentProfile.svelte.js`, `String(e)`); der Mensch liest `Error: {"error":…}`.
- **Selbstanmeldung (`d9d84fd3`):** Ein abgelehnter Antrag (Konto bleibt inaktiv) liest
  dauerhaft „Zugang beantragt"; nur `aktiv = true` räumt `zugang_beantragt_am`. Ob gewollt, steht
  nirgends.
- **Ratschen mit Umgehungsweg, heute ohne offene Stelle:** UUID-Ratsche sieht `[]struct` ohne
  `dive`, `x := T{}`, Typen fremder Pakete und `q.Get(…)` nicht; Fehlerausgang-Scanner prüft Form 2
  (`?:`) nur mit `istOkZugriff`, nicht mit der UND-Kette; Schema-Gegenrichtung führt
  `lmf_termine.art -> lmf_plaene` doppelt mit falscher Begründung (Mengenvergleich macht es
  unsichtbar); `uuidPfadParameter` hat keinen Test.
- **`ActiveStudentList` (`dfc9913a`):** „Erneut versuchen" bekommt ohne Callback einen Leerlauf.

### 5.14 Rasterdurchgang 11.–15.09.2026 (15.09.2026)

104 Commits, alle zwölf Fragen über vier Schreibpfade (Bescheid/Schadensersatz, Offline-Theke,
Buch-Routen, Abmelden), benannte Fragen über sieben weitere. Die Gates liefen dabei grün:
golangci-lint 0, `go test ./...` mit den 197 PG-Tests, deadcode deckungsgleich, svelte-check 0/0,
Vitest 620/620. Die Commits vom 11.–14.09. deckt 5.12 schon ab; neu im Fenster sind die vom
15.09. (Offline Stufe 1, Mahnverfahren Stufe 2).

- **Tote Tür „Reserviert für:" — und ein NULL-Scan dahinter** (`internal/service/omnibox_service.go`,
  `versucheReaktivierung`): Der Zweig fragt `zustand_notiz` nach dem Präfix „Reserviert für:";
  geschrieben hat das zuletzt der Schreiber, der am 16.06.2026 mit `daf6b370` fiel (die
  3-Tage-Reservierung läuft seitdem über `bereitgestellt_exemplar_id`). Der Leser überlebte den
  Service-Refactor vom 20.06. Hinter der Tür liest `checkVormerkung` die nullbare Spalte
  `vormerkungen.notiz` in einen nackten `string` — und der Schreiber (`repository/vormerkung.go`,
  `NULLIF($2, '')`) legt jede Vormerkung ohne Notiz als NULL ab; `istBerechtigterReservierer`
  schluckt den Scan-Fehler und meldet „nicht berechtigt". Heute unerreichbar; sobald jemand die
  Notiz wieder schreibt, bekommt das Kind, das den Titel vorgemerkt hat, an der Theke 403
  „Reserviert für: <sein eigener Name>". Der Durchgang vom 15.09. hatte hier zuerst einen
  Idempotenz-Fund gesehen („5xx gibt den Schlüssel frei, obwohl `holeExemplarZurueck` schon
  committet hat") — die Folge stimmt, aber nur in diesem Zweig, und der ist tot; der Test dazu
  wurde deshalb nicht geschrieben. In Prod gezählt am 15.09.2026 (Peter, `docker compose exec
  postgres-db psql … WHERE zustand_notiz LIKE 'Reserviert für:%'`): **0**. **Schritt:** Der
  Zweig fällt samt `istBerechtigterReservierer`, `checkVormerkung` und dem Struct `vormerkung`
  mit Rückbau-Probe — zusammen mit Abschnitt 2, Commit 8, weil es derselbe Baustein
  `holeExemplarZurueck` ist; ein `coalesce` für die Notiz braucht es dann nicht mehr.
- **„Aktive Lehrkraft" steht zweimal:** `lower(rolle::text) = 'kollegium' AND aktiv = true` in
  `internal/service/device_service.go` (über `id`) und `repository/user.go` (über `barcode_id`).
  Dieselbe Regel, zwei Pakete, kein gemeinsames Prädikat — kommt eine Bedingung dazu (etwa
  „nicht gesperrt"), steht sie an einer Tür und fehlt an der anderen.
- **Zwei Uhren in `UeberfaelligeAusleihen`** (`repository/bescheid_verlust.go`): gefiltert wird
  mit `CURRENT_TIMESTAMP` (DB), die Staffel rechnet mit `schulzeit.Jetzt()` (Go). Wirkt nur am
  Schuljahreswechsel, dann um eine Stufe. Schwester des `time.Now()`-Punkts in 5.12.

Nachgestellt und **fallengelassen** — damit der nächste Durchgang sie nicht noch einmal findet:
`EmpfaengerFuerBescheid` ohne `deleted_at IS NULL` (Bescheid an ein Kind im Papierkorb —
`pruefeSchuelerLoeschbar` blockiert das Löschen bei offenen Ausleihen und unbezahlten Schäden, es
gibt also nichts für den Brief; Rest ist eine Regel in einer anderen Datei) · Rückkehr storniert
die Forderung, das Buch bleibt ausgesondert (beide Türen nehmen die Aussonderung zurück) ·
„Pool ODER Tx" nur behauptet (der Handler öffnet die Transaktion wirklich) · Rechte-Asymmetrie an
den Buch-Routen (`adminH` IST `RequireEditBooks`, nur der Name führt in die Irre) · Migration 115
droppt `idx_lmf_termine_plan` (der neue Unique-Index deckt dieselben Spalten in derselben
Reihenfolge, und alle Lesepfade filtern auf `plan_id` als Präfix).

### 5.15 Rasterdurchgang über die Stufe-2-Commits (15.09.2026, abends)

Sieben Code-Commits seit 5.14 (Idempotenz-Fristen bis Buch-Barcodes), am Code gelesen und jeder
Punkt am echten Postgres nachgestellt. Behoben am 15.09.2026 spät: vorgehende Theken-Uhr,
„Schlüssel bekannt", wiederholte Portion, Altsoftware-Etiketten und ausgesonderte Exemplare in der
Barcode-Liste (Einzelheiten in den Commit-Nachrichten). Die Nachstellung des Stand-Merkers liegt
weiter hinter dem Build-Tag `raster`: `TEST_DATABASE_URL=… go test -tags raster -run TestRaster_
./repository/`.

- **Frage, heute ohne Befund, nach dem Personenlauf neu — Ausweis-Formen gegen die Offline-Regel** (Frage 3). Der Plan für Stufe 3,
  Punkt 15 ordnet offline nach Vorsilbe: `S-`/`L-` Ausweis, `B-`/`LMF-` Buch, Ziffernfolge auf der
  Liste Buch, sonst unklar. Ein alter Schülerausweis liefert beim Scannen aber `B12345678901`
  (gemessen, Kopfkommentar in `api/buchbarcodes_handler.go`) — offline wäre er „unklar" und
  sperrte die Zuordnung, obwohl er eindeutig ist. Und stünde eine Ausweisnummer zugleich als
  Buch-Barcode im Bestand, buchte die Theke den Ausweis offline als Buch. Die Abfrage (lesend, nur
  Zahlen, lokal gegen den Stack geprüft):
  `docker exec bibliothek-db psql -U postgres -d bibliothek -c "SELECT (SELECT count(*) FROM schueler WHERE deleted_at IS NULL) AS schueler, (SELECT count(*) FROM schueler WHERE deleted_at IS NULL AND barcode_id LIKE 'S-%') AS schueler_s, (SELECT count(*) FROM schueler WHERE deleted_at IS NULL AND barcode_id ~ '^B[0-9]+$') AS schueler_b_ohne_strich, (SELECT count(*) FROM schueler WHERE deleted_at IS NULL AND barcode_id ~ '^[0-9]+$') AS schueler_ziffern, (SELECT count(*) FROM benutzer WHERE aktiv AND barcode_id LIKE 'L-%') AS personal_l, (SELECT count(*) FROM benutzer WHERE aktiv AND barcode_id IS NOT NULL AND barcode_id NOT LIKE 'L-%') AS personal_andere, (SELECT count(*) FROM schueler s JOIN buecher_exemplare e ON e.barcode_id = s.barcode_id) AS gleich_wie_buch_schueler, (SELECT count(*) FROM benutzer b JOIN buecher_exemplare e ON e.barcode_id = b.barcode_id) AS gleich_wie_buch_personal;"`
  Ergebnis auf dem Server (Peter, 15.09.2026): 32 Schüler, alle `S-`, keine Ausweisnummer gleich
  einer Buchnummer — die echte Schülerschaft steht dort noch nicht; nach dem Personenlauf neu zählen.
  **Empfehlung (Handbuch und Backup, 15.09.2026):** Altsoftware zählt Bücher und Leser getrennt, beide
  ab 1; im Backup ist jede Lesernummer zugleich eine Exemplarnummer. Altsoftware unterscheidet deshalb an
  der Form des Scans, nicht an der Zahl. Offline genauso: `S-`/`L-` und `B` mit Ziffern ohne
  Bindestrich sind ein Ausweis; `B-`/`LMF-`, ein 13-stelliges Altsoftware-Etikett (zurückgerechnet mit
  `frontend/src/lib/altsoftwareEtikett.js`) und eine Ziffernfolge auf der Liste sind ein Buch; nur was in keine Form passt, ist
  unklar und sperrt. Entscheidung Peter vor Stufe 3, Punkt 15.
- **B — Ausweis- und Buchnummer werden nur in der Altsoftware-Übernahme gegeneinander geprüft**
  (Frage 3). Seit dem 15.09.2026 vergibt der Personenlauf keine Nummer, die schon ein Buch trägt.
  Wer von Hand eine Ausweisnummer ändert (Schülerakte) oder ein Buch umetikettiert
  (`UpdateCopyBarcode`), wird nicht gebremst — und die Theke löst eine Nummer ohne Vorsilbe zuerst
  als Buch auf. Auf dem Server gibt es heute keine Überschneidung (Zählung oben).
- **B, am SQL belegt, kein Schaden gefunden — der Bewegungsstempel folgt einer Auswahl, nicht einer Regel** (Fragen 1, 3 und 7;
  `repository/bewegungsstempel_pg_test.go`). Aussondern, Bestandskorrektur, Schadensmeldung und
  Soft-Delete stempeln; „Verloren" und Reaktivieren im Status-Editor (`UpdateCopyStatus`), der
  Inventur-Abschluss (`FinishInventurSession`) und `repository/damage.go` stempeln nicht. Die
  Wirkung ist nach Lesart harmlos — ein Scan vor einer Verlustbuchung erklärt den Verlust eher, als
  dass er ihm widerspricht —, aber die Auswahl steht nirgends. Der Test prüft vier Schreiber als
  feste Liste; ein neuer Schreiber ohne Stempel bliebe grün. Durchgespielt: Ein Scan vor einer
  Verlustbuchung ohne Stempel bucht die Wirklichkeit (das Kind hatte das Buch), und Status-Editor
  wie Inventur weisen verliehene Bücher ohnehin ab.
- **B, Mechanismus bestätigt, heute ohne Auslöser — der Stand-Merker der Barcode-Liste rechnet mit dem Beginn der Transaktion** (Frage 6).
  `max(aktualisiert_am)` trägt `CURRENT_TIMESTAMP`, also den Transaktionsbeginn. Ändert eine lange
  Transaktion (Import) ein Etikett und committet nach einem kürzeren Schreiber, ändern sich weder
  Anzahl noch Maximum: 304, die Theke behält die alte Nummer. Nachgestellt:
  `TestRaster_StandMerkerUebersiehtLangeTransaktion` rot. Heute ändert aber nur
  `UpdateCopyBarcode` einen Barcode, als kurzer Einzelbefehl; Einfügen und Aussondern ändern die
  Anzahl. Erst ein Schreiber, der in einer langen Transaktion umetikettiert, macht es scharf — dann
  hieße die Folge „unklar".

Geprüft und in Ordnung: Rechte an den neuen Routen (Liste und Quittieren `view_students`; Tür,
Barcodes und Anzahl `perform_actions`) · Frist der quittierten Meldungen (Job und Rückstands-Wächter
über dasselbe Prädikat, Obergrenze 30 Tage auch bei 0 oder negativer Einstellung) · keine doppelte
Meldung je Schlüssel · ein Serverfehler je Eintrag wird „wiederholen", nicht Erfolg · Rückgabe vor
der Ausleihe fängt `check_return_date` · Sperrreihenfolge Schüler → Ausleihe → Exemplar im
Nachbuchen gehalten · Barcode-Liste ohne Personendaten, Löschen ändert den Stand über die Anzahl.

### 5.16 Leserdatei: Plan in Stufen (Stufen 1+2 erledigt, ab Stufe 3 neu gefasst am 16.09.2026)

Entschieden am 15.09.2026 spät (Peter): Die Rollen Admin, Leitung, Mitarbeiter und Helfer vergibt
der Admin; Kollegium bleibt das Portal. Wer eine Rolle hat, leiht an der Theke selbst aus, Helfer
nicht. Die Leserdatei ersetzt die Schülerdatei; Schüler / Lehrkraft / LiV steht in „Persönliche
Daten" und entscheidet nichts. Ersetzt die Entscheidung „Rollennamen bleiben" vom selben Abend.

Je Stufe: Rot-Test am alten Code, volle Suite mit Postgres, Nachweis am frisch gebauten Stack und
im Browser, dann Peters Freigabe.

**Das Modell, wie Peter es am 16.09.2026 beschrieb — am Code belegt, es stimmt überein:**

**Kollegium ist keine Rolle, sondern der Grundzustand.** Jede Lehrkraft meldet sich über „Mein
Portal" mit ihrer Schuladresse selbst an; der Admin schaltet frei, und damit ist sie im Grunde
niemand Besonderes — sie sieht den Bestand, merkt vor, meldet Fehler und leiht an der Theke auf
ihren Namen. Das sind erst einmal alle. Eine Rolle bekommt nur, wen der Admin an seiner
E-Mail-Adresse dazu erhebt: Leitung, Mitarbeiter, Helfer oder Admin — und dann genau die Rechte
dieser Rolle. Schüler stehen in einer eigenen Tabelle und kommen aus der LUSD; zwischen den beiden
Welten wechselt niemand.

Im Programm ist `kollegium` technisch ein Wert desselben Aufzählungstyps wie die Rollen
(`auth/selbstanmeldung.go` legt ihn an, inaktiv). Das ist in Ordnung, darf aber in der Oberfläche
nicht so aussehen: In der Rollenauswahl und im Rechte-Editor gehört Kollegium nicht neben Leitung
und Mitarbeiter, sondern davor — als „keine Rolle", der Ausgangszustand jeder Lehrkraft.

**Umgesetzt am 16.09.2026, nachdem Peter die Oberfläche angesehen hat.** Drei Befunde, alle drei
behoben:

1. Im Rechte-Editor stand Kollegium als vierte Spalte neben Leitung, Mitarbeiter und Helfer. Sie
   ist weg. Was das Kollegium darf, steht fest im Programm (`db/seed.go`): vormerken, den Bestand
   ansehen, Fehler melden. Das ist eine Produktentscheidung und kein Schalter je Schule.
2. In der Akte stand nirgends, ob jemand Schüler, Lehrkraft oder LiV ist — die Angabe gab es nur
   in der Kollegen-Hälfte. Sie steht jetzt in jeder Akte und lässt sich zwischen Lehrkraft und
   LiV ändern. Über die Schüler-Grenze geht sie nicht: Ein Schüler kommt aus der LUSD und bleibt
   Schüler.
3. An einem Kollegen liess sich keine Adresse nachtragen. Das lag nicht nur am fehlenden
   Bearbeiten-Knopf: `schueler` ist seit Migration 123 eine SICHT auf `leser` mit
   `WHERE art = 'schueler'`, und der Änderungspfad lief gegen sie — ein Kollege war dort nicht
   zu finden, das UPDATE traf null Zeilen, die Antwort war 404. Der Pfad schreibt jetzt auf die
   Tabelle; die Grenze zum Schüler hält der Handler mit einer Begründung statt mit einer 404.

**Eine Maske für jeden (Peter, 16.09.2026).** Der erste Bau blendete die Felder je nach Art ein
und aus — Peter: „warum eine andere maske als bei schülern? das ist doch schon wieder viel zu
kompliziert." Zwingend war davon fast nichts. Jetzt stehen für jeden dieselben Felder an derselben
Stelle; einem Kollegen sind nur drei davon verschlossen (sichtbar, aber nicht zu füllen):

- **Klasse und Abgangsjahr** — „eine klasse muss ja keinem lehrer/liv zugeordnet werden". Das
  Abgangsjahr leitet der Server aus der Klasse ab, beide gehören zusammen.
- **LUSD-ID** — die Datenbank verbietet sie einem Nicht-Schüler
  (`chk_leser_nur_schueler_werden_abgaenger`). Durch die LUSD kommen nur Schüler.
- Dazu die **Art** über die Schüler-Grenze, in beide Richtungen.

Geburtsdatum, Ausweisnummer, Postanschrift und Eltern-E-Mail stehen jedem offen und bleiben beim
Kollegen einfach leer. Das Gate dazu misst die FORM, nicht die Werte:
`frontend/src/lib/leserMaskeEineForm.test.js`.

**Offen dazu — zwei Kleinigkeiten, die niemanden aufhalten:**

**Eine Vorsilbe für Ausweise: `A-` (Peter, 16.09.2026).** Vorher gab es zwei, und beide
behaupteten etwas über die Person: `S-` aus Handanlage und LUSD-Import, `L-` aus dem
Altsoftware-Personenlauf. Seit der Leserdatei ist das falsch — wer jemand ist, steht in den
Stammdaten, nicht auf seinem Ausweis. Vergeben wird nur noch `A-`; der Scanner liest `S-` und
`L-` weiter, weil es Nummern von früher gibt und Nummern nie recycelt werden.

Die Vorsilbe BLEIBT, und der Grund ist wichtig genug, ihn festzuhalten: **Ohne Netz ist sie die
einzige Information, an der die Theke einen Buchscan von einem Ausweisscan unterscheiden kann.**
Offline gibt es niemanden zu fragen (`frontend/src/lib/stores/omnibox.svelte.js` reiht nur `B-`
ein). Altsoftware braucht sie nicht, weil dort Nummer und Scanwert zwei verschiedene Felder sind und
der Scanwert vom Kartenhersteller kommt (`FremdLeserNummer`) — dieses zweite Feld haben wir nicht.

**Im selben Zug ein echter Fehler behoben:** `generateImportBarcode` baute Ausweisnummern aus
`time.Now().Unix()%1000000` plus Zeilennummer. Der Zeitteil wiederholt sich alle **11,6 Tage**;
zwei Läufe im richtigen Abstand und ähnlicher Größe erzeugen dieselben Nummern, und der eindeutige
Index bricht dann den GESAMTEN Import ab. Dazu kannte der Generator die zweite Vergabestelle nicht
— ein Nummernkreis, zwei Zähler, der Fehler aus Migration 068 eine Tabelle weiter. Beide ziehen
jetzt aus `GetNextSequence` über `leser`, einmal je Lauf, mit Advisory-Lock.

Der alte Test war grün und konnte es nicht sehen: Er prüfte die Eindeutigkeit INNERHALB eines
Laufs, und die war nie das Problem. Das neue Gate steht an der echten Datenbank und über ZWEI
Läufe: `api/lusd_ausweisnummern_pg_test.go`, mit Rot-Probe.

**Nicht angefasst und mit Absicht offen:** der Nummernkreis selbst. Gemessen auf dem Testserver
(16.09.2026): Exemplare 1…122.127 (30.658 nackte Altsoftware-Nummern, 4.065 `LMF-`, 65 `B-`), Leser
33 Zeilen, genau EINE Nummer wäre ohne Vorsilbe doppeldeutig. Aus `altsoftware_sav.mdb` gemessen:
Exemplare 1…61.512, Leser 0…3.531 — 1.990 von 1.991 Lesernummern sind dort zugleich
Exemplarnummern. Altsoftware lebt damit, weil seine Scanformen sich unterscheiden (13-stellige EAN
gegen Herstellernummer). Ein gemeinsamer Nummernkreis ohne Vorsilben wäre möglich, brächte aber
nichts, solange die Offline-Theke die Vorsilbe braucht.

**Auch die AKTE hat jetzt eine Form (16.09.2026).** Sie hatte noch eine Weiche, das Formular
schon nicht mehr — dadurch konnte ein Kollege ein Geburtsdatum eintragen, das seine Akte nicht
anzeigte. `LeserPersoenlicheDaten.svelte` ist ersatzlos weg, eine Datei weniger; jeder Leser sieht
dieselben Angaben an derselben Stelle. Die Ausweisnummer steht nur auf der Karte links, nicht
zweimal. Dabei ist die zusammengelegte Ansicht ganz auf die **M3-Rollen** umgestellt worden
(Peter: „bei allen dingen bitte an google material 3 design denken") — 0 Palettenklassen in der
Datei, die Farb-Ratsche ist von 1724 auf 1704 gesunken.

Unterschiedlich sind nur noch HANDLUNGEN, und zwar nicht aus Geschmack: Zusammenführen und
Löschen schreiben gegen die Sicht `schueler` und träfen bei einem Kollegen null Zeilen. Solange
das so ist, bleiben die Knöpfe bei ihm weg — ein Knopf, der nichts tut, ist schlimmer als keiner.
Gate: `frontend/src/lib/leserAkte.test.js`.
- **ERLEDIGT am 16.09.2026: Doppelte Leserzeile durch die Selbstanmeldung.** Peters Lösung: Beim
  Anlegen einer Lehrkraft oder LiV ist die **Schul-E-Mail Pflicht**. Damit entsteht das Konto
  sofort, und weil der Anmeldeweg eine Zugangsanfrage NUR anlegt, wenn zu der Adresse gar kein
  Konto existiert, findet die spätere Selbstanmeldung genau diesen Eintrag. Es gibt kein zweites
  Mal.

  **Freigeschaltet** wird das Konto nur, wenn der Anlegende `manage_users` hat — sonst entsteht
  eine Zugangsanfrage wie bei der Selbstanmeldung. So bekommt niemand über die Leserdatei ein
  Recht, das ihm die Benutzerverwaltung verwehrt. Für einen Admin ist es ein Schritt statt zwei:
  Angemeldet wird über IMAP, ein Passwort speichern wir nicht, die Person kann sofort hinein.

  Nebenbei belegt und ausdrücklich als NICHT-Fehler festgehalten: Der Wächter
  `trg_benutzer_hat_leserzeile` ist ein BEFORE INSERT und liefe bei einem verworfenen
  `ON CONFLICT`-Insert ins Leere — seine Leserzeile bliebe als Waise stehen. Auf dem Anmeldeweg
  passiert das nicht, weil `legeZugangsanfrageAn` nur im `pgx.ErrNoRows`-Zweig aufgerufen wird.
  Gate dafür: `auth/selbstanmeldung_pg_test.go`.

  Offen bleibt der Fall der **Altbestände**: Kollegen, die vor dieser Änderung ohne Adresse
  angelegt wurden. Für sie warnt die Zeile über der Benutzertabelle bisher nur bei gleichnamigen
  KONTEN aus Altsoftware (`@altsoftware.invalid`), nicht bei einer Leserzeile ohne Konto. Reparierbar
  sind sie seit heute (Zusammenführen), gefunden werden sie noch nicht von allein.

- **Nicht mehr aktuell, hier nur als Geschichte:** Ein Kollege,
  der von Hand angelegt wurde („Neuer Leser" erzeugte eine Leserzeile OHNE Konto) und sich danach
  selbst anmeldet, stand zweimal in der Leserdatei. `legeZugangsanfrageAn` schreibt das Konto
  (`auth/selbstanmeldung.go`), und der Wächter `trg_benutzer_hat_leserzeile` legt dazu eine
  FRISCHE Leserzeile an, ohne zu prüfen, ob die Person schon dasteht. Ergebnis: Ausweis und
  Ausleihen am ersten Eintrag, die Anmeldung am zweiten. Der Name stammt aus dem Teil vor dem @
  (`namenAusAdresse`), die Schreibweisen müssen also nicht einmal übereinstimmen.

  Halb abgefangen: `UserManagementZugangsanfragen.svelte` nennt einen gleichnamigen Eintrag — aber
  nur für aus Altsoftware übernommene KONTEN (`@altsoftware.invalid`). Ein von Hand angelegter Kollege
  ohne Konto fällt durch. Zu klären, bevor viele Kollegen sich anmelden: entweder derselbe Hinweis
  auch gegen Leserzeilen ohne Konto, oder die Freischaltung bietet das Zusammenführen an.

  **Entschieden bleibt dabei (16.09.2026):** Die E-Mail eines Kollegen wird NICHT in
  `leser.eltern_email` abgetippt. Die Spalte gehört dem LUSD-Import (Exportspalte
  `erziehungsberechtigte_email`) und heisst auch in der DSGVO-Auskunft „Eltern-E-Mail". Die
  Adresse eines Kollegen steht eindeutig am Konto (`benutzer.email`, UNIQUE lower(email)); eine
  zweite Kopie ohne Eindeutigkeit und ohne Abgleich wäre die zweite Tür zu derselben Identität.
  Wenn sie in der Akte sichtbar sein soll, dann gelesen vom Konto über `benutzer.leser_id` und
  nicht änderbar.

- **Zusammenführen kann jetzt auch Kollegen (16.09.2026, erledigt).** Es las und schrieb gegen
  die Sicht `schueler`; ein doppelt stehender Kollege war deshalb von NIEMANDEM zu reparieren,
  auch nicht vom Admin. Läuft jetzt auf `leser`. Das Recht ist unverändert (`merge_students`:
  Admin und Leitung ab Werk, Mitarbeiter nur wenn freigeschaltet).

  Dabei fiel ein Schutz weg, den die Sicht zufällig gestellt hatte: dass sich ein Kollege nicht
  mit einem SCHÜLER verschmelzen lässt. Das wäre unrettbar — Zusammenführen löscht die Quelle.
  Die Grenze steht jetzt ausdrücklich im Code (`ErrZusammenfuehrenVerschiedeneArten`), die
  Trefferliste bleibt auf derselben Seite, und Lehrkraft und LiV dürfen sich treffen (die
  Selbstanmeldung legt jeden als „lehrkraft" an, auch eine LiV). Klasse und Abgangsjahr werden
  beim Schreiben an die Art gepaart — ein leerer String in `klasse` verletzt den Fremdschlüssel
  auf `klassen(name)`. Gate: `api/leser_zusammenfuehren_kollegium_pg_test.go`, mit Rot-Probe.

- **Zwei tote Türen bleiben, mit Absicht:** Papierkorb (`repository/audit_users.go`) und
  Papierkorb-Ansicht (`api/student_deleted.go`) schreiben weiter gegen die Sicht. Sie sind für
  einen Kollegen nicht erreichbar (die Gefahrenzone wird ihm nicht angezeigt), und das soll
  vorerst so bleiben: **Vorher ist zu klären, was mit dem KONTO geschieht**, wenn die Leserzeile
  eines Kollegen in den Papierkorb wandert. Heute zeigte das Konto auf eine gelöschte Zeile.
  Der Schreibweg ist absichtlich NICHT mit umgehängt worden — er würde sonst über die API
  erreichbar, bevor diese Frage beantwortet ist.

Daraus folgt für den Rest des Plans: Das versteckte Feld „Personenart" widerspricht diesem Modell
und fällt in Stufe 3 weg (deshalb findet heute ein Admin ohne dieses Feld die Theke nicht). Die
Leserdatei in Stufe 4 ist eine ANSICHT über beide Tabellen — sie legt Konten nicht an und schaltet
keine frei; das bleibt in „Benutzer & Rechte".

**Am Code gelesen (15.09.2026):**

- Schüler und Lehrkräfte stehen in zwei Tabellen: Schüler in `schueler` (aus der LUSD), Lehrkräfte
  und alle Konten in `benutzer`; eine Ausleihe zeigt auf genau eine davon. Die Leserdatei zeigt
  beide an einem Ort, sie legt die Tabellen nicht zusammen. Wer von Schüler zu Lehrkraft wechselt,
  zieht mit Ausleihen, Schäden und Ausweisnummer in die andere Tabelle um — das ist Stufe 5.
- Wer an der Theke als Lehrkraft ausleiht, entscheidet eine Regel für Theke, Buch- und
  Geräteausleihe und Nachbuch-Tür (`repository.SQLAktiveLehrkraft`): Personenart gesetzt und aktiv.
  Lokal haben 1 Admin und 3 Mitarbeiter keine Personenart und finden die Theke deshalb nicht.
- Die Rolle ist ein fester Aufzählungstyp (`benutzer_rolle`). Die Rechte je Rolle stehen in
  `role_permissions` und in der Vorgabe `db/seed.go`; die Vorgabe schreibt nur fehlende Zeilen und
  erreicht eine bestehende Anlage deshalb nur über eine Migration.
- Am Rollennamen hängen: die Weiterleitung nach der Anmeldung (`authStore.svelte.js`: nur admin und
  mitarbeiter kommen in die volle Oberfläche), `normalisiereBenutzerRolle`, die Rollenauswahl und
  die festen Spalten im Rechte-Editor.
- Eine Lehrkraft hat keine Akte. Ihre Ausleihen sieht man nur an der Theke nach dem Scan, ihre Daten
  pflegt die Benutzerverwaltung (`manage_users`), mit Schutz für Admin-Konten und die E-Mail (die
  E-Mail ist die Anmeldung).
- „Systempflege" ist kein eigenes Recht. Was nur der Admin braucht, heißt `manage_users` (Benutzer &
  Rechte) und `manage_settings` (Einstellungen).

**Stufe 1 — vorhandene Fehler: erledigt am 16.09.2026 (Nachweis am Stack und im Browser)**

Klassenauswahl beim Anlegen, Meldung zu Klasse „Lehrer", Theken-Texte zur Lehrkraft, Meldung beim
Löschen eines Kontos mit ausgeliehenen Büchern und der Altsoftware-Treffer bei der Zugangsanfrage
(Einzelheiten in den Commit-Nachrichten). Der vermeintlich
tote Rückgabe-Zweig ist nicht tot und steht jetzt unter Stufe 3.

**Stufe 2 — Rolle Leitung: gebaut am 16.09.2026, am Browser nachgewiesen**

Migration 121 (ENUM-Wert), 122 (Rechte ab Werk, aus den ADMIN-Zeilen abgeleitet statt
abgeschrieben), Rolle in `auth` und `normalisiereBenutzerRolle`, Rollenauswahl, Spalte im
Rechte-Editor, Rollen-Abzeichen. Die Login-Weiche entscheidet jetzt am Recht
(`perform_actions`) statt an einer Aufzählung von Rollennamen — die nächste Rolle braucht
diese Stelle nicht mehr. Nachweis: `frontend/e2e/rolle-leitung.spec.js` meldet eine Leitung
am frisch gebauten Stack an und prüft Menü UND Server.

**Ein Fund aus diesem Nachweis, der eine Entscheidung braucht:** „Alles außer Benutzer &
Rechte und Einstellungen" lässt sich nicht als ein Recht bauen, weil „Einstellungen" kein
Recht ist, sondern ein Sammelpunkt über sechs Kategorien mit verschiedenen Rechten. Die
Leitung sieht den Menüpunkt deshalb weiter und darf darin LUSD & Versetzung,
Datenverwaltung, LMF-Aktionen und Lieferanten bedienen; verschlossen sind Schule, Fristen
und Mailversand (`manage_settings`) sowie Benutzer & Rechte (`manage_users`). Das ist die
Lesart, die zur Rolle passt — wer die Bibliothek führt, braucht den LUSD-Import.

**Entschieden am 16.09.2026: Es bleibt dabei.** Peter hat die Lesart bestätigt und
nachgefragt, ob auch diese vier Kategorien zugehen sollen. Sie sollen nicht: Dieselben
Rechte öffnen Menüpunkte in der Verwaltung, die Rolle verlöre dort mit — und eine Leitung
ohne LUSD-Import kann die Bibliothek nicht führen. Ein Menüpunkt ist eben kein Recht,
sondern ein Sammelpunkt; was wirklich gilt, beweist die Antwort des Servers.

**NEU ENTSCHIEDEN am 16.09.2026 (Peter): Alle Leser in EINE Tabelle, jeder darf ausleihen.**

Peters Worte: „lass es uns zusammenlegen, momentan läuft das System ja noch gar nicht real
sondern nur im Test" · „eigentlich ist Punkt 3 doch egal, wenn wir sagen würden, alle können
sich ausleihen was sie wollen" · „oder du löschst eine, die Daten sind egal". Dazu die
Richtigstellung, dass auch der Hetzner-Server nur sein Test-Server ist — es gibt keine Anlage
im echten Betrieb. Gezählt dort: 32 Schüler, 9 Konten, 0 Ausleihen auf Konten. Echt ist allein
der Katalog.

Damit fällt die alte Stufe 3 („wer darf ausleihen") weg: Wenn alle Leser in einer Tabelle
stehen, ist die Frage nicht mehr „welche Rolle", sondern „ist das ein aktiver Leser". Die
Rolle sagt dann ausschließlich, was jemand im Programm TUN darf.

**Die Schritte heißen ab hier beim Namen, nicht mehr bei der Nummer.** Ich hatte die frei
gewordene Nummer 3 für etwas anderes weiterverwendet — dieselbe Nummer für zwei verschiedene
Sachen ist genau die Verwechslung, die ein Plan verhindern soll (Peter, 16.09.2026: „wieso
jetzt Stufe 3? ich dachte die löst sich auf“). Erledigt sind die beiden ersten Schritte: die
vorhandenen Fehler und die Rolle Leitung.

**Die Form (freigegeben: „ok go"): eine Lesertabelle, Konten bleiben Konten.**

Die Schülertabelle wird zur Lesertabelle: ein Feld „Art" (Schüler · Lehrkraft · LiV), Klasse
für Nicht-Schüler leer. Eine Ausleihe zeigt auf EINEN Leser — eine Spalte statt zwei. Eine
Suche, eine Liste, ein Mahnwesen, ein Ausweisdruck.

Die Kontentabelle bleibt daneben und tut nur noch, wofür sie da ist: Anmeldung und Rechte.
Jedes Konto zeigt auf seine Leserzeile. Nicht aus Vorsicht, sondern weil sonst drei fremde
Dinge in einer Tabelle lägen: wer ein Leser ist, wer sich anmelden darf, und wer eine Buchung
AUSGEFÜHRT hat. Von den 14 Verknüpfungen auf die Kontentabelle heißen die meisten
„Bearbeiter", nicht „Ausleiher" — ein Kollege soll als Leser verschwinden können, ohne dass
die Spur seiner Buchungen verschwindet.

**Schritt „Die Lesertabelle“ (additiv, verwirft nichts)**

- Migration: `art` an der Schülertabelle (`schueler` | `lehrkraft` | `liv`, Vorgabe `schueler`),
  `klasse` und `abgaenger_jahr` nullbar für Nicht-Schüler, `benutzer.leser_id` als Verknüpfung.
  Für jedes Kollegiumskonto entsteht eine Leserzeile; die Ausweisnummer zieht mit (der
  Nummernkreis ist seit Migration 118 über beide Tabellen eindeutig, es kann also keine
  Kollision geben).
- **Der Schutz, der hier nicht fehlen darf:** Der LUSD-Abgleich setzt heute „Abgänger" und
  „gesperrt" über die ganze Tabelle (`api/lusd_apply.go`). Stehen Kollegen darin, würde ein
  Import, der sie nicht kennt, sie als Abgänger markieren. Das muss die Datenbank verhindern,
  nicht ein WHERE: Prädikat auf `art='schueler'` UND ein Wächter, der ein Anfassen von
  Nicht-Schülern durch den Abgleich unmöglich macht. Dasselbe für den Löschjob
  (`[[loeschfristen-eine-quelle]]`: Wächter = Löschjob-Prädikat).
- Rot-Test: Ein Import ohne die Kollegen markiert sie NICHT als Abgänger; der Löschjob fasst
  sie nicht an.


**Gebaut am 16.09.2026: Die Tabelle heißt `leser`, `schueler` ist eine Sicht darauf.**

51 Abfragen in 30 Dateien lesen `FROM schueler` und meinen „Schüler“. Statt jede einzelne
um `art = 'schueler'` zu ergänzen — und eine zu übersehen — zeigt die Sicht nur Schüler.
Alle 51 behalten damit ihre Bedeutung, ohne angefasst zu werden, und können einen Kollegen
weder sehen noch anlegen (`WITH CHECK OPTION`). Vorher an Postgres 18 nachgemessen:
`FOR UPDATE`, `INSERT ... RETURNING`, `UPDATE` und `DELETE` gehen durch die Sicht;
`TRUNCATE` nicht (vier Test-Helfer nennen deshalb `leser`).

Damit ist der frühere letzte Schritt „Umbenennen“ **erledigt** — er war nicht der
Abschluss, sondern das Mittel. Zwei Stellen hätte die Umbenennung still beschädigt: der
Ausweis-Wächter (er vergleicht den Tabellennamen und hätte die falsche Tabelle geprüft —
zwei Personen mit derselben Ausweisnummer) und die von Postgres selbst erzeugten
Constraint-Namen, die beim Umbenennen nicht mitwandern.

**Schritt „Eine Ausleihe, ein Leser“ — gebaut am 16.09.2026 (Migration 125).**

Jedes Konto hat jetzt eine Leserzeile, und der Ausweis gehört dorthin. Weggefallen sind:
die zweite Ausleiher-Spalte samt ihren Zwillingen bei Nachbuch-Meldungen und
Schadensfällen, `benutzer.barcode_id`, `benutzer.personenart`, die Regel
`SQLAktiveLehrkraft`, der Kreuz-Wächter für Ausweisnummern (Migration 118) und der
Personenart-Wächter (120). Ausleihen darf jetzt jeder aktive Leser — damit findet auch
das Admin-Konto die Theke.

Der Zweig „angemeldetes Konto scannt ein freies Buch → Ausleihe auf sich selbst" ist ganz
gefallen: Wer Rückläufer sortiert, buchte sich sonst versehentlich Bücher auf den eigenen
Namen. Ausgeliehen wird über den Ausweis.

**Drei Stellen, an denen ein Schutz nur zufällig bestand** und beim Zusammenlegen still
weggefallen wäre — alle drei stehen jetzt ausdrücklich da:

- Die Befristung der Lesehistorie hätte auch dem Kollegium seine Ausleihhistorie genommen
  (sie hing daran, dass eine Lehrerausleihe keine `schueler_id` hatte).
- Der Flur-Monitor hätte einen Klassensatz an eine Lehrkraft als 30 Leser gezählt — das
  Klassenbuch der 7 wäre „Buch des Monats" geworden.
- Das Mahnwesen hätte Kollegen angemahnt. Es liest weiter die Sicht `schueler`.

**Ein Fehlgriff im eigenen Bau, am Test aufgefallen:** Eine schreibende CTE
(`WITH neu AS (INSERT …) UPDATE …`) sieht ihre eigene Zeile noch nicht — der Ausweis wäre
still nirgends gelandet. Jetzt zwei Anweisungen, und jedes UPDATE prüft, dass es wirklich
eine Zeile getroffen hat.

**Drei Fragen an den Betrieb (Peter), die dieser Umbau bewusst NICHT beantwortet hat.**
Überall gilt weiter das Verhalten von vorher:

1. **Wie lange darf ein Kollege ein Buch behalten?** Heute ein Jahr — das war die Regel für
   die Dauerleihe fürs Unterrichten. Wer sich einen Roman mitnimmt, behält ihn damit
   genauso lange wie einen Klassensatz.
2. **Soll die Befristung der Lesehistorie auch fürs Kollegium gelten?** Heute nein.
3. **Sollen Kollegen gemahnt werden?** Heute nein.

**Schritt „Theke und Leserdatei“ — gebaut am 16.09.2026, wartet auf Peters Blick**

Die Namenssuche an der Theke findet jeden Leser und nennt seine Art am Treffer. Der
Menüpunkt heißt „Leserdatei“, die Liste führt Schüler und Kollegium mit einer Spalte Art
und einer Suche über alle. Ein Kollege hat eine Akte — an der Theke dieselbe wie ein
Schüler, mit seinen Ausleihen und dem Ausweisdruck. „Neuen Leser anlegen“ fragt zuerst
nach der Art und legt für eine Lehrkraft eine Leserzeile ohne Konto an. Das Feld
Personenart war schon mit Migration 125 aus der Benutzerverwaltung gefallen.

Vier Dinge, die beim Bauen auffielen und mit erledigt sind:

- Die Auswahl eines Treffers schickte die Ausweisnummer los. Ein Kollege aus der
  Selbstanmeldung hat keine — der Klick tat sichtbar gar nichts. Jetzt geht die ID hinaus.
- Ein markierter Kollege fiel lautlos vom Etikettenbogen: Der Druck gelang, der Bogen war
  nur kürzer.
- Sperren antwortete bei einem Kollegen mit „nicht gefunden“, und sein Passbild wurde
  gespeichert, aber nie ausgeliefert.
- Der Nummerngenerator las die Sicht `schueler` und hätte eine Nummer, die an einem
  Kollegen hängt, ein zweites Mal ausgegeben.

**Was ein Kollege in seiner Akte NICHT hat** — die Türen dahinter lesen alle die Sicht
`schueler` und gehören der Schülerarbeit. Sie sind deshalb ausgeblendet statt kaputt:

- Kontoauszug, Ersatzforderung und DSGVO-Auskunft.
- Bearbeiten und Löschen. Name und Ausweisnummer eines Kollegen mit Konto führt die
  Benutzerverwaltung — eine zweite Tür zur selben Identität soll es nicht geben. Eine
  Leserzeile OHNE Konto (aus dem Anlegen-Dialog) lässt sich damit aber auch nicht mehr
  korrigieren oder entfernen; das ist der nächste kleine Schritt, wenn er gebraucht wird.
- Zusammenführen (das löst LUSD-Dubletten) und das Abgangsjahr.

**Schritt „Umbenennen“ — erledigt am 16.09.2026, als Mittel statt als Abschluss (siehe oben).**

**Entschieden (Peter, 15.09.2026): Die Rolle legt der Admin fest, alle anderen sind Kollegium.**
Daraus folgt für den Bau:

1. Kollegium bekommt an der Theke weiter Bücher auf seinen Namen und steht in der Leserdatei.
2. Die Leitung startet mit allen Rechten außer „Benutzer & Rechte" und „Einstellungen"; was nicht
   passt, nimmt der Admin im Rechte-Editor weg.
3. Eine Lehrkraft, die die Bibliothek in der Leserdatei anlegt, bekommt ihre Schul-E-Mail. Die
   Anmeldung erkennt eine Person nur an der E-Mail (`auth/handlers.go`); ohne sie entsteht bei
   der ersten Selbstanmeldung ein zweiter Eintrag. Das Konto ist aktiv, damit sie ausleihen kann,
   und kommt damit ohne Freischaltung ins Portal.

### 5.17 Rasterdurchgang über den 15. und 16.09.2026 (Funde vom 16.09.2026)

Die zwölf Fragen über alle Änderungen beider Tage. Die Commits vom 15.09. hatten ihren
Durchgang am selben Abend (5.15); alles ab Mitternacht — Rolle Leitung, Migrationen 121 bis
125, Leserdatei, Theken-Suche — war ungeprüft. Gates beim Durchgang: golangci-lint ohne
Befund, svelte-check 0/0, Frontend-Tests 668 grün, Go-Suite mit echtem Postgres grün.

**1. Der Nachweis, dass der LUSD-Import keinen Kollegen zum Abgänger macht, liegt unverfolgt
im Arbeitsbaum.** `api/lusd_import_kollegium_pg_test.go` (205 Zeilen, grün) ist nicht in Git:
CI kennt ihn nicht, ein `git clean` wäre ihn los, und damit hinge der einzige Test über den
GANZEN Importweg mit Kollegium im Bestand an einem Arbeitsverzeichnis. Er gehört committet —
hier nicht getan, weil eine zweite Sitzung im selben Verzeichnis arbeitet und die Datei
gehören könnte.

Nebenbefund zur Arbeitsweise, kein Programmfehler: Derselbe Test fiel in EINEM von sieben
Volldurchgängen mit „Vorschau, Abgänger: []". Die Erklärung steht im Zeitstempel — die Datei
wurde um 13:23 geschrieben, mitten zwischen meinem roten (13:22) und meinem grünen Lauf. Der
rote Lauf hat also eine Zwischenfassung übersetzt, nicht dieselbe Datei. Danach dreimal in
Folge grün. Lehre wie am 15.09.: Vor der Deutung eines roten Laufs erst `git status` und `ps`
(`[[parallelsitzung-zerschiesst-e2e]]`).

**2. Ein Kollege bekommt eine Forderung, die in keiner Liste steht.** „Verlust/Schaden melden"
steht in seiner Akte (`StudentProfile.svelte`, nur am Recht `bearbeiten`, nicht an der Art),
und `meldeSchaden` nimmt den Schuldner aus der Ausleihe — die Forderung entsteht also. Am
echten Postgres nachgestellt: In seiner Akte steht sie (1), im Reiter „Schadensersatz" nicht
(0, `bescheid_ausstehend.go` verbindet mit der Sicht `schueler`), und „Bescheid erstellen"
antwortet „Schüler nicht gefunden" (404), weil `EmpfaengerFuerBescheid` dieselbe Sicht liest.
Das Geld ist offen und taucht in der Übersicht nie auf. Zu entscheiden ist zuerst, ob ein
Kollege überhaupt einen Bescheid bekommt; danach entweder die Liste um ihn erweitern oder die
Türen in seiner Akte schließen.

**3. Zwei Einträge desselben Kollegen lassen sich nicht zusammenführen.** Der neue Anlege-Dialog
warnt genau davor („Ein zweiter Eintrag teilt ihre Ausleihen auf zwei Akten") — der Weg zurück
fehlt aber: Kandidatensuche und Zeilen-Lader im Zusammenführen lesen die Sicht `schueler`
(`repository/schueler_zusammenfuehren.go`), finden einen Kollegen also nicht.

**4. Die Art eines Kollegen ist nicht mehr änderbar.** Der Trigger `konto_hat_leserzeile`
(Migration 125) legt für jedes neue Konto eine Leserzeile mit `art = 'lehrkraft'` an; ein LiV,
der sich selbst anmeldet, steht damit dauerhaft als Lehrkraft in der Leserdatei. `art` wird von
keinem Änderungspfad geschrieben (`api/student_update.go` kennt das Feld nicht). Gefragt wird
die Art nur beim Anlegen von Hand.

**5. Ein Kollege kommt nicht mehr aus der Leserdatei heraus.** Das Löschen ist in der Akte für
Kollegen ausgeblendet (richtig so), und `DeleteStudent` schreibt auf die Sicht `schueler` —
für einen Kollegen also 0 Zeilen und „student not found". Wird sein KONTO gelöscht, bleibt die
Leserzeile samt Ausweisnummer stehen (`benutzer.leser_id` steht auf ON DELETE SET NULL, und die
Prüfung davor verweigert nur bei offenen Ausleihen). Ein zweites Konto derselben Person erzeugt
dann über den Trigger eine zweite Leserzeile — siehe Fund 3.

**6. Zahlen in `docs/invarianten.md` sind veraltet (Kategorie C).** Dort stehen 35 Fremdschlüssel
mit Löschwirkung, 42 CHECK-Bedingungen und 21 Trigger; die Listen im Gate führen inzwischen 39,
23 und 22 Einträge, und der Kommentar am Trigger-Inventar spricht weiter von „den neunzehn".
Das Gate selbst ist grün und gepflegt — nur der erklärende Text daneben nicht.

**Was der Durchgang ausdrücklich in Ordnung fand:** die Sicht-Falle (`CREATE VIEW … SELECT *`
friert die Spalten ein) hat ihr eigenes Gate (`db/sicht_schueler_vollstaendig_pg_test.go`); das
Gegenrichtungs-Inventar ist zu allen zehn Migrationen nachgezogen; die Rechte der Leitung sind
abgeleitet statt abgeschrieben (Migration 122 aus den ADMIN-Zeilen, `db/rolle_leitung_test.go`
aus der Vorgabe); Mahnlauf, LUSD-Abgleich und Löschjob lesen weiter Schüler; die Dauerleihe
hängt jetzt an der Art statt an der Tabelle; der Name eines Kontos und seiner Leserzeile werden
in einer Transaktion geschrieben, und ein stiller Null-Treffer ist dort ein Fehler.

---

## 6. Beobachten und Kategorie C (nur mit Anlass)

### 6.1 Beobachtungen

- Die Sperrprüfung liest aus dem Pool, während die Checkout-Transaktion mit `FOR UPDATE` offen ist
  (drei Abfragen über eine zweite Verbindung). Bei `MaxConns = 50` ohne Wirkung; beim Nachbuchen
  vieler Ausleihen (Abschnitt 2) beobachten.
- `pg_dump` und `psql` werden im Backup und in der Restore-Probe per Namen über `PATH` aufgelöst:
  keine Shell, keine Injection, im Container ist `PATH` fest.
- `golang.org/x/crypto/openpgp` (`GO-2026-5932`): kein Fix verfügbar, transitiv, kein Aufrufer im
  eigenen Code.
- Designer: Wer den Browser binnen 800 ms schließt, verliert die letzte Auto-Save-Änderung;
  `sendBeacon` bewusst nicht gebaut.
- Migration 082 (Dedupe der Vormerkungen) verlor den neueren `abholbereit`-Eintrag; auf Prod
  gelaufen, nur relevant für eine weitere gewachsene Datenbank.
- Die Rate-Limiter-Maps räumen erst ab 5.000 Einträgen; nur mit vielen frischen Adressen ein
  CPU-Thema.
- ZAP am 05.09.2026: `style-src 'unsafe-inline'`, `csrf_token` ohne HttpOnly, „Suspicious
  Comments" — alle drei dokumentierte Entscheidungen.
- `startGDPRWorker` (`main.go`) ruft nur die Leihen-Anonymisierung und die Abgänger-Löschung;
  `RunGDPRAnonymizeOldData` läuft allein im Cron. Keine Wirkung erkennbar, die Doku beschreibt
  beide Wege.
- Portal: Das Menü „Mein Portal" verlangt `create_reservations`, `GET /api/lmf-termine` nur eine
  Sitzung — bewusst, der Inhalt ist PII-Stufe 0.
- Ausfallmatrix A3 und B4; A3 erst nach S3 (7.3).

### 6.2 Kategorie C

- Die Ferientabelle 2027–2030 (`pkg/lmfplan/ferien.go`) ist eine ungeprüfte Abschrift; der
  Horizont-Test wird ab 2029 rot. Beim nächsten KMK-Beschluss gegen die Quelle prüfen.
- Browser-Gates: Die M3- und axe-Gates öffnen die Planer-Dialoge nicht, axe misst nur den
  Anfangszustand; kein Screenreader-Durchgang; der Ausweis-Designer geht nur per Maus.
- 17 Bestandsstellen bauen ihr Cover selbst (Liste in `frontend-hygiene-cover.test.js`, darunter
  `KlassenBuchKachel` im Portal). Umstellen beim fachlichen Anfassen, nicht in einem Rutsch.
- 3.000 Titel ohne ISBN: `inventur.SucheTextDNB` nur mit Bestätigung durch einen Menschen
  verdrahten.
- `scripts/backup.sh` exportiert die ganze `.env` — als einziger Punkt hier mit leichtem
  Sicherheitsbezug zuerst.
- Tote CSS-Klassen in `altlasten.css`; toter `logout()` in
  `frontend/src/inventur/lib/store.svelte.js`.
- Zwei Regexe für die LMF-Kennung (`pkg/lmf/lmf.go`, `internal/service/import_lmf.go`).
- `migrations/110_schadensersatz_bescheide.sql` nennt drei Barzahlungs-Briefe, es sind zwei;
  eingespielte Migrationen bleiben unverändert.
- Knopfzeile über den Reitern (Mahnwesen): kommt aus dem gemeinsamen Seitengerüst; Anlass wäre ein
  Rundgang über das Gerüst.
- Drei handgebaute Pillen-Gruppen in `StatsDashboard` statt `ui/Segmente.svelte`.
- Etikettenraster doppelt (`api/label_formats.go` und `etikettformate.js`), gehalten von
  `etikettformate-konsistenz.test.js`; am 31.08.2026 entschieden geparkt.
- Reste des Nie-verdrahtet-Sweeps: `inventur_sessions.gestartet_von` wird nie angezeigt;
  `abgaenger_jahr` in der Aktivlisten-Antwort ohne Konsument; bei den Geräten
  `ActionEvent.GeraetID` ohne Broadcast und mit Null-Zeitstempel.
- Cognitive Complexity: 32 Funktionen über 15 ohne Tests (Messung 05.09.2026); lohnend allenfalls
  `OverrideDueDateHandler` und `behandleAbgaenger`.
- `javascript:S6551` und `javascript:S8783`: begründete Dauer-Ausnahmen.
- `docs/docs.go` (Swagger) nennt noch `personenart`, `lehrer_id` und `active_teacher_id`.
  Der Generator `swag` läuft unter Go 1.27 nicht mehr durch (er stolpert über die
  Standardbibliothek); das Drift-Gate prüft nur die Endpunkte, nicht die Feldnamen. Beim
  nächsten Anfassen der API-Doku mit einer neueren `swag`-Fassung erzeugen.
- `auth.Claims.BarcodeID` liest niemand mehr; die Ausweisnummer kommt seit Migration 125
  als LEFT JOIN aus der Leserzeile in die Sitzung, nur damit das Feld gefüllt bleibt.
- Tabellen-Inline-Felder mit 36 px: eine `size="sm"`-Variante von `Feld` erst bei Bedienbefund.
- `LabelHeight >= 30` steht zweimal (`api/label_pdf.go`, `api/schueler_etikett_pdf.go`).
- Zwei Normalformen für Namen (`repository.Suchnorm`, `normName` in `api/lusd_paarung.go`); beim
  Anfassen der Paarung zusammenführen.
- Der Paritätstest vergleicht keine COMMENTs und Seeds.
- Jules-Erbe: Go-Testdateien über 200 Zeilen, ein schwacher Export-CSV-Test.
- Klone: Go 9 Gruppen (05.09.2026), Frontend 0,41 %.
- 52 Handler-Dateien in `api/` formulieren rohes SQL neben `repository/`; der Bestand ist seit dem
  07.08.2026 eingefroren (`handlerMitSQL` in `api/schichtung_test.go`). Umstellen beim fachlichen
  Anfassen einer Datei, nicht in einem Rutsch.
- Tabellen-Bauteil: gebaut (`4a55c52f`); offen allenfalls eine Sichtabnahme.

### 6.3 Parkdeck (bewusste Nicht-Entscheidungen)

Integer-Cent statt float64 · Bundle-Splitting · TypeScript-Migration · `inventur/` ins Haupt-API
verschmelzen · `cmd/migrate` (MySQL) löschen — seine PG-Tests sichern mit `internal/uebernahme`
geteilten Code · API-Versionierung · Mandantenfähigkeit (RLS) · Trennlinien-Durchgang (26 Dateien
mit `divide-y`, nur als eigener Durchgang mit Messung im Browser) · Zugangsbuch-Ausdruck je
Schulhalbjahr und Topf · Bestandskartei-Ausdruck zum 15.3. und 15.9. (beides nennt
[mittel_konzept.md](mittel_konzept.md), Abschnitt 7.1, als Verfahrensvorgabe; nicht gebaut).

---

## 7. Betrieb (liegt bei Peter)

Geplante Zielumgebung ist der Schulserver; heute ist der Hetzner-Server die einzige Instanz. Beim
Umzug gilt dieser Abschnitt dort erneut — ebenso das, was am Hetzner-Server schon erfüllt ist
(Commit-Geschichte, 13.09.2026).

### 7.2 Frisches Altsoftware-Backup

`altsoftware_sav.mdb` ist ein Stand von 2010. Ohne die offenen Ausleihen startet das System mit „alles
verfügbar"; Ausweisnummern und Exemplare nach 2010 fehlen, rund 1.350 Titel haben keine Signatur.
Anforderungen in [altsoftware_schema_befund.md](altsoftware_schema_befund.md). Vorher B7 (8.5). Die
teuerste offene Position vor dem Echtstart — früh bei der Schule anfragen.
**Reihenfolge:** Altsoftware-Personen und -Ausleihen im selben Lauf übernehmen, **bevor** ein echter
LUSD-Import läuft. Der Altsoftware-Personenlauf erkennt Schüler aus der LUSD nicht und legt sie ein
zweites Mal an ([SCRIPTS.md](SCRIPTS.md), Abschnitt 0). Das Geburtsdatum im Backup ist die Brücke
für den späteren LUSD-Abgleich — vor dem Lauf prüfen.
**Vor dem Personenlauf:** Im frischen Backup nachsehen, ob die Tabelle `FremdLeserNummer` gefüllt
ist (im Stand von 2010 ist sie leer). Sie trägt die Nummern, die die Ausweise beim Scannen liefern;
nur mit ihr funktionieren die vorhandenen Ausweise ohne Neudruck. **Ist sie leer, muss jeder Ausweis
neu gedruckt werden:** Kein Ausweis liefert beim Scannen die Lesernummer, und Altsoftware zählt Bücher
und Leser getrennt, beide ab 1 — fast jede Lesernummer ist auf dem Server schon die Nummer eines
Buchs, der Lauf vergibt dann `L-`-Nummern. Ist sie gefüllt, stehen die einzelnen Personen ohne Karte
mit „keine Karte in FremdLeserNummer" im Protokoll des Laufs.
**Rückweg zu Altsoftware:** Bücher und Schüler behalten ihre Altsoftware-Nummer, Lehrkräfte nicht. Soll der
Rückweg offen bleiben, vor dem Lauf nachtragen und das Altsoftware-Backup vom Umstiegstag aufheben.

### 7.3 S3-Auslagerung der Backups

`S3_ENDPOINT`, `S3_ACCESS_KEY`, `S3_SECRET_KEY` und `S3_BUCKET` sind leer (13.09.2026); alles
liegt auf einer Platte. Nur EU oder Schulträger. Der Code ist fertig.

### 7.4 Manuelle Restore-Probe an einem fremden Ziel

Die automatische Wochenprobe im Container lief am 13.09.2026 erfolgreich; sie ersetzt die
manuelle Probe nicht. Anleitung: [resilience_and_recovery.md](resilience_and_recovery.md),
Abschnitt 2e — dabei die neuen Befehle erproben, die bisher nur am Text geprüft sind. Sinnvoll
nach S3 oder am Schulserver.

### 7.5 Externes Uptime-Signal

Fällt der Server ganz aus, meldet es niemand. Ein externer Monitor ruft alle 5 Minuten `/health`
ab ([DEPLOYMENT.md](DEPLOYMENT.md), Abschnitt 7.0). Etwa fünf Minuten Aufwand; beim Umzug neu
einrichten.

### 7.6 Ruleset `main`

PR-Pflicht entfernen (Solo-Entscheidung 30.07.2026), „Block force pushes" und „Restrict
deletions" anlassen. Am 13.09.2026 trägt das Ruleset noch `pull_request`; Pushes gehen über den
Admin-Bypass.

### 7.7 Abnahmen

Ablauf in [abnahme_checkliste.md](abnahme_checkliste.md), vorher ein Backup.

- Flows 1–3 mit dem Sekretariat: LUSD-Import, Versetzung (vor dem Schuljahreswechsel),
  Klassensatz erledigen. Dabei um Geburtsdatum und Eintrittsdatum im LUSD-Bericht bitten. Vorher 5.6. Ein
  LUSD-Import mit echten Schülern erst nach der Altsoftware-Übernahme (7.2).
- Flow 4 (Altbestand-Etiketten, nicht umkehrbar) erst nach 4.8.
- Flow 5: Selbstanmeldung einer Lehrkraft.
- Danach: Ergebnis hier eintragen; bei Parser-Auffälligkeiten die echte LUSD-Datei anonymisiert als
  Testfixture sichern.

### 7.8 Am Server nachsehen (lesend, Einzeiler)

- Laut Serverlesung vom 13.09.2026 läuft `a841e6cd` (Container-Start 12:59 UTC); `/health` nennt
  keinen Commit.
- „Neuer Text" im Ausweis-Layout: laut Serverlesung vom 13.09.2026 in keinem Wert von
  `system_einstellungen`. Bestätigen, dann erledigt.
- Sind die Admin-Konten deaktiviert? Ist `/app/uploads/fotos` leer? Gibt es Lehrkräfte mit
  Platzhalter-Mail `@lehrer-umzug.invalid`? Braucht `repair_fach_kategorie.sql` einen zweiten
  Lauf?
- Messung zu 4.17: Liegen echte Schülerdaten auf dem Server?

### 7.9 Bis zum Offline-Bau: Hinweis an die Theke

Ohne Netz speichert die Theke heute nur `B-`-Bücher (Abschnitt 2). Während eines Netzausfalls
keinen neuen Ausweis scannen — die folgenden Bücher gingen an den vorher geladenen Schüler, bei
geladener Lehrkraft würden sie zur Rückgabe. Vorgänge auf Papier notieren und nach der Rückkehr
der Verbindung scannen.

---

## 8. Schule, Schulamt, Schulträger

### 8.1 E1: Schulamts- und Schulnummer

Für die Referenznummer der Bescheide; die Felder stehen in den Einstellungen und sind am
13.09.2026 leer. **Erst nach 5.2 und 4.5 eintragen:** Mit den Nummern entstehen echte Bescheide.

### 8.2 E2: E-Mail-Erlass vom 11.06.2018 und aktuelles Musterschreiben

Die vorliegenden Unterlagen sind von 2014 und nennen eine inzwischen aufgelöste Stelle. Gebaut
ist nach dem Muster von 2014; der Text ist an einer Stelle austauschbar.

### 8.3 E5: Zahlungsweg der Schülerbücherei

Kreiskasse mit Kassenzeichen, Budgetkonto oder bar mit Quittung? Zuständig ist der Fachbereich
Schule und Betreuung des Musterkreises. **Engpass:** Ohne Antwort kein 5.4.

### 8.4 D2: Getrennte Kundenkonten beim Händler?

Führt der Händler getrennte Kundenkonten für Lernmittel und Schülerbücherei? Das Feld
„Kundennummer Schülerbücherei" am Lieferanten bleibt bis zur Antwort leer.

### 8.5 Datenschutz Teil B

Einzelheiten und Entwürfe in [datenschutz_offene_punkte.md](datenschutz_offene_punkte.md),
Abschnitt B, und in [datenschutz/](datenschutz/).

- **B1/B2** VVT und Datenschutzhinweis beschließen; die Entwürfe haben noch Platzhalter. Vorher den
  Zweck „Schadensersatz-Bescheid" ergänzen (5.4).
- **B3** Foto auf dem Schülerausweis: Erlass oder Einwilligung — vor dem ersten Ausweisdruck mit
  Foto.
- **B4** Schulischen DSB beteiligen, Schwellwertanalyse DSFA schriftlich — vor B1/B2.
- **B5** IT-Sicherheitskonzept mit dem Schulträger, Netzplatzierung.
- **B6** Rolle des Wartenden regeln (AVV oder dienstlich).
- **B7** Löschkonzept gegenüber Altsoftware — vor der Altsoftware-Übernahme (7.2).

Zuerst B3 und B4 anstoßen.

### 8.6 Barrierefreiheit

Gilt für das System die Pflicht zur Barrierefreiheit — mit Erklärung zur Barrierefreiheit und
barrierefreien PDFs (HTML-Druckweg oder begründete Ausnahme)? Bis zur Antwort geparkt; was die
Gates heute prüfen, steht in [FACHKONZEPT.md](FACHKONZEPT.md), Abschnitt 19.
