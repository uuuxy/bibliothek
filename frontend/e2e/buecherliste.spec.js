import { test, expect } from '@playwright/test';
import { uiLogin, querySQL, seedSQL, uniqueSuffix, gedruckteListe } from './helpers.js';

// Bücherliste: In „Suche & Filter“ Bücher ankreuzen und als Liste drucken, nach Signatur geordnet.
// M3, Selection: ein Kästchen beim Zeigen, nach dem ersten an allen; mit dem Finger ein langer
// Druck. Ob das Kästchen erscheint, wen ein Klick trifft und was der Browser aus dem langen Druck
// macht, zeigt erst der Browser.
const s = uniqueSuffix();
const regal = `E2E Regal ${s}`;
const thema = `E2E-Thema ${s}`;
/** @type {string[]} */
let titelIds = [];

test.beforeEach(() => {
	titelIds = querySQL(`
		WITH t AS (
			INSERT INTO buecher_titel (titel, autor, signatur) VALUES
				('E2E-Liste ${s} Wetter', 'Listenprobe ${s}', '${regal} / Lis'),
				('E2E-Liste ${s} Klima', 'Listenprobe ${s}', '${regal} 2 / Lis'),
				('E2E-Liste ${s} Sterne', 'Listenprobe ${s}', '${regal} / Abe')
			RETURNING id, titel
		),
		ex AS (
			INSERT INTO buecher_exemplare (titel_id, barcode_id, ist_ausleihbar, standort)
			SELECT id, 'B-BL-' || left(id::text, 8) || '-${s}', titel NOT LIKE '% Klima',
			       CASE WHEN titel LIKE '% Sterne' THEN 'Lehrerschrank' END
			FROM t RETURNING titel_id
		)
		SELECT titel_id FROM ex;
	`)
		.split('\n')
		.filter(Boolean);
	seedSQL(`INSERT INTO signatur_namen (signatur, name) VALUES ('${regal}', 'Beispielregal ${s}');`);
});

test.afterEach(() => {
	const liste = titelIds.map((id) => `'${id}'`).join(', ');
	seedSQL(`
		DELETE FROM buecher_exemplare WHERE titel_id IN (${liste});
		DELETE FROM buecher_titel WHERE id IN (${liste});
		DELETE FROM signatur_namen WHERE signatur = '${regal}';
		DELETE FROM schlagworte WHERE wort = '${thema}';
	`);
});

/** @param {import('@playwright/test').Page} page */
const leiste = (page) => page.getByRole('region', { name: 'Aktionen für die ausgewählten Bücher' });
/** @param {import('@playwright/test').Page} page @param {string} wort */
const kachel = (page, wort) =>
	page.locator('[data-kachel]').filter({
		has: page.getByRole('heading', { level: 2, name: `E2E-Liste ${s} ${wort}` })
	});

/** @param {import('@playwright/test').Page} page @param {string} [wort] */
async function suche(page, wort = `Listenprobe ${s}`) {
	await page.goto('/medienkatalog');
	await page.locator('#katalog-suchfeld').fill(wort);
	await expect(page.locator('[data-kachel]')).toHaveCount(3);
}

