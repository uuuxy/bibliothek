// Gemeinsame Helfer für die E2E-Smoke-Flows.

import { execSync } from 'node:child_process';
import { readFileSync } from 'node:fs';

// Legt docker-compose.local.yml beim ersten Start an (INITIAL_ADMIN_EMAIL).
/**
 * Das Datum eines Datumsfelds (TT.MM.JJJJ) als JJJJ-MM-TT, zum Vergleich mit dem Server.
 * @param {string} text
 */
export function isoAusFeld(text) {
	const m = /^(\d{2})\.(\d{2})\.(\d{4})$/.exec(text);
	return m ? `${m[3]}-${m[2]}-${m[1]}` : text;
}

export const ADMIN_EMAIL = 'admin@schule.example';
// Mock-IMAP (IMAP_HOST=mock im lokalen Stack) akzeptiert jedes Passwort.
export const ADMIN_PASSWORD = 'e2e-egal';

/**
 * Loggt über die echte Login-UI ein und wartet, bis die App steht.
 * (Die SPA macht beim Boot keinen Session-Restore — ein reines API-Login
 * ließe den Login-Screen stehen. Der Cookie-Jar wird mit page.request geteilt,
 * API-Seeding nach diesem Login ist also authentifiziert.)
 * @param {import('@playwright/test').Page} page
 * @param {string} [asEmail] anderer Benutzer (Mock-IMAP akzeptiert jedes Passwort)
 */
export async function uiLogin(page, asEmail = ADMIN_EMAIL) {
	await page.goto('/');

	const email = page.locator('#login-email');
	const password = page.locator('#login-password');

	// Erst fokussieren, dann füllen, dann verifizieren — die Svelte-Bindings
	// rendern kurz nach dem Mount; ungeduldiges fill landet sonst im falschen Feld.
	await email.click();
	await email.fill(asEmail);
	await password.click();
	await password.fill(ADMIN_PASSWORD);

	const { expect } = await import('@playwright/test');
	await expect(email).toHaveValue(asEmail);
	await expect(password).toHaveValue(ADMIN_PASSWORD);

	await page.getByRole('button', { name: 'Anmelden' }).click();
	await page.getByRole('button', { name: 'Abmelden', exact: true }).waitFor();
}

/**
 * Wartet nach Anmeldung und Entsperren auf die Fristen der Sperre: Mit ihnen beginnt die Uhr von vorn. Springt
 * sie, solange nur der Kopf der Antwort da ist und nicht ihr Inhalt, wird die Sperre nicht fällig.
 * @param {import('@playwright/test').Page} page
 */
export async function fristenGelesen(page) {
	const antwort = await page.waitForResponse(
		(r) => new URL(r.url()).pathname === '/api/einstellungen/sitzung'
	);
	await antwort.finished();
}

/**
 * Die Kennung der Anmeldung dieses Browsers, aus dem Token im Cookie. Damit sperrt, altert oder
 * beendet ein Test nur die eigene Anmeldung: Andere Tests laufen mit demselben Konto daneben.
 * @param {import('@playwright/test').Page} page
 */
export async function sitzungsKennung(page) {
	const cookie = (await page.context().cookies()).find((c) => c.name === 'session_token');
	if (!cookie) throw new Error('kein Cookie der Anmeldung');
	const nutzlast = JSON.parse(Buffer.from(cookie.value.split('.')[1], 'base64url').toString());
	if (!/^[0-9a-f-]{36}$/.test(nutzlast.sid ?? '')) {
		throw new Error(`das Token trägt keine Kennung der Anmeldung: ${nutzlast.sid}`);
	}
	return nutzlast.sid;
}

/**
 * Holt das CSRF-Token (Double-Submit-Cookie-Pattern) für schreibende API-Calls.
 * @param {import('@playwright/test').Page} page
 */
export async function csrfToken(page) {
	const res = await page.request.get('/api/csrf-token');
	const body = await res.json();
	return body.csrf_token;
}

/**
 * Schreibender API-Call mit CSRF-Header — für Test-Seeding (Schüler, Lieferanten …).
 * @param {import('@playwright/test').Page} page
 * @param {string} url
 * @param {object} data
 */
export async function apiPost(page, url, data) {
	const token = await csrfToken(page);
	return page.request.post(url, {
		data,
		headers: { 'X-CSRF-Token': token }
	});
}

/**
 * Schreibender API-Call (PATCH) mit CSRF-Header.
 * @param {import('@playwright/test').Page} page
 * @param {string} url
 * @param {object} data
 */
export async function apiPatch(page, url, data) {
	const token = await csrfToken(page);
	return page.request.patch(url, {
		data,
		headers: { 'X-CSRF-Token': token }
	});
}

/**
 * Schreibender API-Call (PUT) mit CSRF-Header.
 * @param {import('@playwright/test').Page} page
 * @param {string} url
 * @param {object} data
 */
export async function apiPut(page, url, data) {
	const token = await csrfToken(page);
	return page.request.put(url, {
		data,
		headers: { 'X-CSRF-Token': token }
	});
}

/**
 * Schaltet die eigene Nachtsicherung (Einstellungen → Sicherung) und liefert den Stand davor,
 * damit der Test ihn zurückstellen kann. Vorgabe ist aus.
 * @param {import('@playwright/test').Page} page
 * @param {boolean} an
 * @returns {Promise<boolean>} der Stand vor dem Schalten
 */
