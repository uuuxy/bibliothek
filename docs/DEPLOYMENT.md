# Deployment Guide

> Zuletzt aktualisiert: 2026-12-16

---

## Übersicht

Das System besteht aus:

- **Go-Backend** (Port 8083 Produktion / 8084 lokal)
- **PostgreSQL 18**
- **Caddy** als Reverse-Proxy (TLS-Terminierung)
- **Docker Compose** als Orchestrierung

---

## 1. Umgebungsvariablen (Pflicht)

Alle Secrets werden über Umgebungsvariablen übergeben. **Niemals Secrets in die `.env` des Repos committen.**

| Variable                                                                   | Beschreibung                                                                                                                                                                                                                                 | Anforderung                                                                                                                                                                                                                                |
| -------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `DATABASE_URL`                                                             | PostgreSQL-DSN                                                                                                                                                                                                                               | Pflicht                                                                                                                                                                                                                                    |
| `JWT_SECRET`                                                               | HMAC-Signatur-Schlüssel                                                                                                                                                                                                                      | Pflicht, ≥ 32 Zeichen                                                                                                                                                                                                                      |
| `APP_ENCRYPTION_KEY`                                                       | AES-256-Schlüssel für Schülerfotos **und** das gespeicherte SMTP-Passwort                                                                                                                                                                    | Pflicht, genau 32 Bytes (oder 64 Hex-Zeichen)                                                                       |
| `APP_ENV`                                                                  | Umgebung. Auf einem Server bleibt `production`; `local` / `development` / `test` lassen die Beispiel-Geheimnisse und `IMAP_HOST=mock` (jedes Passwort) gelten und leiten HTTP nicht auf HTTPS um                                 | `docker-compose.yml` setzt fest `production`, ein Eintrag in der `.env` wirkt dort nicht; `local` setzt nur `docker-compose.local.yml`                                                                                                      |
| `ENFORCE_PROD_SECRETS`                                                     | Harte Start-Verweigerung bei Default-Secrets                                                                                                                                                                                                 | **Vorgabe scharf** außerhalb von `local/development/test`; nur ausdrückliches `false` schaltet ab                                                                                                                                          |
| `PORT`                                                                     | HTTP-Port des Backends                                                                                                                                                                                                                       | Pflicht                                                                                                                                                                                                                                    |
| `IMAP_HOST`                                                                | IMAP-Server der Schule — prüft das Passwort der Konten mit Anmeldeverfahren IMAP (Vorgabe jedes Kontos)                                                                                                                                      | **Pflicht, wenn `LDAP_URL` fehlt.** Ohne beide bricht der Start ab (`weder IMAP_HOST noch LDAP_URL ist gesetzt`); lokal `IMAP_HOST=mock` zusammen mit `APP_ENV=local`                                                                      |
| `IMAP_PORT`                                                                | IMAP-Port                                                                                                                                                                                                                                    | Standard: 993.                                                                                                                                                                                                                             |
| `LDAP_URL`                                                                 | Verzeichnisdienst für Konten mit Anmeldeverfahren LDAP und für das Schülerkonto im Katalog: `ldaps://host:636` oder `ldap://host:389` (dann StartTLS)                                                                                                                            | Leer = kein LDAP. Gesetzt, verlangt der Start `LDAP_BIND_DN`, `LDAP_BIND_PASSWORT`, `LDAP_BASIS_DN` und `LDAP_FILTER`, sonst bricht er ab (ARCHITEKTUR.md A30)                                                                             |
| `LDAP_BIND_DN`, `LDAP_BIND_PASSWORT`                                       | Dienstkonto, das den Eintrag eines Kontos sucht                                                                                                                                                                                              | Braucht nur Leserechte; das Passwort ist ein Geheimnis der `.env`. Fehlt ihm das Leserecht an Name und Klasse der Schüler, liest sie das Schülerkonto als die angemeldete Person                                                                                                                                                                          |
| `LDAP_BASIS_DN`                                                            | Wo gesucht wird, mit allen Unterordnern, etwa `DC=schule,DC=local`; mehrere Ordner mit `;` getrennt                                                                                                                                          | Ein Ordner, den es nicht gibt, steht im Log und sperrt die übrigen nicht aus; das Dienstkonto muss nicht darin liegen. Für das Schülerkonto im Katalog muss auch der Ordner der Schüler darunter sein; sonst steht bei jeder ihrer Anmeldungen „Schülerkonto: Der Benutzername trifft keinen Eintrag im Verzeichnisdienst“ im Log                                                                                                                      |
| `LDAP_FILTER`                                                              | Filter mit `%s` für die LDAP-Kennung des Kontos                                                                                                                                                                                              | `%s` ist die LDAP-Kennung, der Name, den die Person beim Anmelden tippt; feste Teile dürfen dazu, etwa eine Gruppe; für das Schülerkonto dürfen sie Schüler nicht ausschließen. Active Directory: `(&(objectClass=user)(|(sAMAccountName=%s)(userPrincipalName=%s@schule.local)))`; OpenLDAP: `(uid=%s)`                                                                                                                                |
| `LDAP_CA_DATEI`                                                            | Zertifikat (PEM) der eigenen Zertifizierungsstelle, wenn nur sie das Zertifikat des Servers bestätigt                                                                                                                                        | Pfad **im Container**: Der Ordner `LDAP_CA_ORDNER` auf dem Rechner (Vorgabe `./certs`, von git ausgenommen) liegt dort unter `/app/certs`, etwa `LDAP_CA_DATEI=/app/certs/ca.pem`; Ordner und Datei muss der Benutzer im Container (UID 1000) lesen dürfen. Leer = Zertifikate des Systems                                                                    |
| `SELBSTANMELDUNG_DOMAIN`                                                   | Maildomain, deren Postfächer sich selbst anmelden dürfen (z. B. `musterschule.example`). Eine Lehrkraft ohne Konto bekommt beim ersten Login einen **inaktiven** Eintrag (Rolle Kollegium) und wird unter Benutzer & Rechte freigeschaltet. Die einzige Quelle für die Domain der Schule: Auch die Anmeldung und der Sammelversand an die Klassenleitungen hängen sie an einen Namen ohne „@“, und der LUSD-Import trägt als Klassenleitung nur Adressen dieser Domain ein | **Empfohlen** — leer = aus, dann muss jedes Kollegiums-Konto von Hand angelegt werden; die Selbstprüfung meldet den Zustand als Warnung                                                                                                    |
| `SCHUELERANSICHT`                                                          | `true` lässt den Katalog mit der Anmeldung der Schüler beginnen und nennt darunter einen Demo-Zugang (demo, Passwort demo): Er öffnet ihn als erfundenes Kind; gespeichert wird nichts ([FACHKONZEPT.md](FACHKONZEPT.md) §16.4)                       | Leer = aus. Nur für einen Server zum Vorführen                                                                                                                                                                                             |
| `ALLOWED_ORIGIN`                                                           | Erlaubte Herkunft für CORS (die Frontend-Adresse der Schule)                                                                                                                                                                                 | Empfohlen in Produktion.                                                                                                                                                                                                                   |
| `TRUSTED_PROXIES`                                                          | CIDRs/IPs, deren `X-Forwarded-For` geglaubt wird (Rate-Limit, Login-Brute-Force, Audit-Log). Genau **ein** Hop: Client = rechtester Eintrag, den Caddy angehängt hat                                                                        | Ohne sie gilt **nur Loopback** als vertrauenswürdig — hinter Caddy auf einem anderen Host also nötig. Ein Eintrag, der weder Netz noch Adresse ist, fällt weg; der Start nennt ihn im Log, die Selbstprüfung als Warnung                   |
| `BACKUP_DIR`                                                               | Zielverzeichnis der automatischen Backups                                                                                                                                                                                                    | Standard siehe [resilience_and_recovery.md](resilience_and_recovery.md)                                                                                                                                                                    |
| `BACKUP_ENCRYPTION_KEY`                                                    | AES-256-Schlüssel der Backups                                                                                                                                                                                                                | **Ohne ihn läuft kein Backup** — der Job überspringt sich mit einer Logzeile; sichtbar wird das im Admin-Dashboard über `/api/admin/system/backup-status`                                                                                  |
| `S3_ENDPOINT`, `S3_ACCESS_KEY`, `S3_SECRET_KEY`, `S3_BUCKET`, `S3_USE_SSL` | Optionaler Offsite-Upload der verschlüsselten Backups (`internal/jobs/backup_auslagerung.go`); am Speicher löscht das Programm nach derselben Aufbewahrung wie im Volume                                                                              | Nur gemeinsam sinnvoll; fehlt eine, unterbleibt der Upload. Je Server ein eigener Bucket, denn die Aufbewahrung zählt alle Sicherungen darin; die Versionierung am Bucket bleibt aus, sonst behält der Speicher jede gelöschte Sicherung als ältere Fassung |
| `SMTP_HOST`                                                                | SMTP-Server                                                                                                                                                                                                                                  | Optional (Mahnwesen)                                                                                                                                                                                                                       |
| `SMTP_PORT`                                                                | SMTP-Port                                                                                                                                                                                                                                    | Standard: 587                                                                                                                                                                                                                              |
| `SMTP_USER`                                                                | SMTP-Benutzername                                                                                                                                                                                                                            | Optional                                                                                                                                                                                                                                   |
| `SMTP_PASSWORD`                                                            | SMTP-Passwort                                                                                                                                                                                                                                | Optional                                                                                                                                                                                                                                   |
| `SMTP_FROM`                                                                | Absender-Adresse                                                                                                                                                                                                                             | Optional                                                                                                                                                                                                                                   |
| `SMTP_ALLOW_INSECURE_TLS`                                                  | TLS-Zertifikatsprüfung deaktivieren (TLS bleibt)                                                                                                                                                                                             | Nur für Legacy-SMTP-Server.                                                                                                                                                                                                                |
| `SMTP_ALLOW_PLAINTEXT`                                                     | Versand **ganz ohne** TLS erlauben, wenn der Server kein STARTTLS anbietet                                                                                                                                                                   | Nur für ein Legacy-Relay. Ohne diese Variable bricht der Versand in dem Fall ab, statt Mahntexte im Klartext zu schicken.                                                                                                                  |
| `INITIAL_ADMIN_EMAIL`                                                      | E-Mail des initialen Admins — gelesen **nur**, wenn die Tabelle `benutzer` leer ist                                                                                                                                                          | **Pflicht beim ersten Start**, keine Vorgabe. Fehlt sie oder ist der Wert keine Adresse, bricht der erste Start ab, und die Tabelle bleibt leer; ein System mit Konten startet ohne sie. Ein Passwort gibt es dazu nicht (Anmeldung per IMAP); die Adresse muss auf dem Mailserver der Schule existieren, sonst kommt der so angelegte Admin nicht hinein. Eine falsche Adresse lässt sich danach nicht über die Variable berichtigen (die Tabelle ist nicht mehr leer), nur am Konto in der Datenbank |
| `INITIAL_ADMIN_LDAP_KENNUNG`                                               | Gesetzt, entsteht der erste Admin als LDAP-Konto mit dieser Kennung                                                                                                                                                                          | Nur beim ersten Start. **Pflicht, wenn `IMAP_HOST` fehlt**; sonst bricht der erste Start ab, denn ein IMAP-Admin käme ohne Mailserver nicht hinein                                                                                                                                                                                                                                                                                                                                                     |
| `RATE_LIMIT`                                                               | Globales Limit in Requests/s je Anmeldung; ohne gültige Anmeldung je IP, je IP zusammen das Zehnfache                                                                                                                                         | Vorgabe **100** (der Produktionswert). Ein unlesbarer Wert wird protokolliert und ignoriert, es gilt dann die Vorgabe. Umstellen: Wert in der `.env` setzen, dann `docker compose up -d`; das startet das Backend neu.                      |

