import { test, expect } from '@playwright/test';
import {
	bewegungVorbei,
	lageDerKacheln,
	seedBenutzer,
	seedSQL,
	uiLogin,
	uniqueSuffix
} from './helpers.js';

// Klassensätze und Mein Portal zeigen dieselbe Kachel (KlassenBuchKachel), gebaut wie die des
// Medienkatalogs. Am Handy stehen auf allen drei Seiten zwei nebeneinander, und der Vergleich mit dem
// Medienkatalog hält sie gleich: Breite, Rand des Platzhalters, Lage des Bestands. Gemessen wird im
// Browser, weil die Spalten dem Platz neben der Navigation folgen und nicht dem Fenster.
const s = uniqueSuffix();
const KLASSE = '08Z9';
const FACH = `E2E ${s.slice(-6)}`;
const LEHRKRAFT = 'e2e-lehrer-kacheln@test.local';
/** @param {string} name */
const titel = (name) => `E2E-Kachel ${s} ${name}`;

// „Keine Exemplare“ ist der breiteste Text auf dem Cover, die Bezeichnung der einen Auflage ein Wort,
// das länger ist als die Kachel.
test.beforeAll(() => {
	seedBenutzer(LEHRKRAFT, 'kollegium');
	seedSQL(`
		INSERT INTO systematik_kategorien (kuerzel, bezeichnung) VALUES ('KAC${s}', '${FACH}');
		INSERT INTO buecher_titel (titel, autor, subject, ist_lernmittel) VALUES
			('${titel('eins')}', 'Kachelprobe ${s}', '${FACH}', true),
			('${titel('ohne Exemplare')}', 'Kachelprobe ${s}', '${FACH}', true);
		WITH w AS (INSERT INTO werke DEFAULT VALUES RETURNING id)
		INSERT INTO buecher_titel (titel, autor, subject, ist_lernmittel, auflage, erscheinungsjahr, werk_id)
		SELECT '${titel('zwei Auflagen')}', 'Kachelprobe ${s}', '${FACH}', true, a.auflage, a.jahr, w.id
		FROM w, (VALUES ('Sekundarstufengesamtneubearbeitung', 2023), ('3. Aufl.', 2019)) a (auflage, jahr);
		INSERT INTO buecher_exemplare (titel_id, barcode_id)
		SELECT id, 'B-KACH-' || left(id::text, 8) || '-${s}' FROM buecher_titel
		WHERE autor = 'Kachelprobe ${s}' AND titel <> '${titel('ohne Exemplare')}';
		INSERT INTO class_books (class_name, book_id)
		SELECT '${KLASSE}', id FROM buecher_titel
		WHERE autor = 'Kachelprobe ${s}' AND auflage IS DISTINCT FROM '3. Aufl.';
	`);
});

test.afterAll(() =>
	seedSQL(`
		DELETE FROM class_books WHERE class_name = '${KLASSE}';
		DELETE FROM buecher_exemplare WHERE barcode_id LIKE 'B-KACH-%-${s}';
		DELETE FROM werke WHERE id IN (SELECT werk_id FROM buecher_titel WHERE autor = 'Kachelprobe ${s}');
		DELETE FROM buecher_titel WHERE autor = 'Kachelprobe ${s}';
		DELETE FROM systematik_kategorien WHERE bezeichnung = '${FACH}';
	`)
);

/** @param {import('@playwright/test').Locator} el */
const ueberlauf = (el) => el.evaluate((e) => e.scrollWidth - e.clientWidth);

/**
 * Breite, Rand des Platzhalters und Lage des Bestands; alle Kacheln einer Seite sind darin gleich.
 * @param {import('@playwright/test').Locator} kacheln
 */
async function bauart(kacheln) {
	const alle = await kacheln.evaluateAll((liste) =>
		liste.map((kachel) => {
			const cover = /** @type {Element} */ (kachel.querySelector('[data-platzhalter]'));
			const chip = /** @type {Element} */ (kachel.querySelector('[data-chip]'));
			const [c, b] = [cover, chip].map((e) => e.getBoundingClientRect());
			const lage = [b.left - c.left, c.bottom - b.bottom].map(Math.round);
			return `${Math.round(c.width)} px, Rand ${getComputedStyle(cover).padding}, Chip ${lage}`;
		})
	);
	return [...new Set(alle)].join(' | ');
}

