// Die Selbstprüfung zeigt, was eingerichtet, aber nicht in Betrieb ist.
//
// Warum ein eigener Test und nicht nur die Go-Tests: Die Regeln sind dort vollständig
// geprüft (internal/bereitschaft/bereitschaft_test.go, reine Funktion). Was dort NICHT geprüft
// werden kann, ist der Weg dazwischen — Route, Recht, Abruf, Darstellung. Genau daran
// ist auf diesem Projekt schon einmal eine fertige Funktion gescheitert: Der Code war da
// und getestet, erreichbar war er nicht.
//
// Geprüft wird deshalb am INHALT, nicht am Vorhandensein einer Liste: Der lokale Stack hat
// nachweislich kein Auslagerungsziel für Backups, und genau das muss dastehen. Eine Seite,
// die eine leere Liste zeigt, bestünde sonst jeden Test.
import { test, expect } from '@playwright/test';
import {
	uiLogin,
	apiPut,
	seedBenutzer,
	einstellungsKategorie,
	menuepunkt,
	schalteSicherung
} from './helpers.js';

// Eigene Anmeldeadresse, nicht die von helfer-kiosk.spec.js.
//
// Bis zum 12.08.2026 stand hier `e2e-helfer@test.local` — angelegt wird der aber von
// helfer-kiosk.spec.js, und diese Datei läuft alphabetisch davor. Lokal war das
// unsichtbar (der Benutzer lag von früheren Läufen in der Datenbank), in CI mit frischer
// Datenbank scheiterte die Anmeldung und der Test lief in den 30-Sekunden-Timeout.
const HELFER = 'e2e-bb-helfer@test.local';

// Die fehlende Auslagerung ist nur ein Mangel, wenn die eigene Sicherung eingeschaltet ist
// (Einstellungen → Sicherung, Vorgabe aus); der Test schaltet sie für seine Dauer ein.
test('Betriebsbereitschaft nennt die fehlende Auslagerung samt Abhilfe', async ({ page }) => {
	await uiLogin(page);
	const vorher = await schalteSicherung(page, true);
	try {
		await pruefeAuslagerungsMangel(page);
	} finally {
		await schalteSicherung(page, vorher);
	}
});

// Ohne eingeschaltete Sicherung nennt die Seite die drei Bereiche der Sicherung „abgeschaltet",
// ohne Mangel: Sonst ginge jeden Tag eine Alarm-Mail über eine Entscheidung der Schule hinaus.
test('Betriebsbereitschaft meldet die abgeschaltete Sicherung ohne Mangel', async ({ page }) => {
	await uiLogin(page);
	const vorher = await schalteSicherung(page, false);
	try {
		const antwort = await page.request.get('/api/admin/system/betriebsbereitschaft');
		expect(antwort.ok()).toBeTruthy();
		const { befunde } = await antwort.json();
		for (const bereich of ['Nächtliches Backup', 'Auslagerung der Backups', 'Restore-Probe']) {
			const befund = befunde.find((/** @type {any} */ b) => b.bereich === bereich);
			expect(befund?.stufe, bereich).toBe('ok');
			expect(befund?.befund, bereich).toContain('abgeschaltet');
		}
	} finally {
		await schalteSicherung(page, vorher);
	}
});

/** @param {import('@playwright/test').Page} page */
async function pruefeAuslagerungsMangel(page) {
	// Über das MENÜ, nicht über die URL. Der erste Anlauf navigierte direkt — und war
	// grün, obwohl der Menüeintrag fehlte: Die Seite war nur für den erreichbar, der den
	// Pfad kennt. Ein Bildschirm, den niemand findet, ist so gut wie keiner.
	//
	// Seit 16.08.2026 ist die Selbstprüfung Teil der Einstellungen (Betreiber-
	// Entscheidung: schlankeres Menü), seit 23.08.2026 als Eintrag der Kategorienliste
	// — der Weg der Verwaltungskraft führt über die zugeklappte System-Gruppe, die
	// Einstellungen und die Kategorie.
	await page.getByRole('button', { name: 'System', exact: true }).click();
	await menuepunkt(page, 'Einstellungen').click();
	await expect(page).toHaveURL(/\/einstellungen$/);
	// Gegenprobe zum Helfer unten: Der Satz unter dem Eintrag steht für die Verwaltung da.
	await expect(page.getByText('Eingerichtet, aber nicht in Betrieb?')).toBeVisible();
	await einstellungsKategorie(page, 'Betriebsbereitschaft').click();

	// Der Bereich, von dem wir wissen, dass er hier offen ist.
	const auslagerung = page.locator('div', { hasText: 'Auslagerung der Backups' }).last();
	await expect(auslagerung).toBeVisible();

	// Nicht nur „ein Mangel", sondern die Handhabe: Ohne sie landet die Meldung auf einem
	// Zettel statt in der .env.
	await expect(
		page.getByText('S3_ENDPOINT', { exact: false }),
		'die Abhilfe muss die zu setzenden Variablen nennen'
	).toBeVisible();

	// Gegenprobe: Die Seite zeigt auch das, was IN Ordnung ist. Ohne diese Zusage könnte
	// sie schlicht alles als Mangel melden und wäre trotzdem grün.
	await expect(page.getByText('Anmeldung', { exact: false }).first()).toBeVisible();

	// Und sie sagt, wie viel offen ist — die Zahl ist das, was man beim Öffnen sucht.
	await expect(page.getByText(/Punkt(e)? offen/)).toBeVisible();
}

