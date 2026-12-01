// „Datensatz zusammenführen“ öffnet sich im Reiter „Stammdaten & Adresse“, und unter dem Abschnitt
// folgt die Gefahrenzone. Das Fenster liegt über ihr: Ein Klick auf die Stelle von „Schüler
// archivieren oder löschen“ trifft nicht den Knopf dahinter.
import { test, expect } from '@playwright/test';
import { uiLogin, gehZu, seedSQL, uniqueSuffix } from './helpers.js';

test('Das Fenster „Datensatz zusammenführen“ liegt über der Gefahrenzone', async ({ page }) => {
	await page.setViewportSize({ width: 1180, height: 660 });
	const s = uniqueSuffix();
	seedSQL(`
		INSERT INTO schueler (vorname, nachname, klasse, barcode_id, abgaenger_jahr, geburtsdatum)
		VALUES ('Oben${s}', 'E2E', '07G', 'S-FO-${s}', 2031, '2013-05-06');`);
	try {
		await uiLogin(page);
		await gehZu(page, '/schuelerdatei');
		await page.getByRole('searchbox', { name: 'Leser suchen' }).fill(`Oben${s}`);
		await page.getByRole('button', { name: new RegExp(`Profil von Oben${s} `) }).click();
		await page.getByRole('tab', { name: 'Stammdaten & Adresse' }).click();
		const loeschen = page.getByRole('button', { name: 'Schüler archivieren oder löschen' });
		await loeschen.scrollIntoViewIfNeeded();
		await page.getByRole('button', { name: 'Mit anderem Datensatz zusammenführen' }).click();
		await expect(page.getByRole('dialog', { name: 'Datensatz zusammenführen' })).toBeVisible();

		const kasten = await loeschen.boundingBox();
		if (!kasten) throw new Error('Der Knopf der Gefahrenzone ist nicht zu sehen');
		const trifftKnopf = await page.evaluate(
			([x, y]) => !!document.elementFromPoint(x, y)?.closest('button'),
			[kasten.x + kasten.width / 2, kasten.y + kasten.height / 2]
		);
		expect(trifftKnopf, 'an der Stelle von „Schüler archivieren oder löschen“').toBe(false);
	} finally {
		seedSQL(`DELETE FROM leser WHERE barcode_id = 'S-FO-${s}';`);
	}
});
