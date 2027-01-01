// Die eingeklappte Navigation (64 px) klappt wie bei Gmail auf, solange die Maus über ihr steht,
// und liegt dabei über dem Inhalt. Gemessen wird, was nur der Browser zeigt: Kein Symbol wechselt
// seinen Platz, die Überschriften erscheinen in ihrer Zeile, der Inhalt rückt nicht, die Fläche
// liegt oben und trägt Erhebung statt Rahmen (e2e/m3-bauform.spec.js). Nach der Wahl eines Ziels
// ist der Inhalt wieder frei.
import { test, expect } from '@playwright/test';
import { uiLogin, gehZu, menuepunkt, seedSQL, uniqueSuffix } from './helpers.js';

/** Lage jedes Navigationsziels: Oberkante und Mitte des Symbols. Läuft im Browser. */
const LAGE = () =>
	[...document.querySelectorAll('aside nav button')]
		.filter((b) => b.querySelector('.icon'))
		.map((b) => {
			const symbol = /** @type {HTMLElement} */ (b.querySelector('.icon')).getBoundingClientRect();
			return `${Math.round(b.getBoundingClientRect().y)}/${Math.round(symbol.x + symbol.width / 2)}`;
		});

test('Eingeklappte Navigation: klappt unter der Maus über dem Inhalt auf, ohne dass etwas rückt', async ({
	page
}) => {
	// Unter 1280 px beginnt die Navigation eingeklappt.
	await page.setViewportSize({ width: 1100, height: 900 });
	await uiLogin(page);
	await gehZu(page, '/schuelerdatei');
	const leiste = page.locator('aside', { has: page.locator('nav') });
	const suche = page.getByRole('searchbox', { name: 'Leser suchen' });
	await expect(leiste.getByRole('button', { name: 'Navigation ausklappen' })).toBeVisible();
	await expect(leiste.getByText('Mahnwesen', { exact: true })).toHaveCount(0);
	// Wie bei Gmail: Die Überschrift hat schmal ihre Zeile ohne Text, „System" ist ein Eintrag wie
	// „Mehr", und seine Ziele erscheinen erst nach dem Klick.
	await expect(leiste.getByText('Verwaltung', { exact: true })).toHaveCount(0);
	const system = leiste.getByRole('button', { name: 'System', exact: true });
	await expect(system).toBeVisible();
	await expect(menuepunkt(page, 'System-Logs')).toHaveCount(0);

	const vorher = await page.evaluate(LAGE);
	const sucheVorher = await suche.boundingBox();
	expect(vorher.length, 'keine Navigationsziele gefunden').toBeGreaterThan(10);

	const ziel = await menuepunkt(page, 'Mahnwesen').boundingBox();
	if (!ziel) throw new Error('Mahnwesen hat keine Fläche');
	await page.mouse.move(ziel.x + ziel.width / 2, ziel.y + ziel.height / 2);
	const name = leiste.getByText('Mahnwesen', { exact: true });
	await expect(name).toBeVisible();
	// Die Breite wächst über 300 ms; gemessen wird danach.
	await expect.poll(async () => (await leiste.locator('> div').boundingBox())?.width).toBe(256);

	await expect(
		leiste.getByText('Verwaltung', { exact: true }),
		'Überschrift aufgeklappt'
	).toBeVisible();
	expect(await page.evaluate(LAGE), 'Symbole nach dem Aufklappen').toEqual(vorher);
	expect(await suche.boundingBox(), 'der Inhalt darf nicht rücken').toEqual(sucheVorher);
	expect((await leiste.boundingBox())?.width, 'Platz der Leiste im Seitenaufbau').toBe(64);

	const flaeche = await leiste.locator('> div').evaluate((e) => {
		const stil = getComputedStyle(e);
		const r = e.getBoundingClientRect();
		const oben = document.elementFromPoint(r.right - 20, r.y + r.height / 2);
		return {
			rahmen: stil.borderRightWidth,
			schatten: stil.boxShadow,
			obenAuf: !!oben && e.contains(oben)
		};
	});
	expect(flaeche.rahmen, 'über dem Inhalt kein Rahmen (M3: Rahmen oder Erhebung)').toBe('0px');
	expect(flaeche.schatten, 'über dem Inhalt mit Erhebung').not.toBe('none');
	expect(flaeche.obenAuf, 'die Fläche liegt über dem Inhalt').toBe(true);

	// „System" aufklappen ist keine Wahl: Die Leiste bleibt offen und zeigt seine Ziele.
	await system.click();
	await expect(menuepunkt(page, 'System-Logs')).toBeVisible();
	await expect(name, 'nach „System" noch aufgeklappt').toBeVisible();

	await name.click();
	await expect(page).toHaveURL(/\/mahnwesen$/);
	await expect(name, 'nach der Wahl wieder eingeklappt').toHaveCount(0);

	// Weg und wieder hin: Sie klappt erneut auf.
	await page.mouse.move(700, 450);
	await page.mouse.move(ziel.x + ziel.width / 2, ziel.y + ziel.height / 2);
	await expect(leiste.getByText('Mahnwesen', { exact: true })).toBeVisible();
	await page.mouse.move(700, 450);
	await expect(leiste.getByText('Mahnwesen', { exact: true })).toHaveCount(0);
});

