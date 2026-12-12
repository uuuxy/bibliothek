import { test, expect } from '@playwright/test';
import {
	uiLogin,
	apiPost,
	apiPatch,
	seedSQL,
	querySQL,
	uniqueSuffix,
	scanneWieScanner,
	imFenster,
	menuepunkt,
	seedBestellung
} from './helpers.js';

/**
 * Ein Handscanner wartet nicht auf die Antwort des Servers. Kommt sie spät (langsames Netz,
 * wartende Datenbank), trifft der nächste Scan ein, solange die Buchung läuft. Die Theke
 * reiht ihn ein und bucht ihn danach; dieselbe Nummer noch einmal verwirft sie. Trifft er
 * auf eine offene Rückfrage oder den Hinweis aufs Abholfach, bleibt das Fenster stehen, und er
 * wird nicht gebucht.
 *
 * Gescannt wird blind, ohne Klick ins Feld, und belegt wird an den Ausleihen in der
 * Datenbank. Die Antwort auf den ersten Scan kommt jeweils nach anderthalb Sekunden.
 */

/** @param {import('@playwright/test').Page} page */
const fokus = (page) => page.evaluate(() => document.activeElement?.id ?? '');

/** Ausleihen eines Exemplars als „alle/offene". @param {string} barcode */
function ausleihen(barcode) {
	return querySQL(
		`SELECT count(*) || '/' || count(*) FILTER (WHERE a.rueckgabe_am IS NULL)
		 FROM ausleihen a JOIN buecher_exemplare e ON e.id = a.exemplar_id
		 WHERE e.barcode_id = '${barcode}';`
	);
}

/** Bei wem das Exemplar offen verliehen ist (Ausweisnummer). @param {string} barcode */
function verliehenAn(barcode) {
	return querySQL(
		`SELECT coalesce(string_agg(l.barcode_id, ','), '')
		 FROM ausleihen a JOIN buecher_exemplare e ON e.id = a.exemplar_id
		 JOIN leser l ON l.id = a.schueler_id
		 WHERE e.barcode_id = '${barcode}' AND a.rueckgabe_am IS NULL;`
	);
}

/**
 * Zwei Leser und vier Lernmittel; Lernmittel, damit keine Regel der Bücherei die Ausleihe
 * anhält. Die Bücher x und y sind an Anna verliehen, p und q sind frei.
 * @param {import('@playwright/test').Page} page
 */
async function theke(page) {
	await uiLogin(page);
	const s = uniqueSuffix().toUpperCase();
	const anna = `S-RA${s}`;
	const ben = `S-RB${s}`;
	for (const [vorname, nummer] of [
		['Anna', anna],
		['Ben', ben]
	]) {
		const angelegt = await apiPost(page, '/api/schueler', {
			geburtsdatum: '2012-06-15',
			vorname,
			nachname: `Reihe-${s}`,
			klasse: '07A',
			barcode_id: nummer
		});
		expect(angelegt.ok(), `Schüler-Seeding: ${angelegt.status()}`).toBeTruthy();
	}
	const buch = { x: `B-RX${s}`, y: `B-RY${s}`, p: `B-RP${s}`, q: `B-RQ${s}` };
	seedSQL(`
		WITH t AS (
			INSERT INTO buecher_titel (titel, ist_lernmittel)
			VALUES ('E2E-Reihe X ${s}', true), ('E2E-Reihe Y ${s}', true),
			       ('E2E-Reihe P ${s}', true), ('E2E-Reihe Q ${s}', true)
			RETURNING id, titel
		), e AS (
			INSERT INTO buecher_exemplare (titel_id, barcode_id, ist_ausleihbar)
			SELECT id, 'B-R' || substr(titel, 11, 1) || '${s}', true FROM t
			RETURNING id, barcode_id
		)
		INSERT INTO ausleihen (exemplar_id, schueler_id, rueckgabe_frist)
		SELECT e.id, l.id, NOW() + INTERVAL '14 days'
		FROM e, leser l
		WHERE e.barcode_id IN ('${buch.x}', '${buch.y}') AND l.barcode_id = '${anna}';
	`);
	expect(ausleihen(buch.x), 'das Seeding hat x verliehen').toBe('1/1');
	expect(ausleihen(buch.y), 'das Seeding hat y verliehen').toBe('1/1');

	await expect(page.getByPlaceholder(/scannen/i).first()).toBeVisible();
	await expect.poll(() => fokus(page)).toBe('omnibox-input');
	return { s, anna, ben, buch };
}

