import { test, expect } from '@playwright/test';
import { uiLogin, seedSQL, seedBenutzer, uniqueSuffix, menuepunkt } from './helpers.js';

// Der Nachweis zum 15.3. und 15.9.: je Fach, was es gibt, was verliehen und was verfügbar ist, darunter
// die ausgesonderten Schulbücher. Wie gezählt wird, prüfen die Go-Tests
// (internal/api/katalog/schulbuchbestand_tuer_pg_test.go); hier steht der Weg durch den Browser.
test('Schulbuch-Bestand: je Fach die Schulbücher, darunter die Aussonderungen, und als PDF', async ({
	page
}) => {
	const s = uniqueSuffix();
	const fach = `E2E-Fach ${s}`;
	const helfer = `helfer-bestand-${s}@test.local`;
	seedBenutzer(helfer, 'helfer');
	seedSQL(`
		INSERT INTO systematik_kategorien (kuerzel, bezeichnung) VALUES ('SB${s}', '${fach}');
		INSERT INTO buecher_titel (titel, signatur, subject, ist_lernmittel, jahrgang_von, jahrgang_bis)
		VALUES ('E2E-SB Rechnen ${s}', 'Mat', '${fach}', true, 5, 6), ('E2E-SB Formeln ${s}', 'Mat', '${fach}', true, 7, 10),
		       ('E2E-SB Roman ${s}', 'Jug', '${fach}', false, NULL, NULL);
		INSERT INTO buecher_exemplare (titel_id, barcode_id, ist_ausleihbar)
		SELECT t.id, 'E2E-SB-' || n || '-' || left(split_part(t.titel, ' ', 2), 2) || '-${s}', n > 1
		FROM buecher_titel t, generate_series(1, 4) n
		WHERE t.titel LIKE 'E2E-SB % ${s}' AND (n <= 2 OR t.titel LIKE '%Rechnen%');
		UPDATE buecher_exemplare SET ist_ausgesondert = true, ist_ausleihbar = false, aussonderung_grund = 'AUSSORTIERT'
		WHERE barcode_id IN ('E2E-SB-4-Re-${s}', 'E2E-SB-2-Ro-${s}');
	`);
	try {
		await uiLogin(page, helfer);
		// Der erste Tag des Zeitraums steht oben: Andere Tests sondern heute aus, und die Seite zeichnet
		// zuerst 50 Zeilen.
		const antwort = await page.request.get('/api/bestand/schulbuecher');
		const [, tag, monat, jahr] = /(\d\d)\.(\d\d)\.(\d{4})/.exec(
			(await antwort.json()).aussonderungen.titel
		) ?? ['', '', '', ''];
		seedSQL(`UPDATE buecher_exemplare SET ausgesondert_am = TIMESTAMPTZ '${jahr}-${monat}-${tag} 10:00:00 Europe/Berlin'
			WHERE barcode_id LIKE 'E2E-SB-%-${s}' AND ist_ausgesondert;`);

		await menuepunkt(page, 'Berichte').click();
		await page.getByRole('tab', { name: 'Schulbuch-Bestand' }).click();
		await expect(page.getByRole('heading', { name: `${fach} · 5 Exemplare` })).toBeVisible();
		await expect(
			page.getByText(/Titel mit .* Exemplaren: .* gesperrt, reserviert oder/)
		).toBeVisible();
		const tabelle = page.getByRole('table', { name: `Schulbuch-Bestand, ${fach}` });
		const zeilen = tabelle.locator('tbody tr');
		await expect(zeilen).toHaveText([/Rechnen.*5–6\s*3\s*0\s*2/s, /Formeln.*7–10\s*2\s*0\s*1/s]);
		await tabelle.getByRole('button', { name: 'Nach Titel sortieren' }).click();
		await expect(zeilen).toHaveText([/Formeln/, /Rechnen/]);

		const weg = page.getByRole('table', { name: /Aussonderungen seit dem/ });
		await expect(weg.getByRole('row').filter({ hasText: `E2E-SB-4-Re-${s}` })).toContainText(
			'Alter Bestand'
		);
		await expect(weg.getByText(`E2E-SB-2-Ro-${s}`), 'kein Schulbuch').toHaveCount(0);

		const druck = page.getByRole('link', { name: 'Ausdrucken' });
		await expect(druck).toHaveAttribute('target', '_blank');
		const blatt = await page.request.get((await druck.getAttribute('href')) ?? '');
		expect(blatt.status()).toBe(200);
		expect(blatt.headers()['content-type']).toContain('application/pdf');
		expect((await blatt.body()).subarray(0, 4).toString()).toBe('%PDF');
	} finally {
		seedSQL(`
			DELETE FROM buecher_titel WHERE titel LIKE 'E2E-SB % ${s}';
			DELETE FROM systematik_kategorien WHERE bezeichnung = '${fach}';
			DELETE FROM benutzer WHERE email = '${helfer}';
		`);
	}
});
