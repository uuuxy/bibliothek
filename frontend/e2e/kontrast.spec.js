import { test, expect } from '@playwright/test';
import { uiLogin, seedBestellbedarf, menuepunkt } from './helpers.js';
import { beobachteDatenanfragen, warteAufInhalt, pruefeNichtZuFruehGemessen } from './messhilfe.js';

// Gate gegen unlesbaren Text (WCAG 2.1 AA).
//
// Anlass (07.08.2026): Eine Messung über zehn Bildschirme fand 1.283 Textstellen unter
// dem Mindestkontrast — verursacht von genau ZWEI Palettenwerten, die fast den gesamten
// Sekundärtext trugen:
//
//   slate-400 #909094   2,58–3,18:1   609 Stellen
//   slate-500 #72777f   3,66–4,51:1   674 Stellen
//
// Bemerkenswert daran ist der zweite: #72777f besteht auf REINEM Weiß (4,51:1). Eine
// Prüfung gegen Weiß hätte "knapp bestanden" gemeldet — in dieser Anwendung steht Text
// aber auf surface (#faf9fd) und surface-container (#f1f0f4), und dort sind es 4,30 und
// 3,97. Deshalb misst dieser Test gegen die TATSÄCHLICHE Fläche im Baum, nicht gegen eine
// angenommene.
//
// Was er NICHT bewertet: Text über Bildern, Verläufen und halbtransparenten Flächen. Dort
// müsste man die Deckung zusammenrechnen, und ein geratener Wert wäre schlimmer als kein
// Wert — er würde entweder Fehlalarm schlagen oder echte Fälle verstecken. Die Zahl der
// übersprungenen Knoten steht in der Ausgabe, damit die Lücke sichtbar bleibt.
/** Menüpunkt, dazu ein Reiter darin. @type {[string, string?][]} */
const SEITEN = [
	['Mahnwesen'],
	['Medienkatalog'],
	['Leserdatei'],
	['Bestellungen'],
	['Systematik & Schlagworte', 'Signaturen'],
	['Systematik & Schlagworte', 'Schlagworte']
];

// Der Test bringt seinen Bestellbedarf selbst mit (wie bestellung-erreichbar.spec.js):
// Die Liveness-Schwelle unten (> 300 Textknoten) hing sonst an Daten, die ANDERE Tests
// liegen ließen — seit Lernmittel eine Spalte ist (Migration 093), war die Bestellungen-
// Seite in der CI leer und die Zählung stand bei 298 (02.09.2026).
/** @type {(() => void) | undefined} */
let aufraeumen;
test.beforeEach(() => {
	aufraeumen = seedBestellbedarf();
});
test.afterEach(() => {
	aufraeumen?.();
	aufraeumen = undefined;
});

/**
 * Zählt, was die Messung ansieht: sichtbare Elemente mit eigenem Text. Das Warten davor und
 * die Gegenprobe danach (messhilfe.js) zählen damit dasselbe wie die Messung.
 * @param {import('@playwright/test').Page} page
 */
const textstellen = (page) => () =>
	page.evaluate(
		() =>
			[...document.querySelectorAll('main *')].filter(
				(el) =>
					/** @type {HTMLElement} */ (el).offsetParent &&
					[...el.childNodes].some((k) => k.nodeType === 3 && k.textContent?.trim())
			).length
	);

