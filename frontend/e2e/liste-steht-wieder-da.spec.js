import { test, expect } from '@playwright/test';
import {
	bewegungVorbei,
	gehZu,
	menuepunkt,
	oeffneSystematik,
	querySQL,
	seedSQL,
	uiLogin,
	uniqueSuffix
} from './helpers.js';

// Wer unten in einer Liste eine Zeile öffnet und wieder schließt, steht danach an derselben Stelle,
// mit demselben Suchwort. Das sieht nur der Browser: jsdom rollt nicht. Die Hilfe prüft hilfe.spec.js,
// den Anfang der Einzelansicht ansicht-beginnt-oben.spec.js.
const s = uniqueSuffix().slice(-6).toUpperCase();
// Mehr als die fünfzig, die Katalog und Titel-Verwaltung auf einmal zeigen.
const ANZAHL = 60;
const NAME = `Zz${s} 55`;

// Ohne Service Worker: In WebKit ginge die gestellte Antwort der Abgänger sonst an page.route vorbei.
test.use({ viewport: { width: 1280, height: 600 }, serviceWorkers: 'block' });

/** Leser „Probe Zz… 01“ bis „… 60“. @param {string} felder @param {string} werte */
const leser = (felder = '', werte = '') => `
	INSERT INTO leser (barcode_id, vorname, nachname, klasse, abgaenger_jahr${felder})
	SELECT 'S-${s}-' || n, 'Probe', 'Zz${s} ' || to_char(n, 'FM00'), '07A', 2031${werte}
	FROM generate_series(1, ${ANZAHL}) n;`;
/** Titel „Zz… 01“ bis „… 60“ mit je einem Exemplar. */
const titel = `
	WITH t AS (
		INSERT INTO buecher_titel (titel, autor, signatur)
		SELECT 'Zz${s} ' || to_char(n, 'FM00'), 'Beyer', 'Zz${s}' FROM generate_series(1, ${ANZAHL}) n
		RETURNING id, titel
	)
	INSERT INTO buecher_exemplare (titel_id, barcode_id) SELECT id, 'B-${s}-' || right(titel, 2) FROM t;`;
/** Zu jedem Leser das Exemplar mit derselben Nummer. */
const jeLeser = `FROM buecher_exemplare e JOIN leser l ON right(l.nachname, 2) = right(e.barcode_id, 2)
	WHERE e.barcode_id LIKE 'B-${s}-%' AND l.nachname LIKE 'Zz${s} %'`;

test.afterEach(() => {
	seedSQL(`
		DELETE FROM schadensfaelle WHERE schueler_id IN (SELECT id FROM leser WHERE nachname LIKE 'Zz${s} %');
		DELETE FROM ausleihen WHERE exemplar_id IN (SELECT id FROM buecher_exemplare WHERE barcode_id LIKE 'B-${s}-%');
		DELETE FROM bestellungen_verlauf WHERE lieferant_name LIKE 'Zz${s} %';
		DELETE FROM buecher_titel WHERE titel LIKE 'Zz${s} %';
		DELETE FROM leser WHERE nachname LIKE 'Zz${s} %';
		DELETE FROM geraete WHERE modellname LIKE 'Zz${s} %';
		DELETE FROM inventur_sessions WHERE scope_signatur = 'Zz${s}';
	`);
});

/**
 * Öffnet die Zeile, schließt die Einzelansicht wieder und vergleicht, wie weit gerollt ist.
 * @param {import('@playwright/test').Page} page
 * @param {import('@playwright/test').Locator} zeile
 * @param {() => Promise<unknown>} schliesse
 * @param {() => Promise<unknown>} [oeffne] wenn nicht ein Klick auf die Zeile die Einzelansicht öffnet
 */
async function stehtWiederDa(page, zeile, schliesse, oeffne = () => zeile.click()) {
	// Alle Bereiche um die Zeile: Die Bücher einer Signatur rollen in einem eigenen.
	const gerollt = () =>
		zeile.evaluate((el) => {
			let summe = 0;
			for (let e = el.parentElement; e; e = e.parentElement) summe += e.scrollTop;
			return Math.round(summe);
		});
	await zeile.scrollIntoViewIfNeeded();
	const vorher = await gerollt();
	expect(vorher, 'die Liste ist zu kurz, es wurde nichts gemessen').toBeGreaterThan(300);
	await oeffne();
	await schliesse();
	await expect(zeile, 'die Zeile ist nicht mehr im Bild').toBeInViewport();
	await bewegungVorbei(page.locator('#hauptinhalt'));
	expect(Math.abs((await gerollt()) - vorher), 'die Liste steht woanders').toBeLessThan(5);
}

