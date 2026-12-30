import { test, expect } from '@playwright/test';

// Die Schüleransicht zum Vorführen (docs/FACHKONZEPT.md 16.4). Der Stack ist kein Server zum Vorführen;
// dass sie eingeschaltet ist, sagt deshalb die Antwort hier.

/** @param {import('@playwright/test').Page} page */
async function schalteEin(page) {
	await page.route('**/api/public/schule', async (route) => {
		const antwort = await route.fetch();
		const json = { ...(await antwort.json()), schueleransicht: true };
		await route.fulfill({ response: antwort, json });
	});
}

test('Schüleransicht: Der Demo-Zugang im Schüler-Login öffnet die Seite eines erfundenen Kindes', async ({
	page
}) => {
	await schalteEin(page);
	/** @type {string[]} */
	const amServer = [];
	page.on('request', (r) => {
		const { pathname } = new URL(r.url());
		if (r.method() !== 'GET' || pathname.startsWith('/api/public/schuelerkonto')) {
			amServer.push(`${r.method()} ${pathname}`);
		}
	});

	await page.setViewportSize({ width: 390, height: 844 });
	await page.goto('/katalog');
	await expect(page.getByText('Benutzername demo, Passwort demo')).toBeInViewport({ ratio: 1 });
	await expect(page.getByText('im normalen Programm nicht zu sehen')).toBeInViewport({ ratio: 1 });
	// Vor der Anmeldung ist vom Katalog nichts zu sehen.
	await expect(page.getByLabel('Benutzername')).toBeFocused();
	await expect(page.getByRole('searchbox')).toHaveCount(0);
	await expect(page.getByRole('tab')).toHaveCount(0);
	await page.getByLabel('Benutzername').fill('demo');
	await page.getByLabel('Passwort').fill('demo');
	await page.getByRole('button', { name: 'Anmelden' }).click();
	await expect(page.getByRole('searchbox')).toBeFocused();
	for (const text of ['Mia Muster, Klasse 6b', 'Demo mit erfundenen Daten'])
		await expect(page.getByText(text)).toBeInViewport({ ratio: 1 });
	await page.getByRole('tab', { name: 'Deine Ausleihen' }).click();

	const tagebuch = page.getByRole('listitem').filter({ hasText: 'Gregs Tagebuch' });
	await expect(tagebuch).toContainText(/noch\s2.mal/);
	await tagebuch.getByRole('button', { name: /verlängern$/ }).click();
	await expect(tagebuch).toContainText(/noch\s1.mal/);

	// Neu geladen ist abgemeldet, wie im Schülerkonto. Nichts davon stand je am Server.
	await page.reload();
	await expect(page.getByLabel('Benutzername')).toHaveValue('');
	await expect(page.getByText('Demo mit erfundenen Daten')).toHaveCount(0);
	expect(amServer).toEqual([]);
});

test('Schüleransicht: Ohne den Schalter am Server steht nirgends etwas von einer Demo', async ({
	page
}) => {
	await page.goto('/');
	await expect(page.getByRole('button', { name: 'Anmelden' })).toBeVisible();
	await expect(page.getByText(/Demo|Schüleransicht/)).toHaveCount(0);

	const schule = page.waitForResponse('**/api/public/schule');
	await page.goto('/katalog');
	expect(await (await schule).json()).toMatchObject({ schueleransicht: false });
	await expect(page.getByText('DSGVO-konform')).toBeVisible();
	await expect(page.getByRole('searchbox')).toBeVisible();
	await expect(page.getByRole('tab')).toHaveCount(0);
});
