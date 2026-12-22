import { test, expect } from '@playwright/test';
import {
	uiLogin,
	menuepunkt,
	seedSQL,
	seedTitelMitExemplar,
	uniqueSuffix,
	raeumtNachJedemFallAuf
} from './helpers.js';

const angelegt = raeumtNachJedemFallAuf(test);

// Die Detailseite der Renner: „Alle anzeigen“ öffnet sie, der Filter arbeitet rein clientseitig, der
// Pfeil führt zurück.
test('Statistik: beliebteste Titel öffnen, filtern, schließen', async ({ page }) => {
	await uiLogin(page);

	// Die Statistiken sind ein Reiter von „Berichte“; der Punkt steht unter „Verwaltung“ und ist
	// ohne Aufklappen sichtbar. Fiele er in die zugeklappte Gruppe „System“, fände dieser Klick den
	// Knopf nicht mehr.
	await page.getByRole('button', { name: 'Berichte', exact: true }).click();
	await page.getByRole('tab', { name: 'Statistiken' }).click();

	// Neue Kennzahl-Kacheln sind da
	await expect(page.getByText('Zirkulationsquote')).toBeVisible();
	await expect(page.getByText('Verluste & Schäden')).toBeVisible();
	await expect(page.getByText('Aktuell verliehen')).toBeVisible();

	// Bestandsfilter: Umschalten auf „Lernmittel“ lädt neu und rendert weiter sauber
	await page.getByRole('button', { name: 'Lernmittel', exact: true }).click();
	await expect(page.getByText('Gesamtbestand')).toBeVisible();
	await page.getByRole('button', { name: 'Gesamt', exact: true }).click();
	await expect(page.getByText('Zirkulationsquote')).toBeVisible();

	// „Bestands-Analysen“ beginnt mit den Rennern.
	await page.getByRole('button', { name: 'Alle anzeigen', exact: true }).click();

	const panel = page.getByRole('main');
	await expect(panel.getByRole('heading', { name: 'Beliebteste Titel' })).toBeVisible();
	await expect(panel.getByText(/von \d+ Eintr(ag|ägen)/)).toBeVisible();

	// Clientseitiger Filter: Nonsens-Suchbegriff leert die Liste ohne API-Call
	await panel.getByPlaceholder('Titel oder Autor …').fill('xx-niemals-treffer-xx');
	// Regex statt 'text=A|text=B': Letzteres ist KEINE gültige Playwright-Syntax
	// (wird als ein einziger Textstring gesucht) und matchte deshalb nie.
	await expect(
		page.getByText(/Keine Einträge für diese Filter|Noch keine Daten vorhanden/)
	).toBeVisible();
	await expect(page.getByText(/^0 von \d+ Eintr(ag|ägen)/)).toBeVisible();

	// Zurück zur Übersicht über den Pfeil der Leiste.
	await page.getByRole('button', { name: 'Zurück zur Statistik', exact: true }).click();

	// Das Suchfeld gibt es nur auf der Detailseite.
	await expect(page.getByPlaceholder('Titel oder Autor …')).toBeHidden();
	await expect(page.getByText('Zirkulationsquote')).toBeVisible();
	// Zurück heißt auf den Reiter der Statistiken, nicht auf das Zugangsbuch, mit dem „Berichte“
	// sonst beginnt.
	await expect(page.getByRole('tab', { name: 'Statistiken' })).toHaveAttribute(
		'aria-selected',
		'true'
	);
});

