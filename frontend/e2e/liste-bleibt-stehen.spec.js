import { test, expect } from '@playwright/test';
import { uiLogin, seedSQL, querySQL, uniqueSuffix, gehZu, pdfImFenster } from './helpers.js';

// Wer weit unten in einer Liste löscht, wiederherstellt oder ändert, steht danach noch dort. Nähme sich
// die Liste beim Neuladen weg, gäbe es nichts mehr zu rollen, und die Seite begänne wieder oben. Das
// sieht nur der Browser: jsdom rollt nicht. Die Benutzerliste prüft benutzerliste-ordnung.spec.js.
const s = uniqueSuffix().slice(-6).toUpperCase();
const ANZAHL = 30;
const NR = 24;
const name = `Probe Zz${s} ${NR}`;

test.use({ viewport: { width: 1280, height: 600 } });

/** Leser „Probe Zz… 01“ bis „… 30“. @param {string} felder @param {string} werte */
const leser = (felder = '', werte = '') => `
	INSERT INTO leser (barcode_id, vorname, nachname, klasse, abgaenger_jahr${felder})
	SELECT 'S-${s}-' || n, 'Probe', 'Zz${s} ' || to_char(n, 'FM00'), '07A', 2031${werte}
	FROM generate_series(1, ${ANZAHL}) n;`;
const buch = `
	WITH t AS (INSERT INTO buecher_titel (titel, autor, signatur) VALUES ('Zz${s}', 'Beyer', 'LMF Bio 7') RETURNING id)
	INSERT INTO buecher_exemplare (titel_id, barcode_id, erworben_am)
	SELECT t.id, 'B-${s}-' || to_char(n, 'FM00'), CURRENT_DATE FROM t, generate_series(1, ${ANZAHL}) n;`;

test.afterEach(() => {
	seedSQL(`
		DELETE FROM ausleihen WHERE schueler_id IN (SELECT id FROM leser WHERE nachname LIKE 'Zz${s} %');
		DELETE FROM leser WHERE nachname LIKE 'Zz${s} %';
		DELETE FROM geraete WHERE modellname LIKE 'Zz${s} %';
		DELETE FROM buecher_titel WHERE titel = 'Zz${s}';
		DELETE FROM klassen WHERE name LIKE 'Zz${s}%';
	`);
});

/**
 * Rollt zur Stelle, führt die Aktion aus und vergleicht den Stand danach.
 * @param {import('@playwright/test').Page} page
 * @param {import('@playwright/test').Locator} stelle
 * @param {() => Promise<void>} aktion endet, wenn die neue Liste dasteht
 */
async function bleibt(page, stelle, aktion) {
	const rollstand = () =>
		page.locator('#hauptinhalt').evaluate((/** @type {HTMLElement} */ el) => el.scrollTop);
	await stelle.scrollIntoViewIfNeeded();
	const vorher = await rollstand();
	expect(vorher, 'die Liste ist zu kurz, es wurde nichts gemessen').toBeGreaterThan(300);
	await aktion();
	// Eine Zeile mehr oder weniger über der Stelle verschiebt sie; der Anfang der Seite ist weit weg.
	expect(Math.abs((await rollstand()) - vorher), 'die Seite ist gesprungen').toBeLessThan(120);
}

/** @param {import('@playwright/test').Page} page @param {string} pfad @param {RegExp} reiter */
async function oeffne(page, pfad, reiter) {
	await uiLogin(page);
	await gehZu(page, pfad);
	await page.getByRole('tab', { name: reiter }).click();
}

test('Ehemalige: nach dem Löschen', async ({ page }) => {
	seedSQL(leser(', ist_abgaenger, abgaenger_seit', ', true, now()'));
	await oeffne(page, '/schuelerdatei', /^Ehemalige/);
	const kreuz = page.getByRole('checkbox', { name: `${name} auswählen` });
	await bleibt(page, kreuz, async () => {
		await kreuz.click({ force: true });
		await page.getByRole('button', { name: 'Löschen', exact: true }).click();
		await page.getByRole('dialog').getByRole('button', { name: 'In den Papierkorb' }).click();
		await expect(kreuz).toHaveCount(0);
		await expect(page.getByText(`Zz${s} 23`)).toBeVisible();
	});
});

test('Papierkorb: nach dem Wiederherstellen', async ({ page }) => {
	seedSQL(leser(', deleted_at', `, now() - n * interval '1 minute'`));
	await oeffne(page, '/schuelerdatei', /^Papierkorb/);
	const zeile = page.getByRole('row').filter({ hasText: name });
	await bleibt(page, zeile, async () => {
		await zeile.getByRole('button', { name: 'Wiederherstellen' }).click();
		await expect(zeile).toHaveCount(0);
		await expect(page.getByRole('row').filter({ hasText: `Zz${s} 23` })).toBeVisible();
	});
});

