import { test, expect } from '@playwright/test';
import { uiLogin, seedSQL, querySQL, uniqueSuffix, gehZu, isoAusFeld } from './helpers.js';

// Punkt 1 des Protokolls vom 16.09.2026: „Zugangs- und Abgangsbuch fehlen."
//
// Das Abgangsbuch ist ein Nachweis zum Abheften — es muss zwei Dinge können: die Abgänge
// des laufenden Halbjahres nach Topf getrennt zeigen, und sich ausdrucken lassen. Beides
// wird hier am Draht gemessen; eine Liste, die nur auf dem Bildschirm stimmt, hilft der
// Schule am Stichtag nicht.
test('Abgangsbuch: Abgänge des Halbjahres, nach Topf getrennt — und als PDF', async ({ page }) => {
	const s = uniqueSuffix();
	// Ein Tag, an dem kein anderer Test Exemplare aussondert: Die Seite zeichnet je Topf zuerst 50
	// Zeilen, und die Abgänge anderer Tests im laufenden Halbjahr stünden vor den eigenen.
	const tag = '2003-04-09';

	// Zwei Abgänge, einer je Topf. Der Trigger aus Migration 128 setzt das Abgangsdatum beim
	// Aussondern auf jetzt; die dritte Anweisung legt es auf den Tag des Tests, ohne den Trigger
	// noch einmal auszulösen.
	//
	// Anlegen und Aussondern sind ZWEI Anweisungen: Ein UPDATE, das die Zeilen einer
	// schreibenden CTE derselben Anweisung sucht, findet sie nicht (es liest den
	// Schnappschuss von vorher) und trifft lautlos 0 Zeilen — der Test sähe dann eine
	// leere Liste und gäbe dem Code die Schuld.
	seedSQL(`
		WITH tl AS (INSERT INTO buecher_titel (titel, signatur, ist_lernmittel)
			VALUES ('E2E-Abgang-Lernmittel ${s}', 'Mat ${s}', true) RETURNING id),
		tb AS (INSERT INTO buecher_titel (titel, signatur, ist_lernmittel)
			VALUES ('E2E-Abgang-Buecherei ${s}', 'Jug ${s}', false) RETURNING id)
		INSERT INTO buecher_exemplare (titel_id, barcode_id, erworben_am)
		SELECT id, 'E2E-ABG-L-${s}', DATE '${tag}' FROM tl
		UNION ALL SELECT id, 'E2E-ABG-B-${s}', DATE '${tag}' FROM tb;

		UPDATE buecher_exemplare
		SET ist_ausgesondert = true, ist_ausleihbar = false, aussonderung_grund = 'VERLUST'
		WHERE barcode_id IN ('E2E-ABG-L-${s}', 'E2E-ABG-B-${s}');

		UPDATE buecher_exemplare SET ausgesondert_am = TIMESTAMPTZ '${tag} 10:00:00 Europe/Berlin'
		WHERE barcode_id IN ('E2E-ABG-L-${s}', 'E2E-ABG-B-${s}');
	`);

	try {
		await pruefeAbgangsbuch(page, s, tag);
	} finally {
		// Ohne das stünden zwei Titel mit ihren Abgängen nach jedem Lauf in der Datenbank. Die
		// Exemplare fallen mit dem Titel (ON DELETE CASCADE).
		seedSQL(`
			DELETE FROM buecher_titel
			WHERE titel IN ('E2E-Abgang-Lernmittel ${s}', 'E2E-Abgang-Buecherei ${s}');
		`);
	}
});

// Verstreute Nummern stehen einzeln. Damit eine Zeile nicht den Bildschirm füllt, zeigt sie drei
// Zeilen Barcodes und klappt den Rest auf; was hineinpasst, steht ohne Knopf da.
test('Abgangsbuch: Eine Zeile mit vielen Barcodes zeigt drei Zeilen, der Rest klappt auf', async ({
	page
}) => {
	const s = uniqueSuffix();
	const tag = '2003-04-11';
	seedSQL(`
		INSERT INTO buecher_titel (titel, signatur, ist_lernmittel)
		VALUES ('E2E-Abgang-Viele ${s}', 'Mat', true), ('E2E-Abgang-Wenige ${s}', 'Mat', true);

		INSERT INTO buecher_exemplare
			(titel_id, barcode_id, ist_ausgesondert, ist_ausleihbar, aussonderung_grund)
		SELECT t.id, 'E2E-' || left(split_part(t.titel, '-', 3), 1) || n || '-${s}', true, false, 'AUSSORTIERT'
		FROM buecher_titel t, generate_series(1, 12) n
		WHERE t.titel = 'E2E-Abgang-Viele ${s}' OR (t.titel = 'E2E-Abgang-Wenige ${s}' AND n <= 2);

		UPDATE buecher_exemplare SET ausgesondert_am = TIMESTAMPTZ '${tag} 10:00:00 Europe/Berlin'
		WHERE titel_id IN (SELECT id FROM buecher_titel WHERE titel LIKE 'E2E-Abgang-% ${s}');
	`);

	try {
		await page.setViewportSize({ width: 1280, height: 800 });
		await uiLogin(page);
		await gehZu(page, '/berichte');
		await page.getByRole('tab', { name: 'Abgangsbuch' }).click();
		const bisFeld = page.getByLabel('Bis', { exact: true });
		await expect(bisFeld).not.toHaveValue('');
		await page.getByLabel('Von', { exact: true }).fill(tag);
		await bisFeld.fill(tag);
		await page.getByRole('button', { name: 'Anzeigen', exact: true }).click();

		const viele = page.getByRole('row').filter({ hasText: `E2E-Abgang-Viele ${s}` });
		const wenige = page.getByRole('row').filter({ hasText: `E2E-Abgang-Wenige ${s}` });
		const alle = viele.getByRole('button', { name: 'Alle 12 anzeigen' });
		const weniger = viele.getByRole('button', { name: 'Weniger' });
		const zeilen = () =>
			viele
				.locator('td:last-child > div')
				.evaluate((el) => el.clientHeight / parseFloat(getComputedStyle(el).lineHeight));

		await expect(alle).toBeVisible();
		await expect.poll(zeilen).toBe(3);
		await expect(wenige).toBeVisible();
		await expect(wenige.getByRole('button')).toHaveCount(0);

		// Aufgeklappt bleibt die Zeile auch, wenn sie beim Sortieren an eine andere Stelle rückt.
		await alle.click();
		await expect.poll(zeilen).toBeGreaterThan(3);
		await page.getByRole('columnheader', { name: 'Abgang' }).getByRole('button').click();
		await expect(page.getByRole('row').nth(1)).toContainText(`E2E-Abgang-Wenige ${s}`);
		await expect(weniger).toBeVisible();
		await expect(wenige.getByRole('button')).toHaveCount(0);
		await weniger.click();
		await expect.poll(zeilen).toBe(3);

		// Ob drei Zeilen reichen, entscheidet die Breite des Fensters.
		await page.setViewportSize({ width: 1920, height: 1080 });
		await expect(alle).toHaveCount(0);
		await page.setViewportSize({ width: 1280, height: 800 });
		await expect(alle).toBeVisible();
	} finally {
		seedSQL(`DELETE FROM buecher_titel WHERE titel LIKE 'E2E-Abgang-% ${s}';`);
	}
});

