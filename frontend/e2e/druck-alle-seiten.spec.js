// Zwei Wege aufs Papier. Der Druck des Browsers (Strg+P) trägt alle Zeilen: Der Rahmen der
// Anwendung hat am Bildschirm die Höhe des Fensters; behält er sie auf Papier, endet eine lange
// Seite nach dem ersten Blatt. „Liste drucken" im Fehlbestandsbericht zeigt ein PDF mit dem, was
// noch zu suchen ist.

import { test, expect } from '@playwright/test';
import { uiLogin, gedruckteListe } from './helpers.js';

const ZEILEN = 150;
const LANG =
	'Elemente der Mathematik 7 – Gymnasium G9 Hessen: Schülerband mit Lösungen zu den Kontrollaufgaben';

/** @param {number} i */
const kennung = (i) => `00000000-0000-4000-8000-${String(i).padStart(12, '0')}`;

/**
 * Läuft im Browser: über wie viele Zeilen der Text des Elements geht und ob davon etwas
 * abgeschnitten ist.
 * @param {Element} el
 */
function lage(el) {
	const bereich = document.createRange();
	bereich.selectNodeContents(el);
	return {
		zeilen: new Set([...bereich.getClientRects()].map((r) => Math.round(r.top))).size,
		abgeschnitten: el.scrollWidth > el.clientWidth
	};
}

/**
 * Öffnet den Fehlbestandsbericht einer früheren Inventur. Er kommt aus einer Attrappe:
 * Gemessen wird der Ausdruck, nicht die Inventur.
 * @param {import('@playwright/test').Page} page
 * @param {any[]} eintraege
 */
async function oeffneBericht(page, eintraege) {
	await page.route('**/api/inventur/abgeschlossen', (route) =>
		route.fulfill({
			json: {
				laeufe: [
					{
						session_id: 'druck-probe',
						label: 'Druckprobe',
						abgeschlossen_am: '2026-10-01T10:00:00Z',
						erfasst: 10,
						verluste: eintraege.length,
						verworfen: false
					}
				],
				weitere: 0,
				naechste_seite: ''
			}
		})
	);
	await page.route('**/api/inventur/fehlbestand*', (route) => route.fulfill({ json: eintraege }));
	await page.goto('/inventur');
	await page.getByRole('button', { name: 'Fehlbestand' }).click();
}

test('Der Fehlbestandsbericht druckt alle Zeilen', async ({ page }) => {
	await uiLogin(page);
	await oeffneBericht(
		page,
		Array.from({ length: ZEILEN }, (_, i) => ({
			exemplar_id: kennung(i),
			barcode_id: `DRUCK-${String(i + 1).padStart(3, '0')}`,
			signatur: `SIG ${String(i + 1).padStart(3, '0')}`,
			titel: `Drucktitel Nummer ${i + 1}`,
			autor: 'Autor'
		}))
	);
	const letzteZeile = page.getByText(`Drucktitel Nummer ${ZEILEN}`, { exact: true });
	await letzteZeile.waitFor({ state: 'attached' });

	await page.emulateMedia({ media: 'print' });

	// Kein Vorfahr schneidet die letzte Zeile ab.
	const schneidetAb = await letzteZeile.evaluate((zeile) => {
		const unten = zeile.getBoundingClientRect().bottom;
		const treffer = [];
		for (let el = zeile.parentElement; el; el = el.parentElement) {
			if (getComputedStyle(el).overflowY === 'visible') continue;
			if (unten > el.getBoundingClientRect().bottom + 1) {
				treffer.push(`${el.tagName.toLowerCase()}.${String(el.className).slice(0, 60)}`);
			}
		}
		return treffer;
	});
	expect(schneidetAb, 'Vorfahren, die die letzte Zeile im Druck abschneiden').toEqual([]);

	// Und der Ausdruck selbst: 150 Zeilen passen nicht auf drei Seiten.
	const pdf = await page.pdf({ format: 'A4' });
	const seiten = (pdf.toString('latin1').match(/\/Type\s*\/Page\b(?!s)/g) ?? []).length;
	expect(seiten, 'Seiten im Ausdruck').toBeGreaterThan(3);
});

// Auf der Liste steht nur, was noch zu suchen ist. Ein langer Titel steht dort ganz: Auf dem
// Papier führt kein Weg zum abgeschnittenen Rest.
test('„Liste drucken" im Fehlbestandsbericht: offene Exemplare, ganzer Titel, Kästchen', async ({
	page
}) => {
	await uiLogin(page);
	await oeffneBericht(page, [
		{
			exemplar_id: kennung(1),
			barcode_id: 'DRUCK-001',
			signatur: 'Ma 7.1',
			titel: LANG,
			autor: 'Griesel, Heinz'
		},
		{
			exemplar_id: kennung(2),
			barcode_id: 'DRUCK-002',
			signatur: 'Bel SCH',
			titel: 'Der Vorleser',
			autor: 'Schlink, Bernhard',
			gefunden_am: '2026-10-05T09:00:00+02:00'
		},
		// Ohne exemplar_id: schon endgültig gelöscht, zu suchen gibt es nichts mehr.
		{ barcode_id: 'DRUCK-003', signatur: 'Ek 0.1', titel: 'Diercke Weltatlas', autor: '' }
	]);

	// Am Bildschirm gehört die übrige Breite dem Titel, nicht Signatur und Barcode. Signatur und
	// Titel sind Knöpfe zum Sortieren, ihr Kopf heißt nach dem Knopf „Nach … sortieren“.
	const tabelle = page.getByRole('table', { name: 'Fehlbestand' });
	/** @param {string} name */
	const breite = async (name) =>
		(
			await tabelle
				.getByRole('columnheader', { name: new RegExp(`^(Nach )?${name}( |$)`) })
				.boundingBox()
		)?.width ?? 0;
	expect(await breite('Titel'), 'Breite der Titelspalte').toBeGreaterThan(
		(await breite('Signatur')) + (await breite('Barcode'))
	);
	// Der lange Titel läuft um und steht ganz da: Gekürzt wäre der Rest ohne Maus nicht zu lesen.
	const amSchirm = await tabelle.getByText(LANG, { exact: true }).evaluate(lage);
	expect(amSchirm.zeilen, 'Zeilen des langen Titels am Bildschirm').toBeGreaterThan(1);
	expect(amSchirm.abgeschnitten, 'der Titel ist am Bildschirm abgeschnitten').toBe(false);

	const liste = await gedruckteListe(page, page.getByRole('button', { name: 'Liste drucken' }));
	expect(liste.titel).toBe('Fehlbestand');
	expect(liste.nebenzeile).toContain(
		'Druckprobe · als Verlust gebucht: 3 · bereits geklärt: 2 · noch offen: 1'
	);
	expect(liste.spalten.at(-1)?.art, 'das Kästchen zum Abhaken').toBe('kaestchen');
	expect(liste.zeilen).toHaveLength(1);
	const zellen = 'zellen' in liste.zeilen[0] ? liste.zeilen[0].zellen : [];
	expect(zellen).toContain('DRUCK-001');
	expect(zellen, 'der Titel steht ganz auf dem Blatt').toContain(LANG);
});