export async function schalteSicherung(page, an) {
	const vorher = await page.request.get('/api/einstellungen');
	if (!vorher.ok()) throw new Error(`Einstellungen nicht lesbar: ${vorher.status()}`);
	const stand = (await vorher.json()).sicherung_an === true;
	const res = await apiPut(page, '/api/einstellungen', { sicherung_an: an });
	if (!res.ok()) throw new Error(`Sicherung nicht geschaltet: ${res.status()}`);
	return stand;
}

/**
 * Seedet Testdaten direkt in die lokale Stack-DB (docker-compose.local.yml).
 * Nur für Entitäten ohne einfachen API-Weg (z. B. Buch-Exemplare).
 * @param {string} sql
 */
export function seedSQL(sql) {
	const container = process.env.E2E_DB_CONTAINER || 'bibliothek-db-local';
	execSync(`docker exec -i ${container} psql -U postgres -d bibliothek -v ON_ERROR_STOP=1`, {
		input: sql
	});
}

/**
 * Legt einen Anmelde-Benutzer an — idempotent, für Specs, die eine bestimmte Rolle brauchen.
 *
 * Warum als gemeinsamer Helfer (12.08.2026): `betriebsbereitschaft.spec.js` meldete sich
 * als `e2e-helfer@test.local` an, ohne ihn anzulegen — erzeugt wurde er von
 * `helfer-kiosk.spec.js`. Alphabetisch läuft „betriebsbereitschaft" aber ZUERST. Auf einer
 * gebrauchten Entwicklungsdatenbank fiel das nie auf, weil der Benutzer von früheren
 * Läufen herumlag; in CI ist die Datenbank frisch, dort scheiterte die Anmeldung, und der
 * Test lief 30 s in den Timeout. Die e2e-Stufe war deshalb dauerhaft rot.
 *
 * Eine Spec, die einen Zustand braucht, stellt ihn selbst her.
 *
 * @param {string} email  Anmeldeadresse (Mock-IMAP nimmt jedes Passwort)
 * @param {string} rolle  benutzer_rolle: admin | leitung | kollegium | mitarbeiter | helfer
 */
export function seedBenutzer(email, rolle) {
	seedSQL(`
		INSERT INTO benutzer (vorname, nachname, email, rolle, aktiv)
		VALUES ('E2E', '${rolle}', '${email}', '${rolle}', true)
		ON CONFLICT DO NOTHING;
	`);
}

/**
 * Liest einen Wert aus der Test-DB (für Zustands-Asserts nach UI-Aktionen).
 * @param {string} sql  SELECT-Statement
 * @returns {string} getrimmte Ausgabe (tuples-only)
 */
export function querySQL(sql) {
	const container = process.env.E2E_DB_CONTAINER || 'bibliothek-db-local';
	return execSync(
		`docker exec -i ${container} psql -U postgres -d bibliothek -tA -v ON_ERROR_STOP=1`,
		{
			input: sql
		}
	)
		.toString()
		.trim();
}

/**
 * Ein Merkzettel für die Fälle einer Spec: Was ein Fall an Lesern (Kennung) und Titeln (genauer
 * Titel) anlegt, trägt er ein; nach dem Fall wird es entfernt, samt Forderungen und Ausleihen.
 * Liegen gebliebene Forderungen füllen in der lokalen Datenbank die auf 500 gekappte Liste der
 * Forderungen ohne Bescheid.
 * @param {typeof import('@playwright/test').test} test
 * @returns {{ leser: string[], titel: string[] }}
 */
export function raeumtNachJedemFallAuf(test) {
	/** @type {{ leser: string[], titel: string[] }} */
	const angelegt = { leser: [], titel: [] };
	test.afterEach(() => {
		entferne(angelegt);
		angelegt.leser.length = 0;
		angelegt.titel.length = 0;
	});
	return angelegt;
}

/**
 * Legt Titel mit je einem Exemplar an: Katalog und Titelliste zeigen nur, was im Bestand ist.
 * Aufgeräumt wird über raeumtNachJedemFallAuf; das Exemplar geht mit seinem Titel.
 * @param {{ titel: string[] }} angelegt
 * @param {string[]} titel
 */
export function seedTitelMitExemplar(angelegt, ...titel) {
	for (const name of titel) {
		angelegt.titel.push(name);
		seedSQL(`
			WITH t AS (INSERT INTO buecher_titel (titel) VALUES ('${name}') RETURNING id)
			INSERT INTO buecher_exemplare (titel_id, barcode_id) SELECT id, 'B-E2E-' || md5('${name}') FROM t;
		`);
	}
}

/**
 * Von innen nach außen, weil Forderung und Ausleihe mit RESTRICT an Leser und Exemplar hängen
 * (schema.sql); die Exemplare gehen mit ihrem Titel.
 * @param {{ leser: string[], titel: string[] }} angelegt
 */
function entferne({ leser, titel }) {
	/** @param {string[]} werte */
	const liste = (werte) => werte.map((w) => `'${w.replaceAll("'", "''")}'`).join(', ') || 'NULL';
	seedSQL(`
		BEGIN;
		CREATE TEMP TABLE weg_exemplar ON COMMIT DROP AS
			SELECT e.id FROM buecher_exemplare e JOIN buecher_titel t ON t.id = e.titel_id
			WHERE t.titel IN (${liste(titel)});
		DELETE FROM schadensfaelle
			WHERE schueler_id IN (${liste(leser)}) OR exemplar_id IN (SELECT id FROM weg_exemplar);
		DELETE FROM ausleihen
			WHERE schueler_id IN (${liste(leser)}) OR exemplar_id IN (SELECT id FROM weg_exemplar);
		DELETE FROM leser WHERE id IN (${liste(leser)});
		DELETE FROM buecher_titel WHERE titel IN (${liste(titel)});
		COMMIT;
	`);
}