test('Am Handy stehen in Klassensätzen und Mein Portal zwei Bücher nebeneinander wie im Medienkatalog', async ({
	page
}) => {
	const kacheln = page
		.locator('[data-kachel], [role="button"]')
		.filter({ has: page.getByRole('heading', { name: /^E2E-Kachel / }) });
	/** Beim Wechsel fährt die Navigation; vorher ist jede Breite eine Zwischenbreite. @param {number} width */
	const breite = async (width) => {
		await page.setViewportSize({ width, height: 844 });
		await bewegungVorbei(page.locator('body'));
	};
	/** @param {number} spalten @param {string} wo */
	const stehen = (spalten, wo) =>
		expect.poll(() => lageDerKacheln(kacheln), wo).toEqual({ spalten, ragtHeraus: [] });

	await breite(390);
	await uiLogin(page);
	await page.goto('/medienkatalog');
	await page.locator('#katalog-suchfeld').fill(`Kachelprobe ${s}`);
	await expect(kacheln).toHaveCount(2);
	/** @type {Record<number, string>} */
	const medienkatalog = {};
	for (const px of [360, 390, 440]) {
		await breite(px);
		await stehen(2, `Medienkatalog, ${px} px`);
		medienkatalog[px] = await bauart(kacheln);
	}

	/** Misst eine der beiden Seiten; `name` ist die Klasse oder das Fach in der Zeile über den Kacheln. */
	const wieImMedienkatalog = async (
		/** @type {string} */ seite,
		/** @type {string} */ name,
		/** @type {number} */ anzahl
	) => {
		await expect(kacheln, seite).toHaveCount(anzahl);
		const zeile = page.locator('button[aria-expanded="true"]').filter({ hasText: name });
		for (const px of [360, 390, 440]) {
			await breite(px);
			await stehen(2, `${seite}, ${px} px`);
			expect(await bauart(kacheln), `${seite}, ${px} px`).toBe(medienkatalog[px]);
			expect(await ueberlauf(zeile.getByText(name, { exact: true })), `${name}, ${px} px`).toBe(0);
		}
		await breite(340);
		await stehen(1, `${seite}, 340 px`);
		// Am Rechner ist die Kachel hier schmaler als im Medienkatalog, und ihr Rand bleibt trotzdem breit.
		await breite(1280);
		await stehen(anzahl, `${seite}, 1280 px`);
		expect(await bauart(kacheln), `${seite}, 1280 px`).toMatch(/^1[78]\d px, Rand 20px, Chip 8,8$/);
		return zeile.evaluate((z, n) => {
			const text = [...z.querySelectorAll('span')].find((e) => e.textContent?.trim() === n);
			const chip = z.querySelector('[data-chip]');
			if (!text || !chip) throw new Error('Name oder Zähler fehlt in der Zeile');
			return Math.round(text.getBoundingClientRect().left - chip.getBoundingClientRect().left);
		}, name);
	};

	await breite(390);
	await page.goto('/schulklassen');
	await page.getByLabel('Klasse suchen').fill(KLASSE);
	const klassen = await wieImMedienkatalog('Klassensätze', KLASSE, 3);

	await page.context().clearCookies();
	await breite(390);
	await uiLogin(page, LEHRKRAFT);
	await page.goto('/mein-portal');
	await page.getByRole('tab', { name: 'Schulbücher' }).click();
	await page.getByRole('button', { name: new RegExp(FACH) }).click();
	const portal = await wieImMedienkatalog('Mein Portal', FACH, 2);
	expect(klassen, 'Klasse und Fach beginnen am Rechner an derselben Stelle').toBe(portal);

	await breite(360);
	const auflagen = kacheln.getByTestId('schulbuch-auflagen');
	await expect(auflagen).toContainText('Sekundarstufengesamtneubearbeitung');
	expect(await ueberlauf(auflagen), 'langes Wort unter dem Cover').toBe(0);
});