/** @param {string} s */
function raeumeAuf(s) {
	seedSQL(`
		DELETE FROM ausleihen WHERE exemplar_id IN (
			SELECT id FROM buecher_exemplare WHERE barcode_id LIKE 'B-R_${s}');
		DELETE FROM buecher_titel WHERE titel LIKE 'E2E-Reihe _ ${s}';
		DELETE FROM leser WHERE barcode_id IN ('S-RA${s}', 'S-RB${s}');
	`);
}

/**
 * Hält die Antwort auf die erste Buchung anderthalb Sekunden zurück.
 * @param {import('@playwright/test').Page} page
 */
async function ersteAntwortKommtSpaet(page) {
	let erste = true;
	await page.route('**/api/action', async (route) => {
		if (erste) {
			erste = false;
			await new Promise((weiter) => setTimeout(weiter, 1500));
		}
		await route.continue();
	});
}

test('Schnellrückgabe: das zweite Buch wird gebucht, auch wenn die erste Antwort spät kommt', async ({
	page
}) => {
	const { s, buch } = await theke(page);
	try {
		await page.getByRole('button', { name: 'Schnellrückgabe' }).click();
		await expect(page.getByPlaceholder('Schnellrückgabe: Bücher scannen')).toBeVisible();
		await expect.poll(() => fokus(page)).toBe('omnibox-input');

		await ersteAntwortKommtSpaet(page);
		await scanneWieScanner(page, buch.x);
		await scanneWieScanner(page, buch.y);

		await expect
			.poll(() => ausleihen(buch.x), { message: 'das erste Buch ist zurück', timeout: 10_000 })
			.toBe('1/0');
		await expect
			.poll(() => ausleihen(buch.y), {
				message: 'das zweite Buch ist zurück — es wurde während der ersten Buchung gescannt',
				timeout: 10_000
			})
			.toBe('1/0');
		await expect.poll(() => fokus(page), 'der nächste Scan landet im Feld').toBe('omnibox-input');
		await expect(page.locator('#omnibox-input')).toHaveValue('');
	} finally {
		raeumeAuf(s);
	}
});

test('Ausweis und Bücher in einem Zug: die Bücher gehen an den Leser, dessen Ausweis davor kam', async ({
	page
}) => {
	const { s, ben, buch } = await theke(page);
	try {
		await ersteAntwortKommtSpaet(page);
		await scanneWieScanner(page, ben);
		await scanneWieScanner(page, buch.p);
		await scanneWieScanner(page, buch.q);

		await expect
			.poll(() => verliehenAn(buch.p), { message: 'das erste Buch ist bei Ben', timeout: 10_000 })
			.toBe(ben);
		await expect
			.poll(() => verliehenAn(buch.q), { message: 'das zweite Buch ist bei Ben', timeout: 10_000 })
			.toBe(ben);
		await expect(page.getByRole('heading', { name: new RegExp(`Ben.*Reihe-${s}`) })).toBeVisible();
	} finally {
		raeumeAuf(s);
	}
});

test('Dieselbe Nummer während der laufenden Buchung wird verworfen', async ({ page }) => {
	const { s, ben, buch } = await theke(page);
	try {
		await scanneWieScanner(page, ben);
		await expect(page.getByRole('heading', { name: new RegExp(`Ben.*Reihe-${s}`) })).toBeVisible();
		await expect.poll(() => fokus(page)).toBe('omnibox-input');

		await ersteAntwortKommtSpaet(page);
		await scanneWieScanner(page, buch.p);
		await scanneWieScanner(page, buch.p);

		// Der zweite Scan gäbe das eben geliehene Buch sonst gleich wieder zurück.
		await expect
			.poll(() => ausleihen(buch.p), { message: 'eine Ausleihe, offen', timeout: 10_000 })
			.toBe('1/1');
		await page.waitForTimeout(500);
		expect(ausleihen(buch.p), 'der Doppelscan hat ein zweites Mal gebucht').toBe('1/1');
		expect(verliehenAn(buch.p)).toBe(ben);
	} finally {
		raeumeAuf(s);
	}
});