/**
 * Die Zeilen des Bestellbedarfs mit diesem Text. Die Liste zeigt 60 Titel auf einmal; der Helfer
 * blättert über „Weitere … anzeigen", bis die Zeile dasteht oder die Liste zu Ende ist. Danach
 * belegt `toHaveCount(0)` auch, dass es die Zeile nicht gibt. Gewartet wird auf die Antwort:
 * „Als PDF" steht in jedem Zustand außer Laden und Ladefehler.
 * @param {import('@playwright/test').Page} page
 * @param {string} text
 */
export async function bedarfZeile(page, text) {
	const { expect } = await import('@playwright/test');
	const bereich = page.getByRole('region', { name: 'Bestellbedarf' });
	await expect(bereich.getByRole('link', { name: 'Bestellliste als PDF' })).toBeVisible({
		timeout: 15_000
	});
	const zeilen = bereich.getByRole('listitem').filter({ hasText: text });
	const weiter = bereich.getByRole('button', { name: /^Weitere \d+ anzeigen$/ });
	while ((await zeilen.count()) === 0 && (await weiter.isVisible())) await weiter.click();
	return zeilen;
}

/**
 * Stellt her, dass die Bestellbedarfs-Liste gefüllt ist — Voraussetzung für jeden
 * Test, der im Bestell-Bildschirm bei einem Titel auf „… hinzufügen" klickt.
 *
 * Die Liste hängt an zwei Bedingungen außerhalb des Tests: Steht der Schalter
 * `bestellbedarf_warnung_aktiv` aus, liefert /api/bestellungen keine Zeilen, ganz gleich wie
 * der Bestand aussieht; und ob ein Buch fehlt, hängt an Kindern und Ausleihen.
 *
 * Deshalb wird hier beides gesetzt: der Schalter an UND eigene Titel mit Fehlbestand
 * angelegt (seedFehlbestand). Der Bestand der Datenbank ist damit egal.
 *
 * @param {number} [anzahl] wie viele Titel sicher in der Liste stehen sollen
 * @returns {() => void} Aufräumen: Titel und Kinder weg, Schalter zurück auf den alten Wert
 */
export function seedBestellbedarf(anzahl = 8) {
	const marke = `E2E-Bedarf-${uniqueSuffix()}`;
	const schalterVorher = querySQL(
		`SELECT wert FROM system_einstellungen WHERE schluessel = 'bestellbedarf_warnung_aktiv'`
	);

	seedSQL(`
		INSERT INTO system_einstellungen (schluessel, wert)
		VALUES ('bestellbedarf_warnung_aktiv', 'true')
		ON CONFLICT (schluessel) DO UPDATE SET wert = 'true';
	`);
	// Lernmittel ist die Spalte ist_lernmittel; je Titel ein Exemplar. Das SELECT am Ende liefert
	// nur die Kennungen: Nach einem INSERT … RETURNING schriebe psql noch „INSERT 0 n" dazu.
	const exemplare = querySQL(`
		WITH t AS (
			INSERT INTO buecher_titel (titel, autor, ist_lernmittel)
			SELECT 'LMF-${marke} ' || g, 'E2E', true FROM generate_series(1, ${anzahl}) g RETURNING id
		), e AS (
			INSERT INTO buecher_exemplare (titel_id, barcode_id)
			SELECT id, 'B-${marke}-' || row_number() OVER () FROM t RETURNING id
		)
		SELECT id FROM e`)
		.split('\n')
		.filter(Boolean);
	const wegFehlbestand = seedFehlbestand(marke, exemplare, 1);

	return () => {
		wegFehlbestand();
		seedSQL(`
			DELETE FROM buecher_titel WHERE titel LIKE 'LMF-${marke} %';
			${
				schalterVorher
					? `UPDATE system_einstellungen SET wert = '${schalterVorher}'
					   WHERE schluessel = 'bestellbedarf_warnung_aktiv';`
					: `DELETE FROM system_einstellungen WHERE schluessel = 'bestellbedarf_warnung_aktiv';`
			}
		`);
	};
}

/**
 * Lässt Schulbücher im Bestellbedarf fehlen. Der Bedarf rechnet nach der Zahl der Kinder
 * (internal/repository/bestellbedarf.go): Ein Kind der 3 hat die Exemplare für dieses Schuljahr
 * ausgeliehen, und aus der 2 rücken so viele Kinder nach, dass das nächste Schuljahr von jedem
 * dieser Bücher genau bestand + 1 Stück braucht. Die anderen Kinder der 2 und der 3 in der
 * Datenbank zählen mit; deshalb hängen die Zahlen der angelegten Kinder an ihnen.
 *
 * @param {string} marke Kennzeichen der angelegten Ausweise
 * @param {string[]} exemplare Kennungen der Exemplare, die das Kind ausleiht
 * @param {number} bestand der größte Bestand eines dieser Bücher
 * @returns {() => void} Aufräumen: Ausleihen und Kinder weg; vor den Titeln aufrufen
 */
