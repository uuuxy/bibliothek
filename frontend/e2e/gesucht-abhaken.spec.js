import { test, expect } from '@playwright/test';
import {
	uiLogin,
	apiPost,
	menuepunkt,
	seedSQL,
	querySQL,
	uniqueSuffix,
	raeumtNachJedemFallAuf,
	scanneWieScanner
} from './helpers.js';

const angelegt = raeumtNachJedemFallAuf(test);

// Ein gesuchtes Buch steht unter „Anfragen › Meldungen“, bis es zurückgebucht oder als verloren
// gemeldet ist. „Abhaken“ fragt im Fenster nach dem Ausgang (GesuchtAbhaken.svelte). Geprüft wird der
// ganze Weg: Zeile, Fenster, Tür des Servers und was danach in der Datenbank steht.

/**
 * @param {import('@playwright/test').Page} page
 * @param {string} nachname
 * @returns {Promise<string>} die Kennung
 */
async function legeSchuelerAn(page, nachname) {
	const res = await apiPost(page, '/api/schueler', {
		geburtsdatum: '2012-06-15',
		vorname: 'E2E',
		nachname,
		klasse: '7a',
		barcode_id: `S-g${uniqueSuffix()}`
	});
	expect(res.ok(), `Schüler anlegen: ${res.status()}`).toBeTruthy();
	const { id } = await res.json();
	angelegt.leser.push(id);
	return id;
}

/**
 * Scannt das Buch an einem anderen Platz; mit Leser ist dort dessen Akte offen.
 * @param {import('@playwright/test').Page} page
 * @param {string} buch
 * @param {string} [leser]
 * @returns {Promise<string>} was gebucht wurde
 */
async function scanneAnDerTheke(page, buch, leser) {
	const res = await apiPost(page, '/api/action', {
		query: buch,
		active_leser_id: leser,
		idempotency_key: crypto.randomUUID()
	});
	return (await res.json()).type;
}

/**
 * Legt einen Schüler mit einer Ausleihe an und meldet sie über die Tür der Leserakte als gesucht.
 * @param {import('@playwright/test').Page} page
 */
async function gesuchtesBuch(page) {
	const s = uniqueSuffix();
	const leser = await legeSchuelerAn(page, `Gesucht-${s}`);
	const titel = `E2E-Gesucht ${s}`;
	angelegt.titel.push(titel);
	seedSQL(`
		WITH t AS (
			INSERT INTO buecher_titel (titel) VALUES ('${titel}') RETURNING id
		), e AS (
			INSERT INTO buecher_exemplare (titel_id, barcode_id, ist_ausleihbar)
			SELECT id, 'B-g${s}', true FROM t RETURNING id
		)
		INSERT INTO ausleihen (exemplar_id, schueler_id, bearbeiter_id, ausgeliehen_am, rueckgabe_frist)
		SELECT e.id, '${leser}', (SELECT id FROM benutzer ORDER BY erstellt_am LIMIT 1), NOW(), NOW() + INTERVAL '14 days' FROM e;
	`);
	const ausleihe = querySQL(`SELECT id FROM ausleihen WHERE schueler_id = '${leser}'`);
	const gemeldet = await apiPost(page, `/api/ausleihen/${ausleihe}/gesucht`, {
		grund: 'Sagt, er habe es abgegeben'
	});
	expect(gemeldet.ok(), `Als gesucht melden: ${gemeldet.status()}`).toBeTruthy();
	return { leser, ausleihe, titel, buch: `B-g${s}` };
}

/**
 * Öffnet „Anfragen › Meldungen“ und liefert die Zeile des Buchs.
 * @param {import('@playwright/test').Page} page
 * @param {string} titel
 */
async function zeileUnterMeldungen(page, titel) {
	await page.goto('/anfragen');
	await page.getByRole('tab', { name: /^Meldungen/ }).click();
	const zeile = page.getByRole('listitem').filter({ hasText: titel });
	await expect(zeile.getByText('Gesucht', { exact: true })).toBeVisible();
	return zeile;
}

/**
 * Klickt „Abhaken“ in der Zeile und liefert das Fenster; „Gefunden“ ist vorgewählt.
 * @param {import('@playwright/test').Page} page
 * @param {import('@playwright/test').Locator} zeile
 */
async function fensterZu(page, zeile) {
	await zeile.getByRole('button', { name: 'Abhaken', exact: true }).click();
	const fenster = page.getByRole('dialog', { name: 'Gesuchtes Buch abhaken' });
	await expect(fenster.getByRole('radio', { name: 'Gefunden', exact: true })).toBeChecked();
	return fenster;
}

