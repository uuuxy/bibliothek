import { test, expect } from '@playwright/test';
import {
	uiLogin,
	gehZu,
	menuepunkt,
	seedSQL,
	querySQL,
	raeumtNachJedemFallAuf,
	scanneWieScanner,
	uniqueSuffix
} from './helpers.js';

// Ein vorgemerktes Buch steht im Regal: Die Liste nennt es, jemand scannt irgendein Exemplar davon,
// und es liegt für das Kind bereit. Gebucht und belegt wird an der Datenbank.

const angelegt = raeumtNachJedemFallAuf(test);

/**
 * Ein Titel mit so vielen freien Exemplaren (B-ZL1…, B-ZL2…) und zwei Schüler.
 * @param {number} exemplare
 */
function legeAn(exemplare) {
	const s = uniqueSuffix().toUpperCase();
	const titel = `E2E Zurücklegen ${s}`;
	const [mia, ben] = [`S-ZM${s}`, `S-ZB${s}`];
	angelegt.titel.push(titel);
	seedSQL(`
		WITH t AS (INSERT INTO buecher_titel (titel, signatur) VALUES ('${titel}', 'E2E ZL') RETURNING id)
		INSERT INTO buecher_exemplare (titel_id, barcode_id)
		SELECT t.id, 'B-ZL' || n || '${s}' FROM t, generate_series(1, ${exemplare}) n;
		INSERT INTO schueler (vorname, nachname, klasse, barcode_id, abgaenger_jahr)
		VALUES ('Mia', 'Zurueck${s}', '07A', '${mia}', 2031), ('Ben', 'Zurueck${s}', '07B', '${ben}', 2031);
	`);
	/** @param {string} ausweis */
	const kennung = (ausweis) => querySQL(`SELECT id FROM leser WHERE barcode_id = '${ausweis}'`);
	angelegt.leser.push(kennung(mia), kennung(ben));
	return {
		s,
		titel,
		mia,
		ben,
		titelId: querySQL(`SELECT id FROM buecher_titel WHERE titel = '${titel}'`),
		/** @param {number} n */
		buch: (n) => `B-ZL${n}${s}`
	};
}

/** Bei wem das Exemplar offen verliehen ist (Ausweisnummer). @param {string} barcode */
const verliehenAn = (barcode) =>
	querySQL(`SELECT coalesce(string_agg(l.barcode_id, ','), '')
		FROM ausleihen a JOIN buecher_exemplare e ON e.id = a.exemplar_id JOIN leser l ON l.id = a.schueler_id
		WHERE e.barcode_id = '${barcode}' AND a.rueckgabe_am IS NULL;`);

/** Welches Exemplar für den Titel im Abholfach liegt. @param {string} titelId */
const imAbholfach = (titelId) =>
	querySQL(`SELECT coalesce(string_agg(e.barcode_id, ','), '')
		FROM vormerkungen v JOIN buecher_exemplare e ON e.id = v.bereitgestellt_exemplar_id
		WHERE v.titel_id = '${titelId}' AND v.status = 'abholbereit';`);

/** @param {import('@playwright/test').Page} page */
async function anDieTheke(page) {
	await menuepunkt(page, 'Ausleihe').click();
	await expect
		.poll(() => page.evaluate(() => document.activeElement?.id ?? ''))
		.toBe('omnibox-input');
}

test('Vorgemerktes Buch aus dem Regal: auf der Liste, irgendein Exemplar scannen, abholen', async ({
	page
}) => {
	const { s, titel, titelId, mia, buch } = legeAn(3);
	await uiLogin(page);

	await gehZu(page, `/medienkatalog/buch/${titelId}`);
	await page.getByRole('tab', { name: /^Vormerkungen/ }).click();
	await page.getByRole('button', { name: 'Schüler vormerken' }).click();
	await page.locator('#student-search-input').fill(mia);
	await page.getByRole('button', { name: 'Suchen', exact: true }).click();
	await expect(page.getByText(`Mia Zurueck${s}`)).toBeVisible();
	await page.getByRole('button', { name: 'Auswählen' }).click();
	await expect(page.getByText('Erfolgreich vorgemerkt')).toBeVisible();
	await expect(page.getByText('1 vorgemerkt', { exact: true })).toBeVisible();

	await menuepunkt(page, 'Bestellungen').click();
	await page.getByRole('tab', { name: /^Reservierungen/ }).click();
	await expect(page.getByRole('heading', { name: 'Für Schüler zurücklegen' })).toBeVisible();
	const zeile = page.locator('li').filter({ hasText: titel });
	await expect(zeile).toContainText('Klasse 07A');
	await expect(zeile).toContainText(`Mia Zurueck${s} · Signatur E2E ZL`);
	await expect(zeile).toContainText('3 verfügbar');
	await expect(zeile, 'keine Nummer: Zurückgelegt wird irgendeins').not.toContainText('B-ZL');

	await anDieTheke(page);
	await scanneWieScanner(page, buch(2));
	const fenster = page.getByRole('alertdialog', { name: 'Achtung! Vorgemerkt!' });
	await expect(fenster).toContainText(`Vorgemerkt für: Mia Zurueck${s}, 07A`);
	expect(imAbholfach(titelId)).toBe(buch(2));
	await fenster.getByRole('button', { name: 'Verstanden' }).click();
	await expect(fenster).toHaveCount(0);

	await menuepunkt(page, 'Bestellungen').click();
	await page.getByRole('tab', { name: /^Reservierungen/ }).click();
	await expect(page.getByRole('heading', { name: 'Für Schüler zurücklegen' })).toBeVisible();
	await expect(page.getByRole('status', { name: 'Vormerkungen laden' })).toHaveCount(0);
	await expect(zeile, 'mit dem Scan ist die Zeile weg').toHaveCount(0);

	await anDieTheke(page);
	await scanneWieScanner(page, mia);
	await expect(page.getByText('Für Mia liegt im Abholfach bereit')).toBeVisible();
	await scanneWieScanner(page, buch(2));
	await expect.poll(() => verliehenAn(buch(2))).toBe(mia);
	expect(querySQL(`SELECT count(*) FROM vormerkungen WHERE titel_id = '${titelId}'`)).toBe('0');
});

test('Das letzte Buch gibt die Theke niemand anderem als dem, der es vorgemerkt hat', async ({
	page
}) => {
	const { s, titelId, mia, ben, buch } = legeAn(2);
	seedSQL(`
		INSERT INTO vormerkungen (titel_id, schueler_id)
		SELECT '${titelId}', id FROM leser WHERE barcode_id = '${mia}';
	`);
	await uiLogin(page);
	await scanneWieScanner(page, ben);
	await expect(page.getByText(`Ben Zurueck${s}`).first()).toBeVisible();

	await scanneWieScanner(page, buch(1));
	await expect.poll(() => verliehenAn(buch(1)), 'eins ist übrig, Ben bekommt es').toBe(ben);
	await scanneWieScanner(page, buch(2));
	const fenster = page.getByRole('alertdialog', { name: 'Achtung! Vorgemerkt!' });
	await expect(fenster).toContainText(`Vorgemerkt für: Mia Zurueck${s}, 07A`);
	expect(verliehenAn(buch(2)), 'das letzte ist nicht ausgeliehen').toBe('');
	expect(imAbholfach(titelId)).toBe(buch(2));
	await fenster.getByRole('button', { name: 'Verstanden' }).click();
	await expect(page.getByText('nicht auf Ben gebucht')).toBeVisible();
});
