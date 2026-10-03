import { test, expect } from '@playwright/test';
import { uiLogin, apiPost, csrfToken, querySQL, seedSQL, uniqueSuffix } from './helpers.js';

// Bücher-CRUD über die /api/books-Schnittstelle (die auch das Admin-Formular
// nutzt) + Katalog-Suche im UI + der Signatur-Schutz aus Migration 038:
// Ein Altsoftware-Import ohne Signaturspalte darf eine bestehende Buchrücken-
// Signatur NIE überschreiben (COALESCE(NULLIF(…)) in UpsertBookTitle).
test('Bücher: anlegen, Exemplare, Katalog-Suche, Signatur übersteht Altsoftware-Import', async ({
	page
}) => {
	await uiLogin(page);
	const suffix = uniqueSuffix();
	// 13-stellige, garantiert eindeutige Ziffern-ISBN (Format-Validierung!)
	const isbn = `9781${String(Date.now()).slice(-9)}`;
	const titel = `E2E-CRUD-Buch-${suffix}`;

	try {
		// 1. Anlegen mit Signatur und 2 Exemplaren (stock erzeugt Barcodes)
		// coverUrl gesetzt: sonst startet der Handler einen externen
		// ISBN-Metadaten-Lookup (langsam/offline-abhängig)
		const created = await apiPost(page, '/api/books', {
			isbn,
			title: titel,
			author: 'E2E Autor',
			signatur: 'E2E SIG',
			coverUrl: '/covers/e2e-dummy.jpg',
			subject: '',
			gradeLevel: 7,
			track: '',
			stock: 2
		});
		expect(created.ok(), `Buch anlegen: ${created.status()}`).toBeTruthy();
		expect(querySQL(`SELECT signatur FROM buecher_titel WHERE isbn = '${isbn}'`)).toBe('E2E SIG');
		expect(
			querySQL(
				`SELECT count(*) FROM buecher_exemplare e JOIN buecher_titel t ON t.id = e.titel_id WHERE t.isbn = '${isbn}'`
			)
		).toBe('2');

		// 2. Katalog-Suche im UI: Titel finden, Karte zeigt die ISBN
		await page.getByTitle('Medienkatalog').click();
		await page.getByRole('tab', { name: 'Suche & Filter' }).click();
		// Ueber den zugaenglichen Namen, nicht ueber den Platzhalter: Der Text im Feld ist
		// Beschriftung und darf sich aendern (am 10.08.2026 tat er das, als alle Suchfelder
		// auf ein Bauteil kamen). Der aria-label sagt, WAS das Feld ist.
		const suche = page.getByRole('searchbox', {
			name: 'Suchen nach Titel, Fach, Klasse oder Autor'
		});
		await expect(suche).toBeVisible({ timeout: 15000 });
		await suche.fill(titel);
		await expect(page.getByText(titel).first()).toBeVisible();
		await expect(page.getByText(`ISBN: ${isbn}`).first()).toBeVisible();

		// 3. Signatur-Schutz über den ECHTEN Import-Pfad: Altsoftware-CSV hat
		//    keine Buchrücken-Signaturspalte → Upsert kommt mit leerer
		//    Signatur an und darf 'E2E SIG' nicht überschreiben
		const csv = `Titel,ISBN,Barcode\n${titel},${isbn},LIT-${suffix}`;
		const token = await csrfToken(page);
		const imported = await page.request.post('/api/import/altsoftware', {
			headers: { 'X-CSRF-Token': token },
			multipart: {
				file: { name: 'altsoftware.csv', mimeType: 'text/csv', buffer: Buffer.from(csv) }
			}
		});
		expect(imported.ok(), `Altsoftware-Import: ${imported.status()}`).toBeTruthy();

		expect(querySQL(`SELECT signatur FROM buecher_titel WHERE isbn = '${isbn}'`)).toBe('E2E SIG');
		// Das importierte Exemplar ist zusätzlich angekommen
		expect(
			querySQL(`SELECT count(*) FROM buecher_exemplare WHERE barcode_id = 'LIT-${suffix}'`)
		).toBe('1');
	} finally {
		seedSQL(`
            DELETE FROM buecher_exemplare WHERE titel_id IN (SELECT id FROM buecher_titel WHERE isbn = '${isbn}');
            DELETE FROM buecher_titel WHERE isbn = '${isbn}';
        `);
	}
});

// Gate zur schlanken Katalogliste: GET /api/books liefert erweiterteEigenschaften leer, und
// das Bearbeiten-Formular schickt per PUT das ganze Objekt zurück. Würde das Formular aus der
// Listenzeile befüllt, leerte „Bearbeiten → Speichern“ die Eigenschaften still. Das Formular
// muss deshalb vom Einzel-Read (/api/books/{id}) befüllt werden. Der Test geht den Klickpfad:
// öffnen, nichts ändern, speichern. Die toHaveValue-Prüfung schlägt schon beim Öffnen fehl,
// wenn das Formular aus der schlanken Liste käme (leerer Standort).
test('Bücher: Bearbeiten ohne Änderung erhält die erweiterten Eigenschaften', async ({ page }) => {
	await uiLogin(page);
	const suffix = uniqueSuffix();
	const isbn = `9782${String(Date.now()).slice(-9)}`;
	const titel = `E2E-Blank-Buch-${suffix}`;
	const standort = `Standort ${suffix}`;

	try {
		const created = await apiPost(page, '/api/books', {
			isbn,
			title: titel,
			author: 'E2E Autor',
			signatur: 'E2E SIG',
			coverUrl: '/covers/e2e-dummy.jpg',
			subject: '',
			gradeLevel: 7,
			track: '',
			stock: 1,
			erweiterteEigenschaften: { regal: `R-${suffix}`, standort }
		});
		expect(created.ok(), `Buch anlegen: ${created.status()}`).toBeTruthy();

		await page.getByTitle('Medienkatalog').click();
		await page.getByRole('tab', { name: 'Titel-Verwaltung' }).click();
		const suche = page.getByRole('searchbox', { name: 'Bücher durchsuchen' });
		await expect(suche).toBeVisible({ timeout: 15000 });
		await suche.fill(titel);
		await page.getByText(titel).first().click();

		// Beweis der Quelle: Das Formular zeigt den Standort — die schlanke Listenzeile
		// hätte hier ein leeres Feld.
		const feld = page.locator('#buch-standort');
		await expect(feld).toBeVisible({ timeout: 15000 });
		await expect(feld).toHaveValue(standort);

		await page.getByRole('button', { name: 'Speichern' }).click();
		await expect(page.getByText('Buch erfolgreich gespeichert!')).toBeVisible({
			timeout: 15000
		});

		expect(
			querySQL(
				`SELECT erweiterte_eigenschaften->>'standort' FROM buecher_titel WHERE isbn = '${isbn}'`
			)
		).toBe(standort);
		expect(
			querySQL(
				`SELECT erweiterte_eigenschaften->>'regal' FROM buecher_titel WHERE isbn = '${isbn}'`
			)
		).toBe(`R-${suffix}`);
	} finally {
		seedSQL(`
            DELETE FROM buecher_exemplare WHERE titel_id IN (SELECT id FROM buecher_titel WHERE isbn = '${isbn}');
            DELETE FROM buecher_titel WHERE isbn = '${isbn}';
        `);
	}
});
