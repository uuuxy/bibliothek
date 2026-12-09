import { test, expect } from '@playwright/test';
import { uiLogin, seedSQL, querySQL, uniqueSuffix, gehZu, menuepunkt } from './helpers.js';

// Der Anlass (Betreiber): Eine Lieferung ist im System freigegeben, aber die Etiketten
// kamen nie aus dem Drucker. Danach gab es keinen Weg mehr zu genau diesen Exemplaren
// zurück — man hätte jeden Titel einzeln suchen müssen, ohne zu wissen, welche es sind.
test('Fehlende Etiketten: Exemplare finden, auswählen und an den Druck übergeben', async ({
	page
}) => {
	const s = uniqueSuffix();
	const titel = `E2E-Etikett-Titel ${s}`;

	// Drei Exemplare ohne gedrucktes Etikett, mit heutigem Zugang — damit sie in der
	// nach Zugang absteigend sortierten Liste oben stehen.
	seedSQL(`
		WITH t AS (
			INSERT INTO buecher_titel (titel, autor) VALUES ('${titel}', 'Testautorin') RETURNING id
		)
		INSERT INTO buecher_exemplare (titel_id, barcode_id, etikett_gedruckt, erworben_am)
		SELECT t.id, 'E2E-ETI-${s}-' || g, false, CURRENT_DATE
		FROM t, generate_series(1, 3) AS g;
	`);

	await uiLogin(page);
	await menuepunkt(page, 'Druck-Center').click();
	await page.getByRole('tab', { name: /Fehlende Etiketten/ }).click();

	// Auf den eigenen Bestand eingrenzen — die Liste zeigt alles, was noch kein Etikett hat.
	const filter = page.getByLabel('Exemplare filtern');
	await filter.click();
	await filter.fill(`E2E-ETI-${s}`);
	await expect(page.getByRole('row', { name: new RegExp(`E2E-ETI-${s}-1`) })).toBeVisible();

	// Zwei der drei auswählen — die Auswahl muss einzeln möglich sein, nicht nur "alle".
	await page.getByLabel(`E2E-ETI-${s}-1 von „${titel}“ auswählen`).check();
	await page.getByLabel(`E2E-ETI-${s}-2 von „${titel}“ auswählen`).check();

	await page.getByRole('button', { name: /2 an den Druck übergeben/ }).click();

	// BEWEIS 1: Die Übergabe landet im Etikettendruck — dort steht die Vorschau bereit.
	// Es gibt keinen zweiten Druckweg; die Auswahl geht durch dieselbe druckWarteschlange wie
	// der Wareneingang.
	await expect(page.getByRole('button', { name: 'A4-Bogen drucken' })).toBeEnabled();
});

// Die Gegenbuchung ist der Teil, ohne den die Liste wertlos wäre: etikett_gedruckt wurde
// vorher NIRGENDS auf true gesetzt — der Wert stand seit dem Anlegen der Tabelle auf false.
// Die Liste hätte also dauerhaft den gesamten Bestand gezeigt statt der Nachzügler.
test('Nach dem Druck sind die Exemplare als gedruckt vermerkt', async ({ page, context }) => {
	const s = uniqueSuffix();
	const titel = `E2E-Vermerk-Titel ${s}`;

	seedSQL(`
		WITH t AS (
			INSERT INTO buecher_titel (titel, autor) VALUES ('${titel}', 'Testautorin') RETURNING id
		)
		INSERT INTO buecher_exemplare (titel_id, barcode_id, etikett_gedruckt, erworben_am)
		SELECT t.id, 'E2E-VER-${s}', false, CURRENT_DATE FROM t;
	`);

	await uiLogin(page);
	await menuepunkt(page, 'Druck-Center').click();
	await page.getByRole('tab', { name: /Fehlende Etiketten/ }).click();

	const filter = page.getByLabel('Exemplare filtern');
	await filter.click();
	await filter.fill(`E2E-VER-${s}`);
	await page.getByLabel(`E2E-VER-${s} von „${titel}“ auswählen`).check();
	await page.getByRole('button', { name: /1 an den Druck übergeben/ }).click();

	// Der Druck öffnet das PDF in einem neuen Tab — den fangen wir ab, sonst bleibt er offen.
	const neuerTab = context.waitForEvent('page');
	await page.getByRole('button', { name: 'A4-Bogen drucken' }).click();
	await (await neuerTab).close();

	// BEWEIS: an der Datenbank, nicht an der Oberfläche.
	await expect
		.poll(() =>
			querySQL(`SELECT etikett_gedruckt FROM buecher_exemplare WHERE barcode_id = 'E2E-VER-${s}'`)
		)
		.toBe('t');

	// Und damit ist das Exemplar aus der Liste verschwunden.
	await page.getByRole('tab', { name: /Fehlende Etiketten/ }).click();
	await page.getByLabel('Exemplare filtern').fill(`E2E-VER-${s}`);
	await expect(page.getByText(`Kein Exemplar ohne Etikett passt zu „E2E-VER-${s}"`)).toBeVisible();
});

