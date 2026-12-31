import { test, expect } from '@playwright/test';
import { uiLogin, gehZu, seedSQL, uniqueSuffix } from './helpers.js';
import { oeffneTheke, scanne, schalteNetzAb } from './ohne-netz.js';

// Die Druckseite einer Ausweiskarte trägt die Karte und nichts sonst, und die Karte sieht aus wie am
// Bildschirm.
//
// Die Karte wird über die Druck-CSS des Browsers auf eine Seite von 85,6 × 53,98 mm gesetzt.
// Was auf dem Bildschirm außerhalb eines .no-print-Bereichs steht, druckt mit: Es schiebt die
// Karte nach unten, und ihr unterer Rand mit dem Strichcode fällt von der Seite.
// ausweis-stapeldruck.spec.js prüft, welche Karten im Druckbereich stehen; hier wird gemessen,
// wo sie auf der Seite liegen und ob ein Rahmen darüber sie abschneidet.

// Der Druckdialog hält den Test an. Die Attrappe bricht ab, bevor der Auslöser Betriebsart
// und Seitenmaß wieder abräumt: Die Seite steht dann so da wie in dem Moment, in dem der
// Dialog aufginge.
async function druckdialogAnhalten(page) {
	await page.addInitScript(() => {
		window.print = () => {
			throw new Error('Druckdialog im Test angehalten');
		};
	});
}

/**
 * Lage und Aussehen jedes Teils einer Karte, der wievielten im Dokument.
 * @param {import('@playwright/test').Page} page
 * @param {number} nummer
 */
const kartenteile = (page, nummer) =>
	page.evaluate((nr) => {
		const karte = document.querySelectorAll('.print-card-box')[nr];
		const ecke = karte.getBoundingClientRect();
		return [...karte.querySelectorAll('*')].map((teil) => {
			const r = teil.getBoundingClientRect();
			const stil = getComputedStyle(teil);
			return {
				teil: `${teil.tagName.toLowerCase()} ${teil.textContent?.trim().slice(0, 20)}`,
				lage: [r.left - ecke.left, r.top - ecke.top, r.width, r.height].map(Math.round).join(' '),
				farben: `${stil.color} auf ${stil.backgroundColor}`,
				rahmen: stil.borderTopStyle
			};
		});
	}, nummer);

/**
 * Was im Druck zu sehen ist: die Karten und jeder Text, der nicht auf einer Karte steht; dazu die
 * Teile der ersten Karte im Druck und am Bildschirm.
 * @param {import('@playwright/test').Page} page
 */
async function druckseite(page) {
	// Vor dem Druckdialog holt der Druck das Design vom Server; erst danach steht die Betriebsart.
	await expect(page.locator('body')).toHaveAttribute('data-print-mode', /.+/);
	await page.waitForFunction(() =>
		[...document.querySelectorAll('.print-card-box img')].every(
			(bild) => /** @type {HTMLImageElement} */ (bild).complete
		)
	);
	await page.emulateMedia({ media: 'print' });
	const lage = await page.evaluate(() => {
		const sichtbar = (/** @type {Element} */ e) => {
			const r = e.getBoundingClientRect();
			// Unsichtbare Beschriftungen für Screenreader messen 1 × 1 px.
			return r.width > 1 && r.height > 1 && getComputedStyle(e).visibility !== 'hidden';
		};
		const fremd = [];
		for (const e of document.querySelectorAll('body *')) {
			if (e.children.length > 0 || !e.textContent?.trim()) continue;
			if (sichtbar(e) && !e.closest('.print-card-box'))
				fremd.push(e.textContent.trim().slice(0, 40));
		}
		const karten = [...document.querySelectorAll('.print-card-box')].filter(sichtbar).map((k) => {
			const r = k.getBoundingClientRect();
			return { links: r.left, oben: r.top, breite: r.width, hoehe: r.height };
		});
		// Die gestrichelte Linie des sicheren Rands gehört zur Leinwand des Designers, nicht zur Karte.
		const linie = [...document.querySelectorAll('[data-sicherheitsrand]')].some(sichtbar);
		// Ein Vorfahr, der nicht überlaufen lässt und vor dem unteren Rand einer Karte endet, schneidet
		// sie ab: Die Lage der Karte stimmt dann, auf dem Papier steht trotzdem nichts.
		const abgeschnitten = new Set();
		for (const karte of document.querySelectorAll('.print-card-box')) {
			if (!sichtbar(karte)) continue;
			const unten = karte.getBoundingClientRect().bottom;
			for (let el = karte.parentElement; el; el = el.parentElement) {
				if (getComputedStyle(el).overflowY === 'visible') continue;
				if (unten > el.getBoundingClientRect().bottom + 1)
					abgeschnitten.add(`${el.tagName.toLowerCase()}.${String(el.className).slice(0, 60)}`);
			}
		}
		return {
			betriebsart: document.body.dataset.printMode ?? '',
			fremd,
			karten,
			erste: [...document.querySelectorAll('.print-card-box')].findIndex(sichtbar),
			linie,
			abgeschnitten: [...abgeschnitten]
		};
	});
	const imDruck = await kartenteile(page, lage.erste);
	await page.emulateMedia({ media: 'screen' });
	// Am Bildschirm ist die Druckfläche ausgeblendet; für den Vergleich steht sie hier offen.
	await page.evaluate((nr) => {
		const flaeche = document.querySelectorAll('.print-card-box')[nr].parentElement;
		flaeche?.style.setProperty('display', 'block', 'important');
	}, lage.erste);
	return { ...lage, imDruck, amBildschirm: await kartenteile(page, lage.erste) };
}

