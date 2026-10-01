# Bibliothek – Schulbibliotheks-Software

Eine webbasierte Verwaltungssoftware für Schulbibliotheken. Das System unterstützt die Abwicklung von Buch- und Hardware-Ausleihen mittels eines integrierten Barcode-Scanner-Konzepts.

---

## Tech-Stack

| Komponente | Technologie                                           |
| ---------- | ----------------------------------------------------- |
| Backend    | Go 1.27.1 (go.mod = Dockerfile), `net/http`, `pgx/v5` |
| Frontend   | Svelte 5 (Runes), Tailwind CSS, Vite                  |
| Datenbank  | PostgreSQL 18                                         |
| Echtzeit   | Server-Sent Events (SSE)                              |
| Deployment | Docker Compose, Caddy (Reverse Proxy)                 |

---

## Hauptfunktionen

- **Zentrale Omnibox (Scanner-Dispatcher):** Ein Eingabefeld verarbeitet alle Barcode-Scans. Ohne Präfix wird in der Reihenfolge Buch → Ausweis → Volltextsuche aufgelöst — die Ausweise aus dem Altsoftware-Altbestand tragen nackte Nummern und dürfen nicht neu gedruckt werden. Die Präfixe sind eine Abkürzung, keine Voraussetzung. Neue Ausweisnummern bekommen seit dem 16.09.2026 die Vorsilbe `A-` (Ausweis) statt `S-`/`L-` — wer jemand ist, steht in den Stammdaten und nicht auf der Karte; gelesen werden `S-` und `L-` weiter, weil es Nummern von früher gibt. Bücher tragen `B-`, Geräte `G-`.
- **Fristenberechnung:** Berücksichtigung von LMF-Büchern (Stichtag 31. Juli), Sonderbeständen (CDs, DVDs, Hörbücher) und Ferien-Leseclub; eine Frist nach Tagen, die auf Wochenende, Feiertag oder Ferien fällt, rückt auf den nächsten Schultag.
- **Audit-Trail:** Ereignisprotokollierung für administrative Aktionen (append-only als Konvention; die DSGVO-Tilgung ist die bewusste Ausnahme).
- **Datenschutz-Funktionen:** Löschroutinen für Schulabgänger, AES-256-Verschlüsselung für Schülerfotos.
- **LUSD-Schnittstelle:** Import von Schülerdaten aus dem LUSD-System.
- **Leserdatei:** Schüler und Kollegium in einer Liste (Migration 123). Die Art — Schüler, Lehrkraft, LiV und die Sonderkonten Praktikum, Sekretariat, U-plus, Fachbereich (Migration 153) — steht in der Akte und entscheidet keine Rechte; `schueler` ist seither eine Sicht auf `leser`, damit Klassenlisten, LUSD-Abgleich und Löschfristen weiter nur Schüler meinen.
- **Altsoftware-Altbestandsübernahme:** Titel, Exemplare, Personen und offene Ausleihen aus der Vorgängersoftware — mit Savepoint je Datensatz und Abgleich gegen den tatsächlichen Zeilenzuwachs (`cmd/altsoftware-altbestand`).
- **Hardware-Verwaltung:** Ausleihe von Laptops/Tablets inklusive Zubehör-Checklisten.
- **Druck-Center:** Erstellung von Barcode-Etiketten und Ausweisen; die Aufschrift der Karte richtet sich nach der Art des Lesers („Schülerausweis", „Lehrerausweis" oder „Leserausweis").
- **Bestellwesen:** Bedarfsvorschläge aus dem Bestand, Bestellmail an den Händler samt Barcodebogen, Wareneingang — und für Händler, die selbst etikettieren, ein Bestätigungs-Link, über den der Lieferant seine Etiketten druckt und die Bestellung selbst bestätigt.
- **Inventur:** Session-gebundene Bestandsaufnahme mit Scanner, Fehlbestandsliste und Aufarbeitung.
- **Rollenbasierte Zugriffskontrolle (RBAC):** Vier Rollen vergibt der Admin — Admin, Leitung (Admin minus Benutzerverwaltung und Einstellungen, Migration 122), Mitarbeiter (Tresen-Betrieb) und Helfer (Kiosk-Betrieb ohne Schülerrechte). Kollegium ist keine davon, sondern der Grundzustand jeder Lehrkraft: nur Klassensatz-Reservierung im eigenen Portal. Angemeldet wird gegen den Schul-Mailserver per IMAP — die Anwendung speichert kein Benutzerpasswort.
- **Öffentliche Seiten:** Katalog `/katalog` (Suche mit Cover und Verfügbarkeit) und Bibliotheks-Monitor `/monitor` (Slideshow für den Flur) — beide ohne Anmeldung, beide ohne Personendaten ([FACHKONZEPT.md §16](FACHKONZEPT.md)).
- **Kollegiums-Portal & Selbstanmeldung:** Lehrkräfte melden sich mit dem Schul-Postfach an, reservieren Klassensätze und geben Wünsche/Meldungen ab; die Bibliothek schaltet Zugangsanfragen frei.
- **Selbstprüfung der Betriebsbereitschaft:** Eine Seite unter _System_, die eine einzige Frage beantwortet — was ist eingerichtet, aber nicht in Betrieb? Sie fängt die wiederkehrende Fehlerart ab, bei der eine fertige Funktion still nichts tut, weil eine Einstellung fehlt (Details: [FACHKONZEPT.md §15](FACHKONZEPT.md)).

---

## Dokumentation

**Wo finde ich was?** — nach Frage, nicht nach Dateiname:

| Ich will …                                                                                                                      | Dokument                                                                                                                         |
| ------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------- |
| wissen, was **offen** ist — zu tun, zu prüfen, zu entscheiden — und in welcher Reihenfolge                                      | [OFFEN.md](OFFEN.md) — nur der erste Block                                                                                       |
| das System bedienen (Theke, Leserdatei, Mahnwesen, Einstellungen)                                                               | [HANDBUCH.md](HANDBUCH.md)                                                                                                       |
| den **LUSD-Import** verstehen oder fahren: Spalten für das Sekretariat, Umbenennung ohne Schüler-ID, Karenzzeit, Zusammenführen | [LUSD.md](LUSD.md)                                                                                                               |
| wissen, welche fachliche Regel gilt (Fristen, Vormerkung, DSGVO, Rollen)                                                        | [FACHKONZEPT.md](FACHKONZEPT.md)                                                                                                 |
| das System betreiben, deployen, sichern, wiederherstellen                                                                       | [DEPLOYMENT.md](DEPLOYMENT.md), [resilience_and_recovery.md](resilience_and_recovery.md), [SCRIPTS.md](SCRIPTS.md)               |
| wissen, wer das Programm pflegt — oder als Vertretung ein Update einspielen oder eine Sicherung zurückholen                     | [PFLEGEKONZEPT.md](PFLEGEKONZEPT.md)                                                                                             |
| etwas abnehmen (LUSD, Versetzung, Klassensatz)                                                                                  | [abnahme_checkliste.md](abnahme_checkliste.md)                                                                                   |
| Datenschutz beurteilen (welche Daten, welche Fristen, welche Rechte)                                                            | [datenschutz/nachweis.md](datenschutz/nachweis.md) zum Weitergeben; im Einzelnen [SECURITY.md](SECURITY.md), [PII_MATRIX.de.md](PII_MATRIX.de.md), [datenschutz/](datenschutz/) |
| Barrierefreiheit beurteilen (was die Gates prüfen, was offen ist)                                                               | [FACHKONZEPT.md §19](FACHKONZEPT.md), [HANDBUCH.md](HANDBUCH.md) „Bedienung ohne Maus"                                           |
| am Code arbeiten                                                                                                                | [arc42/05-bausteinsicht.md](arc42/05-bausteinsicht.md), [invarianten.md](invarianten.md), [api_inventar.md](api_inventar.md), [sweeps.md](sweeps.md) |
| die **Architektur** verstehen oder beurteilen — Ziele, Kontext, Bausteine, Laufzeit, Verteilung, Entscheidungen, Risiken        | [arc42/](arc42/README.md) — die vollständige Architekturdokumentation in zwölf Kapiteln                                          |

### Bedienen und fachlich verstehen

| Dokument                                                       | Inhalt                                                                                                                                                                                                                  |
| -------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| [HANDBUCH.md](HANDBUCH.md)                                     | Benutzerhandbuch — jeder Bereich aus Sicht der Bibliothek, mit den öffentlichen Seiten und den 14 Einstellungs-Kategorien                                                                                               |
| [LUSD.md](LUSD.md)                                             | **LUSD-Import ohne Schüler-ID:** was der Bericht enthalten muss, drei Zuordnungsstufen, Umbenennungs-Paarung, Karenzzeit vor der Anonymisierung, Zusammenführen von Hand, Ablauf zum Schuljahreswechsel, Code-Landkarte |
| [lusd-simulation-2026-09-02.md](lusd-simulation-2026-09-02.md) | Messprotokoll: 1.890 Schüler, drei Schuljahre, 40 Prüfungen — die Zahlen hinter LUSD.md                                                                                                                                 |
| [FACHKONZEPT.md](FACHKONZEPT.md)                               | Vollständige fachliche Feature-Spezifikation (Ausleihregeln, Mahnwesen, Vormerkungen, DSGVO, RBAC, Katalog …)                                                                                                           |
| [abnahme_checkliste.md](abnahme_checkliste.md)                 | Durchlauf für die manuellen Abnahmen (LUSD, Versetzung, Klassensatz)                                                                                                                                                    |

### Betreiben

| Dokument                                                 | Inhalt                                                                                          |
| -------------------------------------------------------- | ----------------------------------------------------------------------------------------------- |
| [PFLEGEKONZEPT.md](PFLEGEKONZEPT.md)                     | Pflegekonzept und Wartungshandbuch (Entwurf): Zuständigkeiten, Update und Wiederherstellung für die Vertretung, wiederkehrende Aufgaben, Ende der Pflege |
| [blatt_vorlage.md](blatt_vorlage.md)                     | Vorlage für das Blatt bei der Schule (Erreichbarkeit, Server, Ort der Schlüssel) zum Ausdrucken |
| [DEPLOYMENT.md](DEPLOYMENT.md)                           | Produktions-Deployment, Umgebungsvariablen, Caddy, Backups                                      |
| [resilience_and_recovery.md](resilience_and_recovery.md) | Backup (verschlüsselt + manuell), Restore-Probe, Notfall-Wiederherstellung, Cronjob-Einrichtung |
| [SCRIPTS.md](SCRIPTS.md)                                 | CLI-Werkzeuge: Altsoftware-Altbestand, Foto-Migration, Backup, Deployment, Lasttest                 |
| [altsoftware_schema_befund.md](altsoftware_schema_befund.md)     | Altsoftware-Altbestand: Schema, Barcodes, Schreibpfad — alle Zahlen gemessen                        |

### Datenschutz und Sicherheit

| Dokument                                                                           | Inhalt                                                                                                                               |
| ---------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------ |
| [datenschutz/nachweis.md](datenschutz/nachweis.md)                                 | Datenschutz-Nachweis (Entwurf) zum Weitergeben an Schulleitung, Datenschutzbeauftragten und Schulträger: Daten, Fristen, der Test hinter jeder Zusage, Ablauf bei einer Datenpanne, bekannte Lücken |
| [SECURITY.md](SECURITY.md)                                                         | Sicherheitskonzept, DSGVO, Schutzmaßnahmen, Löschroutinen                                                                            |
| [PII_MATRIX.de.md](PII_MATRIX.de.md)                                               | Jede Route nach Schülerdaten eingestuft (Stufe 0–3) — vom Gate `api/pii_matrix_test.go` mit dem Code deckungsgleich gehalten         |
| [datenschutz_offene_punkte.md](datenschutz_offene_punkte.md)                       | Datenschutz-Arbeitsliste: Code-Punkte, Schul-/DSB-Punkte, bewusste Nicht-Befunde                                                     |
| [datenschutz/vvt_entwurf.md](datenschutz/vvt_entwurf.md)                           | Entwurf Verzeichnis von Verarbeitungstätigkeiten — zwei Tätigkeiten: Lernmittelausleihe, Schülerbücherei; TOM-Anhang aus SECURITY.md |
| [datenschutz/datenschutzhinweis_art13.md](datenschutz/datenschutzhinweis_art13.md) | Entwurf Datenschutzhinweis nach Art. 13 DSGVO für Schüler/Eltern — zwei Fassungen (Lernmittel, Schülerbücherei)                      |

### Entwickeln und prüfen

| Dokument                               | Inhalt                                                                                                                                                                                                                                                                                                                                                                                                          |
| -------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| [arc42/](arc42/README.md)              | **arc42-Architekturdokumentation** (12 Kapitel, je eine Datei): Ziele und Stakeholder, Randbedingungen, Kontext, Lösungsstrategie, Bausteinsicht, zehn Laufzeitszenarien, Verteilung/CI, querschnittliche Konzepte, 24 Architekturentscheidungen als ADR, Qualitätsszenarien mit Gate, Risiken und Schulden, Glossar. Die frühere Kurzfassung ARCHITECTURE.md ist am 18.09.2026 darin aufgegangen |
| [invarianten.md](invarianten.md)       | Invarianten-Katalog: was immer gelten muss und auf welcher Ebene es durchgesetzt ist                                                                                                                                                                                                                                                                                                                            |
| [sweeps.md](sweeps.md)                 | Die Prüfachsen: Bugklassen, ihre Detektoren und Ratschen — neben dem Raster die Bestands-Achse                                                                                                                                                                                                                                                                                                              |
| [OFFEN.md](OFFEN.md)                   | **Die eine Liste** alles Offenen — Fehler, Entscheidungen, Betrieb, Schule — mit Reihenfolge; neue Funde kommen nur hierher                                                                                                                                                                                                                                                                                     |
| [mittel_konzept.md](mittel_konzept.md) | Landes- und Kreismittel: Schadensersatz-Bescheide (Teil A, Konzept) und getrennte Töpfe in der Beschaffung (Teil B, erster Schnitt gebaut 10.09.2026)                                                                                                                                                                                                                                                           |
| [api_inventar.md](api_inventar.md)     | **Vollständiges** Routenverzeichnis (generiert): alle Go-Routen, alle Frontend-Aufrufer, Abgleich in beide Richtungen — `./scripts/api_inventar.sh`                                                                                                                                                                                                                                                             |
| `docs.go` (Swagger)                    | Interaktive API-Doku, **nur bei `APP_ENV=local`/`development`** unter `/swagger`. Deckt die **annotierten** Endpunkte ab (am 26.09.2026 82 Operationen auf 70 Pfaden von 220 registrierten Routen) — das vollständige Verzeichnis ist `api_inventar.md`. Neu erzeugen: `swag init -g main.go -o docs`; ein Test (`docs/swagger_drift_test.go`) schlägt fehl, sobald die Datei von den `@Router`-Annotationen abweicht |

> Eine Änderungshistorie gibt es bewusst nicht als Datei — `git log` ist ausführlicher und
> kann nicht veralten.

---

## Schnellstart (lokal)

### Voraussetzungen

- Go 1.27.1 (wie go.mod/Dockerfile)
- Node.js (npm)
- PostgreSQL (lokal oder via Docker)

> **PG-Integrationstests auf macOS:** `pg_dump`/`psql` 18 liegen in
> `/opt/homebrew/opt/libpq/bin` und müssen VOR den PATH (`brew`-Standard ist 16) —
> ein älterer Client verweigert den neueren Server, und die zwei
> Backup-Proben-Tests scheitern dann scheinbar grundlos (so passiert am 31.08.2026).

### Mit Docker

```bash
docker compose -f docker-compose.local.yml up -d
```

Backend: `http://localhost:8084` · DB: `localhost:5434`

### Manuell

**1. Umgebungsvariablen**

```bash
cp .env.example .env
# DATABASE_URL, JWT_SECRET (≥32 Zeichen), APP_ENCRYPTION_KEY (32 Bytes) anpassen
# Nur auf dem Entwicklungsrechner: APP_ENV=local und IMAP_HOST=mock (jedes Passwort gilt)
```

**2. Backend starten**

```bash
go run main.go
# Führt Datenbank-Migrationen automatisch aus
```

**3. Frontend starten**

```bash
cd frontend
npm ci                    # nicht `npm install` — der Lockfile ist verbindlich
npm run dev
# → http://localhost:5173
```

> **Auf den Port achten.** Der Entwicklungs-Server reicht `/api`, `/login`, `/uploads` und
> `/events` an `127.0.0.1:8084` durch — das ist der **lokale Docker-Stack**. Startest du
> das Backend wie oben von Hand, gilt der `PORT` aus deiner `.env` (Vorgabe der
> Beispieldatei: 8081), und du musst das Ziel mitgeben:
>
> ```bash
> VITE_API_TARGET=http://127.0.0.1:8081 npm run dev
> ```
>
> Bis zum 12.08.2026 war das Ziel fest auf 8083 verdrahtet — den Port des
> **Produktions**-Stacks. Wer dieser Anleitung folgte, bekam eine Oberfläche, deren
> API-Aufrufe alle ins Leere liefen, ohne dass irgendetwas auf den Port hinwies.

---

## Systemarchitektur (Kurzübersicht)

```
Globale Kette (api/router.go): Security-Header → CORS → Body-Limit → Timeout
                               → Rate-Limit → CSRF
        │
        ▼
Pro Route: RequirePermission(...) / RequireRoles(...)   ← Auth + RBAC sitzen hier,
        │                                                 nicht in der globalen Kette
        ▼
Handler (api/) → Service (internal/service/) → Repository (repository/)
        │                                               │
        ▼                                               ▼
SSE Broker (Echtzeit)                         PostgreSQL (pgx/v5)
```

Details: [arc42/05-bausteinsicht.md](arc42/05-bausteinsicht.md), Abschnitt 5.2.1 (Anfragekette)

---

## Sicherheit

- JWT HMAC-only (kein `alg=none`)
- Brute-Force-Schutz: `email|ip`-Composite-Key
- CSRF: Double-Submit Cookie
- AES-256-GCM für Schülerfotos
- SMTP: STARTTLS erzwungen, mit Zertifikatsprüfung
- CSV-Formel-Injection-Schutz (OWASP CWE-1236)
- Decompression-Bomb-Guard bei Bild-Uploads
- Produktions-Secret-Guard: **von selbst scharf** (seit 05.09.2026) — außerhalb von
  `APP_ENV=local/development/test` verweigert der Server den Start bei bekannten
  Default-Secrets; nur ein ausdrückliches `ENFORCE_PROD_SECRETS=false` schaltet das für
  eine Testphase ab ([DEPLOYMENT.md](DEPLOYMENT.md#22-secret-guard-vorgabe-scharf))

Details: [SECURITY.md](SECURITY.md)
