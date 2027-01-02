import { test, expect } from '@playwright/test';
import {
	uiLogin,
	gehZu,
	menuepunkt,
	seedSQL,
	querySQL,
	raeumtNachJedemFallAuf,
	scanneWieScanner,
	gedruckteListe,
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
	await page.getByRole('tab', { name: /^Reservierungen/ }).click();
	await page.getByRole('button', { name: 'Für Schüler reservieren' }).click();
	// Ein Stück vom Namen genügt: Beim Tippen stehen beide Kinder da, ohne Enter und ohne Knopf.
	await page.getByLabel('Schüler suchen').pressSequentially(`urueck${s}`);
	const auswaehlen = page.getByRole('button', { name: 'Auswählen' });
	await expect(auswaehlen).toHaveCount(2);
	const miasZeile = page.locator('div', { has: auswaehlen, hasText: `Mia Zurueck${s}` }).last();
	await miasZeile.getByRole('button', { name: 'Auswählen' }).click();
	await expect(page.getByText('Erfolgreich reserviert')).toBeVisible();
	await expect(page.getByText('1 reserviert', { exact: true })).toBeVisible();

	await menuepunkt(page, 'Anfragen').click();
	await expect(page.getByRole('heading', { name: 'Für Schüler zurücklegen' })).toBeVisible();
	const zeile = page.locator('li').filter({ hasText: titel });
	await expect(zeile).toContainText('Klasse 07A');
	await expect(zeile).toContainText(`Mia Zurueck${s} · Signatur E2E ZL`);
	await expect(zeile).toContainText('3 verfügbar');
	await expect(zeile, 'keine Nummer: Zurückgelegt wird irgendeins').not.toContainText('B-ZL');

	await anDieTheke(page);
	await scanneWieScanner(page, buch(2));
	const fenster = page.getByRole('alertdialog', { name: 'Achtung! Reserviert!' });
	await expect(fenster).toContainText(`Reserviert für: Mia Zurueck${s}, 07A`);
	expect(imAbholfach(titelId)).toBe(buch(2));
	await fenster.getByRole('button', { name: 'Verstanden' }).click();
	await expect(fenster).toHaveCount(0);

	await menuepunkt(page, 'Anfragen').click();
	await expect(page.getByRole('heading', { name: 'Für Schüler zurücklegen' })).toBeVisible();
	await expect(page.getByRole('status', { name: 'Reservierungen laden' })).toHaveCount(0);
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
	const fenster = page.getByRole('alertdialog', { name: 'Achtung! Reserviert!' });
	await expect(fenster).toContainText(`Reserviert für: Mia Zurueck${s}, 07A`);
	expect(verliehenAn(buch(2)), 'das letzte ist nicht ausgeliehen').toBe('');
	expect(imAbholfach(titelId)).toBe(buch(2));
	await fenster.getByRole('button', { name: 'Verstanden' }).click();
	await expect(page.getByText('nicht auf Ben gebucht')).toBeVisible();
});

test('Nicht abgeholt: auf der Liste, bis jemand es zurückstellt, scannt oder vormerkt', async ({
	page
}) => {
	const { s, titel, titelId, mia, ben, buch } = legeAn(3);
	seedSQL(`
		INSERT INTO vormerkungen (titel_id, schueler_id, status, bereitgestellt_exemplar_id, bereitgestellt_bis)
		SELECT '${titelId}', l.id, 'abholbereit', e.id, now() + interval '2 days'
		FROM (VALUES ('${mia}', '${buch(1)}'), ('${ben}', '${buch(2)}')) v (ausweis, nummer)
		JOIN leser l ON l.barcode_id = v.ausweis JOIN buecher_exemplare e ON e.barcode_id = v.nummer;
	`);
	const zeile = page.locator('li').filter({ hasText: titel });
	const ueberschrift = page.getByRole('heading', { name: 'Zurück ins Regal' });
	const oeffneListe = async () => {
		await menuepunkt(page, 'Anfragen').click();
		await expect(page.getByRole('heading', { name: 'Für Schüler zurücklegen' })).toBeVisible();
	};
	const merkeBenVor = () =>
		seedSQL(`INSERT INTO vormerkungen (titel_id, schueler_id, status, bereitgestellt_exemplar_id, bereitgestellt_bis)
			SELECT '${titelId}', l.id, 'abholbereit', e.id, now() + interval '2 days'
			FROM leser l, buecher_exemplare e WHERE l.barcode_id = '${ben}' AND e.barcode_id = '${buch(1)}';`);
	await uiLogin(page);

	// Beide wollen ihr Buch nicht mehr: Die Bücher liegen noch im Abholfach.
	await gehZu(page, `/medienkatalog/buch/${titelId}`);
	await page.getByRole('tab', { name: /^Reservierungen/ }).click();
	for (const uebrig of [1, 0]) {
		await page.getByRole('button', { name: 'Reservierung löschen' }).first().click();
		await page.getByRole('button', { name: 'Löschen', exact: true }).click();
		await expect(page.getByRole('button', { name: 'Reservierung löschen' })).toHaveCount(uebrig);
	}

	await oeffneListe();
	await expect(ueberschrift).toBeVisible();
	await expect(zeile).toHaveCount(2);
	await expect(zeile.first()).toContainText('Signatur E2E ZL');
	await expect(zeile.first(), 'weder Nummer noch Name').not.toContainText(/B-ZL|Zurueck/);

	// Das eine stellt jemand zurück und hakt es ab.
	await zeile.first().getByRole('button', { name: 'Im Regal' }).click();
	await expect(zeile).toHaveCount(1);

	// Das andere scannt jemand an der Theke, statt es abzuhaken.
	const liegtNoch = () =>
		querySQL(`SELECT coalesce(string_agg(barcode_id, ','), '') FROM buecher_exemplare
			WHERE titel_id = '${titelId}' AND abholfach_freigegeben_am = letzte_bewegung_am;`);
	const letztes = liegtNoch();
	expect([buch(1), buch(2)]).toContain(letztes);
	await anDieTheke(page);
	await scanneWieScanner(page, letztes);
	await expect(page.getByText('erfolgreich zurückgegeben')).toBeVisible();
	expect(liegtNoch()).toBe('');
	await oeffneListe();
	await expect(page.getByRole('status', { name: 'Reservierungen laden' })).toHaveCount(0);
	await expect(zeile).toHaveCount(0);

	// Merkt ein anderes Kind es vor, während die Liste offen ist, nennt der Klick das Kind.
	seedSQL(`UPDATE buecher_exemplare SET letzte_bewegung_am = now(), abholfach_freigegeben_am = now()
		WHERE barcode_id = '${buch(1)}';`);
	await page.reload();
	await oeffneListe();
	await expect(zeile).toHaveCount(1);
	merkeBenVor();
	await zeile.getByRole('button', { name: 'Im Regal' }).click();
	const fenster = page.getByRole('dialog', { name: 'Ins Abholfach legen' });
	await expect(fenster).toContainText(`für Ben Zurueck${s}, 07B`);
	await fenster.getByRole('button', { name: 'Verstanden' }).click();
	await expect(zeile).toHaveCount(0);
	expect(imAbholfach(titelId)).toBe(buch(1));
});

