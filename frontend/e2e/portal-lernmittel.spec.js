import { test, expect } from '@playwright/test';
import { uiLogin, seedSQL, querySQL, uniqueSuffix, menuepunkt } from './helpers.js';

// Lehrerportal → Reiter „Lernmittel" (Betreiber-Entscheidung 24.08.2026): Das
// Kollegium sieht die Klassensatz-Zuordnung (der Jahrgangs-Reiter ist seit 02.09.2026 weg) —
// hinter der Anmeldung, über die Portal-Türen /api/portal/* (Anmeldung genügt,
// KEIN view_books: die Rolle hat das Recht nicht, sonst käme sie nie an die Daten).
//
// Genau diese Rechte-Konstellation macht den e2e-Lauf zur Pflicht: Der alte Weg
// (/api/books) antwortet der Rolle mit 403 — ein Unit-Test am Handler sieht das nie.
const LEHRER_EMAIL = 'e2e-lehrer@test.local';

test.describe('Lehrerportal: Lernmittel', () => {
	const s = uniqueSuffix().slice(0, 6);
	const TITEL = `LM Mathe ${s}`;
	// Der Vokabular-Trigger (Migration 079) kanonisiert jeden geschriebenen Klassennamen
	// auf die ZUERST registrierte Schreibweise: Lokal stand '7B' schon aus einem anderen
	// Seed in `klassen`, in der frischen CI-Datenbank gewann das '7b' von hier — die
	// Anzeige hieß je nach Umgebung anders, und ein festes „Klasse 7B" war Grün aus
	// Umgebungsgunst. Deshalb wird der gespeicherte Name nach dem Seed zurückgelesen.
	const KLASSE_WUNSCH = '7b';
	/** @type {string} */
	let klasse;

	test.beforeAll(() => {
		seedSQL(`
			INSERT INTO benutzer (vorname, nachname, email, rolle, aktiv)
			VALUES ('E2E', 'Lehrer', '${LEHRER_EMAIL}', 'kollegium', true)
			ON CONFLICT (email) DO UPDATE SET aktiv = true;

			INSERT INTO klassen (name) VALUES ('${KLASSE_WUNSCH}') ON CONFLICT DO NOTHING;

			WITH t AS (
				-- kein subject: die Spalte trägt eine FK auf systematik_kategorien (Migration 078)
				INSERT INTO buecher_titel (isbn, titel, autor, jahrgang_von, jahrgang_bis, ist_lernmittel)
				VALUES ('978lm${s}', '${TITEL}', 'Portal Autor', 7, 7, true)
				RETURNING id
			), e AS (
				INSERT INTO buecher_exemplare (titel_id, barcode_id, ist_ausleihbar)
				SELECT t.id, 'LM-${s}-' || g, true FROM t, generate_series(1, 3) AS g
			)
			INSERT INTO class_books (class_name, book_id) SELECT '${KLASSE_WUNSCH}', t.id FROM t;
		`);
		klasse = querySQL(
			`SELECT class_name FROM class_books WHERE book_id = (SELECT id FROM buecher_titel WHERE isbn = '978lm${s}')`
		);
		if (!klasse) throw new Error('Seed: class_books-Zeile fehlt — der Test liefe ins Leere');
	});

	test.afterAll(() => {
		// Exemplare zuerst (FK), dann der Titel — class_books räumt die CASCADE ab.
		seedSQL(`
			DELETE FROM buecher_exemplare WHERE barcode_id LIKE 'LM-${s}-%';
			DELETE FROM buecher_titel WHERE isbn = '978lm${s}';
		`);
	});

	test('Lehrkraft sieht die Klassensatz-Zuordnung, nur lesend', async ({ page }) => {
		await uiLogin(page, LEHRER_EMAIL);
		await menuepunkt(page, 'Mein Portal').click();
		// Seit 25.08.2026 zwei Reiter statt eines gestapelten Lernmittel-Reiters.
		await page.getByRole('tab', { name: 'Klassensätze' }).click();

		// Klassensätze: dieselbe Karte wie unter Bibliothek → Klassensätze (25.08.2026),
		// nur lesend — die Klasse aufklappen, der Titel steht als Cover-Kachel darin.
		// Die Kachel bearbeitet nichts (für die Rolle läge dahinter ein 403): Ihr Knopf heißt
		// „… Angaben zeigen" und öffnet das Seitenblatt, keinen Dialog.
		// Ein Titel mit drei Exemplaren ist „1 Buch" — die Zeile zählt Titel, nicht Exemplare.
		// Gesucht wie unter Bibliothek → Klassensätze: Bleibt eine Klasse übrig, klappt sie selbst
		// auf; ein Klick schlösse sie wieder.
		await page.getByLabel('Klasse suchen').fill(klasse);
		await expect(
			page.getByRole('button', { name: new RegExp(`(Buch|Bücher)\\s+${klasse}$`) })
		).toHaveAttribute('aria-expanded', 'true');
		const kachel = page.locator('h3').filter({ hasText: TITEL });
		await expect(kachel).toBeVisible();
		await expect(page.getByRole('button', { name: 'Bearbeiten' })).toHaveCount(0);
		const knopf = page.locator('[role="button"]').filter({ has: kachel });
		await expect(knopf).toHaveAccessibleName(/Angaben zeigen$/);
		await knopf.click();
		await expect(page.getByRole('complementary', { name: TITEL })).toBeVisible();
		await expect(page.getByRole('dialog')).toHaveCount(0);
	});

	test('ohne Anmeldung bleiben die Portal-Türen zu', async ({ request }) => {
		for (const pfad of ['/api/portal/klassensaetze']) {
			const res = await request.get(pfad);
			expect(res.status(), pfad).toBe(401);
		}
	});
});
