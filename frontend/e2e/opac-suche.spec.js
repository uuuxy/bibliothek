import { test, expect } from '@playwright/test';
import {
	apiPost,
	lageDerKacheln,
	querySQL,
	seedCoverDatei,
	seedSQL,
	uiLogin,
	uniqueSuffix
} from './helpers.js';

// Öffentlicher Medienkatalog (/katalog): die einzige komplett anonyme Route.
// Muss OHNE Login erreichbar sein und darf keine Ausleiher-Daten leaken (DSGVO).

test('OPAC: öffentliche Suche ohne Login zeigt Verfügbarkeit, leakt keine Personendaten', async ({
	page
}) => {
	const s = uniqueSuffix();

	seedSQL(`
        WITH t AS (
            INSERT INTO buecher_titel (isbn, titel, autor)
            VALUES ('979-${s}', 'E2E Opactitel ${s}', 'Opac Autor')
            RETURNING id
        )
        INSERT INTO buecher_exemplare (titel_id, barcode_id, ist_ausleihbar)
        SELECT id, 'OPAC-${s}', true FROM t;
    `);

	// Direkt und anonym — kein uiLogin!
	await page.goto('/katalog');
	await expect(page.getByText('Öffentlicher Medienkatalog')).toBeVisible();
	await expect(page.getByText('DSGVO-konform')).toBeVisible();

	// Suche (debounced) findet den geseedeten Titel mit dem Chip zur Verfügbarkeit
	await page.getByPlaceholder('Titel, Autor oder ISBN eingeben …').fill(`E2E Opactitel ${s}`);
	await expect(page.getByText('1 Treffer', { exact: true })).toBeVisible();
	await expect(page.getByText(`E2E Opactitel ${s}`).first()).toBeVisible();
	await expect(page.getByText('Verfügbar', { exact: true }).first()).toBeVisible();

	// DSGVO-Check auf API-Ebene: die öffentliche Antwort enthält keine
	// Ausleiher-/Personenfelder.
	const suchbegriff = encodeURIComponent(`E2E Opactitel ${s}`);
	for (const weg of [`suche?q=${suchbegriff}`, 'neu']) {
		const res = await page.request.get(`/api/public/opac/${weg}`);
		expect(res.status()).toBe(200);
		const body = JSON.stringify(await res.json()).toLowerCase();
		for (const feld of [
			'vorname',
			'nachname',
			'schueler',
			'klasse',
			'barcode_id',
			'eltern_email'
		]) {
			expect(body, `/api/public/opac/${weg} enthält "${feld}"`).not.toContain(feld);
		}
	}
});

// Vor dem ersten Buchstaben stehen die neuen Bücher da, danach die Treffer. Am verliehenen Buch steht,
// wann es zurück sein soll, nicht bei wem es ist.
test('OPAC: öffnet mit den neuen Büchern und nennt am verliehenen Buch den Rückgabetag', async ({
	page
}) => {
	const s = uniqueSuffix();
	const titel = `Opac Verliehen ${s}`;
	// Mit Cover: Ohne eins steht ein Buch nicht unter „Neu eingetroffen“.
	const cover = seedCoverDatei(`opac-${s}`);
	seedSQL(`
        WITH t AS (
            INSERT INTO buecher_titel (titel, autor, cover_url)
            VALUES ('${titel}', 'Leihautor ${s}', '${cover}')
            RETURNING id
        ), e AS (
            INSERT INTO buecher_exemplare (titel_id, barcode_id, ist_ausleihbar)
            SELECT id, 'OPACL-${s}', true FROM t RETURNING id
        ), l AS (
            INSERT INTO leser (barcode_id, vorname, nachname, klasse, abgaenger_jahr, art)
            VALUES ('OPACS-${s}', 'Opacvorname', 'Opacnachname ${s}', '07A', 2099, 'schueler')
            RETURNING id
        )
        INSERT INTO ausleihen (exemplar_id, schueler_id, rueckgabe_frist)
        SELECT e.id, l.id, '2099-03-04 22:59:59+00' FROM e, l;
    `);

	const antwort = page.waitForResponse('**/api/public/opac/neu');
	await page.goto('/katalog');
	const neue = (await (await antwort).json()).map((/** @type {any} */ t) => t.titel);
	expect(neue).toContain(titel);
	const ueberschrift = page.getByRole('heading', { name: 'Neu eingetroffen' });
	await expect(ueberschrift).toBeVisible();
	await expect(page.getByRole('heading', { level: 3 })).toHaveText(neue);

	const feld = page.getByPlaceholder('Titel, Autor oder ISBN eingeben …');
	await feld.fill(titel);
	await expect(page.getByText('1 Treffer', { exact: true })).toBeVisible();
	await expect(ueberschrift).toHaveCount(0);
	await expect(page.getByText('Ausgeliehen', { exact: true })).toBeVisible();
	await expect(page.getByText('Zurück bis 04.03.2099')).toBeVisible();
	await expect(page.getByText(`Opacnachname ${s}`)).toHaveCount(0);

	await feld.fill('');
	await expect(ueberschrift).toBeVisible();
});

