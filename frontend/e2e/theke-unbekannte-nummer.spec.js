import { test, expect } from '@playwright/test';
import { uiLogin, seedSQL, querySQL, uniqueSuffix, scanneWieScanner } from './helpers.js';

/**
 * Enter an der Theke, wenn der Server die Eingabe nicht als Nummer kennt.
 *
 * Ein Scan ist damit gescheitert und meldet sich rot; getippter Text ist eine Suche, sein Text und
 * seine Treffer bleiben stehen. Ob gescannt oder getippt ist, erkennt die Theke am Abstand der
 * Tasten; deshalb laufen hier beide über die Tastatur.
 */
const s = uniqueSuffix();
// Nur Ziffern, wie auf einem Etikett der bisherigen Bibliothekssoftware.
const BUCH = `4${String(Date.now()).slice(-8)}`;
const NAME = `Zwilling${s}`;

/** @param {import('@playwright/test').Page} page @param {string} text */
async function tippeVonHand(page, text) {
	await page.keyboard.type(text, { delay: 90 });
}

/** @param {import('@playwright/test').Page} page */
async function anDerTheke(page) {
	await uiLogin(page);
	await expect
		.poll(() => page.evaluate(() => document.activeElement?.id ?? ''))
		.toBe('omnibox-input');
	return {
		feld: page.locator('#omnibox-input'),
		liste: page.locator('#omnibox-dropdown'),
		meldung: page.getByRole('alert').filter({ hasText: 'Fehler:' })
	};
}

const offeneAusleihen = () =>
	querySQL(
		`SELECT count(*) FROM ausleihen a JOIN buecher_exemplare e ON e.id = a.exemplar_id
		 WHERE e.barcode_id = '${BUCH}' AND a.rueckgabe_am IS NULL;`
	);

test.describe.serial('Theke: eine Nummer, die niemand kennt', () => {
	test.beforeAll(() => {
		// Das Buch ist bei Ada. Seine Nummer steht auch im Ausweis von Fremd, der nichts damit zu tun hat.
		seedSQL(`
			WITH l AS (
				INSERT INTO schueler (barcode_id, vorname, nachname, klasse, abgaenger_jahr)
				VALUES ('S-UNA-${s}', 'Ada', '${NAME}', '08a', EXTRACT(YEAR FROM CURRENT_DATE)::int + 3),
				       ('S-UNB-${s}', 'Bea', '${NAME}', '08a', EXTRACT(YEAR FROM CURRENT_DATE)::int + 3),
				       ('B${BUCH}00', 'Fremd', 'Ausweis${s}', '08a', EXTRACT(YEAR FROM CURRENT_DATE)::int + 3)
				RETURNING id, vorname
			), t AS (
				INSERT INTO buecher_titel (titel, ist_lernmittel) VALUES ('E2E-Unbekannt ${s}', true) RETURNING id
			), e AS (
				INSERT INTO buecher_exemplare (titel_id, barcode_id, ist_ausleihbar)
				SELECT id, '${BUCH}', true FROM t RETURNING id
			)
			INSERT INTO ausleihen (exemplar_id, schueler_id, rueckgabe_frist)
			SELECT e.id, l.id, CURRENT_DATE + 20 FROM e, l WHERE l.vorname = 'Ada';
		`);
	});
	test.afterAll(() => {
		seedSQL(`
			DELETE FROM ausleihen WHERE exemplar_id IN (SELECT id FROM buecher_exemplare WHERE barcode_id = '${BUCH}');
			DELETE FROM buecher_titel WHERE titel = 'E2E-Unbekannt ${s}';
			DELETE FROM leser WHERE barcode_id IN ('S-UNA-${s}', 'S-UNB-${s}', 'B${BUCH}00');
		`);
	});

	test('ein Scan meldet sich, und der nächste bucht', async ({ page }) => {
		const { feld, liste, meldung } = await anDerTheke(page);

		await scanneWieScanner(page, '9783161484100');

		await expect(meldung).toContainText('„9783161484100“ ist die ISBN vom Verlag.');
		await expect(feld).toHaveValue('');
		await expect(liste).toHaveCount(0);

		await scanneWieScanner(page, `S-UNB-${s}`);
		await expect(page.getByRole('heading', { name: new RegExp(`Bea.*${NAME}`) })).toBeVisible();
		await expect(meldung).toHaveCount(0);
	});

	test('ein getippter Name behält nach Enter seine Liste, und der nächste Scan ersetzt ihn', async ({
		page
	}) => {
		const { feld, liste, meldung } = await anDerTheke(page);

		await tippeVonHand(page, NAME);
		const antwort = page.waitForResponse('**/api/action');
		await page.keyboard.press('Enter');
		await antwort;

		await expect(liste.getByRole('option')).toHaveCount(2);
		await expect(feld).toHaveValue(NAME);
		await expect(meldung).toHaveCount(0);

		await scanneWieScanner(page, `S-UNB-${s}`);
		await expect(page.getByRole('heading', { name: new RegExp(`Bea.*${NAME}`) })).toBeVisible();
		await expect(feld).toHaveValue('');
		await expect(liste).toHaveCount(0);
	});

	test('eine getippte Buchnummer bucht das Buch, auch wenn sie in einem fremden Ausweis steht', async ({
		page
	}) => {
		const { liste } = await anDerTheke(page);
		expect(offeneAusleihen()).toBe('1');

		await tippeVonHand(page, BUCH);
		await expect(liste).toContainText(`Ausweis${s}`);
		await page.keyboard.press('Enter');

		await expect.poll(offeneAusleihen, { message: 'das Buch ist nicht zurückgebucht' }).toBe('0');
		await expect(page.getByRole('heading', { name: new RegExp(`Ada.*${NAME}`) })).toBeVisible();
	});

	test('eine getippte Nummer, die niemand trägt, öffnet den fremden Ausweis nicht, in dem sie steckt', async ({
		page
	}) => {
		const { feld, liste, meldung } = await anDerTheke(page);
		const teil = BUCH.slice(1, 8);

		await tippeVonHand(page, teil);
		await expect(liste).toContainText(`Ausweis${s}`);
		await page.keyboard.press('Enter');

		await expect(meldung).toContainText(`Nummer „${teil}“ wurde nicht gefunden`);
		await expect(feld).toHaveValue('');
		await expect(liste).toHaveCount(0);
		await expect(page.getByRole('heading', { name: new RegExp(`Ausweis${s}`) })).toHaveCount(0);
	});

	// Ein Name ist angetippt, dann kommt doch die Karte unter den Scanner. Hinge die Nummer am Text,
	// fände die Theke weder Ausweis noch Buch.
	test('ein Scan hinter angefangenem Text zählt: Der Ausweis öffnet, das Buch geht an den Leser', async ({
		page
	}) => {
		const { feld, meldung } = await anDerTheke(page);
		expect(offeneAusleihen()).toBe('0');
		for (const [anfang, nummer] of [
			['Zwi', `S-UNB-${s}`],
			['Unb', BUCH]
		]) {
			await tippeVonHand(page, anfang);
			// So lange braucht eine Hand mindestens von der Tastatur zum Scanner (scanErkennung.js, 300 ms).
			await page.waitForTimeout(400);
			await scanneWieScanner(page, nummer);
			await expect(page.getByRole('heading', { name: new RegExp(`Bea.*${NAME}`) })).toBeVisible();
			await expect(feld).toHaveValue('');
		}
		await expect.poll(offeneAusleihen, { message: 'das Buch ist nicht ausgeliehen' }).toBe('1');
		await expect(meldung).toHaveCount(0);
	});
});