test('Geräte: nach „Defekt melden“', async ({ page }) => {
	seedSQL(`INSERT INTO geraete (modellname, barcode_id)
		SELECT 'Zz${s} ' || to_char(n, 'FM00'), 'G-${s}-' || n FROM generate_series(1, ${ANZAHL}) n;`);
	await oeffne(page, '/medienkatalog', /^Geräte/);
	const zeile = page.getByRole('listitem').filter({ hasText: `Zz${s} ${NR}` });
	await bleibt(page, zeile, async () => {
		await zeile.getByRole('button', { name: 'Defekt melden' }).click();
		await expect(zeile.getByRole('button', { name: 'Wieder freigeben' })).toBeVisible();
	});
});

test('Klassensätze: nach „Buchliste löschen“', async ({ page }) => {
	seedSQL(`${buch}
		INSERT INTO klassen (name) SELECT 'Zz${s}' || to_char(n, 'FM00') FROM generate_series(1, ${ANZAHL}) n;
		INSERT INTO class_books (class_name, book_id)
		SELECT 'Zz${s}' || to_char(n, 'FM00'), t.id FROM buecher_titel t, generate_series(1, ${ANZAHL}) n WHERE t.titel = 'Zz${s}';`);
	await uiLogin(page);
	await gehZu(page, '/schulklassen');
	const karte = page.getByRole('button', { name: new RegExp(`Zz${s}${NR}`, 'i') }).first();
	await bleibt(page, karte, async () => {
		const knoepfe = page.getByRole('button', { name: 'Buchliste löschen' });
		const vorher = await knoepfe.count();
		await knoepfe.nth(vorher - ANZAHL + NR - 1).click();
		await page.getByRole('dialog').getByRole('button', { name: 'Löschen' }).click();
		await expect(knoepfe).toHaveCount(vorher - 1);
	});
});

test('Buchakte: nach „Standort ändern“', async ({ page }) => {
	seedSQL(buch);
	await oeffne(
		page,
		`/medienkatalog/buch/${querySQL(`SELECT id FROM buecher_titel WHERE titel = 'Zz${s}'`)}`,
		/^Exemplare/
	);
	const kreuz = page.getByRole('checkbox', { name: `Exemplar B-${s}-${NR} auswählen` });
	await bleibt(page, kreuz, async () => {
		await kreuz.click({ force: true });
		await page.getByRole('button', { name: 'Standort ändern' }).click();
		const dialog = page.getByRole('dialog', { name: 'Standort ändern' });
		await dialog.getByLabel('Standort', { exact: true }).fill('Keller');
		await dialog.getByRole('button', { name: 'Standort ändern' }).click();
		await expect(page.getByText('Standort: Keller', { exact: true })).toBeVisible();
	});
});

test('Fehlende Etiketten: nach „als erledigt vermerken“', async ({ page }) => {
	seedSQL(buch);
	await oeffne(page, '/druck-center', /^Fehlende Etiketten/);
	const kreuze = page.getByRole('checkbox', { name: new RegExp(`^B-${s}-`) });
	await bleibt(page, kreuze.nth(NR - 1), async () => {
		await kreuze.nth(NR - 1).click({ force: true });
		await page.getByRole('button', { name: /als erledigt vermerken/ }).click();
		await expect(kreuze).toHaveCount(ANZAHL - 1);
	});
});

test('Mahnwesen: nach „Mahnbriefe drucken“', async ({ page }) => {
	seedSQL(`${leser()} ${buch}
		INSERT INTO ausleihen (exemplar_id, schueler_id, ausgeliehen_am, rueckgabe_frist)
		SELECT e.id, l.id, now() - interval '60 days', now() - interval '30 days'
		FROM buecher_exemplare e JOIN leser l ON right(e.barcode_id, 2) = right(l.nachname, 2)
		WHERE e.barcode_id LIKE 'B-${s}-%' AND l.nachname LIKE 'Zz${s} %';`);
	await uiLogin(page);
	await gehZu(page, '/mahnwesen');
	const zeile = page.getByRole('row').filter({ hasText: name });
	await bleibt(page, zeile, async () => {
		await zeile.getByRole('checkbox').click({ force: true });
		await pdfImFenster(page, page.getByRole('button', { name: 'Mahnbriefe drucken' }));
		await expect(zeile).toContainText('1× gemahnt');
	});
});
