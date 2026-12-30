import { test, expect } from '@playwright/test';
import { uiLogin, seedSQL, uniqueSuffix, menuepunkt } from './helpers.js';

// Lehrerportal → Reiter „Schulbücher" (03.09.2026): Die Fachsprecher wollen wissen,
// wie viele Mathebücher die Schule hat. Grundlage ist allein die Angabe „Lernmittel" am
// Titel; das Fach gruppiert. Türen /api/portal/lernmittel[/export] hinter der Anmeldung,
// ohne view_books — deshalb als e2e mit der Rolle kollegium, nicht nur am Handler.
const LEHRER_EMAIL = 'e2e-lehrer-schulbuecher@test.local';

test.describe('Lehrerportal: Schulbücher je Fach', () => {
	const s = uniqueSuffix().slice(0, 6);
	const FACH = `E2E-Fach ${s}`;
	const TITEL = `Schulbuch Mathe ${s}`;

	test.beforeAll(() => {
		seedSQL(`
			INSERT INTO benutzer (vorname, nachname, email, rolle, aktiv)
			VALUES ('E2E', 'Fachsprecher', '${LEHRER_EMAIL}', 'kollegium', true)
			ON CONFLICT (email) DO UPDATE SET aktiv = true;
			INSERT INTO systematik_kategorien (kuerzel, bezeichnung) VALUES ('E2EF${s}', '${FACH}');
			WITH t AS (
				INSERT INTO buecher_titel (isbn, titel, autor, subject, ist_lernmittel, jahrgang_von, jahrgang_bis)
				VALUES ('978sb${s}', '${TITEL}', 'Portal Autor', '${FACH}', true, 5, 10)
				RETURNING id
			), f AS (
				-- Kein Lernmittel: darf in der Fach-Kachel NICHT mitzählen.
				INSERT INTO buecher_titel (isbn, titel, autor, subject, ist_lernmittel)
				VALUES ('978fh${s}', 'Freihand ${s}', 'Portal Autor', '${FACH}', false)
				RETURNING id
			)
			INSERT INTO buecher_exemplare (titel_id, barcode_id, ist_ausleihbar)
			SELECT t.id, 'SB-${s}-' || g, true FROM t, generate_series(1, 4) AS g
			UNION ALL
			SELECT f.id, 'FH-${s}-1', true FROM f;
		`);
	});

	test.afterAll(() => {
		seedSQL(`
			DELETE FROM buecher_exemplare WHERE barcode_id LIKE 'SB-${s}-%' OR barcode_id LIKE 'FH-${s}-%';
			DELETE FROM buecher_titel WHERE isbn IN ('978sb${s}', '978fh${s}');
			DELETE FROM systematik_kategorien WHERE bezeichnung = '${FACH}';
		`);
	});

	test('Fach-Karte zählt nur Lernmittel; Suche, Jahrgang, Schulzweig und PDF-Export folgen', async ({
		page
	}) => {
		await uiLogin(page, LEHRER_EMAIL);
		await menuepunkt(page, 'Mein Portal').click();
		await page.getByRole('tab', { name: 'Schulbücher' }).click();

		// Die Fach-Karte: 4 Exemplare, 1 Titel (der Freihand-Titel zählt nicht).
		const karte = page.getByRole('button', { name: new RegExp(`${FACH}`) });
		await expect(karte).toContainText('4 Exemplare');
		await expect(karte).toContainText('1 Titel');

		// Aufklappen zeigt genau das eine Buch des Fachs als Kachel.
		await karte.click();
		const raster = page.getByTestId('schulbuecher-raster');
		await expect(raster.locator('h3')).toHaveCount(1);
		await expect(raster.locator('h3')).toHaveText(TITEL);

		// Suche wirkt serverseitig und auf die Zahlen am Fach: ein Wort, das nur der
		// Freihand-Titel trägt, lässt KEINE Karte übrig (er ist kein Lernmittel).
		const suche = page.getByLabel('Schulbücher durchsuchen');
		await suche.fill(`Freihand ${s}`);
		await expect(page.getByText('Keine Schulbücher passen zu dieser Auswahl')).toBeVisible();

		// Der eigene Titel dagegen bleibt — und nur er.
		await suche.fill(TITEL);
		await expect(page.getByRole('button', { name: new RegExp(FACH) })).toContainText('1 Titel');
		await suche.fill('');
		await expect(page.getByRole('button', { name: new RegExp(`${FACH}`) })).toBeVisible();

		// Jahrgang-Filter über den Draht: Der Seed-Titel trägt die Spanne 5 bis 10, ist also
		// unter Jahrgang 7 dabei und unter Jahrgang 12 nicht.
		const jahrgang = page.getByLabel('Nach Jahrgang filtern');
		await jahrgang.click();
		await page.getByRole('option', { name: 'Jahrgang 7' }).click();
		await expect(page.getByRole('button', { name: new RegExp(FACH) })).toBeVisible();
		await jahrgang.click();
		await page.getByRole('option', { name: 'Jahrgang 12' }).click();
		await expect(page.getByRole('button', { name: new RegExp(FACH) })).toHaveCount(0);
		await jahrgang.click();
		await page.getByRole('option', { name: 'Alle Jahrgänge' }).click();
		await expect(page.getByRole('button', { name: new RegExp(FACH) })).toBeVisible();

		// Ohne Spanne ist der Jahrgang unbekannt (Migration 162): Der Titel steht unter keinem
		// Jahrgang und ohne Filter weiter in der Liste. Jahrgang 8 lag in seiner Spanne und war
		// in dieser Sitzung noch nicht gewählt.
		seedSQL(
			`UPDATE buecher_titel SET jahrgang_von = NULL, jahrgang_bis = NULL WHERE isbn = '978sb${s}'`
		);
		await jahrgang.click();
		await page.getByRole('option', { name: 'Jahrgang 8' }).click();
		await expect(page.getByRole('button', { name: new RegExp(FACH) })).toHaveCount(0);
		await jahrgang.click();
		await page.getByRole('option', { name: 'Alle Jahrgänge' }).click();
		await expect(page.getByRole('button', { name: new RegExp(FACH) })).toBeVisible();

		// Schulzweig: Der Seed-Titel trägt keinen Zweig — „leer heißt gilt für alle", er muss
		// also auch unter Gymnasium erscheinen und unter „Ohne Schulzweig" ebenfalls.
		const zweig = page.getByLabel('Nach Schulzweig filtern');
		await zweig.click();
		await page.getByRole('option', { name: 'Gymnasium' }).click();
		await expect(page.getByRole('button', { name: new RegExp(FACH) })).toBeVisible();
		await zweig.click();
		await page.getByRole('option', { name: 'Ohne Schulzweig' }).click();
		await expect(page.getByRole('button', { name: new RegExp(FACH) })).toBeVisible();
		await zweig.click();
		await page.getByRole('option', { name: 'Alle Schulzweige' }).click();

		// Export: dieselbe Sitzung, PDF mit dem Fach im Dateinamen. Was auf dem Blatt steht,
		// prüft der PG-Test am Inhaltsstrom; hier zählt, dass die Tür ein PDF liefert.
		const res = await page.request.get(
			`/api/portal/lernmittel/export?fach=${encodeURIComponent(FACH)}`
		);
		expect(res.status()).toBe(200);
		expect(res.headers()['content-type']).toContain('application/pdf');
		expect(res.headers()['content-disposition']).toContain('schulbuecher_e2e-fach');
		const körper = await res.body();
		expect(körper.length).toBeGreaterThan(1000);
		expect(körper.subarray(0, 5).toString()).toBe('%PDF-');
	});

	test('Am Handy steht der Name des Fachs über den Zahlen, und keine liegt über „Als PDF“', async ({
		page
	}) => {
		await page.setViewportSize({ width: 390, height: 844 });
		await uiLogin(page, LEHRER_EMAIL);
		await page.goto('/mein-portal');
		await page.getByRole('tab', { name: 'Schulbücher' }).click();
		const karte = page.getByRole('button', { name: new RegExp(FACH) });
		const name = karte.getByText(FACH, { exact: true });

		for (const breite of [360, 390, 1280]) {
			await page.setViewportSize({ width: breite, height: 844 });
			await expect(name, `${breite} px`).toBeVisible();
			const ueberlauf = () => karte.evaluate((k) => k.scrollWidth - k.clientWidth);
			await expect.poll(ueberlauf, `Zeile bei ${breite} px`).toBeLessThanOrEqual(0);
			const gekuerzt = await name.evaluate((n) => n.scrollWidth - n.clientWidth);
			expect(gekuerzt, `Name bei ${breite} px`).toBeLessThanOrEqual(0);
		}
	});
});
