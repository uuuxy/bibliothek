import { test, expect } from '@playwright/test';
import { uiLogin, seedSQL, querySQL, gehZu, uniqueSuffix } from './helpers.js';

// Die eigene Signatur am Exemplar: Markierte Exemplare bekommen sie über „Signatur ändern“, Kopf und
// Karte nennen sie, und das Kästchen gibt ihnen die des Titels zurück. Wo sie überall gilt, prüfen
// die Go-Tests (internal/repository/exemplar_signatur_pg_test.go); hier steht der Weg durch den
// Browser bis in die Tabelle.

// Was ein Test anlegt, räumt er über die Kennung des Titels wieder ab.
/** @type {string[]} */
const angelegt = [];
test.afterEach(() => {
	for (const id of angelegt.splice(0)) seedSQL(`DELETE FROM buecher_titel WHERE id = '${id}';`);
});

/** @param {string} titel @param {string[]} barcodes */
function seedTitel(titel, barcodes) {
	const zeilen = barcodes
		.map((b) => `SELECT t.id, '${b}', CURRENT_DATE FROM t`)
		.join(' UNION ALL ');
	seedSQL(`
		WITH t AS (
			INSERT INTO buecher_titel (titel, autor, signatur) VALUES ('${titel}', 'Frisch, Max', 'Pa / Fri') RETURNING id
		)
		INSERT INTO buecher_exemplare (titel_id, barcode_id, erworben_am) ${zeilen};
	`);
	const id = querySQL(`SELECT titel_id FROM buecher_exemplare WHERE barcode_id = '${barcodes[0]}'`);
	angelegt.push(id);
	return id;
}

/** @param {string[]} barcodes */
const signaturenInDerTabelle = (barcodes) =>
	querySQL(`SELECT string_agg(coalesce(signatur, '-'), '|' ORDER BY barcode_id)
	          FROM buecher_exemplare WHERE barcode_id IN (${barcodes.map((b) => `'${b}'`).join(', ')})`);

test('Signatur: markierte Exemplare bekommen eine eigene und wieder die des Titels', async ({
	page
}) => {
	const s = uniqueSuffix();
	const barcodes = ['A', 'B', 'C'].map((x) => `B-SIG${s.slice(0, 6)}${x}`);
	const [, b, c] = barcodes;
	const titelID = seedTitel(`E2E-Signatur ${s}`, barcodes);

	await uiLogin(page);
	await gehZu(page, `/medienkatalog/buch/${titelID}`);
	await page.getByRole('tab', { name: /^Exemplare/ }).click();
	const karten = page.getByText('Signatur:', { exact: true });
	await expect(karten).toHaveCount(0);

	await page.getByRole('checkbox', { name: `Exemplar ${b} auswählen` }).check();
	await page.getByRole('checkbox', { name: `Exemplar ${c} auswählen` }).check();
	const leiste = page.getByRole('region', { name: 'Aktionen für die ausgewählten Exemplare' });
	const knoepfe = await leiste.getByRole('button').allTextContents();
	const knopf = (/** @type {string} */ name) => knoepfe.findIndex((t) => t.includes(name));
	expect(knopf('Signatur ändern'), 'vor „Standort ändern“').toBeLessThan(knopf('Standort ändern'));

	await leiste.getByRole('button', { name: 'Signatur ändern' }).click();
	const dialog = page.getByRole('dialog', { name: 'Signatur ändern' });
	await expect(dialog).toContainText('Gilt für 2 Exemplare');
	const feld = dialog.getByLabel('Signatur', { exact: true });
	await feld.fill('KS 11 / Fri');
	// Tab verlässt das Feld, bevor der Knopf gedrückt wird; ein offenes Menü läge über ihm.
	await feld.press('Tab');
	await dialog.getByRole('button', { name: 'Signatur ändern' }).click();

	await expect(dialog).toBeHidden();
	await expect.poll(() => signaturenInDerTabelle(barcodes)).toBe('-|KS 11 / Fri|KS 11 / Fri');
	await expect(page.getByText('KS 11 / Fri: 2 Exemplare · Pa / Fri: 1 Exemplar')).toBeVisible();
	await expect(karten).toHaveCount(2);
	await expect(page.getByText('Signatur: KS 11 / Fri', { exact: true }).first()).toBeVisible();

	// Das Kästchen gibt einem die Signatur des Titels zurück.
	await page.getByRole('checkbox', { name: `Exemplar ${b} auswählen` }).check();
	await leiste.getByRole('button', { name: 'Signatur ändern' }).click();
	await dialog.getByRole('checkbox', { name: 'Signatur des Titels nehmen: Pa / Fri' }).check();
	await dialog.getByRole('button', { name: 'Signatur ändern' }).click();

	await expect(dialog).toBeHidden();
	await expect.poll(() => signaturenInDerTabelle(barcodes)).toBe('-|-|KS 11 / Fri');
	await expect(karten).toHaveCount(1);
	expect(
		querySQL(`SELECT count(*) FROM audit_log WHERE kontext = 'Signatur geändert'
		            AND datensatz_id IN (SELECT id FROM buecher_exemplare WHERE barcode_id IN ('${b}', '${c}'))`)
	).toBe('3');
});
