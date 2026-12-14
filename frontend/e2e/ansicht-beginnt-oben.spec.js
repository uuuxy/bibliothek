// Der Hauptbereich bleibt beim Wechsel der Ansicht stehen. Ohne use:beginntOben und rollstandBehalten
// gäbe er der neuen Ansicht den Rollstand der alten: Wer unten in einer Liste klickt, sähe ihre
// Überschrift nicht. Die Kapitel der Hilfe prüft hilfe.spec.js, den Weg zurück in die Liste
// liste-steht-wieder-da.spec.js.
import { test, expect } from '@playwright/test';
import { uiLogin, menuepunkt, seedSQL, uniqueSuffix } from './helpers.js';

test.use({ viewport: { width: 1366, height: 600 } });

/** @param {import('@playwright/test').Page} page */
const bereich = (page) => page.locator('#hauptinhalt');
/** @param {import('@playwright/test').Page} page */
const rollstand = (page) => bereich(page).evaluate((m) => Math.round(m.scrollTop));
/** Rollt ans Ende und liefert, wie weit das war. @param {import('@playwright/test').Page} page */
const rolleAnsEnde = (page) =>
	bereich(page).evaluate((m) => {
		m.scrollTop = m.scrollHeight;
		return m.scrollTop;
	});

test('Einstellungen: Jede Kategorie beginnt oben', async ({ page }) => {
	await uiLogin(page);
	await page.goto('/einstellungen');
	const letzte = page
		.getByRole('navigation', { name: 'Einstellungs-Kategorien' })
		.getByRole('button')
		.last();
	await letzte.click({ trial: true });
	expect(await rollstand(page)).toBeGreaterThan(100);
	await letzte.click();
	await expect(page.locator('#hauptinhalt h2').first()).toBeInViewport();
	expect(await rollstand(page)).toBe(0);
});

test('Titel-Verwaltung: Die Maske eines Titels beginnt oben', async ({ page }) => {
	const s = uniqueSuffix();
	seedSQL(`WITH t AS (
			INSERT INTO buecher_titel (titel)
			SELECT 'Rollprobe ${s} ' || n FROM generate_series(1, 30) n RETURNING id
		)
		INSERT INTO buecher_exemplare (titel_id, barcode_id, ist_ausleihbar)
		SELECT id, 'B-RO${s}' || row_number() OVER (), true FROM t;`);
	try {
		await uiLogin(page);
		await menuepunkt(page, 'Medienkatalog').click();
		await page.getByRole('tab', { name: 'Titel-Verwaltung' }).click();
		await page.getByRole('searchbox').fill(`Rollprobe ${s}`);
		const zeilen = page.locator('#hauptinhalt tbody tr');
		await expect(zeilen).toHaveCount(30);
		const titel = zeilen.last().getByRole('button', { name: `Rollprobe ${s}` });
		await titel.click({ trial: true });
		expect(await rollstand(page)).toBeGreaterThan(400);
		await titel.click();
		await expect(page.getByRole('heading', { name: 'Titel bearbeiten' })).toBeVisible();
		await expect(page.getByRole('textbox', { name: 'ISBN' })).toBeInViewport();
		expect(await rollstand(page)).toBe(0);
	} finally {
		seedSQL(`DELETE FROM buecher_titel WHERE titel LIKE 'Rollprobe ${s} %';`);
	}
});

test('Seitenwechsel: Die nächste Seite beginnt oben', async ({ page }) => {
	await uiLogin(page);
	await page.goto('/einstellungen');
	await expect(page.getByRole('navigation', { name: 'Einstellungs-Kategorien' })).toBeVisible();
	expect(await rolleAnsEnde(page)).toBeGreaterThan(100);
	await menuepunkt(page, 'Druck-Center').click();
	await expect(page.getByRole('tab', { name: 'Buch-Etiketten' })).toBeInViewport();
	expect(await rollstand(page)).toBe(0);
});
