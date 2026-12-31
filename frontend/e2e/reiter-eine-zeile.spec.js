import { test, expect } from '@playwright/test';
import { uiLogin, navigationSteht, menuepunkt } from './helpers.js';

// Reicht die Breite nicht, rollt die Reiterleiste; sie bricht nicht in eine zweite Zeile um. Gemessen
// wird die längste, „Mein Portal“ mit fünf Reitern. Einzeilig ist ein Reiter 32–33 px hoch, mit einem
// Umbruch im Wort 52 px; die Schwelle liegt bei 45.
//
// Alle Reiter in einem Zug gemessen: Einzeln nacheinander konnten die ersten vor und die
// letzten nach einer Verschiebung der Seite darüber gemessen werden.
async function misstEineZeile(page, name) {
	const leiste = page.getByRole('tablist', { name });
	await expect(leiste).toBeVisible();
	const boxen = await leiste.evaluate((el) =>
		[...el.querySelectorAll('[role="tab"]')].map((t) => {
			const r = t.getBoundingClientRect();
			return { y: Math.round(r.y), h: Math.round(r.height) };
		})
	);
	expect(boxen.length, 'Reiterzahl').toBeGreaterThanOrEqual(5);

	const kanten = boxen.map((b) => b.y);
	const hoehen = boxen.map((b) => b.h);
	expect(new Set(kanten).size, `Reiter-Oberkanten: ${kanten.join(', ')}`).toBe(1);
	for (const h of hoehen) {
		expect(h, `Reiterhöhen: ${hoehen.join(', ')} — >45 heißt interner Umbruch`).toBeLessThan(45);
	}
}

test('Reiter: eine Zeile bei 1280 px', async ({ page }) => {
	await page.setViewportSize({ width: 1280, height: 800 });
	await uiLogin(page);
	await menuepunkt(page, 'Mein Portal').click();
	await misstEineZeile(page, 'Portal-Bereiche');
});

test('Reiter: eine Zeile auch bei 860 px — rollen statt umbrechen', async ({ page }) => {
	await page.setViewportSize({ width: 860, height: 800 });
	await uiLogin(page);
	// Bei dieser Breite beginnt die Navigation eingeklappt. Gemessen wird der enge Fall: mit
	// ausgeklappter Navigation.
	await page.getByRole('button', { name: 'Navigation ausklappen' }).click();
	await navigationSteht(page, 'ausgeklappt');
	await menuepunkt(page, 'Mein Portal').click();
	await misstEineZeile(page, 'Portal-Bereiche');
	const leiste = page.getByRole('tablist', { name: 'Portal-Bereiche' });
	expect(
		await leiste.evaluate((el) => el.scrollWidth - el.clientWidth),
		'Die Leiste ist breiter als ihr Platz, sonst misst der Fall nichts'
	).toBeGreaterThan(0);
});

// Die M3-Masse des Reiter-Bauteils, im Browser gemessen statt am Klassennamen gelesen.
//
// Anlass (04.09.2026): Beim Umbau der Bestell-Leiste vom Handbau auf ui/Reiter.svelte
// FIEL das Schriftgewicht von 500 auf 400 — das gemeinsame Bauteil war leichter als die
// Kopien, die es ersetzen soll. Aufgefallen ist das erst beim Nachmessen: Die Klasse
// heisst `font-medium`, und wer den Namen liest, denkt an M3s `weight-medium`. In diesem
// Haus zeigt sie aber auf 400, weil theme-mass.css die Skala umbiegt (medium→400,
// semibold/bold→500). Ein Klassen-Grep hätte hier das Gegenteil bestätigt.
//
// Soll aus der M3-Token-Spezifikation (material-web v0.192):
//   primary-navigation-tab   label = title-small → weight-medium (500), 14 px
//                            active-indicator-height 3px, shape (3px 3px 0 0)
test('Reiter tragen die M3-Masse: Label 500/14px, Indikator 3 px oben gerundet', async ({
	page
}) => {
	await uiLogin(page);
	await menuepunkt(page, 'Bestellungen').click();
	const leiste = page.getByRole('tablist', { name: 'Bereiche des Bestellwesens' });
	await expect(leiste).toBeVisible();

	const gemessen = await leiste.evaluate((el) => {
		const tabs = [...el.querySelectorAll('[role="tab"]')];
		const aktiv = tabs.find((t) => t.getAttribute('aria-selected') === 'true');
		const ind = aktiv?.querySelector('span[class*="absolute"]');
		return {
			gewichte: [...new Set(tabs.map((t) => getComputedStyle(t).fontWeight))],
			groessen: [...new Set(tabs.map((t) => getComputedStyle(t).fontSize))],
			indHoehe: ind ? getComputedStyle(ind).height : null,
			indRadius: ind ? getComputedStyle(ind).borderTopLeftRadius : null
		};
	});

	expect(
		gemessen.gewichte,
		`Reiter-Gewichte: ${gemessen.gewichte.join(', ')} — M3 title-small ist 500`
	).toEqual(['500']);
	expect(gemessen.groessen, `Reiter-Groessen: ${gemessen.groessen.join(', ')}`).toEqual(['14px']);
	expect(gemessen.indHoehe, 'Indikatorhöhe — M3 primary-navigation-tab: 3px').toBe('3px');
	expect(
		gemessen.indRadius,
		'Indikator oben gerundet (3px), nicht voll gerundet — M3 shape (3px 3px 0 0)'
	).toBe('3px');
});
