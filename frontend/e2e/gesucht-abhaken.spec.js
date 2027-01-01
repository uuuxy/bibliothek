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
// gemeldet ist. „Abhaken“ fragt nach dem Ausgang (GesuchtAbhaken.svelte). Geprüft wird der ganze
// Weg: Zeile, Menü, Tür des Servers und was danach in der Datenbank steht.

/**
 * Legt einen Schüler mit einer Ausleihe an und meldet sie über die Tür der Leserakte als gesucht.
 * @param {import('@playwright/test').Page} page
 */
async function gesuchtesBuch(page) {
	const s = uniqueSuffix();
	const res = await apiPost(page, '/api/schueler', {
		geburtsdatum: '2012-06-15',
		vorname: 'E2E',
		nachname: `Gesucht-${s}`,
		klasse: '7a',
		barcode_id: `S-g${s}`
	});
	expect(res.ok(), `Schüler anlegen: ${res.status()}`).toBeTruthy();
	const { id: leser } = await res.json();
	const titel = `E2E-Gesucht ${s}`;
	angelegt.leser.push(leser);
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

/** @param {string} ausleihe */
const beendet = (ausleihe) =>
	querySQL(`SELECT rueckgabe_am IS NOT NULL FROM ausleihen WHERE id = '${ausleihe}'`);

test('Gefunden: Abhaken bucht die Rückgabe, und die Zeile geht', async ({ page }) => {
	await uiLogin(page);
	const { ausleihe, titel } = await gesuchtesBuch(page);
	const zeile = await zeileUnterMeldungen(page, titel);

	await zeile.getByRole('button', { name: 'Abhaken' }).click();
	await page.getByRole('menuitem', { name: 'Gefunden, zurückbuchen' }).click();

	await expect(page.getByText(`„${titel}“ zurückgebucht`)).toBeVisible();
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

	await zeile.getByRole('button', { name: 'Abhaken' }).click();
	await page.getByRole('menuitem', { name: 'Nicht gefunden, verloren …' }).click();
	const dialog = page.getByRole('dialog', { name: 'Verlust oder Schaden melden' });
	// Die Wahl fiel im Menü; der Dialog fragt sie nicht noch einmal.
	await expect(dialog.getByText('Was ist passiert?')).toHaveCount(0);
	await dialog.locator('#damage-reason').fill('Nicht gefunden');
	await dialog.locator('#damage-amount').fill('0');
	await expect(dialog.getByText(/Mit 0 € entsteht keine Forderung\./)).toBeVisible();
	await dialog.getByRole('button', { name: 'Melden', exact: true }).click();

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
