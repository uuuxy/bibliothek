import { test, expect } from '@playwright/test';
import { uiLogin, seedSQL, querySQL, gehZu, uniqueSuffix, scanneWieScanner } from './helpers.js';

// Der Bücherstapel: Bücher verschiedener Titel nacheinander scannen und zusammen umstellen oder
// löschen. Regeln und Grenzen prüfen Buecherstapel.test.js und die Go-Tests
// (internal/api/katalog/buecherstapel_pg_test.go); hier stehen echte Tastendrücke eines Scanners, der
// auf keine Antwort wartet, und der Weg durch die Dialoge bis in die Tabelle.

/** @type {string[]} */
const angelegt = [];
test.afterEach(() => {
	for (const s of angelegt.splice(0))
		seedSQL(`
			DELETE FROM ausleihen WHERE exemplar_id IN (SELECT id FROM buecher_exemplare WHERE barcode_id LIKE 'B-ST${s}%');
			DELETE FROM schueler WHERE nachname = 'Stapel${s}';
			DELETE FROM buecher_titel WHERE titel LIKE '% ${s}';`);
});

/** Vier Titel mit je einem Exemplar; das vierte ist verliehen. Liefert die Nummern. */
function seedStapel() {
	const s = uniqueSuffix().toUpperCase().slice(0, 7);
	angelegt.push(s);
	const titel = [
		['Das Pferd am Deich', 'Beispiel, Jan', 'Tie / Bei', 'Tie / Bei'],
		['Der Wald im Winter', 'Muster, Mara', 'Nat / Mus', 'Nat / XYZ'],
		['Die Insel der Vögel', 'Vogel, Vera', '', ''],
		['Die Reise zum Mond', 'Mond, Mia', 'Wel / Mon', '']
	];
	seedSQL(
		titel
			.map(
				([name, autor, signatur, amBuch], i) => `
		WITH t AS (
			INSERT INTO buecher_titel (titel, autor, signatur)
			VALUES ('${name} ${s}', '${autor}', '${signatur}') RETURNING id
		)
		INSERT INTO buecher_exemplare (titel_id, barcode_id, erworben_am, signatur)
		SELECT id, 'B-ST${s}${i + 1}', CURRENT_DATE, NULLIF('${amBuch}', '') FROM t;`
			)
			.join('\n')
	);
	seedSQL(`
		WITH k AS (
			INSERT INTO schueler (barcode_id, vorname, nachname, klasse, abgaenger_jahr)
			VALUES ('S-ST${s}', 'Mia', 'Stapel${s}', '07A', 2031) RETURNING id
		)
		INSERT INTO ausleihen (schueler_id, exemplar_id, ausgeliehen_am, rueckgabe_frist)
		SELECT k.id, e.id, now(), CURRENT_DATE + 14 FROM k, buecher_exemplare e WHERE e.barcode_id = 'B-ST${s}4';`);
	return { s, nummern: [1, 2, 3, 4].map((n) => `B-ST${s}${n}`) };
}

/** Was an den Exemplaren steht. @param {string} s @param {string} spalte */
const inDerTabelle = (s, spalte) =>
	querySQL(`SELECT string_agg(coalesce(${spalte}, '-'), '|' ORDER BY barcode_id)
	          FROM buecher_exemplare WHERE barcode_id LIKE 'B-ST${s}%'`);

/** @param {import('@playwright/test').Page} page */
async function oeffneStapel(page) {
	await uiLogin(page);
	await gehZu(page, '/medienkatalog');
	await page.getByRole('tab', { name: 'Bücherstapel' }).click();
	const feld = page.getByRole('searchbox', { name: 'Bücher nacheinander scannen' });
	// Kein Klick ins Feld: Der Scanner tippt dorthin, wo der Fokus steht.
	await expect(feld).toBeFocused();
	return {
		feld,
		zeilen: page.getByRole('table', { name: 'Gescannte Bücher' }).locator('tbody tr'),
		leiste: page.getByRole('region', { name: 'Aktionen für die ausgewählten Exemplare' })
	};
}

