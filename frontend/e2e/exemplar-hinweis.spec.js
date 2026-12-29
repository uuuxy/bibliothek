import { test, expect } from '@playwright/test';
import {
	uiLogin,
	apiPost,
	seedSQL,
	querySQL,
	gehZu,
	uniqueSuffix,
	scanneWieScanner
} from './helpers.js';

// Der Hinweis beim Scannen („1 CD hinten im Buch“): Die Titelmaske setzt ihn für alle Exemplare, die
// Buchakte für eines, und die Theke zeigt ihn bei Ausleihe und Rückgabe. Regeln und Grenzen prüfen die
// Go-Tests (internal/api/katalog/exemplar_hinweis_pg_test.go, titel_exemplartexte_pg_test.go); hier
// steht der Weg durch den Browser.

/** @type {string[]} */
const angelegt = [];
test.afterEach(() => {
	for (const titel of angelegt.splice(0))
		seedSQL(`
			DELETE FROM ausleihen WHERE exemplar_id IN (
				SELECT e.id FROM buecher_exemplare e JOIN buecher_titel t ON t.id = e.titel_id WHERE t.titel = '${titel}');
			DELETE FROM buecher_titel WHERE titel = '${titel}';`);
});

/** Ein Lernmittel mit zwei Exemplaren. @param {string} hinweis am ersten Exemplar, leer ohne */
function seedBuch(hinweis = '') {
	const s = uniqueSuffix().toUpperCase().slice(0, 7);
	const buch = { titel: `E2E-Hinweis ${s}`, a: `B-HIA${s}`, b: `B-HIB${s}`, s };
	angelegt.push(buch.titel);
	seedSQL(`
		WITH t AS (
			INSERT INTO buecher_titel (titel, autor, signatur, ist_lernmittel)
			VALUES ('${buch.titel}', 'Beyer', 'LMF Eng 8', true) RETURNING id
		)
		INSERT INTO buecher_exemplare (titel_id, barcode_id, erworben_am, hinweis)
		SELECT id, '${buch.a}', CURRENT_DATE, NULLIF('${hinweis}', '') FROM t
		UNION ALL SELECT id, '${buch.b}', CURRENT_DATE, NULL FROM t;`);
	return buch;
}

/** Die Hinweise der beiden Exemplare. @param {{ a: string, b: string }} buch */
const inDerTabelle = ({ a, b }) =>
	querySQL(`SELECT string_agg(coalesce(hinweis, '-'), '|' ORDER BY barcode_id)
	          FROM buecher_exemplare WHERE barcode_id IN ('${a}', '${b}')`);

test('Hinweis: die Titelmaske setzt ihn für alle Exemplare, die Buchakte ändert eines', async ({
	page
}) => {
	const buch = seedBuch();
	await uiLogin(page);
	await page.goto('/medienkatalog');

	const oeffneMaske = async () => {
		await page.getByRole('tab', { name: 'Titel-Verwaltung' }).click();
		await page.getByRole('searchbox', { name: 'Titel durchsuchen' }).fill(buch.titel);
		await page.getByText(buch.titel).first().click();
		await expect(page.getByRole('heading', { name: 'Titel bearbeiten' })).toBeVisible();
	};
	await oeffneMaske();
	const feld = page.locator('#buch-hinweis');
	await expect(
		page.getByText('Gilt für alle Exemplare und erscheint an der Theke, sobald eines gescannt wird')
	).toBeVisible();
	await feld.fill('1 CD hinten im Buch');
	await page.getByRole('button', { name: 'Speichern' }).click();
	await expect.poll(() => inDerTabelle(buch)).toBe('1 CD hinten im Buch|1 CD hinten im Buch');

	const id = querySQL(`SELECT titel_id FROM buecher_exemplare WHERE barcode_id = '${buch.a}'`);
	await gehZu(page, `/medienkatalog/buch/${id}`);
	await page.getByRole('tab', { name: /^Exemplare/ }).click();
	await expect(page.getByText('Hinweis: 1 CD hinten im Buch', { exact: true })).toHaveCount(2);
	await page.getByRole('button', { name: 'Status ändern' }).first().click();
	const imDialog = page.getByLabel('Hinweis beim Scannen');
	await expect(imDialog).toHaveValue('1 CD hinten im Buch');
	await imDialog.fill('CD fehlt');
	await imDialog.press('Enter');
	await expect(page.getByText('Hinweis: CD fehlt', { exact: true })).toBeVisible();
	await expect(page.getByText('Hinweis: 1 CD hinten im Buch', { exact: true })).toHaveCount(1);

	// Die Exemplare tragen jetzt Verschiedenes: Das Feld öffnet leer und nennt die Aufteilung.
	await gehZu(page, '/medienkatalog');
	await oeffneMaske();
	await expect(feld).toHaveValue('');
	await expect(page.getByText(/^Verschieden: .*CD fehlt: 1.Exemplar/)).toBeVisible();
});

