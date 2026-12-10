import { test, expect } from '@playwright/test';
import { uiLogin, seedSQL, oeffneSchuelerProfil, uniqueSuffix } from './helpers.js';

// Der Sucher der Passbild-Aufnahme zeigt das ganze Kamerabild und lässt den Ausschnitt hell, mit
// dem der Zuschnitt beginnt. Den hellen Bereich legt das Stylesheet fest (Form 4:5 über die volle
// Höhe), den Rahmen des Zuschnitts und das gespeicherte Bild berechnet passbildAusschnitt.js: zwei
// Wege zur selben Fläche. Dieser Test hält sie zusammen, an drei Formen der Kamera, und misst
// nach, dass ein verschobener und an einer Ecke gezogener Rahmen genau so gespeichert wird.
//
// Das Kamerabild ist eine Zeichenfläche, deren Farbe den Ort nennt: Rot die Spalte, Grün die
// Zeile. Am hochgeladenen Bild steht damit, aus welchem Teil der Kamera es stammt.

/**
 * @param {import('@playwright/test').Page} page
 * @param {number} breite
 * @param {number} hoehe
 */
async function kameraMitOrt(page, breite, hoehe) {
	await page.addInitScript(
		([b, h]) => {
			const flaeche = document.createElement('canvas');
			flaeche.width = b;
			flaeche.height = h;
			const ctx = /** @type {CanvasRenderingContext2D} */ (flaeche.getContext('2d'));
			const bild = ctx.createImageData(b, h);
			for (let y = 0; y < h; y++) {
				for (let x = 0; x < b; x++) {
					const i = (y * b + x) * 4;
					bild.data[i] = Math.round((x / (b - 1)) * 255);
					bild.data[i + 1] = Math.round((y / (h - 1)) * 255);
					bild.data[i + 2] = 128;
					bild.data[i + 3] = 255;
				}
			}
			// Der Strom liefert nur bei einer Änderung ein neues Bild: ein Bildpunkt wechselt.
			let n = 0;
			setInterval(() => {
				ctx.putImageData(bild, 0, 0);
				ctx.fillStyle = n++ % 2 ? 'rgb(0,0,128)' : 'rgb(1,0,128)';
				ctx.fillRect(0, 0, 1, 1);
			}, 100);
			Object.defineProperty(navigator, 'mediaDevices', {
				configurable: true,
				value: { getUserMedia: async () => flaeche.captureStream(10) }
			});
		},
		[breite, hoehe]
	);
}

/**
 * Maße und Randfarben des hochgeladenen Bilds, gelesen auf einer leeren Seite.
 * @param {import('@playwright/test').Page} page
 * @param {string} daten
 */
async function leseBild(page, daten) {
	const leer = await page.context().newPage();
	try {
		return await leer.evaluate(async (url) => {
			const bild = new Image();
			bild.src = url;
			await bild.decode();
			const flaeche = document.createElement('canvas');
			flaeche.width = bild.naturalWidth;
			flaeche.height = bild.naturalHeight;
			const ctx = /** @type {CanvasRenderingContext2D} */ (flaeche.getContext('2d'));
			ctx.drawImage(bild, 0, 0);
			const punkt = (/** @type {number} */ x, /** @type {number} */ y) => [
				...ctx.getImageData(x, y, 1, 1).data
			];
			const mx = Math.floor(flaeche.width / 2);
			const my = Math.floor(flaeche.height / 2);
			return {
				breite: flaeche.width,
				hoehe: flaeche.height,
				links: punkt(0, my)[0],
				rechts: punkt(flaeche.width - 1, my)[0],
				oben: punkt(mx, 0)[1],
				unten: punkt(mx, flaeche.height - 1)[1]
			};
		}, daten);
	} finally {
		await leer.close();
	}
}

/**
 * Der Ausschnitt in Bildpunkten der Kamera, gemessen an seiner Lage über dem Bild: im Sucher über
 * dem Video, im Zuschnitt über der Aufnahme. Das Bild hat die Form der Kamera, ein Maßstab gilt
 * deshalb für beide Richtungen.
 * @param {import('@playwright/test').Locator} dialog
 * @param {'video' | 'img'} medium
 */
