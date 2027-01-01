import { test, expect } from '@playwright/test';
import { uiLogin, seedSQL, gehZu, einstellungsKategorie, uniqueSuffix } from './helpers.js';

// Lehnt der Server einen neuen Lieferanten ab, bleibt die Eingabe zum Berichtigen stehen; erst
// das Anlegen schließt das Fenster. Abgelehnt wird über das Netz, angelegt am echten Server.
const NAME = `E2E-Abgelehnt-${uniqueSuffix().slice(0, 6)}`;

test.afterEach(() => {
	seedSQL(`DELETE FROM lieferanten WHERE name LIKE 'E2E-Abgelehnt-%'`);
});

test('Ein abgelehnter Lieferant lässt die Eingabe stehen, das Anlegen schließt das Fenster', async ({
	page
}) => {
	await uiLogin(page);
	await gehZu(page, '/einstellungen');
	await einstellungsKategorie(page, 'Lieferanten').click();

	const oeffnen = page.getByRole('button', { name: 'Lieferant anlegen' });
	const fenster = page.getByRole('dialog', { name: 'Lieferant anlegen' });
	const name = fenster.getByLabel('Name*', { exact: true });
	await oeffnen.click();
	await name.fill(NAME);
	await fenster.getByLabel('E-Mail*', { exact: true }).fill('abgelehnt@example.org');
	await fenster.getByLabel('Kundennummer*', { exact: true }).fill('K-ABGELEHNT');
	const anlegen = fenster.getByRole('button', { name: 'Anlegen', exact: true });

	await page.route('**/api/lieferanten', (route) =>
		route.request().method() === 'POST'
			? route.fulfill({
					status: 400,
					contentType: 'application/json',
					body: JSON.stringify({ error: 'Probe: abgelehnt' })
				})
			: route.fallback()
	);
	await anlegen.click();
	const meldung = page.getByRole('dialog', { name: 'Nicht angelegt' });
	await expect(meldung).toContainText('Probe: abgelehnt');
	await meldung.getByRole('button', { name: 'Abbrechen' }).click();
	await expect(name, 'abgelehnt: die Eingabe bleibt').toHaveValue(NAME);

	await page.unroute('**/api/lieferanten');
	await anlegen.click();
	await expect(fenster).toHaveCount(0);
	await expect(page.getByRole('table').getByText(NAME)).toBeVisible();
	await oeffnen.click();
	await expect(name, 'das nächste Anlegen beginnt leer').toHaveValue('');
});
