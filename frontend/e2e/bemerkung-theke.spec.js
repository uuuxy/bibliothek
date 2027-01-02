import { test, expect } from '@playwright/test';
import {
	uiLogin,
	seedSQL,
	querySQL,
	raeumtNachJedemFallAuf,
	scanneWieScanner,
	uniqueSuffix
} from './helpers.js';

// „Ladekabel vom Laptop fehlt noch“ steht in der Akte unter den Stammdaten, wo beim Ausleihen niemand
// nachsieht. Die Theke zeigt die Bemerkung über der Akte und bucht dabei weiter.

const angelegt = raeumtNachJedemFallAuf(test);

test('Die Bemerkung steht über der Akte, hält keinen Scan an und geht mit dem Löschen', async ({
	page
}) => {
	const s = uniqueSuffix().toUpperCase();
	const [ausweis, buch, titel] = [`S-BEM${s}`, `B-BEM${s}`, `E2E Bemerkung ${s}`];
	angelegt.titel.push(titel);
	seedSQL(`
		WITH t AS (INSERT INTO buecher_titel (titel) VALUES ('${titel}') RETURNING id)
		INSERT INTO buecher_exemplare (titel_id, barcode_id) SELECT id, '${buch}' FROM t;
		INSERT INTO leser (vorname, nachname, klasse, barcode_id, abgaenger_jahr, geburtsdatum, bemerkung)
		VALUES ('Nele', 'Bemerkt${s}', '07A', '${ausweis}', 2031, '2013-05-06', 'Ladekabel fehlt noch');
	`);
	angelegt.leser.push(querySQL(`SELECT id FROM leser WHERE barcode_id = '${ausweis}'`));
	const offen = () =>
		querySQL(`SELECT count(*) FROM ausleihen a JOIN buecher_exemplare e ON e.id = a.exemplar_id
		          WHERE e.barcode_id = '${buch}' AND a.rueckgabe_am IS NULL`);
	const zeile = page.getByRole('status').filter({ hasText: 'Ladekabel' });
	const name = page.getByRole('heading', { name: new RegExp(`Nele.*Bemerkt${s}`) });

	await uiLogin(page);
	await scanneWieScanner(page, ausweis);
	await expect(zeile).toHaveText('Bemerkung: Ladekabel fehlt noch');
	const [oben, unten] = [await zeile.boundingBox(), await name.boundingBox()];
	expect((oben?.y ?? 0) + (oben?.height ?? 0), 'über der Akte').toBeLessThanOrEqual(unten?.y ?? 0);

	await scanneWieScanner(page, buch);
	await expect.poll(offen, 'das Buch geht ohne Klick hinaus').toBe('1');
	// Bis zur Antwort gilt dieselbe Nummer als Doppelscan, die Rückgabe unten fiele sonst weg.
	await expect(page.getByText(`„${titel}“ ausgeliehen an Nele`)).toBeVisible();
	await expect(zeile).toBeVisible();
	await page.keyboard.press('Escape');
	await expect(name).toBeHidden();
	await expect(zeile).toHaveCount(0);

	// Die Rückgabe öffnet die Akte, die Zeile steht wieder da.
	await scanneWieScanner(page, buch);
	await expect.poll(offen).toBe('0');
	await expect(zeile).toBeVisible();

	await page.getByRole('button', { name: 'Bearbeiten', exact: true }).click();
	const feld = page.getByLabel('Bemerkung');
	await expect(feld).toHaveAccessibleDescription('Erscheint an der Theke über der Akte');
	await feld.fill('');
	await page.getByRole('button', { name: 'Speichern', exact: true }).click();
	await expect(name).toBeVisible();
	await expect(zeile, 'erledigt').toHaveCount(0);
});
