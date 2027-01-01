import { test, expect } from '@playwright/test';

// Round-Trip-Sonde für die Feld-Migration (25.08.2026): Sieben Schreibpfade, die nach dem
// Umbau von 78 rohen <input> auf ui/Feld keinen E2E-Beweis hatten, bis in die Datenbank.
// Warum bis in die DB: Der Fund des Tages (SettingField hatte type="number" als Standard,
// Feld "text" — 13 Aufrufer schickten Strings ans Backend) war in der Oberfläche unsichtbar
// und fiel erst am 400 des Servers auf. Ein Attribut-Vergleich alt/neu fand ihn nicht.
import { uiLogin, seedSQL, querySQL, uniqueSuffix, menuepunkt } from './helpers.js';
const s = uniqueSuffix().slice(0, 6);
const LEHRER = 'e2e-rt-lehrer@test.local';
// Gültige ISBN-13 aus der Zeit: 978 + 9 Ziffern + Prüfziffer.
const kern = ('978' + String(Date.now()).slice(-9)).slice(0, 12);
const pruef = (10 - ([...kern].reduce((a, d, i) => a + Number(d) * (i % 2 ? 3 : 1), 0) % 10)) % 10;
const ISBN = kern + pruef;
// Eine zweite gültige ISBN für das Lernmittel: derselbe Kern, um eins weitergezählt.
const kernLm = String(Number(kern) + 1);
const ISBN_LM =
	kernLm + ((10 - ([...kernLm].reduce((a, d, i) => a + Number(d) * (i % 2 ? 3 : 1), 0) % 10)) % 10);