/**
 * Markiert in der Leserdatei den einen Leser und gibt den Balken mit seinen Aktionen zurück.
 * @param {import('@playwright/test').Page} page
 * @param {string} vorname
 */
async function markiereLeser(page, vorname) {
	await gehZu(page, '/schuelerdatei');
	// Markiert wird erst in der gefilterten Liste: In der ungefilterten steht der Leser auch.
	const gesucht = page.waitForResponse((antwort) => antwort.url().includes(`q=${vorname}`));
	await page.getByRole('searchbox', { name: 'Leser suchen' }).fill(vorname);
	await gesucht;
	await expect(page.locator('tbody tr').filter({ hasText: vorname })).toHaveCount(1);
	await page.getByRole('checkbox', { name: /Alle angezeigten Leser/ }).check();
	return page.getByRole('region', { name: /Aktionen für die ausgewählten/ });
}

/** @param {Awaited<ReturnType<typeof druckseite>>} lage @param {string} wo */
function erwarteNurKarten(lage, wo) {
	expect(lage.karten.length, `${wo}: Im Druck steht keine Karte.`).toBeGreaterThan(0);
	expect(lage.fremd, `${wo}: Neben der Karte druckt Text der Oberfläche mit.`).toEqual([]);
	expect(lage.linie, `${wo}: Die Linie des sicheren Rands druckt mit.`).toBe(false);
	expect(lage.abgeschnitten, `${wo}: Vorfahren, die die Karte im Druck abschneiden`).toEqual([]);
	expect(lage.karten[0].oben, `${wo}: Die erste Karte beginnt nicht am Seitenanfang.`).toBeCloseTo(
		0,
		0
	);
	expect(lage.karten[0].links, `${wo}: Die Karte beginnt nicht am linken Rand.`).toBeCloseTo(0, 0);
	// 85,6 × 53,98 mm bei 96 dpi.
	expect(lage.karten[0].breite).toBeCloseTo(323.5, 0);
	expect(lage.karten[0].hoehe).toBeCloseTo(204, 0);
	expect(lage.imDruck, `${wo}: Die Karte sieht im Druck anders aus als am Bildschirm.`).toEqual(
		lage.amBildschirm
	);
}

