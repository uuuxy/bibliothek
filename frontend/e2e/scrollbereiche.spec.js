import { test, expect } from '@playwright/test';
import { uiLogin, seedSQL, uniqueSuffix, oeffneSchuelerProfil, gehZu } from './helpers.js';

// Eine Liste hält alle ihre Zeilen; gescrollt wird der Bereich, in dem auch ihre Überschrift
// steht. Ein Kasten um die Liste fällt erst mit Mengen wie an der Schule auf, acht bis
// achtzehn Ausleihen je Leser.

/**
 * Die Scrollbereiche um eine Liste, von innen nach außen. Die Liste ist die Tabelle mit
 * dieser Beschriftung oder, wo sie keine Tabelle ist, das Element mit dem Text einer Zeile.
 * @param {{ beschriftung?: string, zeile?: string, ueberschrift: string, element?: string }} suche
 *   element: das Element, das die Überschrift trägt.
 */
function scrollLage({ beschriftung, zeile, ueberschrift, element = 'h2, h3' }) {
	const tabellen = [...document.querySelectorAll('table')].filter(
		(t) => beschriftung && t.querySelector('caption')?.textContent?.includes(beschriftung)
	);
	const liste = zeile
		? [...document.querySelectorAll('span')].find((e) => e.textContent?.trim() === zeile)
		: tabellen[0];
	const kopf = [...document.querySelectorAll(element)].find((h) =>
		h.textContent?.includes(ueberschrift)
	);
	const seite = document.scrollingElement;
	if (!liste || !kopf || !seite) return null;
	const bereiche = [];
	for (let e = liste.parentElement; e; e = e.parentElement) {
		if (e === seite || /(auto|scroll)/.test(getComputedStyle(e).overflowY)) bereiche.push(e);
	}
	return {
		tabellen: tabellen.length,
		ueberschriftImSelbenBereich: bereiche[0].contains(kopf),
		ueberlaufend: bereiche.filter((e) => e.scrollHeight > e.clientHeight + 1).length,
		seiteLaeuftUeber: seite.scrollHeight > window.innerHeight + 1
	};
}

test('Leserakte: zwölf Ausleihen stehen in einer Liste ohne eigenen Scrollkasten', async ({
	page
}) => {
	const s = uniqueSuffix();
	seedSQL(`
		WITH sch AS (
			INSERT INTO schueler (barcode_id, vorname, nachname, klasse, abgaenger_jahr)
			VALUES ('E2E-SCR-S-${s}', 'Scroll${s}', 'Testschueler', '08a', EXTRACT(YEAR FROM CURRENT_DATE)::int + 3)
			RETURNING id
		),
		t AS (
			INSERT INTO buecher_titel (titel, isbn)
			SELECT 'E2E-Scrollbuch ${s} ' || n, '9' || n || '${s}' FROM generate_series(1, 12) n
			RETURNING id
		),
		ex AS (
			INSERT INTO buecher_exemplare (titel_id, barcode_id)
			SELECT id, 'E2E-SCR-B-${s}-' || row_number() OVER () FROM t
			RETURNING id
		)
		INSERT INTO ausleihen (exemplar_id, schueler_id, rueckgabe_frist)
		SELECT ex.id, sch.id, CURRENT_DATE + 20 FROM ex, sch;
	`);

	try {
		await uiLogin(page);
		await oeffneSchuelerProfil(page, `Scroll${s}`);
		await expect(page.getByText('12 Ausleihen')).toBeVisible();

		const lage = await page.evaluate(scrollLage, {
			beschriftung: 'Ausleihen',
			ueberschrift: '12 Ausleihen',
			element: 'p'
		});
		expect(lage, 'Tabelle oder Überschrift der Ausleihliste nicht gefunden').not.toBeNull();
		expect(
			lage?.ueberschriftImSelbenBereich,
			'Die Ausleihliste scrollt in einem eigenen Kasten, getrennt von ihrer Überschrift.'
		).toBe(true);
		expect(
			lage?.ueberlaufend,
			'Um die Ausleihliste scrollen mehrere Bereiche ineinander.'
		).toBeLessThanOrEqual(1);
	} finally {
		// Zwölf offene Ausleihen auf einem Schüler blieben sonst stehen und zählten in
		// jeder lokalen Messung von Mahnwesen und Statistik mit. Erst die Ausleihen: Die
		// Exemplare stehen unter ON DELETE RESTRICT, sie fallen danach mit ihrem Titel.
		seedSQL(`
			DELETE FROM ausleihen WHERE schueler_id IN (
				SELECT id FROM leser WHERE barcode_id = 'E2E-SCR-S-${s}');
			DELETE FROM buecher_titel WHERE titel LIKE 'E2E-Scrollbuch ${s} %';
			DELETE FROM leser WHERE barcode_id = 'E2E-SCR-S-${s}';
		`);
	}
});

