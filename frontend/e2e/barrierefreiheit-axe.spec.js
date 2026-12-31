// Gate gegen Barrieren, die eine Maschine finden kann — axe-core (WCAG 2.1 A/AA) über
// die öffentlichen Seiten und jede interne Hauptansicht, dazu die drei Gerüstfragen,
// die axe nicht stellt: Sprache des Dokuments, EIN <main>, Überschrift je Seite,
// Skip-Link als erstes Fokusziel.
//
// Anlass (Prüfung 08.09.2026): Maßstab ist WCAG 2.1 AA. Der erste Lauf fand unter
// anderem `lang="en"`, zwei verschachtelte <main>, 592 nested-interactive-Knoten und
// 168 `span[aria-label]` — alles Dinge, die ein Mensch beim Klicken nie bemerkt.
//
// Warum je Seite ein eigener Test: Ein roter Lauf soll die SEITE nennen, nicht nur
// „irgendwo 37 Verstöße". Gemessen wird am laufenden Container (8084), wie alle
// Browser-Gates — die Fixes sitzen in Bauteilen (Modal, Tabelle, Seitenrahmen, Token), und
// ob ein Bauteil auf einer Seite wirkt, sieht man nur dort.
//
// Dieses Gate wurde vor dem ersten Fix ROT gesehen (09.09.2026, 17 von 19 Tests).
import { test, expect } from '@playwright/test';
import AxeBuilder from '@axe-core/playwright';
import {
	uiLogin,
	gehZu,
	seedSQL,
	seedBestellung,
	uniqueSuffix,
	einstellungsKategorie
} from './helpers.js';
import { zeigeMonitorMitPlantag } from './messhilfe.js';

/** Öffentlich, ohne Anmeldung. */
const OEFFENTLICH = [
	['Anmeldung', '/'],
	['Katalog', '/katalog']
];

/**
 * Jede interne Hauptansicht (Router.svelte, pfadJeBildschirm), dazu Reiter mit eigenem Inhalt.
 * @type {[name: string, pfad: string, reiter?: string][]}
 */
const INTERN = [
	['Ausleihe', '/kiosk'],
	['Anfragen', '/anfragen'],
	['Anfragen › Klassensätze', '/anfragen', 'Klassensätze'],
	['Anfragen › Meldungen', '/anfragen', 'Meldungen'],
	['Medienkatalog', '/medienkatalog'],
	['Medienkatalog › Bücherstapel', '/medienkatalog', 'Bücherstapel'],
	['Druck-Center', '/druck-center'],
	['Klassensätze', '/schulklassen'],
	['Leserdatei', '/schuelerdatei'],
	['Mahnwesen', '/mahnwesen'],
	['Abgänger', '/abgaenger'],
	['Bestellungen', '/bestellungen'],
	['Inventur', '/inventur'],
	['Statistiken', '/statistiken'],
	['System-Logs', '/system-logs'],
	['Schuljahreswechsel', '/schuljahr'],
	['Systematik & Schlagworte', '/systematik'],
	['Systematik & Schlagworte › Fächer', '/systematik', 'Fächer'],
	['Systematik & Schlagworte › Schlagworte', '/systematik', 'Schlagworte'],
	['Benutzer & Rechte', '/berechtigungen'],
	['Einstellungen', '/einstellungen'],
	['Mein Portal', '/kollegium-portal']
];

/**
 * Alle WCAG-A/AA-Verstöße einer Seite als lesbare Zeilen. Best-Practice-Regeln von axe
 * (Landmarken-Kür, Überschriften-Reihenfolge) bleiben draußen — Gate ist die Norm.
 * @param {import('@playwright/test').Page} page
 * @param {string} [bereich] nur dieser Teil der Seite, als CSS-Selektor
 */
