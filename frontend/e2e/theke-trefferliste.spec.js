import { test, expect } from '@playwright/test';
import { uiLogin, seedSQL, uniqueSuffix } from './helpers.js';

// Leser und Bücher stehen an der Theke in einer Liste. Gemessen wird, was kein Komponententest
// sieht: ob Name und Titel ganz dastehen, was darunter steht und ob Kreis und Linie zu sehen sind.
const TITEL = (/** @type {string} */ s) => `Trenn${s} und die Brandstifter`;

/** @param {import('@playwright/test').Page} page @param {string} s */
async function suche(page, s) {
	seedSQL(`
		INSERT INTO leser (barcode_id, vorname, nachname, klasse, art, abgaenger_jahr)
		VALUES ('E2E-TRL-S-${s}', 'Mia', 'Trenn${s}', '07A', 'schueler',
			EXTRACT(YEAR FROM CURRENT_DATE)::int + 5);

		WITH t AS (INSERT INTO buecher_titel (titel, autor, signatur)
			VALUES ('${TITEL(s)}', 'Zacharias, Anna', 'Kri / Zac') RETURNING id)
		INSERT INTO buecher_exemplare (titel_id, barcode_id) SELECT id, 'E2E-TRL-B-${s}' FROM t;
	`);
	await uiLogin(page);
	await page.locator('#omnibox-input').click();
	await page.keyboard.type(`Trenn${s}`);
	const liste = page.locator('#omnibox-dropdown');
	const leser = liste.getByRole('option', { name: /^Schüler: Mia/ });
	const buch = liste.getByRole('option', { name: /^Buch: Trenn/ });
	await expect(leser).toBeVisible();
	await expect(buch).toBeVisible();
	return { liste, leser, buch };
}

/** @typedef {import('@playwright/test').Locator} Ort */
/** @param {Ort} ort */
const stil = (ort) =>
	ort.evaluate((el) => {
		const { backgroundColor: grund, borderTopWidth: linie } = getComputedStyle(el);
		return { grund, linie, ganz: el.scrollWidth <= el.clientWidth };
	});

/** @param {Ort} ort */
async function kasten(ort) {
	const k = await ort.boundingBox();
	if (!k) throw new Error(`nicht zu sehen: ${ort}`);
	return k;
}

/** @param {Ort} unten @param {Ort} oben */
async function liegtUnter(unten, oben) {
	const [u, o] = [await kasten(unten), await kasten(oben)];
	expect(u.x).toBe(o.x);
	expect(u.y).toBeGreaterThanOrEqual(o.y + o.height);
}

/** @param {Ort} rechts @param {Ort} links */
async function liegtRechtsVon(rechts, links) {
	const [r, l] = [await kasten(rechts), await kasten(links)];
	expect(r.x).toBeGreaterThanOrEqual(l.x + l.width);
}

test('Theke: Leser und Bücher sind in der Trefferliste auf einen Blick zu unterscheiden', async ({
	page
}) => {
	const s = uniqueSuffix();
	await page.setViewportSize({ width: 1280, height: 800 });
	const { liste, leser, buch } = await suche(page, s);

	const kreis = leser.getByText('MT', { exact: true });
	await expect(kreis).toBeVisible();
	expect((await stil(kreis)).grund, 'der Kreis hebt sich vom Grund der Liste ab').not.toBe(
		(await stil(liste)).grund
	);
	await expect(buch.locator('[data-icon="menu_book"]')).toBeVisible();

	// Nur zwischen den Gruppen liegt eine Linie, über der ersten stünde sie am Rand der Liste.
	expect((await stil(liste.getByText('Leser · 1', { exact: true }))).linie).toBe('0px');
	expect((await stil(liste.getByText('Bücher · 1', { exact: true }))).linie).toBe('1px');

	const titel = buch.getByText(TITEL(s), { exact: true });
	const darunter = buch.getByText('Kri / Zac · Zacharias, Anna', { exact: true });
	expect((await stil(titel)).ganz, 'der Titel steht ganz da').toBe(true);
	expect((await kasten(leser)).height).toBe(48);
	expect((await kasten(buch)).height).toBe(64);
	await liegtUnter(darunter, titel);
	await liegtRechtsVon(buch.getByText('1 von 1 verfügbar'), titel);
	await liegtRechtsVon(leser.getByText('07A', { exact: true }), leser.getByText(`Mia Trenn${s}`));
});

// Spalten mit fester Breite ließen Name und Titel in einer schmalen Liste keinen Platz.
test('Theke: Am Handy stehen Name und Titel in der Trefferliste, der Rest darunter', async ({
	page
}) => {
	const s = uniqueSuffix();
	await page.setViewportSize({ width: 390, height: 844 });
	const { liste, leser, buch } = await suche(page, s);

	const name = leser.getByText(`Mia Trenn${s}`, { exact: true });
	const titel = buch.getByText(TITEL(s), { exact: true });
	for (const ort of [name, titel]) {
		expect((await kasten(ort)).width, 'mehr als die halbe Liste').toBeGreaterThan(150);
	}
	await liegtUnter(leser.getByText('07A', { exact: true }), name);
	await liegtUnter(buch.getByText('1 von 1 verfügbar'), titel);
	expect((await stil(liste)).ganz, 'nichts rollt seitlich').toBe(true);
});
