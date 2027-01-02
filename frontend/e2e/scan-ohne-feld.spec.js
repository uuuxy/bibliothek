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

test('beim Bestellen geht der Scan in die Suche, nicht an „+“ und nicht in die Menge', async ({
	page
}) => {
	await uiLogin(page);
	const korb = await apiPost(page, '/api/warenkorb', {
		titel_id: titelId(ISBN_IM_KORB),
		menge: 1,
		mittel: 'land'
	});
	expect(korb.ok(), await korb.text()).toBeTruthy();
	const menge = () =>
		querySQL(`SELECT menge FROM warenkorb WHERE titel_id = '${titelId(ISBN_IM_KORB)}'`);

	await page.goto('/bestellungen');
	const zeile = page.getByRole('listitem').filter({ hasText: titel('im Korb') });
	await zeile.getByRole('button', { name: 'Menge erhöhen' }).click();
	await expect.poll(menge).toBe('2');

	const suche = page.getByRole('searchbox', { name: 'Titel suchen & hinzufügen' });
	await scanneWieScanner(page, ISBN_NAECHSTES);
	await expect(suche).toHaveValue(ISBN_NAECHSTES);
	const treffer = page.getByRole('button', { name: titel('das nächste') });
	await expect(treffer).toBeVisible();
	expect(menge(), 'das Enter hat „+“ nicht noch einmal gedrückt').toBe('2');

	await treffer.click();
	const anzahl = page.getByLabel('Menge', { exact: true });
	await anzahl.fill('30');
	await scanneWieScanner(page, ISBN_IM_KORB);
	await expect(suche).toHaveValue(ISBN_IM_KORB);
	await expect(anzahl).toHaveValue('30');
});
