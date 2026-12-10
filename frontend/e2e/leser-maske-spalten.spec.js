import { test, expect } from '@playwright/test';
import { uiLogin, gehZu, seedSQL, uniqueSuffix } from './helpers.js';

// „Stammdaten bearbeiten“: Haben zwei Masken von mindestens 616 px Platz (Container @7xl, 80rem),
// stehen die Kontaktdaten rechts neben den persönlichen Daten, sonst darunter. Jeder Abschnitt
// bleibt so breit wie eine Maske (44rem). M3 Layout, Large & extra-large: „A two-pane layout is
// recommended for large and extra-large breakpoints“.
const s = uniqueSuffix().slice(0, 6);
const VORNAME = `Spalte${s}`;
const AUSWEIS = `S-SP-${s}`;
const MASKE = 704; // px — 44rem

test.beforeAll(() => {
	seedSQL(`
		INSERT INTO schueler (vorname, nachname, klasse, barcode_id, abgaenger_jahr, geburtsdatum)
		VALUES ('${VORNAME}', 'E2E', '07G', '${AUSWEIS}', 2031, '2013-05-06');`);
});
test.afterAll(() => {
	seedSQL(`DELETE FROM leser WHERE barcode_id = '${AUSWEIS}';`);
});

for (const { fenster, nebeneinander } of [
	{ fenster: { width: 1920, height: 940 }, nebeneinander: true },
	{ fenster: { width: 1366, height: 768 }, nebeneinander: false }
]) {
	test(`Stammdaten bearbeiten bei ${fenster.width} px: Kontaktdaten ${nebeneinander ? 'daneben' : 'darunter'}`, async ({
		page
	}) => {
		await page.setViewportSize(fenster);
		await uiLogin(page);
		await gehZu(page, '/schuelerdatei');
		await page.getByRole('searchbox', { name: 'Leser suchen' }).fill(VORNAME);
		await page.getByRole('button', { name: new RegExp(`Profil von ${VORNAME} `) }).click();
		await page.getByRole('tab', { name: 'Stammdaten & Adresse' }).click();
		await page.getByRole('button', { name: 'Bearbeiten' }).click();
		await page.locator('#ort').waitFor();

		const kopf = (name) => page.getByRole('heading', { name, exact: true }).boundingBox();
		const person = await kopf('Persönliche Daten');
		const schule = await kopf('Schuldaten');
		const kontakt = await kopf('Kontaktdaten');
		expect(person && schule && kontakt, 'alle drei Abschnitte sichtbar').toBeTruthy();
		if (!person || !schule || !kontakt) return;
		if (nebeneinander) {
			expect(Math.abs(kontakt.y - person.y), 'auf einer Linie').toBeLessThan(2);
			expect(kontakt.x - person.x, 'rechts neben der Maske').toBeGreaterThanOrEqual(MASKE);
		} else {
			expect(kontakt.y, 'unter den Schuldaten').toBeGreaterThan(schule.y);
			expect(kontakt.x, 'in derselben Spalte').toBe(person.x);
		}

		const abschnitt = await page
			.locator('section', { has: page.getByRole('heading', { name: 'Kontaktdaten' }) })
			.boundingBox();
		expect(abschnitt?.width, 'Kontaktdaten so breit wie eine Maske').toBe(MASKE);
	});
}