async function verstoesse(page, bereich) {
	const scan = new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa']);
	const ergebnis = await (bereich ? scan.include(bereich) : scan).analyze();
	// Bis zu drei Fundstellen je Regel: Eine allein zeigt oft nur die Seitenleiste, die
	// auf jeder Seite dieselben Treffer liefert — die seitenspezifischen stünden dahinter.
	return ergebnis.violations.map(
		(v) =>
			`${v.id} (${v.impact}) ×${v.nodes.length}: ${v.help} — z. B. ` +
			v.nodes
				.slice(0, 3)
				.map((n) => n.target.join(' ') + farben(n))
				.join(' | ')
	);
}

/**
 * Bei Kontrast-Funden: Vorder-/Hintergrundfarbe und das gemessene Verhältnis — sonst
 * steht da nur ein Selektor, und die Suche nach dem Grund beginnt von vorn.
 * @param {{ any?: { data?: any }[] }} n
 */
function farben(n) {
	const d = n.any?.[0]?.data;
	if (!d?.fgColor) return '';
	return ` [${d.fgColor} auf ${d.bgColor}, ${d.contrastRatio}:1 bei ${d.fontSize}]`;
}

/** @param {import('@playwright/test').Page} page */
async function zurRuhe(page) {
	// Kein networkidle (SSE hält die Leitung offen): Es reicht, dass das Gerüst steht
	// und ein Frame gerendert wurde.
	await page.locator('main').first().waitFor();
	await page.waitForTimeout(400);
}

/**
 * Scannt eine Seite, intern nach der Anmeldung. Vorher prüft er, dass die Seite im verlangten
 * Farbschema steht: Sonst scannte der dunkle Lauf das helle Schema ein zweites Mal.
 * @param {import('@playwright/test').Page} page
 * @param {string} name
 * @param {string} pfad
 * @param {boolean} intern
 * @param {string | null | undefined} farbschema
 * @param {string} [reiter]
 */
async function pruefeSeite(page, name, pfad, intern, farbschema, reiter) {
	if (intern) {
		// Der Scan liest die ganze Seite. Das Mahnwesen listet jede überfällige Ausleihe; an einer
		// gewachsenen Entwicklungsdatenbank braucht er dort mehr als die 30 s der Vorgabe.
		test.setTimeout(90_000);
		await uiLogin(page);
		await gehZu(page, pfad);
		if (reiter) await page.getByRole('tab', { name: reiter }).click();
	} else {
		await page.goto(pfad);
	}
	await zurRuhe(page);
	const dunkel = await page.evaluate(() =>
		document.documentElement.classList.contains('schema-dunkel')
	);
	expect(dunkel, `Farbschema von ${name}`).toBe(farbschema === 'dark');
	expect(await verstoesse(page), `${name} (${pfad})`).toEqual([]);
}

test.describe('axe: keine WCAG-A/AA-Verstöße', () => {
	// Ohne laufende Übergänge messen: Mitten in einer Einblendung liest axe gemischte
	// Farben (der Monitor wechselt Folien per Fade) und meldet Kontraste, die es im
	// Ruhezustand nicht gibt. Bewegung reduzieren ist ohnehin ein Nutzerzustand, den
	// die Anwendung tragen muss (basis.css).
	test.beforeEach(({ page }) => page.emulateMedia({ reducedMotion: 'reduce' }));
	for (const [name, pfad] of OEFFENTLICH) {
		test(`öffentlich · ${name}`, ({ page, colorScheme }) =>
			pruefeSeite(page, name, pfad, false, colorScheme));
	}
	// Der Monitor wechselt alle 15 s die Folie — und jede Folie hat eigene Farben. Ein
	// einzelner Scan sieht nur eine (lokal grün, CI rot am 09.09.2026: die Rangzahlen der
	// Folie „Beliebt" mit 1,84:1). Gescannt wird deshalb jede Folie, die sich zeigt, auch die
	// Folie „Heute" eines Plantags; Folien ohne Inhalt überspringt der Monitor selbst, dann
	// endet der Wechsel früher.
	test('öffentlich · Monitor, jede Folie', async ({ page }) => {
		test.setTimeout(120_000); // drei Folienwechsel à 15 s plus vier Scans
		await zeigeMonitorMitPlantag(page);
		await page.goto('/monitor');
		await zurRuhe(page);
		const anzeige = page.getByTestId('monitor-folie');
		const gesehen = new Set();
		/** @type {string[]} */
		const befunde = [];
		for (let i = 0; i < 4; i++) {
			const folie = (await anzeige.textContent())?.trim() ?? '';
			if (!gesehen.has(folie)) {
				gesehen.add(folie);
				for (const v of await verstoesse(page)) befunde.push(`${folie}: ${v}`);
			}
			if (gesehen.size === 4) break;
			try {
				await expect(anzeige).not.toHaveText(folie, { timeout: 20_000 });
			} catch {
				break; // nur diese eine Folie hat Inhalt — mehr gibt es nicht zu scannen
			}
			await zurRuhe(page);
		}
		expect([...gesehen], 'die Folie „Heute" des Plantags wurde gescannt').toContain(
			'Heute Büchertausch'
		);
		expect(befunde, `Monitor, Folien: ${[...gesehen].join(', ')}`).toEqual([]);
	});
	for (const [name, pfad, reiter] of INTERN) {
		test(`intern · ${name}`, ({ page, colorScheme }) =>
			pruefeSeite(page, name, pfad, true, colorScheme, reiter));
	}
});

