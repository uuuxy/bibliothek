# Sicherheits- und Datenschutzkonzept (DSGVO)

Diese Dokumentation beschreibt die systemweiten Mechanismen zur Wahrung von Sicherheit und Datenschutz der Bibliotheks-Verwaltungssoftware.

> Zuletzt aktualisiert: 2026-10-26

---

## 🛡️ Authentifizierung & Session-Management

### Woran die Zugangsdaten geprüft werden

Am Server, den das Konto nennt (`benutzer.anmeldeverfahren`, Migration 172, ARCHITEKTUR.md
A30): am **Schul-Mailserver per IMAP** oder am **Verzeichnisdienst per LDAP** — nicht an der
eigenen Datenbank. Es gibt keine Passwortspalte: Die Anwendung speichert
**kein** Benutzerpasswort und keinen dauerhaften Passwort-Hash. Ein Konto ist damit die
Verbindung aus einer Zeile in `benutzer` und einem Postfach oder Verzeichniseintrag; wer
`benutzer.email` oder `benutzer.ldap_kennung` schreiben darf, übernimmt das Konto. Beide Spalten
gehen deshalb nur durch die Tür der Benutzerverwaltung, mit dem Schutz der Admin-Konten und
einem Eintrag im Protokoll (Gate `internal/api/benutzer/anmeldeverfahren_test.go`). Eine zweite
Tür schreibt nur die Adresse: Der Adressabgleich (`manage_settings`,
`internal/api/system/adressabgleich_lauf.go`) trägt Konten mit Ersatzadresse die Schul-Adresse aus
dem globalen Adressbuch ein und protokolliert jede Übernahme. Das Konto eines Administrators
füllt er nur, wenn ein Administrator ihn auslöst, nie über den Zeitplan (Gate
`TestAdressabgleich_KontoEinesAdministrators`). Für die Konten darunter bestimmt, wer
Einstellungen ändern darf, über die Quelle des Abgleichs mit, welche Adresse ein Konto mit
Ersatzadresse bekommt.
Ein neues Konto des Kollegiums entsteht auch in der Leserdatei: unter „Leser anlegen“ mit Schul-E-Mail
und, wenn angegeben, LDAP-Kennung, in der Akte über eine nachgetragene Schul-E-Mail. Ein bestehendes
Konto ändern beide Wege nicht. Die Kennung prüft „Leser anlegen“ wie die Benutzerverwaltung
(`internal/api/tuer/ldap_kennung.go`); jede Anlage steht im Protokoll, und ohne `manage_users` bleibt
das Konto ein Antrag (Gates `internal/api/leser/leser_anlegen_ldap_pg_test.go`,
`internal/api/leser/leser_schul_email_nachtragen_pg_test.go`).

Wer die Schule verlassen hat, meldet sich nicht mehr an: Wird ein Kollege in der Leserakte als
ehemalig markiert, ist sein Konto inaktiv, und seine Sitzungen enden. Solange die Markierung steht,
öffnet es kein Weg, auch die Benutzerverwaltung nicht (`ErrKontoEinesEhemaligen`, eine Regel im
einzigen Schreibweg `aendereKonto`). Schließen und Öffnen folgen der Kontoregel des Löschens:
`manage_users`, für das Konto eines Administrators ein Administrator, der eigene Eintrag nie (Gate
`internal/api/leser_ehemalig_pg_test.go`).

