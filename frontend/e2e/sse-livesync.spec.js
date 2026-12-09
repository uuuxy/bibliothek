import { test, expect } from '@playwright/test';
import {
	uiLogin,
	seedSQL,
	querySQL,
	uniqueSuffix,
	menuepunkt,
	apiPatch,
	apiPost
} from './helpers.js';

// Mehrplatz-Betrieb (bis zu 10 PCs): Das System verspricht per SSE, dass
// alle Plätze denselben Stand sehen. Zwei echte Browser-Kontexte:
// PC B hat das Schülerkonto offen, PC A bucht die Rückgabe — B muss die
// Änderung OHNE Reload sehen (Omnibox lauscht auf action-Events).
test('Livesync: Rückgabe an PC A aktualisiert das offene Konto an PC B', async ({ browser }) => {
	const ctxA = await browser.newContext();
	const ctxB = await browser.newContext();
	const pageA = await ctxA.newPage();
	const pageB = await ctxB.newPage();

	try {
		const suffix = uniqueSuffix();
		seedSQL(`
            WITH s AS (
                INSERT INTO schueler (vorname, nachname, klasse, barcode_id, abgaenger_jahr)
                VALUES ('E2E', 'Sync-${suffix}', '7B', 'S-${suffix}', 2030) RETURNING id
            ), t AS (
                INSERT INTO buecher_titel (titel) VALUES ('E2E-Syncbuch-${suffix}') RETURNING id
            ), e AS (
                INSERT INTO buecher_exemplare (titel_id, barcode_id, ist_ausleihbar)
                SELECT id, 'B-${suffix}', true FROM t RETURNING id
            )
            INSERT INTO ausleihen (exemplar_id, schueler_id, bearbeiter_id, ausgeliehen_am, rueckgabe_frist)
            SELECT e.id, s.id, (SELECT id FROM benutzer ORDER BY erstellt_am LIMIT 1),
                   NOW(), NOW() + INTERVAL '14 days' FROM e, s;
        `);

		await uiLogin(pageA);
		await uiLogin(pageB);

		// PC B: Konto öffnen, Buch ist sichtbar
		await menuepunkt(pageB, 'Ausleihe').click();
		const scanB = pageB.getByPlaceholder(/scannen/i).first();
		await scanB.fill(`S-${suffix}`);
		await scanB.press('Enter');
		await expect(pageB.getByText(`E2E-Syncbuch-${suffix}`).first()).toBeVisible();

		// PC A: Rückgabe buchen
		await menuepunkt(pageA, 'Ausleihe').click();
		const scanA = pageA.getByPlaceholder(/scannen/i).first();
		await scanA.fill(`B-${suffix}`);
		await scanA.press('Enter');
		await expect(
			pageA.getByText(`„E2E-Syncbuch-${suffix}“ erfolgreich zurückgegeben`)
		).toBeVisible();

		// PC B: Buch verschwindet OHNE Reload (SSE → ladeNeu). Gezählt statt „nicht sichtbar": Der Titel
		// steht zweimal da, in der Liste und in der Quittung für den Druck.
		await expect(pageB.getByText(`E2E-Syncbuch-${suffix}`)).toHaveCount(0, { timeout: 10000 });
	} finally {
		await ctxA.close();
		await ctxB.close();
	}
});