test('Wareneingang: die Positionen scrollen mit der Seite, und nur ein Bereich scrollt', async ({
	page
}) => {
	const s = uniqueSuffix();
	// Vier Lieferanten, also vier Tabellen untereinander: Nur eine Tabelle unterhalb des
	// Fensterrands zeigt, ob ihre unsichtbare Beschriftung die Seite verlängert.
	seedSQL(`
		WITH t AS (
			INSERT INTO buecher_titel (isbn, titel, autor)
			SELECT '8' || n || '${s}', 'E2E Scroll-Zulauf ${s} ' || n, 'Zulauf Autor'
			FROM generate_series(1, 8) n
			RETURNING id, titel
		)
		INSERT INTO buecher_exemplare (titel_id, barcode_id, ist_ausleihbar, etikett_gedruckt, zustand_notiz, bestellstatus)
		SELECT id, 'B-scr-${s}-' || right(titel, 1), false, false,
		       'Im Zulauf - E2E-Scroll-Lieferant ${s}-' || (right(titel, 1)::int + 1) / 2, 'im_zulauf'
		FROM t;
	`);

	try {
		await uiLogin(page);
		await gehZu(page, '/bestellungen');
		await page.getByRole('tab', { name: /Wareneingang/ }).click();
		await expect(page.getByText('Wähle aus, was eingetroffen ist')).toBeVisible();
		await expect(page.getByText(`E2E Scroll-Zulauf ${s} 8`)).toBeAttached();

		const lage = await page.evaluate(scrollLage, {
			beschriftung: 'Bestellte Exemplare im Zulauf',
			ueberschrift: 'Wareneingang'
		});
		expect(lage, 'Tabelle oder Überschrift des Wareneingangs nicht gefunden').not.toBeNull();
		expect(lage?.tabellen, 'Die Testdaten ergeben keine vier Lieferanten.').toBeGreaterThanOrEqual(
			4
		);
		expect(
			lage?.ueberschriftImSelbenBereich,
			'Die Positionen scrollen in einem eigenen Kasten, getrennt von ihrer Überschrift.'
		).toBe(true);
		expect(
			lage?.seiteLaeuftUeber,
			'Die unsichtbare Beschriftung einer Tabelle verlängert die Seite über das Fenster hinaus.'
		).toBe(false);
		expect(
			lage?.ueberlaufend,
			'Im Wareneingang scrollen mehrere Bereiche ineinander.'
		).toBeLessThanOrEqual(1);

		// Einbuchen steht in der Leiste unter der Liste und bleibt beim Scrollen im Fenster. Der
		// Knopf im Kopf der Seite war bei einer langen Lieferung aus dem Bild.
		await expect(page.getByRole('button', { name: 'Einbuchen', exact: true })).toHaveCount(0);
		await page.getByRole('checkbox', { name: `E2E Scroll-Zulauf ${s} 1 auswählen` }).check();
		const leiste = page.getByRole('region', { name: 'Aktionen für die ausgewählten Positionen' });
		await expect(leiste).toContainText('1 Exemplar ausgewählt');
		await page.getByText(`E2E Scroll-Zulauf ${s} 8`).scrollIntoViewIfNeeded();
		await expect(leiste.getByRole('button', { name: 'Einbuchen', exact: true })).toBeInViewport();
		await page.getByText('Wähle aus, was eingetroffen ist').scrollIntoViewIfNeeded();
		await expect(leiste.getByRole('button', { name: 'Einbuchen', exact: true })).toBeInViewport();
		await leiste.getByRole('button', { name: 'Auswahl aufheben' }).click();
		await expect(leiste).toHaveCount(0);
	} finally {
		// Acht Titel mit je einem Exemplar im Zulauf blieben sonst im Wareneingang stehen
		// und verlängerten dort jede lokale Messung. Die Exemplare fallen mit dem Titel.
		seedSQL(`DELETE FROM buecher_titel WHERE titel LIKE 'E2E Scroll-Zulauf ${s} %';`);
	}
});