/**
 * Die Leserdatei sucht auf dem Server: Erst mit seiner Antwort steht die Liste, an der gemessen wird.
 * @param {import('@playwright/test').Page} page
 * @param {import('@playwright/test').Locator} feld
 */
async function sucheLeser(page, feld) {
	const antwort = page.waitForResponse((a) => a.url().includes(`q=Zz${s}`));
	await feld.fill(`Zz${s}`);
	await (await antwort).finished();
	await bewegungVorbei(page.locator('#hauptinhalt'));
}

/** @param {import('@playwright/test').Page} page @param {string} name */
const knopf = (page, name) => page.getByRole('main').getByRole('button', { name, exact: true });

test('Leserdatei: aktive Leser', async ({ page }) => {
	seedSQL(leser());
	await uiLogin(page);
	await gehZu(page, '/schuelerdatei');
	const feld = page.getByRole('searchbox', { name: 'Leser suchen' });
	await sucheLeser(page, feld);
	const zeile = page.getByRole('row').filter({ hasText: NAME });
	await stehtWiederDa(page, zeile, () => knopf(page, 'Akte schließen').click());
	await expect(feld).toHaveValue(`Zz${s}`);

	// Das Suchwort ist markiert: Der nächste Scan ersetzt es, und die Seite holt das Feld ins Bild.
	await page.keyboard.type(`Zz${s} 07`);
	await expect(feld).toHaveValue(`Zz${s} 07`);
	await expect(feld).toBeInViewport();
});

test('Leserdatei: Ehemalige', async ({ page }) => {
	seedSQL(leser(', ist_abgaenger, abgaenger_seit', ', true, now()'));
	await uiLogin(page);
	await gehZu(page, '/schuelerdatei');
	await page.getByRole('tab', { name: 'Ehemalige' }).click();
	const feld = page.getByRole('main').getByRole('searchbox');
	await sucheLeser(page, feld);
	const zeile = page.getByRole('row').filter({ hasText: NAME });
	await stehtWiederDa(page, zeile, () => knopf(page, 'Akte schließen').click());
	await expect(feld).toHaveValue(`Zz${s}`);
});

// Aus Mahnwesen und Abgängern geht die Akte in der Leserdatei auf. Zurück führt sie in die Liste, aus der
// sie kam, nicht an den Anfang der Leserdatei.
test('Mahnwesen: Mahnliste, über das Kreuz und über „Zurück“ des Browsers', async ({ page }) => {
	seedSQL(`${leser()} ${titel}
		INSERT INTO ausleihen (exemplar_id, schueler_id, ausgeliehen_am, rueckgabe_frist)
		SELECT e.id, l.id, now() - interval '60 days', now() - interval '30 days' ${jeLeser};`);
	await uiLogin(page);
	await gehZu(page, '/mahnwesen');
	const feld = page.getByRole('main').getByRole('searchbox');
	await feld.fill(`Zz${s}`);
	await page.getByRole('button', { name: /^Mehr laden/ }).click();
	// Wer vor dem Nachsehen schon jemanden angekreuzt hat, findet auch das Kreuz wieder.
	const kreuz = page.getByRole('checkbox', { name: `Probe Zz${s} 54 auswählen` });
	await kreuz.check();
	const name = knopf(page, `Profil von Probe ${NAME} anzeigen`);
	await stehtWiederDa(page, name, () => knopf(page, 'Akte schließen').click());
	await expect(page).toHaveURL(/\/mahnwesen$/);
	await stehtWiederDa(page, name, async () => {
		await expect(knopf(page, 'Akte schließen')).toBeVisible();
		await page.goBack();
	});
	await expect(feld).toHaveValue(`Zz${s}`);
	await expect(kreuz).toBeChecked();

	// Über das Menü beginnt die Liste vorn.
	await menuepunkt(page, 'Leserdatei').click();
	await menuepunkt(page, 'Mahnwesen').click();
	await expect(page.getByRole('button', { name: /^Mehr laden/ })).toBeVisible();
});

