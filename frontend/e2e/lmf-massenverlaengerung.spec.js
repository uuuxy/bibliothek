import { test, expect } from '@playwright/test';
import { uiLogin, seedSQL, querySQL, uniqueSuffix, einstellungsKategorie } from './helpers.js';

// LMF-Massenverlängerung (Einstellungen → LMF-Aktionen): kritisches Massen-Update — verlängert alle offenen
// LMF-Ausleihen einer Klasse auf ein fixes Datum. Der Handler matcht seit Migration 093
// über die Spalte ist_lernmittel — das Titelpräfix "LMF-" allein zählt nicht mehr.
test('LMF-Massenverlängerung: global extend verlängert genau die Klassen-Ausleihen', async ({
	page
}) => {
	const s = uniqueSuffix();
	const klasse = `1e${s.slice(-2)}`; // eigene Wegwerf-Klasse, kollidiert nicht mit echten Daten

	// Erst den eigenen Zustand herstellen: Die Wegwerf-Klasse hat nur zwei freie Zeichen —
	// hundert mögliche Namen —, und nichts räumte ihre Schüler je weg. Nach drei Läufen an
	// einem Tag traf `1e16` auf die Altlast eines früheren Laufs: 2 alte + 2 neue
	// Ausleihen, der Test erwartete 2 und bekam 4 (07.09.2026). Ausleihen zuerst, weil
	// ausleihen.schueler_id ON DELETE RESTRICT trägt.
	seedSQL(`
        DELETE FROM ausleihen
        WHERE schueler_id IN (SELECT id FROM schueler WHERE klassen_normkey(klasse) = klassen_normkey('${klasse}'));
    `);
	seedSQL(`
        DELETE FROM schueler WHERE klassen_normkey(klasse) = klassen_normkey('${klasse}');
    `);

	seedSQL(`
        WITH bt AS (
            INSERT INTO buecher_titel (isbn, titel, autor, ist_lernmittel)
            VALUES ('978x${s}', 'LMF-Extend Testbuch ${s}', 'Autor', true)
            RETURNING id
        ),
        st AS (
            INSERT INTO schueler (vorname, nachname, klasse, barcode_id, abgaenger_jahr)
            VALUES ('LMF', 'Ext1-${s}', '${klasse}', 'S-lmf1-${s}', 2030),
                   ('LMF', 'Ext2-${s}', '${klasse}', 'S-lmf2-${s}', 2030)
            RETURNING id
        ),
        ex AS (
            INSERT INTO buecher_exemplare (titel_id, barcode_id, ist_ausleihbar)
            SELECT bt.id, 'B-lmf-${s}-' || st.id, true
            FROM bt, st
            RETURNING id, barcode_id
        )
        INSERT INTO ausleihen (exemplar_id, schueler_id, bearbeiter_id, ausgeliehen_am, rueckgabe_frist)
        SELECT ex.id, st.id, (SELECT id FROM benutzer ORDER BY id LIMIT 1), NOW(), NOW() - INTERVAL '10 days'
        FROM ex
        JOIN st ON ex.barcode_id = 'B-lmf-${s}-' || st.id;
    `);

	await uiLogin(page);
	await page.goto('/einstellungen');
	await einstellungsKategorie(page, 'LMF-Aktionen').click();

	await expect(
		page.getByRole('heading', { name: 'LMF-Verlängerung für eine Klasse' })
	).toBeVisible();

	// Auswählen statt tippen (seit 30.09.2026). Die Liste zeigt die Klasse
	// so, wie sie gespeichert ist (Anzeigeform, Migration 087) — deshalb aus der Datenbank.
	const anzeige = querySQL(`SELECT klasse FROM schueler WHERE barcode_id = 'S-lmf1-${s}'`).trim();
	await page.getByRole('combobox', { name: 'Klasse' }).click();
	await page.getByRole('option', { name: anzeige, exact: true }).click();

	const futureDate = new Date();
	futureDate.setFullYear(futureDate.getFullYear() + 1);
	const dateStr = futureDate.toISOString().split('T')[0];
	await page.getByLabel('Neues Rückgabedatum').fill(dateStr);

	// Klasse, Datum und Knopf stehen auf einer Linie. Die Zeile richtete am unteren Rand aus, und
	// unter dem Datumsfeld steht „TT.MM.JJJJ“: Es stand 22 px höher als die Klasse (OFFEN 5.218).
	// Reicht die Breite nicht, steht der Knopf in der nächsten Zeile darunter.
	const kasten = async (/** @type {import('@playwright/test').Locator} */ l) =>
		(await l.boundingBox()) ?? { x: 0, y: -1, width: 0, height: 0 };
	const zeileKlasse = await kasten(page.getByRole('combobox', { name: 'Klasse' }));
	const zeileDatum = await kasten(page.getByLabel('Neues Rückgabedatum'));
	const zeileKnopf = await kasten(page.getByRole('button', { name: /verlängern/i }));
	expect(
		Math.abs(zeileDatum.y - zeileKlasse.y),
		`Klasse ${zeileKlasse.y}, Datum ${zeileDatum.y}`
	).toBeLessThanOrEqual(1);
	expect(
		Math.abs(zeileKnopf.y - zeileKlasse.y) <= 1 || zeileKnopf.y >= zeileDatum.y + zeileDatum.height,
		`Knopf ${zeileKnopf.y} neben Klasse ${zeileKlasse.y} oder unter dem Datum bis ${zeileDatum.y + zeileDatum.height}`
	).toBe(true);

	await page.getByRole('button', { name: /verlängern/i }).click();
	// Rückfrage und Erfolgsmeldung sind seit 08.09.2026 M3-Dialog und Toast, keine
	// Browser-Dialoge mehr.
	await page
		.getByRole('dialog', { name: /Alle LMF-Ausleihen der Klasse/ })
		.getByRole('button', { name: 'Verlängern' })
		.click();

	// Die Erfolgsmeldung nennt die Anzahl — "Erfolgreich" allein würde auch bei
	// 0 Treffern erscheinen und wäre als Assertion wertlos.
	await expect(page.getByRole('status')).toContainText('2 Ausleihen');

	// Harte DB-Verifikation: BEIDE Fristen stehen auf dem neuen Datum (23:59:59).
	const fristen = querySQL(`
        SELECT count(*) FROM ausleihen a
        JOIN schueler st ON st.id = a.schueler_id
        WHERE klassen_normkey(st.klasse) = klassen_normkey('${klasse}') -- Anzeigeform (087): '1e42' steht als '01E42'
          AND a.rueckgabe_am IS NULL
          AND a.rueckgabe_frist::date = '${dateStr}'
    `);
	expect(fristen).toBe('2');
});