/** @type {string} */
let FRIST_VORHER = '21';
// Erst die Liste abwarten, wie ein Mensch: Kommt sie erst nach dem Speichern an, steht der neue
// Titel an seinem Platz in der Liste statt oben in den ersten 50 Zeilen (lokal mit 11.900 Titeln).
/** @param {import('@playwright/test').Page} page */
async function titelVerwaltung(page) {
	await page.getByRole('tab', { name: 'Titel-Verwaltung' }).click();
	await expect(page.getByRole('table', { name: 'Titel im Bestand' })).toBeVisible();
}
test.describe.serial('Round-Trip-Sonde migrierter Felder', () => {
	test.beforeAll(() => {
		FRIST_VORHER =
			querySQL(`SELECT wert FROM system_einstellungen WHERE schluessel = 'frist_buch_tage'`) ||
			'21';
		seedSQL(`
			INSERT INTO benutzer (vorname, nachname, email, rolle, aktiv) VALUES ('RT', 'Lehrer', '${LEHRER}', 'kollegium', true) ON CONFLICT (email) DO UPDATE SET aktiv = true;
			INSERT INTO schueler (vorname, nachname, klasse, barcode_id, geburtsdatum, abgaenger_jahr) VALUES ('Rt${s}', 'Sonde', '7A', 'RT-${s}', '2012-01-01', 2030);
			WITH t AS (INSERT INTO buecher_titel (isbn, titel, autor, signatur) VALUES ('978rt${s}', 'RT Buch ${s}', 'Autor', 'BIB Rt') RETURNING id)
			INSERT INTO buecher_exemplare (titel_id, barcode_id, ist_ausleihbar) SELECT id, 'RT-EX-${s}', true FROM t;
			INSERT INTO ausleihen (exemplar_id, schueler_id, ausgeliehen_am, rueckgabe_frist)
			SELECT e.id, sch.id, now(), now() + interval '14 days' FROM buecher_exemplare e, schueler sch WHERE e.barcode_id = 'RT-EX-${s}' AND sch.barcode_id = 'RT-${s}';
		`);
	});
	test.afterAll(() => {
		seedSQL(`
			UPDATE system_einstellungen SET wert = '${FRIST_VORHER}' WHERE schluessel = 'frist_buch_tage';
			DELETE FROM ausleihen WHERE exemplar_id IN (SELECT id FROM buecher_exemplare WHERE barcode_id LIKE 'RT-%${s}%');
			DELETE FROM lehrer_anliegen WHERE titel_text LIKE 'RT Meldung ${s}%';
			DELETE FROM buecher_exemplare WHERE titel_id IN (SELECT id FROM buecher_titel WHERE isbn IN ('978rt${s}','${ISBN}','${ISBN_LM}') OR titel = 'RT Ohne Jahrgang ${s}');
			DELETE FROM buecher_titel WHERE isbn IN ('978rt${s}','${ISBN}','${ISBN_LM}') OR titel = 'RT Ohne Jahrgang ${s}';
			DELETE FROM schueler WHERE barcode_id = 'RT-${s}';
		`);
	});

	test('Buch anlegen: Reihe, Sprache, Bestand und Zähldatum kommen in der DB an', async ({
		page
	}) => {
		await uiLogin(page);
		await page.goto('/medienkatalog');
		await titelVerwaltung(page);
		await page.getByRole('button', { name: 'Titel anlegen' }).first().click();
		await page.locator('#buch-titel').fill(`RT Neu ${s}`);
		await page.locator('#buch-isbn').fill(ISBN);
		await page.getByLabel('Reihe', { exact: true }).fill(`RT Reihe ${s}`);
		await page.getByLabel('Sprache', { exact: true }).fill('deutsch-türkisch');
		await page.locator('#buch-signatur').fill('BIB Rt');
		await page.locator('#buch-bestand').fill('3');
		await page.locator('#buch-zaehldatum').fill('2026-08-25');
		await page.getByRole('button', { name: 'Speichern' }).click();
		await expect(page.getByText(`RT Neu ${s}`).first()).toBeVisible({ timeout: 10000 });
		const row = querySQL(
			`SELECT last_counted::text || '|' || (SELECT count(*) FROM buecher_exemplare e WHERE e.titel_id = t.id) || '|' || reihe || '|' || sprache FROM buecher_titel t WHERE titel = 'RT Neu ${s}'`
		);
		expect(row).toBe(`2026-08-25|3|RT Reihe ${s}|Deutsch, Türkisch`);
		// Ohne Neuladen: Die Zeile der Liste ist die Antwort auf das Speichern.
		await page.getByRole('searchbox', { name: 'Titel durchsuchen' }).fill(`RT Reihe ${s}`);
		await expect(
			page.getByRole('table', { name: 'Titel im Bestand' }).getByText(`RT Neu ${s}`),
			'die Suche findet den neuen Titel sofort über seine Reihe'
		).toBeVisible();
	});

	// Die Wahl „Lernmittel" und das Kästchen „Mehrjahresband" stehen in der Gruppe „An der
	// Schule". Der Titel steht vor der ISBN, damit die Maske die Katalogdienste nicht fragt.
	test('Buch anlegen als Lernmittel: Art, Schulzweig, Spanne und Mehrjahresband kommen in der DB an', async ({
		page
	}) => {
		await uiLogin(page);
		await page.goto('/medienkatalog');
		await titelVerwaltung(page);
		await page.getByRole('button', { name: 'Titel anlegen' }).first().click();
		await page.locator('#buch-titel').fill(`RT Lernmittel ${s}`);
		await page.locator('#buch-isbn').fill(ISBN_LM);
		// Ein Bibliotheksbuch braucht die Signatur. „Speichern“ bleibt bedienbar: Der Klick
		// speichert nicht und führt zum Feld, das unter dem ersten Bildschirm steht.
		const speichern = page.getByRole('button', { name: 'Speichern' });
		const signatur = page.locator('#buch-signatur');
		await expect(speichern).toBeEnabled();
		await speichern.click();
		await expect(signatur, 'der Klick ohne Signatur führt ins Feld').toBeFocused();
		const kopf = await page.getByRole('heading', { name: 'Titel anlegen' }).boundingBox();
		const feld = await signatur.boundingBox();
		expect(feld?.y, 'das Feld steht unter dem stehenden Kopf der Maske').toBeGreaterThan(
			(kopf?.y ?? 0) + (kopf?.height ?? 0)
		);
		await expect(signatur).toBeInViewport();
		expect(
			querySQL(`SELECT count(*) FROM buecher_titel WHERE isbn = '${ISBN_LM}'`),
			'ohne Signatur ist nichts gespeichert'
		).toBe('0');
		await page
			.getByRole('group', { name: 'Art des Buchs' })
			.getByRole('button', { name: 'Lernmittel' })
			.click();
		await page.locator('#buch-schulzweig').click();
		await page.getByRole('option', { name: 'Realschule', exact: true }).click();
		await page.locator('#buch-jahrgang-von').fill('7');
		await page.locator('#buch-jahrgang-bis').fill('9');
		await page.getByRole('checkbox', { name: 'Mehrjahresband' }).check();
		await speichern.click();
		await expect(page.getByText(`RT Lernmittel ${s}`).first()).toBeVisible({ timeout: 10000 });
		expect(
			querySQL(
				`SELECT ist_lernmittel::text || '|' || coalesce(track, '') || '|' || jahrgang_von || '-' || jahrgang_bis || '|' || mehrjahresband::text FROM buecher_titel WHERE isbn = '${ISBN_LM}'`
			)
		).toBe('true|Realschule|7-9|true');
	});

	// Der Jahrgang am Titel: Ohne Eintrag ist er unbekannt (Migration 162), die zwei Felder stehen
	// an einem neuen Titel leer, und ein Feld „Klasse" führt die Maske nicht. Wer in „von" eine
	// Zahl tippt, hat dieselbe in „bis". Eine halbe Spanne lehnt der Server mit einem Satz ab;
	// geleert ist der Jahrgang wieder unbekannt.
	test('Jahrgang: ohne Eintrag unbekannt, „bis" geht mit „von" mit, eine halbe Spanne wird abgelehnt', async ({
		page
	}) => {
		const titel = `RT Ohne Jahrgang ${s}`;
		const spanne = () =>
			querySQL(
				`SELECT coalesce(jahrgang_von::text, 'leer') || '-' || coalesce(jahrgang_bis::text, 'leer') FROM buecher_titel WHERE titel = '${titel}'`
			);
		const von = page.locator('#buch-jahrgang-von');
		const bis = page.locator('#buch-jahrgang-bis');
		const suche = page.getByRole('searchbox', { name: 'Titel durchsuchen' });
		// Nach dem Speichern schließt die Maske einen Augenblick später. Wer den Titel vorher
		// wieder öffnet, tippt noch in die alte Maske.
		const maskeIstZu = () => expect(von).toHaveCount(0);
		const oeffne = async () => {
			await maskeIstZu();
			await suche.fill(titel);
			await page.getByText(titel).first().click();
			await expect(page.locator('#buch-signatur')).toHaveValue('BIB Rt', { timeout: 15000 });
		};
		await uiLogin(page);
		await page.goto('/medienkatalog');
		await titelVerwaltung(page);
		await page.getByRole('button', { name: 'Titel anlegen' }).first().click();
		await page.locator('#buch-titel').fill(titel);
		await page.locator('#buch-signatur').fill('BIB Rt');
		await expect(von).toHaveValue('');
		await expect(bis).toHaveValue('');
		await expect(page.locator('#buch-klasse'), 'die Maske führt kein Feld „Klasse"').toHaveCount(0);
		const speichern = page.getByRole('button', { name: 'Speichern' });
		await speichern.click();
		await expect(page.getByText(titel).first()).toBeVisible({ timeout: 10000 });
		expect(spanne(), 'ohne Eintrag steht keine Spanne in der Datenbank').toBe('leer-leer');

		// Den Titel wieder öffnen: Die Felder stehen leer da, nicht mit einer Null. Eine 7 in
		// „von" steht sofort auch in „bis", gespeichert ist der eine Jahrgang. Die Meldung „Buch
		// erfolgreich gespeichert!" vom Anlegen kann noch stehen: Die Probe wartet deshalb auf den
		// Stand in der Datenbank.
		await oeffne();
		await expect(von).toHaveValue('');
		await von.pressSequentially('7');
		await expect(bis).toHaveValue('7');
		await speichern.click();
		await expect.poll(spanne, { timeout: 15000 }).toBe('7-7');

		// „bis" geleert: Der Server lehnt die halbe Spanne ab und sagt, warum; gespeichert ist
		// nichts.
		await oeffne();
		await expect(von).toHaveValue('7');
		await bis.fill('');
		await speichern.click();
		await expect(page.getByText(/gehören „von“ und „bis“ zusammen/)).toBeVisible({
			timeout: 10000
		});
		expect(spanne(), 'eine halbe Spanne ist nicht gespeichert').toBe('7-7');

		// Ein eigener Wert in „bis" macht daraus eine Spanne, und die Titelliste nennt sie in der
		// Spalte „Jahrgang".
		await bis.fill('9');
		await speichern.click();
		await expect.poll(spanne, { timeout: 15000 }).toBe('7-9');
		await maskeIstZu();
		await suche.fill(titel);
		await expect(page.getByRole('columnheader', { name: 'Jahrgang' })).toBeVisible();
		await expect(page.getByRole('row').filter({ hasText: titel })).toContainText('7–9');

		// „von" geleert: Der eigene Wert in „bis" bleibt stehen. Beide Felder geleert: Der
		// Jahrgang ist wieder unbekannt.
		await page.getByText(titel).first().click();
		await expect(von).toHaveValue('7', { timeout: 15000 });
		await von.fill('');
		await expect(bis).toHaveValue('9');
		await bis.fill('');
		await speichern.click();
		await expect.poll(spanne, { timeout: 15000 }).toBe('leer-leer');
	});

	test('Abgangsjahr und Rückgabedatum im Profil', async ({ page }) => {
		await uiLogin(page);
		await page.goto('/schuelerdatei');
		await page.getByRole('searchbox', { name: 'Leser suchen' }).fill(`Rt${s}`);
		await page.getByText(`Rt${s} Sonde`).first().click();
		await page.getByRole('button', { name: /^Abgang 2030/ }).click();
		await page.getByLabel('Abgangsjahr').fill('2031');
		await page.getByRole('button', { name: 'Speichern' }).first().click();
		await expect
			.poll(() => querySQL(`SELECT abgaenger_jahr FROM schueler WHERE barcode_id = 'RT-${s}'`))
			.toBe('2031');
		await page.getByRole('tab', { name: /Ausleihen & Reservierungen/ }).click();
		await page.getByRole('button', { name: 'Rückgabedatum bearbeiten' }).first().click();
		// Ein Tag nach heute: Ein festes Datum läge irgendwann vor dem Tag der Ausleihe, und der
		// Server lehnte es ab.
		const frist = new Date(Date.now() + 30 * 86_400_000).toISOString().slice(0, 10);
		await page.getByLabel('Rückgabedatum', { exact: true }).fill(frist);
		await page.getByRole('button', { name: 'Rückgabedatum speichern' }).click();
		await expect
			.poll(() =>
				querySQL(
					`SELECT rueckgabe_frist::date::text FROM ausleihen a JOIN buecher_exemplare e ON e.id = a.exemplar_id WHERE e.barcode_id = 'RT-EX-${s}'`
				)
			)
			.toBe(frist);
	});

	test('Exemplar-Barcode in der Buch-Akte', async ({ page }) => {
		await uiLogin(page);
		const id = querySQL(`SELECT id FROM buecher_titel WHERE isbn = '978rt${s}'`);
		await page.goto(`/medienkatalog/buch/${id}`);
		await page.getByRole('tab', { name: /^Exemplare/ }).click();
		await page.getByRole('button', { name: 'Barcode zuweisen oder ändern' }).first().click();
		const fenster = page.getByRole('dialog', { name: 'Barcode ändern' });
		await fenster.getByLabel('Barcode', { exact: true }).fill(`RT-NEU-${s}`);
		await fenster.getByRole('button', { name: 'Speichern' }).click();
		await expect
			.poll(() =>
				querySQL(`SELECT count(*) FROM buecher_exemplare WHERE barcode_id = 'RT-NEU-${s}'`)
			)
			.toBe('1');
	});

	test('Anliegen anlegen (Lehrkraft) und erledigen mit Notiz (Bibliothek)', async ({ browser }) => {
		const l = await browser.newContext();
		const lp = await l.newPage();
		await uiLogin(lp, LEHRER);
		await menuepunkt(lp, 'Mein Portal').click();
		// Ohne Buch meldet, wessen Suche nichts findet.
		await lp
			.getByRole('searchbox', { name: 'Titel für einen Klassensatz suchen' })
			.fill(`RT Meldung ${s}`);
		await lp.getByRole('button', { name: 'Problem melden', exact: true }).click();
		await lp.getByLabel('Worum geht es?*').fill(`RT Meldung ${s}`);
		await lp.getByLabel('Klasse oder Kurs').fill('7A');
		await lp.getByLabel('Was stimmt nicht?*').fill(`RT Beschreibung ${s}`);
		await lp.getByRole('button', { name: 'Absenden' }).click();
		await expect
			.poll(() =>
				querySQL(`SELECT klasse FROM lehrer_anliegen WHERE titel_text = 'RT Meldung ${s}'`)
			)
			.toBe('7A');
		await l.close();
		const a = await browser.newContext();
		const ap = await a.newPage();
		await uiLogin(ap);
		await ap.goto('/anfragen');
		await ap.getByRole('tab', { name: /^Meldungen/ }).click();
		await expect(ap.getByText(`RT Meldung ${s}`)).toBeVisible();
		// Die Zeile dieser Meldung: Über ihr können ältere Meldungen anderer Läufe stehen.
		await ap
			.getByRole('listitem')
			.filter({ hasText: `RT Meldung ${s}` })
			.getByRole('button', { name: 'Abhaken' })
			.click();
		await ap.getByLabel('Notiz für die Mail an die Lehrkraft').fill(`Notiz ${s}`);
		await ap.getByRole('button', { name: 'Erledigt & Mail senden' }).click();
		await expect
			.poll(() =>
				querySQL(
					`SELECT coalesce(erledigt_notiz,'') FROM lehrer_anliegen WHERE titel_text = 'RT Meldung ${s}'`
				)
			)
			.toBe(`Notiz ${s}`);
		await a.close();
	});

	test('Einstellungs-Zahlenfeld kommt als Zahl an (Fund vom 25.08.: type-Standard kippte)', async ({
		page
	}) => {
		await uiLogin(page);
		await page.goto('/einstellungen');
		await page.getByText('Ausleihe & Fristen').first().click();
		const feld = page.getByLabel('Leihfrist Bücher');
		await feld.fill('23');
		await page.getByRole('button', { name: 'Ausleihe & Fristen speichern' }).click();
		await expect
			.poll(() =>
				querySQL(`SELECT wert FROM system_einstellungen WHERE schluessel = 'frist_buch_tage'`)
			)
			.toBe('23');
	});
});
