import { test, expect } from '@playwright/test';
import { uiLogin, oeffneSystematik, seedSQL, uniqueSuffix } from './helpers.js';
import { beobachteDatenanfragen, warteAufInhalt, pruefeNichtZuFruehGemessen } from './messhilfe.js';

// Gate aus dem M3-Typografie-Audit vom 25.08.2026 (Bericht aufgelöst, Historie in git log):
// Lesetext liegt auf der Skala, nicht eine Stufe darunter. Gemessen wird im
// Browser mit getComputedStyle — die statische Inventur hat bei Schriftgrößen
// zweimal gelogen (Klassen in Variablen, Vererbung).
//
// Regeln (aus den M3-Rollen, Herleitung im Audit):
//   - Zellen-Text (td):   >= 14 px (body-medium) — Klasse, Barcode, Datum, Status
//     sind das, was man beim Arbeiten ABLIEST, kein Beiwerk.
//   - Tabellenkopf (th):  >= 14 px (title-small, Googles Token für den Kopf der Datentabelle)
//   - Knopf-Text:         >= 14 px (M3 kennt keinen 12-px-Knopf)
//   - h2/h3:              >= 16 px
//   - Schriftgewicht:     <= 700 überall (800/900 gibt es in M3 nicht)
// Ausnahme: die PILLE (Chip/Badge/Tag) — erkannt an der gemessenen GESTALT
// (getönte Fläche + Eckenradius), nicht an Markern im Markup: Marker in den
// geduldeten Dateien hätten die Dateigrößen-Ratsche gerissen, und eine getönte
// runde Fläche IST die Chip-Bauform. Kurzinhalt (<= 4 Zeichen, Zähler-Badge)
// darf 11 px (label-small), Chip-Text 12 px (M3-dense). Der Cover-Platzhalter
// der Theke (Zeichnung, laut Audit keine UI) fällt als getönte Fläche mit
// Radius ebenfalls unter diese Regel.
const MESSE_TYPO = () => {
	/** @type {string[]} */
	const verstoesse = [];
	const wurzel = document.querySelector('main') ?? document.body;
	const walker = document.createTreeWalker(wurzel, NodeFilter.SHOW_TEXT);
	let knoten;
	let geprueft = 0;
	while ((knoten = walker.nextNode())) {
		const text = (knoten.textContent ?? '').trim();
		if (!text) continue;
		const el = knoten.parentElement;
		if (!el || el.closest('svg, script, style')) continue;
		// Die Ausweis-Vorschau im Designer ist die maßstäbliche ZEICHNUNG einer Plastikkarte
		// (85,6 × 54 mm), skaliert aufs Bildschirmformat — kein Bedienelement. Ihre 5 bis
		// 10 px sind das, was später auf der Karte steht; sie zu vergrößern hieße, den Druck
		// zu verfälschen. Dieselbe Ausnahme wie der Cover-Platzhalter der Theke.
		if (el.closest('[data-ausweis-vorschau]')) continue;
		const rect = el.getBoundingClientRect();
		if (rect.width === 0 || rect.height === 0) continue;
		const stil = getComputedStyle(el);
		if (stil.visibility === 'hidden' || stil.display === 'none') continue;
		geprueft++;

		const groesse = parseFloat(stil.fontSize);
		const gewicht = parseInt(stil.fontWeight, 10);
		const kurz = text.length > 40 ? `${text.slice(0, 40)}…` : text;

		if (gewicht > 700) {
			verstoesse.push(`Gewicht ${gewicht} (M3: max 500/700): "${kurz}"`);
		}

		// Pille: getönte Fläche + Radius, gesucht vom Textknoten aufwärts bis zur
		// Zelle/zum Knopf. Zähler (<= 4 Zeichen) sind Badges, sonst Chip-Text.
		let pille = null;
		for (let p = el; p; p = p.parentElement) {
			// Grenze VOR der Signatur: der M3-Knopf ist selbst eine getönte Pille —
			// sein Text bleibt trotzdem Knopf-Text (>= 14), kein Chip.
			if (p.matches('td, th, button, main')) break;
			const ps = getComputedStyle(p);
			const radius = parseFloat(ps.borderRadius) || 0;
			const bg = ps.backgroundColor;
			if (radius >= 4 && bg && bg !== 'transparent' && !bg.startsWith('rgba(0, 0, 0, 0)')) {
				pille = p;
				break;
			}
		}

		let mindest = 0;
		let rolle = '';
		if (pille) {
			mindest = text.length <= 4 ? 11 : 12;
			rolle = text.length <= 4 ? 'Badge' : 'Chip';
		} else if (el.closest('td')) {
			mindest = 14;
			rolle = 'td';
		} else if (el.closest('th')) {
			mindest = 14;
			rolle = 'th';
		} else if (el.closest('h2, h3')) {
			mindest = 16;
			rolle = 'h2/h3';
		} else if (el.closest('button')) {
			mindest = 14;
			rolle = 'Knopf';
		}
		if (mindest && groesse < mindest) {
			verstoesse.push(`${rolle} ${groesse}px < ${mindest}: "${kurz}"`);
		}
	}
	return { verstoesse: [...new Set(verstoesse)].slice(0, 20), geprueft };
};

