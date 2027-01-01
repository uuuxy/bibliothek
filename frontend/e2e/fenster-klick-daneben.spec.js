import { test, expect } from '@playwright/test';
import {
	uiLogin,
	gehZu,
	querySQL,
	seedTitelMitExemplar,
	uniqueSuffix,
	raeumtNachJedemFallAuf
} from './helpers.js';

// Ein Klick neben das Fenster schließt es nur, solange nichts eingetragen ist (ui/schleierSchliesst.js).
// Zwei Fälle zeigt erst der Browser: Ein Kalender schließt beim selben Druck als Erster, und wer
// Text markiert, lässt die Maus auch neben dem Fenster los.

const angelegt = raeumtNachJedemFallAuf(test);
const daneben = (/** @type {import('@playwright/test').Page} */ page) => page.mouse.click(12, 360);

test('Exemplar: Was eingetragen ist, übersteht den Klick daneben', async ({ page }) => {
	const titel = `E2E-Daneben ${uniqueSuffix()}`;
	seedTitelMitExemplar(angelegt, titel);
	await uiLogin(page);
	await gehZu(
		page,
		`/medienkatalog/buch/${querySQL(`SELECT id FROM buecher_titel WHERE titel = '${titel}'`)}`
	);
	await page.getByRole('tab', { name: /^Exemplare/ }).click();

	const status = page.getByRole('button', { name: 'Status ändern' });
	const fenster = page.getByRole('dialog', { name: 'Status ändern' });
	await status.click();
	await expect(fenster).toBeVisible();
	await daneben(page);
	await expect(fenster, 'unberührt').toHaveCount(0);

	await status.click();
	await fenster.getByRole('combobox').click();
	await expect(page.getByRole('listbox')).toBeVisible();
	await daneben(page);
	await expect(page.getByRole('listbox')).toHaveCount(0);
	await expect(fenster, 'nur die Liste ging zu').toBeVisible();

	const hinweis = fenster.getByLabel('Hinweis beim Scannen');
	await hinweis.fill('CD fehlt');
	await daneben(page);
	await expect(hinweis).toHaveValue('CD fehlt');
	await page.keyboard.press('Escape');
	await expect(fenster).toHaveCount(0);

	// Nach Escape deckt das Hinweisschild des Knopfs den Stift darüber; der Klick geht hindurch (M3,
	// Tooltips: „should not … prevent a person from completing an action“).
	await expect(page.locator('[data-tooltip-blase]')).toBeVisible();
	await page.getByRole('button', { name: 'Barcode zuweisen oder ändern' }).click();
	const barcode = page.getByRole('dialog', { name: 'Barcode ändern' });
	const feld = await barcode.getByLabel('Barcode', { exact: true }).boundingBox();
	if (!feld) throw new Error('Das Feld „Barcode“ ist nicht zu sehen');
	const hoehe = feld.y + feld.height / 2;
	await page.mouse.move(feld.x + feld.width / 2, hoehe);
	await page.mouse.down();
	await page.mouse.move(12, hoehe, { steps: 5 });
	await page.mouse.up();
	await expect(barcode, 'markiert, nicht daneben geklickt').toBeVisible();
});

test('Schulbuchplan: Der Klick daneben schließt erst den Kalender, dann das Fenster', async ({
	page
}) => {
	await uiLogin(page);
	await gehZu(page, '/schuljahr');
	await page.getByRole('button', { name: 'Bücherausgabe nach den Sommerferien' }).click();
	await page.getByRole('button', { name: 'Tag freihalten' }).click();
	const fenster = page.getByRole('dialog', { name: 'Tag freihalten' });
	await fenster.getByRole('button', { name: 'Kalender öffnen' }).click();
	const kalender = page.getByRole('dialog', { name: 'Datum wählen' });
	await expect(kalender).toBeVisible();
	await daneben(page);
	await expect(kalender).toHaveCount(0);
	await expect(fenster, 'nur der Kalender ging zu').toBeVisible();
	await daneben(page);
	await expect(fenster).toHaveCount(0);
});