// Aus der Statistik geht es zum Buch und zur ganzen Liste: Der Titel öffnet seine Akte, „Alle
// anzeigen“ bei den Ladenhütern die Titel-Verwaltung. Aus der Akte zurück steht die Seite, wie sie
// war; wer sie verlässt, beginnt dort vorn.
test('Statistik: vom Titel in die Buchakte und zurück', async ({ page }) => {
	const s = uniqueSuffix();
	const [ladenhueter, renner] = [`E2E-Ladenhüter ${s}`, `E2E-Renner ${s}`];
	seedTitelMitExemplar(angelegt, ladenhueter, renner);
	// Nie ausgeliehen und am längsten im Haus: So steht er in beiden Listen vorn. Der andere ist im
	// letzten Monat oft genug ausgeliehen, um unter den ersten hundert zu stehen.
	seedSQL(`
		UPDATE buecher_exemplare SET zugang_am = '1900-01-01'
		WHERE titel_id = (SELECT id FROM buecher_titel WHERE titel = '${ladenhueter}');
		INSERT INTO ausleihen (exemplar_id, ausgeliehen_am, rueckgabe_frist, rueckgabe_am)
		SELECT e.id, tag, tag + interval '1 day', tag + interval '1 hour'
		FROM buecher_exemplare e JOIN buecher_titel t ON t.id = e.titel_id,
			generate_series(now() - interval '25 days', now() - interval '1 day', interval '10 hours') tag
		WHERE t.titel = '${renner}';
	`);

	await uiLogin(page);
	await page.getByRole('button', { name: 'Berichte', exact: true }).click();
	await page.getByRole('tab', { name: 'Statistiken' }).click();
	await page.getByRole('button', { name: 'Ladenhüter', exact: true }).click();

	/** @param {string} titel */
	const oeffneAkte = async (titel) => {
		await page.getByRole('button', { name: titel, exact: true }).click();
		await expect(page).toHaveURL(/\/medienkatalog\/buch\//);
		await expect(page.getByRole('heading', { name: titel })).toBeVisible();
	};
	/** @param {string} gewaehlt */
	const statistikWieVorher = async (gewaehlt) => {
		await expect(page.getByRole('tab', { name: 'Statistiken' })).toHaveAttribute(
			'aria-selected',
			'true'
		);
		await expect(page.getByRole('button', { name: gewaehlt, exact: true })).toHaveAttribute(
			'aria-pressed',
			'true'
		);
	};

	await oeffneAkte(ladenhueter);
	await page.getByRole('button', { name: 'Zurück zur Statistik', exact: true }).click();
	await statistikWieVorher('Ladenhüter');

	await oeffneAkte(ladenhueter);
	await page.goBack();
	await statistikWieVorher('Ladenhüter');

	await page.getByRole('button', { name: 'Alle anzeigen', exact: true }).click();
	await expect(page.getByRole('tab', { name: 'Titel-Verwaltung' })).toHaveAttribute(
		'aria-selected',
		'true'
	);
	await expect(page.getByRole('columnheader', { name: /Zuletzt geliehen/ })).toHaveAttribute(
		'aria-sort',
		'ascending'
	);
	const erste = page.getByRole('main').locator('tbody tr').first();
	await expect(erste).toContainText(ladenhueter);
	await expect(erste).toContainText('Nie');

	await menuepunkt(page, 'Berichte').click();
	await expect(page.getByRole('tab', { name: 'Zugangsbuch' })).toHaveAttribute(
		'aria-selected',
		'true'
	);

	// Von den beliebtesten Titeln führt der Pfeil der Akte wieder dorthin.
	await page.getByRole('tab', { name: 'Statistiken' }).click();
	await page.getByRole('button', { name: 'Monat', exact: true }).click();
	await page.getByRole('button', { name: 'Alle anzeigen', exact: true }).click();
	await oeffneAkte(renner);
	await page
		.getByRole('button', { name: 'Zurück zu den beliebtesten Titeln', exact: true })
		.click();
	await expect(page).toHaveURL(/\/statistiken\/renner$/);
	await expect(page.getByText('in den letzten 30 Tagen')).toBeVisible();
	await page.getByRole('button', { name: 'Zurück zur Statistik', exact: true }).click();
	await statistikWieVorher('Monat');
});

// Ein Fach öffnet die Seite seiner Titel, auch der nie geliehenen. Aus der Buchakte führt der Pfeil
// zurück zum Fach, von dort zur Statistik, die weiter die Fächer zeigt.
test('Statistik: vom Fach zu seinen Titeln und zurück', async ({ page }) => {
	const s = uniqueSuffix().slice(0, 8);
	const [fach, titel] = [`E2E-Fach ${s}`, `E2E-Fachtitel ${s}`];
	seedTitelMitExemplar(angelegt, titel);
	seedSQL(`
		INSERT INTO systematik_kategorien (kuerzel, bezeichnung) VALUES ('E2EF${s}', '${fach}');
		UPDATE buecher_titel SET subject = '${fach}' WHERE titel = '${titel}';
	`);
	try {
		await uiLogin(page);
		await page.getByRole('button', { name: 'Berichte', exact: true }).click();
		await page.getByRole('tab', { name: 'Statistiken' }).click();
		await page.getByRole('button', { name: 'Fächer', exact: true }).click();
		await expect(page.getByRole('button', { name: 'Liste drucken' })).toBeEnabled();
		await page.getByRole('button', { name: fach, exact: true }).click();

		await expect(page.getByRole('heading', { level: 1, name: fach })).toBeVisible();
		const zeile = page.getByRole('listitem').filter({ hasText: titel });
		await expect(zeile).toContainText('1 Exemplar');
		await expect(zeile).toContainText('Nie');
		await expect(page.getByRole('button', { name: 'Liste drucken' })).toBeEnabled();

		await page.getByRole('button', { name: titel, exact: true }).click();
		await expect(page).toHaveURL(/\/medienkatalog\/buch\//);
		await page.goBack();
		await expect(page.getByRole('heading', { level: 1, name: fach })).toBeVisible();
		await page.getByRole('button', { name: titel, exact: true }).click();
		await page.getByRole('button', { name: 'Zurück zum Fach', exact: true }).click();
		await expect(page.getByRole('heading', { level: 1, name: fach })).toBeVisible();

		await page.getByRole('button', { name: 'Zurück zur Statistik', exact: true }).click();
		await expect(page.getByRole('button', { name: 'Fächer', exact: true })).toHaveAttribute(
			'aria-pressed',
			'true'
		);
		await expect(page.getByRole('button', { name: fach, exact: true })).toBeVisible();
	} finally {
		// Der Titel geht erst nach diesem Fall (angelegt); solange hält er das Fach (RESTRICT).
		seedSQL(`
			UPDATE buecher_titel SET subject = NULL WHERE subject = '${fach}';
			DELETE FROM systematik_kategorien WHERE bezeichnung = '${fach}';
		`);
	}
});