// Dasselbe im dunklen Schema (stores/darstellung.svelte.js): Ohne Wahl folgt die Seite dem System,
// das Playwright hier auf dunkel stellt. Der Monitor steht immer dunkel und ist oben geprüft.
test.describe('axe: keine WCAG-A/AA-Verstöße im dunklen Schema', () => {
	test.use({ colorScheme: 'dark' });
	test.beforeEach(({ page }) => page.emulateMedia({ reducedMotion: 'reduce' }));
	for (const [name, pfad] of OEFFENTLICH) {
		test(`öffentlich · ${name}`, ({ page, colorScheme }) =>
			pruefeSeite(page, name, pfad, false, colorScheme));
	}
	for (const [name, pfad, reiter] of INTERN) {
		test(`intern · ${name}`, ({ page, colorScheme }) =>
			pruefeSeite(page, name, pfad, true, colorScheme, reiter));
	}
});

// Die Bestellhistorie zeigt ihre Zeilen erst mit einer Bestellung, und die Zeile ist ein Knopf: Eine
// eigene Beschriftung verdeckte ihren Inhalt (axe: label-content-name-mismatch), im Grundzustand der
// Testdatenbank fiele das nicht auf.
test('axe: Bestellhistorie mit einer Zeile, keine WCAG-A/AA-Verstöße', async ({ page }) => {
	test.setTimeout(90_000);
	await page.emulateMedia({ reducedMotion: 'reduce' });
	const { marke, aufraeumen } = seedBestellung();
	try {
		await uiLogin(page);
		await gehZu(page, '/bestellungen');
		await page.getByRole('tab', { name: 'Bestellhistorie', exact: true }).click();
		await expect(
			page.getByRole('button', { name: new RegExp(`${marke}.*Bestellung öffnen`) })
		).toBeVisible();
		await zurRuhe(page);
		expect(await verstoesse(page), 'Bestellhistorie').toEqual([]);
	} finally {
		aufraeumen();
	}
});

