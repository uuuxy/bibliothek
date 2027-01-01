import { test, expect } from '@playwright/test';
import { uiLogin, uniqueSuffix, einstellungsKategorie, oeffneBestellberichte } from './helpers.js';

// Smoke-Flow Bestellwesen: Lieferant über die UI anlegen → erscheint in der
// Verwaltung → Berichte-Tab validiert Datumsbereiche (Zeitzonen-Fix-Umfeld).
test('Lieferant anlegen und Berichte-Validierung', async ({ page }) => {
	await uiLogin(page);

	// Lieferanten sind seit 25.08.2026 eine Einstellungs-Kategorie, kein Reiter mehr.
	await page.goto('/einstellungen');
	await einstellungsKategorie(page, 'Lieferanten').click();

	const name = `E2E-Buchhandlung-${uniqueSuffix()}`;
	await page.getByRole('button', { name: 'Lieferant anlegen' }).click();
	const fenster = page.getByRole('dialog', { name: 'Lieferant anlegen' });
	await fenster.getByLabel('Name*', { exact: true }).fill(name);
	await fenster.getByLabel('E-Mail*', { exact: true }).fill('e2e@example.com');
	await fenster.getByLabel('Kundennummer*', { exact: true }).fill('K-4711');
	await fenster.getByRole('button', { name: 'Anlegen', exact: true }).click();

	// Der neue Lieferant erscheint in der Verwaltung
	await expect(page.getByText(name)).toBeVisible();

	// Bestellberichte: Lieferantenabrechnung wählen. Die Lieferanten stehen in den
	// Einstellungen.
	await oeffneBestellberichte(page);
	await page.getByRole('radio').nth(2).check();

	// Frei ein Link, gesperrt ein gesperrter Knopf (ui/Button mit href).
	const download = page.getByRole('link', { name: /Als PDF/ });
	await expect(download).toBeVisible();

	// Von > Bis → Button disabled + Fehlermeldung (Client-Validierung)
	await page.locator('#von').fill('2026-07-10');
	await page.locator('#bis').fill('2026-07-01');
	await expect(page.getByText('Das Von-Datum liegt nach dem Bis-Datum')).toBeVisible();
	await expect(page.getByRole('button', { name: /Als PDF/ })).toBeDisabled();
	await expect(download).toHaveCount(0);

	// Zurück in den gültigen Bereich → wieder aktiv
	await page.locator('#bis').fill('2026-07-31');
	await expect(download).toBeVisible();
});
