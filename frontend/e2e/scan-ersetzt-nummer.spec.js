import { test, expect } from '@playwright/test';
import {
	uiLogin,
	gehZu,
	menuepunkt,
	seedSQL,
	querySQL,
	uniqueSuffix,
	scanneWieScanner
} from './helpers.js';

// Der Scanner tippt an die Stelle des Cursors. Steht im Feld schon eine Nummer, waren danach alte und
// neue eine: Die neue Karte ging nicht, das zweite Buch hieß „nie vergeben“, und das richtige Etikett
// kam nicht auf den Bogen. Steht der Fokus auf einem Knopf, drückte das Enter ihn. Nur der Browser setzt
// Cursor, Fokus und Zeichen wie am Arbeitsplatz.

const s = uniqueSuffix().slice(-7).toUpperCase();
const titel = (/** @type {string} */ name) => `E2E-Scan ${name} ${s}`;

test.afterAll(() => {
	seedSQL(`
		DELETE FROM buecher_exemplare WHERE titel_id IN (SELECT id FROM buecher_titel WHERE titel LIKE 'E2E-Scan %${s}');
		DELETE FROM buecher_titel WHERE titel LIKE 'E2E-Scan %${s}';
		DELETE FROM leser WHERE vorname IN ('Scankarte${s}', 'Scaneins${s}', 'Scanzwei${s}');
		DELETE FROM geraete WHERE modellname LIKE 'E2E-Scan %${s}';
	`);
});

test('eine neue Karte ersetzt die Ausweisnummer des Lesers', async ({ page }) => {
	seedSQL(`
		INSERT INTO schueler (vorname, nachname, klasse, barcode_id, abgaenger_jahr, geburtsdatum)
		VALUES ('Scankarte${s}', 'E2E', '07G', 'A-1${s}', 2031, '2013-05-06');
	`);
	await uiLogin(page);
	await scanneWieScanner(page, `A-1${s}`);
	await page.getByRole('button', { name: 'Bearbeiten', exact: true }).click();
	const nummer = page.getByLabel(/^Ausweisnummer/);
	await nummer.click();
	await scanneWieScanner(page, `A-2${s}`);
	await expect(nummer).toHaveValue(`A-2${s}`);
	// In der Bemerkung steht die Nummer im Text.
	const bemerkung = page.getByLabel('Bemerkung');
	await bemerkung.fill('Laptop ');
	await scanneWieScanner(page, `G-L${s}`);
	await expect(bemerkung).toHaveValue(`Laptop G-L${s}`);

	await page.getByRole('button', { name: 'Speichern', exact: true }).click();
	await expect
		.poll(() =>
			querySQL(`SELECT barcode_id || ', ' || bemerkung FROM leser WHERE vorname = 'Scankarte${s}'`)
		)
		.toBe(`A-2${s}, Laptop G-L${s}`);
});

test('am Gerät kommen Barcode und Seriennummer per Scan, in der Notiz steht die Nummer im Text', async ({
	page
}) => {
	await uiLogin(page);
	await menuepunkt(page, 'Medienkatalog').click();
	await page.getByRole('tab', { name: 'Geräte' }).click();
	await page.getByRole('button', { name: 'Gerät anlegen' }).click();
	const fenster = page.getByRole('dialog', { name: 'Gerät anlegen' });
	await fenster.getByLabel('Modellname*').fill(titel('Tablet'));
	for (const [name, nummer] of [
		['Barcode*', `G-${s}`],
		['Seriennummer', `SN1${s}`],
		['Seriennummer', `SN2${s}`]
	]) {
		await fenster.getByLabel(name).click();
		await scanneWieScanner(page, nummer);
		await expect(fenster.getByLabel(name)).toHaveValue(nummer);
	}
	const notiz = fenster.getByLabel('Zustandsnotiz');
	await notiz.fill('Ersatz für ');
	await scanneWieScanner(page, `G-A${s}`);
	await expect(notiz).toHaveValue(`Ersatz für G-A${s}`);

	await fenster.getByRole('button', { name: 'Anlegen', exact: true }).click();
	await expect(fenster).toHaveCount(0);
	expect(
		querySQL(
			`SELECT concat_ws(', ', barcode_id, seriennummer, zustand_notiz) FROM geraete WHERE modellname = '${titel('Tablet')}'`
		)
	).toBe(`G-${s}, SN2${s}, Ersatz für G-A${s}`);
});

