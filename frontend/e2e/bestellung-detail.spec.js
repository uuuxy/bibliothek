// Gate für die Detailansicht einer Bestellung.
//
// Rückmeldung zur alten aufklappenden Zeile: „geht das Feld nach unten aber nicht mit
// merklichem Mehrwert". Sie zeigte dieselben Angaben wie die Tabellenzeile darüber, nur
// untereinander. Was fehlte, waren Cover und Exemplarnummern — und die Exemplarnummern
// waren bis Migration 063 gar nicht zuzuordnen (buecher_exemplare.bestellung_id).
//
// Warum E2E: Der Zugewinn hängt an einer Kette aus vier Gliedern — bestellen → Exemplare
// mit bestellung_id → Endpunkt → Ansicht. internal/api/bestellung/bestelldetail_pg_test.go beweist
// Glied 3, aber
// nicht, dass die Nummer beim Benutzer ankommt, und schon gar nicht, dass der ECHTE
// Bestellweg die Verknüpfung überhaupt schreibt. Genau diese Lücke hat dieses Projekt
// zweimal getroffen: eine Funktion, isoliert grün, über den Live-Pfad nie erreicht.
//
// Der Bestellweg verschickt nach dem Speichern die Bestellmail, und der lokale Stack trägt
// den Mailserver aus der .env. Der Lieferant hat hier deshalb eine Adresse, die keine ist:
// Der Versand scheitert an ihr, bevor eine Verbindung entsteht (internal/mailservice/mail_sender.go,
// TestSende_UngueltigerEmpfaenger), und der Handler antwortet trotzdem mit 200. Angelegt wird er
// in der Datenbank: Die Tür der Lieferanten nimmt nur Adressen an, an die eine Mail gehen kann.
import { test, expect } from '@playwright/test';
import { uiLogin, apiPost, csrfToken, seedSQL, querySQL, uniqueSuffix } from './helpers.js';

const KEINE_ADRESSE = 'keine Adresse';
const MENGE = 3;