test('Hinweis: die Theke zeigt ihn bei Ausleihe, Rückgabe und Schnellrückgabe', async ({
	page
}) => {
	const buch = seedBuch('1 CD hinten im Buch');
	// Auch die Meldung unten ist ein „status“ und nennt den Titel; den Hinweis nennt nur die Zeile.
	const zeile = page.getByRole('status').filter({ hasText: '1 CD hinten im Buch' });
	const satz = `„${buch.titel}“: 1 CD hinten im Buch`;
	await uiLogin(page);
	const ausweis = `S-HIN${buch.s}`;
	const leser = await apiPost(page, '/api/schueler', {
		geburtsdatum: '2012-06-15',
		vorname: 'Emma',
		nachname: `Hinweis-${buch.s}`,
		klasse: '08B',
		barcode_id: ausweis
	});
	expect(leser.ok(), `Schüler-Seeding: ${leser.status()}`).toBeTruthy();
	const offen = (/** @type {string} */ nummer) =>
		querySQL(`SELECT count(*) FROM ausleihen a JOIN buecher_exemplare e ON e.id = a.exemplar_id
		          WHERE e.barcode_id = '${nummer}' AND a.rueckgabe_am IS NULL`);

	await expect(page.getByPlaceholder(/scannen/i).first()).toBeVisible();
	await scanneWieScanner(page, ausweis);
	const name = page.getByRole('heading', { name: new RegExp(`Emma.*Hinweis-${buch.s}`) });
	await expect(name).toBeVisible();
	await scanneWieScanner(page, buch.a);
	await expect(zeile).toHaveText(satz);
	// Vor dem nächsten Scan muss die Antwort dastehen, gebucht ist früher: Nach „jetzt zweimal“ bucht
	// die Theke keinen wartenden Scan, und dieselbe Nummer fällt bis zur Antwort als Doppelscan weg.
	const steht = (/** @type {string} */ text) => expect(page.getByText(text)).toBeVisible();
	// Das zweite Buch geht ohne Zutun hinaus, die Zeile bleibt.
	await scanneWieScanner(page, buch.b);
	await steht(`Emma hat „${buch.titel}“ jetzt zweimal`);
	expect(offen(buch.b)).toBe('1');
	await expect(zeile).toHaveText(satz);

	await scanneWieScanner(page, buch.a);
	await steht(`„${buch.titel}“ erfolgreich zurückgegeben`);
	expect(offen(buch.a)).toBe('0');
	await expect(zeile).toHaveText(satz);
	await expect(page.getByText('jetzt zweimal'), 'Emma hat nur noch eines').toHaveCount(0);
	await scanneWieScanner(page, buch.a);
	await steht(`„${buch.titel}“ ausgeliehen an Emma`);
	expect(offen(buch.a)).toBe('1');

	await page.keyboard.press('Escape');
	await expect(name).toBeHidden();
	await expect(zeile).toHaveCount(0);
	await page.getByRole('button', { name: 'Schnellrückgabe' }).click();
	await scanneWieScanner(page, buch.a);
	await expect(zeile).toHaveText(satz);
	await expect(name).toBeHidden();
	await scanneWieScanner(page, buch.b);
	await expect.poll(() => offen(buch.b)).toBe('0');
	await expect(zeile).toHaveCount(0);
});