// Reihe und Fremdsprache stehen in keinem Titel und finden das Buch trotzdem; die Kachel nennt beide.
test('OPAC: findet über Reihe und Sprache und nennt sie am Buch', async ({ page }) => {
	const s = uniqueSuffix();
	seedSQL(`
        WITH t AS (
            INSERT INTO buecher_titel (titel, autor, reihe, sprache)
            VALUES ('Opac Zuckerfest ${s}', 'Reihenautor ${s}', 'Opacreihe ${s}', 'türkisch')
            RETURNING id
        )
        INSERT INTO buecher_exemplare (titel_id, barcode_id, ist_ausleihbar)
        SELECT id, 'OPACR-${s}', true FROM t;
    `);

	await page.goto('/katalog');
	const feld = page.getByPlaceholder('Titel, Autor oder ISBN eingeben …');
	for (const suche of [`opacreihe ${s}`, `türkisch ${s}`]) {
		await feld.fill(suche);
		await expect(page.getByText('1 Treffer', { exact: true }), suche).toBeVisible();
		await expect(page.getByRole('heading', { name: `Opac Zuckerfest ${s}` }), suche).toBeVisible();
		await expect(page.getByText(`Reihe: Opacreihe ${s}`)).toBeVisible();
		await expect(page.getByText('Sprache: Türkisch', { exact: true })).toBeVisible();
		await feld.fill('');
		await expect(page.getByText('1 Treffer', { exact: true })).toHaveCount(0);
	}
});

