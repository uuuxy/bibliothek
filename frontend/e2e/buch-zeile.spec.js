import { test, expect } from '@playwright/test';
import { uiLogin, seedSQL, seedCoverDatei, seedBenutzer, uniqueSuffix, gehZu } from './helpers.js';

// Die Listenzeile mit dem Buch vorn (ui/BuchZeile): Klassensatz-Reservierungen und Meldungen der
// Bibliothek, die eigenen im Kollegiums-Portal. Gemessen wird, was jsdom nicht rechnet: das
// geladene Cover, die Lage der Teile schmal und breit und ob eine lange Meldung ganz dasteht.
const s = uniqueSuffix().slice(0, 6);
const TITEL = `Buchzeile ${s}`;
const LEHRER = `e2e-buchzeile-${s}@test.local`;
const LANG = `Anfang ${s} ${'und noch ein Satz, der in der Zeile keinen Platz mehr hat, '.repeat(7)} Ende ${s}`;

test.describe.serial('Listenzeile mit Buch', () => {
	test.beforeAll(() => {
		const cover = seedCoverDatei(`buchzeile-${s}`);
		seedBenutzer(LEHRER, 'kollegium');
		seedSQL(`
			INSERT INTO buecher_titel (isbn, titel, cover_url, ist_lernmittel) VALUES ('978bz${s}', '${TITEL}', '${cover}', true);
			INSERT INTO klassensatz_reservierungen (titel_id, klasse, anzahl, notiz, angefordert_von, erstellt_am)
			SELECT id, 'k8b${s}', 25, 'bitte bald', (SELECT id FROM benutzer WHERE email = '${LEHRER}'), now() - interval '20 years' FROM buecher_titel WHERE isbn = '978bz${s}';
			INSERT INTO lehrer_anliegen (art, titel_text, titel_id, klasse, kommentar, angefordert_von, erstellt_am)
			SELECT 'meldung', titel, id, 'k8b${s}', '${LANG}', (SELECT id FROM benutzer WHERE email = '${LEHRER}'), now() - interval '20 years' FROM buecher_titel WHERE isbn = '978bz${s}';
			INSERT INTO lehrer_anliegen (art, titel_text, klasse, kommentar, angefordert_von, erstellt_am)
			SELECT 'meldung', 'Ohne Buch ${s}', '', 'geht nicht an', id, now() - interval '20 years' FROM benutzer WHERE email = '${LEHRER}';
		`);
	});
	test.afterAll(() => {
		seedSQL(`
			DELETE FROM lehrer_anliegen WHERE angefordert_von = (SELECT id FROM benutzer WHERE email = '${LEHRER}');
			DELETE FROM buecher_titel WHERE isbn = '978bz${s}';
		`);
	});

	/** @param {import('@playwright/test').Page} page @param {string} text */
	const zeile = (page, text) => page.locator('li').filter({ hasText: text }).first();

	/** Das Cover ist wirklich geladen; der Platzhalter ist kein <img>.
	 * @param {import('@playwright/test').Locator} li */
	async function coverSteht(li) {
		await expect(li.getByRole('button', { name: `Cover von ${TITEL} anzeigen` })).toBeVisible();
		await expect
			.poll(() => li.locator('img').evaluate((el) => /** @type {any} */ (el).naturalWidth))
			.toBeGreaterThan(9);
	}

	/** @param {import('@playwright/test').Locator} ort */
	async function lage(ort) {
		const box = await ort.boundingBox();
		if (!box) throw new Error('ohne Lage');
		return { ...box, unten: box.y + box.height, rechts: box.x + box.width };
	}

	/** Die Innenkante einer Zeile: Eine wählbare Zeile reicht mit `-mx-4 px-4` (ui/BuchZeile) bis an
	 * den Rand der Spalte, ihr Inhalt nicht. @param {import('@playwright/test').Locator} ort */
	async function innen(ort) {
		const z = await lage(ort);
		const rand = await ort.evaluate((el) => parseFloat(getComputedStyle(el).paddingRight));
		return { ...z, rechts: z.rechts - rand };
	}

	for (const { name, reiter, aktion, fenster } of [
		{
			name: 'Reservierung',
			reiter: /^Klassensätze/,
			aktion: 'Bereitstellen',
			fenster: 'Klassensatz bereitstellen'
		},
		{ name: 'Meldung', reiter: /^Meldungen/, aktion: 'Abhaken', fenster: 'Meldung abhaken' }
	]) {
		/** @param {import('@playwright/test').Page} page @param {number} width */
		async function liste(page, width) {
			await page.setViewportSize({ width, height: 900 });
			await uiLogin(page);
			await gehZu(page, '/anfragen');
			await page.getByRole('tab', { name: reiter }).click();
			const li = zeile(page, TITEL);
			await coverSteht(li);
			await expect(li.getByText(`Klasse k8b${s}`)).toBeVisible();
			return {
				li,
				titel: li.getByText(TITEL, { exact: true }),
				bild: li.getByRole('button', { name: /^Cover von/ }),
				knopf: li.getByRole('button', { name: aktion }),
				fenster: page.getByRole('dialog', { name: fenster })
			};
		}

		test(`${name}, breit: Cover, Text und Knopf in einer Zeile`, async ({ page }) => {
			const { li, titel, bild, knopf, fenster } = await liste(page, 1280);
			const [t, b, k] = [await lage(titel), await lage(bild), await lage(knopf)];
			expect(t.x, 'der Text steht rechts vom Cover').toBeGreaterThan(b.rechts);
			expect(k.x, 'der Knopf steht rechts vom Text').toBeGreaterThan(t.rechts);
			expect(
				Math.abs(k.y + k.height / 2 - (b.y + b.height / 2)),
				'der Knopf steht auf der Höhe des Covers, auch an einer hohen Zeile'
			).toBeLessThanOrEqual(1);

			// Das Fenster nennt die Zeile, die es verdeckt; die Liste dahinter rückt nicht.
			const davor = await lage(li);
			await knopf.click();
			await expect(fenster).toContainText(`${TITEL} · Klasse k8b${s} · `);
			expect(await lage(li), 'die Liste bleibt, wie sie war').toEqual(davor);
			// Strg+A kreuzt nicht die Zeilen dahinter an, auch wenn der Fokus auf einem Knopf steht.
			await fenster.getByRole('button', { name: 'Abbrechen' }).focus();
			await page.keyboard.press('ControlOrMeta+a');
			await expect(page.getByRole('checkbox', { checked: true })).toHaveCount(0);
		});

		test(`${name}, schmal: Der Knopf steht unter dem Text, nichts ragt hinaus`, async ({
			page
		}) => {
			const { li, titel, bild, knopf, fenster } = await liste(page, 390);
			const [z, t, b, k] = [
				await innen(li),
				await lage(titel),
				await lage(bild),
				await lage(knopf)
			];
			expect(t.x, 'der Titel beginnt neben dem Cover').toBeGreaterThan(b.rechts);
			expect(t.width, 'der Titel hat Platz').toBeGreaterThan(80);
			expect(k.y, 'der Knopf steht unter dem Cover').toBeGreaterThanOrEqual(b.unten);
			expect(Math.abs(z.rechts - k.rechts), 'der Knopf steht am rechten Rand').toBeLessThanOrEqual(
				1
			);

			await knopf.click();
			const feld = fenster.getByRole('textbox', {
				name: /^Notiz für die .*Mail an die Lehrkraft$/
			});
			expect((await lage(feld)).width, 'das Notizfeld hat Platz').toBeGreaterThan(150);
			const knopfSenden = fenster.getByRole('button', { name: /Mail senden$/ });
			const senden = await lage(knopfSenden);
			expect(senden.rechts, 'das Senden ragt nicht hinaus').toBeLessThanOrEqual(
				(await innen(fenster.locator('form'))).rechts + 1
			);
			const abbrechen = fenster.getByRole('button', { name: 'Abbrechen' });
			expect(senden.y, 'zu breit für eine Zeile: das Senden steht oben').toBeLessThanOrEqual(
				(await lage(abbrechen)).y
			);
			for (const b of [abbrechen, knopfSenden])
				expect(
					await b.evaluate((el) => el.scrollHeight - el.clientHeight),
					'der Text des Knopfs steht in einer Zeile'
				).toBeLessThanOrEqual(0);
		});
	}

	test('Meldung: Der Text steht ganz da, ohne Buch steht ein Symbol', async ({ page }) => {
		await page.setViewportSize({ width: 1280, height: 900 });
		await uiLogin(page);
		await gehZu(page, '/anfragen');
		await page.getByRole('tab', { name: /^Meldungen/ }).click();
		const text = zeile(page, TITEL).getByText(`Anfang ${s}`);
		await expect(text).toContainText(`Ende ${s}`);
		expect(
			await text.evaluate((el) => {
				for (let e = el; e && e.tagName !== 'LI'; e = /** @type {any} */ (e.parentElement))
					if (e.scrollWidth > e.clientWidth + 1 && getComputedStyle(e).overflowX !== 'visible')
						return e.className;
				return '';
			}),
			'kein Element schneidet die Meldung ab'
		).toBe('');

		const ohne = zeile(page, `Ohne Buch ${s}`);
		await expect(ohne.locator('[data-icon="menu_book"]')).toBeVisible();
		await expect(ohne.getByRole('button', { name: /^Cover von/ })).toHaveCount(0);
		const [mit, leer] = [
			await lage(zeile(page, TITEL).getByText(TITEL, { exact: true })),
			await lage(ohne.getByText(`Ohne Buch ${s}`, { exact: true }))
		];
		expect(leer.x, 'die Texte stehen bündig').toBe(mit.x);
	});

	// Enter öffnet, Escape schließt nur das Bild. Der Router hört als Erster auf das Fenster und
	// spränge sonst mit demselben Tastendruck an die Theke.
	test('Nur mit der Tastatur: Enter zeigt das Cover groß, Escape schließt es, die Liste bleibt', async ({
		page
	}) => {
		await page.setViewportSize({ width: 1280, height: 900 });
		await uiLogin(page);
		await gehZu(page, '/anfragen');
		await page.getByRole('tab', { name: /^Meldungen/ }).click();
		const cover = zeile(page, TITEL).getByRole('button', { name: /^Cover von/ });
		await cover.focus();
		await page.keyboard.press('Enter');
		const gross = page.getByRole('img', { name: `Cover von ${TITEL}` });
		await expect(gross).toBeVisible();

		await page.keyboard.press('Escape');

		await expect(gross).toHaveCount(0);
		await page.evaluate(
			() => new Promise((fertig) => requestAnimationFrame(() => requestAnimationFrame(fertig)))
		);
		await expect(cover).toBeFocused();
		await expect(page).toHaveURL(/\/anfragen$/);
	});

	test('Portal: die eigenen Listen zeigen das Cover, auch am Telefon', async ({ page }) => {
		await page.setViewportSize({ width: 390, height: 900 });
		await uiLogin(page, LEHRER);
		for (const ueberschrift of ['Deine Reservierungen', 'Deine Meldungen']) {
			const liste = page
				.getByRole('heading', { name: ueberschrift })
				.locator('xpath=following-sibling::ul[1]');
			const li = liste.locator('li').filter({ hasText: TITEL }).first();
			await coverSteht(li);
			await expect(li.getByText(`Klasse k8b${s}`)).toBeVisible();
		}
		expect(
			await page.evaluate(
				() => document.documentElement.scrollWidth - document.documentElement.clientWidth
			),
			'nichts ragt über den Rand'
		).toBe(0);
	});
});
