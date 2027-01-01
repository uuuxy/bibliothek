import { test, expect } from '@playwright/test';
import { uiLogin, gehZu, seedSQL, querySQL, uniqueSuffix, scanneWieScanner } from './helpers.js';

// Etiketten kleben: ein Klick auf den Stift, ein Scan, das nächste Buch. Der Scan speichert und schließt
// das Fenster, der Fokus steht wieder auf dem Stift. Erst im Browser drückt ein Enter dort den Knopf.

const s = uniqueSuffix();
const ALT = `B-ALT${s}`;
const BELEGT = `B-BEL${s}`;
let titelId = '';
let id = '';
const nummer = () => querySQL(`SELECT barcode_id FROM buecher_exemplare WHERE id = '${id}'`);

test.beforeEach(async ({ page }) => {
	seedSQL(`
		WITH t AS (INSERT INTO buecher_titel (titel, autor) VALUES ('E2E-Etikett ${s}', 'Fontane') RETURNING id),
		anderer AS (INSERT INTO buecher_titel (titel, autor) VALUES ('E2E-Etikett belegt ${s}', 'Fontane') RETURNING id)
		INSERT INTO buecher_exemplare (titel_id, barcode_id, ist_ausleihbar)
		SELECT id, '${ALT}', true FROM t UNION ALL SELECT id, '${BELEGT}', true FROM anderer;
	`);
	id = querySQL(`SELECT id FROM buecher_exemplare WHERE barcode_id = '${ALT}'`);
	titelId = querySQL(`SELECT titel_id FROM buecher_exemplare WHERE id = '${id}'`);
	await uiLogin(page);
	await gehZu(page, `/medienkatalog/buch/${titelId}`);
	await page.getByRole('tab', { name: /^Exemplare/ }).click();
});
test.afterEach(() => {
	seedSQL(`
		DELETE FROM buecher_exemplare WHERE titel_id IN (SELECT id FROM buecher_titel WHERE titel LIKE 'E2E-Etikett %${s}');
		DELETE FROM buecher_titel WHERE titel LIKE 'E2E-Etikett %${s}';
	`);
});

test('ein Klick und ein Scan speichern, der nächste Scan öffnet das Fenster nicht', async ({
	page
}) => {
	const stift = page.getByRole('button', { name: 'Barcode zuweisen oder ändern' });
	const fenster = page.getByRole('dialog', { name: 'Barcode ändern' });
	await stift.click();
	await expect(fenster.getByLabel('Barcode', { exact: true })).toBeFocused();
	await scanneWieScanner(page, `B-NEU${s}`);
	await expect(fenster).toHaveCount(0);
	await expect(stift).toBeFocused();
	expect(nummer()).toBe(`B-NEU${s}`);

	await scanneWieScanner(page, `B-NOCH${s}`);
	// Öffnete der Scan das Fenster, stünde es mit dem nächsten Bild da.
	await page.evaluate(
		() => new Promise((fertig) => requestAnimationFrame(() => requestAnimationFrame(fertig)))
	);
	await expect(fenster).toHaveCount(0);
	expect(nummer()).toBe(`B-NEU${s}`);

	await page.keyboard.press('Enter');
	await expect(fenster, 'von Hand öffnet Enter').toBeVisible();
});

// Ein Klick ins Feld nimmt die Markierung weg; der Scanner tippt an die Stelle des Cursors. Steht der
// Fokus auf einem Knopf, drückte das Enter des Scans ihn.
test('der Scan ersetzt die Nummer auch nach einem Klick ins Feld und mit dem Fokus auf „Abbrechen“', async ({
	page
}) => {
	const stift = page.getByRole('button', { name: 'Barcode zuweisen oder ändern' });
	const fenster = page.getByRole('dialog', { name: 'Barcode ändern' });
	await stift.click();
	await fenster.getByLabel('Barcode', { exact: true }).click();
	await scanneWieScanner(page, `B-KLICK${s}`);
	await expect(fenster).toHaveCount(0);
	expect(nummer()).toBe(`B-KLICK${s}`);

	await stift.click();
	await fenster.getByRole('button', { name: 'Abbrechen' }).focus();
	await scanneWieScanner(page, `B-KNOPF${s}`);
	await expect(fenster).toHaveCount(0);
	expect(nummer()).toBe(`B-KNOPF${s}`);
});

test('nach einer vergebenen Nummer ersetzt der nächste Scan sie', async ({ page }) => {
	await page.getByRole('button', { name: 'Barcode zuweisen oder ändern' }).click();
	const fenster = page.getByRole('dialog', { name: 'Barcode ändern' });
	await expect(fenster.getByLabel('Barcode', { exact: true })).toBeFocused();
	await scanneWieScanner(page, BELEGT);
	await expect(fenster).toContainText('Diesen Barcode trägt bereits ein anderes Exemplar');
	expect(nummer()).toBe(ALT);

	await scanneWieScanner(page, `B-NEU${s}`);
	await expect(fenster).toHaveCount(0);
	expect(nummer()).toBe(`B-NEU${s}`);
});