// Der Klick landet in der Datenbank, die Seite zeigt ihn nach dem Neuladen, und derselbe Knopf nimmt
// ihn zurück. Dass die Alarm-Mail den Punkt dann nicht mehr nennt, prüft der Go-Test am Wächter
// (internal/api/system/betriebsbereitschaft_ignorieren_pg_test.go).
test('Ein ignorierter Punkt bleibt stehen, zählt nicht als offen und lässt sich zurückholen', async ({
	page
}) => {
	const bereich = 'Auslagerung der Backups';
	const oeffne = async () => {
		await page.goto('/einstellungen');
		await einstellungsKategorie(page, 'Betriebsbereitschaft').click();
	};
	const ignorieren = page.getByRole('button', { name: `${bereich}: Ignorieren`, exact: true });
	const zurueck = page.getByRole('button', {
		name: `${bereich}: Nicht mehr ignorieren`,
		exact: true
	});
	const abhilfe = page.getByText('S3_ENDPOINT', { exact: false });

	await uiLogin(page);
	const vorher = await schalteSicherung(page, true);
	try {
		await oeffne();
		await expect(abhilfe).toBeVisible();
		await ignorieren.click();
		await expect(zurueck).toBeVisible();
		await expect(page.getByText(/offen, 1 ignoriert$/)).toBeVisible();

		await oeffne();
		await expect(page.getByText(bereich, { exact: true })).toBeVisible();
		await expect(page.getByText(/^Ignoriert seit \d\d\.\d\d\.\d{4}/)).toBeVisible();
		await expect(abhilfe).toHaveCount(0);

		await zurueck.click();
		await expect(ignorieren).toBeVisible();
		await expect(abhilfe).toBeVisible();
	} finally {
		await apiPut(page, '/api/admin/system/betriebsbereitschaft/ignoriert', {
			bereich,
			stufe: 'kritisch',
			ignoriert: false
		});
		await schalteSicherung(page, vorher);
	}
});

test('Fehler im Log nennt den Stand des Zählers am Server', async ({ page }) => {
	await uiLogin(page);
	await page.getByRole('button', { name: 'System', exact: true }).click();
	await menuepunkt(page, 'Einstellungen').click();
	await einstellungsKategorie(page, 'Fehler im Log').click();

	// Der Server zählt die Zeilen der Stufe ERROR in seinem Log. „Nicht erhoben" hieße, der
	// Zähler hängt nicht am Server; Fehler fielen dann nur im Log auf. Ob es Meldungen gibt,
	// hängt an den Läufen davor; der Befund des Servers nennt in beiden Fällen den Zeitraum. Der
	// Satz unter der Überschrift nennt ihn auch, deshalb wird am Wort „Fehlermeldung" geprüft.
	await expect(page.getByText(/Fehlermeldung(en)? in den letzten 24 Stunden/)).toBeVisible();
	await expect(page.getByText('Nicht erhoben', { exact: false })).toHaveCount(0);
});

test('Betriebsbereitschaft hängt am Verwaltungsrecht', async ({ page }) => {
	// Ein Helfer an der Theke darf sie nicht sehen. Die Meldungen nennen Zustände der
	// Anlage — Beispiel-Geheimnisse, mock-Anmeldung, fehlende Auslagerung —, und das ist
	// eine Auskunft über die Angriffsfläche, nicht über die Bibliothek.
	seedBenutzer(HELFER, 'helfer');
	await uiLogin(page, HELFER);

	const antwort = await page.request.get('/api/admin/system/betriebsbereitschaft');
	expect(
		antwort.status(),
		'ohne view_system_status darf der Endpunkt keine Auskunft geben'
	).toBeGreaterThanOrEqual(400);

	// Die Meldungen im Log nennen Pfade, Adressen und Ursachen aus dem Betrieb; dasselbe Recht.
	const fehlerImLog = await page.request.get('/api/admin/system/fehler-im-log');
	expect(
		fehlerImLog.status(),
		'ohne view_system_status darf auch das Log keine Auskunft geben'
	).toBeGreaterThanOrEqual(400);

	// Und der Bildschirm selbst bleibt zu.
	//
	// Geprüft wird der Satz unter dem Eintrag der Kategorienliste, nicht ein Befund. Der erste
	// Anlauf sah nach „Auslagerung der Backups" — und war grün, ohne irgendetwas zu belegen: Die
	// Befunde bleiben für einen Helfer ohnehin aus, weil der Endpunkt oben sperrt. Der Satz
	// dagegen steht fest im Markup; dass die Verwaltung ihn sieht, prüft pruefeAuslagerungsMangel.
	//
	// Die Selbstprüfung ist eine Kategorie der EINSTELLUNGEN; deren Menüeintrag speist
	// bildschirmGesperrt(). Eine eigene /betriebsbereitschaft-Route existiert nicht mehr —
	// der frühere URL-Schleichweg ist damit strukturell weg, geprüft wird der Weg über
	// die Einstellungs-URL.
	await page.goto('/einstellungen');
	await expect(
		page.getByText('Eingerichtet, aber nicht in Betrieb?'),
		'ein Helfer darf den Bildschirm gar nicht erst zu sehen bekommen'
	).toHaveCount(0);
	await expect(
		page.getByText('Was ist im Betrieb schiefgegangen?'),
		'die Kategorie „Fehler im Log" bleibt ihm ebenso verschlossen'
	).toHaveCount(0);
});