// Die Seite „Klassensätze" zeigt ihre Kacheln erst in einer aufgeklappten Klasse. Ob der Scan oben
// eine sieht, hängt an den Resten früherer Tests; eine Barriere an der Kachel wäre je nach Lauf rot
// oder grün. Klasse und Buch legt der Test deshalb selbst an.
for (const farbschema of /** @type {const} */ (['light', 'dark'])) {
	test.describe(`axe: Kacheln einer aufgeklappten Klasse, ${farbschema}`, () => {
		test.use({ colorScheme: farbschema });
		test.beforeEach(({ page }) => page.emulateMedia({ reducedMotion: 'reduce' }));

		test('keine WCAG-A/AA-Verstöße', async ({ page }) => {
			test.setTimeout(90_000);
			const s = uniqueSuffix();
			const klasse = '09X7';
			seedSQL(`
				WITH t AS (INSERT INTO buecher_titel (titel, ist_lernmittel)
				           VALUES ('E2E-Axe-Kachel ${s}', true) RETURNING id),
				kinder AS (INSERT INTO schueler (vorname, nachname, klasse, barcode_id, abgaenger_jahr)
				           SELECT 'Kind' || g, 'Axe-${s}', '${klasse}', 'S-AXE' || g || '${s}', 2030
				           FROM generate_series(1, 6) g RETURNING id, barcode_id),
				ex AS (INSERT INTO buecher_exemplare (titel_id, barcode_id)
				       SELECT t.id, 'B-AXE' || g || '${s}' FROM t, generate_series(1, 6) g RETURNING id, barcode_id)
				INSERT INTO ausleihen (exemplar_id, schueler_id, rueckgabe_frist)
				SELECT ex.id, kinder.id, CURRENT_DATE + 300
				FROM ex JOIN kinder ON substring(ex.barcode_id FROM 6) = substring(kinder.barcode_id FROM 6);
			`);
			try {
				await uiLogin(page);
				await gehZu(page, '/schulklassen');
				await page.getByLabel('Klasse suchen').fill(klasse);
				const karte = page.locator('.class-group').filter({ hasText: klasse });
				await expect(karte.locator('button[aria-expanded]')).toHaveAttribute(
					'aria-expanded',
					'true'
				);
				await expect(
					karte.getByRole('button', { name: new RegExp(`E2E-Axe-Kachel ${s}.*bearbeiten$`) })
				).toBeVisible();
				await zurRuhe(page);
				expect(await verstoesse(page), 'Klassensätze, aufgeklappt').toEqual([]);
			} finally {
				seedSQL(`
					DELETE FROM ausleihen WHERE exemplar_id IN (
						SELECT id FROM buecher_exemplare WHERE barcode_id LIKE 'B-AXE%${s}');
					DELETE FROM buecher_exemplare WHERE barcode_id LIKE 'B-AXE%${s}';
					DELETE FROM buecher_titel WHERE titel = 'E2E-Axe-Kachel ${s}';
					DELETE FROM leser WHERE barcode_id LIKE 'S-AXE%${s}';
				`);
			}
		});
	});
}

// Ohne Bild trägt die Katalogkachel Fach und Titel im Platzhalter. Die Testdaten haben kein solches
// Buch; lag der Platzhalter im Knopf mit dem Titel als Namen, meldete axe
// label-content-name-mismatch. Fach und Buch legt der Test deshalb selbst an.
for (const farbschema of /** @type {const} */ (['light', 'dark'])) {
	test.describe(`axe: Katalogkachel ohne Bild, ${farbschema}`, () => {
		test.use({ colorScheme: farbschema });
		test.beforeEach(({ page }) => page.emulateMedia({ reducedMotion: 'reduce' }));

		test('keine WCAG-A/AA-Verstöße', async ({ page }) => {
			test.setTimeout(90_000);
			const s = uniqueSuffix();
			const titel = `E2E-Axe-ohne-Bild ${s}`;
			seedSQL(`
				INSERT INTO systematik_kategorien (kuerzel, bezeichnung)
				VALUES ('AXO-${s}', 'E2E-Axe-Fach ${s}');
				WITH t AS (INSERT INTO buecher_titel (titel, subject)
				           VALUES ('${titel}', 'E2E-Axe-Fach ${s}') RETURNING id)
				INSERT INTO buecher_exemplare (titel_id, barcode_id) SELECT id, 'B-AXO-${s}' FROM t;
			`);
			try {
				await uiLogin(page);
				await gehZu(page, '/medienkatalog');
				await page.locator('#katalog-suchfeld').fill(titel);
				const karte = page
					.locator('[data-kachel]')
					.filter({ has: page.getByRole('heading', { level: 2, name: titel }) });
				await expect(karte).toHaveCount(1);
				await expect(karte.locator('img')).toHaveCount(0);
				await zurRuhe(page);
				expect(await verstoesse(page), 'Medienkatalog, Buch ohne Bild').toEqual([]);
			} finally {
				seedSQL(`
					DELETE FROM buecher_exemplare WHERE barcode_id = 'B-AXO-${s}';
					DELETE FROM buecher_titel WHERE titel = '${titel}';
					DELETE FROM systematik_kategorien WHERE kuerzel = 'AXO-${s}';
				`);
			}
		});
	});
}

