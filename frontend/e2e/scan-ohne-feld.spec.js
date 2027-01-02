import { test, expect } from '@playwright/test';
import { uiLogin, apiPost, seedSQL, querySQL, uniqueSuffix, scanneWieScanner } from './helpers.js';

// Der Scanner piept immer. Steht der Cursor in keinem Feld, verschwand der Scan ohne ein Wort, oder sein
// Enter drückte den zuletzt geklickten Knopf noch einmal: In der Akte der Leserdatei, die aussieht wie die
// der Ausleihe, war das Buch nicht ausgeliehen, im Warenkorb stand eins zu viel. Nur der Browser macht aus
// dem Enter auf einem Knopf einen Klick.

const s = uniqueSuffix().slice(-7).toUpperCase();
const ziffern = String(Date.now()).slice(-8);
const ISBN_IM_KORB = `97901${ziffern}`;
const ISBN_NAECHSTES = `97902${ziffern}`;
const titel = (/** @type {string} */ name) => `E2E-Ohnefeld ${name} ${s}`;
const titelId = (/** @type {string} */ isbn) =>
	querySQL(`SELECT id FROM buecher_titel WHERE isbn = '${isbn}'`);

test.beforeAll(() => {
	seedSQL(`
		INSERT INTO buecher_titel (titel, isbn) VALUES
			('${titel('im Korb')}', '${ISBN_IM_KORB}'), ('${titel('das nächste')}', '${ISBN_NAECHSTES}');
		INSERT INTO buecher_exemplare (titel_id, barcode_id)
			SELECT id, 'B-O${s}' FROM buecher_titel WHERE isbn = '${ISBN_IM_KORB}';
		INSERT INTO schueler (vorname, nachname, klasse, barcode_id, abgaenger_jahr, geburtsdatum)
			VALUES ('Ohnefeld${s}', 'E2E', '07G', 'A-O${s}', 2031, '2013-05-06');
	`);
});
test.afterAll(() => {
	seedSQL(`
		DELETE FROM warenkorb WHERE titel_id IN (SELECT id FROM buecher_titel WHERE titel LIKE 'E2E-Ohnefeld %${s}');
		DELETE FROM buecher_exemplare WHERE barcode_id = 'B-O${s}';
		DELETE FROM buecher_titel WHERE titel LIKE 'E2E-Ohnefeld %${s}';
		DELETE FROM leser WHERE vorname = 'Ohnefeld${s}';
	`);
});

test('in der Akte der Leserdatei sagt das Programm, dass der Scan nicht zählt', async ({
	page
}) => {
	await uiLogin(page);
	await page.goto('/schuelerdatei');
	await page.getByRole('searchbox', { name: 'Leser suchen' }).fill(`Ohnefeld${s}`);
	await page.getByText(`Ohnefeld${s}`).first().click();
	const schliessen = page.getByRole('button', { name: 'Akte schließen' });
	await expect(schliessen).toBeVisible();

	// Auf dem Knopf schlösse das Enter die Akte.
	await schliessen.focus();
	await scanneWieScanner(page, `B-O${s}`);
	await expect(
		page.getByText('Der Scan zählt nicht: Erst in ein Feld klicken oder zur „Ausleihe“ gehen')
	).toBeVisible();
	await expect(schliessen).toBeVisible();
	expect(
		querySQL(`SELECT count(*) FROM ausleihen a JOIN buecher_exemplare e ON e.id = a.exemplar_id
			WHERE e.barcode_id = 'B-O${s}'`)
	).toBe('0');
});

test('beim Bestellen legt ein Scan das Buch auf die Karte, statt „+“ zu drücken, und ein zweiter verdrängt es nicht', async ({
	page
}) => {
	// So antwortet die Tür auf ein Buch, das die Schule hat und die DNB kennt; der Stack fragte sonst die
	// echte DNB. Die Liste der Tür prüft internal/api/bestellung/bestellsuche_pg_test.go.
	await page.route('**/api/bestellungen/suche', (route) => {
		const isbn = route.request().postDataJSON().query;
		const name = isbn === ISBN_IM_KORB ? titel('im Korb') : titel('das nächste');
		const vonDNB = { titel: name, autor: '', isbn, source: 'dnb', is_duplicate: true };
		const imKatalog = { ...vonDNB, id: titelId(isbn), source: 'local', is_duplicate: false };
		return route.fulfill({ json: [imKatalog, vonDNB] });
	});
	await uiLogin(page);
	const korb = await apiPost(page, '/api/warenkorb', {
		titel_id: titelId(ISBN_IM_KORB),
		menge: 1,
		mittel: 'land'
	});
	expect(korb.ok(), await korb.text()).toBeTruthy();
	const imWarenkorb = (/** @type {string} */ isbn) =>
		querySQL(`SELECT menge FROM warenkorb WHERE titel_id = '${titelId(isbn)}'`);

	await page.goto('/bestellungen');
	const zeile = page.getByRole('listitem').filter({ hasText: titel('im Korb') });
	await zeile.getByRole('button', { name: 'Menge erhöhen' }).click();
	await expect.poll(() => imWarenkorb(ISBN_IM_KORB)).toBe('2');

	await scanneWieScanner(page, ISBN_NAECHSTES);
	const anzahl = page.getByLabel('Menge', { exact: true });
	await expect(anzahl).toHaveValue('1');
	await expect(page.getByText(titel('das nächste'))).toBeVisible();
	expect(imWarenkorb(ISBN_IM_KORB), 'das Enter hat „+“ nicht noch einmal gedrückt').toBe('2');

	await anzahl.fill('30');
	await scanneWieScanner(page, ISBN_IM_KORB);
	await expect(
		page.getByText('Der Scan zählt nicht: Erst „In den Warenkorb“ oder „Abbrechen“ wählen')
	).toBeVisible();
	await expect(anzahl).toHaveValue('30');

	await page.getByRole('button', { name: 'In den Warenkorb' }).click();
	await expect.poll(() => imWarenkorb(ISBN_NAECHSTES)).toBe('30');
	await expect(anzahl).toHaveCount(0);

	// Der Fokus stand auf dem Knopf, den es nicht mehr gibt: Auch dann zählt der nächste Scan.
	await scanneWieScanner(page, ISBN_IM_KORB);
	await expect(anzahl).toHaveValue('1');
});