test('die Theken-Auskunft nennt beim zweiten Scan das zweite Buch', async ({ page }) => {
	seedSQL(`
		WITH t AS (INSERT INTO buecher_titel (titel, autor) VALUES ('${titel('Eins')}', 'F'), ('${titel('Zwei')}', 'F') RETURNING id, titel)
		INSERT INTO buecher_exemplare (titel_id, barcode_id, ist_ausleihbar)
		SELECT id, CASE WHEN titel = '${titel('Eins')}' THEN 'B-SE1${s}' ELSE 'B-SE2${s}' END, true FROM t;
	`);
	await uiLogin(page);
	await gehZu(page, '/system-logs');
	await page.getByRole('tab', { name: 'Theken-Auskunft' }).click();
	const feld = page.getByLabel('Buch-Barcode');
	await feld.click();
	await scanneWieScanner(page, `B-SE1${s}`);
	await expect(page.getByText(titel('Eins'))).toBeVisible();

	await scanneWieScanner(page, `B-SE2${s}`);
	await expect(page.getByText(titel('Zwei'))).toBeVisible();
	await expect(feld).toHaveValue(`B-SE2${s}`);
});

test('nach einer fremden Nummer kommt das richtige Etikett auf den Bogen', async ({ page }) => {
	seedSQL(`
		INSERT INTO buecher_titel (titel, autor) VALUES ('${titel('Bogen')}', 'F');
		INSERT INTO buecher_exemplare (titel_id, barcode_id)
		SELECT t.id, 'B-SB' || n || '${s}' FROM buecher_titel t, generate_series(1, 6) n
		WHERE t.titel = '${titel('Bogen')}';
	`);
	await uiLogin(page);
	await gehZu(page, '/druck-center');
	await page.getByRole('searchbox', { name: 'Titel im Katalog suchen' }).fill(titel('Bogen'));
	await page.getByRole('button', { name: new RegExp(titel('Bogen')) }).click();
	await page.getByRole('checkbox', { name: 'Alle 6 Exemplare' }).uncheck();
	const feld = page.getByRole('searchbox', { name: 'Exemplar nach Nummer suchen' });
	await feld.click();
	await scanneWieScanner(page, `B-FREMD${s}`);
	await expect(page.getByText(/^Kein Exemplar dieses Titels passt zu/)).toBeVisible();

	await scanneWieScanner(page, `B-SB5${s}`);
	await expect(page.getByText('Exemplare auswählen: 1 von 6')).toBeVisible();
	await expect(feld).toHaveValue('');
});

// Gesucht wird per Scan oft mehrmals hintereinander, ohne das Feld zu leeren. Die Löschfrage am Ende ist
// der Fall, in dem ein gedrückter Knopf am meisten kostet.
test('die Leserdatei findet beim zweiten Scan den zweiten, und ein Scan vor der Löschfrage löscht nichts', async ({
	page
}) => {
	seedSQL(`
		INSERT INTO schueler (vorname, nachname, klasse, barcode_id, abgaenger_jahr, geburtsdatum)
		VALUES ('Scaneins${s}', 'E2E', '07G', 'A-E${s}', 2031, '2013-05-06'),
		       ('Scanzwei${s}', 'E2E', '07G', 'A-Z${s}', 2031, '2013-05-07');
	`);
	await uiLogin(page);
	await gehZu(page, '/schuelerdatei');
	const feld = page.getByRole('searchbox', { name: 'Leser suchen' });
	await feld.click();
	const profil = (/** @type {string} */ name) =>
		page.getByRole('button', { name: new RegExp(`Profil von ${name}${s} `) });
	await scanneWieScanner(page, `A-E${s}`);
	await expect(profil('Scaneins')).toBeVisible();
	await scanneWieScanner(page, `A-Z${s}`);
	await expect(feld).toHaveValue(`A-Z${s}`);
	await expect(profil('Scanzwei')).toBeVisible();

	await profil('Scanzwei').click();
	await page.getByRole('tab', { name: 'Stammdaten & Adresse' }).click();
	await page.getByRole('button', { name: 'Schüler archivieren oder löschen' }).click();
	const frage = page.getByRole('dialog');
	await frage.getByRole('button', { name: 'In den Papierkorb' }).focus();
	await scanneWieScanner(page, `A-E${s}`);
	await expect(
		page.getByText('Der Scan zählt nicht: Erst das Fenster schließen, dann scannen')
	).toBeVisible();
	await expect(frage).toBeVisible();
	expect(
		querySQL(`SELECT count(*) FROM leser WHERE vorname = 'Scanzwei${s}' AND deleted_at IS NULL`)
	).toBe('1');
});