// Die Hülle einer Tabelle soll nur in der Breite rollen. Die 40 px eines Kästchens ragen unter einer
// einzeiligen letzten Zeile hervor; ohne Platz dafür bekäme die Hülle einen zweiten Balken.
test('Ehemalige: unter einer einzeiligen Zeile mit Kästchen rollt die Tabelle nicht in der Höhe', async ({
	page
}) => {
	const s = uniqueSuffix().slice(0, 8);
	seedSQL(`
		INSERT INTO leser (barcode_id, vorname, nachname, klasse, abgaenger_jahr, ist_abgaenger, abgaenger_seit)
		VALUES ('E2E-EZ-${s}', 'Ez', '${s}', '10a', EXTRACT(YEAR FROM CURRENT_DATE)::int, true, CURRENT_DATE);
	`);
	try {
		await uiLogin(page);
		await gehZu(page, '/schuelerdatei');
		await page.getByRole('tab', { name: 'Ehemalige' }).click();
		await page.getByRole('searchbox', { name: 'Ehemalige suchen' }).fill(s);
		const zeile = page.getByRole('table', { name: 'Ehemalige' }).locator('tbody tr');
		await expect(zeile).toHaveCount(1);
		const messe = () =>
			zeile.evaluate((z) => {
				let huelle = z.closest('table')?.parentElement;
				while (huelle && !/(auto|scroll)/.test(getComputedStyle(huelle).overflowX))
					huelle = huelle.parentElement;
				if (!huelle) throw new Error('Um die Tabelle rollt nichts mehr in der Breite');
				return {
					zeile: z.getBoundingClientRect().height,
					ueberhang: huelle.scrollHeight - huelle.clientHeight
				};
			});
		expect((await messe()).zeile, 'Die Zeile ist nicht einzeilig: falscher Fall').toBeLessThan(40);
		// Wartend: Beim Einblenden steht die Zeile noch ein paar Pixel tiefer.
		await expect
			.poll(async () => (await messe()).ueberhang, {
				timeout: 3000,
				message: 'Die Hülle der Tabelle rollt in der Höhe (ui/Tabelle.svelte)'
			})
			.toBe(0);
	} finally {
		seedSQL(`DELETE FROM leser WHERE barcode_id = 'E2E-EZ-${s}';`);
	}
});