// Die Verbindung, die vorher fehlte: Der Bedarf entsteht im Bestellwesen ("30 Bücher sind
// da, aber ohne Etikett"), das Werkzeug steht im Druck-Center. Dazwischen lag nichts —
// der Hinweis nach dem Wareneingang war flüchtig, und war der Moment vorbei, erfuhr
// niemand je wieder davon.
test('Bestellwesen weist auf offene Etiketten hin und führt in die Liste', async ({ page }) => {
	const s = uniqueSuffix();
	const titel = `E2E-Hinweis-Titel ${s}`;

	seedSQL(`
		WITH t AS (
			INSERT INTO buecher_titel (titel, autor) VALUES ('${titel}', 'Testautorin') RETURNING id
		)
		INSERT INTO buecher_exemplare (titel_id, barcode_id, etikett_gedruckt, erworben_am)
		SELECT t.id, 'E2E-HIN-${s}', false, CURRENT_DATE FROM t;
	`);

	await uiLogin(page);

	// Der Hinweis steht dauerhaft, nicht nur direkt nach einem Wareneingang — seit dem
	// 09.08.2026 aber als BADGE am Ziel statt als Streifen im Bestellwesen. Das ist die
	// M3-Aufgabe eines Badges: am Navigationsziel anzeigen, dass dort Arbeit liegt. Der
	// Streifen stand auf einer Seite, die mit dem Drucken nichts zu tun hat.
	const druckCenter = menuepunkt(page, 'Druck-Center');
	await expect(druckCenter.locator('span').filter({ hasText: /^\d+\+?$|^999\+$/ })).toBeVisible();

	// BEWEIS: Der Weg endet nicht irgendwo im Druck-Center, sondern in der Liste — der
	// Reiter dorthin traegt denselben Zaehler.
	await druckCenter.click();
	await page.getByRole('tab', { name: /Fehlende Etiketten/ }).click();
	await expect(page.getByLabel('Exemplare filtern')).toBeVisible();

	await page.getByLabel('Exemplare filtern').fill(`E2E-HIN-${s}`);
	await expect(page.getByLabel(`E2E-HIN-${s} von „${titel}“ auswählen`)).toBeVisible();
});