test('Mahnwesen: Schadensersatz', async ({ page }) => {
	seedSQL(`${leser()} ${titel}
		INSERT INTO schadensfaelle (exemplar_id, schueler_id, beschreibung, betrag, art)
		SELECT e.id, l.id, 'Zz${s}', 12.50, 'beschaedigt' ${jeLeser};`);
	await uiLogin(page);
	await gehZu(page, '/mahnwesen');
	await page.getByRole('tab', { name: /^Schadensersatz/ }).click();
	const feld = page.getByRole('main').getByRole('searchbox');
	await feld.fill(`Zz${s}`);
	await stehtWiederDa(page, knopf(page, `Akte von Probe ${NAME} öffnen`), () =>
		knopf(page, 'Akte schließen').click()
	);
	await expect(page.getByRole('tab', { name: /^Schadensersatz/ })).toHaveAttribute(
		'aria-selected',
		'true'
	);
	await expect(feld).toHaveValue(`Zz${s}`);
});

test('Abgänger', async ({ page }) => {
	seedSQL(leser());
	const abgaenger = querySQL(`
		SELECT json_agg(json_build_object('id', id, 'vorname', vorname, 'nachname', nachname,
			'klasse', klasse, 'barcode_id', barcode_id, 'offene_buecher', 1, 'ueberfaellig', 0))
		FROM leser WHERE nachname LIKE 'Zz${s} %'`);
	// Der Server zeigt die Abschlussklassen nur von Mai bis Juli; der Weg zurück gilt immer.
	const fenster = { offen: true, von: '01.05.', bis: '31.07.' };
	await page.route('**/api/abgaenger', (route) =>
		route.fulfill({ json: { fenster, abgaenger: JSON.parse(abgaenger) } })
	);
	await uiLogin(page);
	await gehZu(page, '/abgaenger');
	const feld = page.getByRole('searchbox', { name: 'Abgänger suchen' });
	await feld.fill(`Zz${s}`);
	await page.getByRole('combobox', { name: 'Klasse' }).click();
	await page.getByRole('option', { name: '07A' }).click();
	const zeile = knopf(page, `07A Probe ${NAME} 1 Ausleihe Profil anzeigen`);
	await stehtWiederDa(page, zeile, () => knopf(page, 'Akte schließen').click());
	await expect(page).toHaveURL(/\/abgaenger$/);
	await expect(feld).toHaveValue(`Zz${s}`);
	await expect(page.getByRole('combobox', { name: 'Klasse' })).toContainText('07A');

	// Über das Menü beginnt die Seite vorn.
	await menuepunkt(page, 'Leserdatei').click();
	await menuepunkt(page, 'Abgänger').click();
	await expect(feld).toHaveValue('');
	await expect(page.getByRole('combobox', { name: 'Klasse' })).toContainText('Alle Klassen');
});

test('Medienkatalog: „Suche & Filter“, über den Pfeil und über „Zurück“ des Browsers', async ({
	page
}) => {
	seedSQL(titel);
	await uiLogin(page);
	await gehZu(page, '/medienkatalog');
	const feld = page.locator('#katalog-suchfeld');
	await feld.fill(`Zz${s}`);
	await page.getByRole('button', { name: /^Mehr laden/ }).click();
	const kachel = knopf(page, NAME);
	await stehtWiederDa(page, kachel, () => knopf(page, 'Zurück zum Katalog').click());
	await stehtWiederDa(page, kachel, async () => {
		await expect(page.getByRole('heading', { name: NAME })).toBeVisible();
		await page.goBack();
	});
	await expect(feld).toHaveValue(`Zz${s}`);
});