// Am Handy teilen sich zwei Bücher die Breite. Was eine Kachel dort kürzt, zeigt niemand mehr: Eine
// Sprechblase gibt es am Finger nicht.
test('OPAC: Am Handy stehen zwei Bücher nebeneinander, und jeder Text steht ganz da', async ({
	page
}) => {
	const s = uniqueSuffix();
	const lang = `Der lange Weg zurück nach Hause: Wie drei Freunde einen Sommer lang reisten ${s}`;
	const abholbereit = querySQL(`
        WITH t AS (
            INSERT INTO buecher_titel (titel, autor, sprache) VALUES
                ('${lang}', 'Handyautorin ${s}', 'deutsch, englisch, französisch, türkisch'),
                ('Opac Gesperrt ${s}', 'Handyautorin ${s}', NULL),
                ('Opac Abholbereit ${s}', 'Handyautorin ${s}', NULL)
            RETURNING id, titel
        ), e AS (
            INSERT INTO buecher_exemplare (titel_id, barcode_id, ist_ausleihbar)
            SELECT id, 'OPACH-' || left(id::text, 8) || '-${s}', titel NOT LIKE '%Gesperrt%' FROM t
        )
        SELECT id FROM t WHERE titel LIKE '%Abholbereit%';
    `);

	await page.setViewportSize({ width: 390, height: 844 });
	await page.goto('/katalog');
	await expect(page.getByText('DSGVO-konform')).toBeInViewport({ ratio: 1 });

	// Einen Verzeichnisdienst hat der Stack nicht: Das Kind, für das ein Buch bereitliegt, ist
	// nachgestellt.
	const konto = '**/api/public/schuelerkonto';
	await page.route('**/api/public/schule', async (route) => {
		const antwort = await route.fetch();
		const json = { ...(await antwort.json()), schuelerkonto: true };
		await route.fulfill({ response: antwort, json });
	});
	await page.route(`${konto}/anmelden`, (route) => route.fulfill({ json: { token: 'probe' } }));
	await page.route(konto, (route) =>
		route.fulfill({
			json: {
				name: 'Probe Kind',
				klasse: '07A',
				ausleihen: [],
				vormerkungen: [
					{
						id: 'v1',
						titel_id: abholbereit,
						titel: `Opac Abholbereit ${s}`,
						erstellt_am: '2026-01-02T08:00:00Z',
						status: 'abholbereit',
						bereitgestellt_bis: '2099-03-04T12:00:00Z'
					}
				]
			}
		})
	);
	await page.goto('/katalog');
	await page.getByRole('tab', { name: 'Deine Ausleihen' }).click();
	await page.getByLabel('Benutzername').fill('probe');
	await page.getByLabel('Passwort', { exact: true }).fill('probe');
	await page.getByRole('button', { name: 'Anmelden', exact: true }).click();
	await expect(page.getByRole('heading', { name: 'Probe Kind' })).toBeVisible();
	await page.getByRole('tab', { name: 'Bücher suchen' }).click();
	await page.getByPlaceholder('Titel, Autor oder ISBN eingeben …').fill(`Handyautorin ${s}`);
	await expect(page.getByText('3 Treffer', { exact: true })).toBeVisible();
	await expect(page.getByText('Abholbereit bis: 04.03.2099')).toBeVisible();

	const cover = page.locator('[data-chip-oben]');
	const kacheln = page.locator('div:has(> [data-chip-oben])');
	for (const breite of [360, 390]) {
		await page.setViewportSize({ width: breite, height: 844 });
		const zwei = { spalten: 2, ragtHeraus: [] };
		await expect.poll(() => lageDerKacheln(kacheln), `Kacheln bei ${breite} px`).toEqual(zwei);
		expect(await lageDerKacheln(cover), `Cover bei ${breite} px`).toEqual(zwei);
		const gekuerzt = await kacheln.evaluateAll((liste) =>
			liste.flatMap((k) =>
				[...k.querySelectorAll('h3, h3 ~ p')]
					.filter((el) => el.scrollHeight > el.clientHeight + 1)
					.map((el) => el.textContent)
			)
		);
		expect(gekuerzt, `gekürzt bei ${breite} px`).toEqual([]);
		// Ohne Bild steht der Titel auch auf dem Cover, unter dem Zustand oben rechts.
		const verdeckt = await cover.evaluateAll((liste) =>
			liste.map((c) => {
				const titel = c.querySelector('[data-platzhalter] p:last-child');
				const chip = c.querySelector('[data-chip]');
				return (
					(titel?.getBoundingClientRect().top ?? 0) < (chip?.getBoundingClientRect().bottom ?? 0)
				);
			})
		);
		expect(verdeckt, `Titel unter dem Zustand bei ${breite} px`).toEqual([false, false, false]);
	}

	// Schmaler, etwa bei vergrößerter Anzeige, steht wieder ein Buch je Reihe.
	await page.setViewportSize({ width: 340, height: 844 });
	await expect.poll(() => lageDerKacheln(kacheln)).toEqual({ spalten: 1, ragtHeraus: [] });
});