test('Nach einem gescheiterten Scan wird das eingereihte Buch nicht gebucht und genannt', async ({
	page
}) => {
	const { s, anna, buch } = await theke(page);
	try {
		// Anna steht noch an der Theke, der nächste Ausweis ist unbekannt.
		await scanneWieScanner(page, anna);
		await expect(page.getByRole('heading', { name: new RegExp(`Anna.*Reihe-${s}`) })).toBeVisible();
		await expect.poll(() => fokus(page)).toBe('omnibox-input');

		await ersteAntwortKommtSpaet(page);
		await scanneWieScanner(page, `S-RZ${s}`);
		await scanneWieScanner(page, buch.p);

		await expect(page.getByText(/ist nicht registriert/)).toBeVisible({ timeout: 10_000 });
		await expect(
			page.getByText(new RegExp(`Gescannt und NICHT gebucht, bitte erneut scannen: „${buch.p}“`)),
			'das Banner nennt das Buch, das nicht gebucht wurde'
		).toBeVisible();
		await page.waitForTimeout(500);
		expect(ausleihen(buch.p), 'das Buch ist an den Leser davor gegangen').toBe('0/0');
	} finally {
		raeumeAuf(s);
	}
});

// Vorher nahm jeder Scan die Nummern mit: Das genannte Buch ging ungebucht mit, oder es blieb nach
// der Rückgabe verliehen und wurde angemahnt.
test('gescheiterter Scan: das genannte Buch steht da, bis es nachgescannt ist oder das Konto wechselt', async ({
	page
}) => {
	const { s, anna, ben, buch } = await theke(page);
	/** @param {string} nummer */
	const genannt = (nummer) =>
		page.getByText(
			new RegExp(`Fehler: .* · Gescannt und NICHT gebucht, bitte erneut scannen: „${nummer}“`)
		);
	/** Eine unbekannte Nummer, deren Antwort spät kommt, und dahinter das Buch. @param {string} nummer */
	const scheitertVor = async (nummer) => {
		await page.unroute('**/api/action');
		await ersteAntwortKommtSpaet(page);
		await scanneWieScanner(page, `B-RZ${s}`);
		await scanneWieScanner(page, nummer);
		await expect(genannt(nummer)).toBeVisible({ timeout: 10_000 });
	};
	try {
		await scanneWieScanner(page, anna);
		await expect(page.getByRole('heading', { name: new RegExp(`Anna.*Reihe-${s}`) })).toBeVisible();
		await expect.poll(() => fokus(page)).toBe('omnibox-input');

		await scheitertVor(buch.p);
		await scanneWieScanner(page, buch.q);
		await expect.poll(() => verliehenAn(buch.q)).toBe(anna);
		// Länger als die 6 s, nach denen eine Meldung sonst verschwindet.
		await page.waitForTimeout(6500);
		await expect(genannt(buch.p), 'das nächste Buch nimmt die Nummer nicht weg').toBeVisible();

		await scanneWieScanner(page, buch.p);
		await expect.poll(() => verliehenAn(buch.p)).toBe(anna);
		await expect(genannt(buch.p)).toBeHidden();

		await scheitertVor(buch.x);
		await scanneWieScanner(page, ben);
		await expect(page.getByRole('heading', { name: new RegExp(`Ben.*Reihe-${s}`) })).toBeVisible();
		await expect(genannt(buch.x), 'Annas Buch stünde an Bens Konto').toBeHidden();
		expect(verliehenAn(buch.x), 'gebucht ist es nicht').toBe(anna);

		await scheitertVor(buch.y);
		await page.keyboard.press('Escape');
		await expect(genannt(buch.y)).toBeHidden();
	} finally {
		raeumeAuf(s);
	}
});

test('Ein Scan bei offener Rückfrage lässt sie stehen und wird nicht gebucht', async ({ page }) => {
	const { s, ben, buch } = await theke(page);
	try {
		// Ben ist von Hand gesperrt: Sein erstes Buch öffnet die Rückfrage.
		const benId = querySQL(`SELECT id FROM leser WHERE barcode_id = '${ben}';`);
		const gesperrt = await apiPatch(page, `/api/admin/students/${benId}/lock`, {
			is_locked: true,
			reason: 'E2E: Scan bei offener Rückfrage'
		});
		expect(gesperrt.ok(), `Sperren: ${gesperrt.status()}`).toBeTruthy();

		await scanneWieScanner(page, ben);
		await expect(page.getByRole('heading', { name: new RegExp(`Ben.*Reihe-${s}`) })).toBeVisible();
		await expect.poll(() => fokus(page)).toBe('omnibox-input');
		await scanneWieScanner(page, buch.p);
		const rueckfrage = page.getByRole('alertdialog');
		const blockiert = rueckfrage.getByRole('heading', { name: 'Ausleihe blockiert' });
		await expect(blockiert).toBeVisible();
		await expect(rueckfrage.getByRole('button', { name: 'Abbrechen' })).toBeFocused();

		// Das Enter des nächsten Scans träfe „Abbrechen".
		await scanneWieScanner(page, buch.q);
		await page.waitForTimeout(500);
		await expect(blockiert, 'der Scan hat die Rückfrage geschlossen').toBeVisible();
		expect(ausleihen(buch.q), 'der Scan bei offener Rückfrage ist gebucht').toBe('0/0');
		expect(ausleihen(buch.p), 'das gesperrte Buch ist gebucht').toBe('0/0');

		// Ein Mensch beantwortet sie mit der Tastatur; danach landet der Scan wieder im Feld.
		await page.keyboard.press('Enter');
		await expect(rueckfrage).toHaveCount(0);
		await expect.poll(() => fokus(page), 'der nächste Scan landet im Feld').toBe('omnibox-input');
		await expect(page.locator('#omnibox-input')).toHaveValue('');
	} finally {
		raeumeAuf(s);
	}
});

