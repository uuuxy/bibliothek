import { test, expect } from '@playwright/test';
import { uiLogin, seedSQL, querySQL, uniqueSuffix } from './helpers.js';

// Was die Katalogdienste zu einer ISBN wissen, steht nach der Abfrage in der Maske, auch
// Untertitel, Listenpreis und die Schulstufe aus dem Titel als Jahrgang „von … bis", und ein
// Schulbuch der DNB auf „Lernmittel". Gespeichert wird, was dort steht: Der Server fragt beim Speichern keinen Dienst und trägt
// nichts nach.
const s = uniqueSuffix().slice(0, 6);
const stamm = '978' + String(Date.now()).slice(-9, -1);
/** Je Test eine eigene ISBN mit gültiger Prüfziffer. @param {number} nr */
const isbnNr = (nr) => {
	const kern = `${stamm}${nr}`;
	const summe = [...kern].reduce((a, d, i) => a + Number(d) * (i % 2 ? 3 : 1), 0);
	return kern + ((10 - (summe % 10)) % 10);
};
const ISBN = isbnNr(1);
const SCHULBUCH = isbnNr(2);

test.afterAll(() => {
	seedSQL(`
		DELETE FROM buecher_exemplare WHERE titel_id IN (SELECT id FROM buecher_titel WHERE isbn IN ('${ISBN}', '${SCHULBUCH}'));
		DELETE FROM buecher_titel WHERE isbn IN ('${ISBN}', '${SCHULBUCH}');`);
});

/**
 * Öffnet „Titel anlegen". Die Katalogdienste sind ersetzt: Der Test hängt nicht daran, was sie zu
 * einer erfundenen ISBN sagen.
 * @param {import('@playwright/test').Page} page @param {any} antwort
 */
async function oeffneNeueMaske(page, antwort) {
	await page.route('**/api/lookup/**', (route) =>
		route.fulfill({
			status: 200,
			contentType: 'application/json',
			body: JSON.stringify(antwort)
		})
	);
	await uiLogin(page);
	await page.goto('/medienkatalog');
	await page.getByRole('tab', { name: 'Titel-Verwaltung' }).click();
	await page.getByRole('button', { name: 'Titel anlegen' }).first().click();
}

test('die ISBN-Abfrage zeigt Untertitel, Listenpreis und Jahrgang; gespeichert wird der Stand der Maske', async ({
	page
}) => {
	await oeffneNeueMaske(page, {
		title: `Angaben ${s}`,
		subtitle: `Untertitel ${s}`,
		author: 'Probe, Paula',
		jahrgangVon: 7,
		jahrgangBis: 10,
		preis: 12.5
	});

	await page.locator('#buch-isbn').fill(ISBN);
	await page.locator('#buch-isbn').press('Tab');
	await expect(page.locator('#buch-titel')).toHaveValue(`Angaben ${s}`);
	await expect(page.locator('#buch-untertitel')).toHaveValue(`Untertitel ${s}`);
	await expect(page.locator('#buch-listenpreis')).toHaveValue('12,50');
	await expect(page.locator('#buch-jahrgang-von')).toHaveValue('7');
	await expect(page.locator('#buch-jahrgang-bis')).toHaveValue('10');

	// Der Preis ist ein Vorschlag: Was jemand einträgt, gilt.
	await page.locator('#buch-listenpreis').fill('15');
	await page.locator('#buch-signatur').fill('Ang 1');
	await page.getByRole('button', { name: 'Speichern' }).click();
	await expect(page.getByText('Buch gespeichert')).toBeVisible();

	expect(
		querySQL(
			`SELECT titel || '|' || untertitel || '|' || autor || '|' || listenpreis || '|' || jahrgang_von || '|' || jahrgang_bis FROM buecher_titel WHERE isbn = '${ISBN}'`
		)
	).toBe(`Angaben ${s}|Untertitel ${s}|Probe, Paula|15.00|7|10`);
});

test('ein Schulbuch der DNB steht nach der Abfrage auf „Lernmittel“ und wird so gespeichert', async ({
	page
}) => {
	await oeffneNeueMaske(page, { title: `Schulbuch ${s}`, lernmittelVorschlag: true });
	const art = page.getByRole('group', { name: 'Art des Buchs' });
	await expect(art.getByRole('button', { pressed: true })).toHaveText('Bibliothek');

	await page.locator('#buch-isbn').fill(SCHULBUCH);
	await page.locator('#buch-isbn').press('Tab');
	await expect(art.getByRole('button', { pressed: true })).toHaveText('Lernmittel');
	// Die Art steht unter dem Rand des Fensters, der Satz unter der ISBN nicht. Er gilt, solange die
	// Vorauswahl steht.
	const satz = page.getByText('Laut DNB ein Schulbuch, „Lernmittel“ ist vorgewählt');
	await expect(satz).toBeInViewport();
	await art.getByRole('button', { name: 'Bibliothek' }).click();
	await expect(satz).toBeHidden();
	await art.getByRole('button', { name: 'Lernmittel' }).click();
	await page.getByRole('button', { name: 'Speichern' }).click();
	await expect(page.getByText('Buch gespeichert')).toBeVisible();

	expect(querySQL(`SELECT ist_lernmittel FROM buecher_titel WHERE isbn = '${SCHULBUCH}'`)).toBe(
		't'
	);
});