test('Das Dokument ist Deutsch: <html lang="de">', async ({ page }) => {
	await page.goto('/');
	expect(await page.locator('html').getAttribute('lang')).toBe('de');
});

test('Gerüst: ein <main>, eine Überschrift, Skip-Link als erstes Fokusziel', async ({ page }) => {
	await uiLogin(page);
	/** @type {string[]} */
	const befunde = [];
	// Ein Reiter steht im selben Gerüst wie seine Seite.
	for (const [name, pfad] of INTERN.filter(([, , reiter]) => !reiter)) {
		await gehZu(page, pfad);
		await zurRuhe(page);
		const mains = await page.locator('main').count();
		if (mains !== 1) befunde.push(`${name}: ${mains} <main> statt genau einem`);
		if ((await page.locator('h1').count()) === 0) befunde.push(`${name}: kein <h1>`);
	}
	// Frisch geladen sitzt der Fokus auf <body>; das erste Tab muss auf dem Skip-Link
	// landen, sonst muss eine Tastaturnutzerin die ganze Seitenleiste durchtabben.
	// Gemessen wird NICHT an der Theke (/kiosk): Dort hält das Scanfeld den Fokus, und
	// das ist gewollt — ein Scanner tippt blind (scanner-pfad). Einstellungen hat keinen
	// Autofokus.
	await gehZu(page, '/einstellungen');
	await zurRuhe(page);
	await page.keyboard.press('Tab');
	const erstesZiel = await page.evaluate(() => {
		const a = document.activeElement;
		return a ? `${a.tagName.toLowerCase()} ${a.getAttribute('href') ?? ''}`.trim() : 'nichts';
	});
	if (erstesZiel !== 'a #hauptinhalt') befunde.push(`erstes Tab landet auf „${erstesZiel}"`);
	expect(befunde).toEqual([]);
});

// Der Kalender des Datumsfelds steht erst nach einem Klick im Bild, der Scan der Seiten sieht ihn
// nie. Geprüft werden Tage, Monats- und Jahresliste, hell und dunkel.
for (const farbschema of /** @type {const} */ (['light', 'dark'])) {
	test(`axe: offener Kalender des Datumsfelds, ${farbschema}`, async ({ page }) => {
		await page.emulateMedia({ reducedMotion: 'reduce', colorScheme: farbschema });
		await uiLogin(page);
		await gehZu(page, '/einstellungen');
		await einstellungsKategorie(page, 'LUSD & Versetzung').click();
		const bereich = page.getByTestId('sommerferien');
		await bereich.getByRole('button', { name: 'Kalender öffnen' }).first().click();
		const kalender = page.getByRole('dialog', { name: 'Datum wählen' });
		await expect(kalender).toBeVisible();
		/** @type {string[]} */
		const befunde = [];
		for (const ansicht of ['tage', 'monate', 'jahre']) {
			const menue = kalender.locator(`[data-menue="${ansicht}"]`);
			if (ansicht !== 'tage') await menue.click();
			await zurRuhe(page);
			for (const v of await verstoesse(page, '[aria-label="Datum wählen"]'))
				befunde.push(`${ansicht}: ${v}`);
			if (ansicht !== 'tage') await menue.click();
		}
		expect(befunde, `Kalender, ${farbschema}`).toEqual([]);
	});
}