// Der Stift öffnet die Maske der Titel-Verwaltung; zu steht wieder die Suche da, auch nach dem Speichern.
test('Medienkatalog: der Stift in „Suche & Filter“', async ({ page }) => {
	seedSQL(titel);
	await uiLogin(page);
	await gehZu(page, '/medienkatalog');
	const feld = page.locator('#katalog-suchfeld');
	await feld.fill(`Zz${s}`);
	await page.getByRole('button', { name: /^Mehr laden/ }).click();
	// Gemessen am Stift: Er steht unter dem Bild, und ein Klick holt ihn erst ins Bild.
	const stift = page
		.locator('[data-kachel]')
		.filter({ has: page.getByRole('button', { name: NAME, exact: true }) })
		.getByRole('button', { name: 'Buch schnell bearbeiten' });
	await stehtWiederDa(page, stift, () => knopf(page, 'Schließen').click());
	await stehtWiederDa(page, stift, () => knopf(page, 'Speichern').click());
	await expect(feld).toHaveValue(`Zz${s}`);
	await expect(page.getByRole('tab', { name: 'Suche & Filter' })).toHaveAttribute(
		'aria-selected',
		'true'
	);
});

test('Medienkatalog: Titel-Verwaltung', async ({ page }) => {
	seedSQL(titel);
	await uiLogin(page);
	await gehZu(page, '/medienkatalog');
	await page.getByRole('tab', { name: 'Titel-Verwaltung' }).click();
	const feld = page.getByRole('main').getByRole('searchbox');
	await feld.fill(`Zz${s}`);
	await page.getByRole('button', { name: /^Weitere Bücher laden/ }).click();
	await stehtWiederDa(page, knopf(page, NAME), () => knopf(page, 'Schließen').click());
	await expect(feld).toHaveValue(`Zz${s}`);
});

test('Bestellwesen: Bestellhistorie', async ({ page }) => {
	seedSQL(`
		INSERT INTO bestellungen_verlauf (lieferant_name, lieferant_email, bestelldatum)
		SELECT 'Zz${s} ' || to_char(n, 'FM00'), 'e2e@example.invalid', now() - n * interval '1 minute'
		FROM generate_series(1, ${ANZAHL}) n;`);
	await uiLogin(page);
	await gehZu(page, '/bestellungen');
	await page.getByRole('tab', { name: 'Bestellhistorie' }).click();
	const zeile = page.getByRole('button', { name: new RegExp(`${NAME}.*Bestellung öffnen`) });
	await stehtWiederDa(page, zeile, () => knopf(page, 'Zurück zur Bestellhistorie').click());
});

// Zwei Schritte zurück: Die Buchakte, die aus der Bestellung aufgeht, baut auch die Liste dahinter ab.
test('Bestellwesen: Bestellhistorie, Bestellung und Buchakte', async ({ page }) => {
	seedSQL(`${titel}
		INSERT INTO bestellungen_verlauf (lieferant_name, lieferant_email, bestelldatum, mittel)
		SELECT 'Zz${s} ' || to_char(n, 'FM00'), 'e2e@example.invalid', now() - n * interval '1 minute', 'land'
		FROM generate_series(1, ${ANZAHL}) n;
		INSERT INTO bestellungen_positionen (bestellung_id, titel_id, titel_name, menge)
		SELECT b.id, t.id, t.titel, 1 FROM bestellungen_verlauf b, buecher_titel t
		WHERE b.lieferant_name = '${NAME}' AND t.titel LIKE 'Zz${s} %';`);
	await uiLogin(page);
	await gehZu(page, '/bestellungen');
	await page.getByRole('tab', { name: 'Bestellhistorie' }).click();
	const topf = knopf(page, 'Lernmittelfreiheit · Land');
	await topf.click();
	await expect(topf).toHaveAttribute('aria-pressed', 'true');
	const zeile = page.getByRole('button', { name: new RegExp(`${NAME}.*Bestellung öffnen`) });
	const buch = knopf(page, `Buchakte von ${NAME} öffnen`);
	await stehtWiederDa(page, zeile, async () => {
		await stehtWiederDa(page, buch, () => knopf(page, 'Zurück zur Bestellung').click());
		await expect(page).toHaveURL(/\/bestellungen$/);
		await stehtWiederDa(page, buch, async () => {
			await expect(page.getByRole('heading', { name: NAME })).toBeVisible();
			await page.goBack();
		});
		await knopf(page, 'Zurück zur Bestellhistorie').click();
	});
	await expect(topf).toHaveAttribute('aria-pressed', 'true');

	// Über das Menü beginnt die Seite vorn.
	await menuepunkt(page, 'Leserdatei').click();
	await menuepunkt(page, 'Bestellungen').click();
	await expect(page.getByRole('tab', { name: /^Bestellungen/ })).toHaveAttribute(
		'aria-selected',
		'true'
	);
	await page.getByRole('tab', { name: 'Bestellhistorie' }).click();
	await expect(topf).toHaveAttribute('aria-pressed', 'false');
});

