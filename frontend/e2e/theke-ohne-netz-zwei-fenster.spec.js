import { test, expect } from '@playwright/test';
import { uiLogin } from './helpers.js';
import {
	ausleihen,
	legeBuecherAn,
	legeSchuelerAn,
	neuerTeil,
	oeffneTheke,
	raeumeAuf,
	scanne,
	verliehenAn,
	warteschlange
} from './ohne-netz.js';

/**
 * Die Warteschlange gehört dem Browser, nicht dem Fenster: Was ein Fenster ohne Server ablegt, zeigt
 * das Band in jedem, auch nach dem Neuladen auf der Anmeldeseite, und vor dem nächsten Scan geht es
 * hinaus, egal in welchem gescannt wird (docs/FACHKONZEPT.md 18.4).
 */

/** @type {string[]} */
const angelegt = [];
test.afterEach(() => {
	for (const s of angelegt.splice(0)) raeumeAuf(s);
});

const EIN_VORGANG = /1\s+Vorgang nur auf diesem Rechner/;

/**
 * Leiht an der offenen Theke dieses Fensters ein Buch aus, während es den Server nicht erreicht.
 * @param {import('@playwright/test').Page} page
 */
async function ausleiheOhneServer(page) {
	const s = neuerTeil();
	angelegt.push(s);
	const buch = `B-ZF${s}`;
	legeBuecherAn(s, [buch]);
	const anna = await legeSchuelerAn(page, 'Anna', s);
	await scanne(page, anna.nummer);
	await expect(page.getByText(anna.nachname).first()).toBeVisible();
	await page.route('**/api/action{,/nachbuchen}', (route) => route.abort());
	await scanne(page, buch);
	await expect(page.getByText(EIN_VORGANG)).toBeVisible();
	return { anna, buch };
}

test('Zwei Fenster: Die Rückgabe im einen geht nach der Ausleihe hinaus, die im anderen wartet', async ({
	page,
	context
}) => {
	await oeffneTheke(page);
	// Die Anmeldung teilt das zweite Fenster, es steht gleich an der Theke.
	const zweites = await context.newPage();
	await zweites.goto('/');
	await expect(zweites.locator('#omnibox-input')).toBeVisible();
	const { buch } = await ausleiheOhneServer(page);

	await expect(zweites.getByText(EIN_VORGANG)).toBeVisible();
	await scanne(zweites, buch);

	await expect.poll(() => ausleihen(buch), 'ausgeliehen und zurückgegeben').toBe('1/0');
	await expect.poll(() => warteschlange(zweites)).toEqual([]);
	await expect(page.getByText(EIN_VORGANG)).toHaveCount(0);
});

test('Nach dem Neuladen nennt schon die Anmeldeseite, was wartet, und lässt es sichern', async ({
	page
}) => {
	await oeffneTheke(page);
	const { anna, buch } = await ausleiheOhneServer(page);
	page.on('dialog', (dialog) => dialog.accept());
	await page.getByRole('button', { name: 'Abmelden' }).click();
	await expect(page.locator('#login-email')).toBeVisible();
	await page.reload();

	await expect(page.locator('#login-email')).toBeVisible();
	await expect(page.getByText(EIN_VORGANG)).toBeVisible();
	const datei = page.waitForEvent('download');
	await page.getByRole('button', { name: 'Sicherung speichern' }).click();
	expect((await datei).suggestedFilename()).toMatch(/^offline_scans_backup_.*\.json$/);

	// Mit der nächsten Anmeldung an der Theke geht es hinaus.
	await page.unroute('**/api/action{,/nachbuchen}');
	await uiLogin(page);
	await expect.poll(() => verliehenAn(buch)).toBe(anna.id);
});