test('Ein Scan bei offenem Vormerk-Hinweis lässt ihn stehen und wird nicht gebucht', async ({
	page
}) => {
	const { s, ben, buch } = await theke(page);
	try {
		// Ben hat das Buch vorgemerkt, das Anna zurückbringt.
		seedSQL(`
			INSERT INTO vormerkungen (titel_id, schueler_id)
			SELECT e.titel_id, l.id FROM buecher_exemplare e, leser l
			WHERE e.barcode_id = '${buch.x}' AND l.barcode_id = '${ben}';
		`);
		await page.getByRole('button', { name: 'Schnellrückgabe' }).click();
		await expect(page.getByPlaceholder('Schnellrückgabe: Bücher scannen')).toBeVisible();
		await expect.poll(() => fokus(page)).toBe('omnibox-input');

		await scanneWieScanner(page, buch.x);
		const hinweis = page.getByRole('alertdialog');
		const vorgemerkt = hinweis.getByRole('heading', { name: 'Achtung! Vorgemerkt!' });
		await expect(vorgemerkt).toBeVisible();
		expect(ausleihen(buch.x), 'das vorgemerkte Buch ist zurück').toBe('1/0');

		// In einem niedrigen Fenster rollt die Karte wie ui/Dialog: „Verstanden“ bleibt erreichbar.
		await page.setViewportSize({ width: 1280, height: 260 });
		expect(await imFenster(hinweis), 'Karte im niedrigen Fenster').toBe(true);
		const verstanden = hinweis.getByRole('button', { name: 'Verstanden' });
		await verstanden.scrollIntoViewIfNeeded();
		expect(await imFenster(verstanden), '„Verstanden“ im niedrigen Fenster').toBe(true);
		await page.setViewportSize({ width: 1280, height: 720 });

		// Das Enter des nächsten Scans träfe „Verstanden", und das vorgemerkte Buch ginge ins Regal.
		await scanneWieScanner(page, buch.y);
		await page.waitForTimeout(500);
		await expect(vorgemerkt, 'der Scan hat den Hinweis geschlossen').toBeVisible();
		expect(ausleihen(buch.y), 'der Scan bei offenem Hinweis ist gebucht').toBe('1/1');

		await hinweis.getByRole('button', { name: 'Verstanden' }).click();
		await expect(hinweis).toHaveCount(0);
		await expect.poll(() => fokus(page), 'der nächste Scan landet im Feld').toBe('omnibox-input');
		await scanneWieScanner(page, buch.y);
		await expect
			.poll(() => ausleihen(buch.y), {
				message: 'nach dem Hinweis bucht der Scan wieder',
				timeout: 10_000
			})
			.toBe('1/0');
	} finally {
		raeumeAuf(s);
	}
});

/**
 * Wählt die bestellten Exemplare im Wareneingang und bucht sie ein.
 * @param {import('@playwright/test').Page} page
 * @param {string} marke  aus seedBestellung
 */
async function bucheLieferungEin(page, marke) {
	await menuepunkt(page, 'Bestellungen').click();
	await page.getByRole('tab', { name: /^Wareneingang/ }).click();
	await page.getByRole('checkbox', { name: `${marke} auswählen` }).check();
	await page.getByRole('button', { name: 'Einbuchen' }).click();
}

/**
 * Merkt den bestellten Titel für einen Leser vor.
 * @param {string} marke  aus seedBestellung
 * @param {string} ausweis
 */