// Schulbücher der Lernmittelfreiheit werden klassensatzweise zugeteilt, nicht
// recherchiert. Im öffentlichen Katalog würden sie die Treffer der Freihand-
// Bibliothek zuschütten — bei Klassensatzstärke sind das hunderte Titel.
test('OPAC: LMF-Schulbücher bleiben aus dem öffentlichen Katalog heraus', async ({ page }) => {
	const s = uniqueSuffix();

	// Lernmittel ist seit Migration 093 ein Feld — der Titeltext ist beliebig. Die
	// alten „LMF"-Schreibweisen bleiben als Titel stehen, damit der Test weiter
	// dokumentiert, was 2026 zweimal durch die Text-Erkennung fiel.
	seedSQL(`
        WITH t AS (
            INSERT INTO buecher_titel (titel, autor, ist_lernmittel)
            VALUES ('LMF-Biologie ${s}', 'Schulbuchverlag', true),
                   ('LMF - Deutsch ${s}', 'Schulbuchverlag', true),
                   ('Freihand Roman ${s}', 'Romanautor', false)
            RETURNING id, titel
        )
        INSERT INTO buecher_exemplare (titel_id, barcode_id, ist_ausleihbar)
        SELECT id, 'LMFOPAC-' || substr(md5(titel), 1, 8) || '-${s}', true FROM t;
    `);

	// Gesucht wird nach dem gemeinsamen Suffix: Ohne Filter kämen alle drei zurück.
	const res = await page.request.get(`/api/public/opac/suche?q=${encodeURIComponent(s)}`);
	expect(res.status()).toBe(200);
	const titel = (await res.json()).map((/** @type {any} */ t) => t.titel);

	expect(titel, 'Freihand-Titel muss im Katalog stehen').toContain(`Freihand Roman ${s}`);
	expect(titel, 'LMF-Titel mit Bindestrich').not.toContain(`LMF-Biologie ${s}`);
	expect(titel, 'LMF-Titel mit Leerzeichen').not.toContain(`LMF - Deutsch ${s}`);

	// Und derselbe Titel bleibt für die Verwaltung auffindbar — der Filter gehört
	// ausschließlich in die öffentliche Suche.
	await uiLogin(page);
	const intern = await page.request.get(`/api/books?q=${encodeURIComponent('LMF-Biologie ' + s)}`);
	expect(intern.status(), 'interne Buchsuche').toBe(200);
	expect(JSON.stringify(await intern.json()), 'LMF-Titel muss intern auffindbar bleiben').toContain(
		`LMF-Biologie ${s}`
	);
});

// Die Anmeldung des Personals im selben Browser geht den Katalog nichts an: Ihre Sperre nach
// Inaktivität nähme sonst auch hier jeden Klick weg, und niemand sähe, warum.
test('OPAC: „Deine Ausleihen“ geht auch auf, wenn das Personal im selben Browser gesperrt ist', async ({
	page
}) => {
	await uiLogin(page);
	const gesperrt = await apiPost(page, '/api/auth/sperren', {});
	expect(gesperrt.ok(), `Sperren: ${gesperrt.status()}`).toBeTruthy();

	// Einen Verzeichnisdienst hat der Stack nicht; dass die Schule das Schülerkonto anbietet, sagt
	// deshalb die Antwort hier.
	await page.route('**/api/public/schule', async (route) => {
		const antwort = await route.fetch();
		await route.fulfill({
			response: antwort,
			json: { ...(await antwort.json()), schuelerkonto: true }
		});
	});
	await page.goto('/katalog');
	await page.getByRole('tab', { name: 'Deine Ausleihen' }).click();
	await expect(page.getByLabel('Benutzername')).toBeVisible();
});

// Die Uhr der Anwendung endet mit ihrer Seite. Ohne die der öffentlichen Seite öffnete „Zurück“ sie
// bis zu zehn Stunden lang ohne Passwort.
for (const seite of ['/katalog', '/monitor']) {
	test(`Die Sperre nach Inaktivität greift auch, wenn das Personal zu ${seite} gewechselt ist`, async ({
		page
	}) => {
		await uiLogin(page);
		await page.evaluate(() =>
			localStorage.setItem('bibliothek.aktivitaet', String(Date.now() - 60 * 60_000))
		);

		const gesperrt = page.waitForResponse((r) => new URL(r.url()).pathname === '/api/auth/sperren');
		await page.goto(seite);
		expect(await (await gesperrt).json()).toEqual({ gesperrt: true });
		await expect(page.getByTestId('sperrbildschirm'), 'die Seite zeigt davon nichts').toHaveCount(
			0
		);
		const vermerk = () => page.evaluate(() => localStorage.getItem('bibliothek.aktivitaet'));
		const vorher = await vermerk();
		await page.mouse.move(300, 300);
		await page.keyboard.type('Harry');
		expect(await vermerk(), 'wer hier sucht, arbeitet nicht in der Anwendung').toBe(vorher);

		await page.goBack();
		await expect(page.getByTestId('sperrbildschirm')).toBeVisible();
	});
}