export function seedFehlbestand(marke, exemplare, bestand) {
	const [zweite, dritte] = querySQL(String.raw`
		SELECT count(*) FILTER (WHERE j = '2'), count(*) FILTER (WHERE j = '3')
		FROM (SELECT substring(klasse from '^0*([1-9]|1[0-3])(?:\D|$)') AS j FROM schueler
		      WHERE deleted_at IS NULL AND NOT ist_abgaenger) s`)
		.split('|')
		.map(Number);
	// Je Buch braucht das nächste Schuljahr die Kinder der 2 geteilt durch die der 3, gerundet:
	// genau bestand + 1, wenn die 2 (bestand + 1)-mal so viele Kinder hat. Hat sie schon mehr,
	// kommen Kinder ohne Ausleihe in die 3.
	const ohneAusleihe = Math.max(0, Math.ceil(zweite / (bestand + 1)) - (dritte + 1));
	const nachruecken = (bestand + 1) * (dritte + 1 + ohneAusleihe) - zweite;
	const halter = querySQL(`
		INSERT INTO schueler (vorname, nachname, klasse, barcode_id, abgaenger_jahr)
		VALUES ('Halter', 'E2E', '03E2E', 'S-${marke}-h', 2036) RETURNING id`).split('\n')[0];
	const kinder = querySQL(`
		WITH dritte AS (
			INSERT INTO schueler (vorname, nachname, klasse, barcode_id, abgaenger_jahr)
			SELECT 'Ohne', 'E2E', '03E2E', 'S-${marke}-o' || g, 2036 FROM generate_series(1, ${ohneAusleihe}) g
			RETURNING id
		), zweite AS (
			INSERT INTO schueler (vorname, nachname, klasse, barcode_id, abgaenger_jahr)
			SELECT 'Kind', 'E2E', '02E2E', 'S-${marke}-' || g, 2037 FROM generate_series(1, ${nachruecken}) g
			RETURNING id
		)
		SELECT id FROM dritte UNION ALL SELECT id FROM zweite`)
		.split('\n')
		.filter(Boolean);
	// Die Frist des laufenden Schuljahres: der 31. Juli vor dem nächsten 1. August.
	seedSQL(`
		INSERT INTO ausleihen (exemplar_id, schueler_id, rueckgabe_frist)
		SELECT e::uuid, '${halter}',
		       (make_date(extract(year from now() AT TIME ZONE 'Europe/Berlin')::int
		                  + CASE WHEN extract(month from now() AT TIME ZONE 'Europe/Berlin') >= 8 THEN 1 ELSE 0 END,
		                  7, 31) + time '12:00') AT TIME ZONE 'Europe/Berlin'
		FROM unnest(ARRAY[${exemplare.map((e) => `'${e}'`).join(', ')}]) e;
	`);
	const leser = [halter, ...kinder].map((id) => `'${id}'`).join(', ');
	return () =>
		seedSQL(`
			DELETE FROM ausleihen WHERE schueler_id IN (${leser});
			DELETE FROM leser WHERE id IN (${leser});
		`);
}

/**
 * Legt eine Bestellung mit einer Position und zwei Exemplaren ohne Etikett an: für Specs,
 * die in der Bestellhistorie eine Zeile brauchen und in deren Detailansicht die beiden
 * Symbole an der Position („Etiketten nachdrucken", „Buchakte öffnen").
 *
 * Direkt in der Datenbank statt über POST /api/bestellungen: Der Bestellweg verschickt die
 * Bestellmail, und der lokale Stack trägt den Mailserver aus der .env. Die Zeilen haben die
 * Form, die der Bestellweg schreibt (internal/service/bestellung_anlegen.go: Exemplare im
 * Zulauf, nicht ausleihbar, Etikett offen).
 *
 * @returns {{ marke: string, aufraeumen: () => void }} marke: so heißen Lieferant und Titel;
 *   aufraeumen: Exemplare, Bestellung samt Position, Titel
 */
export function seedBestellung() {
	const s = uniqueSuffix();
	const marke = `E2E-Bestellung-${s}`;
	const dieBestellung = `bestellungen_verlauf b, buecher_titel t
		WHERE b.lieferant_name = '${marke}' AND t.titel = '${marke}'`;

	seedSQL(`
		INSERT INTO buecher_titel (titel, autor) VALUES ('${marke}', 'E2E');
		INSERT INTO bestellungen_verlauf (lieferant_name, lieferant_email, anzahl_exemplare, mittel)
		VALUES ('${marke}', 'e2e@example.invalid', 2, 'land');
		INSERT INTO bestellungen_positionen (bestellung_id, titel_id, titel_name, menge, mit_vorab_barcode)
		SELECT b.id, t.id, t.titel, 2, true FROM ${dieBestellung};
		INSERT INTO buecher_exemplare
			(barcode_id, titel_id, bestellung_id, bestellstatus, ist_ausleihbar, zustand_notiz)
		SELECT 'B-E2EB' || g || '-${s}', t.id, b.id, 'im_zulauf', false, 'Im Zulauf - ${marke}'
		FROM generate_series(1, 2) g, ${dieBestellung};
	`);

	const aufraeumen = () => {
		seedSQL(`
			DELETE FROM buecher_exemplare
			WHERE titel_id IN (SELECT id FROM buecher_titel WHERE titel = '${marke}');
			DELETE FROM bestellungen_verlauf WHERE lieferant_name = '${marke}';
			DELETE FROM buecher_titel WHERE titel = '${marke}';
		`);
	};
	return { marke, aufraeumen };
}

/**
 * Öffnet im Bestellwesen die Detailansicht der Bestellung aus seedBestellung und wartet auf
 * die beiden Symbole ihrer Position. Fehlt eines, fehlt dem Aufrufer der Messpunkt, und er
 * wird rot statt grün.
 * @param {import('@playwright/test').Page} page  steht auf /bestellungen
 * @param {string} marke  aus seedBestellung
 */