// Ohne eine Klasse mit Klassensatz gäbe es nichts aufzuklappen; der Test legt sich eine an.
const s = uniqueSuffix();
test.beforeEach(() => {
	seedSQL(`
		WITH t AS (INSERT INTO buecher_titel (titel, ist_lernmittel)
		           VALUES ('E2E-Typo-Kachel ${s}', true) RETURNING id),
		kinder AS (INSERT INTO schueler (vorname, nachname, klasse, barcode_id, abgaenger_jahr)
		           SELECT 'Kind' || g, 'Typo-${s}', '09X8', 'S-TYPO' || g || '${s}', 2030
		           FROM generate_series(1, 6) g RETURNING id, barcode_id),
		ex AS (INSERT INTO buecher_exemplare (titel_id, barcode_id)
		       SELECT t.id, 'B-TYPO' || g || '${s}' FROM t, generate_series(1, 6) g RETURNING id, barcode_id)
		INSERT INTO ausleihen (exemplar_id, schueler_id, rueckgabe_frist)
		SELECT ex.id, kinder.id, CURRENT_DATE + 300
		FROM ex JOIN kinder ON substring(ex.barcode_id FROM 7) = substring(kinder.barcode_id FROM 7);
	`);
});
test.afterEach(() => {
	seedSQL(`
		DELETE FROM ausleihen WHERE exemplar_id IN (
			SELECT id FROM buecher_exemplare WHERE barcode_id LIKE 'B-TYPO%${s}');
		DELETE FROM buecher_exemplare WHERE barcode_id LIKE 'B-TYPO%${s}';
		DELETE FROM buecher_titel WHERE titel = 'E2E-Typo-Kachel ${s}';
		DELETE FROM leser WHERE barcode_id LIKE 'S-TYPO%${s}';
	`);
});