test('Bestellung öffnen zeigt Positionen und die gelieferten Exemplarnummern', async ({ page }) => {
	// Eigener Titel statt des ersten im Katalog: Die Bestellung legt drei Exemplare im
	// Zulauf an, und die hingen sonst an einem fremden Titel. Das Aufräumen unten löscht
	// den eigenen Titel, und seine Exemplare fallen mit ihm (ON DELETE CASCADE).
	const s = uniqueSuffix();
	const LIEFERANT = `E2E-Detail-Haendler ${s}`;
	seedSQL(`INSERT INTO buecher_titel (titel, isbn) VALUES ('E2E-Detail-Titel ${s}', '97d${s}');`);
	const titel = {
		id: querySQL(`SELECT id FROM buecher_titel WHERE isbn = '97d${s}'`),
		title: `E2E-Detail-Titel ${s}`
	};
	expect(titel.id, 'eigener Titel angelegt').toBeTruthy();

	await uiLogin(page);

	// --- Eine echte Bestellung über den echten Weg aufgeben ---------------------
	// Nur so entstehen Exemplare MIT bestellung_id; ein INSERT von Hand prüfte die
	// Ansicht gegen Daten, die der Produktivpfad so nie erzeugt.
	const lieferantId = querySQL(
		`WITH neu AS (INSERT INTO lieferanten (name, email, kundennummer) VALUES ('${LIEFERANT}', '${KEINE_ADRESSE}', 'K-DETAIL') RETURNING id) SELECT id FROM neu`
	);
	expect(lieferantId, 'Lieferant angelegt').toBeTruthy();

	// Der Server bestellt nur, was im Warenkorb liegt.
	const korbRes = await apiPost(page, '/api/warenkorb', {
		titel_id: titel.id,
		menge: MENGE,
		preis_vorschlag: 12.5,
		mittel: 'land'
	});
	expect(korbRes.ok(), `In den Warenkorb legen: ${await korbRes.text()}`).toBeTruthy();

	const bestellRes = await apiPost(page, '/api/bestellungen', {
		supplier_id: lieferantId,
		mittel: 'land',
		items: [{ titel_id: titel.id, menge: MENGE, preis: 12.5, generate_barcodes: true }]
	});
	expect(bestellRes.ok(), `Bestellung aufgeben: ${await bestellRes.text()}`).toBeTruthy();

	try {
		// Die Bestell-Antwort trägt keine ID — über die Historie suchen, so wie ein
		// Benutzer es auch täte.
		const historie = await (await page.request.get('/api/bestellhistorie')).json();
		const meine = historie.find((/** @type {any} */ b) => b.lieferant_name === LIEFERANT);
		expect(meine, 'Bestellung steht in der Historie').toBeTruthy();

		const detail = await (await page.request.get(`/api/bestellhistorie/${meine.id}`)).json();
		const barcodes = detail.exemplare.map((/** @type {any} */ e) => e.barcode_id);
		expect(barcodes.length, 'Der Bestellweg verknüpft die Exemplare mit der Bestellung').toBe(
			MENGE
		);

		// --- Über die Oberfläche hineinklicken -----------------------------------
		await page.goto('/bestellungen');
		await page.getByRole('tab', { name: 'Bestellhistorie' }).click();

		await page
			.getByRole('button', { name: new RegExp(`${LIEFERANT}.*Bestellung öffnen`) })
			.first()
			.click();

		// Der Kopf identifiziert die Bestellung …
		await expect(page.getByRole('heading', { name: LIEFERANT })).toBeVisible();
		// … die Position nennt den bestellten Titel …
		await expect(page.getByText(titel.title, { exact: false }).first()).toBeVisible();

		// … und darunter stehen DIE NUMMERN. Das ist der Punkt der ganzen Ansicht.
		const abschnitt = page.getByRole('heading', { name: /Exemplare aus dieser Bestellung/ });
		await expect(abschnitt).toBeVisible();
		await expect(abschnitt).toContainText(`${MENGE} Exemplare`);
		for (const barcode of barcodes) {
			await expect(page.getByText(barcode, { exact: true })).toBeVisible();
		}

		// --- Preis laut Rechnung nachtragen ---------------------------------------
		// Der Händler rechnet 9,80 € Ladenpreis statt 12,50 € ab: Summe der Bestellung und
		// Einkaufspreis der Exemplare ziehen mit, nach den 12 % Nachlass des Lieferanten
		// (Vorgabe der Spalte): 8,62 € je Exemplar, die Zeile einmal gerundet 25,87 € für drei
		// (3 × 8,62 € wären 25,86 €). Die Zeile der Position nennt den Ladenpreis mal Menge.
		await page.getByRole('button', { name: `Preis von ${titel.title} ändern` }).click();
		await page.getByLabel('Ladenpreis').fill('9.80');
		await expect(page.getByText('Nach 12 % Nachlass: 8,62 € je Exemplar')).toBeVisible();
		await page.getByRole('dialog').getByRole('button', { name: 'Preis ändern' }).click();
		await expect(page.getByText(/25,87\s*€/).first()).toBeVisible();
		await expect(page.getByText('nach 12 % Nachlass', { exact: true })).toBeVisible();
		await expect(page.getByText(/29,40\s*€/).first()).toBeVisible();
		expect(
			querySQL(
				`SELECT string_agg(DISTINCT einkaufspreis::text, ',') FROM buecher_exemplare WHERE bestellung_id = '${meine.id}'`
			),
			'Einkaufspreis der Exemplare'
		).toBe('8.62');

		// --- Zurück führt zur Liste ----------------------------------------------
		await page.getByRole('button', { name: 'Zurück zur Bestellhistorie' }).click();
		await expect(page.getByRole('group', { name: 'Nach Mittelherkunft filtern' })).toBeVisible();
	} finally {
		const token = await csrfToken(page);
		await page.request.delete(`/api/lieferanten/${lieferantId}`, {
			headers: { 'X-CSRF-Token': token }
		});
		// Die Bestellung zuerst: buecher_exemplare.bestellung_id steht auf ON DELETE SET
		// NULL, ihre drei Exemplare blieben sonst als Zulauf ohne Bestellung stehen. Sie
		// fallen mit dem eigenen Titel.
		seedSQL(`
			DELETE FROM bestellungen_verlauf WHERE lieferant_name = 'E2E-Detail-Haendler ${s}';
			DELETE FROM buecher_titel WHERE isbn = '97d${s}';
		`);
	}
});