export async function oeffneBestellungsDetail(page, marke) {
	await page.getByRole('tab', { name: 'Bestellhistorie' }).click();
	await page.getByRole('button', { name: new RegExp(`${marke}.*Bestellung öffnen`) }).click();
	await page.getByRole('heading', { name: 'Bestellte Titel' }).waitFor({ timeout: 15_000 });
	for (const symbol of [`Etiketten für ${marke} nachdrucken`, `Buchakte von ${marke} öffnen`]) {
		await page.getByRole('button', { name: symbol }).waitFor({ timeout: 15_000 });
	}
}

/** 20×30-PNG, damit ein Test ein ECHTES Bild bekommt. Die Größe ist der Punkt: Der
 *  Cover-Proxy liefert bei jedem Fehler ein 1×1-GIF mit Status 200 aus, ein Test gegen
 *  "Bild geladen" ginge daran vorbei. CoverVorschau trennt beides mit naturalWidth > 1,
 *  BuchCover verlangt mindestens 10 Pixel je Seite. */
const TESTBILD_PNG_BASE64 =
	'iVBORw0KGgoAAAANSUhEUgAAABQAAAAeCAIAAACjcKk8AAAAHklEQVR42mNwy1tANmIY1TyqeVTzqOZRzaOah7NmAA+2HQ7RS5hQAAAAAElFTkSuQmCC';

/**
 * Legt ein echtes Bild im uploads-Verzeichnis des Backends ab und gibt dessen
 * öffentlichen Pfad zurück — so, wie der Cover-Sync ihn in buecher_titel.cover_url
 * schreibt (lokal, nicht extern).
 * @param {string} name Dateiname ohne Endung
 * @returns {string} Pfad für cover_url, z. B. "/uploads/e2e-cover-abc.png"
 */
export function seedCoverDatei(name) {
	const container = process.env.E2E_BACKEND_CONTAINER || 'bibliothek-backend-local';
	const datei = `${name}.png`;
	execSync(`docker exec -i ${container} sh -c 'base64 -d > /app/uploads/${datei}'`, {
		input: TESTBILD_PNG_BASE64
	});
	return `/uploads/${datei}`;
}

/**
 * Eindeutiger Suffix, damit Läufe auf derselben DB nicht kollidieren.
 *
 * randomUUID statt Math.random(): Playwright führt Specs parallel aus, und
 * `Math.random() * 1000` lieferte nur 1000 Werte — zwei Specs in derselben
 * Millisekunde kollidierten mit 1:1000. Das ist selten genug, um als unerklärlicher
 * Flake durchzugehen, und häufig genug, um irgendwann aufzutreten. randomUUID ist
 * hier nicht wegen Kryptografie richtig, sondern weil es das Versprechen im Namen
 * dieser Funktion tatsächlich einlöst.
 */
export function uniqueSuffix() {
	return `${Date.now().toString(36)}${crypto.randomUUID().slice(0, 8)}`;
}

/**
 * Was der Strichcode eines Etiketts aus der bisherigen Bibliothekssoftware liefert: die gedruckte Nummer, mit Nullen
 * auf acht Stellen, eine Bibliotheksnummer, die Stellenzahl und die Prüfziffer der EAN-13
 * (internal/pkg/altetikett).
 * @param {string} nummer
 */
export function altsoftwareEtikett(nummer) {
	const daten = `${nummer.padEnd(8, '0')}123${nummer.length}`;
	const summe = [...daten].reduce((s, z, i) => s + Number(z) * (i % 2 ? 3 : 1), 0);
	return daten + ((10 - (summe % 10)) % 10);
}

/**
 * Der Text als Muster, das genau ihn trifft: Zeichen mit Bedeutung in einem regulären
 * Ausdruck bekommen einen Rückstrich.
 * @param {string} text
 */
function woertlich(text) {
	return text.replace(/[.*+?^${}()|[\]\\]/g, String.raw`\$&`);
}

/**
 * Adressen, die mit Absicht woanders landen: Der alte Link der Signaturen führt in ihren Reiter
 * unter „Systematik & Schlagworte“, die der Bestandsbücher, der Bestellberichte und der
 * Statistiken in ihren Reiter unter „Berichte“.
 * @type {Record<string, string>}
 */
const UMLEITUNGEN = {
	'/signaturen': '/systematik',
	'/bestandsbuecher': '/berichte',
	'/bestellberichte': '/berichte',
	'/statistiken': '/berichte'
};

/**
 * Navigiert und stellt sicher, dass die Anwendung wirklich DORT gelandet ist.
 *
 * `page.goto()` allein reicht nicht: Auf einen unbekannten Pfad antwortet diese SPA nicht
 * mit einem Fehler, sondern schiebt still auf /kiosk. Ein Gate, das eine Liste von
 * Bildschirmen abklappert, misst dann den Kiosk mehrfach und bleibt grün — es hat den
 * gemeinten Bildschirm nur nie gesehen.
 *
 * Genau das war am 10.08.2026 der Fall. Der Rollen-Umbau (42fe7b6) benannte den Tab von
 * `lehrer` in `kollegium` um, der Router führt seither `/kollegium-portal`. Die beiden
 * Gates control-hoehen.spec.js und icon-trefferflaechen.spec.js besuchten weiter
 * `/lehrer-portal` und maßen ab da den Kiosk statt des Portals — ohne dass irgendetwas
 * rot wurde.
 *
 * @param {import('@playwright/test').Page} page
 * @param {string} pfad
 */
