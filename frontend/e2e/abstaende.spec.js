// Gate: Rand der Arbeitsfläche je Fensterklasse nach Material 3 (Breakpoints).
//
// Googles Fensterklassen: compact unter 600 dp, medium 600–839, expanded 840–1199, large
// 1200–1599, extra-large ab 1600. „In compact layouts, use 16dp margins"; „Medium layouts have
// margins of 24dp", ebenso expanded, large und extra-large. Gemessen wird der Abstand des Inhalts
// vom Rand der Arbeitsfläche rechts der Navigation, je Klasse an einer Breite und an der Grenze
// 599/600, an der Tailwinds sm jetzt beginnt (styles/theme-mass.css).
// Sieht nicht: den Rand auf der rechten Seite (dort liegt der Rollbalken), Seiten außerhalb der
// Anwendung (Anmeldung, Katalog) und die übrigen Abstände innerhalb der Seiten; die Skala der Abstände
// hält frontend-hygiene-abstaende.
import { test, expect } from '@playwright/test';
import { uiLogin, gehZu, seedSQL, uniqueSuffix, einstellungsKategorie } from './helpers.js';

/** Abstand vom Rand der Arbeitsfläche bis zum Inhalt. Läuft im Browser. */
function messeRand() {
	const main = document.getElementById('hauptinhalt');
	const flaeche = main?.parentElement;
	if (!main || !flaeche) return null;
	const inhalt = main.getBoundingClientRect().left + parseFloat(getComputedStyle(main).paddingLeft);
	return Math.round(inhalt - flaeche.getBoundingClientRect().left);
}

for (const [klasse, breite, soll] of /** @type {const} */ ([
	['compact', 400, 16],
	['compact an der Grenze', 599, 16],
	['medium an der Grenze', 600, 24],
	['medium', 700, 24],
	['expanded', 1000, 24],
	['large', 1400, 24],
	['extra-large', 1700, 24]
])) {
	test(`Rand der Arbeitsfläche ${soll} dp bei ${klasse} (${breite} px)`, async ({ page }) => {
		await page.setViewportSize({ width: breite, height: 900 });
		await uiLogin(page);
		for (const pfad of ['/schuelerdatei', '/bestellungen', '/einstellungen']) {
			await gehZu(page, pfad);
			await expect(page.locator('#hauptinhalt')).toBeVisible();
			expect(await page.evaluate(messeRand), `${pfad} bei ${breite} px`).toBe(soll);
		}
	});
}

// Den Rand setzt der Rahmen einmal (docs/sweeps.md, Layout, Spacing). Drei Reiter setzten ihn ein
// zweites Mal; ihr Inhalt sprang beim Umschalten 24 px nach innen, die Nachbarreiter nicht.
test('Der Inhalt eines Reiters beginnt an der Kante der Reiterleiste', async ({ page }) => {
	await page.setViewportSize({ width: 1366, height: 900 });
	await uiLogin(page);
	/** @type {[string, string, (p: import('@playwright/test').Page) => import('@playwright/test').Locator][]} */
	const faelle = [
		[
			'/bestellungen',
			'Wareneingang',
			(p) => p.getByRole('heading', { name: 'Wareneingang', exact: true }).locator('..')
		],
		[
			'/system-logs',
			'Theken-Auskunft',
			(p) => p.getByRole('heading', { name: 'Wem gehörte dieses Buch?' })
		],
		[
			'/medienkatalog',
			'Titel-Verwaltung',
			(p) => p.locator('#titelverwaltung-suchfeld').locator('..')
		]
	];
	for (const [pfad, reiter, ziel] of faelle) {
		await gehZu(page, pfad);
		await page.getByRole('tab', { name: new RegExp(`^${reiter}`) }).click();
		await expect(ziel(page)).toBeVisible();
		const leiste = await page.getByRole('tablist').first().boundingBox();
		const inhalt = await ziel(page).boundingBox();
		expect
			.soft(Math.round(inhalt?.x ?? -1), `${pfad} › ${reiter}`)
			.toBe(Math.round(leiste?.x ?? -2));
	}
});

// ui/Tabelle trägt einen eigenen Rand von 4 px. Außerhalb der Tailwind-Schichten schlüge er den Abstand
// des Behälters, und das Feld darunter klebte an der letzten Linie.
test('Unter einer Tabelle steht der Abstand, den ihr Behälter setzt', async ({ page }) => {
	await uiLogin(page);
	await gehZu(page, '/einstellungen');
	await page.getByRole('button', { name: /^LUSD & Versetzung/ }).click();
	const luecke = await page.getByRole('table', { name: 'Sommerferien je Jahr' }).evaluate((t) => {
		const unten = t.getBoundingClientRect().bottom;
		return Math.round((t.nextElementSibling?.getBoundingClientRect().top ?? unten) - unten);
	});
	expect(luecke, 'space-y-4 am Abschnitt „Sommerferien“').toBe(16);
});

// Die Linie gehört unter den Abschnitt (divide-y): Steht der Abstand nur über dem nächsten, sitzen die
// letzten Knöpfe auf ihr.
test('„LUSD & Versetzung“: kein Abschnitt steht auf der Linie zum nächsten', async ({ page }) => {
	await uiLogin(page);
	await gehZu(page, '/einstellungen');
	await einstellungsKategorie(page, 'LUSD & Versetzung').click();
	const luecken = await page
		.getByRole('table', { name: 'Sommerferien je Jahr' })
		.evaluate((tabelle) => {
			const abschnitte = [...(tabelle.closest('.divide-y')?.children ?? [])];
			return abschnitte.slice(0, -1).map((abschnitt) => {
				const inhalt = [...abschnitt.querySelectorAll('*')];
				const unten = Math.max(...inhalt.map((e) => e.getBoundingClientRect().bottom));
				return Math.round(abschnitt.getBoundingClientRect().bottom - unten);
			});
		});
	expect(luecken, 'LUSD-Import und Schuljahreswechsel').toHaveLength(2);
	expect(Math.min(...luecken)).toBeGreaterThanOrEqual(32);
});

// Ist der Text der Auswahl breiter als ihre Spalte, schiebt er sie unter das Feld daneben.
test('Klassenleitungen: „Klasse wählen“ steht ganz da und vor der E-Mail', async ({ page }) => {
	const s = uniqueSuffix();
	seedSQL(`INSERT INTO schueler (barcode_id, vorname, nachname, klasse, abgaenger_jahr)
	         VALUES ('S-KL-${s}', 'Klara', 'Spalte-${s}', '07K', 2031)`);
	try {
		await page.setViewportSize({ width: 1440, height: 900 });
		await uiLogin(page);
		await gehZu(page, '/einstellungen');
		await einstellungsKategorie(page, 'Klassenleitungen').click();
		const klasse = page.locator('#routing-klasse');
		await expect(klasse).toContainText('Klasse wählen');
		expect(
			await klasse.evaluate((k) =>
				[k, ...k.querySelectorAll('*')].every(
					(e) => e.scrollWidth <= e.clientWidth || !e.clientWidth
				)
			),
			'der Text ist abgeschnitten'
		).toBe(true);
		const links = await klasse.boundingBox();
		const rechts = await page.locator('#routing-email').boundingBox();
		expect(Math.round((rechts?.x ?? 0) - (links?.x ?? 0) - (links?.width ?? 0))).toBe(16);
	} finally {
		seedSQL(`DELETE FROM schueler WHERE barcode_id = 'S-KL-${s}'`);
	}
});