function messeAusschnitt(dialog, medium) {
	return dialog.locator(medium).evaluate((el) => {
		const m = /** @type {HTMLVideoElement & HTMLImageElement} */ (el);
		const kb = m instanceof HTMLVideoElement ? m.videoWidth : m.naturalWidth;
		const kh = m instanceof HTMLVideoElement ? m.videoHeight : m.naturalHeight;
		const flaeche = m.getBoundingClientRect();
		const a = /** @type {Element} */ (
			document.querySelector('[data-testid="passbild-ausschnitt"]')
		).getBoundingClientRect();
		const f = kb / flaeche.width;
		return {
			kamera: `${kb}x${kh}`,
			sucherForm: flaeche.width / flaeche.height,
			x: (a.left - flaeche.left) * f,
			y: (a.top - flaeche.top) * f,
			breite: a.width * f,
			hoehe: a.height * f
		};
	});
}

/**
 * Das hochgeladene Bild ist genau der Ausschnitt: Größe auf einen Bildpunkt; die Lage nennen die
 * Randfarben (Rot die Spalte, Grün die Zeile der Kamera). Eine Farbstufe sind breite / 255
 * Bildpunkte; drei Stufen fängt die Rundung der Bildkompression ab.
 * @param {Awaited<ReturnType<typeof leseBild>>} bild
 * @param {{ x: number, y: number, breite: number, hoehe: number }} a
 * @param {number} breite Breite der Kamera
 * @param {number} hoehe Höhe der Kamera
 */
function pruefeBild(bild, a, breite, hoehe) {
	expect(Math.abs(bild.breite - a.breite), 'Breite wie der Ausschnitt').toBeLessThan(2);
	expect(Math.abs(bild.hoehe - a.hoehe), 'Höhe wie der Ausschnitt').toBeLessThan(2);
	const spalte = (/** @type {number} */ rot) => (rot / 255) * (breite - 1);
	const zeile = (/** @type {number} */ gruen) => (gruen / 255) * (hoehe - 1);
	const tolX = (3 * breite) / 255 + 2;
	const tolY = (3 * hoehe) / 255 + 2;
	expect(Math.abs(spalte(bild.links) - a.x), 'linker Rand').toBeLessThan(tolX);
	expect(Math.abs(spalte(bild.rechts) - (a.x + a.breite)), 'rechter Rand').toBeLessThan(tolX);
	expect(Math.abs(zeile(bild.oben) - a.y), 'oberer Rand').toBeLessThan(tolY);
	expect(Math.abs(zeile(bild.unten) - (a.y + a.hoehe)), 'unterer Rand').toBeLessThan(tolY);
}

/**
 * Ein Leser mit offener Aufnahme vor einer Kamera mit Ort; der Upload wird abgefangen.
 * @param {import('@playwright/test').Page} page
 * @param {number} breite
 * @param {number} hoehe
 */
async function oeffneAufnahme(page, breite, hoehe) {
	const s = uniqueSuffix();
	const vorname = `Sucher${s}`;
	seedSQL(`INSERT INTO schueler (barcode_id, vorname, nachname, klasse, abgaenger_jahr)
	         VALUES ('E2E-SUC-${s}', '${vorname}', 'Probe', '07A', 2030);`);
	const aufraeumen = () => seedSQL(`DELETE FROM schueler WHERE barcode_id = 'E2E-SUC-${s}';`);
	const upload = { daten: '' };
	try {
		await page.route('**/api/schueler/*/photo', async (route) => {
			if (route.request().method() !== 'POST') return route.continue();
			upload.daten = route.request().postDataJSON().photo_data;
			await route.fulfill({ status: 200, contentType: 'application/json', body: '{"url":""}' });
		});
		await kameraMitOrt(page, breite, hoehe);
		await uiLogin(page);
		await oeffneSchuelerProfil(page, vorname);
		await page.getByRole('button', { name: 'Passbild mit Webcam aufnehmen' }).click();
	} catch (fehler) {
		aufraeumen();
		throw fehler;
	}
	const dialog = page.getByRole('dialog', { name: 'Passbild aufnehmen' });
	return { dialog, upload, aufraeumen };
}

