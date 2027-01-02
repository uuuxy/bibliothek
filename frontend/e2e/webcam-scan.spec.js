import { test, expect } from '@playwright/test';
import {
	uiLogin,
	seedSQL,
	oeffneSchuelerProfil,
	uniqueSuffix,
	scanneWieScanner
} from './helpers.js';

// Die Aufnahme des Passbilds geht aus der Leserakte auf, auch an der Theke. Der Handscanner
// tippt blind und endet mit Enter: Drückte es „Speichern“, ersetzte ein gescanntes Buch das
// vorhandene Foto. ui/Dialog hält es an; der erste Fokus liegt auf „Schließen" im Kopf und im
// Zuschnitt auf dem Rahmen.

/**
 * Ein Kamerabild ohne Kamera: der Strom einer Zeichenfläche. Sie zeichnet weiter, weil der
 * Strom nur bei einer Änderung ein neues Bild liefert.
 * @param {import('@playwright/test').Page} page
 */
async function kameraAttrappe(page) {
	await page.addInitScript(() => {
		const flaeche = document.createElement('canvas');
		flaeche.width = 1280;
		flaeche.height = 720;
		const ctx = /** @type {CanvasRenderingContext2D} */ (flaeche.getContext('2d'));
		let bild = 0;
		setInterval(() => {
			ctx.fillStyle = bild++ % 2 ? '#35506b' : '#36516c';
			ctx.fillRect(0, 0, 1280, 720);
		}, 100);
		Object.defineProperty(navigator, 'mediaDevices', {
			configurable: true,
			value: { getUserMedia: async () => flaeche.captureStream(10) }
		});
	});
}

/**
 * Legt einen Leser an, öffnet seine Akte und darin die Aufnahme. Der Upload wird abgefangen
 * und gezählt; gespeichert wird nichts.
 * @param {import('@playwright/test').Page} page
 */
async function oeffneAufnahme(page) {
	const s = uniqueSuffix();
	const vorname = `Webcam${s}`;
	seedSQL(`INSERT INTO schueler (barcode_id, vorname, nachname, klasse, abgaenger_jahr)
	         VALUES ('E2E-WEB-${s}', '${vorname}', 'Probe', '07A', 2030);`);
	const aufraeumen = () => seedSQL(`DELETE FROM schueler WHERE barcode_id = 'E2E-WEB-${s}';`);

	/** @type {string[]} */
	const uploads = [];
	await page.route('**/api/schueler/*/photo', async (route) => {
		if (route.request().method() !== 'POST') return route.continue();
		uploads.push(route.request().url());
		await route.fulfill({ status: 200, contentType: 'application/json', body: '{"url":""}' });
	});

	await kameraAttrappe(page);
	await uiLogin(page);
	await oeffneSchuelerProfil(page, vorname);
	await page.getByRole('button', { name: 'Passbild mit Webcam aufnehmen' }).click();
	const dialog = page.getByRole('dialog', { name: 'Passbild aufnehmen' });
	// Bis zum ersten Bild ist die Aufnahme gesperrt; ein gesperrter Knopf nähme keinen Fokus an.
	await expect(dialog.getByRole('button', { name: 'Foto aufnehmen' })).toBeEnabled();
	return { dialog, uploads, aufraeumen };
}

test('Passbild: ein Scan bei offener Aufnahme nimmt kein Foto auf', async ({ page }) => {
	const { dialog, uploads, aufraeumen } = await oeffneAufnahme(page);
	try {
		await expect(dialog.getByRole('button', { name: 'Schließen' })).toBeFocused();

		// Blind getippt wie vom Handscanner, ohne Klick ins Fenster.
		await scanneWieScanner(page, 'B-12345');

		await expect(
			page.getByText('Der Scan zählt nicht: Erst das Fenster schließen, dann scannen')
		).toBeVisible();
		await expect(dialog, 'der Scan drückt „Schließen“ nicht').toBeVisible();
		expect(uploads, 'der Scan darf kein Foto hochladen').toEqual([]);
	} finally {
		aufraeumen();
	}
});

// Im Zuschnitt liegt der Fokus auf dem Rahmen. Die Gegenprobe am Horcher steht im selben Test:
// Enter auf „Speichern“ lädt genau einmal hoch, ein Upload des Scans wäre der zweite.
test('Passbild: ein Scan im Zuschnitt speichert nichts', async ({ page }) => {
	const { dialog, uploads, aufraeumen } = await oeffneAufnahme(page);
	try {
		await dialog.getByRole('button', { name: 'Foto aufnehmen' }).click();
		await expect(dialog.getByRole('button', { name: 'Ausschnitt verschieben' })).toBeFocused();

		await page.keyboard.type('B-12345', { delay: 20 });
		await page.keyboard.press('Enter');
		await expect(dialog.getByRole('button', { name: 'Speichern' })).toBeVisible();

		await dialog.getByRole('button', { name: 'Speichern' }).focus();
		await page.keyboard.press('Enter');
		await expect(dialog, 'nach dem Speichern schließt die Aufnahme').toBeHidden();
		expect(uploads, 'nur „Speichern“ lädt hoch').toHaveLength(1);
	} finally {
		aufraeumen();
	}
});

// Mit dem Fokus auf der Aufnahme hält Enter das Bild nur an; hochgeladen wird erst mit „Speichern“.
test('Passbild: Enter auf „Foto aufnehmen“ lädt noch nichts hoch', async ({ page }) => {
	const { dialog, uploads, aufraeumen } = await oeffneAufnahme(page);
	try {
		await dialog.getByRole('button', { name: 'Foto aufnehmen' }).focus();
		await page.keyboard.press('Enter');
		await expect(dialog.getByRole('button', { name: 'Speichern' })).toBeVisible();
		expect(uploads, 'die Aufnahme allein lädt nichts hoch').toEqual([]);
	} finally {
		aufraeumen();
	}
});