export async function gehZu(page, pfad) {
	const { expect } = await import('@playwright/test');
	await page.goto(pfad);
	// Solange die Anwendung ihre Anmeldung prüft, steht jede Adresse, und die Seite ist leer.
	await page.locator('main').first().waitFor();
	await expect(
		page,
		`„${pfad}" hat nicht gehalten — die Anwendung ist woandershin gesprungen. ` +
			`Unbekannte Pfade landen still auf /kiosk; vermutlich wurde eine Route umbenannt.`
	).toHaveURL(new RegExp(`${woertlich(UMLEITUNGEN[pfad] ?? pfad)}$`));
}

/**
 * Öffnet einen Reiter von „Systematik & Schlagworte“.
 * @param {import('@playwright/test').Page} page
 * @param {'Signaturen' | 'Fächer' | 'Schlagworte'} reiter
 */
export async function oeffneSystematik(page, reiter) {
	const { expect } = await import('@playwright/test');
	await gehZu(page, '/systematik');
	const ziel = page.getByRole('tab', { name: reiter });
	await ziel.click();
	await expect(ziel).toHaveAttribute('aria-selected', 'true');
}

/**
 * Öffnet die Bestellberichte über den Menüpunkt, damit der Weg mitgeprüft wird.
 * @param {import('@playwright/test').Page} page
 */
export async function oeffneBestellberichte(page) {
	await menuepunkt(page, 'Berichte').click();
	await page.getByRole('tab', { name: 'Bestellberichte' }).click();
}

/**
 * Der Menüpunkt der Seitenleiste mit genau diesem Namen.
 *
 * `page.getByTitle(name)` allein trifft jedes Element, dessen title den Namen enthält: neben
 * „Leserdatei" auch die Kachel eines Buchs, dessen Titel so beginnt. Playwright bricht dann
 * mit strict mode ab.
 *
 * @param {import('@playwright/test').Page} page
 * @param {string} name Beschriftung des Menüpunkts, z. B. 'Leserdatei'.
 */
export function menuepunkt(page, name) {
	return page.locator('aside nav').getByTitle(name, { exact: true });
}

/**
 * Wartet, bis die Navigation ihre Breite erreicht hat.
 *
 * Sie fährt beim Ein- und Ausklappen 300 ms (Seitenleiste.svelte). Wer in dieser Zeit misst, misst
 * neben einer Zwischenbreite, und was daneben umbricht, steht beim nächsten Blick woanders.
 *
 * @param {import('@playwright/test').Page} page
 * @param {'eingeklappt' | 'ausgeklappt'} zustand
 */
export async function navigationSteht(page, zustand) {
	const { expect } = await import('@playwright/test');
	const leiste = page.locator('aside', { has: page.locator('nav') });
	const breite = zustand === 'eingeklappt' ? 64 : 256;
	await expect
		.poll(async () => Math.round((await leiste.boundingBox())?.width ?? 0), {
			message: `die Navigation steht nicht bei ${breite} px`
		})
		.toBe(breite);
}

/**
 * Der Eintrag einer Einstellungs-Kategorie in der Liste links.
 *
 * Auf die Liste eingegrenzt, nicht auf die Seite: Der Speichern-Knopf der geöffneten
 * Kategorie heißt „<Name> speichern" und passt auf dieselbe Namenssuche. Wer nur
 * `getByRole('button', { name: /^Datenschutz/ })` schreibt, trifft je nachdem, welche
 * Kategorie gerade offen ist — mal den Listeneintrag, mal den Knopf.
 *
 * @param {import('@playwright/test').Page} page
 * @param {string} titel Titel der Kategorie, z. B. 'Datenverwaltung'.
 */
export function einstellungsKategorie(page, titel) {
	return page.getByRole('navigation', { name: 'Einstellungs-Kategorien' }).getByRole('button', {
		// Anker auf Titel PLUS Leerzeichen: Der zugängliche Name eines Eintrags ist
		// „<Titel> <Beitext>". Ohne das Leerzeichen träfe ein Titel auch jeden längeren, der
		// mit ihm beginnt — Playwright bräche dann mit strict mode ab oder klickte
		// stillschweigend die falsche Kategorie.
		name: new RegExp(`^${woertlich(titel)} `)
	});
}

/**
 * Prüft, dass kein Eingabefeld eine Zeile tiefer hängt als seine Nachbarn.
 *
 * Zwei Felder stehen entweder auf DERSELBEN Höhe (eine Reihe) oder deutlich
 * auseinander (verschiedene Reihen). Ein Abstand dazwischen ist genau der Fehler: Eine
 * umbrechende Beschriftung oder eine <div>-Hülle um ein Feld schiebt es aus der Reihe.
 *
 * Die Schwelle ist GEMESSEN, nicht geraten. Echte Reihenabstände in dieser Anwendung:
 * 104 px (Einstellungen) und 124 px (Portal-Formular). Die beiden aufgetretenen Fehler
 * lagen bei 20 px (umbrechende Beschriftung) und 46 px (<div>-Hülle) — der zweite lief
 * bei einer ersten Schwelle von 40 px noch durch. Sie steht deshalb bei 60, und beide
 * Fehler sind am Rückbau rot gesehen.
 *
 * Gemessen im BROWSER, nicht an Klassennamen: Eine Klassen-Inventur hat in diesem
 * Projekt schon einmal 29 Fundstellen gemeldet, wo real fünf waren.
 *
 * @param {import('@playwright/test').Page} page
 * @param {string} kontext Name für die Fehlermeldung, z. B. 'Portal → Problem melden'.
 */