/** @param {string} ausleihe */
const beendet = (ausleihe) =>
	querySQL(`SELECT rueckgabe_am IS NOT NULL FROM ausleihen WHERE id = '${ausleihe}'`);

test('Gefunden: Abhaken bucht die Rückgabe, und die Zeile geht', async ({ page }) => {
	await uiLogin(page);
	const { ausleihe, titel, buch } = await gesuchtesBuch(page);
	const zeile = await zeileUnterMeldungen(page, titel);

	const fenster = await fensterZu(page, zeile);
	await expect(fenster).toContainText(`${titel} · Exemplar ${buch} · Klasse 07A · E2E Gesucht-`);
	await fenster.getByRole('button', { name: 'Zurückbuchen', exact: true }).click();

	await expect(page.getByText(`„${titel}“ zurückgebucht`)).toBeVisible();
	await expect(fenster).toHaveCount(0);
	await expect(zeile).toHaveCount(0);
	expect(beendet(ausleihe), 'Die Ausleihe ist zurückgebucht.').toBe('t');
	await page.reload();
	await page.getByRole('tab', { name: /^Meldungen/ }).click();
	await expect(page.getByText('Meldungen der Lehrkräfte aus „Mein Portal“')).toBeVisible();
	await expect(page.getByRole('listitem').filter({ hasText: titel })).toHaveCount(0);
});

test('Gescannt: Das Buch ist zurückgebucht, und die Zeile geht, ohne Abhaken', async ({ page }) => {
	await uiLogin(page);
	const { ausleihe, titel, buch } = await gesuchtesBuch(page);
	const zeile = await zeileUnterMeldungen(page, titel);

	await scanneWieScanner(page, buch);
	await expect(page.getByText(`„${titel}“ zurückgegeben, war bei E2E Gesucht-`)).toBeVisible();
	await expect(zeile).toHaveCount(0);
	expect(beendet(ausleihe), 'Die Ausleihe ist zurückgebucht.').toBe('t');
});

// Der Fokus steht beim Öffnen auf „Gefunden“, und ein Scan endet mit Enter: Er bestätigte sonst das
// Fenster, und das gesuchte Buch wäre zurückgebucht, obwohl ein anderes in der Hand liegt.
test('Ein Scan ins offene Fenster bucht nichts, Enter bucht die Wahl', async ({ page }) => {
	await uiLogin(page);
	const { ausleihe, titel } = await gesuchtesBuch(page);
	const zeile = await zeileUnterMeldungen(page, titel);
	const fenster = await fensterZu(page, zeile);
	await expect(fenster.getByRole('radio', { name: 'Gefunden', exact: true })).toBeFocused();

	await scanneWieScanner(page, 'B-ganz-anderes-buch');
	await expect(page.getByText('Erst das Fenster schließen, dann scannen')).toBeVisible();
	await expect(fenster).toBeVisible();
	expect(beendet(ausleihe), 'Der Scan hat nichts gebucht.').toBe('f');

	await page.keyboard.press('Enter');
	await expect(page.getByText(`„${titel}“ zurückgebucht`)).toBeVisible();
	await expect(fenster).toHaveCount(0);
	expect(beendet(ausleihe), 'Die Ausleihe ist zurückgebucht.').toBe('t');
});

// Die Buchakte baut die Seite ab; der Weg zurück führt an die Stelle, von der man kam.
test('Aus der Zeile in die Buchakte und zurück: wieder bei den Meldungen', async ({ page }) => {
	await uiLogin(page);
	const { titel } = await gesuchtesBuch(page);
	const zeile = await zeileUnterMeldungen(page, titel);

	await zeile.getByRole('button', { name: titel, exact: true }).click();
	await expect(page.getByRole('heading', { name: titel })).toBeVisible();
	await page.getByRole('button', { name: 'Zurück zu den Anfragen', exact: true }).click();
	await expect(zeile).toBeVisible();
	await expect(page).toHaveURL(/\/anfragen$/);
	const reiter = page.getByRole('main').getByRole('tab');
	await expect(reiter.filter({ hasText: 'Meldungen' })).toHaveAttribute('aria-selected', 'true');

	// Über das Menü beginnt die Seite vorn.
	await menuepunkt(page, 'Leserdatei').click();
	await menuepunkt(page, 'Anfragen').click();
	await expect(page.getByRole('heading', { name: 'Für Schüler zurücklegen' })).toBeVisible();
	await expect(reiter.first()).toHaveAttribute('aria-selected', 'true');
});