// Das Etikett eines einzelnen Exemplars kommt aus dem Druck-Center, auf dem Bogen nach der
// Vorlage (entschieden am 24.09.2026). Bis dahin druckte der Knopf der
// Exemplarkarte ein eigenes A6-Blatt ohne Schulname, Anschaffungsjahr, Signatur und
// Eigentumsvermerk — und vermerkte das Exemplar trotzdem als etikettiert. Der Test geht den
// Weg von Hand: Karte → Druck-Center → Bogen.
test('Das Etikett aus der Buchakte druckt das Druck-Center und bucht es gegen', async ({
	page,
	context
}) => {
	const s = uniqueSuffix();
	const barcode = `B-E2E${s.slice(0, 8)}`;
	const titel = `E2E-Einzel-Titel ${s}`;

	seedSQL(`
		WITH t AS (
			INSERT INTO buecher_titel (titel, autor) VALUES ('${titel}', 'Testautorin') RETURNING id
		)
		INSERT INTO buecher_exemplare (titel_id, barcode_id, etikett_gedruckt, erworben_am)
		SELECT t.id, '${barcode}', false, CURRENT_DATE FROM t;
	`);
	const titelID = querySQL(
		`SELECT titel_id FROM buecher_exemplare WHERE barcode_id = '${barcode}'`
	);

	await uiLogin(page);
	await gehZu(page, `/medienkatalog/buch/${titelID}`);
	await page.getByRole('tab', { name: /^Exemplare/ }).click();
	await page
		.getByRole('button', { name: `Etikett für ${barcode} im Druck-Center drucken` })
		.click();
	await expect(page.getByText('1 Etikett zum Drucken übernommen', { exact: true })).toBeVisible();

	// BEWEIS am Druckauftrag: derselbe Weg wie jeder Bogen im Druck-Center, genau dieses Exemplar.
	const auftrag = page.waitForRequest(
		(r) => r.method() === 'POST' && r.url().endsWith('/api/print/labels')
	);
	const neuerTab = context.waitForEvent('page');
	await page.getByRole('button', { name: 'A4-Bogen drucken' }).click();
	const koerper = (await auftrag).postDataJSON();
	expect(koerper.items).toEqual([{ BarcodeID: barcode, Titel: titel, Autor: 'Testautorin' }]);
	await (await neuerTab).close();

	// BEWEIS an der Datenbank: Der Vermerk kommt mit dem Bogen.
	await expect
		.poll(() =>
			querySQL(`SELECT etikett_gedruckt FROM buecher_exemplare WHERE barcode_id = '${barcode}'`)
		)
		.toBe('t');
});

// Die Verweise in der Bestellhistorie. Der Betreiber suchte den Nachdruck dort, weil dort
// der Anlass entsteht ("ich habe diese Titel bestellt, wo sind ihre Etiketten?").
//
// Bedingung: Der Verweis erscheint NUR, wenn es für den Titel offene Etiketten gibt. Ein
// Verweis, der eine leere Liste öffnet, entwertet alle anderen gleich mit.
test('Bestellhistorie verweist auf Nachdruck und Buchakte — und nur, wenn es etwas zu drucken gibt', async ({
	page
}) => {
	const s = uniqueSuffix();
	const offenerTitel = `E2E-Histo-Offen ${s}`;
	const fertigerTitel = `E2E-Histo-Fertig ${s}`;

	// Zwei Positionen in EINER Bestellung: eine mit offenem Etikett, eine ohne.
	seedSQL(`
		WITH t1 AS (
			INSERT INTO buecher_titel (titel, autor) VALUES ('${offenerTitel}', 'A') RETURNING id
		), t2 AS (
			INSERT INTO buecher_titel (titel, autor) VALUES ('${fertigerTitel}', 'B') RETURNING id
		), e1 AS (
			INSERT INTO buecher_exemplare (titel_id, barcode_id, etikett_gedruckt, erworben_am)
			SELECT id, 'E2E-HO-${s}', false, CURRENT_DATE FROM t1
		), e2 AS (
			INSERT INTO buecher_exemplare (titel_id, barcode_id, etikett_gedruckt, erworben_am)
			SELECT id, 'E2E-HF-${s}', true, CURRENT_DATE FROM t2
		), b AS (
			INSERT INTO bestellungen_verlauf (lieferant_name, lieferant_email, kundennummer, bestelldatum, gesamtbetrag, anzahl_exemplare)
			VALUES ('E2E-Lieferant ${s}', 'e2e@example.org', 'K-${s}', CURRENT_TIMESTAMP, 0, 2) RETURNING id
		)
		INSERT INTO bestellungen_positionen (bestellung_id, titel_id, titel_name, isbn, menge, einzelpreis)
		SELECT b.id, t1.id, '${offenerTitel}', '', 1, 0 FROM b, t1
		UNION ALL
		SELECT b.id, t2.id, '${fertigerTitel}', '', 1, 0 FROM b, t2;
	`);

	await uiLogin(page);
	await menuepunkt(page, 'Bestellungen').click();
	await page.getByRole('tab', { name: 'Bestellhistorie', exact: true }).click();

	// Bestellung aufklappen
	await page.getByRole('button', { name: new RegExp(`E2E-Lieferant ${s}`) }).click();
	await expect(page.getByText(offenerTitel)).toBeVisible();

	// Der Verweis auf die Buchakte steht bei beiden Positionen.
	await expect(
		page.getByRole('button', { name: `Buchakte von ${offenerTitel} öffnen` })
	).toBeVisible();
	await expect(
		page.getByRole('button', { name: `Buchakte von ${fertigerTitel} öffnen` })
	).toBeVisible();

	// BEWEIS: Der Nachdruck-Verweis steht NUR bei der Position mit offenem Etikett.
	// Angesprochen wird der Knopf selbst, nicht seine Zeile: Die aufgeklappte Bestellzeile
	// enthaelt die gesamte Positionstabelle, ein row-Treffer waere also mehrdeutig.
	const nachdruckOffen = page.getByRole('button', {
		// „1 Etikett für …“ bei einem, „2 Etiketten für …“ bei mehreren (anzahlText).
		name: new RegExp(`Etikett(en)? für ${offenerTitel} nachdrucken`)
	});
	await expect(nachdruckOffen).toBeVisible();
	await expect(
		page.getByRole('button', { name: new RegExp(`Etikett(en)? für ${fertigerTitel} nachdrucken`) })
	).toHaveCount(0);

	// Und der Verweis landet in der Liste, bereits auf diesen Titel gefiltert.
	await nachdruckOffen.click();
	await expect(page.getByLabel('Exemplare filtern')).toHaveValue(offenerTitel);
	await expect(page.getByLabel(`E2E-HO-${s} von „${offenerTitel}“ auswählen`)).toBeVisible();
});