// Die Leiste mit der Auswahl trägt dieselbe Ebene wie die aufgeklappte Navigation und steht im DOM
// dahinter; darunter bleibt sie nur, weil jede Seite ihre Ebenen für sich behält (App.svelte, isolate).
test('Die aufgeklappte Navigation liegt über der Leiste mit der Auswahl', async ({ page }) => {
	const s = uniqueSuffix();
	seedSQL(`
		INSERT INTO leser (barcode_id, vorname, nachname, klasse, art, abgaenger_jahr)
		VALUES ('E2E-NAV-${s}', 'Nele', 'Auswahl${s}', '07A', 'schueler',
			EXTRACT(YEAR FROM CURRENT_DATE)::int + 5);
	`);
	// So schmal, dass die aufgeklappte Navigation (256 px) den Anfang der Leiste trifft.
	await page.setViewportSize({ width: 760, height: 900 });
	await uiLogin(page);
	await gehZu(page, '/schuelerdatei');
	await page.getByRole('searchbox', { name: 'Leser suchen' }).fill(`Auswahl${s}`);
	await page.getByRole('checkbox', { name: new RegExp(`Auswahl${s}`) }).click({ force: true });
	const auswahl = page.getByRole('region', { name: /Aktionen für die ausgewählten/ });
	await expect(auswahl).toBeVisible();

	await page.mouse.move(32, 300);
	const navigation = page.locator('aside:has(nav) > div');
	await expect.poll(async () => (await navigation.boundingBox())?.width).toBe(256);
	const pille = await auswahl.locator('> div').boundingBox();
	if (!pille) throw new Error('Die Leiste mit der Auswahl hat keine Fläche');
	expect(pille.x, 'die Navigation reicht nicht bis zur Leiste').toBeLessThan(240);
	const oben = await navigation.evaluate(
		(el, [x, y]) => el.contains(document.elementFromPoint(x, y)),
		[250, pille.y + pille.height / 2]
	);
	expect(oben, 'die Leiste mit der Auswahl verdeckt die Navigation').toBe(true);
});

// Ein Dialog liegt über der Navigation, eingeklappt wie ausgeklappt: Über den Inhalt hebt sich
// die Leiste nur, solange sie unter der Maus aufgeklappt ist. Viele Dialoge stehen im Inhalt
// in einem eigenen Stapelkontext; läge die Leiste immer oben, verdeckte sie deren linken Rand.
for (const breite of [1100, 1710]) {
	test(`Ein Dialog liegt über der Navigation (${breite} px)`, async ({ page }) => {
		await page.setViewportSize({ width: breite, height: 900 });
		await uiLogin(page);
		await gehZu(page, '/schulklassen');
		await page.getByRole('button', { name: 'Klassensatz anlegen' }).click();
		await expect(page.locator('#book-search-field')).toBeVisible();
		const leisteOben = await page.evaluate(() => {
			const leiste = document.querySelector('aside:has(nav)');
			const punkt = document.elementFromPoint(32, 400);
			return !!leiste && !!punkt && leiste.contains(punkt);
		});
		expect(leisteOben, 'die Navigation liegt über dem Schleier des Dialogs').toBe(false);
	});
}