test('Bücherstapel: Bücher verschiedener Titel scannen und zusammen umstellen', async ({
	page
}) => {
	const { s, nummern } = seedStapel();
	const { feld, zeilen, leiste } = await oeffneStapel(page);

	for (const nummer of nummern.slice(0, 3)) await scanneWieScanner(page, nummer);
	await expect(zeilen).toHaveCount(3);
	await expect(page.getByRole('heading', { name: '3 Bücher' })).toBeVisible();
	await expect(leiste).toContainText('3 ausgewählt');
	// Das zuletzt gescannte liegt oben.
	await expect(zeilen.first()).toContainText(nummern[2]);

	// Der Klick auf ein Kästchen nimmt dem Feld den Fokus; der nächste Scan landet trotzdem darin.
	await page.getByRole('checkbox', { name: `Exemplar ${nummern[0]} auswählen` }).click();
	await expect(feld).not.toBeFocused();
	await expect(leiste).toContainText('2 ausgewählt');
	await scanneWieScanner(page, nummern[0]);
	await expect(leiste).toContainText('3 ausgewählt');
	await expect(zeilen).toHaveCount(3);
	await expect(zeilen.first()).toContainText(nummern[0]);

	// Standort: ein Wert für alle, die Zeilen zeigen ihn sofort.
	await leiste.getByRole('button', { name: 'Standort ändern' }).click();
	const standort = page.getByRole('dialog', { name: 'Standort ändern' });
	await expect(standort).toContainText('Gilt für 3 Exemplare');
	await standort.getByLabel('Standort', { exact: true }).fill('Magazin');
	await standort.getByLabel('Standort', { exact: true }).press('Tab');
	await standort.getByRole('button', { name: 'Standort ändern' }).click();
	await expect(standort).toBeHidden();
	await expect(zeilen.filter({ hasText: 'Magazin' })).toHaveCount(3);
	await expect(leiste).toBeHidden();
	expect(inDerTabelle(s, 'standort')).toBe('Magazin|Magazin|Magazin|-');

	// Signatur: Das Regal wechselt, jedes Buch behält die Buchstaben nach dem Schrägstrich.
	await page.getByRole('checkbox', { name: 'Alle Bücher auswählen' }).check();
	await leiste.getByRole('button', { name: 'Signatur ändern' }).click();
	const signatur = page.getByRole('dialog', { name: 'Signatur ändern' });
	await expect(
		signatur.getByText('Die Buchstaben nach dem Schrägstrich behält jedes Buch')
	).toBeVisible();
	await signatur.getByLabel('Signatur', { exact: true }).fill('Neu');
	await signatur.getByLabel('Signatur', { exact: true }).press('Tab');
	await signatur.getByRole('button', { name: 'Signatur ändern' }).click();
	await expect(signatur).toBeHidden();
	await expect(zeilen.filter({ hasText: 'Neu / XYZ' })).toHaveCount(1);
	expect(inDerTabelle(s, 'signatur')).toBe('Neu / Bei|Neu / XYZ|Neu / Vog|-');

	// Ohne Haken ist der Stapel erledigt: Der nächste Scan beginnt einen neuen.
	await scanneWieScanner(page, nummern[3]);
	await expect(zeilen).toHaveCount(1);
	await expect(zeilen.first()).toContainText(nummern[3]);
});