**Nicht als Variable, sondern in der Oberfläche:** Mail-Zugangsdaten (Einstellungen → Mail)
und die **Öffentliche Adresse** (Einstellungen → Erreichbarkeit & Alarme) leben in der Datenbank. Die `SMTP_*`-Variablen werden
beim ersten Start einmalig übernommen und sind danach nur noch Rückfall — beim Debuggen
also die DB-Zeile ansehen, nicht die `.env`. Die Öffentliche Adresse (z. B.
`https://bibliothek.schule.de`) ist die Grundlage des Bestätigungs-Links an Lieferanten;
ohne sie verschickt das System Bestellungen ohne Link. Der Server kann sie nicht erraten:
Hinter dem Reverse-Proxy sieht er nur seinen internen Namen.

---

## 2. Produktions-Deployment (Hetzner/Docker)

**Wo der Stack liegt:** `/root/bibliothek`. Zieht der Stack einmal um, stehen die Pfade in
DEPLOYMENT (vier), SECURITY, SCRIPTS und `scripts/pruefe_secrets.sh`.

### 2.1 `.env`-Datei anlegen

Auf dem Server eine `.env`-Datei (nicht im Repo) anlegen. **Die Geheimnisse werden
erzeugt, nicht abgetippt** — ein wörtlich übernommenes `<mindestens-32-zeichen-…>` ist
43 Zeichen lang, besteht damit jede Längenprüfung und ist zugleich ein Wert, der in diesem
Repository nachzulesen ist:

```bash
cd /root/bibliothek

# Zufällige Geheimnisse direkt in die .env schreiben.
# ÜBERALL -hex, NIRGENDS -base64 — die Begründung steht direkt darunter.
{
  echo "POSTGRES_PASSWORD=$(openssl rand -hex 24)"
  echo "JWT_SECRET=$(openssl rand -hex 32)"
  echo "APP_ENCRYPTION_KEY=$(openssl rand -hex 32)"      # 64 Hex = 32 Byte
  echo "BACKUP_ENCRYPTION_KEY=$(openssl rand -hex 32)"
} >> .env
```

