import { test, expect } from '@playwright/test';

// Die Schüleransicht zum Vorführen (docs/FACHKONZEPT.md 16.4). Der Stack ist kein Server zum Vorführen;
// dass sie eingeschaltet ist, sagen deshalb die Antworten hier.

/** @param {import('@playwright/test').Page} page */
async function schalteEin(page) {
	for (const tuer of ['**/api/auth/domain', '**/api/public/schule']) {
		await page.route(tuer, async (route) => {
			const antwort = await route.fetch();
			const json = { ...(await antwort.json()), schueleransicht: true };
			await route.fulfill({ response: antwort, json });
		});
	}
}

test('Schüleransicht: ein Klick unter der Anmeldung zeigt die Seite eines erfundenen Kindes', async ({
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
	await page.goto('/');
	await expect(page.getByText('im normalen Programm nicht zu sehen')).toBeInViewport({ ratio: 1 });
	await page.getByRole('link', { name: 'Schüleransicht' }).click();
	await expect(page.getByRole('heading', { name: 'Mia Muster, Klasse 6b' })).toBeVisible();
	await expect(page.getByText('Demo mit erfundenen Daten')).toBeInViewport({ ratio: 1 });

	const tagebuch = page.getByRole('listitem').filter({ hasText: 'Gregs Tagebuch' });
	await expect(tagebuch).toContainText(/noch\s2.mal/);
	await tagebuch.getByRole('button', { name: /verlängern$/ }).click();
	await expect(tagebuch).toContainText(/noch\s1.mal/);

	// Neu geladen ist alles wie am Anfang: Nichts davon stand je am Server.
	await page.reload();
	await expect(tagebuch).toContainText(/noch\s2.mal/);
	expect(amServer).toEqual([]);
});

test('Schüleransicht: ohne den Schalter am Server gibt es sie nicht, auch nicht mit der Adresse', async ({
	page
}) => {
	const domain = page.waitForResponse('**/api/auth/domain');
	await page.goto('/');
	expect(await (await domain).json()).toMatchObject({ schueleransicht: false });
	await expect(page.getByRole('button', { name: 'Anmelden' })).toBeVisible();
	await expect(page.getByText('Schüleransicht')).toHaveCount(0);

	await page.goto('/katalog?schueleransicht');
	await expect(page.getByText('DSGVO-konform')).toBeVisible();
	await expect(page.getByText('Mia Muster')).toHaveCount(0);
});