for (const [name, breite, hoehe] of /** @type {[string, number, number][]} */ ([
	['Breitbild 16:9', 1280, 720],
	['4:3', 640, 480],
	['hochkant 9:16', 720, 1280]
])) {
	test(`Passbild: gespeichert wird der helle Ausschnitt des Suchers (Kamera ${name})`, async ({
		page
	}) => {
		const { dialog, upload, aufraeumen } = await oeffneAufnahme(page, breite, hoehe);
		try {
			await expect(dialog.getByTestId('passbild-ausschnitt')).toBeVisible();
			const hell = () => messeAusschnitt(dialog, 'video');
			await expect
				.poll(async () => (await hell()).kamera, { message: 'die Kamera liefert ihr Bild' })
				.toBe(`${breite}x${hoehe}`);
			await expect
				.poll(async () => (await hell()).sucherForm, {
					message: 'der Sucher hat die Form des Kamerabilds'
				})
				.toBeCloseTo(breite / hoehe, 1);
			const sucher = await hell();
			expect(sucher.breite / sucher.hoehe, 'der helle Bereich hat die Form 4:5').toBeCloseTo(
				0.8,
				2
			);

			// Der Zuschnitt beginnt am hellen Bereich; „Speichern“ nimmt ihn, wie er ist.
			await dialog.getByRole('button', { name: 'Foto aufnehmen' }).click();
			const rahmen = () => messeAusschnitt(dialog, 'img');
			await expect
				.poll(async () => (await rahmen()).kamera, { message: 'die Aufnahme steht' })
				.toBe(`${breite}x${hoehe}`);
			const start = await rahmen();
			for (const k of /** @type {const} */ (['x', 'y', 'breite', 'hoehe'])) {
				expect(Math.abs(start[k] - sucher[k]), `Rahmen wie der helle Bereich (${k})`).toBeLessThan(
					2
				);
			}
			await dialog.getByRole('button', { name: 'Speichern' }).click();
			await expect.poll(() => upload.daten.length, 'der Upload wird gesehen').toBeGreaterThan(0);
			pruefeBild(await leseBild(page, upload.daten), sucher, breite, hoehe);
		} finally {
			aufraeumen();
		}
	});
}

// Wie bei Google: den Rahmen verschieben und an einer Ecke kleiner ziehen, mit der Maus.
test('Passbild: gespeichert wird der verschobene und an einer Ecke gezogene Rahmen', async ({
	page
}) => {
	const [breite, hoehe] = [1280, 720];
	const { dialog, upload, aufraeumen } = await oeffneAufnahme(page, breite, hoehe);
	try {
		await dialog.getByRole('button', { name: 'Foto aufnehmen' }).click();
		const rahmen = () => messeAusschnitt(dialog, 'img');
		await expect
			.poll(async () => (await rahmen()).kamera, { message: 'die Aufnahme steht' })
			.toBe(`${breite}x${hoehe}`);
		const start = await rahmen();

		/** @param {import('@playwright/test').Locator} griff @param {number} dx @param {number} dy */
		const ziehe = async (griff, dx, dy) => {
			const box = /** @type {{ x: number, y: number, width: number, height: number }} */ (
				await griff.boundingBox()
			);
			const [x, y] = [box.x + box.width / 2, box.y + box.height / 2];
			await page.mouse.move(x, y);
			await page.mouse.down();
			await page.mouse.move(x + dx, y + dy, { steps: 5 });
			await page.mouse.up();
		};
		await ziehe(dialog.getByTestId('passbild-ausschnitt'), -40, 0);
		await ziehe(dialog.getByRole('button', { name: 'Ecke oben links ziehen' }), 40, 50);

		const gezogen = await rahmen();
		expect(gezogen.breite, 'die Ecke hat den Rahmen verkleinert').toBeLessThan(start.breite - 50);
		expect(gezogen.y, 'die obere Kante ist nach unten gewandert').toBeGreaterThan(50);
		expect(gezogen.breite / gezogen.hoehe, 'die Form bleibt 4:5').toBeCloseTo(0.8, 2);

		await dialog.getByRole('button', { name: 'Speichern' }).click();
		await expect.poll(() => upload.daten.length, 'der Upload wird gesehen').toBeGreaterThan(0);
		pruefeBild(await leseBild(page, upload.daten), gezogen, breite, hoehe);
	} finally {
		aufraeumen();
	}
});