function merkeVor(marke, ausweis) {
	seedSQL(`
		INSERT INTO vormerkungen (titel_id, schueler_id)
		SELECT t.id, l.id FROM buecher_titel t, leser l
		WHERE t.titel = '${marke}' AND l.barcode_id = '${ausweis}';
	`);
}

test('Ein Scan bei offenem Abholfach-Hinweis lässt ihn stehen und wird nicht gebucht', async ({
	page
}) => {
	const { s, ben, buch } = await theke(page);
	const { marke, aufraeumen } = seedBestellung();
	try {
		merkeVor(marke, ben);
		// Die Antwort kommt, wenn der Arbeitsplatz schon wieder an der Ausleihe ist.
		await page.route('**/api/bestellungen/bulk-receive', async (route) => {
			const antwort = await route.fetch();
			await new Promise((weiter) => setTimeout(weiter, 1500));
			await route.fulfill({ response: antwort });
		});
		await bucheLieferungEin(page, marke);
		await menuepunkt(page, 'Ausleihe').click();
		await expect.poll(() => fokus(page)).toBe('omnibox-input');

		const hinweis = page.getByRole('dialog', { name: 'Ins Abholfach legen' });
		await expect(hinweis).toBeVisible();
		await expect(hinweis).toContainText(`für Ben Reihe-${s}, 07A`);

		// Das Enter des nächsten Scans träfe „Verstanden", und das vorgemerkte Buch ginge ins Regal.
		await scanneWieScanner(page, buch.y);
		await page.waitForTimeout(500);
		await expect(hinweis, 'der Scan hat den Hinweis geschlossen').toBeVisible();
		expect(ausleihen(buch.y), 'der Scan bei offenem Hinweis ist gebucht').toBe('1/1');

		await hinweis.getByRole('button', { name: 'Verstanden' }).click();
		await expect(hinweis).toHaveCount(0);
		await expect.poll(() => fokus(page), 'der nächste Scan landet im Feld').toBe('omnibox-input');
		await expect(page.locator('#omnibox-input')).toHaveValue('');
		await scanneWieScanner(page, buch.y);
		await expect
			.poll(() => ausleihen(buch.y), {
				message: 'nach dem Hinweis bucht der Scan wieder',
				timeout: 10_000
			})
			.toBe('1/0');
	} finally {
		aufraeumen();
		raeumeAuf(s);
	}
});

test('Der Abholfach-Hinweis steht im Wareneingang, auch wenn an der Ausleihe eine Rückfrage wartet', async ({
	page
}) => {
	const { s, anna, ben, buch } = await theke(page);
	const { marke, aufraeumen } = seedBestellung();
	try {
		merkeVor(marke, anna);
		const benId = querySQL(`SELECT id FROM leser WHERE barcode_id = '${ben}';`);
		const gesperrt = await apiPatch(page, `/api/admin/students/${benId}/lock`, {
			is_locked: true,
			reason: 'E2E: Rückfrage hinter dem Wareneingang'
		});
		expect(gesperrt.ok(), `Sperren: ${gesperrt.status()}`).toBeTruthy();
		await scanneWieScanner(page, ben);
		await expect(page.getByRole('heading', { name: new RegExp(`Ben.*Reihe-${s}`) })).toBeVisible();
		await expect.poll(() => fokus(page)).toBe('omnibox-input');

		// Die Rückfrage zum gesperrten Konto kommt erst, wenn die Ausleihe nicht mehr zu sehen ist.
		await ersteAntwortKommtSpaet(page);
		const sperreKommt = page.waitForResponse('**/api/action');
		await scanneWieScanner(page, buch.p);
		await menuepunkt(page, 'Bestellungen').click();
		await sperreKommt;
		await bucheLieferungEin(page, marke);

		const hinweis = page.getByRole('dialog', { name: 'Ins Abholfach legen' });
		await expect(hinweis, 'der Hinweis wartet auf eine Rückfrage, die niemand sieht').toBeVisible();
		await hinweis.getByRole('button', { name: 'Verstanden' }).click();
		await expect(hinweis).toHaveCount(0);

		await menuepunkt(page, 'Ausleihe').click();
		await expect(
			page.getByRole('alertdialog').getByRole('heading', { name: 'Ausleihe blockiert' })
		).toBeVisible();
		expect(ausleihen(buch.p), 'das gesperrte Buch ist gebucht').toBe('0/0');
	} finally {
		aufraeumen();
		raeumeAuf(s);
	}
});
