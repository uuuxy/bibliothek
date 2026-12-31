import { test, expect } from '@playwright/test';
import {
	uiLogin,
	gehZu,
	querySQL,
	seedSQL,
	uniqueSuffix,
	scanneWieScanner,
	altsoftwareEtikett
} from './helpers.js';

/**
 * Ein Buch aus der bisherigen Bibliothekssoftware: Auf seinem Etikett ist eine kurze Nummer gedruckt, der Strichcode
 * darunter hat dreizehn Ziffern. Gescannt bucht es wie immer. Getippt zeigt die Theke das Buch zur Auswahl und bucht
 * erst, wenn es gewählt ist; Katalog und Theken-Auskunft finden es gleich.
 */
const s = uniqueSuffix();
// Sechsstellig: Mehr Ziffern stehen auf keinem alten Etikett (aufgedruckteNummer).
const NUMMER = `1${String(Date.now()).slice(-5)}`;
const STRICHCODE = altsoftwareEtikett(NUMMER);
const TITEL = `E2E-Altes-Etikett ${s}`;
const AUSWEIS = `S-ALT-${s}`;

/** @param {import('@playwright/test').Page} page @param {string} text */
const tippeVonHand = (page, text) => page.keyboard.type(text, { delay: 90 });

/** Wie oft das Buch verliehen und wie oft es zurückgegeben ist. */
const buchungen = () =>
	querySQL(
		`SELECT count(*) || '/' || count(a.rueckgabe_am) FROM ausleihen a
		 JOIN buecher_exemplare e ON e.id = a.exemplar_id WHERE e.barcode_id = '${STRICHCODE}';`
	);

test.describe.serial('Ein altes Etikett, von dem nur die gedruckte Nummer zu lesen ist', () => {
	test.beforeAll(() => {
		seedSQL(`
			INSERT INTO schueler (barcode_id, vorname, nachname, klasse, abgaenger_jahr)
			VALUES ('${AUSWEIS}', 'Ada', 'Etikett${s}', '08a', EXTRACT(YEAR FROM CURRENT_DATE)::int + 3);
			WITH t AS (INSERT INTO buecher_titel (titel, autor) VALUES ('${TITEL}', 'E2E') RETURNING id)
			INSERT INTO buecher_exemplare (titel_id, barcode_id) SELECT id, '${STRICHCODE}' FROM t;
		`);
	});
	test.afterAll(() => {
		seedSQL(`
			DELETE FROM ausleihen WHERE exemplar_id IN (SELECT id FROM buecher_exemplare WHERE barcode_id = '${STRICHCODE}');
			DELETE FROM buecher_titel WHERE titel = '${TITEL}';
			DELETE FROM leser WHERE barcode_id = '${AUSWEIS}';
		`);
	});

	test('Theke: getippt steht das Buch zur Auswahl, gewählt ist es gebucht wie gescannt', async ({
		page
	}) => {
		await uiLogin(page);
		const feld = page.locator('#omnibox-input');
		// Oben in der Liste: Pfeil und Enter nehmen den ersten Treffer. Andere Tests können dieselben Ziffern tragen.
		const buch = page.locator('#omnibox-dropdown').getByRole('option', { name: TITEL });
		const erster = page.locator('#omnibox-dropdown').getByRole('option').first();
		await expect(feld).toBeFocused();
		await scanneWieScanner(page, AUSWEIS);
		await expect(page.getByRole('heading', { name: new RegExp(`Etikett${s}`) })).toBeVisible();

		// Enter allein bucht nichts: „1984“ kann auch ein Titel sein.
		await tippeVonHand(page, NUMMER);
		await expect(erster).toHaveAccessibleName(
			`Exemplar: ${TITEL} von E2E, Signatur keine, Barcode ${NUMMER}`
		);
		const antwort = page.waitForResponse('**/api/action');
		await page.keyboard.press('Enter');
		await antwort;
		await expect(feld).toHaveValue(NUMMER);
		await expect(buch).toHaveCount(1);
		expect(buchungen()).toBe('0/0');

		// Mit der Tastatur gewählt: ausgeliehen, und die Akte nennt die gedruckte Nummer.
		await page.keyboard.press('ArrowDown');
		await page.keyboard.press('Enter');
		await expect.poll(buchungen).toBe('1/0');
		await expect(buch).toHaveCount(0);
		await expect(feld).toHaveValue('');
		await expect(feld).toBeFocused();
		await expect(page.getByRole('row', { name: new RegExp(TITEL) })).toContainText(NUMMER);
		await expect(page.getByText(STRICHCODE)).toHaveCount(0);

		// Mit der Maus gewählt: zurückgegeben. Der nächste Scan landet ohne Klick im Feld. Vor ihm muss die
		// Antwort dastehen, gebucht ist früher: Bis dahin fällt dieselbe Nummer als Doppelscan weg.
		const steht = (/** @type {string} */ text) => expect(page.getByText(text)).toBeVisible();
		await tippeVonHand(page, NUMMER);
		await buch.click();
		await steht(`„${TITEL}“ erfolgreich zurückgegeben`);
		expect(buchungen()).toBe('1/1');
		await expect(feld).toBeFocused();
		await scanneWieScanner(page, STRICHCODE);
		await steht(`„${TITEL}“ ausgeliehen an Ada`);
		expect(buchungen()).toBe('2/1');
		await scanneWieScanner(page, STRICHCODE);
		await expect.poll(buchungen).toBe('2/2');
	});

	test('Medienkatalog: die getippte Nummer zeigt den Titel', async ({ page }) => {
		await uiLogin(page);
		await gehZu(page, '/medienkatalog');
		await expect(page.locator('#katalog-suchfeld')).toBeFocused();

		await tippeVonHand(page, NUMMER);

		await expect(page.getByText(`Exemplar ${NUMMER} gehört zu „${TITEL}“`)).toBeVisible();
		await expect(page.getByRole('button', { name: TITEL, exact: true })).toBeVisible();
	});

	test('Theken-Auskunft: die getippte Nummer nennt das Buch und seine Ausleihen', async ({
		page
	}) => {
		await uiLogin(page);
		await gehZu(page, '/system-logs');
		await page.getByRole('tab', { name: 'Theken-Auskunft' }).click();

		await page.getByLabel('Buch-Barcode').fill(NUMMER);
		await page.getByRole('button', { name: 'Nachschlagen' }).click();

		await expect(page.getByText(TITEL)).toBeVisible();
		await expect(page.getByText('Im Bestand')).toBeVisible();
		await expect(page.getByRole('row', { name: new RegExp(`Etikett${s}`) })).toHaveCount(4);
	});
});