test('Text erfüllt den WCAG-AA-Mindestkontrast', async ({ page }) => {
	const anfragen = beobachteDatenanfragen(page);
	const zaehle = textstellen(page);
	await uiLogin(page);

	/** @type {string[]} */
	const verstoesse = [];
	let geprueft = 0;
	let uebersprungen = 0;

	// Die Gruppe „System“ ist zu, bis jemand sie aufklappt.
	await page.getByRole('button', { name: 'System', exact: true }).click();
	for (const [menue, reiter] of SEITEN) {
		const seite = reiter ?? menue;
		// Ohne Wächter „wenn vorhanden": Fehlt ein Menüpunkt, fehlt eine Messung, und der
		// Test wird rot statt die Seite zu überspringen.
		const ziel = menuepunkt(page, menue);
		await ziel.click();
		// Auf den Navigationszustand warten, nicht auf eine Zeitspanne: Die Seite muss
		// wirklich stehen, sonst misst der Test den vorigen Bildschirm.
		await expect(ziel).toHaveAttribute('aria-current', 'page');
		if (reiter) await page.getByRole('tab', { name: reiter }).click();
		await page.locator('main').first().waitFor();
		const gemessen = await warteAufInhalt(anfragen, zaehle);

		const ergebnis = await page.evaluate(() => {
			const leuchtdichte = (/** @type {string} */ rgb) => {
				const teile = rgb.match(/[\d.]+/g);
				if (!teile) return null;
				const [r, g, b] = teile
					.map(Number)
					.slice(0, 3)
					.map((v) => {
						const c = v / 255;
						return c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
					});
				return 0.2126 * r + 0.7152 * g + 0.0722 * b;
			};

			// Nur eine DECKENDE Fläche zählt. Bild, Verlauf oder Teiltransparenz → null,
			// der Knoten wird nicht bewertet.
			const flaeche = (/** @type {Element} */ el) => {
				let e = /** @type {Element|null} */ (el);
				while (e) {
					const st = getComputedStyle(e);
					if (st.backgroundImage && st.backgroundImage !== 'none') return null;
					const bg = st.backgroundColor;
					if (bg && bg !== 'rgba(0, 0, 0, 0)') {
						if (!bg.startsWith('rgb(')) return null; // rgba/oklab mit Deckung < 1
						return bg;
					}
					e = e.parentElement;
				}
				return 'rgb(255, 255, 255)';
			};

			/** @type {string[]} */
			const treffer = [];
			let n = 0;
			let weg = 0;

			for (const el of document.querySelectorAll('main *')) {
				if (!(/** @type {HTMLElement} */ (el).offsetParent)) continue;
				const text = [...el.childNodes]
					.filter((k) => k.nodeType === 3 && k.textContent?.trim())
					.map((k) => k.textContent?.trim())
					.join(' ');
				if (!text) continue;

				const st = getComputedStyle(el);
				const bg = flaeche(el);
				if (!bg || !st.color.startsWith('rgb(')) {
					weg++;
					continue;
				}
				n++;

				const px = Number.parseFloat(st.fontSize);
				const fett = Number.parseInt(st.fontWeight, 10) >= 700;
				// WCAG: grosser Text (>= 24px, oder >= 18.66px und fett) darf auf 3:1.
				const soll = px >= 24 || (px >= 18.66 && fett) ? 3 : 4.5;

				const l1 = leuchtdichte(st.color);
				const l2 = leuchtdichte(bg);
				if (l1 === null || l2 === null) {
					weg++;
					continue;
				}
				const wert = (Math.max(l1, l2) + 0.05) / (Math.min(l1, l2) + 0.05);
				if (wert < soll) {
					treffer.push(
						`${st.color} auf ${bg} → ${wert.toFixed(2)}:1 (nötig ${soll}, ${Math.round(px)}px) „${text.slice(0, 40)}"`
					);
				}
			}
			return { treffer, n, weg };
		});

		await pruefeNichtZuFruehGemessen(page, anfragen, zaehle, gemessen, seite);

		geprueft += ergebnis.n;
		uebersprungen += ergebnis.weg;
		for (const t of ergebnis.treffer) verstoesse.push(`[${seite}] ${t}`);
	}

	// Aussagekraft-Untergrenze über alle Seiten, gemessen an einer frischen Datenbank (96 Knoten);
	// was andere Tests anlegen, kommt dazu. Eine Zahl je Seite gibt es nicht: Dass eine einzelne
	// Seite ohne ihren Inhalt gemessen wird, hält die Gegenprobe nach jeder Messung fest.
	expect(geprueft, 'zu wenige Textknoten erfasst — greift der Test noch?').toBeGreaterThan(80);

	expect(
		verstoesse,
		`Text unter WCAG-AA-Mindestkontrast (${geprueft} Knoten geprüft, ${uebersprungen} nicht bewertbar):\n  ` +
			verstoesse.slice(0, 15).join('\n  ')
	).toEqual([]);
});
