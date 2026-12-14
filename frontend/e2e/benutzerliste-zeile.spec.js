import { test, expect } from '@playwright/test';
import { uiLogin, gehZu, seedSQL, uniqueSuffix } from './helpers.js';

// In der Benutzerliste brachen „Bearbeiten" und „Löschen" untereinander um und die
// Ausweisnummer hinter dem Bindestrich, sobald Name oder Adresse lang waren. Die festen Teile
// der Zeile brechen nicht um; nachgeben dürfen Name und Adresse. Gemessen wird im Browser,
// weil nur dort entschieden ist, wie breit eine Spalte wird.
test('Benutzerliste: Knöpfe nebeneinander, Ausweisnummer in einer Zeile', async ({ page }) => {
	await page.setViewportSize({ width: 1024, height: 900 });
	await uiLogin(page);
	await gehZu(page, '/berechtigungen');
	const tabelle = page.getByRole('table', { name: 'Benutzerkonten' });
	await expect(tabelle).toBeVisible();

	const befund = await tabelle.locator('tbody tr').evaluateAll((zeilen) => {
		/** @type {string[]} */
		const gestapelt = [];
		/** @type {string[]} */
		const nummerGebrochen = [];
		// Die Spalte über ihre Überschrift, damit eine neue Spalte davor die Messung nicht verschiebt.
		const kopf = [...(zeilen[0]?.closest('table')?.querySelectorAll('thead th') ?? [])];
		const nummerSpalte = kopf.findIndex((th) => th.textContent?.trim() === 'Ausweisnummer');
		for (const zeile of zeilen) {
			const name = zeile.children[0]?.textContent?.trim() ?? '';
			const knoepfe = [...zeile.querySelectorAll('button')].map((k) => k.getBoundingClientRect());
			if (knoepfe.length !== 2 || Math.abs(knoepfe[0].top - knoepfe[1].top) > 2)
				gestapelt.push(name);
			const nummer = zeile.children[nummerSpalte]?.firstElementChild;
			if (!nummer || nummer.getClientRects().length !== 1) nummerGebrochen.push(name);
		}
		return { zeilen: zeilen.length, gestapelt, nummerGebrochen };
	});

	expect(befund.zeilen, 'die Liste ist leer, es wurde nichts gemessen').toBeGreaterThan(0);
	expect(befund.gestapelt, 'Zeilen, in denen die Knöpfe untereinander stehen').toEqual([]);
	expect(befund.nummerGebrochen, 'Zeilen, in denen die Ausweisnummer umbricht').toEqual([]);
});

// „Zugang beantragt“ ist der breiteste Status. Kommt ein langer Nachname dazu, gibt er nach, notfalls
// mitten im Wort, und „Löschen“ bleibt im Fenster.
test('Benutzerliste: ein langer Name schiebt die Knöpfe nicht hinaus', async ({ page }) => {
	const email = `e2e-lang-${uniqueSuffix()}@example.invalid`;
	seedSQL(`INSERT INTO benutzer (vorname, nachname, email, rolle, aktiv, zugang_beantragt_am)
		VALUES ('Probe', 'Langername${'n'.repeat(20)}', '${email}', 'kollegium', false, now())`);
	try {
		await page.setViewportSize({ width: 1280, height: 900 });
		await uiLogin(page);
		await gehZu(page, '/berechtigungen');
		const tabelle = page.getByRole('table', { name: 'Benutzerkonten' });
		await expect(tabelle.getByRole('row').filter({ hasText: email })).toBeVisible();
		expect(
			await tabelle.evaluate(({ parentElement: rahmen }) =>
				rahmen ? rahmen.scrollWidth - rahmen.clientWidth : NaN
			),
			'so viele Pixel ragt die Tabelle über ihren Rahmen'
		).toBe(0);
	} finally {
		seedSQL(`DELETE FROM benutzer WHERE email = '${email}'`);
	}
});
