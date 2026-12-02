// Den Warenkorb teilen alle, die bestellen dürfen (internal/api/bestellung/warenkorb.go,
// stores/warenkorb.svelte.js): Was ein Arbeitsplatz hineinlegt, ändert oder entfernt, steht ohne
// Neuladen am anderen, und nach dem Neuladen steht alles noch da. Belegt wird der ganze Weg: Tür,
// Signal und das Laden im anderen Fenster.
import { test, expect } from '@playwright/test';
import { uiLogin, seedBestellbedarf, querySQL } from './helpers.js';

/** @type {(() => void) | undefined} */
let aufraeumen;
test.afterEach(() => {
	aufraeumen?.();
	aufraeumen = undefined;
});

test('Zwei Fenster teilen den Warenkorb', async ({ browser }) => {
	aufraeumen = seedBestellbedarf(3);
	const a = await (await browser.newContext()).newPage();
	const b = await (await browser.newContext()).newPage();
	await uiLogin(a);
	await uiLogin(b);
	await a.goto('/bestellungen');
	await b.goto('/bestellungen');
	/** @param {import('@playwright/test').Page} seite @param {string} titel */
	const zeileIn = (seite, titel) =>
		seite
			.getByRole('region', { name: 'Bestellung Lernmittelfreiheit' })
			.getByRole('listitem')
			.filter({ hasText: titel });

	const knopf = a
		.getByRole('region', { name: 'Bestellbedarf' })
		.getByRole('button', { name: /^\d+ hinzufügen/ })
		.first();
	await knopf.waitFor({ timeout: 15_000 });
	// Der Name des Knopfs nennt den Titel in einem Text nur für den Screenreader (BedarfZeile).
	const name = ((await knopf.textContent()) || '').replace(/\s+/g, ' ');
	const menge = Number(/\d+/.exec(name)?.[0]);
	const titel = name.split(': ').slice(1).join(': ').trim();
	expect(titel).toMatch(/^LMF-E2E-Bedarf-/);
	await knopf.click();

	await expect(zeileIn(a, titel)).toHaveCount(1);
	await expect(zeileIn(b, titel)).toHaveCount(1, { timeout: 10_000 });

	// Die Menge steht zwischen „Menge verringern“ und „Menge erhöhen“ (WarenkorbPosition).
	/** @param {import('@playwright/test').Page} seite */
	const mengeIn = (seite) => zeileIn(seite, titel).locator('span.tabular-nums');
	await expect(mengeIn(b)).toHaveText(String(menge));
	await zeileIn(b, titel).getByRole('button', { name: 'Menge erhöhen' }).click();
	await expect(mengeIn(a)).toHaveText(String(menge + 1), { timeout: 10_000 });

	await a.reload();
	await expect(mengeIn(a)).toHaveText(String(menge + 1), { timeout: 15_000 });
	const titelSql = titel.replace(/'/g, "''");
	expect(
		querySQL(
			`SELECT w.menge FROM warenkorb w JOIN buecher_titel t ON t.id = w.titel_id WHERE t.titel = '${titelSql}'`
		)
	).toBe(String(menge + 1));

	await zeileIn(a, titel).getByRole('button', { name: 'Entfernen' }).click();
	await expect(zeileIn(b, titel)).toHaveCount(0, { timeout: 10_000 });
});