test('Bücher ankreuzen und als Liste drucken, nach Signatur geordnet', async ({ page }) => {
	await uiLogin(page);
	await suche(page);
	const wetter = kachel(page, 'Wetter');
	const kaestchen = wetter.getByRole('checkbox');
	const etikett = wetter.locator('label');

	// Das Kästchen erscheint beim Zeigen und steht neben dem Titel, nicht auf ihm.
	await page.mouse.move(0, 0);
	await expect(etikett).toHaveCSS('opacity', '0');
	await wetter.hover();
	await expect(etikett).toHaveCSS('opacity', '1');
	const ueberdeckt = await wetter.evaluate((el) => {
		const kreis = /** @type {Element} */ (el.querySelector('label > span')).getBoundingClientRect();
		return [
			...el.querySelectorAll('[data-platzhalter] p, [data-einblendung] [aria-hidden] p')
		].filter((p) => {
			const text = document.createRange();
			text.selectNodeContents(p);
			return [...text.getClientRects()].some(
				(r) => r.right > kreis.left && r.left < kreis.right && r.bottom > kreis.top
			);
		}).length;
	});
	expect(ueberdeckt, 'Zeilen unter dem Kästchen').toBe(0);

	await kaestchen.click();
	await expect(leiste(page)).toContainText('1 ausgewählt');
	// Danach steht es an allen, und ein Klick auf das Cover kreuzt an, statt die Akte zu öffnen.
	await page.mouse.move(0, 0);
	await expect(kachel(page, 'Klima').locator('label')).toHaveCSS('opacity', '1');
	await kachel(page, 'Klima')
		.locator('label')
		.click({ position: { x: 40, y: 120 } });
	await expect(leiste(page)).toContainText('2 ausgewählt');
	expect(new URL(page.url()).pathname).toBe('/medienkatalog');

	// Die Kreuze bleiben, wenn man etwas anderes sucht.
	await page.locator('#katalog-suchfeld').fill(`Sterne ${s}`);
	await expect(page.locator('[data-kachel]')).toHaveCount(1);
	await leiste(page).getByRole('button', { name: 'Alle 1 auswählen' }).click();
	await expect(leiste(page)).toContainText('3 ausgewählt');

	const liste = await gedruckteListe(
		page,
		leiste(page).getByRole('button', { name: 'Liste drucken' })
	);
	expect(liste.titel).toBe('Bücherliste');
	expect(liste.nebenzeile).toBe(
		`„Listenprobe ${s}“, „Sterne ${s}“ · 3 Bücher · nach Signatur sortiert`
	);
	const autor = `Listenprobe ${s}`;
	expect(liste.zeilen.map((z) => ('gruppe' in z ? [z.gruppe] : z.zellen))).toEqual([
		[`${regal} · Beispielregal ${s}`],
		[`${regal} / Abe`, `E2E-Liste ${s} Sterne`, autor, 'Lehrerschrank', 'da'],
		[`${regal} / Lis`, `E2E-Liste ${s} Wetter`, autor, '', 'da'],
		[`${regal} 2`],
		// Ein gesperrtes Exemplar ist nicht verliehen: Auf seine Rückgabe wartet man vergeblich.
		[`${regal} 2 / Lis`, `E2E-Liste ${s} Klima`, autor, '', 'nicht ausleihbar']
	]);

	// Über einen anderen Reiter und zurück bleiben die Kreuze, über eine andere Seite nicht.
	await page.getByRole('tab', { name: 'Geräte' }).click();
	await page.getByRole('tab', { name: 'Suche & Filter' }).click();
	await expect(leiste(page)).toContainText('3 ausgewählt');
	await leiste(page).getByRole('button', { name: 'Auswahl aufheben' }).click();
	await expect(leiste(page)).toHaveCount(0);
});

test('Umschalt+Klick wählt einen Bereich, Strg+A alle gezeigten, und das Kästchen geht mit der Tastatur', async ({
	page
}) => {
	await uiLogin(page);
	await suche(page);
	// Tab führt vom Cover zum Kästchen; im Fokus ist es zu sehen.
	await kachel(page, 'Klima').getByRole('button').first().focus();
	await page.keyboard.press('Tab');
	await expect(kachel(page, 'Klima').getByRole('checkbox')).toBeFocused();
	await expect(kachel(page, 'Klima').locator('label')).toHaveCSS('opacity', '1');
	await page.keyboard.press('Space');
	await expect(leiste(page)).toContainText('1 ausgewählt');

	// Die Treffer stehen nach dem Titel: Klima, Sterne, Wetter.
	await kachel(page, 'Wetter')
		.locator('label')
		.click({ position: { x: 40, y: 120 }, modifiers: ['Shift'] });
	await expect(leiste(page)).toContainText('3 ausgewählt');

	await leiste(page).getByRole('button', { name: 'Auswahl aufheben' }).click();
	await kachel(page, 'Klima').getByRole('checkbox').focus();
	await page.keyboard.press('ControlOrMeta+a');
	await expect(leiste(page)).toContainText('3 ausgewählt');

	// Im schmalen Fenster bleibt die Leiste ganz im Bild.
	await page.setViewportSize({ width: 412, height: 900 });
	await expect(leiste(page).getByRole('button', { name: 'Auswahl aufheben' })).toBeInViewport({
		ratio: 1
	});
	await expect(leiste(page).getByRole('button', { name: 'Liste drucken' })).toBeInViewport({
		ratio: 1
	});
});