// Der Weg zurück — beide Richtungen von Hand, ohne zu drucken.
//
// Bleibt der Bogen im Drucker stecken, gelten Exemplare als erledigt, ohne dass ein Etikett am
// Buch klebt; ohne den Rückweg wären sie dauerhaft aus der Liste verschwunden.
//
// Belegt wird am Datenbankzustand, nicht an der Meldung: Ob ein Exemplar wieder auf der
// Liste erscheint, entscheidet allein etikett_gedruckt.
test('Etiketten von Hand vermerken und wieder öffnen', async ({ page }) => {
	const s = uniqueSuffix();
	const titel = `E2E-Hand ${s}`;
	seedSQL(`
		WITH t AS (INSERT INTO buecher_titel (titel, autor) VALUES ('${titel}', 'Hand') RETURNING id)
		INSERT INTO buecher_exemplare (titel_id, barcode_id, etikett_gedruckt, erworben_am)
		SELECT id, 'E2E-HAND-${s}', false, CURRENT_DATE FROM t;
	`);

	const flag = () =>
		querySQL(
			`SELECT etikett_gedruckt FROM buecher_exemplare WHERE barcode_id = 'E2E-HAND-${s}'`
		).trim();
	expect(flag(), 'Ausgangslage: Etikett steht aus').toBe('f');

	await uiLogin(page);
	await menuepunkt(page, 'Druck-Center').click();
	await page.getByRole('tab', { name: /Fehlende Etiketten/ }).click();

	// 1. Von Hand als erledigt vermerken — ohne Druck.
	await page.getByRole('searchbox', { name: 'Exemplare filtern' }).fill(titel);
	const zeile = page.locator('tr', { hasText: titel });
	await zeile.first().waitFor();
	await zeile.getByRole('checkbox').check();
	await page.getByRole('button', { name: /als erledigt vermerken/ }).click();
	await expect.poll(flag, { timeout: 5000, message: 'Vermerk muss ankommen' }).toBe('t');

	// Und damit ist es aus der Liste „Offen" verschwunden.
	await expect(page.locator('tr', { hasText: titel })).toHaveCount(0);

	// 2. Der Notfallweg: wieder öffnen. Ohne die Ansicht „Erledigt" wäre das Exemplar
	//    unerreichbar — man kann nur zurückholen, was man sehen kann.
	await page.getByRole('button', { name: 'Erledigt', exact: true }).click();
	const zeile2 = page.locator('tr', { hasText: titel });
	await zeile2.first().waitFor();
	await zeile2.getByRole('checkbox').check();
	await page.getByRole('button', { name: /wieder als offen vermerken/ }).click();
	await expect.poll(flag, { timeout: 5000, message: 'Zurücksetzen muss ankommen' }).toBe('f');
});