test('Scan auf der Seite „Anfragen“: Das Buch liegt bereit, ohne Seitenwechsel und trotz offener Akte', async ({
	page
}) => {
	const { s, titel, titelId, mia, ben, buch } = legeAn(3);
	seedSQL(`
		INSERT INTO vormerkungen (titel_id, schueler_id)
		SELECT '${titelId}', id FROM leser WHERE barcode_id = '${mia}';
	`);
	await uiLogin(page);
	await scanneWieScanner(page, ben);
	await expect(page.getByText(`Ben Zurueck${s}`).first()).toBeVisible();
	await menuepunkt(page, 'Anfragen').click();
	const zeile = page.locator('#hauptinhalt li').filter({ hasText: titel });
	await expect(zeile).toHaveCount(1);

	await scanneWieScanner(page, buch(1));
	const fenster = page.getByRole('dialog', { name: 'Ins Abholfach legen' });
	await expect(fenster).toContainText(`für Mia Zurueck${s}, 07A`);
	expect(imAbholfach(titelId)).toBe(buch(1));
	expect(verliehenAn(buch(1)), 'Bens Akte steht an der Ausleihe noch offen').toBe('');
	await expect(zeile, 'mit dem Scan ist die Zeile weg').toHaveCount(0);

	await scanneWieScanner(page, buch(2));
	await expect(fenster, 'ein Scan schließt das Fenster nicht').toBeVisible();
	await expect(
		page.getByText('Das Buch ist nicht gebucht: Erst das Fenster schließen')
	).toBeVisible();
	await fenster.getByRole('button', { name: 'Verstanden' }).click();
	await expect(fenster).toHaveCount(0);

	await scanneWieScanner(page, buch(2));
	await expect(page.getByText('Dieses Buchexemplar ist aktuell nicht ausgeliehen')).toBeVisible();
	await expect(page).toHaveURL(/\/anfragen$/);

	await scanneWieScanner(page, mia);
	await expect(page.getByText('Für Mia liegt im Abholfach bereit')).toBeVisible();
	await scanneWieScanner(page, buch(1));
	await expect.poll(() => verliehenAn(buch(1))).toBe(mia);
});

test('Liste drucken: fürs Regal nach Signatur, mit der Klasse statt dem Namen', async ({
	page
}) => {
	const [aelter, neuer] = [legeAn(1), legeAn(1)];
	seedSQL(`
		UPDATE buecher_titel SET signatur = 'E2E ZA' WHERE id = '${neuer.titelId}';
		INSERT INTO vormerkungen (titel_id, schueler_id, erstellt_am)
		SELECT v.titel::uuid, l.id, now() - v.alter::interval
		FROM (VALUES ('${aelter.titelId}', '${aelter.mia}', '2 days'), ('${neuer.titelId}', '${neuer.ben}', '1 day')) v (titel, ausweis, alter)
		JOIN leser l ON l.barcode_id = v.ausweis;
	`);
	await uiLogin(page);
	await menuepunkt(page, 'Anfragen').click();
	const eigene = page.locator('#hauptinhalt li').filter({ hasText: 'E2E Zurücklegen' });
	await expect(eigene, 'am Bildschirm die älteste zuerst').toHaveText([
		new RegExp(aelter.titel),
		new RegExp(neuer.titel)
	]);

	const liste = await gedruckteListe(page, page.getByRole('button', { name: 'Liste drucken' }));
	expect(liste.titel).toBe('Für Schüler zurücklegen');
	const auf = liste.zeilen.flatMap((z) => ('zellen' in z ? [z.zellen] : []));
	expect(auf.filter((z) => z[0].startsWith('E2E Z'))).toEqual([
		['E2E ZA', neuer.titel, '', '07B'],
		['E2E ZL', aelter.titel, '', '07A']
	]);
	expect(JSON.stringify(liste), 'kein Name').not.toContain('Zurueck');
});
