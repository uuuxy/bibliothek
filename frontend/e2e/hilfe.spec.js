// Die Hilfe am laufenden Programm: Sie öffnet von der Theke aus, ohne das Konto zu verlieren, zeigt
// jedes Bild und ist auch ohne Netz zu lesen. Was sie je Recht zeigt und findet, prüft Vitest.
import { test, expect } from '@playwright/test';
import { uiLogin, apiPost, uniqueSuffix, menuepunkt, scanneWieScanner } from './helpers.js';

const kapitel = (/** @type {import('@playwright/test').Page} */ page) =>
	page.getByRole('navigation', { name: 'Kapitel der Hilfe' });
const ueberschrift = (/** @type {import('@playwright/test').Page} */ page) =>
	page.locator('#hauptinhalt h2').first();

test('Von der Theke in die Hilfe und zurück: Das Konto des Lesers ist noch da', async ({
	page
}) => {
	await uiLogin(page);
	const suffix = uniqueSuffix();
	const res = await apiPost(page, '/api/schueler', {
		geburtsdatum: '2012-06-15',
		vorname: 'E2E',
		nachname: `Hilfe-${suffix}`,
		klasse: '7A',
		barcode_id: `S-${suffix}`
	});
	expect(res.ok(), `Schüler anlegen: ${res.status()}`).toBe(true);
	await menuepunkt(page, 'Ausleihe').click();
	await scanneWieScanner(page, `S-${suffix}`);
	await expect(page.getByText(`Hilfe-${suffix}`).first()).toBeVisible();

	await menuepunkt(page, 'Hilfe').click();
	await expect(page).toHaveURL(/\/hilfe$/);
	await expect(ueberschrift(page)).toHaveText('Ausleihe (Theke)');
	await expect(page.getByRole('searchbox', { name: 'In der Hilfe suchen' })).toBeFocused();

	await menuepunkt(page, 'Ausleihe').click();
	await expect(page.getByText(`Hilfe-${suffix}`).first()).toBeVisible();
});

test('Jedes Blatt öffnet sich, und jedes seiner Bilder ist geladen', async ({ page }) => {
	await uiLogin(page);
	await menuepunkt(page, 'Hilfe').click();
	let blaetter = 0;
	let bilder = 0;
	for (const name of await kapitel(page).getByRole('button').allInnerTexts()) {
		await kapitel(page).getByRole('button', { name }).click();
		const zeilen = page.locator('#hauptinhalt section > ul > li > button');
		const anzahl = await zeilen.count();
		for (let n = 0; n < anzahl; n++) {
			await zeilen.nth(n).click();
			await expect(page.locator('#hauptinhalt article')).toBeVisible();
			// Nachladende Bilder stehen unter dem sichtbaren Teil.
			for (const bild of await page.locator('#hauptinhalt article img').all()) {
				await bild.scrollIntoViewIfNeeded().catch(() => {});
				await expect
					.poll(() => bild.evaluate((/** @type {HTMLImageElement} */ i) => i.naturalWidth))
					.toBeGreaterThan(0);
				bilder++;
			}
			blaetter++;
			await page.getByRole('button', { name: `Kapitel ${name}` }).click();
		}
	}
	// Ohne diese Zahlen wäre die Schleife über nichts grün.
	expect(blaetter).toBeGreaterThanOrEqual(21);
	expect(bilder).toBeGreaterThan(60);
});

test('Ohne Netz ist das Blatt dazu zu lesen', async ({ page, context }) => {
	await uiLogin(page);
	await menuepunkt(page, 'Ausleihe').click();
	await context.setOffline(true);
	await menuepunkt(page, 'Hilfe').click();
	await page.getByRole('button', { name: /^Ohne Netz weiterarbeiten/ }).click();
	await expect(page.getByText(/Statt der Akte steht unten nur seine Nummer/).first()).toBeVisible();
	await context.setOffline(false);
});

test('Die markierte Stelle trägt einen sichtbaren Ring', async ({ page }) => {
	await uiLogin(page);
	await menuepunkt(page, 'Hilfe').click();
	await page.getByRole('button', { name: /^Ein Buch ausleihen/ }).click();
	const ring = await page
		.getByRole('region', { name: 'Zum Durchklicken' })
		.getByRole('button', { name: 'Ausweis scannen' })
		.evaluate((e) => {
			const s = getComputedStyle(e, '::before');
			return [s.opacity, s.borderTopStyle, s.borderTopWidth, s.outlineWidth];
		});
	expect(ring).toEqual(['1', 'solid', '4px', '4000px']);
});

test('Ein Scan in der Hilfe bucht nichts', async ({ page }) => {
	await uiLogin(page);
	await menuepunkt(page, 'Hilfe').click();
	/** @type {string[]} */
	const gebucht = [];
	page.on('request', (r) => {
		if (r.method() !== 'GET' && r.url().includes('/api/')) gebucht.push(r.url());
	});
	await scanneWieScanner(page, 'B-123456');
	await expect(page.getByText('Nichts gefunden')).toBeVisible();
	expect(gebucht).toEqual([]);
});

for (const [breite, hoehe] of [
	[400, 800],
	[900, 700],
	[1440, 900]
]) {
	test(`Bei ${breite} px ragt nichts über den Rand`, async ({ page }) => {
		await page.setViewportSize({ width: breite, height: hoehe });
		await uiLogin(page);
		await page.goto('/hilfe');
		// Unter 1024 px steht die Seite gleich im Kapitel; der Pfeil führt zu den Kapiteln.
		if (breite < 1024) {
			await page.getByRole('button', { name: 'Alle Kapitel' }).click();
			await kapitel(page).getByRole('button', { name: 'Ausleihe (Theke)' }).click();
		}
		await page.getByRole('button', { name: /^Ein Buch ausleihen/ }).click();
		await expect(page.getByRole('region', { name: 'Zum Durchklicken' })).toBeVisible();
		const ueberhang = await page
			.locator('#hauptinhalt')
			.evaluate((el) => el.scrollWidth - el.clientWidth);
		expect(ueberhang).toBeLessThanOrEqual(0);
	});
}
