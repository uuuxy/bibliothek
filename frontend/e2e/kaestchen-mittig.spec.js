import { test, expect } from '@playwright/test';
import {
	uiLogin,
	seedSQL,
	querySQL,
	uniqueSuffix,
	seedTitelMitExemplar,
	raeumtNachJedemFallAuf
} from './helpers.js';

// M3 Lists, „Leading element alignment (vertical): Center“ (unter 88 dp Zeilenhöhe). Das Kästchen
// einer Tabellenzeile stand auf der Grundlinie des Textes statt in der Mitte, rund 8 px zu hoch.
// Gemessen wird im Browser, weil erst dort die Zeilenbox entsteht; geprüft wird jedes Kästchen
// in einer Zelle, nicht eine Liste bekannter Stellen.
// Richtig steht die Kastenmitte auf der Mitte der Kleinbuchstaben daneben, gemessen 1,4 bis 1,6 px
// unter der Zellmitte; 3 px lassen dafür Raum und trennen sicher von den 8 px des Fehlers.
const SPIELRAUM = 3;

const angelegt = raeumtNachJedemFallAuf(test);

/** Abstand der Kastenmitte von der Mitte ihrer Zelle, je Kästchen in einer Tabellenzelle. */
const MESSEN = () =>
	[...document.querySelectorAll('td [data-welle], th [data-welle]')]
		.map((huelle) => {
			const kasten = huelle.querySelector('[aria-hidden="true"]')?.getBoundingClientRect();
			const zelle = /** @type {HTMLElement} */ (huelle.closest('td, th'));
			const z = zelle.getBoundingClientRect();
			const unten = Number.parseFloat(getComputedStyle(zelle).borderBottomWidth) || 0;
			if (!kasten || kasten.height === 0) return null;
			return {
				name: huelle.querySelector('input')?.getAttribute('aria-label') ?? '(namenlos)',
				abstand:
					Math.round((kasten.top + kasten.height / 2 - (z.top + (z.height - unten) / 2)) * 10) / 10
			};
		})
		.filter(Boolean);

/**
 * @param {import('@playwright/test').Page} page
 * @param {string} ort
 */
async function pruefe(page, ort) {
	const gemessen = await page.evaluate(MESSEN);
	expect(gemessen.length, `${ort}: kein Kästchen in einer Zelle gemessen`).toBeGreaterThan(1);
	const schief = gemessen.filter((k) => Math.abs(/** @type {any} */ (k).abstand) > SPIELRAUM);
	expect(
		schief,
		`${ort}: Kästchen, deren Mitte mehr als ${SPIELRAUM} px neben der Zellmitte liegt`
	).toEqual([]);
}

test('Kästchen stehen in Tabellenzeilen senkrecht in der Mitte', async ({ page }) => {
	const s = uniqueSuffix();
	const vorname = `Km${s}`;
	const titel = `Kaestchenprobe ${s}`;
	seedTitelMitExemplar(angelegt, titel);
	seedSQL(`
		INSERT INTO schueler (vorname, nachname, klasse, barcode_id, geburtsdatum, abgaenger_jahr)
		SELECT '${vorname}', 'Probe' || n, '7A', 'KM-${s}-' || n, '2012-01-01', 2030
		FROM generate_series(1, 2) n;
	`);
	angelegt.leser.push(
		...querySQL(
			`SELECT string_agg(id::text, ',') FROM schueler WHERE barcode_id LIKE 'KM-${s}-%'`
		).split(',')
	);

	await uiLogin(page);
	await page.goto('/schuelerdatei');
	await page.getByRole('searchbox', { name: 'Leser suchen' }).fill(vorname);
	await expect(
		page.getByRole('checkbox', { name: `${vorname} Probe2 für den Ausweisdruck auswählen` })
	).toBeVisible();
	await pruefe(page, 'Leserdatei');

	await page.goto('/medienkatalog');
	await page.getByRole('tab', { name: 'Titel-Verwaltung' }).click();
	await page.getByPlaceholder('Titel, Autor oder ISBN eingeben …').fill(titel);
	await expect(page.getByRole('checkbox', { name: 'Buch auswählen' })).toHaveCount(1);
	await pruefe(page, 'Titel-Verwaltung');
});
