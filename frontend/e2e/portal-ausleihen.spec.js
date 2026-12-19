import { test, expect } from '@playwright/test';
import { uiLogin, seedSQL, uniqueSuffix, menuepunkt } from './helpers.js';

// „Mein Portal → Deine Ausleihen“: Die Lehrkraft sieht, was auf sie ausgeliehen ist, und nichts von
// anderen. Ihre Rolle darf die Leserakte nicht öffnen; ob die Tür des Portals ihr trotzdem die eigene
// Liste gibt, zeigt erst der Lauf mit ihrem Konto.
const LEHRER = 'e2e-ausleihen@test.local';

test.describe('Mein Portal: Deine Ausleihen', () => {
	const s = uniqueSuffix().slice(0, 6);
	const SATZ = `Ausleihsatz ${s}`;
	const EINZELN = `Einzelbuch ${s}`;
	const FREMD = `Fremdes Buch ${s}`;

	test.beforeAll(() => {
		seedSQL(`
			INSERT INTO benutzer (vorname, nachname, email, rolle, aktiv) VALUES ('E2E', 'Ausleihen', '${LEHRER}', 'kollegium', true) ON CONFLICT (email) DO UPDATE SET aktiv = true;
			INSERT INTO leser (vorname, nachname, art) VALUES ('Fremd', 'Ausleihen ${s}', 'lehrkraft');
			INSERT INTO buecher_titel (titel) VALUES ('${SATZ}'), ('${EINZELN}'), ('${FREMD}');
			INSERT INTO buecher_exemplare (titel_id, barcode_id, ist_ausleihbar)
				SELECT id, 'PA-${s}-' || row_number() OVER (), true FROM buecher_titel, generate_series(1, CASE WHEN titel = '${SATZ}' THEN 3 ELSE 1 END) WHERE titel IN ('${SATZ}', '${EINZELN}', '${FREMD}');
			INSERT INTO ausleihen (exemplar_id, schueler_id, ausgeliehen_am, rueckgabe_frist, ist_handapparat)
				SELECT e.id, CASE WHEN t.titel = '${FREMD}' THEN f.id ELSE k.leser_id END,
					CASE WHEN t.titel = '${SATZ}' THEN TIMESTAMPTZ '2026-08-17 10:00+02' ELSE TIMESTAMPTZ '2026-12-01 10:00+01' END, TIMESTAMPTZ '2027-07-31 12:00+02', true
				FROM buecher_exemplare e JOIN buecher_titel t ON t.id = e.titel_id, benutzer k, leser f
				WHERE e.barcode_id LIKE 'PA-${s}-%' AND k.email = '${LEHRER}' AND f.nachname = 'Ausleihen ${s}';
		`);
	});

	test.afterAll(() => {
		seedSQL(`
			DELETE FROM ausleihen WHERE exemplar_id IN (SELECT id FROM buecher_exemplare WHERE barcode_id LIKE 'PA-${s}-%');
			DELETE FROM buecher_exemplare WHERE barcode_id LIKE 'PA-${s}-%';
			DELETE FROM buecher_titel WHERE titel IN ('${SATZ}', '${EINZELN}', '${FREMD}');
			DELETE FROM leser WHERE nachname = 'Ausleihen ${s}';
		`);
	});

	test('zeigt die eigenen Ausleihen, den Klassensatz in einer Zeile, und nach der Rückgabe keine mehr', async ({
		page
	}) => {
		await uiLogin(page, LEHRER);
		await menuepunkt(page, 'Mein Portal').click();
		const reiter = page.getByRole('tab', { name: 'Deine Ausleihen' });
		await reiter.click();

		const zeilen = page.locator('#hauptinhalt').getByRole('listitem');
		await expect(zeilen).toHaveCount(2);
		await expect(zeilen.nth(0)).toContainText(EINZELN);
		await expect(zeilen.nth(0)).toContainText('seit 01.12.2026');
		await expect(zeilen.nth(1)).toContainText(SATZ);
		await expect(zeilen.nth(1)).toContainText('3 Stück · seit 17.08.2026');

		seedSQL(
			`UPDATE ausleihen SET rueckgabe_am = now() WHERE exemplar_id IN (SELECT id FROM buecher_exemplare WHERE barcode_id LIKE 'PA-${s}-%')`
		);
		await page.getByRole('tab', { name: 'LMF-Plan' }).click();
		await reiter.click();
		await expect(page.getByText('Keine Ausleihen')).toBeVisible();
		await expect(zeilen).toHaveCount(0);
	});

	test('ohne Anmeldung bleibt die Tür zu', async ({ request }) => {
		expect((await request.get('/api/ausleihen/eigene')).status()).toBe(401);
	});
});