// Fristen, Verluste und Verlängerungen ändern eine laufende Ausleihe, ohne dass jemand scannt. Auch sie
// stehen am anderen Platz sofort da, und wer dort gerade tippt, verliert nichts.
test.describe('Livesync: Änderungen an einer laufenden Ausleihe', () => {
	const s = uniqueSuffix().slice(0, 6).toUpperCase();
	const KLASSE = `9L${s.slice(0, 2)}`;
	/** @param {number} tage */
	const tag = (tage) => {
		const d = new Date();
		d.setDate(d.getDate() + tage);
		return d.toLocaleDateString('sv-SE');
	};
	/** @param {string} iso */
	const gezeigt = (iso) => iso.split('-').reverse().join('.');
	/** @param {string} barcode */
	const ausleihe = (barcode) =>
		querySQL(`SELECT a.id FROM ausleihen a JOIN buecher_exemplare e ON e.id = a.exemplar_id
			WHERE e.barcode_id = '${barcode}' AND a.rueckgabe_am IS NULL;`);

	test.beforeAll(() => {
		seedSQL(`
			WITH s AS (
				INSERT INTO schueler (vorname, nachname, klasse, barcode_id, abgaenger_jahr)
				VALUES ('Live${s}', 'E2E', '${KLASSE}', 'S-LV-${s}', 2031),
					('Still${s}', 'E2E', '${KLASSE}', 'S-LW-${s}', 2031)
				RETURNING id, vorname
			), t AS (
				INSERT INTO buecher_titel (titel, ist_lernmittel)
				VALUES ('E2E-Live A ${s}', true), ('E2E-Live B ${s}', true), ('E2E-Still ${s}', true)
				RETURNING id, titel
			), e AS (
				INSERT INTO buecher_exemplare (titel_id, barcode_id, ist_ausleihbar)
				SELECT id, CASE WHEN titel LIKE '%Live A%' THEN 'B-LA-${s}'
					WHEN titel LIKE '%Live B%' THEN 'B-LB-${s}' ELSE 'B-LC-${s}' END, true FROM t
				RETURNING id, barcode_id
			)
			INSERT INTO ausleihen (exemplar_id, schueler_id, ausgeliehen_am, rueckgabe_frist)
			SELECT e.id, s.id, NOW() - INTERVAL '60 days', NOW() - INTERVAL '20 days'
			FROM e JOIN s ON (s.vorname LIKE 'Still%') = (e.barcode_id LIKE 'B-LC%');`);
	});
	test.afterAll(() => {
		seedSQL(`
			DELETE FROM schadensfaelle WHERE exemplar_id IN (
				SELECT id FROM buecher_exemplare WHERE barcode_id LIKE 'B-L_-${s}');
			DELETE FROM ausleihen WHERE exemplar_id IN (
				SELECT id FROM buecher_exemplare WHERE barcode_id LIKE 'B-L_-${s}');
			DELETE FROM buecher_titel WHERE titel LIKE 'E2E-% ${s}';
			DELETE FROM leser WHERE barcode_id IN ('S-LV-${s}', 'S-LW-${s}');`);
	});

	test('die offene Akte zeigt sie, und ein offener Dialog behält seinen Text', async ({
		page,
		browser
	}) => {
		const kontext = await browser.newContext();
		try {
			const andererPlatz = await kontext.newPage();
			await uiLogin(andererPlatz);
			await uiLogin(page);
			await menuepunkt(page, 'Ausleihe').click();
			const scan = page.getByPlaceholder(/scannen/i).first();
			await scan.fill(`S-LV-${s}`);
			await scan.press('Enter');
			const zeile = page.getByRole('row').filter({ hasText: `E2E-Live A ${s}` });
			await expect(zeile).toContainText(gezeigt(tag(-20)));

			// Am ersten Platz tippt jemand den Grund eines Schadens.
			await zeile.getByRole('button', { name: 'Verlust oder Schaden melden' }).click();
			const grund = page.locator('#damage-reason');
			await grund.fill('Einband nass');

			// Der andere Platz setzt die Frist von Hand: eine Meldung für genau diesen Leser.
			const frist = tag(9);
			const gesetzt = await apiPatch(
				andererPlatz,
				`/api/admin/ausleihen/${ausleihe(`B-LA-${s}`)}/faelligkeit`,
				{ faellig_am: frist }
			);
			expect(gesetzt.status()).toBe(200);
			await expect(zeile).toContainText(gezeigt(frist));
			await expect(grund).toHaveValue('Einband nass');

			// Er verlängert die ganze Klasse: eine Meldung für alle, ohne Leser.
			const klasse = tag(40);
			const verlaengert = await apiPost(andererPlatz, '/api/ausleihen/global-extend-lmf', {
				klasse: KLASSE,
				neues_rueckgabe_datum: klasse
			});
			expect(verlaengert.status()).toBe(200);
			await expect(zeile).toContainText(gezeigt(klasse));
			await expect(grund).toHaveValue('Einband nass');

			// Er meldet das zweite Buch als verloren: Es steht nicht mehr in der Akte.
			const verloren = await apiPost(andererPlatz, '/api/damage/report', {
				loan_id: ausleihe(`B-LB-${s}`),
				beschreibung: 'verloren',
				art: 'nicht_zurueckgegeben',
				betrag: 12
			});
			expect(verloren.status()).toBe(200);
			await expect(page.getByText(`E2E-Live B ${s}`)).toHaveCount(0);
			await expect(grund).toHaveValue('Einband nass');
		} finally {
			await kontext.close();
		}
	});

	// Die Antwort auf das Nachladen ist hier ersetzt: Ein Ausfall lässt sich am Server nicht bestellen.
	test('scheitert das Nachladen, bleiben Akte und Dialog, und die Leitung holt es nach', async ({
		page,
		browser
	}) => {
		test.setTimeout(90_000);
		const kontext = await browser.newContext();
		try {
			const andererPlatz = await kontext.newPage();
			await uiLogin(andererPlatz);
			await uiLogin(page);
			await menuepunkt(page, 'Ausleihe').click();
			const scan = page.getByPlaceholder(/scannen/i).first();
			await scan.fill(`S-LW-${s}`);
			await scan.press('Enter');
			const zeile = page.getByRole('row').filter({ hasText: `E2E-Still ${s}` });
			await zeile.getByRole('button', { name: 'Verlust oder Schaden melden' }).click();
			const grund = page.locator('#damage-reason');
			await grund.fill('Seiten fehlen');

			let gescheitert = 0;
			const leser = querySQL(`SELECT id FROM leser WHERE barcode_id = 'S-LW-${s}';`);
			await page.route(`**/api/schueler/${leser}**`, (route) => {
				gescheitert++;
				return route.fulfill({ status: 503, json: { error: 'Probe' } });
			});
			const frist = tag(11);
			const gesetzt = await apiPatch(
				andererPlatz,
				`/api/admin/ausleihen/${ausleihe(`B-LC-${s}`)}/faelligkeit`,
				{ faellig_am: frist }
			);
			expect(gesetzt.status()).toBe(200);
			await expect.poll(() => gescheitert).toBeGreaterThan(0);
			await expect(page.getByText('Akte nicht geladen')).toHaveCount(0);
			await expect(grund).toHaveValue('Seiten fehlen');

			// Beim nächsten Lebenszeichen der Leitung (15 s) versucht sie es wieder.
			await page.unrouteAll({ behavior: 'ignoreErrors' });
			await expect(zeile).toContainText(gezeigt(frist), { timeout: 40_000 });
			await expect(grund).toHaveValue('Seiten fehlen');
		} finally {
			await page.unrouteAll({ behavior: 'ignoreErrors' });
			await kontext.close();
		}
	});
});