test.describe('Ausweis: die Druckseite trägt nur die Karte', () => {
	const s = uniqueSuffix();
	const ausweis = `E2E-ADS-${s}`;
	const vorname = `Seite${s}`;
	// Eine eigene Klasse, weil „Ausweise je Klasse“ alle Schüler der gewählten Klasse druckt; in
	// den Testdaten hat eine gewöhnliche Klasse mehrere Hundert.
	const klasse = `ZZZ-ADS-${s}`;

	test.beforeAll(() => {
		seedSQL(`
			INSERT INTO schueler (barcode_id, vorname, nachname, klasse, abgaenger_jahr)
			VALUES ('${ausweis}', '${vorname}', 'Druckprobe', '${klasse}', EXTRACT(YEAR FROM CURRENT_DATE)::int + 3);
		`);
	});

	test.afterAll(() => {
		seedSQL(`DELETE FROM schueler WHERE barcode_id = '${ausweis}';`);
	});

	test('Stapeldruck aus der Leserdatei', async ({ page }) => {
		await druckdialogAnhalten(page);
		await uiLogin(page);
		const balken = await markiereLeser(page, vorname);
		await balken.getByRole('button', { name: 'Ausweise drucken' }).click();

		const lage = await druckseite(page);
		expect(lage.betriebsart).toBe('card');
		erwarteNurKarten(lage, 'Stapeldruck');
	});

	test('Einzeldruck aus der Akte', async ({ page }) => {
		await druckdialogAnhalten(page);
		await uiLogin(page);
		await gehZu(page, '/schuelerdatei');
		await page.getByRole('searchbox', { name: 'Leser suchen' }).fill(vorname);
		await page.getByRole('button', { name: new RegExp(`Profil von ${vorname} `) }).click();
		await expect(page.getByRole('tab', { name: /Ausleihen & Reservierungen/ })).toBeVisible();
		await page.getByRole('button', { name: 'Ausweis drucken', exact: true }).click();

		const lage = await druckseite(page);
		expect(lage.betriebsart).toBe('card-single');
		erwarteNurKarten(lage, 'Einzeldruck');
	});

	test('Einzeldruck an der Theke, während eine Fehlermeldung steht', async ({ page }) => {
		await druckdialogAnhalten(page);
		await oeffneTheke(page);
		await scanne(page, ausweis);
		const drucken = page.getByRole('button', { name: 'Ausweis drucken', exact: true });
		await expect(drucken).toBeVisible();
		await page.route('**/api/action', (route) =>
			route.fulfill({ status: 409, json: { error: 'Das Buch ist gesperrt' } })
		);
		await scanne(page, `B-ADS-${s}`);
		await expect(
			page.getByRole('alert').filter({ hasText: 'Das Buch ist gesperrt' })
		).toBeVisible();
		await drucken.click();

		const lage = await druckseite(page);
		expect(lage.betriebsart).toBe('card-single');
		erwarteNurKarten(lage, 'Einzeldruck an der Theke');
	});

	// Was am Bildschirm über allem liegt, hat auf dem Papier nichts zu suchen: Die Warnung vor der
	// Musterschule kommt unmittelbar vor dem Druckdialog und stünde sonst auf der Karte.
	test('Die Warnung vor der Musterschule steht am Bildschirm, nicht auf der Karte', async ({
		page
	}) => {
		const SCHLUESSEL = `('ausweis_layout', 'schule_name', 'schule_strasse', 'schule_plz', 'schule_ort')`;
		seedSQL(
			`UPDATE system_einstellungen SET schluessel = 'e2e-sicherung-' || schluessel WHERE schluessel IN ${SCHLUESSEL};`
		);
		try {
			await druckdialogAnhalten(page);
			await uiLogin(page);
			const balken = await markiereLeser(page, vorname);
			await balken.getByRole('button', { name: 'Ausweise drucken' }).click();
			await expect(page.getByRole('status').filter({ hasText: 'Musterschule' })).toBeVisible();

			const lage = await druckseite(page);
			expect(lage.betriebsart).toBe('card');
			erwarteNurKarten(lage, 'Stapeldruck mit Warnung');
		} finally {
			seedSQL(
				`UPDATE system_einstellungen SET schluessel = substr(schluessel, 15) WHERE schluessel LIKE 'e2e-sicherung-%';`
			);
		}
	});

	test('Das Band „Keine Verbindung“ steht am Bildschirm, nicht auf der Karte', async ({
		page,
		context
	}) => {
		await druckdialogAnhalten(page);
		await uiLogin(page);
		const balken = await markiereLeser(page, vorname);
		await schalteNetzAb(context, page);
		try {
			await expect(page.getByText(/Keine Verbindung/)).toBeVisible();
			await balken.getByRole('button', { name: 'Ausweise drucken' }).click();

			const lage = await druckseite(page);
			expect(lage.betriebsart).toBe('card');
			erwarteNurKarten(lage, 'Stapeldruck ohne Netz');
		} finally {
			await context.setOffline(false);
		}
	});

	test('Testdruck im Ausweis-Designer', async ({ page }) => {
		await druckdialogAnhalten(page);
		await uiLogin(page);
		await gehZu(page, '/druck-center');
		await page.getByRole('tab', { name: 'Ausweis-Design' }).click();
		await expect(page.locator('[data-ausweis-vorschau]')).toBeVisible();
		await page.getByRole('button', { name: 'Testdruck Vorderseite' }).click();

		const lage = await druckseite(page);
		expect(lage.betriebsart).toBe('card');
		erwarteNurKarten(lage, 'Testdruck');
	});

	test('Stapeldruck aus dem Reiter „Ausweise je Klasse“', async ({ page }) => {
		await druckdialogAnhalten(page);
		await uiLogin(page);
		await gehZu(page, '/druck-center');
		await page.getByRole('tab', { name: 'Ausweise je Klasse' }).click();
		await page.getByRole('combobox', { name: 'Klasse' }).click();
		await page.getByRole('option', { name: klasse, exact: true }).click();
		await expect(page.getByText('1 Schüler', { exact: true })).toBeVisible();
		await page.getByRole('button', { name: 'Ausweise drucken' }).click();

		const lage = await druckseite(page);
		expect(lage.betriebsart).toBe('card');
		erwarteNurKarten(lage, 'Ausweise je Klasse');
	});
});
