import { test, expect } from '@playwright/test';
import { ADMIN_PASSWORD, gehZu, seedSQL, uiLogin, uniqueSuffix } from './helpers.js';

// Wer die Schule verlassen hat, meldet sich nicht mehr an: Das Markieren in der Akte schließt den
// Zugang, „Rückgängig“ und „Wieder aktiv setzen“ öffnen ihn. Geprüft wird am Anmeldeschirm der
// Person, nicht am Schalter des Kontos.
test('Als ehemalig markiert, kommt ein Kollege nicht mehr hinein, zurückgeholt wieder', async ({
	page,
	browser
}) => {
	test.setTimeout(90_000);
	const suffix = uniqueSuffix();
	const email = `rike-${suffix}@schule.example`;
	const nachname = `Ruhestand-${suffix}`;
	// Die Leserzeile legt der Trigger trg_benutzer_hat_leserzeile zum Konto an.
	seedSQL(`
		INSERT INTO benutzer (vorname, nachname, email, rolle, aktiv)
		VALUES ('Rike', '${nachname}', '${email}', 'kollegium', true);
	`);
	const kontext = await browser.newContext();
	try {
		const kollege = await kontext.newPage();
		await uiLogin(kollege, email);

		await uiLogin(page);
		await gehZu(page, '/schuelerdatei');
		await page.getByRole('searchbox', { name: 'Leser suchen' }).fill(nachname);
		await page
			.getByRole('button', { name: `Profil von Rike ${nachname} anzeigen, Lehrkraft` })
			.click();
		const markieren = page.getByRole('button', { name: 'Als ehemalig markieren' });
		const zurueckholen = page.getByRole('button', { name: 'Wieder aktiv setzen' });
		await markieren.click();
		await expect(
			page.getByText(
				`Rike ${nachname} steht jetzt unter „Ehemalige“ und kann sich nicht mehr anmelden`
			)
		).toBeVisible();
		await expect(zurueckholen).toBeVisible();
		await expect(page.getByRole('button', { name: /^Abgang/ })).toBeVisible();

		// Die offene Anmeldung der Person endet mit, und eine neue bekommt sie nicht.
		await kollege.reload();
		await expect(kollege.locator('#login-email'), 'die offene Anmeldung endet').toBeVisible();
		const anmelden = async () => {
			await kollege.locator('#login-email').fill(email);
			await kollege.locator('#login-password').fill(ADMIN_PASSWORD);
			await kollege.getByRole('button', { name: 'Anmelden' }).click();
		};
		await anmelden();
		await expect(kollege.getByText(/Konto deaktiviert/)).toBeVisible();

		await page.getByRole('button', { name: 'Rückgängig' }).click();
		await expect(
			page.getByText(
				`Rike ${nachname} steht wieder unter „Aktive Leser“ und kann sich wieder anmelden`
			)
		).toBeVisible();
		await anmelden();
		await expect(kollege.getByRole('button', { name: 'Abmelden', exact: true })).toBeVisible();

		await markieren.click();
		await expect(zurueckholen).toBeVisible();
		await gehZu(page, '/schuelerdatei');
		await page.getByRole('tab', { name: 'Ehemalige' }).click();
		await page.getByRole('searchbox', { name: 'Ehemalige suchen' }).fill(nachname);
		const zeile = page.getByRole('row').filter({ hasText: nachname });
		await expect(zeile.getByRole('cell', { name: 'Lehrkraft', exact: true })).toBeVisible();
		await zeile.getByRole('button', { name: `Profil von Rike ${nachname} anzeigen` }).click();
		await zurueckholen.click();
		await expect(markieren).toBeVisible();
	} finally {
		await kontext.close();
		seedSQL(`
			WITH weg AS (DELETE FROM benutzer WHERE email = '${email}' RETURNING leser_id)
			DELETE FROM leser WHERE id IN (SELECT leser_id FROM weg);
		`);
	}
});
