import { test, expect } from '@playwright/test';
import { seedSQL } from './helpers.js';
import {
	legeBuecherAn,
	legeSchuelerAn,
	neuerTeil,
	oeffneTheke,
	raeumeAuf,
	scanne,
	verleihe,
	verliehenAn
} from './ohne-netz.js';

/**
 * „Buch zurückgeben" in der Akte an der Theke gibt zurück und leiht nie aus. Die Akte lädt nicht
 * nach, wenn ein anderer Platz das Buch zurücknimmt; ein Klick darauf ging mit dem geladenen Leser
 * zum Server, und der lieh das freie Buch ihm aus. Dasselbe beim zweiten Klick, wenn der erste
 * schon gebucht war. Die Rückgabe trägt deshalb keine Person (leserFuerVersand).
 */
test('„Buch zurückgeben" aus einer Akte, die das Buch noch zeigt, leiht es nicht wieder aus', async ({
	page
}) => {
	test.setTimeout(60_000);
	const s = neuerTeil();
	const buch = `B-AK${s}`;
	legeBuecherAn(s, [buch]);
	try {
		await oeffneTheke(page);
		const anna = await legeSchuelerAn(page, 'Anna', s);
		verleihe(buch, anna.id);
		await scanne(page, anna.nummer);
		const zeile = page.getByRole('row').filter({ hasText: buch });
		await expect(zeile).toBeVisible();

		// Ein anderer Platz nimmt das Buch zurück; diese Akte zeigt es weiter.
		seedSQL(`UPDATE ausleihen SET rueckgabe_am = NOW()
			WHERE rueckgabe_am IS NULL AND exemplar_id = (SELECT id FROM buecher_exemplare WHERE barcode_id = '${buch}');`);
		await zeile.getByRole('button', { name: 'Buch zurückgeben' }).click();

		await expect(page.getByText(/nicht ausgeliehen/)).toBeVisible();
		expect(await verliehenAn(buch), 'das freie Buch wurde Anna ausgeliehen').toBe('');
	} finally {
		raeumeAuf(s);
	}
});

/**
 * Nach dem ersten Klick rückt die nächste Zeile unter den Zeiger. Der zweite Klick eines Doppelklicks
 * traf ihren Knopf, und auch das Buch, das das Kind noch hat, war zurückgegeben (utils/doppelklick.js).
 */
test('Ein Doppelklick auf „Buch zurückgeben“ gibt ein Buch zurück, nicht auch das nächste', async ({
	page
}) => {
	test.setTimeout(60_000);
	const s = neuerTeil();
	const buecher = [`B-DA${s}`, `B-DB${s}`, `B-DC${s}`];
	legeBuecherAn(s, buecher);
	try {
		await oeffneTheke(page);
		const anna = await legeSchuelerAn(page, 'Anna', s);
		for (const buch of buecher) verleihe(buch, anna.id);
		await scanne(page, anna.nummer);
		const knoepfe = page.getByRole('button', { name: 'Buch zurückgeben' });
		await expect(knoepfe).toHaveCount(3);

		const stelle = await knoepfe.first().boundingBox();
		if (!stelle) throw new Error('der Knopf hat keine Stelle auf dem Bildschirm');
		await page.mouse.move(stelle.x + stelle.width / 2, stelle.y + stelle.height / 2);
		await page.mouse.down({ clickCount: 1 });
		await page.mouse.up({ clickCount: 1 });
		await expect(knoepfe, 'die Zeile ist weg, die nächste steht an ihrer Stelle').toHaveCount(2);
		const naechste = await knoepfe.first().boundingBox();
		expect(naechste?.y, 'der Knopf der nächsten Zeile liegt unter dem Zeiger').toBeCloseTo(
			stelle.y,
			0
		);
		await page.mouse.down({ clickCount: 2 });
		await page.mouse.up({ clickCount: 2 });

		// Ein Klick danach gilt wieder; erst seine Meldung zeigt, dass davor keine zweite Rückgabe lief.
		await knoepfe.last().click();
		await expect(knoepfe).toHaveCount(1);
		const nochBeiAnna = [];
		for (const buch of buecher) if ((await verliehenAn(buch)) !== '') nochBeiAnna.push(buch);
		expect(nochBeiAnna, 'zwei Klicks, zwei Rückgaben, nicht drei').toHaveLength(1);
	} finally {
		raeumeAuf(s);
	}
});
