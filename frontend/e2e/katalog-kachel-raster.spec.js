import { test, expect } from '@playwright/test';
import { lageDerKacheln, uiLogin, querySQL, seedSQL, uniqueSuffix } from './helpers.js';

// Die Kacheln des Medienkatalogs stehen in einem ruhigen Raster: Alle Kacheln einer Reihe sind
// gleich hoch, und die Fußzeile liegt auf einer Linie. Das trägt die feste Höhe der einzigen
// Zeile unter dem Cover (BuchKarte.svelte), auch wenn ein Titel lang ist, keine ISBN oder kein
// Prüfdatum hat oder eine Auflage trägt. Die ISBN steht in der Einblendung auf dem Cover, einen
// Kopier-Knopf hat die Kachel nicht. Gemessen wird im Browser, weil die Lage erst aus Schrift,
// Umbruch und Raster entsteht.
const s = uniqueSuffix();
const fach = `E2E ${s.slice(-6)}`;
/** @type {string[]} */
let titelIds = [];

test.beforeEach(() => {
	seedSQL(`INSERT INTO systematik_kategorien (kuerzel, bezeichnung) VALUES ('RAS${s}', '${fach}')`);
	const ausgabe = querySQL(`
		WITH t AS (
			INSERT INTO buecher_titel (titel, autor, isbn, last_counted, auflage, subject, signatur, jahrgang_von, jahrgang_bis)
			VALUES
				('E2E-Raster ${s} kurz', 'Rasterprobe ${s}', 'RAS1${s.slice(-12)}', DATE '2026-03-26', NULL, NULL, NULL, NULL, NULL),
				('E2E-Raster ${s} Naturwissenschaftsunterricht, ein langer Titel über mehrere Zeilen',
				 'Rasterprobe ${s}', NULL, NULL, '3. Aufl.', '${fach}', 'LMF Deu 5 / Nat', 5, 10),
				('E2E-Raster ${s} mittel', 'Rasterprobe ${s}', 'RAS3${s.slice(-12)}', NULL, NULL, NULL, 'LMF Deu 7 / Bie', 7, 7)
			RETURNING id
		),
		ex AS (
			INSERT INTO buecher_exemplare (titel_id, barcode_id)
			SELECT id, 'B-RAST-' || left(id::text, 8) || '-${s}' FROM t
			RETURNING titel_id
		)
		SELECT titel_id FROM ex;
	`);
	titelIds = ausgabe.split('\n').filter(Boolean);
});

test.afterEach(() => {
	if (titelIds.length === 0) return;
	const liste = titelIds.map((id) => `'${id}'`).join(', ');
	seedSQL(`
		DELETE FROM buecher_exemplare WHERE titel_id IN (${liste});
		DELETE FROM buecher_titel WHERE id IN (${liste});
		DELETE FROM systematik_kategorien WHERE bezeichnung = '${fach}';
	`);
});

test('Kacheln einer Reihe sind gleich hoch, die Fußzeile liegt auf einer Linie, die ISBN steht in der Einblendung', async ({
	page
}) => {
	await uiLogin(page);
	await page.goto('/medienkatalog');
	await page.locator('#katalog-suchfeld').fill(`Rasterprobe ${s}`);
	const koepfe = page.getByRole('heading', { level: 2, name: /^E2E-Raster / });
	await expect(koepfe).toHaveCount(3);
	const karten = page.locator('[data-kachel]').filter({ has: koepfe });
	await expect(karten).toHaveCount(3);

	const masse = await karten.evaluateAll((liste) =>
		liste.map((karte) => {
			const oben = (/** @type {Element | null | undefined} */ el) =>
				el ? Math.round(el.getBoundingClientRect().top) : null;
			return {
				oben: oben(karte),
				hoehe: Math.round(karte.getBoundingClientRect().height),
				stift: oben(karte.querySelector('[aria-label="Buch schnell bearbeiten"]')),
				zeilen: karte.children.length
			};
		})
	);

	const bericht = JSON.stringify(masse);
	expect(
		masse.every((m) => m.stift !== null),
		`Stift in jeder Kachel: ${bericht}`
	).toBe(true);
	expect(new Set(masse.map((m) => m.oben)).size, `eine Reihe: ${bericht}`).toBe(1);
	expect(new Set(masse.map((m) => m.hoehe)).size, `gleich hoch: ${bericht}`).toBe(1);
	expect(new Set(masse.map((m) => m.stift)).size, `Fußzeile auf einer Linie: ${bericht}`).toBe(1);
	// Unter dem Cover steht nur die Fußzeile: kein ISBN-Balken, kein „Keine ISBN".
	expect(
		masse.map((m) => m.zeilen),
		`Cover und Fußzeile: ${bericht}`
	).toEqual([2, 2, 2]);
	await expect(karten.getByRole('button', { name: /kopieren/i })).toHaveCount(0);

	// Die ISBN steht beim Zeigen als letzte Zeile der Einblendung; ohne ISBN steht dort keine.
	const isbn = querySQL(`SELECT isbn FROM buecher_titel WHERE titel = 'E2E-Raster ${s} kurz'`);
	const mitIsbn = karten.filter({ has: page.getByRole('heading', { level: 2, name: / kurz$/ }) });
	const einblendung = mitIsbn.locator('[data-einblendung]');
	await page.mouse.move(0, 0);
	await expect(einblendung).toHaveCSS('opacity', '0');
	await mitIsbn.hover();
	await expect(einblendung).toHaveCSS('opacity', '1');
	await expect(einblendung.locator('[data-nummer]')).toHaveText(`ISBN ${isbn}`);

	// Ohne Bild ist der Platzhalter die einzige sichtbare Stelle des Titels: Ein langes Wort bricht
	// dort um, statt rechts abgeschnitten zu werden (BuchCover, PLATZHALTER).
	const ohneBild = karten.filter({
		has: page.getByRole('heading', { level: 2, name: /Naturwissenschaftsunterricht/ })
	});
	const ueberlauf = await ohneBild.evaluate((karte) =>
		[...karte.querySelectorAll('[data-platzhalter] p')].map((p) => p.scrollWidth - p.clientWidth)
	);
	expect(ueberlauf, 'Fach und Titel im Platzhalter').toHaveLength(2);
	await expect(ohneBild.locator('[data-nummer]')).toHaveCount(0);
	expect(Math.max(...ueberlauf), `Überlauf je Zeile in px: ${ueberlauf}`).toBeLessThanOrEqual(0);
});