test('Buchmaske: zwanzig Exemplare ohne eigenen Scrollkasten, und nur der Kopf bleibt stehen', async ({
	page
}) => {
	const s = uniqueSuffix();
	seedSQL(`
		WITH t AS (
			INSERT INTO buecher_titel (isbn, titel, autor)
			VALUES ('978s${s}', 'E2E Scrollmaske ${s}', 'Scroll Autor')
			RETURNING id
		)
		INSERT INTO buecher_exemplare (titel_id, barcode_id, ist_ausleihbar)
		SELECT id, 'B-scm-${s}-' || lpad(n::text, 2, '0'), true FROM t, generate_series(1, 20) n;
	`);

	try {
		await uiLogin(page);
		await gehZu(page, '/medienkatalog');
		await page.getByRole('tab', { name: 'Titel-Verwaltung' }).click();
		await page.getByRole('searchbox', { name: 'Titel durchsuchen' }).fill(`E2E Scrollmaske ${s}`);
		await page.getByText(`E2E Scrollmaske ${s}`).first().click();
		await expect(page.getByRole('heading', { name: '20 Exemplare' })).toBeVisible();

		const lage = await page.evaluate(scrollLage, {
			zeile: `B-scm-${s}-01`,
			ueberschrift: '20 Exemplare'
		});
		expect(lage, 'Liste oder Überschrift der Exemplare nicht gefunden').not.toBeNull();
		expect(
			lage?.ueberschriftImSelbenBereich,
			'Die Exemplare scrollen in einem eigenen Kasten, getrennt von ihrer Überschrift.'
		).toBe(true);
		expect(
			lage?.ueberlaufend,
			'In der Buchmaske scrollen mehrere Bereiche ineinander.'
		).toBeLessThanOrEqual(1);

		// Stehende Bänder nehmen den Feldern die Höhe. Gezählt wird, was beim Scrollen stehen
		// bleibt (sticky oder fixed) und über die Breite der Maske reicht; die rechte Spalte ist
		// schmal und zählt nicht. Die Maske ist der kleinste Bereich, der Kopf und Liste enthält.
		await page.getByText(`B-scm-${s}-20`).scrollIntoViewIfNeeded();
		const baender = await page.evaluate(() => {
			const kopf = [...document.querySelectorAll('h2')].find((h) =>
				h.textContent?.includes('Titel bearbeiten')
			);
			const liste = [...document.querySelectorAll('h3')].find((h) =>
				h.textContent?.trim().endsWith(' Exemplare')
			);
			/** @type {Element | null | undefined} */
			let maske = kopf;
			while (maske && liste && !maske.contains(liste)) maske = maske.parentElement;
			if (!maske || !liste) return null;
			const breite = maske.getBoundingClientRect().width;
			return [...maske.querySelectorAll('*')]
				.filter((e) => ['sticky', 'fixed'].includes(getComputedStyle(e).position))
				.map((e) => e.getBoundingClientRect())
				.filter((r) => r.width > breite / 2)
				.reduce((summe, r) => summe + r.height, 0);
		});
		expect(baender, 'Die Buchmaske wurde nicht gefunden.').not.toBeNull();
		expect(
			baender,
			`Stehende Bänder belegen ${baender} px der Fensterhöhe; der Kopf allein misst 56 px.`
		).toBeLessThanOrEqual(56);

		// Was die Maske auslöst, bleibt neben einer langen Liste erreichbar.
		for (const name of [
			'Speichern',
			'Etiketten drucken',
			'Zum Klassensatz hinzufügen',
			'Zusammenführen',
			'Titel löschen'
		]) {
			await expect(
				page.getByRole('button', { name, exact: true }),
				`„${name}" ist am Ende der Exemplarliste nicht im Bild.`
			).toBeInViewport({ ratio: 1 });
		}

		// Eine Fehlermeldung nach „Speichern" darf nicht über dem Knopf liegen: Unter dem
		// Mauszeiger hält sie ihre Standzeit an. Eine geänderte Nummer ohne ISBN-Form lehnt der
		// Server ab.
		const speichern = page.getByRole('button', { name: 'Speichern', exact: true });
		await page.locator('#buch-isbn').fill('12345');
		await page.getByText(`B-scm-${s}-20`).scrollIntoViewIfNeeded();
		await speichern.click();
		const meldung = page.getByRole('alert').filter({ hasText: 'Die ISBN ist ungültig' });
		await expect(meldung).toBeVisible();
		const k = await speichern.boundingBox();
		const m = await meldung.boundingBox();
		expect(k && m, 'Knopf oder Meldung haben keine Fläche.').toBeTruthy();
		const getrennt =
			!!k &&
			!!m &&
			(k.x + k.width <= m.x ||
				m.x + m.width <= k.x ||
				k.y + k.height <= m.y ||
				m.y + m.height <= k.y);
		expect(getrennt, 'Die Meldung liegt über „Speichern".').toBe(true);
	} finally {
		// Zwanzig Exemplare ohne gedrucktes Etikett stünden sonst nach jedem Lauf im Druck-Center.
		seedSQL(`
			DELETE FROM buecher_exemplare WHERE titel_id IN (SELECT id FROM buecher_titel WHERE isbn = '978s${s}');
			DELETE FROM buecher_titel WHERE isbn = '978s${s}';
		`);
	}
});