// Wer in einer langen Akte an der Theke ein Buch nachsieht, steht danach wieder dort, beim selben
// Leser, und der nächste Scan landet im Feld.
test('Ausleihe: ein Buch nachsehen, während ein Leser offen ist', async ({ page }) => {
	seedSQL(`${titel}
		WITH l AS (
			INSERT INTO leser (barcode_id, vorname, nachname, klasse, abgaenger_jahr)
			VALUES ('S-${s}', 'Probe', 'Zz${s} Leser', '07A', 2031) RETURNING id
		)
		INSERT INTO ausleihen (exemplar_id, schueler_id, rueckgabe_frist)
		SELECT e.id, l.id, CURRENT_DATE + 20 FROM buecher_exemplare e, l WHERE e.barcode_id LIKE 'B-${s}-%';`);
	await uiLogin(page);
	const feld = page.locator('#omnibox-input');
	await expect(feld).toBeFocused();
	await feld.fill(`S-${s}`);
	await feld.press('Enter');
	await expect(page.getByText(`${ANZAHL} Ausleihen`)).toBeVisible();
	const anderes = `Zz${s} 07`;
	await stehtWiederDa(
		page,
		page.getByRole('table').getByText(NAME, { exact: true }),
		() => knopf(page, 'Zurück zur Ausleihe').click(),
		async () => {
			await feld.fill(anderes);
			await page.locator('#omnibox-dropdown').getByText(anderes, { exact: true }).click();
			await expect(page.getByRole('heading', { name: anderes })).toBeVisible();
		}
	);
	await expect(page).toHaveURL(/\/kiosk$/);
	await expect(feld).toBeFocused();
	await expect(feld).toHaveValue('');
});