// Am Handy teilen sich zwei Bücher die Breite, neben der eingeklappten Navigation bleiben je Kachel
// bei 360 px noch 124. Die Signatur sagt, wo das Buch steht, und eine Sprechblase für den Rest gibt
// es am Finger nicht: Sie steht deshalb ungekürzt über dem Bestand.
test('Am Handy stehen zwei Bücher nebeneinander, mit ganzer Signatur, und nichts ragt heraus', async ({
	page
}) => {
	await page.setViewportSize({ width: 390, height: 844 });
	await uiLogin(page);
	await page.goto('/medienkatalog');
	await page.locator('#katalog-suchfeld').fill(`Rasterprobe ${s}`);
	const karten = page
		.locator('[data-kachel]')
		.filter({ has: page.getByRole('heading', { level: 2, name: /^E2E-Raster / }) });
	await expect(karten).toHaveCount(3);
	// Mit ISBN steht der Platzhalter erst da, wenn die Suche nach einem Bild beantwortet ist.
	await expect(karten.locator('[data-platzhalter]')).toHaveCount(3);
	const signatur = karten.locator('[data-chip]').getByText('LMF Deu 7 / Bie');

	for (const breite of [360, 390]) {
		await page.setViewportSize({ width: breite, height: 844 });
		await expect
			.poll(() => lageDerKacheln(karten), `${breite} px`)
			.toEqual({ spalten: 2, ragtHeraus: [] });
		const gekuerzt = await signatur.evaluate((el) => el.scrollWidth - el.clientWidth);
		expect(gekuerzt, `Signatur bei ${breite} px`).toBeLessThanOrEqual(0);
		// Ohne Bild trägt der Platzhalter den Titel: Die Chips unten lassen ihn frei.
		const verdeckt = await karten.evaluateAll((liste) =>
			liste.map((karte) => {
				const titel = karte.querySelector('[data-platzhalter] p:last-child');
				const chips = [...karte.querySelectorAll('[data-chip]')];
				return (
					(titel?.getBoundingClientRect().bottom ?? Infinity) >
					Math.min(...chips.map((c) => c.getBoundingClientRect().top))
				);
			})
		);
		expect(verdeckt, `Titel unter den Chips bei ${breite} px`).toEqual([false, false, false]);
	}

	// Läuft die Auswahl, steht an jeder Kachel ein Kästchen, und der Text macht ihm Platz.
	await karten.first().hover();
	await karten.first().getByRole('checkbox').click();
	await expect(karten.first().getByRole('checkbox')).toBeChecked();
	const unterDemKaestchen = await karten.evaluateAll((liste) =>
		liste.map((karte) => {
			const kreis = /** @type {Element} */ (karte.querySelector('label > span'));
			const k = kreis.getBoundingClientRect();
			return [...karte.querySelectorAll('[data-platzhalter] p')].some((p) => {
				const text = document.createRange();
				text.selectNodeContents(p);
				return [...text.getClientRects()].some(
					(z) => z.right > k.left + 1 && z.top < k.bottom && z.bottom > k.top
				);
			});
		})
	);
	expect(unterDemKaestchen, 'Text unter dem Kästchen').toEqual([false, false, false]);
	await page.getByRole('button', { name: 'Auswahl aufheben' }).click();

	// Schmaler, etwa bei vergrößerter Anzeige, steht wieder ein Buch je Reihe.
	await page.setViewportSize({ width: 340, height: 844 });
	await expect.poll(() => lageDerKacheln(karten)).toEqual({ spalten: 1, ragtHeraus: [] });
});