> **Warum `-hex` und nicht `-base64`?** `POSTGRES_PASSWORD` landet unverändert in der
> `DATABASE_URL`:
>
> ```
> postgres://postgres:PASSWORT@postgres-db:5432/bibliothek?sslmode=disable
> ```
>
> Base64 erzeugt `/`, `+` und `=`. Ein `/` im Passwort beendet für den URL-Parser den
> Host-Teil, ein `+` verschiebt den Rest — der Server startet dann nicht mehr:
>
> ```
> failed to parse as URL (invalid port "…" after host)
> ```
>
> Ein Passwortwechsel läuft dann scheinbar sauber durch (`ALTER ROLE`, Container „Started"),
> und die Anwendung ist trotzdem unten. `scripts/pruefe_secrets.sh` meldet ein solches
> Zeichen in `POSTGRES_PASSWORD` als kritisch.
>
> `-hex` liefert nur `0-9a-f` und ist in jeder URL unverändert gültig. Für die anderen
> Werte wäre Base64 unschädlich, aber eine Regel ohne Ausnahme ist leichter zu befolgen
> als eine mit.

**Nach jedem Passwortwechsel am Live-Pfad prüfen, nicht an der Datei** — sonst wiederholt
sich genau der Fall oben:

```bash
docker compose up -d
docker logs bibliothek-backend --since 2m 2>&1 | grep -iE "pool|error"
curl -s -o /dev/null -w "health: %{http_code}\n" https://DEINE-DOMAIN/health
```

Richtig ist: `Database connection pool successfully initialized.` und `health: 200`.

Den Rest von Hand ergänzen — das sind Einstellungen, keine Geheimnisse:

```bash
# /root/bibliothek/.env
APP_ENV=production
# ENFORCE_PROD_SECRETS ist von selbst scharf — nichts zu setzen
# Das eigene Postfach am Mailserver der Schule; ohne Eintrag bricht der erste Start ab
INITIAL_ADMIN_EMAIL=
SMTP_HOST=smtp.example.com
SMTP_USER=user@example.com
SMTP_FROM=bibliothek@schule.de
```

`SMTP_PASSWORD` gehört ebenfalls hinein, wird aber nicht erzeugt, sondern vom Mailserver
vorgegeben. Es steht nur für die Erstbefüllung in der `.env`: Ab dem ersten Start ist die
Einstellung in der Oberfläche maßgeblich (`mail_settings_config`).

> **`BACKUP_ENCRYPTION_KEY` nicht vergessen** — die Vorab-Sicherung vor jedem Update und die
> Sicherung von Hand verschlüsseln damit, und die Nachtsicherung braucht ihn, sobald sie unter
> Einstellungen → Sicherung eingeschaltet ist; ohne ihn überspringt sie sich mit einer Logzeile
> (`internal/jobs/backup.go`). Das fällt sonst erst auf, wenn man ein Backup braucht. Mindestens 32
> Zeichen: Die Ableitung läuft
> per **scrypt** (speicherhart, gesalzen) — das erschwert den Offline-Rateangriff auf eine
> entwendete Backup-Datei erheblich, ersetzt aber keine Passphrase-Entropie; eine kurze
> bleibt kurz.
> Und: **Beide** Schlüssel **aufbewahren**, außerhalb des Servers — die `.env` steht in
> keiner Sicherung. Ohne `BACKUP_ENCRYPTION_KEY` ist kein verschlüsseltes Backup
> wiederherstellbar. Ohne `APP_ENCRYPTION_KEY` bringt die Wiederherstellung zwar die
> Datenbank zurück, aber Schülerfotos und das gespeicherte SMTP-Passwort bleiben unlesbar.
> Ob der laufende Schlüssel zum Bestand passt, meldet System → Betriebsbereitschaft
> („Schlüssel und Bestand").

Kontrolle, bevor der Stack startet:

```bash
./scripts/pruefe_secrets.sh          # alles grün?
grep -c '^JWT_SECRET=' .env          # genau 1
```

### 2.2 Secret Guard (Vorgabe scharf)

Der Server verweigert den Start mit bekannten Beispiel-Geheimnissen für `JWT_SECRET` oder
`APP_ENCRYPTION_KEY` **von selbst**, sobald `APP_ENV` nicht `local`/`development`/`test`
ist (Regel: `bereitschaft.IstGeheimnisSchutzScharf`). `docker-compose.yml`
verlangt die beiden Werte zusätzlich per `${VAR:?}` — ohne sie startet der Stack nicht.

| Phase              | `ENFORCE_PROD_SECRETS`   | Verhalten                                                                                                        |
| ------------------ | ------------------------ | ---------------------------------------------------------------------------------------------------------------- |
| Echter Betrieb     | nicht gesetzt (Standard) | Server **verweigert den Start**, wenn ein bekannter Default für `JWT_SECRET` oder `APP_ENCRYPTION_KEY` aktiv ist |
| Testphase, bewusst | `false` (ausdrücklich)   | Stack startet auch mit Beispielwerten; Log warnt, Selbstprüfung gelb, `pruefe_secrets.sh` rot                    |

> Mit `false` als Vorgabe reichte eine vergessene Zeile, um den Schulserver mit dem
> JWT-Schlüssel aus dem Repository zu betreiben. `APP_ENV` ist daran gekoppelt: `local`/`development`/`test`
> schalten den Guard ab, solange `ENFORCE_PROD_SECRETS` nicht gesetzt ist — und erlauben
> zugleich `IMAP_HOST=mock`, also die Anmeldung mit jedem Passwort.

Fehlermeldung bei Default-Secret, als Zeile der Stufe ERROR im Log; danach endet der Prozess:

```
{"time":"…","level":"ERROR","msg":"JWT_SECRET nutzt einen bekannten Default-Wert. Setze ein eigenes, geheimes JWT_SECRET (≥32 Zeichen) — oder ENFORCE_PROD_SECRETS=false während der Testphase."}
```

**Prüfen statt hoffen:** `./scripts/pruefe_secrets.sh /pfad/zur/.env` liest die Datei,
ändert nichts und meldet genau die Fehlkonfigurationen, die im Betrieb still bleiben —
Default-Secrets (auch die Beispielwerte aus `.env.example`), fehlender Backup-Schlüssel,
`IMAP_HOST=mock`, `APP_ENV` auf `local`/`development`/`test`, offene Produktionsschalter.
Exit-Code 1 bei kritischem Befund, damit es sich in ein Deploy-Skript hängen lässt.

**Checkliste vor dem ersten echten Prod-Deploy:** echte Werte für `JWT_SECRET`, `APP_ENCRYPTION_KEY`, `POSTGRES_PASSWORD`, `BACKUP_ENCRYPTION_KEY`; `IMAP_HOST` ist der Mailserver der Schule, nie `mock`, oder es gibt nur LDAP (`LDAP_URL`); `INITIAL_ADMIN_EMAIL` ist ein Postfach dort, ohne Mailserver steht `INITIAL_ADMIN_LDAP_KENNUNG`; `APP_ENV` bleibt `production`; der Server ist nur über HTTPS erreichbar (Caddy mit Zertifikat, auch bei Zugriff über eine IP-Adresse); keine Zeile `ENFORCE_PROD_SECRETS=false` in der `.env`; nur wenn der Zugang von außen beschränkt sein soll: Caddy kennt die Netze der Schule (`SCHULNETZ`), und die Probe von außen ist gemacht (Abschnitt 3, „Den Zugang von außen beschränken“). Verweigert der Server den Start wegen eines dieser Werte, behebt ein anderes `APP_ENV` das nicht — es schaltet die Prüfung ab.

> **`APP_ENCRYPTION_KEY` auf einem System mit Bestand ändern?** Nicht einfach
> überschreiben — Schülerfotos und das gespeicherte SMTP-Passwort sind damit
> verschlüsselt und wären danach verloren. Der Weg mit Umschlüsselung steht in
> [SECURITY.md](SECURITY.md#app_encryption_key-wechseln) (`cmd/rotate-encryption-key`).

> **`BACKUP_ENCRYPTION_KEY` ändern?** Die vorhandenen Sicherungen öffnet danach weiter nur
> der alte Schlüssel. Er bleibt aufbewahrt, bis die letzte Sicherung von davor gelöscht ist;
> der Ablauf steht in [SECURITY.md](SECURITY.md#backup_encryption_key-wechseln).

> **Fehlt `BACKUP_ENCRYPTION_KEY`,** protokolliert der Server das beim Start
> (`ACHTUNG: … es werden KEINE Datenbank-Backups erstellt`) und das Admin-Dashboard
> meldet den Backup-Status als `critical`.

### 2.3 Docker Compose starten

```bash
cd /pfad/zur/bibliothek
docker compose --env-file .env up -d --build
```

`docker-compose.yml` verlangt `POSTGRES_PASSWORD`, `JWT_SECRET` und `APP_ENCRYPTION_KEY` per `${VAR:?}` — ohne sie bricht `docker compose up` mit der jeweiligen Meldung ab. Für alles Weitere liefert die Datei Defaults. `INITIAL_ADMIN_EMAIL` hat keine: Fehlt sie beim ersten Start, bricht der Server ab, und `update.sh` zeigt die Meldung in den letzten Zeilen des Logs. Wer diese Meldung sieht, ergänzt die `.env` mit denselben Befehlen wie in §2.1 — `openssl rand -hex 32` für den JWT-Schlüssel UND für den AES-Schlüssel (64 Hex-Zeichen = 32 Byte). Ein **bestehendes** System behält seinen `APP_ENCRYPTION_KEY` unbedingt — siehe Warnung oben.

> Nicht `-hex 16`: Das liefert 32 Zeichen, die der Server als Schlüssel annimmt (er
> akzeptiert 32 oder 64 Zeichen), aber nur 128 statt 256 Bit Zufall. Und nicht Base64: Ein
> `POSTGRES_PASSWORD` mit `+` oder `/` zerlegt die DSN (§2.1).

### 2.4 Deployment-Skript

Der übliche Weg auf dem Server ist `./update.sh`. Welchen Stand es einspielt, sagt
`UPDATE_STAND` in der `.env`.

**Testserver** (`main` oder kein Eintrag): erst den Zweig holen, dann das Skript, getrennt,
weil das Skript sich sonst in der gerade laufenden Fassung selbst aktualisiert.

```bash
git pull && ./update.sh
```

Nach einem Umschreiben der Geschichte hält `git pull` an. Ist am Server nichts von Hand geändert
(`git status`), richtet ihn einmal `git fetch origin && git reset --hard origin/main` neu aus.

**Schulserver** (`UPDATE_STAND=release`): nur das Skript. Es holt die Tags und wechselt auf das
neueste Release `vX.Y.Z`. Gibt es keines oder liegt es vor dem Stand am Server, bricht es vor der
Sicherung ab: Migrationen laufen nur vorwärts, zurück geht es nur über eine Sicherung (§6). Nach
einem Umschreiben der Geschichte trägt jeder Stand eine neue Kennung; das Skript findet den Stand
am Server dann an seinem Inhalt wieder, an einem Commit des Releases mit demselben Baum. Eine
neue Fassung des Skripts wirkt dort erst beim nächsten Lauf.

```bash
./update.sh
```

Führt aus: **Backup** → Code (das neueste Release oder `git pull`) → Datenbank-Image holen,
Backend mit frischen Basis-Images bauen (`--pull`), starten → **Gesundheitsprüfung** → alte
Backups aufräumen. Vor dem Start legt es das Log des alten Backends unter
`logs/backend_<Zeit>.log` ab, denn Docker löscht es mit dem Container; nach 14 Tagen löscht es
die Datei. Das jüngste ansehen: `less "$(ls -t logs/backend_*.log | head -1)"`. Bei Fehlschlag bricht es ab und gibt
eine Rollback-Anleitung samt Pfad zum eben erzeugten Backup aus. Den Commit, auf den sie
zurückführt, liest es aus dem laufenden Image (`GIT_COMMIT`), nicht aus dem
Arbeitsverzeichnis — nach dem vorgezogenen `git pull` stünde dort schon der neue Stand.

Gibt es noch keine Datenbank (Ersteinrichtung), entfällt das Backup. Gibt es sie und läuft sie
nicht, bricht das Skript ab, bevor es etwas tut. Einzelheiten: [SCRIPTS.md](SCRIPTS.md).

### 2.5 Selbstanmeldung des Kollegiums einschalten

Ohne `SELBSTANMELDUNG_DOMAIN` muss jedes Kollegiums-Konto von Hand angelegt werden — und
eine Lehrkraft ohne Konto liest trotz richtigem Passwort „Anmeldung fehlgeschlagen“. Im
Sammelversand an die Klassenleitungen braucht eine abweichende Adresse dann die volle Domain,
beim Anmelden genügt der Name vor dem @ nicht, und der LUSD-Import trägt keine Klassenleitung ein. Die
Selbstprüfung (System → Einstellungen → Betriebsbereitschaft) meldet den Zustand als
Warnung „Selbstanmeldung Kollegium“. Fachlich: [FACHKONZEPT.md §12.1](FACHKONZEPT.md).

Die Variable steht in der `.env` neben der `docker-compose.yml` (nicht im Repo);
Compose reicht sie an den Backend-Container durch.

```bash
cd /root/bibliothek

# Zeile anhängen — nur, wenn sie noch nicht da ist
grep -q '^SELBSTANMELDUNG_DOMAIN=' .env || echo 'SELBSTANMELDUNG_DOMAIN=musterschule.example' >> .env
grep '^SELBSTANMELDUNG_DOMAIN=' .env

# Stack neu starten (liest die .env neu ein); am Testserver vorher git pull
./update.sh
```

**Kontrolle** (eines von beiden genügt):

- `docker compose logs backend --since 2m | grep -i selbstanmeldung` → „Selbstanmeldung
  aktiv für @musterschule.example …“
- Betriebsbereitschaft: Bereich „Selbstanmeldung Kollegium“ grün. Steht dort noch die
  Warnung, ist die Variable nicht angekommen.

**Was danach passiert:** Jedes Postfach der Domain (auch Schülerpostfächer, falls sie
dieselbe Domain tragen) kommt beim ersten Login als **inaktiver** Antrag herein und
erscheint unter System → Benutzer & Rechte als „Zugangsanfrage“. Freigeschaltet wird
ausschließlich dort; die Person sieht danach nur „Mein Portal“ und „Hilfe“.

**Rückweg:** Zeile in der `.env` leeren oder löschen, `./update.sh`. Bereits angelegte
Anträge bleiben in der Benutzerverwaltung sichtbar.

---

## 3. Caddy Reverse Proxy

Bibliothek läuft hinter Caddy als TLS-Proxy im Docker-Netzwerk `caddy_global_net`. Die Datenbank
hängt nur am Netz `intern` des Stacks. An `caddy_global_net` gehören nur Caddy und Dienste, denen
der Server vertraut: Jeder Container dort erreicht das Backend direkt, und das Backend glaubt ihm
die Adresse im Header `X-Forwarded-For`.

### Konfiguration

Die Caddy-Konfiguration des Testservers schreibt `./update_caddy.sh`: alle Dienste des Hosts in
`/root/caddy/Caddyfile`. Die neue Fassung prüft `caddy validate` im Container, bevor sie die
laufende ersetzt; ist sie ungültig, bleibt die laufende unverändert. Danach `caddy reload`. Die
Datei ist als einzelne Datei in den Caddy-Container eingehängt: Von Hand wird sie an Ort und Stelle
überschrieben wie im Skript (`cat … >`); eine ersetzte Datei (neu geschrieben und umbenannt) sieht
der Container nicht.
Auf einem anderen Host
gehört der Abschnitt „Bibliothek" daraus in dessen Caddyfile, samt den Fristen unter
`transport http`: Sie müssen zur Anwendung passen, denn ein Import darf 5 Minuten dauern
(`langLaufendeFrist` in `internal/api/anfrage_frist.go`), und der SSE-Strom `/events` läuft dauerhaft. Eine
`tls`-Zeile braucht es nicht, Caddy holt das Zertifikat selbst (ACME).

### Den Zugang von außen beschränken

Das ganze Programm ist aus dem Internet erreichbar, auch die Anmeldung und das Schülerkonto. Soll das
nicht so sein, bekommt Caddy die Netze der Schule. Der Abschnitt „Bibliothek" lässt dann von
außerhalb nur die Seite durch, auf der der Hauptlieferant seine Bestellung bestätigt
(`/bestellung/…`, `/api/public/bestellung/…` und die Dateien, die sie lädt), dazu `/health` für die
Ausfallmeldung (7.0). Alles andere, auch die Anmeldung und das Schülerkonto von zu Hause, beantwortet
Caddy mit „Die Bibliothek ist nur im Schulnetz erreichbar." Eine Firewall kann das nicht: Sie öffnet
den ganzen Port 443, die Seite sieht erst Caddy (ARCHITEKTUR.md A29).

Die Netze stehen in der Umgebungsvariable `SCHULNETZ`, mehrere durch Leerzeichen getrennt, etwa
`SCHULNETZ=10.20.0.0/16 192.168.5.0/24`; nutzt die Schule IPv6, gehört ihr Netz dazu. Fehlt die
Variable oder ist sie leer, ist nichts gesperrt. Caddy liest sie beim Laden der Konfiguration aus der
Umgebung seines Containers; eine geänderte Variable wirkt erst in einem neu angelegten Container.

So wird es eingerichtet:

1. Die Firewall der Schule leitet Port 443 und für das Zertifikat Port 80 an den Server und lässt
   dabei die Absenderadresse stehen.
2. Caddy mit `SCHULNETZ` anlegen und den Abschnitt „Bibliothek" mit dem Namen des Schulservers
   übernehmen (oben).
3. Probe: An einem Rechner der Theke öffnet die Adresse das Programm. Ein Handy ohne WLAN sieht
   unter der Adresse nur den Satz oben und unter `/bestellung/probe` die Seite „Dieser Link ist
   nicht mehr gültig". Sieht die Theke den Satz, fehlt ihr Netz in `SCHULNETZ`. Kommt das Handy
   ins Programm, gibt die Firewall Anfragen unter ihrer eigenen Adresse weiter; dann wirkt die
   Sperre erst, wenn sie die Absenderadresse stehen lässt.

In `SCHULNETZ` gehören nur die Netze der Schulgeräte, keine ganzen Bereiche wie `172.16.0.0/12`:
Dort liegen auch die Netze von Docker, und was Docker selbst an Caddy weiterreicht, käme sonst als
Schulnetz durch.

Nach außen braucht der Server den Mailserver der Schule zum Anmelden (IMAP, Port 993) und den
Server für den Mailversand (Einstellungen → Mail), DNB, Google Books und OpenLibrary, Let's
Encrypt für das Zertifikat, den Speicher der Sicherung außer Haus und für Updates GitHub, Docker
Hub und die Paketquellen (Alpine, npm, Go). Sperrt die Firewall der Schule nach außen, braucht sie
diese Liste.

Titeldaten und Cover holt der Server per HTTPS (Port 443) von `portal.dnb.de`, `services.dnb.de`,
`www.googleapis.com`, `books.google.com`, `books.google.de`, `openlibrary.org` und
`covers.openlibrary.org` (Listen in `internal/pkg/coverquelle/coverquelle.go`). Manche Cover leitet
`covers.openlibrary.org` an `archive.org` und von dort an `*.us.archive.org` weiter. Der Client aus
`internal/pkg/safehttp/client.go` geht ohne Proxy direkt hinaus und nimmt nur Zertifikate
öffentlicher Zertifizierungsstellen an; eine HTTPS-Prüfung der Firewall muss diese Adressen
auslassen. Die Arbeitsplätze brauchen die Freigabe nicht: Die Browser laden Cover nur vom eigenen
Server (`img-src 'self'`).

### Zero-Downtime Reload

```bash
# Wenn Caddy als Docker-Container läuft:
docker exec caddy caddy reload -c /etc/caddy/Caddyfile

# Wenn Caddy als systemd-Dienst läuft:
systemctl reload caddy
```

**Wichtig:** `restart` statt `reload` würde aktive Verbindungen anderer Dienste kappen.

---

## 4. Lokale Entwicklung (docker-compose.local.yml)

```bash
docker compose -f docker-compose.local.yml up -d
```

- Backend: `http://localhost:8084`
- PostgreSQL: `localhost:5434`
- `APP_ENV=local` → Default-Secrets aus `docker-compose.local.yml` sind erlaubt, keine Umleitung auf HTTPS
- Kein TLS nötig: Die Cookies tragen `Secure`, und Browser nehmen sie auf `http://localhost` trotzdem an

Die lokale Compose-Datei enthält bereits gültige Entwicklungs-Secrets (≥32 Zeichen), die bewusst im Repo liegen dürfen — sie gelten **nur** für `APP_ENV=local`.

---

## 5. Datenbank-Migrationen

Migrationen laufen **automatisch beim Serverstart** (`db.Verbindung.FuehreMigrationenAus`). Manuelles Eingreifen ist nur bei Problemen nötig.
Findet der Server im Ordner `migrations` keine einzige Datei, startet er nicht: Sonst liefe nach einem
Update neuer Code auf dem alten Schema.

### Neue Migration hinzufügen

1. Datei `migrations/NNN_beschreibung.sql` anlegen (NNN = nächste Nummer, kein Namenskonflikt)
2. Dateinamen in `schema.sql` unter `schema_migrations` eintragen (geprüft von `TestMigrationslisteImSchemaGleichDenDateien` in `internal/db/migrationen_drift_test.go`)

### Major-Upgrade der Datenbank (z. B. 15 → 18)

Ein Major-Wechsel des Postgres-Images ist **kein** normales `docker compose pull` —
das Datenverzeichnis einer alten Major-Version startet unter der neuen nicht. Der Weg
ist Dump → frisches Volume → Restore. Ab dem 18er-Image liegt das Datenverzeichnis
außerdem unter `/var/lib/postgresql`, davor unter `/var/lib/postgresql/data`;
`docker-compose.yml` mountet bereits den neuen Pfad.

Reihenfolge auf dem Server (Variablen an die eigene `.env` anpassen, keine Platzhalter in
spitzen Klammern einfügen — in einer Zeile mit `>>` landen sie wörtlich in der Datei):

```bash
cd /root/bibliothek
DB_USER=$(grep '^POSTGRES_USER=' .env | cut -d= -f2); DB_USER=${DB_USER:-postgres}
DB_NAME=$(grep '^POSTGRES_DB=' .env | cut -d= -f2);  DB_NAME=${DB_NAME:-bibliothek}

# 1. Stack anhalten (Backend zuerst, damit nichts mehr schreibt), Dump mit dem ALTEN Container.
#    Der Abzug trägt alle Schülerdaten im Klartext. Er liegt deshalb gepackt im Sicherungsordner
#    und ist nur für den eigenen Benutzer lesbar (umask 077, in Klammern nur für diese Zeile).
#    Bleibt er liegen, räumt ihn die Uhr für den Klartext-Rest nach zwei Tagen weg (Abschnitt 6).
docker compose stop backend
mkdir -p backups
( umask 077; docker compose exec -T postgres-db pg_dump -U "$DB_USER" -d "$DB_NAME" | gzip > backups/upgrade_dump.sql.gz )
gzip -t backups/upgrade_dump.sql.gz && ls -lh backups/upgrade_dump.sql.gz

# 2. Alten Stand behalten, bis der neue nachweislich läuft: Volume NICHT löschen,
#    sondern umbenennen ist mit Docker-Volumes nicht möglich — deshalb bleibt das alte
#    Volume einfach stehen (der neue Mountpfad nutzt es nicht mehr) und der Dump ist
#    zusätzlich das Sicherheitsnetz.
docker compose down

# 3. Neues Image + neuer Mountpfad kommen aus dem Repo
git pull

# 4. Nur die Datenbank starten (legt unter dem neuen Pfad ein frisches Cluster an),
#    Dump einspielen, dann den Rest des Stacks hochziehen
docker compose up -d postgres-db
sleep 10
gunzip -c backups/upgrade_dump.sql.gz | docker compose exec -T postgres-db psql -U "$DB_USER" -d "$DB_NAME" \
  -v ON_ERROR_STOP=1 -f /dev/stdin
./update.sh

# 5. Beweis statt Hoffnung: Version und Datenbestand ansehen, dann erst aufräumen
docker compose exec postgres-db psql -U "$DB_USER" -d "$DB_NAME" \
  -c "SELECT version();" -c "SELECT count(*) FROM buecher_exemplare;"
rm backups/upgrade_dump.sql.gz
```

Bricht Schritt 4 ab, bleibt der Abzug für den nächsten Versuch liegen. Er gehört dann spätestens
gelöscht, wenn der alte oder der neue Stand wieder läuft; sonst nimmt ihn nach zwei Tagen die Uhr.

Beim **nächsten** Major-Upgrade müssen vier Stellen gemeinsam wandern, sonst schlägt
die Restore-Probe (`internal/jobs/restore_probe.go`) am ersten Sonntag Alarm:
`docker-compose.yml` + `docker-compose.local.yml` (Server), `Dockerfile`
(`postgresqlNN-client`), `.github/workflows/ci.yml` (Service-Image **und** `PG_MAJOR`
im Client-Installationsschritt).

---

## 6. Backup & Recovery

Ist unter Einstellungen → Sicherung „Jede Nacht selbst sichern“ eingeschaltet (Vorgabe aus, weil
der Server der Schule selbst gesichert wird), sichert das Programm die Datenbank jede Nacht um
**02:30 UTC** (03:30 Uhr im Winter, 04:30 Uhr im Sommer) verschlüsselt in das Volume
`bibliothek_backups`. Steht der Schalter auf aus, entsteht keine Nachtsicherung, die Restore-Probe
ruht, und ältere Stände werden gelöscht, sobald sie älter sind als die Aufbewahrung (14 Nächte
und 12 Wochen). Unabhängig vom Schalter kommen die Vorab-Sicherung von
`./update.sh` und Sicherungen von Hand mit `./scripts/backup.sh`. Wie die drei Wege arbeiten, wie
lange eine Sicherung bleibt, was mit einem Klartext-Rest geschieht und wie man zurückholt, steht in
[resilience_and_recovery.md](resilience_and_recovery.md). Hier stehen die Uhr, die beim Einrichten
dazukommt, und was die Sicherung nicht umfasst.

**Die Uhr für den Klartext-Rest.** Gelöscht wird nur, wenn eines der Skripte läuft. Damit ein
Klartext-Rest auch dann nach zwei Tagen geht, wenn lange keine Sicherung und kein Update kommt,
ruft eine Uhr am Server täglich `scripts/backup.sh --nur-aufraeumen` auf. Es räumt nach
denselben Fristen auf, auch die Logs unter `logs/` nach 14 Tagen, und legt keine Sicherung an. Einmal einrichten, im Programmverzeichnis
als der Benutzer, dem es gehört; ein zweiter Aufruf ersetzt die Zeile, statt sie zu
verdoppeln. Die zweite Zeile zeigt, was eingetragen ist:

```bash
( crontab -l 2>/dev/null | grep -v -- '--nur-aufraeumen'; echo "0 4 * * * '$PWD/scripts/backup.sh' --nur-aufraeumen >> '$PWD/backups/backup.log' 2>&1" ) | crontab -
crontab -l | grep -- '--nur-aufraeumen'
```

### Backup-Umfang: nur die Datenbank (entschieden am 11.07.2026)

Das `uploads/`-Volume (Buchcover als lokale WebP-Dateien) wird **absichtlich nicht**
mitgesichert:

- **Schülerfotos** liegen verschlüsselt in der Datenbank (`schueler_fotos.foto_encrypted`)
  und sind damit vom pg_dump abgedeckt — es gehen keine personenbezogenen Daten verloren.
- **Geladene Cover sind reproduzierbar**: Der Cover-Sync-Job (alle 6 h + bei Serverstart,
  `internal/service/cover.go`) lädt PENDING/FAILED-Titel gedrosselt
  (2 Titel/s) von DNB/Google/OpenLibrary nach. **Achtung:** Einen Titel mit lokalem
  `/uploads/`-Pfad fasst der Job nie an, egal was `cover_status` sagt — nach einem Restore
  ohne Volume deshalb Status UND Pfad einmalig zurücksetzen, dann lädt der nächste Lauf nach:
  ```sql
  UPDATE buecher_titel SET cover_status = 'PENDING', cover_url = NULL
  WHERE cover_url LIKE '/uploads/%';
  ```
  `TestCoverRezeptNachRestore_WirktAufDieAuswahl` führt es wörtlich aus.
  **Von Hand hochgeladene Cover kommen so nicht zurück:** Die Datenbank unterscheidet sie
  nicht von geladenen, der Lauf ersetzt sie durch den Treffer der Katalogdienste — und ein
  Titel ohne ISBN bleibt ohne Cover. Wer Hand-Uploads hat, sichert das Volume (siehe unten).
- **Etiketten/PDFs** werden on-demand generiert und nie persistiert.

Wer das Nachladen nach einem Restore vermeiden will (z. B. Offline-Betrieb), kann das
Volume zusätzlich mit `docker run --rm -v bibliothek_uploads:/data alpine tar czf - /data`
wegsichern — Pflicht ist es nicht.

---

## 7. Health Check & Monitoring

### 7.0 Externes Uptime-Signal (5-Minuten-Handgriff, offen: OFFEN.md 7.5)

Alle Wächter unten laufen AUF dem Server: Fällt er ganz aus (Strom, Netz, Hetzner),
meldet es niemand — die Nutzer merken es zuerst. Abhilfe ist kein Code, sondern ein
externer Monitor (z. B. UptimeRobot, kostenloser Plan), der alle 5 Minuten
`https://<schule>/health` abruft und bei Ausfall eine Mail schickt.
Der Endpunkt ist öffentlich und gibt keine Interna preis (`{"status":"healthy"}`).

Es gibt **zwei** Health Checks, und sie prüfen Verschiedenes.

**Anwendung** — im `Dockerfile` (nicht in der Compose-Datei):

```dockerfile
HEALTHCHECK --interval=10s --timeout=3s --start-period=30s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://127.0.0.1:$PORT/health || exit 1
```

`--start-period=30s` ist nötig, weil beim ersten Start die Migrationen laufen; ohne sie
gälte der Container in dieser Zeit als krank. Die Sonde spricht bewusst `127.0.0.1`
im Container an — über den öffentlichen Namen hätte sie die HTTPS-Umleitung getroffen
und wäre an der 301 gescheitert.

**Datenbank** — in `docker-compose.yml` beim Dienst `postgres-db`:

```yaml
healthcheck:
  test:
    [
      "CMD-SHELL",
      "pg_isready -U ${POSTGRES_USER:-postgres} -d ${POSTGRES_DB:-bibliothek}",
    ]
```

Er ist die Bedingung für `depends_on: service_healthy` — das Backend startet erst, wenn
die Datenbank Anfragen annimmt.

`./update.sh` fragt beim Deploy **beide Quellen** ab (Docker-Status _und_ `/health` im
Container), weil keine für sich genügt: Der Docker-Status braucht Anlauf, und ein
Container ohne Healthcheck liefert dort gar nichts.

### Gesund heißt nicht aktuell (Schritt 4b)

Beide Prüfungen oben beantworten die Frage „läuft etwas?" — nicht die Frage „läuft der
**neue** Stand?". Ist `git pull` durch, `./update.sh` aber nicht, zeigt das
Arbeitsverzeichnis den neuen Commit, während das laufende Image den alten Stand ausliefert;
die Gesundheitsprüfungen melden dabei zu Recht „gesund".

Deshalb legt `update.sh` den Commit als Build-Argument ins Image (`Dockerfile`:
`ARG`/`ENV GIT_COMMIT`) und gleicht ihn in **Schritt 4b** gegen das Arbeitsverzeichnis
ab:

```bash
docker exec bibliothek-backend printenv GIT_COMMIT   # muss git rev-parse HEAD entsprechen
```

Weicht er ab, bricht der Deploy mit Exit-Code 1 ab und nennt beide Stände; der Ausweg
steht in der Meldung (`docker compose build --no-cache && docker compose up -d`). Trägt
das Image gar keinen Commit, gibt es nur eine Warnung — das ist beim ersten Deploy nach
dieser Neuerung der Normalfall, ab dem zweiten ist der Abgleich scharf. Lokal macht
`./scripts/stack-neu.sh` dasselbe (siehe [SCRIPTS.md](SCRIPTS.md) §3).

### Fehler im Log finden

Jede Zeile im Log trägt eine Stufe. `ERROR` heißt: Etwas ist schiefgegangen und gehört
angesehen. `WARN` heißt: Das Programm hat sich selbst geholfen. `INFO` ist der normale Ablauf
(Regel: [STIL.md](STIL.md), Abschnitt 11). Die Ursache steht im Feld `fehler`.

Die Zeilen mit `ERROR` zählt der Server selbst: System → Einstellungen → Fehler im Log nennt die
der letzten 24 Stunden je Meldung mit Anzahl, letzter Uhrzeit und Ursache, eine fehlgeschlagene
Anfrage mit ihrer Route, und die tägliche Alarm-Mail geht an die Alarm-Empfänger (Einstellungen →
Erreichbarkeit & Alarme, leer: alle aktiven Admins). Die Mail nennt je Meldung erste und letzte
Zeit und die ganze letzte Zeile mit allen Feldern, bei einem Panic samt Stack; Mailadressen darin
nur mit ihrer Domain, die volle Adresse steht im Log. Die Zeilen mit
`WARN` zählt der Server ebenso, getrennt; die Seite zeigt sie nicht, die Mail nennt sie mit dem
Schalter „Auch Warnungen mailen“ in derselben Kategorie. Der Zählerstand liegt alle zehn Sekunden in
der Datenbank und übersteht ein Update. Jede Zeile einzeln zeigen die Befehle, im
Programmverzeichnis am Server:

```bash
# Fehler der letzten 24 Stunden im laufenden Backend
docker logs bibliothek-backend --since 24h 2>&1 | grep '"level":"ERROR"'
# Fehler in den Logs, die ein Update aufgehoben hat (logs/, 14 Tage)
grep -h '"level":"ERROR"' logs/backend_*.log
```

Warnungen zeigt derselbe Befehl mit `"level":"WARN"`.

Endete der vorige Lauf nicht geordnet, meldet der nächste Start, wie er endete
(`internal/pkg/laufvermerk`, der Vermerk liegt im Container unter `/app/laufvermerk`). Ein Update und ein
Neustart von Docker oder des Rechners halten den Server geordnet an und melden nichts.

- „Voriger Lauf des Servers ist abgestürzt“: ein Programmfehler. Die Ursache nennt die Stelle im
  Code und die erste Zeile der Meldung von Go.
- „Voriger Lauf des Servers wurde hart beendet“: Speichermangel oder Abbruch von außen
  (`docker kill`); der Rechner lief weiter.
- „Voriger Lauf des Servers endete mit einem Ausfall des Rechners“: Stromausfall, Absturz oder
  harter Neustart des Rechners.

Was vorher geschah, zeigen:

```bash
# Neustarts durch Docker, Abbruch wegen Speichermangels, Start des laufenden Backends
docker inspect -f '{{.RestartCount}} Neustarts, OOMKilled={{.State.OOMKilled}}, läuft seit {{.State.StartedAt}}' bibliothek-backend
# Absturzmeldung von Go vor dem Neustart, mit dem Stack
docker logs bibliothek-backend --since 24h 2>&1 | grep -A 20 -E '^(panic|fatal error):'
# Hoch- und Herunterfahren des Rechners; nach einem Ausfall steht „crash“ statt „shutdown“
last -x reboot shutdown | head -6
```

### Neustart nach Host-Neustart

Beide Dienste in `docker-compose.yml` tragen `restart: unless-stopped`. Ohne das bleibt
die Anwendung nach einem Neustart des Hosts einfach aus — `unattended-upgrades` hat
genau das auf diesem Server schon einmal ausgelöst, und gemerkt hat es niemand, weil
kein Fehler auftrat: Es lief nur nichts mehr.

---

## 8. Release & Image (ghcr.io)

Zwei Dinge laufen automatisch, ein drittes bewusst nicht:

| Ereignis              | Was passiert                                                                                          | Workflow                             |
| --------------------- | ----------------------------------------------------------------------------------------------------- | ------------------------------------ |
| Push auf `main`       | Image `ghcr.io/uuuxy/bibliothek:main-<kurz-sha>`, ein Zwischenstand                                   | `docker-publish.yml`                 |
| Git-Tag `v1.2.3`      | Image `1.2.3`, danach `1.2` und `latest` darauf, **und** GitHub-Release mit generierten Notes         | `docker-publish.yml` + `release.yml` |
| Deploy auf dem Server | **nicht** automatisch — `./update.sh` (Release oder git pull, lokaler Build), siehe §2                          | —                                    |

**Welche Zahl steigt** (entschieden am 17.09.2026):

Die mittlere Zahl ist ein Zähler, kein Nachkommawert: Auf v2.13.0 folgt v2.14.0.

Die erste Zahl steigt, wenn sich **die Form ändert, nicht nur der Umfang**: das Datenmodell, das
Vokabular der Fachlichkeit oder eine Schnittstelle, die danach fehlt. Beispiel v3.0.0: Aus der
Schülerdatei wurde die Leserdatei (`schueler` ist eine Sicht auf `leser`), zwei Routen entfielen;
wer sucht, wann aus Schülern Leser wurden, findet es an der Nummer. Nicht maßgeblich sind die Zahl
der Commits oder Migrationen und ob beim Aufspielen Handarbeit nötig ist; die gehört in die
Release-Notiz, immer, auch bei einer Minor-Version.

**Release machen** (auf grünem `main`, vom Repo-Root):

```bash
TAG=v1.2.3
git tag -a "$TAG" -m "$TAG — drei Stichworte" -m "$(cat notiz.md)" && git push origin "$TAG"
```

Nur das Muster `v<major>.<minor>.<patch>` (mit führendem „v") löst beides aus — derselbe
Filter in beiden Workflows, damit Release und Image nie auseinanderlaufen. Das
Release „1.0" (ohne „v", von Hand angelegt) zeigt fest auf `889e6aea` und hat kein
versioniertes Image; es bleibt stehen.

**`latest` ist die neueste veröffentlichte Version,** nie der Stand von `main`: Wer das Paket ohne
Nummer holt, bekommt `latest`, und das soll sein, was jeder nehmen kann, der keine Version nennt. Wer
einen festen Stand will, nennt die Nummer. So hält es Docker bei den eigenen Paketen
([Tags and aliases](https://github.com/docker-library/official-images#tags-and-aliases)), so halten es
Vaultwarden (`latest`) und Immich (dort heißt der Name `release`). Gesetzt wird er an einer Stelle,
`scripts/latest-setzen.sh`, als letzter Schritt des Tag-Laufs:

1. Die Prüfläufe des Commits sind grün (Tag-Gate, unten).
2. Das Image der Version ist gebaut und hochgeladen.
3. Genau dieses Image ist einmal mit leerer Datenbank gestartet und gesund geworden.
4. Der Name wird umgehängt, nichts neu gebaut: `latest` und `1.2.3` haben denselben Digest.

Es geht nur vorwärts, wie bei `update.sh`: Ein wiederholter Lauf einer alten Version oder eine
Korrektur auf altem Stand lässt `latest` stehen, denn Migrationen laufen nie zurück. Scheitert ein
Schritt, bleibt `latest` auf der Version davor, bis der Lauf auf GitHub wiederholt ist. Ist eine
Version schlecht, folgt eine neue mit der Korrektur, und `latest` zieht nach. Nachsehen, ob beide
dasselbe Paket sind:

```bash
for name in latest 1.2.3; do docker buildx imagetools inspect "ghcr.io/uuuxy/bibliothek:$name" --format '{{.Manifest.Digest}}'; done
```

Beide Tag-Workflows prüfen vorher das strikte Muster
`v<major>.<minor>.<patch>` und dass der Commit auf `main` liegt — ein Tag auf einem
Feature-Branch erzeugt weder Release noch Image. Beide fragen außerdem die Prüfläufe des
Commits ab, über dasselbe Skript (`scripts/tag-gate.sh`): Ein Tag auf rotem Stand erzeugt
weder Release noch versioniertes Image.

**Was das Tag-Gate prüft:** Auf dem getaggten Commit müssen acht
Prüfläufe grün sein — vier aus `ci.yml` (`actionlint`, `build-and-test`,
`frontend-test`, `e2e`) und die vier aus `security-scan.yml`, unter dem Namen, den GitHub
ihnen gibt: `Go – govulncheck`, `Go – gosec static analysis`, `npm – audit (frontend)` und
`Docker – Trivy image scan`. Es zählt JEDER Lauf eines Namens: Ein Commit trägt denselben
Namen zweimal, wenn der Wochenlauf ihn noch einmal prüft. Fehlt ein Name ganz, ist das ein Fehler, kein Freifahrtschein. Die Liste steht
einmal, im Skript. Dass sie vollständig bleibt, hält eine Ratsche fest
(`docs/umgebung_paritaet_test.go`, `TestTagGateVerlangtAllePrueflaeufe`): Ein neuer Job in
einem der beiden Workflows, der nicht in der Liste steht, macht sie rot — und ein Name in
der Liste, den kein Workflow führt, ebenfalls. Die Browser-Tests laufen in drei Teilen (`e2e-teile`);
`e2e` ist grün, wenn alle drei es sind, und steht für sie in der Liste und im Regelwerk `main` auf GitHub. `TestTagWorkflowsRufenDasTagGate` hält fest,
dass beide Workflows das Skript aufrufen und keine eigene Liste führen.

Die Security-Jobs gehören dazu: Sind alle CI-Jobs grün und der Trivy-Scan rot, erzeugte ein
Tag sonst Release und Image. Weil das Gate am Commit hängt, fährt der pre-push-Hook seine Tests
für einen Tag nicht noch einmal, dessen Commit schon hochgeladen ist. Dass eine fremde Lücke ohne Fix ein Release sperrt, ist nicht zu
befürchten — Trivy läuft mit `ignore-unfixed`, govulncheck mit der Ausnahmeliste samt
Wiedervorlage. Nachstellen lässt sich das Gate an jedem Commit:

```bash
GITHUB_REPOSITORY=uuuxy/bibliothek GITHUB_SHA="$(git rev-parse origin/main)" ./scripts/tag-gate.sh
```

Die Notiz sagt den Leuten, die mit dem Programm arbeiten, was neu ist. Der Workflow setzt sie
unter „Worum es in diesem Stand geht" an den Anfang der Release-Seite, vor die Docker-Zeile und
die Commit-Liste; die erste Zeile der Marke steht nur in `git tag -n`. Zwischenüberschriften in
der Notiz fett schreiben: Eine Zeile, die mit `#` beginnt, lässt git beim Anlegen der Marke weg.

**`update.sh` baut auf dem Server selbst** (am Schulserver das Release-Tag, am Testserver
`git pull`). Das fertige Paket führt zum selben Stand: `latest` und das höchste Release-Tag sind
dieselbe Version. Rollback = Backup zurückspielen
(Abschnitt 6); Migrationen laufen nur vorwärts.

---

## 9. Übernahme aus der bisherigen Bibliothekssoftware (einmal, beim Umstieg)

Alles, was die bisherige Bibliothekssoftware führt, kommt als eine Datei ins Programm: Bücher, Leser, Fotos, laufende und frühere
Ausleihen, ausgesonderte Bücher, Bestellungen und jede übrige Tabelle. Die Übernahme läuft einmal, in eine frisch angelegte Datenbank, und vor dem LUSD-Import: Nach einem
LUSD-Import legte sie jeden Schüler ein zweites Mal an ([SCRIPTS.md](SCRIPTS.md), Abschnitte 0
und 1).

Am Arbeitsrechner entsteht aus der Excel-Mappe, dem Etikettendruck und den Fotos die Paketdatei mit
ihrem Passwort (SCRIPTS.md, Abschnitt 1a). Einspielen, als Admin unter Einstellungen →
Datenverwaltung → Übernahme aus der bisherigen Bibliothekssoftware:

1. Paketdatei auswählen, Passwort eingeben, „Probelauf starten“. Der Probelauf durchläuft die ganze
   Übernahme und nimmt am Ende alles zurück; er zeigt, was ankäme. Er dauert wie die Übernahme
   einige Minuten und läuft weiter, wenn die Seite geschlossen wird.
2. Die Zahlen mit der bisherigen Bibliothekssoftware vergleichen, „Protokoll ansehen“: Es nennt jeden Datensatz, der fehlte
   oder angepasst würde, und kann Namen nennen. Es liegt nur im Speicher des Programms und ist nach
   einem Neustart weg.
3. „Jetzt übernehmen“. Die Übernahme ist eine Transaktion: Entweder kommt alles an oder nichts.
   Danach kommt der LUSD-Import mit einer Datei über alle Klassen: Wer aus der bisherigen Bibliothekssoftware kam und darin
   fehlt, wird Ehemaliger ([LUSD.md](LUSD.md) §2).

Den Bereich zeigt das Programm nur, solange es leer ist. Konten stören nicht: Wer eins hat, bekommt
Ausweis und Ausleihen an dessen Leserzeile, Rolle und Anmeldung bleiben. Das Recht dafür ist
„Daten aus der bisherigen Bibliothekssoftware übernehmen“ (`import_altsoftware`), ab Werk nur beim Admin. Die Datei darf 100 MB groß sein; am Server bleibt nichts
davon liegen. Die Buchcover lädt das Programm danach selbst nach (Abschnitt 6).

**Stehen schon Bücher, Schüler oder Ausleihen im Programm**, etwa aus der Erprobung oder einer früheren
Übernahme, nimmt `scripts/bestand_leeren.sql` sie heraus. Konten samt Ausweis, Rechte, Einstellungen,
Lieferanten, Bestellungen (außer denen aus der bisherigen Bibliothekssoftware), Geräte, Klassen und LMF-Pläne bleiben. Im
Programmverzeichnis des Servers:

```bash
# 1. Vorschau: zeigt je Tabelle, was fällt und was bleibt, und schreibt nichts.
docker exec -i bibliothek-db sh -c 'psql -U $POSTGRES_USER -d $POSTGRES_DB -v ON_ERROR_STOP=1' < scripts/bestand_leeren.sql
# 2. Sicherung, der einzige Rückweg.
./scripts/backup.sh
# 3. Ausführen. Die letzte Zeile heißt COMMIT.
docker exec -i bibliothek-db sh -c 'psql -U $POSTGRES_USER -d $POSTGRES_DB -v ON_ERROR_STOP=1 -v ausfuehren=ja' < scripts/bestand_leeren.sql
```

**Ganz von vorn:** Die Datenbank wird neu angelegt. Das löscht alles, was im Programm steht, auch
Konten und Einstellungen; Uploads und Sicherungen bleiben.

```bash
docker compose down
docker volume ls --filter name=postgres_data    # Name der Datenbank, etwa bibliothek_postgres_data
docker volume rm bibliothek_postgres_data
docker compose up -d                             # das Programm legt die Datenbank neu an
```
