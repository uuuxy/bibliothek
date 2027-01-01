// Gate: Hinter einem Fenster steht die Seite gleichmäßig unscharf.
//
// Der Schleier (ui/Dialog) zeichnet unscharf, was hinter ihm liegt, aber nur bis zum nächsten
// Vorfahren, dessen Deckkraft an einer Animation hängt. Hielt die Einblendung der Seite sie nach
// ihrem Ende fest, stand die Schrift dahinter scharf und verwaschen übereinander. Keine Klasse
// zeigt das, nur das Bild: Gemessen wird der größte Sprung zwischen zwei Nachbarpunkten.
import { test, expect } from '@playwright/test';
import { uiLogin, gehZu } from './helpers.js';

test('Hinter einem Fenster ist die Seite gleichmäßig unscharf', async ({ page }) => {
	await uiLogin(page);
	await gehZu(page, '/berechtigungen');
	const neu = page.getByRole('button', { name: 'Benutzer anlegen', exact: true });
	await expect(neu).toBeVisible();
	// Links vom Fenster: die Navigation außerhalb der Seite und der Anfang der Seite selbst.
	const schaerfe = async () => {
		const bild = await page.screenshot({ clip: { x: 0, y: 0, width: 400, height: 720 } });
		return page.evaluate(async (daten) => {
			const foto = new Image();
			foto.src = `data:image/png;base64,${daten}`;
			await foto.decode();
			const leinwand = document.createElement('canvas');
			leinwand.width = foto.naturalWidth;
			leinwand.height = foto.naturalHeight;
			const kontext = /** @type {CanvasRenderingContext2D} */ (leinwand.getContext('2d'));
			kontext.drawImage(foto, 0, 0);
			const { data, width } = kontext.getImageData(0, 0, leinwand.width, leinwand.height);
			let sprung = 0;
			for (let i = 4; i < data.length; i += 4)
				if ((i / 4) % width) sprung = Math.max(sprung, Math.abs(data[i] - data[i - 4]));
			return sprung;
		}, bild.toString('base64'));
	};
	expect(await schaerfe(), 'Ohne Fenster ist die Schrift scharf').toBeGreaterThan(100);
	await neu.click();
	await expect(page.getByRole('dialog', { name: 'Benutzer anlegen' })).toBeVisible();
	await expect.poll(schaerfe, 'Schrift steht scharf hinter dem Fenster').toBeLessThan(40);
});