export async function pruefeFeldreihen(page, kontext) {
	const { expect } = await import('@playwright/test');
	const felder = page.locator('input:visible');
	const anzahl = await felder.count();
	expect(anzahl, `${kontext}: keine Felder gefunden — die Prüfung misst nichts`).toBeGreaterThan(1);

	/** @type {{ label: string, y: number, kaestchen: boolean }[]} */
	const gemessen = [];
	for (let i = 0; i < anzahl; i++) {
		const box = await felder.nth(i).boundingBox();
		if (!box) continue;
		const { label, kaestchen } = await felder.nth(i).evaluate((el) => ({
			label:
				(
					el.closest('label') ?? document.querySelector(`label[for="${el.id}"]`)
				)?.textContent?.trim() ?? '?',
			kaestchen: el.getAttribute('type') === 'checkbox' || el.getAttribute('type') === 'radio'
		}));
		gemessen.push({ label, y: Math.round(box.y), kaestchen });
	}

	for (const a of gemessen) {
		for (const b of gemessen) {
			const abstand = Math.abs(a.y - b.y);
			// Kästchen stehen in Listen untereinander, nicht in Reihen eines Rasters. Für sie gilt
			// die Trefferfläche: in einer Reihe oder mindestens 48 px auseinander (M3: 48 × 48 px).
			if (a.kaestchen || b.kaestchen) {
				expect(
					abstand === 0 || abstand >= 48,
					`${kontext}: „${a.label}" (y=${a.y}) und „${b.label}" (y=${b.y}) stehen ` +
						`${abstand} px auseinander — ein Kästchen braucht 48 px, sonst überlappen ` +
						`sich die Trefferflächen.`
				).toBe(true);
				continue;
			}
			expect(
				abstand === 0 || abstand > 60,
				`${kontext}: „${a.label}" (y=${a.y}) und „${b.label}" (y=${b.y}) stehen ` +
					`${abstand} px auseinander — zu wenig für zwei Reihen, zu viel für eine. ` +
					`Ein Feld ist um eine Zeilenhöhe verrutscht (umbrechende Beschriftung, ` +
					`oder eine <div>-Hülle statt class="col-span-*" am Feld selbst).`
			).toBe(true);
		}
	}
}

/**
 * Öffnet das Profil eines Schülers über die Schülerdatei und wechselt auf den Reiter
 * „Ausleihen & Reservierungen".
 *
 * Bis 06.09.2026 nahmen drei Specs die Abgänger-Liste als Abkürzung ins Profil (Schüler
 * mit ist_abgaenger = true geseedet, dann „Profil von …" geklickt). Seit dem 05.09. zeigt
 * die Abgänger-Seite Abschlussklassen nur in der Saison (Mai–Juli) und Ehemalige gar
 * nicht mehr — die drei Specs standen ab August dauerhaft rot in der CI. Die
 * Schülerdatei ist der Weg, der das ganze Jahr gilt.
 * @param {import('@playwright/test').Page} page
 * @param {string} vorname eindeutiger Vorname des geseedeten Schülers
 */
export async function oeffneSchuelerProfil(page, vorname) {
	const { expect } = await import('@playwright/test');
	await gehZu(page, '/schuelerdatei');
	await page.getByRole('searchbox', { name: 'Leser suchen' }).fill(vorname);
	await page.getByRole('button', { name: new RegExp(`Profil von ${vorname} `) }).click();
	const reiter = page.getByRole('tab', { name: /Ausleihen & Reservierungen/ });
	await expect(reiter).toBeVisible();
	await reiter.click();
}

/**
 * Tastenangaben für ein Zeichen, wie ein Handscanner mit US-Belegung es tippt.
 * @param {string} zeichen
 */
function scannerTaste(zeichen) {
	if (/^\d$/.test(zeichen)) return { code: `Digit${zeichen}`, keyCode: zeichen.codePointAt(0) };
	if (/^[A-Za-z]$/.test(zeichen)) {
		const gross = zeichen.toUpperCase();
		return { code: `Key${gross}`, keyCode: gross.codePointAt(0) };
	}
	if (zeichen === '-') return { code: 'Minus', keyCode: 189 };
	throw new Error(`scanneWieScanner kennt das Zeichen „${zeichen}" nicht`);
}

/**
 * Tippt wie ein Handscanner: echte Tastendrücke im Abstand von 5 ms, Enter am Ende. Den
 * Zeitpunkt jeder Taste gibt der Test vor; eine Pause des Rechners zwischen zwei Tasten
 * macht aus dem Scan sonst eine Eingabe von Hand (scanErkennung.js, 50 ms).
 * @param {import('@playwright/test').Page} page
 * @param {string} nummer Ziffern, Buchstaben und Bindestrich
 * @param {{ deutscherRechner?: boolean }} [optionen] Der Rechner hat eine deutsche Tastatur: Die
 *   Taste, die der Scanner für den Bindestrich drückt, ergibt dort ein ß.
 */
