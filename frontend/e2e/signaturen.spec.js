import { test, expect } from '@playwright/test';
import {
	uiLogin,
	seedSQL,
	querySQL,
	uniqueSuffix,
	gehZu,
	menuepunkt,
	oeffneSystematik
} from './helpers.js';

// Signaturen und Fächer sind Reiter von „Systematik & Schlagworte“. Eine Signatur zeigt genau ihre
// Bücher: „Eng“ und „Eng 3“ sind zwei, die nur gleich anfangen.

/** Der Bereich rechts. @param {import('@playwright/test').Page} page */
const rechts = (page) => page.getByRole('region', { name: 'Bücher der Signatur' });

/** Öffnet die Titel-Verwaltung über das Menü. @param {import('@playwright/test').Page} page */
async function oeffneTitelVerwaltung(page) {
	await menuepunkt(page, 'Medienkatalog').click();
	await page.getByRole('tab', { name: 'Titel-Verwaltung' }).click();
}

test('Signaturen: genau die Bücher der Signatur; aus der Akte zurück in den Reiter', async ({
	page
}) => {
	const s = uniqueSuffix();
	const basis = `E2E BIB ${s}`;
	try {
		seedSQL(`
            INSERT INTO buecher_titel (titel, autor, signatur) VALUES
                ('E2E-Sig-Basis-${s}',   'Autor A', '${basis} / Aut'),
                ('E2E-Sig-Unter-${s}',   'Autor B', '${basis} 5 / Aut'),
                ('E2E-Sig-Nachbar-${s}', 'Autor C', '${basis}X');
            INSERT INTO signatur_namen (signatur, name) VALUES ('${basis}', 'Beispielregal ${s}');
            INSERT INTO buecher_exemplare (titel_id, barcode_id)
                SELECT id, 'E2E-SIG-${s}' FROM buecher_titel WHERE titel = 'E2E-Sig-Basis-${s}';
        `);
		await uiLogin(page);
		// Über das Menü: „System“ aufklappen, dann der Punkt. Er beginnt mit den Signaturen.
		await page.getByRole('button', { name: 'System', exact: true }).click();
		await menuepunkt(page, 'Systematik & Schlagworte').click();
		await expect(page).toHaveURL(/\/systematik$/);

		// Gesucht wird auch im Namen.
		await page.getByLabel('Signatur suchen').fill(`beispielregal ${s}`);
		const zeile = page.getByRole('button', { name: new RegExp(`^${basis} Beispielregal`) });
		await zeile.click();
		await expect(rechts(page).getByRole('heading')).toContainText(
			`${basis} · Beispielregal ${s} · 1 Titel`
		);
		await expect(rechts(page).getByText(`E2E-Sig-Basis-${s}`)).toBeVisible();
		await expect(rechts(page).getByText(`E2E-Sig-Unter-${s}`)).toHaveCount(0);
		await expect(rechts(page).getByText(`E2E-Sig-Nachbar-${s}`)).toHaveCount(0);

		// Der Weg zurück aus der Akte führt wieder zur gewählten Signatur, ihre Zeile steht im Bild.
		await rechts(page)
			.getByRole('button', { name: `E2E-Sig-Basis-${s}` })
			.click();
		await page.getByRole('button', { name: 'Zurück zu den Signaturen' }).click();
		await expect(page.getByRole('tab', { name: 'Signaturen' })).toHaveAttribute(
			'aria-selected',
			'true'
		);
		await expect(rechts(page).getByText(`E2E-Sig-Basis-${s}`)).toBeVisible();
		await expect(zeile).toHaveAttribute('aria-current', 'true');
		await expect(zeile).toBeInViewport();

		// Mit der Zurück-Taste des Browsers genauso.
		await rechts(page)
			.getByRole('button', { name: `E2E-Sig-Basis-${s}` })
			.click();
		await expect(page).toHaveURL(/\/medienkatalog\/buch\//);
		await page.goBack();
		await expect(rechts(page).getByText(`E2E-Sig-Basis-${s}`)).toBeVisible();

		// Über einen anderen Reiter und zurück bleibt die Wahl; wer die Seite verlässt, beginnt vorn.
		await page.getByRole('tab', { name: 'Schlagworte' }).click();
		await page.getByRole('tab', { name: 'Signaturen' }).click();
		await expect(zeile).toHaveAttribute('aria-current', 'true');
		await page.getByRole('tab', { name: 'Schlagworte' }).click();
		await menuepunkt(page, 'Klassensätze').click();
		await menuepunkt(page, 'Systematik & Schlagworte').click();
		await expect(page.getByRole('tab', { name: 'Signaturen' })).toHaveAttribute(
			'aria-selected',
			'true'
		);
		await expect(rechts(page).getByText('Wähle links eine Signatur')).toBeVisible();

		// Aus dem Katalog geöffnet, führt der Pfeil der Akte in den Katalog.
		await menuepunkt(page, 'Medienkatalog').click();
		await page.locator('#katalog-suchfeld').fill(`E2E-Sig-Basis-${s}`);
		await page.getByRole('button', { name: `E2E-Sig-Basis-${s}`, exact: true }).click();
		await expect(page).toHaveURL(/\/medienkatalog\/buch\//);
		await page.getByRole('button', { name: 'Zurück zum Katalog' }).click();
		await expect(page).toHaveURL(/\/medienkatalog$/);
	} finally {
		seedSQL(`
            DELETE FROM buecher_exemplare WHERE barcode_id = 'E2E-SIG-${s}';
            DELETE FROM buecher_titel WHERE titel LIKE 'E2E-Sig-%-${s}';
            DELETE FROM signatur_namen WHERE signatur LIKE '${basis}%';
        `);
	}
});

test('Signaturen: anlegen, umbenennen, löschen', async ({ page }) => {
	const s = uniqueSuffix().slice(0, 8);
	const kuerzel = `E2EN${s}`;
	const name = () => querySQL(`SELECT name FROM signatur_namen WHERE signatur = '${kuerzel}'`);
	try {
		await uiLogin(page);
		await oeffneSystematik(page, 'Signaturen');
		await page.getByRole('button', { name: 'Signatur anlegen' }).click();
		await page.locator('#signatur-kuerzel').fill(kuerzel);
		await expect(
			page.getByText(`Auf dem Buchrücken steht dann zum Beispiel „${kuerzel} / Mül“`)
		).toBeVisible();
		await page.locator('#signatur-name').fill(`Neu ${s}`);
		await page.getByRole('button', { name: 'Anlegen', exact: true }).click();

		// Sie steht gewählt in der Liste, auch ohne Buch.
		await expect(rechts(page).getByRole('heading')).toContainText(
			`${kuerzel} · Neu ${s} · 0 Titel`
		);
		await expect(rechts(page).getByText('Noch kein Buch trägt diese Signatur')).toBeVisible();
		expect(name()).toBe(`Neu ${s}`);

		// Dasselbe Kürzel noch einmal, klein geschrieben: abgelehnt im Dialog „Nicht angelegt“, der
		// Dialog mit den Eingaben bleibt offen.
		await page.getByRole('button', { name: 'Signatur anlegen' }).click();
		await page.locator('#signatur-kuerzel').fill(kuerzel.toLowerCase());
		await page.locator('#signatur-name').fill('Noch einmal');
		await page.getByRole('button', { name: 'Anlegen', exact: true }).click();
		const meldung = page.getByRole('dialog', { name: 'Nicht angelegt' });
		await expect(meldung).toContainText('Diese Signatur gibt es schon');
		await meldung.getByRole('button', { name: 'Abbrechen' }).click();
		await expect(meldung).toBeHidden();
		await expect(page.locator('#signatur-name')).toHaveValue('Noch einmal');
		await page.getByRole('button', { name: 'Abbrechen' }).click();

		await page.getByRole('button', { name: `„${kuerzel}“ umbenennen` }).click();
		await page.locator('#signatur-name').fill(`Anders ${s}`);
		await page.getByRole('button', { name: 'Umbenennen', exact: true }).click();
		await expect(rechts(page).getByRole('heading')).toContainText(`${kuerzel} · Anders ${s}`);
		expect(name()).toBe(`Anders ${s}`);

		await page.getByRole('button', { name: `„${kuerzel}“ löschen` }).click();
		await page.getByRole('dialog').getByRole('button', { name: 'Löschen' }).click();
		await expect(rechts(page).getByText('Wähle links eine Signatur')).toBeVisible();
		expect(name()).toBe('');
	} finally {
		seedSQL(`DELETE FROM signatur_namen WHERE signatur ILIKE '${kuerzel}';`);
	}
});

// Wer am Buch ein Wort tippt, das es als Signatur nicht gibt, legt sie dort an.
test('Buchmaske: eine neue Signatur im Feld anlegen', async ({ page }) => {
	const s = uniqueSuffix().slice(0, 8);
	const kuerzel = `E2EF${s}`;
	try {
		// Ohne eine vorhandene gilt keine als neu: Die Liste könnte auch nicht geladen sein.
		seedSQL(`INSERT INTO signatur_namen (signatur, name) VALUES ('${kuerzel}X', 'Vorhanden');`);
		await uiLogin(page);
		await oeffneTitelVerwaltung(page);
		await page.getByRole('button', { name: 'Titel anlegen' }).first().click();
		await page.getByRole('textbox', { name: /^Titel/ }).fill('Der kleine Garten');
		const feld = page.locator('#buch-signatur');
		await feld.fill(kuerzel);
		const anlegen = page.getByRole('option', { name: `„${kuerzel}“ als neue Signatur anlegen` });
		await expect(anlegen).toBeVisible();

		// Mit der Tastatur: aufwärts kommt als Erstes die letzte Zeile.
		await feld.press('ArrowUp');
		await feld.press('Enter');
		await expect(page.locator('#signatur-kuerzel')).toHaveValue(kuerzel);
		await expect(page.getByText(`Auf dem Buchrücken steht dann „${kuerzel} / Kle“`)).toBeVisible();
		await page.locator('#signatur-name').fill(`Feld ${s}`);
		// Enter im Dialog legt an und speichert nicht die Maske dahinter.
		await page.locator('#signatur-name').press('Enter');
		await expect(page.getByRole('dialog')).toHaveCount(0);
		await expect(feld).toHaveValue(`${kuerzel} / Kle`);
		await expect(page.getByRole('heading', { name: 'Titel anlegen' })).toBeVisible();
		expect(querySQL(`SELECT name FROM signatur_namen WHERE signatur = '${kuerzel}'`)).toBe(
			`Feld ${s}`
		);
		expect(querySQL(`SELECT count(*) FROM buecher_titel WHERE signatur LIKE '${kuerzel}%'`)).toBe(
			'0'
		);
	} finally {
		seedSQL(`DELETE FROM signatur_namen WHERE signatur LIKE '${kuerzel}%';`);
	}
});

test('Fächer: anlegen, umbenennen, löschen; am Buch steht nur der Name', async ({ page }) => {
	const s = uniqueSuffix().slice(0, 8);
	const fach = `E2E-Fach-${s}`;
	const kennung = () =>
		querySQL(`SELECT id FROM systematik_kategorien WHERE bezeichnung = '${fach}'`);
	try {
		await uiLogin(page);
		await oeffneSystematik(page, 'Fächer');
		await page.getByRole('button', { name: 'Fach anlegen' }).click();
		await page.locator('#fach-name').fill(fach);
		await page.getByRole('button', { name: 'Anlegen', exact: true }).click();
		await expect(page.getByRole('cell', { name: fach, exact: true })).toBeVisible();
		expect(kennung()).not.toBe('');

		// Die Etikettfarbe wählt man über die Palette in der Zeile; das Umbenennen lässt sie stehen.
		const farbe = (/** @type {string} */ name) =>
			querySQL(`SELECT etikett_farbe FROM systematik_kategorien WHERE bezeichnung = '${name}'`);
		await page.getByRole('button', { name: `Etikettfarbe von „${fach}“` }).click();
		await page.getByRole('menuitemradio', { name: 'Blau' }).click();
		await expect(page.getByRole('row').filter({ hasText: fach }).getByText('Blau')).toBeVisible();
		expect(farbe(fach)).toBe('#4a86e8');

		seedSQL(`INSERT INTO buecher_titel (titel, subject) VALUES ('E2E-Fachbuch-${s}', '${fach}');`);
		await page.getByRole('button', { name: `„${fach}“ umbenennen` }).click();
		await page.locator('#fach-name').fill(`${fach} neu`);
		await page.getByRole('button', { name: 'Umbenennen', exact: true }).click();
		await expect(page.getByText('Fach umbenannt, auch an 1 Buch')).toBeVisible();
		expect(querySQL(`SELECT subject FROM buecher_titel WHERE titel = 'E2E-Fachbuch-${s}'`)).toBe(
			`${fach} neu`
		);
		expect(farbe(`${fach} neu`)).toBe('#4a86e8');

		// Am Buch steht in der Auswahl nur der Name.
		await oeffneTitelVerwaltung(page);
		await page.getByRole('button', { name: 'Titel anlegen' }).first().click();
		await page.getByRole('combobox', { name: 'Fach' }).click();
		await expect(page.getByRole('option', { name: `${fach} neu`, exact: true })).toBeVisible();
		await page.keyboard.press('Escape');
		await page.locator('main').getByRole('button', { name: 'Schließen', exact: true }).click();

		// Solange ein Buch es trägt, bleibt es.
		await oeffneSystematik(page, 'Fächer');
		const loeschen = page.getByRole('button', { name: `„${fach} neu“ löschen` });
		const bestaetigen = page.getByRole('dialog').getByRole('button', { name: 'Löschen' });
		await loeschen.click();
		await bestaetigen.click();
		await expect(page.getByText('Dieses Fach hängt noch an Büchern')).toBeVisible();
		seedSQL(`DELETE FROM buecher_titel WHERE titel = 'E2E-Fachbuch-${s}';`);
		await loeschen.click();
		await bestaetigen.click();
		await expect(page.getByRole('cell', { name: `${fach} neu`, exact: true })).toHaveCount(0);
	} finally {
		seedSQL(`
            DELETE FROM buecher_titel WHERE titel = 'E2E-Fachbuch-${s}';
            DELETE FROM systematik_kategorien WHERE bezeichnung LIKE '${fach}%';
        `);
	}
});

// Bei 1280 px Fensterbreite stehen Liste und Bücher nebeneinander, und alle Spalten bleiben im Bild.
// Die rechte Spalte des Rasters hatte keine untere Grenze: Lange Titel machten die Tabelle breiter
// als ihren Platz, „verliehen" rutschte hinter den Fensterrand. Links passen mehr als zwölf
// Signaturen ins Bild, ohne dass die Seite selbst rollt.
test('Signaturen bei 1280 px: die Bücher passen neben die Liste', async ({ page }) => {
	const s = uniqueSuffix();
	const basis = `E2E REG ${s}`;
	try {
		seedSQL(`
            INSERT INTO buecher_titel (titel, autor, signatur) VALUES
                ('E2E-Regal-${s} Wirtschaftsgeographie und Sozialwissenschaften für die gymnasiale Oberstufe, Einführungsphase',
                 'Schmidt-Rottluff, Karl-Heinz; Müller-Lüdenscheidt, Annegret', '${basis}'),
                ('E2E-Regal-${s} Naturwissenschaften im Zusammenhang: Arbeitsbuch mit Lösungen',
                 'Herausgebergemeinschaft der Fachkonferenz', '${basis}');
            INSERT INTO signatur_namen (signatur, name)
                SELECT 'E2E Z ${s} ' || n, 'Zeile ' || n FROM generate_series(1, 40) n;
        `);
		await page.setViewportSize({ width: 1280, height: 900 });
		await uiLogin(page);
		// Der alte Link der Signaturen führt in ihren Reiter.
		await gehZu(page, '/signaturen');
		await page.getByLabel('Signatur suchen').fill(basis);
		await page.getByRole('button', { name: new RegExp(`^${basis}`) }).click();
		await expect(
			page.getByText(`E2E-Regal-${s} Naturwissenschaften`, { exact: false })
		).toBeVisible();
		// Nach dem Namen, nicht nach „Z“: Jedes Wort zählt für sich, und die Kennung kann ein z tragen.
		await page.getByLabel('Signatur suchen').fill(`Zeile ${s}`);
		await expect(page.locator('main li button')).toHaveCount(40);

		const mass = await page.evaluate(() => {
			const tabelle = [...document.querySelectorAll('table')].find((t) =>
				t.querySelector('caption')?.textContent?.includes('Bücher der Signatur')
			);
			const letzte = tabelle?.querySelector('thead th:last-child');
			const liste = document.querySelector('main ul')?.getBoundingClientRect();
			const zeilen = [...document.querySelectorAll('main li button')].map((z) =>
				z.getBoundingClientRect()
			);
			return {
				fenster: window.innerWidth,
				seite: [document.documentElement.scrollWidth, document.documentElement.scrollHeight],
				verliehenEndet: letzte ? Math.round(letzte.getBoundingClientRect().right) : null,
				zeile: zeilen[0]?.height,
				sichtbar: zeilen.filter((z) => liste && z.bottom <= liste.bottom + 1).length
			};
		});
		expect(
			mass.verliehenEndet,
			'Die Tabelle „Bücher der Signatur" wurde nicht gefunden'
		).not.toBeNull();
		expect(
			mass.verliehenEndet,
			`Die Spalte „verliehen" endet bei ${mass.verliehenEndet} px, das Fenster bei ${mass.fenster} px.`
		).toBeLessThanOrEqual(mass.fenster);
		expect(mass.seite, 'Die Seite rollt.').toEqual([1280, 900]);
		expect(mass.zeile, 'Höhe einer Zeile').toBe(48);
		expect(mass.sichtbar, 'Signaturen ohne Rollen im Bild').toBeGreaterThan(12);
	} finally {
		seedSQL(`
            DELETE FROM buecher_titel WHERE titel LIKE 'E2E-Regal-${s} %';
            DELETE FROM signatur_namen WHERE signatur LIKE 'E2E Z ${s}%';
        `);
	}
});