// Die Liste ist serverseitig bei 300 Zeilen gedeckelt (etikettenOffenLimit). Bis zum
// 04.09.2026 sagte das niemand: Am Reiter stand „20000", darunter lagen 300 Zeilen, und
// nichts verband die beiden Zahlen — der Betreiber sah ein Prozent seines Bestands und
// hielt es fuer alles.
//
// Der Vorrat wird hier selbst gesaet statt auf die Datenlage der Test-DB zu bauen: Ein
// Gate, das an fremden Zeilen haengt, ist beim naechsten Aufraeumen still gruen.
//
// Der Titel faellt am Ende samt Exemplaren: Liegen blieben je Lauf 305 Exemplare mit Zugang
// heute, und das Zugangsbuch des Halbjahres lief lokal in die Testfrist.
test('Ist die Liste gedeckelt, sagt sie es — mit beiden Zahlen', async ({ page }) => {
	const s = uniqueSuffix();
	const marke = `E2E-KAPP-${s}`;

	// 305 Exemplare: mehr als die 300, die der Endpunkt hoechstens liefert.
	const titelID = querySQL(`
		WITH t AS (
			INSERT INTO buecher_titel (titel, autor) VALUES ('E2E-Kapp-Titel ${s}', 'Viele') RETURNING id
		), e AS (
			INSERT INTO buecher_exemplare (titel_id, barcode_id, etikett_gedruckt, erworben_am)
			SELECT t.id, '${marke}-' || g, false, CURRENT_DATE FROM t, generate_series(1, 305) AS g
		)
		SELECT id FROM t;
	`);
	try {
		await uiLogin(page);
		await menuepunkt(page, 'Druck-Center').click();
		await page.getByRole('tab', { name: /Fehlende Etiketten/ }).click();
		await page.getByRole('searchbox', { name: 'Exemplare filtern' }).fill(marke);

		// BEWEIS: Beide Zahlen stehen da — und zwar UEBER der Liste. Unter 300 Zeilen liest
		// die Ansage niemand; im ersten Anlauf stand sie am Fuss und war im Screenshot nicht
		// zu sehen.
		const ansage = page.getByText(/300 von 305/);
		await expect(ansage).toBeVisible();
		const yAnsage = (await ansage.boundingBox())?.y ?? 0;
		const yTabelle = (await page.locator('table').boundingBox())?.y ?? 0;
		expect(yAnsage, 'die Ansage steht ueber der Tabelle').toBeLessThan(yTabelle);

		await expect(page.locator('tbody tr')).toHaveCount(300);
	} finally {
		seedSQL(`DELETE FROM buecher_titel WHERE id = '${titelID}';`);
	}
});

