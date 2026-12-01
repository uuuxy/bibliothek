import { test, expect } from '@playwright/test';
import { uiLogin, seedBenutzer } from './helpers.js';

// Eine Adresse, die keinen Bildschirm zeigt, bleibt nicht im Verlauf: „Zurück“ führte auf sie und von
// dort wieder auf die Seite, die man gerade verließ.
for (const [welche, adresse, landet] of [
	['alte', '/bestandsbuecher', '/berichte'],
	['gesperrte', '/einstellungen', '/kiosk']
]) {
	test(`„Zurück“ verlässt eine ${welche} Adresse`, async ({ page }) => {
		const email = 'e2e-verlauf-helfer@test.local';
		seedBenutzer(email, 'helfer');
		await uiLogin(page, email);
		await page.goto('/medienkatalog');
		await page.goto(adresse);
		await expect(page).toHaveURL(new RegExp(`${landet}$`));

		await page.goBack();
		await expect(page).toHaveURL(/\/medienkatalog$/);
	});
}