// Aus der Akte in die Maske und zurück: Danach führt der Pfeil der Akte weiter dorthin, woher sie kam,
// und dort steht alles, wie es war.
test('Ausleihe: ein Buch nachsehen und seinen Titel bearbeiten', async ({ page }) => {
	seedSQL(`${titel}
		WITH l AS (
			INSERT INTO leser (barcode_id, vorname, nachname, klasse, abgaenger_jahr)
			VALUES ('S-${s}', 'Probe', 'Zz${s} Leser', '07A', 2031) RETURNING id
		)
		INSERT INTO ausleihen (exemplar_id, schueler_id, rueckgabe_frist)
		SELECT e.id, l.id, CURRENT_DATE + 20 FROM buecher_exemplare e, l WHERE e.barcode_id LIKE 'B-${s}-%';`);
	await uiLogin(page);
	const feld = page.locator('#omnibox-input');
	await expect(feld).toBeFocused();
	await feld.fill(`S-${s}`);
	await feld.press('Enter');
	await expect(page.getByText(`${ANZAHL} Ausleihen`)).toBeVisible();
	const anderes = `Zz${s} 07`;
	const akte = page.getByRole('heading', { name: anderes });
	const zeile = page.getByRole('table').getByText(NAME, { exact: true });
	const oeffneAkte = async () => {
		await feld.fill(anderes);
		await page.locator('#omnibox-dropdown').getByText(anderes, { exact: true }).click();
		await expect(akte).toBeVisible();
	};
	for (const schliesse of ['Schließen', 'Speichern']) {
		await stehtWiederDa(
			page,
			zeile,
			async () => {
				await knopf(page, 'Titel bearbeiten').click();
				await knopf(page, schliesse).click();
				await expect(akte).toBeVisible();
				await expect(page).toHaveURL(/\/medienkatalog\/buch\//);
				await knopf(page, 'Zurück zur Ausleihe').click();
			},
			oeffneAkte
		);
		await expect(page).toHaveURL(/\/kiosk$/);
		await expect(feld).toBeFocused();
	}
});

// Ab 1024 px stehen Signaturen und Bücher nebeneinander und rollen jede für sich, darunter rollt die Seite.
for (const breite of [1280, 800]) {
	test(`Systematik: Bücher einer Signatur bei ${breite} px`, async ({ page }) => {
		seedSQL(titel);
		await page.setViewportSize({ width: breite, height: 600 });
		await uiLogin(page);
		await oeffneSystematik(page, 'Signaturen');
		const feld = page.getByLabel('Signatur suchen');
		await feld.fill(`Zz${s}`);
		await page.getByRole('button', { name: new RegExp(`^Zz${s}`) }).click();
		await stehtWiederDa(page, knopf(page, NAME), () =>
			knopf(page, 'Zurück zu den Signaturen').click()
		);
		await expect(feld).toHaveValue(`Zz${s}`);
	});
}

test('Statistik: beliebteste Titel', async ({ page }) => {
	seedSQL(`${titel}
		INSERT INTO ausleihen (exemplar_id, ausgeliehen_am, rueckgabe_frist, rueckgabe_am)
		SELECT e.id, now() - interval '2 days', now(), now() - interval '1 day'
		FROM buecher_exemplare e, generate_series(1, 5) WHERE e.barcode_id LIKE 'B-${s}-%';`);
	await uiLogin(page);
	await gehZu(page, '/statistiken/renner');
	const feld = page.getByPlaceholder('Titel oder Autor …');
	await feld.fill(`Zz${s}`);
	await stehtWiederDa(page, knopf(page, NAME), () =>
		knopf(page, 'Zurück zu den beliebtesten Titeln').click()
	);
	await expect(feld).toHaveValue(`Zz${s}`);
});

// Maske und Bericht stehen über der Liste, aus der sie aufgehen. Der Browser hält beim Einfügen fest,
// was gerade im Bild ist: Ohne den Sprung nach oben sähe der Klick aus, als täte er nichts.
test('Geräte: Maske eines Geräts', async ({ page }) => {
	seedSQL(`INSERT INTO geraete (modellname, barcode_id)
		SELECT 'Zz${s} ' || to_char(n, 'FM00'), 'G-${s}-' || n FROM generate_series(1, ${ANZAHL}) n;`);
	await uiLogin(page);
	await gehZu(page, '/medienkatalog');
	await page.getByRole('tab', { name: /^Geräte/ }).click();
	const modell = page.getByRole('textbox', { name: /^Modellname/ });
	await stehtWiederDa(page, knopf(page, `${NAME} bearbeiten`), async () => {
		await expect(modell).toHaveValue(NAME);
		await expect(modell).toBeInViewport();
		await knopf(page, `Zz${s} 54 bearbeiten`).click();
		await expect(modell).toHaveValue(`Zz${s} 54`);
		await expect(modell).toBeInViewport();
		await knopf(page, 'Abbrechen').click();
	});
});

test('Inventur: Fehlbestand einer früheren Inventur', async ({ page }) => {
	seedSQL(`WITH lauf AS (
			INSERT INTO inventur_sessions
				(scope_type, scope_signatur, scope_label, abgeschlossen_am, erfasst_gemeldet, verloren_gemeldet)
			SELECT 'signature', 'Zz${s}', 'Zz${s} ' || to_char(n, 'FM00'), now() - n * interval '1 second', 1, 1
			FROM generate_series(1, 20) n RETURNING id, scope_label
		)
		INSERT INTO inventur_verluste (session_id, barcode_id, titel)
		SELECT id, 'B-${s}', 'Fehlt in ' || scope_label FROM lauf;`);
	await uiLogin(page);
	await gehZu(page, '/inventur');
	await page.getByRole('button', { name: /^Mehr laden/ }).click();
	const zeigen = page.getByRole('button', { name: 'Fehlbestand', exact: true });
	await expect(zeigen).toHaveCount(20);
	const bericht = page.getByRole('heading', { name: /^Fehlbestand · / });
	await stehtWiederDa(page, zeigen.nth(17), async () => {
		await expect(bericht).toHaveText(`Fehlbestand · Zz${s} 18`);
		await expect(bericht).toBeInViewport();
		await zeigen.nth(16).click();
		await expect(bericht).toHaveText(`Fehlbestand · Zz${s} 17`);
		await expect(bericht).toBeInViewport();
		await knopf(page, 'Fehlbestandsbericht schließen').click();
	});
});