test('Bücherstapel: löschen mit Grund, das verliehene Buch bleibt stehen', async ({ page }) => {
	const { s, nummern } = seedStapel();
	const { zeilen, leiste } = await oeffneStapel(page);
	for (const nummer of nummern) await scanneWieScanner(page, nummer);
	await expect(zeilen).toHaveCount(4);

	await leiste.getByRole('button', { name: 'Löschen' }).click();
	const frage = page.getByRole('dialog', { name: '4 Exemplare löschen?' });
	await expect(frage).toContainText('Sie kommen mit diesem Grund ins Abgangsbuch');
	// Ein Scan in die offene Frage löscht nichts und kommt nicht in den Stapel.
	await scanneWieScanner(page, nummern[0]);
	await expect(page.getByText(/^Das Buch ist nicht im Stapel: /)).toBeVisible();
	await expect(frage).toBeVisible();
	expect(inDerTabelle(s, "CASE WHEN ist_ausgesondert THEN 'weg' ELSE 'da' END")).toBe(
		'da|da|da|da'
	);

	await frage.getByRole('button', { name: 'Löschen' }).click();
	await expect(page.getByText(/^1 von 4 Exemplaren nicht gelöscht: /)).toBeVisible();
	await expect(zeilen).toHaveCount(1);
	await expect(zeilen.first()).toContainText(nummern[3]);
	await expect(leiste).toContainText('1 ausgewählt');
	expect(inDerTabelle(s, "CASE WHEN ist_ausgesondert THEN 'weg' ELSE 'da' END")).toBe(
		'weg|weg|weg|da'
	);

	// Ein gelöschtes Buch kommt nicht wieder in den Stapel, die Meldung nennt den Grund.
	await scanneWieScanner(page, nummern[0]);
	await expect(
		page.getByText(new RegExp(`^Exemplar ${nummern[0]} ist ausgesondert`))
	).toBeVisible();
	await expect(zeilen).toHaveCount(1);
});

test('Bücherstapel: leeren und mit „Rückgängig“ zurückholen', async ({ page }) => {
	const { s, nummern } = seedStapel();
	const { feld, zeilen, leiste } = await oeffneStapel(page);
	for (const nummer of nummern.slice(0, 3)) await scanneWieScanner(page, nummer);
	await expect(zeilen).toHaveCount(3);
	await page.getByRole('checkbox', { name: `Exemplar ${nummern[0]} auswählen` }).click();

	await page.getByRole('button', { name: 'Stapel leeren' }).click();
	await expect(page.getByText('Stapel geleert')).toBeVisible();
	await expect(zeilen).toHaveCount(0);
	await expect(feld).toBeFocused();
	// Leer ist nur die Liste, die Bücher bleiben im Bestand.
	expect(inDerTabelle(s, "CASE WHEN ist_ausgesondert THEN 'weg' ELSE 'da' END")).toBe(
		'da|da|da|da'
	);

	// Das seither gescannte Buch bleibt oben, das abgewählte kommt ohne Haken zurück.
	await scanneWieScanner(page, nummern[3]);
	await expect(zeilen).toHaveCount(1);
	await page.getByRole('button', { name: 'Rückgängig' }).click();
	await expect(zeilen).toHaveCount(4);
	await expect(zeilen.first()).toContainText(nummern[3]);
	await expect(leiste).toContainText('3 ausgewählt');
});

test('Bücherstapel: weit unten in der Liste kommt der nächste Scan noch an', async ({ page }) => {
	const s = uniqueSuffix().toUpperCase().slice(0, 7);
	angelegt.push(s);
	seedSQL(`
		WITH t AS (INSERT INTO buecher_titel (titel, autor) VALUES ('E2E-Stapelturm ${s}', 'Turm, Tim') RETURNING id)
		INSERT INTO buecher_exemplare (titel_id, barcode_id, erworben_am)
		SELECT id, 'B-ST${s}' || lpad(n::text, 2, '0'), CURRENT_DATE FROM t, generate_series(1, 16) n;`);
	const { feld, zeilen } = await oeffneStapel(page);
	for (let n = 1; n <= 15; n++)
		await scanneWieScanner(page, `B-ST${s}${String(n).padStart(2, '0')}`);
	await expect(zeilen).toHaveCount(15);

	await zeilen.last().getByRole('checkbox').click();
	await expect(page.getByRole('heading', { name: '15 Bücher' })).not.toBeInViewport();
	await expect(feld).toBeInViewport();
	await scanneWieScanner(page, `B-ST${s}16`);
	// Das abgewählte ist gegangen, das neue da.
	await expect(zeilen).toHaveCount(15);
	await expect(zeilen.first()).toContainText(`B-ST${s}16`);
});