Die Anmeldung liest **zuerst das Konto** und fragt erst dann den Server
(`internal/auth/anmelden.go`, `pruefeZugang`). Eine Eingabe ohne Konto erreicht weder Mailserver noch
Verzeichnisdienst, außer über die Selbstanmeldung; ein Active Directory, das nach Fehlversuchen
sperrt, sperrt so niemanden, nur weil jemand an der Bibliothek Namen durchprobiert. Damit die
Antwortzeit nicht verrät, welche Eingaben ein Konto haben, kommt jede Absage „E-Mail-Adresse
oder Passwort stimmt nicht" frühestens nach drei Sekunden (`mindestdauerAbsage`, Gate
`internal/auth/anmelden_verfahren_test.go`). Das Schülerkonto im Katalog fragt den Verzeichnisdienst ohne
Konto davor und bremst dafür strenger, siehe [unten](#schülerkonto-im-katalog). Der Brute-Force-Schutz unten schützt auch **Mailserver und
Verzeichnisdienst** vor Credential-Stuffing über diesen Weg.

Für die Dauer einer Anmeldung hält der Server einen **Prüfwert** des Passworts (Tabelle
`sitzungen`, Migration 155; entschieden am 01.10.2026). Er hat einen Zweck: Die Sperre nach
Inaktivität (unten) geht mit dem Passwort auch dann auf, wenn der Mailserver nicht erreichbar
ist — sonst sperrte sein Ausfall die Theke zu. Der Wert ist Argon2id über das Passwort mit
eigenem Salz; davor steht ein HMAC mit einem Schlüssel, der aus `JWT_SECRET` abgeleitet ist und
nicht in der Datenbank liegt (`internal/auth/pruefwert.go`). Mit der Datenbank oder einer Sicherung
allein lässt sich deshalb kein Passwort durchprobieren. Abmelden löscht die Zeile, abgelaufene
räumt der Server alle 15 Minuten ab, und ein gelöschtes Konto nimmt seine Zeilen mit. Mit der
Zeile endet jedes Token der Anmeldung, auch eines von vor der letzten Erneuerung: Die Erneuerung
lässt das vorige gelten, und das Abmelden widerruft nur das letzte (`pruefeToken` in
`internal/auth/token.go`, Gate `internal/api/abmeldung_ganze_sitzung_pg_test.go`). Das gilt auch für die
Live-Leitung (`GET /events`), eine Antwort ohne Ende: Sie prüft die Anmeldung beim Aufbau und
vor jedem Lebenszeichen (alle 15 Sekunden, `IstSitzungGueltig` in `internal/api/tuer/sitzung.go`) und
endet, sobald die Anmeldung abgemeldet, gesperrt oder über der Höchstdauer ist oder das Konto
nicht mehr aktiv. Ein Strom, den jemand mit einem kopierten Token geöffnet hat, läuft so
höchstens 15 Sekunden darüber hinaus. Ein Aussetzer der Datenbank (503) beendet ihn nicht: Ohne
Datenbank gibt es keine Buchung, die er melden könnte, und jede Theke zeigte sonst „Keine
Verbindung". Wechselt die Rolle des Kontos, sieht der offene Strom ab dem nächsten Lebenszeichen,
was die neue Rolle darf. Gates: `internal/sse/sse_test.go`,
`internal/api/leitung_endet_mit_der_anmeldung_pg_test.go`, `internal/api/tuer/sitzung_rolle_pg_test.go`,
`frontend/e2e/leitung-endet-mit-der-anmeldung.spec.js`. Eine neue
Anmeldung prüft allein der Mailserver; ist er nicht erreichbar, kann sich niemand neu anmelden
(entschieden am 05.10.2026).

### JWT (JSON Web Tokens)

- **Algorithmus-Pinning:** Der Server akzeptiert ausschließlich HMAC-signierte Tokens (HS256). Die `alg=none`-Schwachstelle (CVE-Klasse) ist damit verhindert — ein Token ohne Signatur wird abgelehnt.
- **Blacklist (fail-closed):** Abgemeldete Tokens werden in einer Datenbank-Blacklist registriert. Ist die Blacklist- oder die Kontostatus-Abfrage nicht erreichbar (DB-Fehler), wird der Request abgelehnt (HTTP 503), nicht durchgelassen. „Fail-Open"-Verhalten ist ausgeschlossen. Bewusst nicht 401: Eine 401 meldet den Arbeitsplatz im Client ab — ein kurzer Datenbank-Aussetzer meldete sonst alle Arbeitsplätze ab.
- **Lebensdauer:** Ein Token gilt 12 Stunden; jedes offene Fenster erneuert es ab der halben Laufzeit. Die Anmeldung selbst gilt höchstens **10 Stunden nach der letzten Passworteingabe** (`hoechstdauerNachPasswort` in `internal/auth/sitzungen.go`, Spalte `passwort_geprueft_am`, Migration 169): Danach beantwortet der Server jede Anfrage mit 423 wie bei der Sperre nach Inaktivität, auch mit einem erneuerten Token, und der Sperrbildschirm fragt nach dem Passwort („Gesperrt nach 10 Stunden"). Das Aufschließen beginnt die 10 Stunden neu, bei einem Ausfall des Mailservers über den Prüfwert. So bleibt ein kopiertes Token nicht offen, solange es benutzt wird, und eine offene Maske überlebt die Grenze. Gates: `internal/auth/hoechstdauer_pg_test.go`, `internal/api/sperre_middleware_test.go`, `frontend/e2e/sperre-hoechstdauer.spec.js`, jedes am Rückbau rot gesehen.
- **Inaktivität:** Zwei Fristen im Client, beide in den Einstellungen („Datenschutz & Sitzung", 0 = aus): Nach **5 Minuten** ohne Bedienung lässt die Theken-Ansicht den geladenen Schüler/Lehrer fallen (der nächste an der Theke sieht nicht den vorigen), nach **15 Minuten** kommt der **Sperrbildschirm** — verdeckt die ganze Anwendung, weiter nur mit dem eigenen Passwort oder per Abmelden. Die Sitzung selbst läuft weiter (Tabs der Theke überleben die Nacht). Als Bedienung zählen Zeiger, Tastatur (= Scanner), Berührung, Rad — nicht SSE-Pings oder Poller. Die Fristen holt jeder angemeldete Client von `GET /api/einstellungen/sitzung` (`VerlangeAnmeldung`, nur zwei Zahlen).
  - **Was hinter dem Sperrbildschirm steht:** Die Anwendung bleibt aufgebaut, damit eine halb ausgefüllte Maske die Sperre überlebt. Hinter der Sperre ist sie ausgeblendet und träge (`hidden`, `inert`, `Anwendungsrahmen.svelte`): Die Druckvorschau zeigt sie nicht, Tab erreicht sie nicht, Screenreader lesen sie nicht. Tasten, Klicks und die Zurück-Taste des Browsers erreichen sie nicht (`frontend/src/lib/components/auth/sperrSchild.js`, `Router.svelte`), eine laufende Kamera ruht (`actions/ruhtWennTraege.js`), Meldungen und eine offene Rückfrage sind nicht zu sehen; die Rückfrage steht nach dem Aufschließen wieder da. Nach einem Start in die Sperre (neu geladen, neuer Tab) steht nichts dahinter. **Grenze:** Die ausgeblendete Seite liegt im Speicher des Browsers. Wer an einem gesperrten Rechner die Entwicklerwerkzeuge öffnet oder die Seite über das Menü des Browsers speichert, kann lesen, was vor der Sperre auf dem Bildschirm stand. Neue Daten gibt der Server erst nach dem Passwort heraus. Gates: `frontend/e2e/sperre-ungespeichertes.spec.js` (Maske bleibt; Druck, Tab, Zugänglichkeitsbaum, Escape, Zurück-Taste, offene Rückfrage), `frontend/src/lib/components/auth/sperrSchild.test.js`, `frontend/src/lib/frontend-hygiene-seitenweite-zuhoerer.test.js` (jeder Zuhörer an `window` oder `document` ist abgeschirmt oder begründet ausgenommen), `frontend/src/lib/components/leserakte/kameraHinterDerSperre.test.js`.
  - **Die Sperre gilt am Server** (Migration 155, entschieden am 01.10.2026): Mit dem Sperrbildschirm sperrt der Client die Anmeldung (`POST /api/auth/sperren`). Bis das Passwort eingegeben ist, beantwortet der Server jede Anfrage dieser Anmeldung mit 423 — auch nach dem Neuladen, in einem neuen Tab und mit einem erneuerten Token (das Token trägt die Kennung der Zeile in `sitzungen`). Über die Anmeldung selbst liefert er dann nur die E-Mail-Adresse.
  - **Aufschließen** (`POST /api/auth/entsperren`): Das Passwort prüft der Mailserver, mit denselben Zählern für Fehlversuche wie die Anmeldung. Nur wenn er nicht erreichbar ist, entscheidet der Prüfwert der Anmeldung (oben); lehnt der Mailserver ab, gilt das.
  - **Ein Scan ist kein Passwort:** Am Sperrbildschirm steht der Fokus im Passwortfeld, und ein Handscanner tippt blind in das Feld, das ihn hat. Ginge sein Scan als Passwort zum Server, zählte er als Fehlversuch; nach fünf Scans wäre das Konto an diesem Rechner 15 Minuten gesperrt, auch für das richtige Passwort. Der Client erkennt den Scan an den Abständen der Tastendrücke (mindestens sechs Zeichen, jeder Abstand bis zum Enter höchstens 50 ms; `frontend/src/lib/utils/scanErkennung.js`), schickt ihn nicht ab, stellt das Feld auf den Stand vor dem Scan zurück und meldet „Scan erkannt". Das Enter des Scanners drückt auch keinen Knopf: Steht der Fokus auf „Abmelden …", wird nicht abgemeldet. Dieselbe Regel gilt an der Anmeldemaske. Die Zähler am Server gelten unverändert; ein Scanner, der langsamer tippt als die Grenze, wird nicht erkannt. Umgekehrt gilt ein Passwort als Scan, wenn ein Programm oder ein Schlüsselgerät es in dieser Geschwindigkeit tippt (Auto-Type eines Passwortmanagers); eingefügt oder vom Browser ausgefüllt gilt es nicht, weil dabei keine Zeichentasten gedrückt werden. Gates: `frontend/src/lib/utils/scanErkennung.test.js`, Live-Pfad `frontend/e2e/sperre-scan.spec.js` (blind getippt, ohne Klick; am alten Stand rot).
  - **Mehrere Fenster:** Die Anmeldung gehört dem ganzen Browser. Bedienung in einem Fenster hält die Sperre für alle auf, und gesperrt wie aufgeschlossen wird in allen zugleich. Ob gesperrt ist, sagt dabei allein der Server; die Fenster geben sich nur Bescheid.
  - **Von der Anwendung in den Katalog oder zum Monitor gewechselt:** Die Uhr der Anwendung endet mit ihrer Seite, deshalb sieht die öffentliche Seite jede Minute nach und sperrt am Server, sobald die Frist seit der letzten Bedienung der Anwendung um ist (`frontend/src/lib/stores/offeneAnmeldung.js`). Wer im Katalog sucht, hält die Sperre nicht auf und sieht nichts von ihr. „Zurück" holt die Anwendung aus dem Speicher des Browsers, wie sie verlassen wurde; sie wird deshalb beim Verlassen verdeckt und geht erst auf, wenn der Server die Anmeldung als offen führt und die Frist noch läuft.
  - **Beim Öffnen:** Wer das Fenster schließt, statt sich abzumelden, bleibt angemeldet, und solange das Programm zu ist, läuft keine Uhr. Beim Start zählt deshalb die Zeit seit der letzten Bedienung (`pruefeStart` in `frontend/src/lib/stores/leerlaufSperre.svelte.js`). Ist die Frist vorbei, steht der Sperrbildschirm da, bevor die Anwendung aufgebaut ist, und der Server sperrt; erreicht ihn die Sperre nicht, bleibt das Fenster verdeckt, und sie geht jede Minute noch einmal hinaus. Die letzte Bedienung vermerkt der Browser (`bibliothek.aktivitaet` in seinem Speicher); fehlt der Vermerk, fragt das Programm nach dem Passwort. Lässt sich die Frist nicht lesen, gelten 15 Minuten. Schlief der Rechner länger als die Frist, standen seine Uhren still: Dann sperrt die erste Eingabe und tut sonst nichts, weder in einer offenen Maske noch im Passwortfeld (`frontend/src/lib/components/auth/sperrSchild.js`). **Grenze:** Ob die Frist vorbei ist, merkt der Browser erst, wenn jemand das Programm, den Katalog oder den Monitor öffnet. Bis dahin führt der Server die Anmeldung als offen, höchstens die 10 Stunden: Wer solange eine Adresse des Servers unmittelbar aufruft, etwa das PDF eines Bescheids aus dem Verlauf des Browsers, bekommt sie ohne Passwort. Davor schützt das Abmelden.
  - **Ohne Verbindung zum Server** wird nicht gesperrt, nur die Theke geleert (FACHKONZEPT.md 18.4): Aufschließen kann nur er. Ob er antwortet, fragt der Client vor dem Sperren (`/health`), denn der Browser meldet auch dann Netz, wenn nur das Programm am Server oder seine Datenbank steht. Nicht fragen kann er nach einem Schlaf über die Frist hinaus: Dort sperrt die erste Eingabe sofort, und antwortet der Server dann nicht, bleibt es zu, bis er zurück ist, wie bei einer Sperre, die schon stand. Kommt die Verbindung zurück, überträgt der Rechner erst die Warteschlange und sperrt dann. Diese Sperre entfällt nur, wenn seither jemand an der Theke gescannt hat; die Maus zu bewegen genügt nicht, denn nach dem Aufwachen fehlt einem Rechner das Netz oft noch einige Sekunden.
  - Gates: `internal/auth/sperre_pg_test.go` (Server, auch mit totem Mailserver), `internal/api/sperre_middleware_test.go` (423 an jeder geschützten Route), `frontend/src/lib/stores/leerlaufSperre*.test.js` (gestellte Uhr, mehrere Fenster, „Zurück", Öffnen, Aufwachen), `frontend/src/lib/stores/authStore.sperre.test.js` (verdeckt, bevor die Anwendung steht), `frontend/src/lib/stores/offeneAnmeldung.test.js` und `frontend/e2e/opac-suche.spec.js` (Frist auf den öffentlichen Seiten), Live-Pfad: `frontend/e2e/sperrbildschirm.spec.js` (423 hinter der Sperre, Neuladen, neuer Tab, Schließen und Öffnen) und `frontend/e2e/sperre-scan.spec.js` (der erste Scan nach dem Schlaf, ohne Netz und ohne Antwort des Servers).
- **Cookie-Attribute:** `HttpOnly` (kein JS-Zugriff), `SameSite=Strict` und immer `Secure`: Das Programm läuft nur über HTTPS, einen Schalter für HTTP gibt es nicht (ARCHITEKTUR.md, T10). Auf `http://localhost` nehmen Browser solche Cookies trotzdem an. Gates: `internal/auth/sitzungscookie_test.go`, `internal/api/csrf_cookie_test.go`, `internal/api/abmeldung_cookie_test.go` und gosec G124 in `scripts/gosec-gate.sh`.

### Brute-Force-Schutz (Login)

- **Schlüssel:** `lower(email)|ip` — sperrt ein Konto für eine IP-Adresse (5 Fehlversuche / 15 min).
- **Gleichzeitige Versuche:** Ein Fehlversuch steht erst nach der Antwort des Mailservers fest. Laufende Versuche zählen deshalb bis zu ihrer Antwort mit, je Konto und je Adresse (`belege` in `internal/auth/fehlversuchsbremse.go`, `reserviere` in `internal/api/anmelde_bremse.go`); sonst gingen beliebig viele zugleich durch, bevor der erste zählt.
- **Warum nicht nur IP?** An einer Schulnetzwerk-NAT sind alle Geräte hinter einer IP. Würde nur die IP gesperrt, würde ein einziger Fehlversuch die gesamte Schule aussperren. Der Composite-Key (`email|ip`) isoliert das betroffene Konto auf dieser IP und schützt trotzdem gegen gezielte Account-Angriffe.
- **Globaler Rate-Limiter:** Zusätzlich 100 Requests/s je Anmeldung über alle Endpunkte (Map+Mutex, kein externer Cache nötig),
  ohne gültige Anmeldung je IP; je IP zusammen höchstens das Zehnfache. Je IP allein teilten
  sich an einer Schulnetzwerk-NAT alle Geräte einen Vorrat, und eine Klasse im Portal hielte
  einen Scan an der Theke auf. Die Anmeldung liest die Bremse aus der Signatur des Cookies, ohne
  Datenbank (`auth.SignierteSitzung`); ein gefälschtes oder abgelaufenes Token zählt bei seiner
  IP. Die Obergrenze je IP hält auf, wer sich viele Anmeldungen holt, um die Grenze zu
  vervielfachen; geprüft wird sie erst nach dem Vorrat der Anmeldung, damit ein Gerät außer Takt
  den anderen hinter derselben IP nichts wegnimmt.
  Ausgenommen sind `/api/images/cover`, `/uploads/`, `/api/barcode` und das Abholen der
  Passbilder (`GET /api/schueler/<Ausweisnummer>/photo`) — ein Seitenaufruf lädt dutzende Bilder
  gleichzeitig, und ein abgewiesenes Bild holt der Browser nicht noch einmal — und die
  Programmdateien unter `/assets/`: Ein Browser ohne
  sie holt beim ersten Öffnen Dutzende auf einmal (gemessen 45 der 51 Anfragen der Anmeldeseite).
  Die Abweisung trägt `Retry-After: 1`; die Oberfläche schickt eine so abgewiesene Anfrage still
  noch einmal, nach 1, 2 und 4 Sekunden (`frontend/src/lib/utils/anfrageBremse.js`). Die Bremsen der
  Anmeldung nennen keine Wartezeit, ihre Meldung kommt sofort. Der Aufbau der Live-Leitung (`/events`) zählt mit, und
  offen hält ein Konto höchstens 20 Ströme, alle Konten zusammen höchstens 1000
  (`internal/sse/sse.go`, darüber 429): Jeder Strom prüft alle 15 Sekunden die Anmeldung in der
  Datenbank. Die Ausnahme gilt der **Auslieferung**; der teure Zweig des Cover-Proxys (fremder Download)
  hat eine eigene Bremse, siehe „Cover-Proxy" weiter unten. Ein Strichcode-Bild ist höchstens
  2000 × 2000 Pixel groß und trägt höchstens 80 Zeichen (`internal/pkg/strichcode`, Gate
  `internal/api/druck/barcode_bild_grenze_pg_test.go`); ohne die Grenze legte eine Anfrage ein Bild in
  der verlangten Größe an, bei 100000 × 100000 Pixeln 40 GB, und der Prozess endete.
- **Anmelde-Rumpf begrenzt** (`AnmeldeRumpfMaxBytes` = 16 KB): `/login` und die Anmeldung am
  Schülerkonto lesen JSON, bevor jemand angemeldet ist, und die serverweite 100-MB-Grenze gilt den
  Importen. `json.Decoder` puffert einen Zeichenkettenwert vollständig — fünfzig parallele
  100-MB-Rümpfe wären fünf Gigabyte Speicher ohne ein gültiges Passwort.

### Welche IP zählt — genau ein Proxy-Hop (`internal/pkg/clientip`)

Alle IP-gebundenen Schutzmechanismen (beide Login-Limiter, der globale Rate-Limiter, die
Cover-Bremse, das Audit-Log) fragen `clientip.AusAnfrage`. Die Regel: `X-Forwarded-For`
wird nur geglaubt, wenn die Verbindung von einem Netz aus `TRUSTED_PROXIES` kommt, und
dann zählt der **rechteste** Eintrag — der, den Caddy selbst angehängt hat.

Den Ermittler mit diesen Netzen legt der Server an (`api.ServerKonfig`) und setzt seine
Middleware an den Anfang der Kette (`baueKette` in `internal/api/router.go`); `clientip.AusAnfrage` liest
die Adresse danach aus dem Kontext der Anfrage. Wer an der Kette vorbei fragt, bekommt nur
Loopback als vertrauten Proxy. Das Protokoll der Verwaltung nimmt sie aus demselben Kontext
(`clientip.AusKontext` in `repository.SchreibeAdminProtokoll`): Jeder Eintrag aus einer Anfrage trägt
sie, ohne dass eine Tür sie übergibt; ein nächtlicher Lauf hat keine. Gate: `TestServer_BremseSiehtDenBrowserHinterDemProxy` (rot
gesehen ohne das Glied und ohne die Netze aus der Konfiguration).

Einen Eintrag, der weder Netz noch Adresse ist, übergeht der Ermittler, damit ein Tippfehler den
Start nicht verhindert. Der Start nennt ihn als Warnung im Log, die Selbstprüfung als Befund
„Vertraute Proxys"; beide fragen `clientip.UnlesbareEintraege`, also dieselbe Regel wie der
Ermittler.

Ein Verfahren, das **rekursiv** jeden Eintrag in einem vertrauten Netz überspringt, scheitert
hier: Der Compose-Default vertraut allen RFC-1918-Netzen (das Docker-Subnetz ist je Host
anders), und die Schul-Clients liegen selbst in 192.168.x/10.x. Gemessen: Client 192.168.1.50
und Client 192.168.1.77 wurden beide zu Caddys Adresse 172.18.0.5 — die ganze Schule wäre für
den volumetrischen Login-Limiter **ein** Client (50 Fehlversuche in 15 Minuten von irgendwem
sperrten die Anmeldung für alle), das 50-req/s-Budget gälte für das Gebäude, und das
Audit-Log notierte den Proxy. Reicht ein Proxy den eingehenden Header durch, kehrt sich das um:
`X-Forwarded-For: 8.8.8.8` vom Client käme als Client-IP durch, die Limiter wären frei
wählbar. „Ein Hop, rechtester Eintrag" schließt beides aus; eine Proxy-**Kette** löst das
Paket bewusst nicht bis zum Ursprung auf (der zweite Hop wäre sichtbar, nicht still falsch).
Gates: `TestErmittler_LanClientHinterProxy`, `TestErmittler_DurchgereichterHeaderIstNichtWaehlbar`.

---

## 🔒 Autorisierung (RBAC)

### verlangeRecht-Middleware

- Alle schützenswerten Endpunkte sind über `verlangeRecht` abgesichert; einen Wächter, der nach der Rolle fragt, gibt es nicht.
- **Keine transiente 403-Cacheung:** Ist die Datenbank bei der Berechtigungsprüfung nicht erreichbar (Netzwerkfehler, Timeout), wird HTTP 500 zurückgegeben und **nicht** in den Permission-Cache geschrieben. Ein vorübergehender DB-Ausfall führt also nicht dazu, dass legitime Benutzer für 60 Sekunden ausgesperrt bleiben.
- **Stabile Verweigerung:** Nur `pgx.ErrNoRows` (Berechtigung definitiv nicht vorhanden) wird gecacht und als 403 gewertet.
- **PII-Matrix:** [`docs/PII_MATRIX.de.md`](PII_MATRIX.de.md) stuft jede Route nach Schülerdaten ein (Stufe 0–3) und nennt das Recht davor; `internal/api/pii_matrix_test.go` hält Tabelle und Registrierung deckungsgleich — eine neue Route ohne Einstufung wird rot. Der Sperrgrund-Freitext (`block_reason`) ist Stufe 2 und wird ohne `view_students` überall ausgeblendet (`ohneSperrgrund`). Die Stufe ist **gemessen, nicht nur behauptet**: `internal/api/pii_antwort_pg_test.go` ruft jede GET-Route und die lesenden POSTs (Theken-Scan samt Batch, LUSD-Vorschau) über den echten Router mit genau dem Recht ihrer Zeile auf und prüft die Antwort gegen Kanarienwerte je Stufe.

### `manage_users` ist nicht Administrator

`manage_users` ist ein **delegierbares** Recht (Konten und der Blick in die Rechte-Matrix; Verwaltungsprotokoll, Einstellungen, Versetzung, DSGVO-Auskunft und endgültiges Löschen sind eigene Rechte) — die Benutzerverwaltung bietet es auch für
MITARBEITER, KOLLEGIUM und HELFER an. Drei Wege führten von ihm zum Administrator; jeder ist
geschlossen (`internal/api/benutzer/admin_schutz.go`):

| Weg                  | Angriff                                                                                                                                                                                                                                                                                   | Regel                                                                                          |
| -------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| Selbstbeförderung    | `PUT /api/benutzer/{eigene-id}` mit `rolle:"admin"`; ein Selbstschutz, der unterstellt, wer sich selbst bearbeitet, sei bereits Admin, ließe ausgerechnet diesen Fall zu                                                                                                       | Die **eigene Rolle** ist für niemanden änderbar, gleich welcher Rolle                          |
| Fremdbeförderung     | `POST /api/benutzer`/`PUT /api/benutzer/{id}` mit `rolle:"admin"` für ein beliebiges Konto                                                                                                                                                                                                | Die Rolle `admin` vergibt nur ein Administrator                                                |
| Übernahme per E-Mail | Die Anmeldung prüft per IMAP und sucht den Benutzer danach über seine **E-Mail** (`internal/auth/anmelden.go`). Wer die E-Mail eines Admin-Datensatzes auf die eigene Schuladresse setzt, bekäme beim nächsten Login mit den **eigenen** Zugangsdaten die Admin-Sitzung — ganz ohne Rollenänderung | Ein Konto, das **heute** Administrator ist, kann nur ein Administrator bearbeiten oder löschen |

Zusätzlich ändert die **Rechte-Matrix** (`PUT /api/admin/permissions`) nur ein
Administrator: Sonst könnte `manage_users` der eigenen Rolle jedes weitere Recht
zuschalten. Konten verwalten und
festlegen, was Rollen dürfen, sind zwei verschiedene Dinge. Jede Änderung an der Matrix
steht im Protokoll (`RECHT_GEAENDERT`: Rolle, Recht, erteilt oder entzogen, mit Zeitpunkt
und bearbeitender Person).

Was `manage_users` weiterhin darf: alle Konten **unterhalb** der Administratorebene
anlegen, ändern und löschen. Die Delegation an ein Sekretariat bleibt also möglich — sie
ist nur keine Hintertür zum Administrator.

Gates: `internal/api/benutzer/admin_schutz_test.go` (alle drei Wege plus die Gegenproben, dass
Administratoren und die normale Kontoverwaltung unverändert funktionieren) und
`internal/api/benutzer/rechte_matrix_pg_test.go`.

### Rollenkonzept

**Vier Rollen vergibt der Admin, Kollegium ist keine davon**, sondern der Grundzustand jeder
Lehrkraft; die fachliche Beschreibung steht in [FACHKONZEPT.md](FACHKONZEPT.md) §12.2, die Rechte je
Route in [PII_MATRIX.de.md](PII_MATRIX.de.md). Sicherheitsrelevant daran:

- `admin` hat Vollzugriff (`["*"]`), die Rechte kommen beim Login aus `role_permissions`.
- `leitung` hat die Rechte des Admins **minus** die Rechte der Konten (`manage_users`, `view_admin_log`)
  und der Einstellungen (`leitungVerschlossen` in `internal/db/rolle_leitung_test.go`), abgeleitet aus
  der Admin-Zeile, nicht abgeschrieben. `manage_users` fehlt, weil man mit ihm die E-Mail-Adresse eines
  Kontos ändert und die Anmeldung eine Person allein an ihrer E-Mail erkennt: Die Rechtevergabe wäre
  der Weg in jedes Konto.
- `helfer` scannt, leiht aus, nimmt zurück und liest den Katalog mit Zugangs- und Abgangsbuch, ohne
  Schülerlisten und Mahnwesen.
- `kollegium` hat genau ein Recht, `create_reservations`; die Suche im Portal hängt daran und fasst
  keine Personendaten an, „Deine Ausleihen“ zeigt nur die der angemeldeten Person: Die Tür nimmt
  keine Kennung an, sie liest das Konto aus der Sitzung (`internal/api/portal/eigene_ausleihen.go`).
  Was das Kollegium darf, steht fest in `internal/db/rechte_vorgabe.go` und ist kein Schalter je
  Schule.
- Die Enum-Werte sind kleingeschrieben (`benutzer_rolle` in `schema.sql`); SQL vergleicht über
  `LOWER(rolle::text)`.

> **Rechtevorgaben driften auf einer bestehenden Datenbank.** `db.SchreibeRechteVorgabe` legt
> `role_permissions` mit `ON CONFLICT DO NOTHING` an; eine geänderte Vorgabe im Code erreicht so nur
> frische Datenbanken. Wer eine Vorgabe ändert, braucht zusätzlich eine Migration, denn die Tabelle
> steuert über `verlangeRecht` auch die API.

### Endpunkte ohne Anmeldung

`TestAlleRoutenSindGeschuetzt` (`internal/api/geschuetzte_routen_test.go`) lässt jede registrierte
Route fehlschlagen, die weder `verlangeRecht` noch `VerlangeAnmeldung` trägt und nicht mit
Begründung auf der Allowlist im Test steht. Die Tests in `internal/api/pii_matrix_test.go` verlangen für
jede Route eine Zeile in der [PII-Matrix](PII_MATRIX.de.md), und das dort genannte Recht muss an
ihrer Registrierung stehen. Eine ungeschützte Route kann also nicht unbemerkt live gehen. Die
Tabelle gibt die Allowlist wieder; verbindlich ist die Liste im Test, und kein Test
vergleicht die beiden.

Bewusst öffentlich sind:

| Endpunkt                                                                                      | Warum unbedenklich                                                                                                                                                                                                                      |
| --------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `GET /api/public/opac/suche`                                                                  | Katalogsuche: Titel/Autor/Verfügbarkeit, dazu der Tag der nächsten Rückgabe, wenn keins frei ist; keine personenbezogenen Daten. LMF-Schulbücher sind ausgefiltert.                                                                     |
| `GET /api/public/opac/neu`                                                                    | Die Bücher, mit denen der Katalog öffnet: dieselben wie auf dem Monitor, mit denselben Angaben wie in der Suche.                                                                                                                        |
| `GET /api/monitor/slides`                                                                     | Bibliotheks-Monitor: Buchdaten, an einem Tag des LMF-Plans dessen Zeilen (Klassennamen, Vermerk).                                                                                                                                                                                                     |
| `GET /api/images/cover`, `/uploads/`                                                          | Cover-Bilder (SSRF-Host-Allowlist). Schülerfotos liegen **nicht** hier, sondern AES-verschlüsselt in der Datenbank. Grenzen siehe unten.                                                                                                |
| `POST /api/public/schuelerkonto/anmelden`                                                     | Anmeldung am Schülerkonto, selbst-authentifizierend. Die vier Türen dahinter (`/api/public/schuelerkonto`, `…/ausleihen/{ausleihe_id}/verlaengern`, `…/vormerkungen`) verlangen das Token des Schülerkontos, siehe unten.               |
| `GET /api/csrf-token`, `/api/auth/*`, `POST /login`                                           | Bootstrap bzw. selbst-authentifizierend.                                                                                                                                                                                                |
| `GET /api/public/bestellung/{token}` + `/etiketten/{groesse}?format=…` + `POST …/bestaetigen` | Bestätigungs-Link an den Lieferanten — siehe unten. `format` wählt das Bogenraster der kleinen Etiketten und wird gegen die Allowlist in `internal/pdf/etikett_formate.go` geprüft: Unbekanntes ergibt **400**, nicht stillschweigend die Vorgabe. |
| `GET /health`                                                                                 | Betriebszustand: antwortet nur `healthy` oder `unhealthy` (Datenbank erreichbar oder nicht), keine Daten.                                                                                                                               |
| `/`, `/favicon.ico`                                                                           | Die Oberfläche selbst: statische Dateien aus `frontend/dist`, über `os.OpenRoot` an das Verzeichnis gebunden. `/favicon.ico` antwortet 204.                                                                                             |

**Der Bestätigungs-Link ist der einzige schreibende Zugang ohne Anmeldung.** Sein
Zuschnitt begrenzt den Schaden:

- **Der Token ist der Ausweis:** 32 Byte aus `crypto/rand` (256 Bit), Base64-URL. Raten ist
  ausgeschlossen; der globale Rate-Limiter steht zusätzlich davor.
- **Der Link nennt https:** Er entsteht aus der öffentlichen Adresse der Einstellungen;
  ohne Schema setzt `bestelllink.Adresse` https davor. Ein eingetragenes `http://` bleibt
  stehen, und die Selbstprüfung warnt im Bereich „Bestell-Bestätigungslink“: Über http ginge
  der Token beim Öffnen unverschlüsselt durchs Netz (Gate `internal/bereitschaft/bereitschaft_test.go`).
- **In der Datenbank nur der SHA-256** (`bestellungen_verlauf.bestaetigungs_token_hash`,
  Migration 063). Ein DB-Auszug oder ein entwendetes Backup enthält keine benutzbaren
  Links. Kein langsamer KDF nötig — die Eingabe ist bereits 256 Bit Zufall, es gibt nichts
  zu erraten.
- **Kein Passwort davor, bewusst:** Der Lieferant müsste sonst ein Geheimnis verwalten;
  das würde den Ablauf entwerten, den der Link erst möglich macht.
- **Reichweite:** genau eine Bestellung. Sichtbar sind Lieferant, Datum, Kundennummer und
  Titelzeilen — dieselben Angaben, die der Lieferant ohnehin als Mailanhang hat. Keine
  Schülerdaten, keine Preise, kein Zugriff auf den Bestand.
- **Einmalig und atomar:** Bestätigen läuft über `WHERE bestaetigt_am IS NULL`; der zweite
  Klick bekommt 409 statt eines stillen Überschreibens.
- **Ablauf und Rückruf:** 21 Tage gültig bis zum Ende des letzten Tages, als Vorgabe; die Schule stellt die Frist unter
  Einstellungen → Bestellwesen ein (`bestelllink_gueltigkeit_tage`), ein laufender Link behält
  sein Ablaufdatum. Ein neu erzeugter Link entwertet den alten sofort.
- **Ungültig ist immer 404** — abgelaufen, zurückgezogen und nie existiert sehen von außen
  gleich aus, sonst verriete die Antwort, dass ein geratener Token einmal echt war.
- **Nicht in Logfiles:** Der Token steht im Pfad, also maskiert `maskiereToken`
  (`internal/api/middleware.go`) ihn in **allen drei** Logzeilen — Request-Log, 500er-Stacktrace
  und Panic-Recovery — und in der Meldung „Unbekannter Endpunkt“, die mit der Fehlerantwort ins
  Log geht. Geprüft wird der bereinigte Pfad, damit ein doppelter Schrägstrich die Maske nicht
  umgeht, und danach der Pfad, wie er kam: Ein „/..“ hinter dem Token nähme ihn beim Bereinigen
  mit; dort fällt alles hinter dem Präfix weg. Ohne das enthielte ein weitergereichtes Logfile funktionierende Links und entwertete
  die Hash-Speicherung.
- **CSRF gilt weiter:** Die Seite nutzt den normalen Double-Submit-Weg; ein POST ohne
  `X-CSRF-Token` wird mit 403 abgewiesen (nachgewiesen am laufenden Server).

### Schülerkonto im Katalog

Schüler sehen dort nach der Anmeldung am Verzeichnisdienst ihre laufenden Ausleihen, verlängern sie und
merken vor ([FACHKONZEPT.md](FACHKONZEPT.md) §16.4, [ARCHITEKTUR.md](ARCHITEKTUR.md) A31). Ab Werk ist es aus. Ob der
Katalog auch aus dem Internet erreichbar ist, legt der Server fest (A29); was hier steht, gilt in beiden
Fällen.

- **Eigenes Token, keine Sitzung:** Es öffnet keine Tür des Personals, und eine Sitzung des Personals
  öffnet kein Schülerkonto; die Schlüssel sind verschieden (`schuelerTokenSchluessel`, Gate
  `internal/auth/schuelerzugang_test.go`). Es liegt nur im Speicher der Seite: Nach dem Abmelden, dem
  Neuladen oder Verlassen der Seite und nach fünf Minuten ohne Eingabe ist es weg, nach einer Stunde
  ungültig.
- **Rechner für alle:** Der Nächste findet nichts vom Vorigen. „Zurück“ zeigt kein Konto, keine halb
  ausgefüllte Anmeldung und keine Meldung mit Namen, auch wenn jemand ging, bevor die Anmeldung beantwortet
  war; dasselbe gilt nach fünf Minuten ohne Eingabe. Ein Buch, bei dem die Anmeldung ablief, wartet nicht
  auf die nächste (Gate `frontend/src/lib/components/katalog/OpacSchuelerkonto.test.js`). Ein Passwort zu speichern bietet der
  Browser an, nicht die Seite; an solchen Rechnern gehört das in seinen Einstellungen ausgeschaltet.
- **Die Anmeldung schützt das Konto, nicht die Suche:** Der Katalog beginnt damit, aber
  `/api/public/opac/suche` und `/neu` beantwortet der Server weiter jedem. Sie nennen weder Namen noch
  Schulbücher.
- **Nur Eigenes:** Wer der Schüler ist, sagt das Token, keine Angabe der Anfrage; eine fremde Ausleihe
  oder Vormerkung findet die Tür nicht (404). Die Antwort trägt Name, Klasse, Titel, Fristen und ob sich
  verlängern lässt, sonst nichts (Gate `internal/api/portal/schuelerkonto_pg_test.go`). Hält eine Sperre
  das Verlängern auf, steht da dasselbe wie an einem Gerät: „nur an der Theke verlängerbar“.
- **Im Zweifel keine Liste:** Passen Name und Klasse nicht zu genau einem Schüler, bleibt das Konto zu.
  Nicht zu erkennen ist ein Namensvetter in derselben Klasse oder im selben Zug des Nachbarjahrgangs,
  wenn das Kind selbst in der Leserdatei fehlt oder dort eine andere Klasse oder andere Vornamen hat:
  Ein Geburtsdatum liefert der Verzeichnisdienst nicht.
- **Bremse je Benutzername und je Eintrag, ohne Adresse:** Das Passwort gilt für alles an der Schule.
  Fünf Fehlversuche in 15 Minuten, egal von welchem Rechner und in welcher Schreibweise des
  Benutzernamens, danach prüft das Programm am Verzeichnisdienst kein Passwort mehr; einer, der nach
  mehr Fehlversuchen sperrt, sperrt so niemanden wegen des Katalogs.
  Dazu je Adresse höchstens 50 (`internal/api/anmelde_bremse.go`), gezählt getrennt vom Personal: Eine
  Klasse, die sich vertippt, hält die Theke nicht auf. Ist die Zahl erreicht, kommt von dieser Adresse bis
  zum Ende der 15 Minuten niemand mehr in den Katalog, denn er beginnt mit der Anmeldung. Die Absage kommt frühestens nach drei Sekunden und
  lautet immer gleich, ob es den Benutzernamen gibt oder nicht. **Grenze:** Ist der Eintrag nach fünf
  Fehlversuchen zu, antwortet die Bremse auch auf eine andere Schreibweise des Benutzernamens sofort mit
  „Zu viele fehlgeschlagene Anmeldungen“; so ließe sich herausfinden, ob es ihn gibt. Dafür liest ein
  Kind, das sich fünfmal vertippt hat, dass Warten hilft.
- **Nichts im Log, was ein Kind nennt:** Die Zeilen heißen „Schülerkonto“ und tragen weder Benutzername
  noch Name, weil der Benutzername eines Schülers sein Name ist.

---

## 🛡️ Schutz vor Injection-Angriffen

### SQL-Injection

- Alle Datenbankinteraktionen erfolgen ausschließlich über parametrisierte Queries (`$1`, `$2`, …) mit `jackc/pgx/v5`. String-Konkatenation in SQL-Statements existiert nicht.

### CSV-Formel-Injection (CWE-1236)

- **Angriffsvektor:** Buchtitel oder Autornamen, die mit `=`, `+`, `-`, `@`, `\t`, `\r`, `\n` beginnen, können in CSV-Dateien als Formeln interpretiert werden (Excel/LibreOffice führt diese bei Öffnen aus).
- **Schutz:** `internal/pkg/csvutil.EntschaerfeZeile()` setzt einen Apostroph-Präfix vor alle Zellen, die mit einem dieser Zeichen beginnen (OWASP-Empfehlung). Wird bei allen CSV-Exporten verwendet (`internal/api/katalog/bestand_export.go`, Bestellexporte).

### XSS (Cross-Site Scripting)

- Svelte 5 escaped alle Template-Variablen automatisch.
- `{@html}` wird im gesamten Frontend nicht eingesetzt.
- SVG-Icons sind hartcodierte Konstanten, keine benutzerkontrollierten Werte.

#### Gedruckte Listen: kein Markup aus Stammdaten

Kein Druckweg der Oberfläche schreibt HTML. Listen und Zettel schickt die Seite als Text an
`POST /api/print/liste` und `/api/print/zettel`; der Server setzt daraus ein PDF, und ein Titel mit
`<img …>` steht als Text in seiner Zelle. Die zwei Türen verlangen eines der Rechte, mit denen eine
Seite Listen zeigt, lesen aus der Datenbank nur Name und Anschrift der Schule, speichern nichts und
schreiben den Rumpf in kein Log.

Gate: `frontend/src/lib/frontend-hygiene-druck.test.js` (kein `document.write`, kein `srcdoc`,
`window.print()` nur für die Ausweiskarte).

---

## 📁 Datei-Uploads

### Foto-Uploads (Schülerfotos)

- **Decompression-Bomb-Schutz:** `internal/pkg/imageutil.PruefeBildgroesse()` liest per `image.DecodeConfig` nur den Bild-Header (ohne volle Dekodierung). Bilder über 50 Megapixel werden abgelehnt, bevor `image.Decode` die vollständige Pixelmatrix allokiert (Schutz gegen RAM-Erschöpfung durch präparierte Bilder).
- **MIME-Prüfung:** Über echte Dekodierung, nicht nur Dateiendung.
- **Verschlüsselung:** Fotos werden AES-256-GCM-verschlüsselt als `BYTEA` in der Datenbank gespeichert — kein Klarpfad auf dem Dateisystem, also auch kein Dateipfad, den eine Anfrage beeinflussen könnte.

### Cover-Uploads

- 10 MB Body-Limit, 0600 Dateiberechtigungen.
- Ebenfalls `PruefeBildgroesse` vor dem vollständigen Decode.
- **Pfadbindung über `os.OpenRoot`** (`internal/pkg/coverablage/coverablage.go`). Eine Prüfung **im
  Programm** (`filepath.Join` → `filepath.Clean` → `strings.HasPrefix`) hält den
  geradlinigen Fall auf, aber der Pfad geht danach trotzdem ans Betriebssystem. Ein Symlink
  in `uploads/` genügte: `HasPrefix("uploads/raus.jpg", "uploads/")` ist wahr, und
  geschrieben würde außerhalb. Mit `os.OpenRoot` scheitert die Auflösung am Kernel
  (`internal/pkg/coverablage/coverablage_test.go`, Test mit Verknüpfung).

### Cover-Proxy (`GET /api/images/cover`) — der teuerste öffentliche Pfad

Dieser Endpunkt ist der einzige **unauthentifizierte** Pfad, der eine ausgehende
Verbindung und eine vollständige Bilddekodierung auslöst: ein Aufruf = ein fremder
Download + ein `image.Decode`. Er steht zusätzlich in der Ausnahmeliste des globalen
Rate-Limiters, weil ein Katalogaufruf dutzende Bilder gleichzeitig lädt. Deshalb gilt:

| Grenze                | Wert                                          | Wogegen                                                                                    |
| --------------------- | --------------------------------------------- | ------------------------------------------------------------------------------------------ |
| Cache-Name (`?isbn=`) | nur Ziffern, Trennstriche, abschließendes `X` | Er wird zum Dateinamen; beliebige Zeichenketten legten beliebige Dateien an                |
| Antwortgröße          | 10 MB (`io.LimitReader`)                      | Der fremde Server bestimmte, wie viel RAM ein Aufruf kostet                                |
| Bildgröße             | 50 MP (`PruefeBildgroesse`, nur Header)       | Decompression-Bomb: 30000×30000 px ≈ 3,6 GB im Speicher, wenige hundert KB auf der Leitung |
| Downloads/IP          | 30/s — **nur der Cache-Fehltreffer**          | Verstärkung: eine Anfrage von außen = eine ausgehende Anfrage von uns                      |

**Gebunden an den Katalog (`internal/api/katalog/cover_quelle_bindung.go`).** Wären Cache-Schlüssel
(`isbn`) und Inhalt (`url`) zwei unabhängige Angaben, bestimmte, wer zuerst kommt, dauerhaft
und ohne Anmeldung, welches Bild unter einer ISBN liegt, und jeder ISBN-artige Schlüssel
legte eine neue Datei an — ein Plattenfüller auf dem Host der Datenbank. Der Server lädt
deshalb nur Adressen, die er für diese ISBN
**selbst kennt** (gespeicherte `cover_url` eines Titels mit dieser ISBN) oder **selbst
herleiten** könnte (die zwei Kandidaten-Muster aus `coverSrc.js`, ohne Anmeldung nur für
Katalog-ISBNs; angemeldet auch für die ISBN-Suche beim Anlegen). Dateiname ist ISBN plus
Hash der geprüften Adresse — zwei Adressen teilen sich nie eine Datei. Dateien der Form
`<isbn>.webp` im Cache liest der Server nicht. Gates:
`internal/api/katalog/cover_quelle_bindung_test.go` (Handler mit gestubbtem Download) und
`TestCoverKandidaten_MusterGleichWieImFrontend` (Server- und Frontend-Muster identisch).

Ausgelieferte Cache-Treffer bleiben ungebremst; sie sind ein Datei-Read. Wichtig zum
Verständnis der Allowlist: `covers.openlibrary.org` steht darauf und wird von
Freiwilligen befüllt — die Allowlist begrenzt das **Ziel**, nicht den **Inhalt**. Ein
präpariertes Bild ist über einen erlaubten Host erreichbar, deshalb greifen die
Größengrenzen unabhängig von ihr.

Die Grenzen der Antwort und des Bilds stehen in `internal/pkg/coverquelle/abruf.go` (`Hole`) und gelten
ebenso, wenn die Katalogdienste beim Anlegen eines Titels ein Cover holen.

---

## 📧 E-Mail-Sicherheit (SMTP/IMAP) und Verzeichnisdienst (LDAP)

### SMTP STARTTLS

- **STARTTLS ist Pflicht** (`mailservice.sichereVerbindung`): Bietet der Server die
  Erweiterung nicht an, bricht der Versand mit `errSMTPKlartext` ab, statt die Nachricht im
  Klartext zu schicken. Sonst hinge die Vertraulichkeit jeder Mahnung am Wohlwollen der
  Gegenstelle, und ein MITM könnte den Klartext durch Streichen der Erweiterung aus der
  EHLO-Antwort selbst herbeiführen („STARTTLS stripping").
  Die **AUTH-Zugangsdaten** sind dabei nicht in Gefahr: `smtp.PlainAuth` verweigert die
  Übertragung über eine unverschlüsselte Verbindung von sich aus. Der **Inhalt** schon —
  und bei einem Relay ohne Zugangsdaten (Versand nach IP, im Schulnetz üblich) fällt diese
  Bremse ganz weg.
- **Kein Bruch im Schulbetrieb:** Der Mailserver der Schule bietet STARTTLS auf 25 und
  587 an (EHLO-Probe ohne Anmeldung, 06.08.2026). Belegt durch
  `TestVersendeUeberSMTPBrichtOhneSTARTTLSAb` und seine Gegenprobe.
- **Zertifikatsprüfung aktiv:** `ServerName` wird gesetzt, `MinVersion: TLS 1.2` erzwungen. Ohne die Prüfung (`InsecureSkipVerify`) läse ein MITM-Angreifer SMTP-Credentials und den gesamten E-Mail-Inhalt mit (inkl. Personendaten für Mahnwesen).
- **Zwei getrennte Opt-outs**, weil es zwei verschiedene Zugeständnisse sind:
  `SMTP_ALLOW_INSECURE_TLS=true` schaltet die Zertifikatsprüfung ab (TLS bleibt),
  `SMTP_ALLOW_PLAINTEXT=true` erlaubt den Versand ganz ohne TLS. Beide protokollieren eine
  Warnung. Nur für ein Legacy-Relay, das anders nicht erreichbar ist.
- **Header-Injection:** Attachment-Dateinamen werden gegen CRLF-Injection bereinigt.
- **Ein gespeichertes Passwort bleibt bei seinem Server:** Wer den Mailserver (`PUT /api/admin/settings/mail`) oder die Adresse des Webmails (`PUT /api/admin/settings/adressabgleich`) ändert, trägt die gespeicherten Passwörter neu ein, auch das des zweiten Absenders. Sonst gingen sie beim nächsten Versand oder Abgleich an den neuen Server (Gate `internal/api/system/passwort_bei_neuem_server_pg_test.go`).
- **Weiterleitungen des Webmails:** Der Abruf des Adressbuchs folgt einer Weiterleitung nur, wenn ihr Ziel auch als eingetragene Adresse zulässig wäre: https, unverschlüsselt nur an den eigenen Rechner, höchstens zehnmal (`pruefeWeiterleitung` in `internal/adressabgleich/webmail.go`). Sonst ginge die Anmeldung samt Passwort nach einer Weiterleitung auf http im Klartext durchs Netz. Ein Ziel im Schulnetz bleibt erlaubt, weil das Webmail selbst dort stehen kann; eintragen kann es ohnehin, wer Einstellungen ändern darf (Gate `internal/adressabgleich/webmail_test.go`).

### IMAP

- Implizites TLS (Port 993), `MinVersion: TLS 1.2`, ServerName-Verifikation, Timeouts.

### LDAP

- Nur über TLS: `ldaps://` oder `ldap://` mit StartTLS; lehnt der Server StartTLS ab, endet
  die Anmeldung, ohne im Klartext weiterzumachen. `MinVersion: TLS 1.2`, ServerName-Verifikation;
  abschalten lässt sich die Prüfung des Zertifikats nicht. Eine eigene Zertifizierungsstelle
  kommt über `LDAP_CA_DATEI` hinzu.
- Die Kennung geht maskiert in den Filter (`ldap.EscapeFilter`, RFC 4515): Eine Eingabe wie
  `*)(uid=*` ändert den Filter nicht. Beim Personal wird ohnehin mit der gespeicherten Kennung des
  Kontos gesucht, nicht mit der Eingabe; am Schülerkonto ist es die Eingabe.
- Ein leeres Passwort erreicht den Server nicht; es wäre dort eine anonyme Anmeldung, die
  gelingt (RFC 4513, 5.1.2).
- Trifft die Kennung mehrere Einträge, wird keiner angemeldet. Nur Code 49 und eine Kennung
  ohne Eintrag heißen falsches Passwort; alles andere ist ein Ausfall (503, kein Fehlversuch).
- Das Passwort des Dienstkontos (`LDAP_BIND_PASSWORT`) steht in der `.env`; das Dienstkonto
  braucht nur Leserechte.
- Gates: `internal/auth/ldap_test.go` gegen einen Verzeichnisdienst im Test, der LDAP über TLS spricht
  (`internal/ldaptest`).

---

## 🔏 CSRF-Schutz

- **Methode:** Double-Submit Cookie mit Constant-Time-Vergleich.
- **Keine Ausnahme nach Präfix:** Die Endpunkte unter `/api/admin/…` sind global registriert und durchlaufen die globale CSRF-Prüfung; eine Ausnahme-Regel für `/api/admin/*` nähme sie heraus.

---

## 🐳 Produktions-Absicherung (Secret Guard)

### Problem

Wenn `JWT_SECRET` oder `APP_ENCRYPTION_KEY` die committeten Entwicklungs-Defaults verwenden, kann jeder mit Repo-Zugriff Admin-JWTs fälschen (vollständige Übernahme) oder AES-verschlüsselte Schülerfotos entschlüsseln.

### Lösung (`leseKonfig` in `cmd/server/main.go` + `bereitschaft.IstGeheimnisSchutzScharf`)

Der Server **verweigert den Start**, wenn ein bekanntes Beispiel-Geheimnis
(`bereitschaft.IstBeispielGeheimnis`) aktiv ist — und zwar **als Vorgabe**:

| Umgebung                         | `ENFORCE_PROD_SECRETS` | Verhalten                                     |
| -------------------------------- | ---------------------- | --------------------------------------------- |
| `production` / leer / sonstiges  | nicht gesetzt          | **verweigert** bei Beispielwert               |
| `production`                     | `true`                 | verweigert                                    |
| `production`                     | `false` (ausdrücklich) | startet, warnt im Log; Selbstprüfung gelb     |
| `local` / `development` / `test` | nicht gesetzt          | startet — dort sind die Beispielwerte richtig |
| irgendeine                       | unlesbar (`ja`, `0`)   | verweigert — unsicher muss man hinschreiben   |

Müsste der Schalter gesetzt werden, genügte eine vergessene Zeile in der `.env`, damit der
Schulserver mit dem JWT-Schlüssel aus dem Repository liefe — Admin-Sitzungen fälschbar,
nichts rot. Dieselbe Regel liest die
Selbstprüfung (`internal/bereitschaft/geheimnisse.go`), damit Seite und Server nicht verschieden
entscheiden. Gates: `internal/bereitschaft/geheimnisse_test.go`,
`TestLeseKonfig_ProduktionOhneSchalterVerweigertBeispielJWT`.

Die Entkopplung von `APP_ENV` bleibt für den Ausnahmefall: `APP_ENV=local` würde zugleich
`IMAP_HOST=mock` erlauben, also die Anmeldung mit jedem Passwort. Wer auf einem production-Server ohne eigene
Geheimnisse testen will, schreibt `ENFORCE_PROD_SECRETS=false` — sichtbar, und
`scripts/pruefe_secrets.sh` meldet es als kritisch, ebenso `APP_ENV` auf `local`,
`development` oder `test` und die Beispielwerte aus `.env.example`. Die Vorlage trägt
deshalb kein `IMAP_HOST=mock`, und die Startmeldung des Servers nennt für diesen Fall als
Weg, den Mailserver der Schule einzutragen und `APP_ENV` stehen zu lassen (Gates:
`docs/env_vorlage_test.go`, `docs/pruefe_secrets_test.go`, `internal/auth/imap_test.go`).

### Mindestanforderungen

- `JWT_SECRET`: ≥ 32 Zeichen
- `APP_ENCRYPTION_KEY`: genau 32 Bytes (oder 64 Hex-Zeichen)

**Was `docker-compose.yml` erzwingt.** Per `${VAR:?Fehlermeldung}` verlangt die
Compose-Datei vier Werte:

| Variable             | Compose-Verhalten                                                                         |
| -------------------- | ----------------------------------------------------------------------------------------- |
| `POSTGRES_PASSWORD`  | `${…:?}` — Stack startet ohne sie **nicht**                                               |
| `IMAP_HOST`          | `${…:?}` — Stack startet ohne sie **nicht**                                               |
| `JWT_SECRET`         | `${…:?}` — Stack startet ohne sie **nicht**                                               |
| `APP_ENCRYPTION_KEY` | `${…:?}` — Stack startet ohne sie **nicht**                                               |

Zwei Schranken greifen: Compose verlangt die Werte, der Server lehnt die bekannten ab.

**Was die Container nicht können.** Beide Dienste laufen mit `no-new-privileges`: Kein Prozess kommt über
ein setuid-Programm an mehr Rechte, als er beim Start hat. Das Backend läuft als `appuser`, Postgres gibt
die Root-Rechte selbst ab. Die zwei Läufe mit Schreibrecht (`docker-publish.yml`, `release.yml`) lassen ihr
Token nicht in der Git-Konfiguration liegen (`persist-credentials: false`).

> **Wenn der Stack deshalb nicht startet:** Fehlt einer der beiden Werte in der `.env`,
> bricht `./update.sh` an `${…:?}` ab. Schlimmer als der Abbruch wäre
> der naheliegende „Fix", einfach neue Schlüssel zu erzeugen: Mit einem neuen
> `APP_ENCRYPTION_KEY` sind die AES-verschlüsselten Schülerfotos und das gespeicherte
> SMTP-Passwort **nicht mehr lesbar**. Der Wechsel ist eine Schlüsselrotation mit
> Datenmigration, keine Konfigurationsänderung — siehe Checkliste in
> [DEPLOYMENT.md](DEPLOYMENT.md#22-secret-guard-vorgabe-scharf).

---

## 🔒 Datenschutz und DSGVO-Konformität

### Automatisierte Löschroutinen

Die Applikation führt automatisierte Cronjobs (`internal/jobs/cron.go`) durch:

- **Ausleihen-Anonymisierung (`FuehreBearbeiterAnonymisierungAus`):** Entfernt `bearbeiter_id` und `rueckgabe_bearbeiter_id` von Ausleihen, die vor mehr als 14 Tagen zurückgegeben wurden; eine laufende Ausleihe behält ihren Bearbeiter. Die Bedingung steht in `repository.praedikatBearbeiterKennung`, und die Selbstprüfung zählt mit ihr den Rückstand („Bearbeiter zurückgegebener Ausleihen").
- **Löschung der Ehemaligen (`FuehreAbgaengerLoeschungAus`):** Hard-Delete von Schülerdatensätzen (`ist_abgaenger = true`) ab dem 30. Januar des Folgejahres, nur anonymisierte Zeilen — die Löschung wartet die Karenz ab und läuft im Cron nach der Anonymisierung (`AbgaengerStichjahr`; nicht zu verwechseln mit der Karenzzeit vor der Anonymisierung, s. u.), sofern keine offenen Ausleihen oder unbezahlten Schadensfälle bestehen. Die Löschung stellt die Frage der Liste in ihrer Transaktion noch einmal, mit gesperrter Zeile (`LoescheAbgaengerEndgueltig`): Wen der LUSD-Import dazwischen zurückholt, der bleibt. Historische Ausleihdaten werden anonymisiert (`schueler_id = NULL`).
- **Lesehistorie befristen (`fuehreLesehistorieBefristungAus`):** Trennt abgeschlossene Ausleihen nach Frist vom Schüler (`schueler_id = NULL`); der Vorgang bleibt für Statistik und Bestandskartei erhalten, nur ohne Person. Zwei Fristen, weil zwei Verarbeitungstätigkeiten (Einstellungen → „Datenschutz & Sitzung", 0 = aus): **Schülerbücherei 1 Tag** (HBDI-Muster „Schulbibliothek": „unverzüglich gelöscht, sofern … nicht mehr notwendig", Muster der LAG Schulbibliotheken in Hessen: „nach Rückgabe des Mediums Löschung beim Ausleiher"), **Lernmittel 730 Tage** (Bestandskartei weist Ausleihe **und** Rücklauf nach, HKM-Leitfaden LMF 11.3; Schadensersatz läuft über die Schulaufsicht, 12.3–12.7). Die lange Frist gilt jedem Buch im Eigentum des Landes (`repository.ExemplarTopfSQL`): Der Leitfaden knüpft die Bestandsverzeichnisse an „alle aus Landesmitteln beschafften Gegenstände" (11.1). Ausleihen mit **offenem Schadensfall** bleiben zugeordnet. Die Selbstprüfung zählt mit denselben Bedingungen den Rückstand; endet eine Ausleihe oder Forderung, wartet sie einen Tag ab diesem Ende, damit der Nachtlauf die fällig gewordenen Zeilen einmal hatte (`internal/jobs/loeschrueckstand_sperre_pg_test.go`). Die Befristung gilt **jedem Leser**, auch dem Kollegium; eine laufende Dauerleihe ist nicht betroffen, weil die Frist mit der Rückgabe beginnt. Gate: `internal/jobs/cron_dsgvo_lesehistorie_pg_test.go` (Paarung Frist × Medienklasse, Schadensfall-Wächter, Aus-Schalter) und `internal/jobs/cron_dsgvo_lesehistorie_eigentum_pg_test.go` (die Klasse folgt dem Eigentum).
- **Gelöschte Leser endgültig löschen (`fuehrePapierkorbLoeschungAus`):** Ein Leser, Schüler oder Kollege, der seit 180 Tagen im Papierkorb liegt, wird mit derselben Tilgung wie „Endgültig löschen" von Hand entfernt (`LoescheAusDemPapierkorb`); einen Schüler hat die Anonymisierung derselben Nacht vorher geleert. Die Löschung stellt die Frage der Liste in ihrer Transaktion noch einmal, mit gesperrter Zeile, und offene Ausleihen und unbezahlte Forderungen halten den Leser. Anonymisieren lässt sich ein Kollege nicht (`chk_leser_lusd_anonymisierung_nur_schueler`), sein Zugangskonto geht schon beim Löschen.
- **Anonymisierung alter Datensätze (`fuehreSchuelerAnonymisierungAus`):** Leert nach Frist (Soft-Delete > 180 Tage; Ehemalige nach der einstellbaren **Karenzzeit** `abgaenger_karenz_tage`, Vorgabe 90 Tage ab dem spätesten von Abgang `abgaenger_seit` und letztem abgeschlossenem Vorgang `letzter_vorgang_am` — letzte Rückgabe oder letzter Schadensabschluss, als Spalte am Leser gespeichert (Migration 137), weil die Lesehistorie-Befristung die Zuordnung über `ausleihen.schueler_id` löst; der Zeitpunkt steht in der Art.-15-Auskunft und sagt nichts darüber, was ausgeliehen war) alle direkt identifizierenden Spalten eines Schülers (Name, Adresse, Geburtsdatum, Schuleintritt, LUSD-ID, Eltern-E-Mail), ersetzt die Ausweisnummer durch `ANON-…`, löscht das verschlüsselte Foto — und tilgt die PII-Spuren aus den **Neben-Tabellen**: den Klarnamen aus `audit_log`, die LUSD-ID, die Ausweisnummern und den Sperrgrund aus `audit_logs`, und die Vormerkungen des Schülers. Ohne diese Tilgung überlebte der Personenbezug bis zur Audit-Aufbewahrung (bis zu 24 Monate) nach der eigentlichen Löschung. Eine `A-`-Nummer, die dabei — oder beim endgültigen Löschen, Zusammenführen, Leeren, Umschreiben — aus `leser` verschwindet, hält ein Trigger in `ausweisnummern_ausgeschieden` fest: nur die Zahl, ohne Person und ohne Datum. Der Generator vergibt sie deshalb nicht noch einmal, und eine alte Karte findet an der Theke niemanden (Migration 146).
- **Erledigte Anliegen und Klassensatz-Reservierungen befristen (`fuehreAnliegenBefristungAus`, `fuehreKlassensatzBefristungAus`):** Löscht erledigte Wünsche, Meldungen und Klassensatz-Reservierungen aus „Mein Portal“ nach der Einstellung `anliegen_tage` (Vorgabe 365 Tage nach der Erledigung, 0 = aus); offene bleiben. Die Lehrkraft sieht Erledigtes kürzer, nach `anliegen_anzeige_tage` (Vorgabe 30) zeigt ihr Portal es nicht mehr; gelöscht ist es damit nicht.

### Dokumente auf dem Arbeitsplatz

PDFs mit Personendaten (DSGVO-Auskunft, Kontoauszug, Rechnung, Bescheid, Mahnbriefe, Kontoauszüge
der Abgänger) öffnet die Oberfläche in einem Tab des Browsers. In den Download-Ordner des
Arbeitsplatzes, wo sie für den Nächsten am Rechner lägen, kommen sie nur, wenn jemand sie selbst
speichert. Der Server schickt sie zum Anzeigen (`inline`), als Anhang nur Dokumente ohne
Personendaten. Regel und Gates: [ARCHITEKTUR.md](ARCHITEKTUR.md) 8.9.

### Datenverschlüsselung

- Schülerfotos: AES-256-GCM-verschlüsselt als `BYTEA` in der Datenbank. Kein Klartext auf dem Dateisystem.
- DB-Backups: `pg_dump → gzip → AES-256-GCM`. Der Schlüssel wird per **scrypt** (speicherhart, 16-Byte-Salt pro Datei) aus `BACKUP_ENCRYPTION_KEY` abgeleitet — nicht per einfachem SHA-256; das nimmt einer erbeuteten Backup-Datei die Offline-Rate-Geschwindigkeit. Versioniertes Format (`BKDF`-Kennung); Dateien ohne die Kennung werden abgelehnt. 0600 Dateiberechtigungen, Rotation (die jüngsten 14 Nächte, dazu 12 Wochenstände; `internal/jobs/backup_aufbewahrung.go`). Das gilt für **alle drei** Backup-Wege: Auch `scripts/backup.sh` und die Vorab-Sicherung von `./update.sh` verschlüsseln über dieselbe Ableitung (`internal/backupkrypto`, Werkzeug `cmd/encrypt-backup` im Container — der Schlüssel verlässt ihn nicht). Klartext-Dumps entstehen nur als benannter Ausnahmefall (fehlgeschlagener Deploy = Rollback-Weg, Verschlüsselung nicht möglich) und werden beim nächsten Lauf eines der beiden Skripte nach 2 statt 30 Tagen gelöscht — gelöscht wird nur bei einem Lauf, nicht nach der Uhr.

#### `APP_ENCRYPTION_KEY` wechseln

Ein neuer Schlüssel allein repariert nichts, er zerstört: Schülerfotos
(`schueler_fotos.foto_encrypted`) und das gespeicherte SMTP-Passwort
(`mail_settings_config.smtp_password_encrypted`) liegen mit dem **alten** Schlüssel
verschlüsselt in der Datenbank. Wer nur die Umgebungsvariable austauscht, hat sie danach
unwiederbringlich verloren — die Anwendung meldet dann bloß „entschlüsselung
fehlgeschlagen".

Dafür gibt es `cmd/rotate-encryption-key`. Es entschlüsselt jeden Datensatz mit dem alten
und verschlüsselt ihn mit dem neuen Schlüssel, alles in **einer** Transaktion: Entweder
ist am Ende alles umgeschlüsselt oder nichts.

**Kein Platzhalter in den Befehlen.** Der Schlüssel steht in einer Shell-Variablen: Wörtlich
eingefügt scheitert ein Befehl mit `<neu>` harmlos an der bash-Syntax, die Zeile
`echo "APP_ENCRYPTION_KEY=<neu>" >> .env` aber läuft durch, schreibt fünf Zeichen in die
`.env`, und der Server verweigert beim nächsten Start den Dienst (Längenprüfung in
`cmd/server/main.go`).

**Auf dem Server** (kein Go nötig — das Binary liegt im Image, und im Container sind
`APP_ENCRYPTION_KEY` und `DATABASE_URL` bereits gesetzt). Alles in **derselben**
Shell-Sitzung ausführen, damit `$NEUER_APP_ENCRYPTION_KEY` erhalten bleibt. Das Werkzeug liest den neuen
Schlüssel aus dieser Variablen; `-e NEUER_APP_ENCRYPTION_KEY` ohne Wert reicht ihn in den Container,
ohne dass er in der Prozessliste des Servers steht wie ein Argument:

```bash
cd /root/bibliothek

# 0. Backup ziehen. Immer. Der Abzug trägt alle Schülerdaten im Klartext: Er liegt gepackt im
#    Sicherungsordner und ist nur für den eigenen Benutzer lesbar (umask 077, in Klammern nur
#    für diese Zeile). Gelöscht wird er im letzten Schritt unten; bleibt er liegen, räumt ihn die
#    Uhr für den Klartext-Rest nach zwei Tagen weg (DEPLOYMENT.md, Abschnitt 6).
mkdir -p backups
( umask 077; docker compose exec -T postgres-db pg_dump -U postgres bibliothek | gzip > backups/vor-rotation.sql.gz )
gzip -t backups/vor-rotation.sql.gz && ls -lh backups/vor-rotation.sql.gz

# 1. Schlüssel erzeugen und merken
export NEUER_APP_ENCRYPTION_KEY=$(openssl rand -hex 32)
echo "Neuer Schlüssel: $NEUER_APP_ENCRYPTION_KEY"

# 2. Probelauf — liest und rechnet alles durch, schreibt nichts
docker compose exec -T -e NEUER_APP_ENCRYPTION_KEY backend ./rotate-encryption-key -pruefen
```

Erst wenn dort **„Probelauf erfolgreich"** steht, weiter — und die nächsten drei Zeilen
zusammen absenden, weil die Anwendung dazwischen nicht lesen kann:

```bash
docker compose exec -T -e NEUER_APP_ENCRYPTION_KEY backend ./rotate-encryption-key
echo "APP_ENCRYPTION_KEY=$NEUER_APP_ENCRYPTION_KEY" >> .env
docker compose up -d backend
```

Kontrolle:

```bash
./scripts/pruefe_secrets.sh          # APP_ENCRYPTION_KEY muss grün sein
grep -c APP_ENCRYPTION_KEY .env      # genau 1
```

Und die Prüfung, die kein Skript ersetzt: in der Oberfläche einen Schüler **mit Foto**
öffnen. Erscheint das Bild, ist die Umschlüsselung wirklich durch — nicht nur laut
Logzeile.

Danach den Abzug aus Schritt 0 löschen, er trägt die Schülerdaten im Klartext:

```bash
rm backups/vor-rotation.sql.gz
```

**Lokal / ohne Container:**

```bash
export NEUER_APP_ENCRYPTION_KEY=$(openssl rand -hex 32)
read -rsp "Alter APP_ENCRYPTION_KEY: " ALT; echo

APP_ENCRYPTION_KEY="$ALT" DATABASE_URL="$DATABASE_URL" \
  go run ./cmd/rotate-encryption-key -pruefen
```

> **Reihenfolge beachten, wenn noch `ENFORCE_PROD_SECRETS=false` in der `.env` steht:**
> Einen Schalter setzt man nicht — der Guard ist von selbst
> scharf (`bereitschaft.IstGeheimnisSchutzScharf`). Erst rotieren, dann den Schlüssel in die `.env`,
> **dann** die `false`-Zeile entfernen. Andersherum verweigert der Server den Start, weil
> er noch den bekannten Default vorfindet.

> **Steht `APP_ENCRYPTION_KEY` gar nicht in der `.env`?** Auf dem Prod-Stack startet
> `docker-compose.yml` dann nicht (`${APP_ENCRYPTION_KEY:?}`). Nur der
> lokale Stack (`docker-compose.local.yml`) fällt auf den Default
> `super-secure-aes-key-32-chars-ok` zurück — dort ist er im Container als
> Umgebungsvariable gesetzt, das Kommando findet ihn also von selbst.

#### Wenn der Server nach einem Schlüsselwechsel nicht mehr startet

Symptom: Caddy liefert **502**, `docker compose up -d backend` meldet trotzdem „Started".
Der Container startet, der Prozess beendet sich sofort — `cmd/server/main.go` prüft die Schlüssellänge
und bricht mit einer Zeile der Stufe ERROR ab, wenn sie nicht genau 32 oder 64 beträgt.

```bash
docker compose logs --tail=20 backend     # zeigt die Zeile mit "level":"ERROR"
grep -n APP_ENCRYPTION_KEY .env           # steht dort ein unbrauchbarer Wert?
```

Ist der Wert kaputt und wurde **noch nicht** rotiert, muss der **alte, gültige** Wert
zurück in die Zeile — mit ihm sind die Daten verschlüsselt. Er steht im Backup der `.env`
bzw. in der Passwortablage. Die Zeile nur zu entfernen hilft auf dem Prod-Stack nicht:
`docker-compose.yml` hat keinen Default, ohne die Zeile startet
der Stack gar nicht.

```bash
read -rsp "Alter APP_ENCRYPTION_KEY: " ALT; echo
sed -i '/^APP_ENCRYPTION_KEY=/d' .env
echo "APP_ENCRYPTION_KEY=$ALT" >> .env
grep -c '^APP_ENCRYPTION_KEY=' .env      # genau 1
docker compose up -d backend
```

Wurde bereits rotiert, darf die Zeile **nicht** gelöscht werden: Dann muss der richtige
neue Schlüssel hinein (er steht im Scrollback des Rotationslaufs, den das Kommando
ausdrücklich ausgibt). Im Notfall führt der Weg über `backups/vor-rotation.sql.gz` und
`cmd/restore-backup`.

#### `BACKUP_ENCRYPTION_KEY` wechseln

Der Wechsel schlüsselt nichts um: Jede Sicherung öffnet nur der Schlüssel, der bei ihrem
Entstehen galt (`cmd/restore-backup` nimmt ihn aus der Umgebung). Durch den Wechsel geht
nichts verloren, solange der alte Schlüssel aufbewahrt wird, bis die letzte Sicherung von
davor gelöscht ist. Geschützt sind nur die Sicherungen, die danach entstehen: Eine Datei von
davor liest weiter, wer sie und den alten Schlüssel hat.

Was nach dem Wechsel am alten Schlüssel hängt:

| Sicherung                      | Ort                                   | fällt weg                                                                                              |
| ------------------------------ | ------------------------------------- | ------------------------------------------------------------------------------------------------------ |
| Nachtsicherung `backup_…`      | Volume des Containers, `/app/backups` | nach 92 Tagen, wenn jede Nacht eine neue entsteht (`internal/jobs/backup_aufbewahrung.go`)                      |
| vor einem Update `vordeploy_…` | `backups/` im Programmverzeichnis     | beim ersten Update nach 30 Tagen                                                                       |
| von Hand `bibliothek_backup_…` | `backups/` im Programmverzeichnis     | beim ersten Lauf von `scripts/backup.sh` nach 7 Tagen                                                  |
| Kopie außer Haus               | S3-Speicher, falls eingerichtet       | wie die Nachtsicherung: Das Programm löscht dort nach derselben Regel (`internal/jobs/backup_auslagerung.go`)   |

**Auf dem Server,** im Programmverzeichnis, alles in **derselben** Shell-Sitzung:

```bash
# 1. Stimmt die Kopie des alten Schlüssels außerhalb des Servers? Nach Schritt 3 steht er
#    nirgends sonst mehr. Verglichen wird im Container; der Schlüssel des laufenden
#    Programms verlässt ihn nicht.
read -rsp "Alter Schlüssel aus der Kopie außerhalb des Servers: " KOPIE; echo
printf '%s' "$KOPIE" | docker compose exec -T backend sh -c '[ "$(cat)" = "$BACKUP_ENCRYPTION_KEY" ]' && echo "Kopie stimmt" || echo "Kopie weicht ab: nicht weitermachen"
```

Erst wenn dort **„Kopie stimmt"** steht, weiter:

```bash
# 2. Neuen Schlüssel erzeugen und anzeigen. Er kommt jetzt in die Kopie außerhalb des
#    Servers. Der alte bleibt dort stehen, mit dem Datum von heute als Tag des Wechsels.
NEU=$(openssl rand -hex 32)
echo "Neuer Schlüssel: $NEU"

# 3. Die Zeile in der .env ersetzen und das Backend mit dem neuen Schlüssel starten.
sed -i '/^BACKUP_ENCRYPTION_KEY=/d' .env
echo "BACKUP_ENCRYPTION_KEY=$NEU" >> .env
grep -c '^BACKUP_ENCRYPTION_KEY=' .env      # genau 1
docker compose up -d backend
```

Kontrolle:

```bash
# 4. Gilt der neue Schlüssel im Programm?
printf '%s' "$NEU" | docker compose exec -T backend sh -c '[ "$(cat)" = "$BACKUP_ENCRYPTION_KEY" ]' && echo "neuer Schlüssel gilt" || echo "im Programm gilt ein anderer Schlüssel"

# 5. Eine Sicherung mit dem neuen Schlüssel. Das Skript öffnet die Datei zur Probe wieder,
#    bevor es Erfolg meldet.
./scripts/backup.sh
```

Bis zur nächsten Nachtsicherung (02:30 UTC) öffnet der laufende Schlüssel keine der
Nachtsicherungen im Container. Die Probe am Sonntag (03:30 UTC) nimmt die jüngste und läuft
nach dieser Nacht wieder durch.

**Eine Sicherung von vor dem Wechsel öffnen.** Mit dem laufenden Schlüssel endet das Werkzeug
mit „entschlüsselung fehlgeschlagen (falscher Schlüssel oder beschädigte/manipulierte
Datei?)" und schreibt nichts. Der alte Schlüssel kommt aus der Kopie und wird für diesen
einen Aufruf über die Shell gereicht: Bei `docker compose` geht eine Variable der Shell der
`.env` vor. `$ENC` ist die Datei, gewählt wie in
[resilience_and_recovery.md](resilience_and_recovery.md) §2a, Schritt 1.

```bash
read -rsp "BACKUP_ENCRYPTION_KEY aus der Zeit der Sicherung: " ALT; echo
( umask 077; BACKUP_ENCRYPTION_KEY="$ALT" docker compose run --rm --no-deps -T --entrypoint ./restore-backup backend /dev/stdin < "$ENC" > wiederherstellung.sql )
```

**Wann der alte Schlüssel wegkann:** wenn keine Datei von vor dem Wechsel mehr liegt. Die
Namen tragen den Zeitpunkt.

```bash
docker compose exec -T backend ls /app/backups
ls backups
```

Dann den alten Schlüssel aus der Kopie streichen und auf dem Blatt bei der Schule austragen
([PFLEGEKONZEPT.md](PFLEGEKONZEPT.md), Anhang).

### Adressdaten, Eltern-E-Mail und Rechtsgrundlage (VVT-Grundlage)

Adressspalten (`strasse`, `hausnummer`, `plz`, `ort`) und `eltern_email` sind **bewusst
vorhanden**, weil die Daten fachlich nötig sind.
Beides steht in Anlage 1 der SchDSV (1.4 Anschrift, 1.14 E-Mail der Eltern).

`telefon` kommt allein aus der bisherigen Bibliothekssoftware oder von Hand; beim Schüler erlaubt Anlage 1 es nur mit Einwilligung
(1.5 und 1.15). Das Programm zeigt die Nummer in der Akte und tut sonst nichts mit ihr.
`altdaten` sind die Angaben, die die bisherige Bibliothekssoftware über eine Person führte und für die das Programm kein Feld hat
(die Übernahme bringt alles mit): beim Kollegium die private Anschrift, bei
jedem etwa Geschlecht, Anmeldedatum und Ausleihen je Jahr. Sie stehen in der Auskunft und in keiner
anderen Antwort, fallen mit der Anonymisierung und mit dem Löschen des Lesers und bleiben beim
Zusammenführen an der Person. Was ein Feld hat, steht nicht noch einmal darin: Wer ein Feld berichtigt
oder leert, findet den alten Wert nicht ein zweites Mal. Die Ausnahme ist `LeserEtkDaten`, der letzte
Etikettendruck: Er nennt Namen und Anschrift von damals. Einzeln löschen lassen sie sich nur in der
Datenbank: `UPDATE leser SET altdaten = NULL WHERE id = '…'`. Die Tabelle `altdaten` trägt keinen Leser; nur die
Bestelldokumente darin nennen Adresse und Nachricht dessen, der bestellt hat, und ein Freitext an einem
ausgesonderten Buch kann einen Namen tragen.
`bemerkung` ist Freitext über die Person: in der Akte, in der Auskunft, mit der Anonymisierung leer.

**Was das System mit der Eltern-E-Mail tut:** Sie wird im Schülerprofil als `mailto:`-Link angezeigt
(`LeserakteStammdaten.svelte`). Die Mahnliste nennt sie nicht, und die Vorlage
`MAHNUNG_ELTERN` füllt den **gedruckten** Elternbrief (`internal/pdf/mahnbrief.go`). **Es geht keine automatische E-Mail an Eltern** —
Mahn-Mails des Bulk-Laufs gehen an die **Klassenleitungen**
(`internal/api/mahnwesen/mahnlisten_versand.go`). Entscheidung: **keine Eltern-Mahnmail** — § 15 SchDSV erlaubt die Eltern-E-Mail nur
für erforderliche Schulkommunikation, und der gedruckte Brief plus Klassenleitung deckt
das Mahnwesen ab. Wer eine Eltern-Mahnmail einführt, ergänzt das VVT und den
Datenschutzhinweis **vorher**.

**Berichtigung und Löschung einzelner Felder:** Anschrift, Eltern-E-Mail, Telefon und Bemerkung lassen
sich im Schülerprofil einzeln leeren — das schreibt NULL in die Spalte. Belegt durch `internal/api/leser/schueler_feld_leeren_pg_test.go` (gegen echtes
PostgreSQL, in beide Richtungen: löschbar ist, was löschbar sein darf — Vor-/Nachname,
Klasse und Ausweisnummer werden mit 400 abgelehnt, `geburtsdatum` bleibt als Schlüssel
des LUSD-Abgleichs unlöschbar).

**Zwei Tätigkeiten, zwei Rechtsgrundlagen:** die Lernmittelausleihe nach Art. 6 Abs. 1 lit. e DSGVO
i. V. m. §§ 83, 153 HSchG (öffentlich-rechtlich, kein Vertrag) und die Schülerbücherei mit Einwilligung
nach lit. a, für Minderjährige durch die Erziehungsberechtigten. Zweck, Anschrift, Eltern-E-Mail und
Löschung je Tätigkeit stehen im Entwurf des VVT nach HBDI-Muster
([datenschutz/vvt_entwurf.md](datenschutz/vvt_entwurf.md)); bestätigen muss die Einordnung der
schulische Datenschutzbeauftragte.

**Aufbewahrung/Löschung:** Nach dem Abgang eines Schülers (ohne offene Vorgänge) leert die
Anonymisierungsroutine (`repository.AnonymisiereAbgaenger`) diese Felder nach der Karenzzeit
(`abgaenger_karenz_tage`, Vorgabe 90 Tage); Lesehistorie nach Frist (oben, beide einstellbar). Was bei der Schule liegt: [datenschutz/nachweis.md](datenschutz/nachweis.md#10-was-bei-der-schule-liegt), Abschnitt 10.

---

## ⏱️ Verbindungsfristen (Slowloris)

Eine Anfrage, die formal korrekt ist und trotzdem nie endet, hält Verbindung, Goroutine
und im Zweifel eine Datenbankverbindung fest. `ReadHeaderTimeout` allein begrenzt nur die
**Kopfzeilen**, nicht den **Rumpf**: Wer `Content-Length: 10000000` ankündigt und danach ein
Byte pro Minute nachreicht, bliebe beliebig lange verbunden. Die `fristMiddleware` hilft
dagegen nicht: Ein
Kontext-Deadline bricht kein blockierendes `Read` auf der Verbindung ab.

| Frist                                   | Wert                        | Gilt für                                                                                              |
| --------------------------------------- | --------------------------- | ----------------------------------------------------------------------------------------------------- |
| `ReadHeaderTimeout`                     | 5 s                         | Kopfzeilen                                                                                            |
| `ReadTimeout` (`api.LesefristVorgabe`) | 30 s                        | Kopf **und** Rumpf, alle gewöhnlichen Endpunkte                                                       |
| Lesefrist der Import-Pfade              | 5 min (`langLaufendeFrist`) | `erweitereLesefristFuerLangeUploads`, dieselbe Pfadliste wie die Bearbeitungsfrist                    |
| `IdleTimeout`                           | 120 s                       | Zwischen zwei Anfragen einer Keep-Alive-Verbindung                                                    |
| `WriteTimeout`                          | **bewusst nicht gesetzt**   | Es gälte für die ganze Antwort — und `/events` (SSE) ist definitionsgemäß eine Antwort, die nie endet |

Die Schreibrichtung begrenzt stattdessen Caddy (`write_timeout 600s`) und für die
Bearbeitungsdauer die `fristMiddleware`. Beide Richtungen der Lesefrist sind belegt
(`internal/api/middleware_lesefrist_test.go`): Ein langsamer Rumpf auf einem gewöhnlichen
Endpunkt wird abgeschnitten, derselbe Rumpf auf `/api/import/…` geht durch. Der Test
läuft gegen einen echten Server, nicht gegen einen `ResponseRecorder` — der kennt die
Verbindung nicht und hätte die Middleware grün durchlaufen lassen, ohne dass je eine
Frist gesetzt wurde.

---

## 🛡️ Netzwerksicherheit & Security-Header

Restriktive HTTP-Header in `internal/middleware/sicherheitskopfzeilen.go`:

- `frame-ancestors 'none'` — verhindert Clickjacking via iFrame
- `form-action 'self'` — Formulare nur an eigene API
- `script-src 'self'` — kein externes Script-Loading
- `base-uri 'self'` — fällt **nicht** auf `default-src` zurück; ohne die Direktive biegt
  ein eingeschleustes `<base href>` jede relative URL der SPA um
- `object-src 'none'` — Plugin-Inhalte sind ein klassischer Umgehungsweg für `script-src`
- `X-Content-Type-Options: nosniff`
- `X-Frame-Options: DENY`
- `Cache-Control: no-store` für jede Antwort unter `/api/` (Abschnitt unten)

### Der Browser legt keine Antwort der Schnittstelle ab

Jede Antwort unter `/api/` trägt `Cache-Control: no-store`, gesetzt in derselben Middleware.
Das verlangt OWASP ASVS 5.0, 14.3.2: „anti-caching HTTP response header fields (i.e.,
Cache-Control: no-store) so that sensitive data is not cached in browsers". Ohne den Kopf legt
der Browser Listen, Akten und die Auskunft als PDF auf der Festplatte ab. Das Abmelden löscht
dort nichts; an einem Rechner, an dem nacheinander mehrere Leute unter demselben Konto arbeiten,
ließen sie sich mit einem Werkzeug auslesen, bis der Browser sie selbst überschreibt. `no-store`
gilt auch für Zwischenspeicher im Netz (RFC 9111, 5.2.2.5).

- **Ausnahmen:** Die Vorgabe steht vor dem Handler, ein eigener Kopf überschreibt sie. Das tun
  zwei Routen ohne Personendaten: die Buchcover (`/api/images/cover`, `public`) und die
  Buchnummern der Theke (`/api/action/buchbarcodes`, `no-cache` mit ETag, an der 200 wie an der
  304). Das Passfoto setzt `no-store` selbst.
- **Strichcode-Bilder** (`/api/barcode`) tragen keinen eigenen Kopf: Ihre Adresse enthält
  beim Ausweis die Ausweisnummer.
- **Nicht betroffen:** die Programmdateien der Oberfläche außerhalb von `/api/`. Der Service
  Worker legt nur sie ab, keine Antwort der Schnittstelle (`frontend/vite.config.js`). Die
  Warteschlange der Theke ohne Netz ist ein eigener Speicher mit Ausweis- und Buchnummern bis
  zum Nachbuchen ([VVT-Entwurf](datenschutz/vvt_entwurf.md), Zusatz zu Tätigkeit 1 und 2).
- **Gate:** `internal/api/pii_antwort_pg_test.go` verlangt `no-store` an jeder lesenden Route ab
  Stufe 1 und an den Routen, deren Adresse eine Personenkennung trägt
  (`adresseTraegtPersonendaten`); `internal/middleware/sicherheitskopfzeilen_test.go` prüft die Vorgabe
  selbst.
- **Nicht gebaut:** `Clear-Site-Data` beim Abmelden, das ASVS 14.3.1 als Hilfe nennt. Es wirkt
  nur beim Abmelden über den Knopf, und der Browser legt keine Antwort mit Personendaten mehr
  ab, die es dort zu löschen gäbe.

### `img-src` ohne `https:`

Ein pauschales `https:` erlaubte Bilder von **jedem** fremden Server. Gemessen in Chromium mit
dieser Richtlinie: `<script>` und `onerror` in eingeschleustem Markup blockiert sie, ein `<img>`
mit fremder Adresse lüde und trüge in der Adresse Daten nach außen.

Cover direkt bei Google Books und OpenLibrary zu holen, meldete den Browser jeder Lehrkraft
bei einem Dritten an und gäbe dabei preis, welche ISBNs die Schule gerade ansieht. Alle
Ansichten laufen deshalb über den eigenen Cover-Proxy
(`frontend/src/lib/utils/coverSrc.js` → `/api/images/cover`, Host-Allowlist in
`internal/api/katalog/cover.go`). Die Bilder kommen unverändert an, nur eben vom eigenen Server.

`data:` und `blob:` bleiben erlaubt: erzeugte Barcodes/QR-Codes und Datei-Vorschauen
vor dem Hochladen.

`style-src` behält `'unsafe-inline'`, und das bleibt eine bewusste Entscheidung: Das
Frontend setzt an rund 30 Stellen inline `style`-Attribute, ein Dutzend davon mit
interpolierten Werten (Ausweis-Designer: `style="left: {el.x}mm"`). Nonces gelten für
`<style>`-**Elemente**, nicht für style-**Attribute**, und `'unsafe-hashes'` scheidet
aus, weil sich der Hash eines interpolierten Werts bei jedem Rendern ändert.

Gate: `frontend/src/lib/utils/coverHerkunft.test.js` durchsucht den gesamten
Frontend-Quelltext nach direkt eingebundenen Fremdadressen. Genau dieses Gate hat beim
Umbau eine Stelle gefunden, die eine Textsuche übersehen hatte
(`lib/components/buchakte/useBuchakte.svelte.js`).

### Antworten gehen mit gzip gepackt hinaus

`internal/api/kompression.go` packt JSON-Antworten, den CSV-Export des Bestands und die
Textdateien der Oberfläche (HTML, CSS, JavaScript, SVG), wenn der Browser es anbietet.
Kompression über TLS ist die Voraussetzung des BREACH-Angriffs: Ein Angreifer lässt den
Browser des Opfers viele angemeldete Anfragen mit eigenem Text schicken und liest an der
Länge der gepackten Antwort ab, ob sein Text mit einem Geheimnis im selben Rumpf
übereinstimmt.

- **Keine angemeldete Anfrage von fremder Seite:** Sitzungs- und CSRF-Cookie tragen
  `SameSite=Strict`. Eine Seite unter einer fremden Domain löst damit keine Anfrage aus, die
  die Sitzung trägt.
- **Kein Token im gepackten Rumpf:** Das Sitzungs-Token steht nur im Cookie-Kopf; gepackt
  wird der Rumpf, nicht der Kopf. Das CSRF-Token steht in einem Rumpf allein bei
  `GET /api/csrf-token`; diese Antwort liegt unter der Mindestgröße von 1024 Byte und geht
  unverpackt hinaus.
- **Gate:** `internal/api/kompression_pg_test.go` prüft am Router des Betriebs, was gepackt
  wird und was nicht, darunter die Antwort von `/api/csrf-token`.

---

## 🔍 Automatische Sicherheitsprüfungen (CI)

Die Prüfungen kommen aus **zwei** Quellen, und das ist der Punkt, an dem man sich
verzählt.

**Vier Jobs in `.github/workflows/security-scan.yml`** — bei jedem Push und Pull Request
auf `main`, zusätzlich **montags 07:00 UTC** (frisch veröffentlichte CVEs treffen auch
Code, der sich nicht geändert hat) und auf Knopfdruck:

| Prüfung                   | Sieht                                                                                                                                                              | Blinder Fleck                       |
| ------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ----------------------------------- |
| `govulncheck`             | Bekannte CVEs in Go-Abhängigkeiten, **aufrufbezogen** (meldet nur, was tatsächlich erreicht wird)                                                                  | Eigener Code                        |
| `gosec`                   | Muster im Go-Quelltext (SAST), Ausschlussliste in `scripts/gosec-gate.sh`                                                                                          | Zusammenhänge über Funktionsgrenzen |
| `npm audit`               | CVEs in Frontend-Abhängigkeiten (`--audit-level=high --omit=dev`, `scripts/npm-audit-gate.sh`, auch im pre-push-Hook)                                              | Eigener Code                        |
| `trivy` + Container-Smoke | Das gebaute Image; dazu: läuft es unprivilegiert, sind die per `exec.Command` gerufenen Werkzeuge da (`pg_dump`), ist jedes Volume-Ziel für `appuser` beschreibbar | Anwendungslogik                     |

**`govulncheck` läuft über `scripts/govulncheck-gate.sh`**, in der CI
wie im pre-push. Der Unterschied zum nackten `govulncheck ./...`: Das Gate kennt benannte
Ausnahmen (`security/vuln-ausnahmen.json`) — je mit Grund, einem Nachweis, der als Test im
Repo steht, und einer Wiedervorlage. Es wird rot bei allem, was nicht in der Liste steht,
bei einer überfälligen Wiedervorlage und auch dann, wenn eine Ausnahme gar nicht mehr
gemeldet wird: Dann gibt es einen Fix, und der Eintrag gehört gelöscht. Ohne benannte
Ausnahme hielte eine Meldung ohne Fix jeden Push auf, und `--no-verify` würde zur
Gewohnheit.

Die Liste der Ausnahmen ist leer. Gegen GO-2026-6452 (excelize) korrigiert der eingesetzte
Stand der Bibliothek auch den Auslagerungs-Weg
(`TestNegativerSharedStringIndex_AuslagerungsWegStuerztNichtAb` in
`internal/pkg/xlsxgrenze/negativer_sharedstring_test.go`). **Die Abwehr bleibt als zweite Lage:** `xlsxgrenze.Optionen()` setzt beide Grenzen gleich, und die Tests daneben
halten das fest.

Die drei Importwege öffnen und lesen ihre Datei nur über
`xlsxgrenze.LeseMappe`: Die Entpackgrenze, die Abweisung verschlüsselter OLE-Container (deren
Entschlüsselungsweg in excelize an einer selbst gewählten Zahl ungebremst rechnet,
CVE-2026-107219) und eine Schranke, die einen Absturz der Bibliothek an einer präparierten
Datei zum Fehler „ungültige Datei" macht, statt den Prozess zu reißen — excelize fängt eigene
Abstürze nicht ab. Eingesetzt ist excelize v2.11.1, die Fassung mit den Korrekturen zu fünfzehn
gemeldeten Schwachstellen dieser Art (Dependabot Nr. 21 bis 29, CVE-2026-107211 bis CVE-2026-107216).
Wer eine vierte Lesestelle baut, geht durch `LeseMappe`, nicht an ihr vorbei.

Die Schranke fängt einen Absturz, keine Schleife. Eine der Meldungen
betrifft das Lesen der Zeilen selbst (CVE-2026-107212): Stand hinter einer gültigen Zeile eine
mit einer Nummer weit jenseits der Blattgrenze von 1.048.576, zählte `GetRows` jede fehlende
Zeile ab; nach der Meldung hält eine Datei von 1,5 KB die Anfrage elf Tage auf einem
Prozessorkern fest. Dagegen hilft nur der korrigierte Stand der Bibliothek, der die Zeile mit
einem Fehler abweist (`TestLeseMappe_ZeilennummerJenseitsDerBlattgrenzeWirdAbgewiesen` in
`internal/pkg/xlsxgrenze/zeilennummer_test.go`). Die übrigen dieser sechs liegen
auf Wegen, die das Programm nicht geht: Entschlüsselung (der OLE-Container wird vorher
abgewiesen), Pivot-Tabellen, Datenschnitte und das Rechnen von Formeln.

**CodeQL läuft daneben, ohne Datei im Repository.** Für dieses Repository ist GitHubs
**Standard-Setup** aktiv (Settings → Code security → Code scanning). Es analysiert `go`,
`javascript-typescript` und `actions` und erscheint als die drei Checks `Analyze (…)`.
Das ist die Prüfung, die keine der vier oben leistet: Sie baut einen Datenflussgraphen
und fragt, ob etwas von außen Kontrolliertes irgendwo ungeprüft ankommt.

> **Kein zweiter CodeQL-Job.** Zwei Konfigurationen vertragen sich nicht: Ein eigener Job
> neben dem Standard-Setup scheitert reproduzierbar beim Hochladen des Ergebnisses und
> hinterlässt zwei dauerhaft rote Checks ohne einen zusätzlichen Befund. Wer je
> eigene Query-Suiten braucht, schaltet **zuerst** das Standard-Setup ab.

Zwei Dinge dazu ehrlich benannt:

- **Kostenlos, weil dieses Repository öffentlich ist.** Für ein privates Repository wäre
  dieselbe Analyse kostenpflichtig (GitHub Code Security). Beim Umstellen auf privat
  fällt sie weg und meldet das nicht von allein.
- **Der JavaScript-Extraktor liest `.js`, aber keine `.svelte`-Dateien** — gemessen am
  11.08.2026: 78 Dateien mit 9.741 Zeilen gegen 188 Dateien mit 24.604 Zeilen. Das klingt
  nach einem Drittel, trifft aber die richtige Hälfte: Anmeldung, `apiFetch`,
  Rechte-Logik und die Stores liegen in `.js`; in den `.svelte`-Dateien steht überwiegend
  Markup.

### Log-Injection: von der Senke abgewehrt

CodeQL meldet Fundstellen `go/log-injection`; in dieser Anwendung sind sie Fehlalarme, weil die Senke
escaped: `slog.SetDefault` hängt seit Go 1.21 auch das Paket `log` ein, alle `log.Printf` laufen
durch den `JSONHandler`. Am laufenden Container nachgestellt: `GET /api/%0ASYSTEM:…` ergibt einen
einzigen Eintrag, der Umbruch steht escaped im String. Der Kommentar an `slog.SetDefault` in
`cmd/server/main.go` hält fest: Wer diese Zeile entfernt oder ein `log.SetOutput` dahinter setzt,
hebt die strukturierte Ausgabe **und** diesen Schutz auf.

### Mail-Inhalt: gewollt und als reiner Text verschickt

CodeQL meldet `go/email-injection` an `w.Write(nachricht)` in `internal/mailservice/versand.go`:
Text aus einer Anfrage steht in einer Mail. Das ist hier die Aufgabe (Mahnungen, Meldungen,
Bestellungen mit Text angemeldeter Konten). Jeder Weg, das auszunutzen, ist zu: Alle Mails
gehen durch `internal/mailservice`. Kopfzeilen nehmen keinen Zeilenumbruch an
(`pruefeKopfzeilen`; Tests `mail_kopfzeilen_test.go`, Anhang-Namen `mail_nachricht_test.go`).
Der Text geht als `text/plain` in quoted-printable hinter der zufälligen Grenze von
`multipart.Writer`, einen Punkt am Zeilenanfang verdoppelt der `Data`-Schreiber von `net/smtp`.
Links in Mails nehmen die eingestellte Adresse (`AdresseFuerLinks`), nie den Host der Anfrage.
Eine Meldung dieser Regel ist erst ein Befund, wenn einer dieser Wege aufgeht.

### Streichen mit `replace` in Tests: ein Leerzeichen statt nichts

CodeQL meldet `js/incomplete-multi-character-sanitization` an `replace(muster, '')`, sobald das
Muster mehr als ein Zeichen trifft: Aus den Resten kann wieder ein Tag entstehen
(`<scr<script>ipt>`). In den Tests ist das kein Befund, sie lesen nur eigenen Quelltext; offen
bleibt die Meldung trotzdem. Darum ersetzen die Hygiene-Tests Tags und Blöcke durch ein
Leerzeichen, `frontend/src/lib/hygiene-quellen.js` überspringt Kommentare mit einem Scanner, und
Tests, die erzeugtes HTML lesen, nehmen `DOMParser` und `textContent`.

### Lieferkette

- **Keine Installationsskripte:** npm führt beim Installieren keine Skripte der Abhängigkeiten
  aus (`frontend/.npmrc`, `ignore-scripts=true`). Das gilt auf dem Entwicklungsrechner, in der
  CI und beim Bau des Images; das Dockerfile kopiert die Datei vor `npm ci`. Ein kompromittiertes
  Update bringt sein Schadprogramm meist in einem solchen Skript mit, und auf dem
  Entwicklungsrechner liefe es mit Zugang zu GitHub, den Servern und der `.env`. Gate:
  `docs/npm_ohne_installationsskripte_test.go`.
- **Wartezeit für neue Fassungen:** Dependabot schlägt eine neue Fassung erst nach sieben Tagen
  vor (`cooldown` in `.github/dependabot.yml`); Sicherheits-Updates kommen ohne Wartezeit.
- **Wer Code nach `main` bringt:** ein Pull Request mit der Freigabe des Eigentümers und allen
  Prüfläufen grün, oder ein Admin direkt ([PFLEGEKONZEPT.md](PFLEGEKONZEPT.md), Abschnitt 2).
  Der Testserver folgt `main`; ein übernommenes Konto eines Kollaborateurs bringt allein keinen
  Code dorthin.

### Prüfungen vor dem Push (lokal)

- Beide Hooks prüfen zuerst jede neue und geänderte Datei (`scripts/git-hooks/keine-daten.sh`):
  Erlaubt sind nur die Formate, die das Repository führt, bis 1 MB und mit höchstens zwanzig
  verschiedenen Nummern in Ausweisform. Der Hook vor dem Push prüft jeden Commit für sich. Sie
  greift nur, wo die Hooks installiert sind: `--no-verify`, ein anderer Rechner und das Hochladen
  über die GitHub-Seite umgehen sie.
- Bilder lässt die Sperre nur für die Hilfe zu (`frontend/src/lib/components/hilfe/bilder/`, WebP). Was
  darauf zu sehen ist, prüft keiner der beiden Hooks: Bilder der Hilfe entstehen an einer
  Wegwerf-Instanz mit erfundenen Namen, nie an einer Datenbank mit echten.
- Namen von Personen, der Schule und der bisherigen Bibliothekssoftware hält
  `scripts/git-hooks/nie-oeffentlich.pl` auf, in neuen Zeilen, neuen Dateinamen, Nachrichten von
  Commits und Tags und in Zweignamen. Die Wörter stehen in
  `.git/info/nie-oeffentlich`, außerhalb des Repositorys; fehlt die Liste, warnt der Hook und hält
  nichts auf. Kodierte Schreibweisen und Bilder sieht er nicht, die Texte eines Pull Requests auch nicht.

- `scripts/git-hooks/pre-push` (installiert per `scripts/install-hooks.sh`): neun Gates
  (Schritte 1–6 samt 1b, 2b und 4b), darunter Go-Tests, `golangci-lint`, `svelte-check`,
  Vitest, `npm audit` und `gosec`. Sie entfallen, wenn nur Tags auf schon hochgeladenen Commits
  hinausgehen (`docs/pre_push_tags_test.go`); Release und Image verlangen dann die Prüfläufe auf
  GitHub (`scripts/tag-gate.sh`). Der Hook sagt außerdem an, **was er
  nicht geprüft hat** — die `*_pg_test.go` überspringen sich ohne `TEST_DATABASE_URL`
  still, mit grünem „ok" daneben.
- `../security-scan.sh`, `scripts/pruefe_secrets.sh`, `scripts/sonar_scan.sh` — siehe
  [SCRIPTS.md](SCRIPTS.md).

---

## 📋 Audit-Trail

- Alle administrativen Aktionen und Buchbewegungen werden in `audit_logs` protokolliert (append-only als Konvention — kein UPDATE/DELETE außer der DSGVO-PII-Tilgung; kein DB-Trigger-Zwang, siehe Migration 083).
- Ausleihe und Rückgabe (Bücher wie Geräte) schreiben ihre Audit-Zeile **in derselben Transaktion**, vor dem Commit: Kann die Spur nicht geschrieben werden, gibt es die Buchung nicht (`repository.ProtokollAbfragen.ProtokolliereAusleihe/ProtokolliereRueckgabe` verlangen die Transaktion des Aufrufers). Admin-Aktionen (`ProtokolliereAdminAktion`: Übergehen eines Hinweises, Wareneingang-Sammelbuchung) stehen weiter neben dem Vorgang.