test('Nicht gefunden mit 0 €: Verlust ohne Forderung, und die Zeile geht', async ({ page }) => {
	await uiLogin(page);
	const { leser, ausleihe, titel } = await gesuchtesBuch(page);
	const zeile = await zeileUnterMeldungen(page, titel);

	const fenster = await fensterZu(page, zeile);
	await fenster.getByRole('radio', { name: 'Nicht gefunden, verloren', exact: true }).check();
	await fenster.locator('#damage-reason').fill('Nicht gefunden');
	await fenster.locator('#damage-amount').fill('0');
	await expect(fenster.getByText(/Mit 0 € entsteht keine Forderung\./)).toBeVisible();
	await fenster.getByRole('button', { name: 'Verloren melden', exact: true }).click();

	await expect(
		page.getByText(
			'Verlust oder Schaden gebucht, das Exemplar ist ausgesondert. Mit 0 € entsteht keine Forderung.'
		)
	).toBeVisible();
	await expect(zeile).toHaveCount(0);
	expect(beendet(ausleihe), 'Die Ausleihe ist beendet.').toBe('t');
	expect(
		querySQL(`SELECT count(*) FROM schadensfaelle WHERE schueler_id = '${leser}'`),
		'Mit 0 € entsteht keine Forderung.'
	).toBe('0');
});

// Das Fenster hängt nicht an der Zeile: Was eingetragen ist, bleibt stehen, auch wenn das Buch derweil
// an der Theke zurückkommt. Dann darf „Verloren melden“ keine Forderung mehr anlegen.
test('An der Theke zurückgebucht, während das Fenster offen steht: keine Forderung', async ({
	page
}) => {
	await uiLogin(page);
	const { leser, titel, buch } = await gesuchtesBuch(page);
	const zeile = await zeileUnterMeldungen(page, titel);
	const fenster = await fensterZu(page, zeile);
	await fenster.getByRole('radio', { name: 'Nicht gefunden, verloren', exact: true }).check();
	await fenster.locator('#damage-amount').fill('12');

	expect(await scanneAnDerTheke(page, buch)).toBe('rueckgabe');
	await expect(page.locator('li', { hasText: titel })).toHaveCount(0);
	await expect(fenster.locator('#damage-amount')).toHaveValue('12');

	await fenster.getByRole('button', { name: 'Verloren melden', exact: true }).click();
	await expect(
		page.getByText(`„${titel}“ war schon zurück oder als verloren gemeldet`)
	).toBeVisible();
	await expect(fenster).toHaveCount(0);
	expect(
		querySQL(`SELECT count(*) FROM schadensfaelle WHERE schueler_id = '${leser}'`),
		'Das Buch ist da, also keine Forderung.'
	).toBe('0');
});

// Die Tür der Theke nimmt das Buch dem ab, der es gerade hat. Nach einer Rückgabe und einer neuen Ausleihe
// wäre das der Nächste: Seine Ausleihe endete, und er hat das Buch noch.
test('An der Theke zurück und neu verliehen, während das Fenster offen steht: die neue Ausleihe bleibt', async ({
	page
}) => {
	await uiLogin(page);
	const { titel, buch } = await gesuchtesBuch(page);
	const naechster = await legeSchuelerAn(page, `Naechster-${uniqueSuffix()}`);
	const fenster = await fensterZu(page, await zeileUnterMeldungen(page, titel));

	expect(await scanneAnDerTheke(page, buch)).toBe('rueckgabe');
	expect(await scanneAnDerTheke(page, buch, naechster)).toBe('ausleihe');

	// Ohne Antwort auf die Frage, ob das Buch noch gesucht wird, bucht es ebenso nichts.
	const frage = '**/api/anliegen/offen';
	await page.route(frage, (r) => r.fulfill({ status: 500, json: { error: 'Server gestört' } }));
	await fenster.getByRole('button', { name: 'Zurückbuchen', exact: true }).click();
	const gescheitert = page.getByRole('dialog', { name: 'Nicht zurückgebucht' });
	await expect(gescheitert).toContainText('Server gestört');
	await page.unroute(frage);
	await gescheitert.getByRole('button', { name: 'Erneut versuchen', exact: true }).click();
	await expect(
		page.getByText(`„${titel}“ war schon zurück oder als verloren gemeldet`)
	).toBeVisible();
	await expect(fenster).toHaveCount(0);
	expect(
		querySQL(
			`SELECT count(*) FROM ausleihen WHERE schueler_id = '${naechster}' AND rueckgabe_am IS NULL`
		),
		'Der Nächste hat das Buch noch.'
	).toBe('1');
});
