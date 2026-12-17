import { test, expect } from '@playwright/test';
import { uiLogin, seedSQL, oeffneSystematik, uniqueSuffix } from './helpers.js';

// Die Schlagwort-Pflege ist gekappt und ordnet am Server. Jeder Kopf schickt einen Namen, den die
// Tür kennt: Ein unbekannter wäre ein 400, und statt der Liste stünde ein Ladefehler da.

/**
 * Klickt den Kopf und wartet auf die Antwort zu genau dieser Spalte.
 * @param {import('@playwright/test').Page} page
 * @param {import('@playwright/test').Locator} knopf
 * @param {string} spalte der Name, den die Seite dem Server schickt
 */
async function sortiere(page, knopf, spalte) {
	const antwort = page.waitForResponse((r) => r.url().includes(`sortierung=${spalte}&`));
	await knopf.click();
	expect((await antwort).status(), `Antwort für „${spalte}“`).toBe(200);
}

test('Schlagwort-Pflege: jeder Kopf ordnet am Server, ein zweiter Klick dreht um', async ({
	page
}) => {
	const s = uniqueSuffix().slice(-8);
	const wort = (/** @type {string} */ n) => `Ordnung ${n} ${s}`;
	// „eins“ trägt keinen Titel, „drei“ einen, „zwei“ beide.
	seedSQL(`
		WITH t AS (INSERT INTO buecher_titel (titel) VALUES ('E2E-Ord-T1-${s}'), ('E2E-Ord-T2-${s}')
		           RETURNING id, titel),
		     w AS (INSERT INTO schlagworte (wort)
		           VALUES ('${wort('eins')}'), ('${wort('zwei')}'), ('${wort('drei')}') RETURNING id, wort)
		INSERT INTO titel_schlagworte (titel_id, schlagwort_id)
		SELECT t.id, w.id FROM t, w
		WHERE w.wort = '${wort('zwei')}' OR (w.wort = '${wort('drei')}' AND t.titel = 'E2E-Ord-T1-${s}');
	`);
	const woerter = page
		.getByRole('table', { name: 'Schlagworte mit Titelzahl, Filter und Aktionen' })
		.getByRole('row')
		.locator('td:nth-child(2) > div:first-child');
	try {
		await uiLogin(page);
		await oeffneSystematik(page, 'Schlagworte');
		await page.getByRole('searchbox', { name: 'Schlagwort suchen' }).fill(s);
		await expect(woerter).toHaveText([wort('drei'), wort('eins'), wort('zwei')]);

		await sortiere(
			page,
			page.getByRole('button', { name: 'Nach Filter im Portal sortieren' }),
			'filter'
		);
		await expect(woerter).toHaveCount(3);
		await sortiere(page, page.getByRole('button', { name: 'Nach Titel sortieren' }), 'titel');
		await expect(woerter).toHaveText([wort('eins'), wort('drei'), wort('zwei')]);
		await sortiere(
			page,
			page.getByRole('button', { name: 'Nach Titel absteigend sortieren' }),
			'titel'
		);
		await expect(woerter).toHaveText([wort('zwei'), wort('drei'), wort('eins')]);
		await sortiere(page, page.getByRole('button', { name: 'Nach Schlagwort sortieren' }), 'wort');
		await expect(woerter).toHaveText([wort('drei'), wort('eins'), wort('zwei')]);
	} finally {
		seedSQL(`
			DELETE FROM schlagworte WHERE wort LIKE 'Ordnung % ${s}';
			DELETE FROM buecher_titel WHERE titel LIKE 'E2E-Ord-T%-${s}';
		`);
	}
});