// In der Stufe „Erledigt" hing der gefuellte Knopf an `gewaehltOffen` — und davon gibt es
// dort keine. Gemessen am 04.09.2026 mit 300 angehakten Zeilen stand der auffaelligste
// Knopf der Seite auf „Nichts ausgewaehlt", waehrend der einzige wirksame Weg als
// Nebenknopf in einem Kasten weiter unten lag.
test('Der gefüllte Knopf trägt in jeder Stufe eine Aktion, die dort möglich ist', async ({
	page
}) => {
	const s = uniqueSuffix();
	const titel = `E2E-Stufe ${s}`;
	seedSQL(`
		WITH t AS (INSERT INTO buecher_titel (titel, autor) VALUES ('${titel}', 'Stufe') RETURNING id)
		INSERT INTO buecher_exemplare (titel_id, barcode_id, etikett_gedruckt, erworben_am)
		SELECT id, 'E2E-STUF-${s}', true, CURRENT_DATE FROM t;
	`);

	await uiLogin(page);
	await menuepunkt(page, 'Druck-Center').click();
	await page.getByRole('tab', { name: /Fehlende Etiketten/ }).click();
	await page.getByRole('button', { name: 'Erledigt', exact: true }).click();
	await page.getByRole('searchbox', { name: 'Exemplare filtern' }).fill(`E2E-STUF-${s}`);

	const zeile = page.locator('tr', { hasText: titel });
	await zeile.first().waitFor();
	await zeile.getByRole('checkbox').check();

	// BEWEIS: Der gefuellte Knopf (der erste in der Aktionszeile) ist bedienbar und trägt
	// den Weg zurueck — nicht „Nichts ausgewaehlt".
	const haupt = page.getByRole('button', { name: /1 wieder als offen vermerken/ });
	await expect(haupt).toBeEnabled();
	await expect(page.getByRole('button', { name: /Nichts ausgewählt/ })).toHaveCount(0);
});

// Die Auswahlleiste haftet am unteren Rand des Hauptbereichs (ui/AuswahlLeiste, sticky). Ein
// Behälter mit eigenem Überlauf, der selbst nicht rollt, hielt sie am Ende der Liste fest: Nach dem
// ersten Haken stand sie außer Sicht. M3 Toolbars: „The floating toolbar’s container should be fully
// visible on screen.“
// Ebenso haftet der Kopf der Tabelle oben am Hauptbereich (OFFEN 5.251).
test('Auswahlleiste und Tabellenkopf stehen in einer langen Liste im Fenster', async ({ page }) => {
	const s = uniqueSuffix();
	const marke = `E2E-LEISTE-${s}`;
	const titelID = querySQL(`
		WITH t AS (
			INSERT INTO buecher_titel (titel, autor) VALUES ('E2E-Leiste-Titel ${s}', 'Viele') RETURNING id
		), e AS (
			INSERT INTO buecher_exemplare (titel_id, barcode_id, etikett_gedruckt, erworben_am)
			SELECT t.id, '${marke}-' || g, false, CURRENT_DATE FROM t, generate_series(1, 40) AS g
		)
		SELECT id FROM t;
	`);
	try {
		await page.setViewportSize({ width: 1180, height: 660 });
		await uiLogin(page);
		await menuepunkt(page, 'Druck-Center').click();
		await page.getByRole('tab', { name: /Fehlende Etiketten/ }).click();
		await page.getByRole('searchbox', { name: 'Exemplare filtern' }).fill(marke);
		await expect(page.locator('tbody tr')).toHaveCount(40);

		await page.locator('tbody tr').first().getByRole('checkbox').check();
		const leiste = page.getByRole('region', { name: 'Aktionen für die ausgewählten Exemplare' });
		await expect(leiste).toBeVisible();
		const kasten = await leiste.boundingBox();
		expect(kasten, 'die Leiste hat eine Lage').not.toBeNull();
		expect(
			(kasten?.y ?? 0) + (kasten?.height ?? 0),
			'die Leiste endet über dem unteren Fensterrand'
		).toBeLessThanOrEqual(660);

		const bereich = page.locator('#hauptinhalt');
		await bereich.evaluate((el) => el.scrollBy(0, 800));
		const kopf = await page.locator('thead th').first().boundingBox();
		const oben = await bereich.boundingBox();
		expect(Math.round(kopf?.y ?? -1), 'der Kopf haftet oben am Hauptbereich').toBe(
			Math.round(oben?.y ?? 0)
		);
	} finally {
		seedSQL(`DELETE FROM buecher_titel WHERE id = '${titelID}';`);
	}
});