test('Lesetext liegt auf der M3-Skala (td 14, th 14, Knopf 14, h2/h3 16, Gewicht <= 700)', async ({
	page
}) => {
	test.setTimeout(300_000);
	const anfragen = beobachteDatenanfragen(page);
	const zaehle = async () => (await page.evaluate(MESSE_TYPO)).geprueft;
	await uiLogin(page);

	// Geprüft wird JEDE Verwaltungsseite, nicht eine Auswahl. Bis zum 04.09.2026 standen
	// hier sechs Ansichten — der Standard-Reiter des Druck-Centers war nicht dabei, und
	// genau dort trugen drei Schritt-Überschriften 14 px (Absprache: „die Schrift bei den
	// Überschriften ist wieder mega klein"). Eine Ratsche, die eine Liste von Bildschirmen
	// abgeht, wächst nicht mit der Anwendung; sie muss den Bestand abgehen.
	/** @type {{ name: string, oeffne: () => Promise<void> }[]} */
	const ansichten = [
		{ name: 'Medienkatalog', oeffne: () => page.goto('/medienkatalog') },
		{
			name: 'Medienkatalog › Titel-Verwaltung',
			oeffne: async () => {
				await page.goto('/medienkatalog');
				await page.getByRole('tab', { name: 'Titel-Verwaltung' }).click();
			}
		},
		{
			name: 'Systematik & Schlagworte › Signaturen',
			oeffne: () => oeffneSystematik(page, 'Signaturen')
		},
		{
			name: 'Systematik & Schlagworte › Schlagworte',
			oeffne: () => oeffneSystematik(page, 'Schlagworte')
		},
		{ name: 'Druck-Center', oeffne: () => page.goto('/druck-center') },
		{
			name: 'Druck-Center › Fehlende Etiketten',
			oeffne: async () => {
				await page.goto('/druck-center');
				await page.getByRole('tab', { name: /Fehlende Etiketten/ }).click();
			}
		},
		{
			name: 'Druck-Center › Ausweis-Design',
			oeffne: async () => {
				await page.goto('/druck-center');
				await page.getByRole('tab', { name: /Ausweis-Design/ }).click();
			}
		},
		{ name: 'Klassensätze', oeffne: () => page.goto('/schulklassen') },
		{
			// Aufgeklappt, sonst sind die Buch-Kacheln gar nicht im Baum. Genau daran ist der
			// Detektor am 04.09.2026 vorbeigelaufen: Lokal war keine Klasse offen, in der CI
			// hatte ein früherer Test eine geöffnet — die Abdeckung hing an der Reihenfolge
			// der Testdateien statt an diesem Test.
			name: 'Klassensätze › Klasse aufgeklappt',
			oeffne: async () => {
				await page.goto('/schulklassen');
				const knopf = page.locator('.class-group button[aria-expanded]').first();
				await knopf.waitFor();
				if ((await knopf.getAttribute('aria-expanded')) !== 'true') await knopf.click();
				await page.locator('[id^="klassensatz-"] h3').first().waitFor();
			}
		},
		{ name: 'Leserdatei', oeffne: () => page.goto('/schuelerdatei') },
		{ name: 'Mahnwesen', oeffne: () => page.goto('/mahnwesen') },
		{ name: 'Abgänger', oeffne: () => page.goto('/abgaenger') },
		{ name: 'Schuljahreswechsel', oeffne: () => page.goto('/schuljahr') },
		{ name: 'Anfragen', oeffne: () => page.goto('/anfragen') },
		{ name: 'Bestellungen', oeffne: () => page.goto('/bestellungen') },
		{
			name: 'Bestellungen › Bestellhistorie',
			oeffne: async () => {
				await page.goto('/bestellungen');
				await page.getByRole('tab', { name: /Bestellhistorie/ }).click();
			}
		},
		{ name: 'Inventur', oeffne: () => page.goto('/inventur') },
		{ name: 'Statistiken', oeffne: () => page.goto('/statistiken') },
		{ name: 'System-Logs', oeffne: () => page.goto('/system-logs') },
		{ name: 'Benutzer & Rechte', oeffne: () => page.goto('/berechtigungen') },
		{ name: 'Einstellungen', oeffne: () => page.goto('/einstellungen') },
		{ name: 'Mein Portal', oeffne: () => page.goto('/kollegium-portal') }
	];

	// Abweichung mit Grund (docs/sweeps.md, Typography): Der Querverweis unter einem Schlagwort
	// bleibt 12 px, eine Stufe unter dem Schlagwort. Geduldet wird nur diese Zeile in dieser Größe.
	const geduldet =
		/^\[Systematik & Schlagworte › Schlagworte\] td 12px < 14: "(auch: |Verweis auf „)/;
	const alle = [];
	let geprueftGesamt = 0;
	for (const a of ansichten) {
		await a.oeffne();
		await page.locator('main').first().waitFor();
		const gemessen = await warteAufInhalt(anfragen, zaehle);
		const { verstoesse, geprueft } = await page.evaluate(MESSE_TYPO);
		await pruefeNichtZuFruehGemessen(page, anfragen, zaehle, gemessen, a.name);
		geprueftGesamt += geprueft;
		for (const v of verstoesse) {
			const zeile = `[${a.name}] ${v}`;
			if (!geduldet.test(zeile)) alle.push(zeile);
		}
	}

	// Nulllauf-Wächter: Wenn kaum Text gemessen wurde, prüft der Test nichts.
	expect(geprueftGesamt, 'gemessene Textknoten').toBeGreaterThan(300);
	expect(alle, `${alle.length}+ Typografie-Verstöße:\n  ${alle.join('\n  ')}`).toEqual([]);
});

// Namen nach DIN 91379 tragen Buchstaben jenseits des westeuropäischen Bereichs. Roboto hat sie,
// gebündelt war aber nur der westeuropäische Teil, und der Browser nahm diese Buchstaben aus der
// Systemschrift. Gemessen wird am Zeichen: Kommt es aus Roboto, ist es mit jeder Ersatzschrift
// gleich breit; fehlt es dort, setzt der Browser es einmal aus monospace und einmal aus serif.
test('Namen mit ş, ł, đ und ễ stehen in Roboto, nicht in der Systemschrift', async ({ page }) => {
	await uiLogin(page);
	const breiten = await page.evaluate(async () => {
		const zeichen = ['ş', 'ğ', 'ł', 'đ', 'č', 'ễ'];
		await document.fonts.load('400 32px Roboto', zeichen.join(''));
		const leinwand = /** @type {CanvasRenderingContext2D} */ (
			document.createElement('canvas').getContext('2d')
		);
		return zeichen.map((z) => {
			leinwand.font = '400 32px Roboto, monospace';
			const mitMonospace = leinwand.measureText(z).width;
			leinwand.font = '400 32px Roboto, serif';
			return { z, mitMonospace, mitSerif: leinwand.measureText(z).width };
		});
	});
	for (const { z, mitMonospace, mitSerif } of breiten) {
		expect(mitMonospace, `„${z}“ kommt aus Roboto`).toBe(mitSerif);
	}
});