test('Themenliste: Ein Schlagwort für alle angekreuzten Bücher, die Suche findet sie danach, „Rückgängig“ nimmt es weg', async ({
	page
}) => {
	await uiLogin(page);
	await suche(page);
	await kachel(page, 'Wetter').hover();
	await kachel(page, 'Wetter').getByRole('checkbox').click();
	await kachel(page, 'Sterne').getByRole('checkbox').click();
	await leiste(page).getByRole('button', { name: 'Schlagwort hinzufügen' }).click();

	const dialog = page.getByRole('dialog', { name: 'Schlagwort hinzufügen' });
	await expect(dialog).toContainText('Gilt für 2 Bücher');
	await dialog.getByRole('combobox', { name: 'Schlagwort' }).fill(thema);
	await dialog.getByRole('button', { name: 'Hinzufügen' }).click();
	await expect(dialog).toHaveCount(0);
	await expect(page.getByText(`„${thema}“ zu 2 Büchern hinzugefügt`)).toBeVisible();

	// Unter dem Thema stehen genau die beiden, und die Kreuze sind noch da.
	await page.locator('#katalog-suchfeld').fill(thema);
	await expect(page.locator('[data-kachel]')).toHaveCount(2);
	await expect(kachel(page, 'Klima')).toHaveCount(0);
	await expect(leiste(page)).toContainText('2 ausgewählt');

	await page.getByRole('button', { name: 'Rückgängig' }).click();
	await expect(page.getByText(`„${thema}“ wieder entfernt`)).toBeVisible();
	await expect(page.locator('[data-kachel]')).toHaveCount(0);
});

test('mit dem Finger: Tippen öffnet die Akte, ein langer Druck wählt aus', async ({ browser }) => {
	const kontext = await browser.newContext({
		viewport: { width: 820, height: 1180 },
		hasTouch: true,
		isMobile: true
	});
	try {
		const page = await kontext.newPage();
		await uiLogin(page);
		await suche(page);
		const cdp = await kontext.newCDPSession(page);
		/** Echte Berührung: erst der Browser macht daraus Zeiger, Klick und Kontextmenü.
		 * @param {string} wort @param {number} ms @param {number} [dx] @param {number} [dy] */
		const beruehre = async (wort, ms, dx = 0.4, dy = 0.5) => {
			const r = await kachel(page, wort).locator('h2').boundingBox();
			if (!r) throw new Error(`Kachel ${wort} fehlt`);
			const punkt = { x: r.x + r.width * dx, y: r.y + r.height * dy };
			await cdp.send('Input.dispatchTouchEvent', { type: 'touchStart', touchPoints: [punkt] });
			await page.waitForTimeout(ms);
			await cdp.send('Input.dispatchTouchEvent', { type: 'touchEnd', touchPoints: [] });
		};

		await beruehre('Wetter', 700);
		await expect(leiste(page)).toContainText('1 ausgewählt');
		await beruehre('Klima', 60);
		await expect(leiste(page)).toContainText('2 ausgewählt');
		expect(new URL(page.url()).pathname).toBe('/medienkatalog');

		await leiste(page).getByRole('button', { name: 'Auswahl aufheben' }).click();
		await expect(leiste(page)).toHaveCount(0);
		// Oben rechts liegt unsichtbar das Kästchen; ein Tipp dorthin öffnet die Akte wie überall.
		await beruehre('Klima', 60, 0.88, 0.08);
		await expect(page).toHaveURL(/\/medienkatalog\/buch\//);
	} finally {
		await kontext.close();
	}
});