export async function scanneWieScanner(page, nummer, { deutscherRechner = false } = {}) {
	const abstand = 0.005;
	const tasten = [...nummer].map((z) => {
		const zeichen = deutscherRechner && z === '-' ? 'ß' : z;
		return { key: zeichen, text: zeichen, ...scannerTaste(z) };
	});
	tasten.push({ key: 'Enter', text: '\r', code: 'Enter', keyCode: 13 });

	const client = await page.context().newCDPSession(page);
	const beginn = Date.now() / 1000;
	for (const [i, t] of tasten.entries()) {
		const taste = {
			key: t.key,
			code: t.code,
			windowsVirtualKeyCode: t.keyCode,
			timestamp: beginn + i * abstand
		};
		await client.send('Input.dispatchKeyEvent', {
			...taste,
			type: 'keyDown',
			text: t.text,
			unmodifiedText: t.text
		});
		await client.send('Input.dispatchKeyEvent', { ...taste, type: 'keyUp' });
	}
	await client.detach();

	// Die vorgegebene Zeit läuft der echten nicht voraus: Die nächste Taste des Tests bekäme
	// sonst einen früheren Zeitpunkt als das Enter des Scans.
	const voraus = (beginn + tasten.length * abstand) * 1000 - Date.now();
	if (voraus > 0) await page.waitForTimeout(voraus);
}

/**
 * Klickt einen Auslöser, der ein PDF in einem neuen Tab zeigen soll, und liefert die Bytes des
 * PDFs. Der Testbrowser (headless shell) hat keinen PDF-Betrachter und legt das PDF des Tabs als
 * Download ab, mit der Adresse blob:…; ein Download aus der Seite selbst, ohne Tab, fiele hier
 * durch, weil kein Tab aufgeht.
 * @param {import('@playwright/test').Page} page
 * @param {import('@playwright/test').Locator} ausloeser
 * @returns {Promise<Buffer>}
 */
export async function pdfImFenster(page, ausloeser) {
	// Der Zuhörer hängt am Tab, sobald es ihn gibt: Kommt das PDF schnell, wäre ein Warten nach
	// dem Klick zu spät.
	/** @type {Promise<import('@playwright/test').Download>} */
	const dateiKommt = new Promise((fertig) => {
		page.context().once('page', (fenster) => fenster.once('download', fertig));
	});
	await ausloeser.click();
	const datei = await dateiKommt;
	if (!datei.url().startsWith('blob:')) {
		throw new Error(`Der Tab lud ${datei.url()} statt des PDFs, das die Seite geholt hat`);
	}
	return readFileSync(await datei.path());
}

/**
 * Druckt eine Liste und liefert, was auf ihr steht: Die Seite schickt Titel, Spalten und Zeilen an
 * /api/print/liste, das PDF kommt in einem Tab zurück. Wie es gesetzt ist, prüft internal/pdf.
 * @param {import('@playwright/test').Page} page
 * @param {import('@playwright/test').Locator} ausloeser
 * @returns {Promise<import('../src/lib/utils/listenDruck.js').Liste>}
 */
export async function gedruckteListe(page, ausloeser) {
	const anfrage = page.waitForRequest('**/api/print/liste');
	const pdf = await pdfImFenster(page, ausloeser);
	if (pdf.subarray(0, 4).toString() !== '%PDF') throw new Error('Im Tab steht kein PDF');
	return (await anfrage).postDataJSON();
}

/**
 * Wartet, bis in `bereich` nichts mehr gleitet: Das Feld zur Signatur im Dialog „Inventur starten“
 * und die Rückmeldung zum Scan schieben beim Hereingleiten (in:slide) die Knöpfe darunter mit, und
 * ein Klick in die Bewegung lässt die Maus neben dem Knopf los, ohne etwas auszulösen. Zwei
 * Bildwechsel abwarten: Svelte startet die Bewegung erst im onfinish einer Platzhalter-Animation
 * von 0 ms. Endlose Bewegungen wie ein Ladekreis zählen nicht.
 * @param {import('@playwright/test').Locator} bereich
 */
export async function bewegungVorbei(bereich) {
	await bereich.evaluate(async (el) => {
		await new Promise((weiter) => requestAnimationFrame(() => requestAnimationFrame(weiter)));
		const laufend = el
			.getAnimations({ subtree: true })
			.filter((a) => a.effect?.getComputedTiming().iterations !== Infinity);
		await Promise.all(laufend.map((a) => a.finished.catch(() => {})));
	});
}

/**
 * Ob ein Element senkrecht ganz im Fenster liegt. Ein Dialog, der höher ist als das Fenster, muss
 * seinen Inhalt rollen; sonst liegen Titel oder Knöpfe außerhalb und sind nicht zu erreichen.
 * @param {import('@playwright/test').Locator} l
 */
export async function imFenster(l) {
	const b = await l.boundingBox();
	const hoehe = l.page().viewportSize()?.height ?? 0;
	return !!b && b.y >= 0 && b.y + b.height <= hoehe;
}

/**
 * Wie Kacheln oder ihre Cover stehen: die Zahl der Spalten und jede Beschriftung, die seitlich aus
 * ihrem Kasten ragt. Gemessen wird im Browser, weil die Breite erst aus Schrift und Raster entsteht.
 * @param {import('@playwright/test').Locator} kaesten
 */
export function lageDerKacheln(kaesten) {
	return kaesten.evaluateAll((liste) => ({
		spalten: new Set(liste.map((k) => Math.round(k.getBoundingClientRect().left))).size,
		ragtHeraus: liste.flatMap((kasten) => {
			const { left, right } = kasten.getBoundingClientRect();
			return [...kasten.querySelectorAll('[data-chip], button, h3, p, [data-tip]')]
				.filter((el) => {
					const r = el.getBoundingClientRect();
					return r.width > 1 && (r.left < left - 1 || r.right > right + 1);
				})
				.map((el) => el.textContent?.trim() || el.getAttribute('aria-label'));
		})
	}));
}
