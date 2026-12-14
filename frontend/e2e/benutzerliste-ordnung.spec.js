import { test, expect } from '@playwright/test';
import { uiLogin, seedSQL, uniqueSuffix, gehZu } from './helpers.js';

// Wer alle Konten durchgeht, ändert und löscht weit unten in der Liste. Wo die Seite danach steht,
// entscheidet erst der Browser: Nähme sich die Liste beim Neuladen weg, gäbe es nichts mehr zu
// rollen, und die Seite begänne wieder oben.
const s = uniqueSuffix();
const ANZAHL = 40;

test.beforeEach(() => {
	// Rückwärts angelegt, damit nur die Ordnung des Servers sie in die Reihe bringt.
	seedSQL(`
		INSERT INTO benutzer (vorname, nachname, email, rolle, aktiv)
		SELECT 'Probe', 'Zz${s} ' || to_char(n, 'FM00'), 'e2e-ordnung-${s}-' || n || '@example.invalid',
		       (CASE WHEN n % 2 = 0 THEN 'helfer' ELSE 'mitarbeiter' END)::benutzer_rolle, n <> 7
		FROM generate_series(${ANZAHL}, 1, -1) n;
	`);
});
test.afterEach(() => {
	seedSQL(`DELETE FROM benutzer WHERE email LIKE 'e2e-ordnung-${s}-%';`);
});

test('Benutzerliste: ein Spaltenkopf ordnet, und nach Speichern und Löschen bleibt die Stelle', async ({
	page
}) => {
	await uiLogin(page);
	await gehZu(page, '/berechtigungen');
	const tabelle = page.getByRole('table', { name: 'Benutzerkonten' });
	const zeilen = tabelle.getByRole('row').filter({ hasText: `Zz${s}` });
	await expect(zeilen).toHaveCount(ANZAHL);
	const nummern = async () =>
		(await zeilen.locator('td:first-child').allInnerTexts()).map((name) => Number(name.slice(-2)));
	const alle = Array.from({ length: ANZAHL }, (_, i) => i + 1);

	// Der Pfeil am Kopf „Name“ sagt die Ordnung, in der die Liste kommt.
	await expect(tabelle.getByRole('columnheader', { name: /^Nach Name/ })).toHaveAttribute(
		'aria-sort',
		'ascending'
	);
	expect(await nummern()).toEqual(alle);
	await page.getByRole('button', { name: 'Nach Rolle sortieren' }).click();
	expect(await nummern()).toEqual([
		...alle.filter((n) => n % 2 === 0),
		...alle.filter((n) => n % 2 === 1)
	]);
	await page.getByRole('button', { name: 'Nach Status sortieren' }).click();
	expect((await nummern()).at(-1)).toBe(7);
	await page.getByRole('button', { name: 'Nach Name sortieren' }).click();

	const seite = page.locator('#hauptinhalt');
	const stelle = () => seite.evaluate((el) => Math.round(el.scrollTop));
	const knopf = (/** @type {string} */ name) => page.getByRole('button', { name, exact: true });

	await knopf(`Probe Zz${s} 35 bearbeiten`).scrollIntoViewIfNeeded();
	const vorher = await stelle();
	expect(vorher, 'die Liste ist zu kurz, es wurde nichts gemessen').toBeGreaterThan(800);
	await knopf(`Probe Zz${s} 35 bearbeiten`).click();
	await page.getByLabel('Vorname').fill('Neu');
	await page.getByRole('button', { name: 'Speichern' }).click();
	await expect(knopf(`Neu Zz${s} 35 bearbeiten`)).toBeVisible();
	expect(await stelle(), 'nach dem Speichern').toBe(vorher);
	await expect(knopf(`Neu Zz${s} 35 bearbeiten`)).toBeFocused();

	await knopf(`Probe Zz${s} 34 löschen`).click();
	await page.getByRole('dialog').getByRole('button', { name: 'Löschen' }).click();
	await expect(zeilen).toHaveCount(ANZAHL - 1);
	// Der Fokus der gelöschten Zeile steht am Anfang des Inhalts, die Seite rollt nicht dorthin.
	await expect(seite).toBeFocused();
	expect(await stelle(), 'nach dem Löschen').toBe(vorher);
});