/**
 * @param {import('@playwright/test').Page} page
 * @param {string} s
 * @param {string} tag
 */
async function pruefeAbgangsbuch(page, s, tag) {
	await uiLogin(page);
	await gehZu(page, '/berichte');
	await page.getByRole('tab', { name: 'Abgangsbuch' }).click();

	// 0. Ohne Datum steht das laufende Schulhalbjahr da; es schließt heute ein. Die angelegten
	//    Abgänge zeigt erst der gewählte Tag.
	const heute = querySQL(`SELECT to_char(CURRENT_DATE, 'YYYY-MM-DD')`);
	const vonFeld = page.getByLabel('Von', { exact: true });
	const bisFeld = page.getByLabel('Bis', { exact: true });
	await expect(bisFeld).not.toHaveValue('');
	expect(
		isoAusFeld(await vonFeld.inputValue()) <= heute,
		'das laufende Halbjahr hat begonnen'
	).toBe(true);
	expect(
		isoAusFeld(await bisFeld.inputValue()) >= heute,
		'das laufende Halbjahr endet nicht vor heute'
	).toBe(true);
	await vonFeld.fill(tag);
	await bisFeld.fill(tag);
	await page.getByRole('button', { name: 'Anzeigen' }).click();

	// 1. Beide Abschnitte stehen da, jeder mit seiner Stückzahl im Kopf.
	// Die Überschrift kommt vom Server (mitteltopf.Beschriftung) — hier steht sie deshalb so,
	// wie sie auch auf dem Ausdruck steht.
	const lernmittel = page.getByRole('table', { name: /Lernmittelfreiheit · Land/ });
	const buecherei = page.getByRole('table', { name: /Schülerbücherei/ });
	await expect(lernmittel.getByText(`E2E-Abgang-Lernmittel ${s}`)).toBeVisible();
	await expect(buecherei.getByText(`E2E-Abgang-Buecherei ${s}`)).toBeVisible();

	// 2. Das Lernmittel steht NICHT im Bücherei-Abschnitt. Ohne diese Gegenprobe bestünde
	//    der Test auch dann, wenn beide Abschnitte dieselbe ungefilterte Liste zeigen.
	await expect(buecherei.getByText(`E2E-Abgang-Lernmittel ${s}`)).toHaveCount(0);

	// 3. Der Grund steht im Klartext, nicht als Schlüssel aus der Datenbank.
	await expect(lernmittel.getByText('Verlust').first()).toBeVisible();
	// Regex, nicht Zeichenkette: getByText('VERLUST') vergleicht ohne Rücksicht auf
	// Groß- und Kleinschreibung und träfe auch „Verlust" — die Gegenprobe wäre wertlos.
	await expect(page.getByText(/^VERLUST$/)).toHaveCount(0);

	// 4. Der Ausdruck: Der Knopf zeigt auf den PDF-Weg, und der liefert ein PDF.
	const druck = page.getByRole('link', { name: 'Ausdrucken' });
	const adresse = await druck.getAttribute('href');
	expect(adresse, 'der Knopf trägt keinen Zeitraum').toMatch(
		/\/api\/bestand\/abgangsbuch\/pdf\?von=\d{4}-\d{2}-\d{2}&bis=\d{4}-\d{2}-\d{2}/
	);
	const antwort = await page.request.get(adresse ?? '');
	expect(antwort.status(), 'der Ausdruck antwortet nicht').toBe(200);
	expect(antwort.headers()['content-type']).toContain('application/pdf');
	expect((await antwort.body()).subarray(0, 4).toString()).toBe('%PDF');
}
