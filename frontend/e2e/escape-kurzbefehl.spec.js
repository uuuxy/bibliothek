import { test, expect } from '@playwright/test';
import {
	uiLogin,
	seedBenutzer,
	seedSQL,
	uniqueSuffix,
	menuepunkt,
	gehZu,
	oeffneBestellberichte
} from './helpers.js';

// Escape bringt von überall zurück an die Theke. Der Kurzbefehl galt bedingungslos —
// und machte damit die Berichte unbenutzbar: Die Ansicht besteht aus Monats-, Jahres- und
// Datumsfeldern, und Escape ist dort die normale Art, ein aufgeklapptes Auswahlfenster
// zuzumachen. Statt des Auswahlfensters schloss sich die ganze Ansicht; für den Benutzer
// sprang das Programm grundlos in die Ausleihe.
//
// Betroffen war nicht nur diese eine Ansicht, sondern jedes Feld der Anwendung. Die
// Berichte fielen nur zuerst auf, weil sie fast nur aus solchen Feldern bestehen.
test('Escape in einem Eingabefeld verlässt die Ansicht nicht', async ({ page }) => {
	await uiLogin(page);
	await oeffneBestellberichte(page);
	await expect(page.getByText('Bestellbericht erstellen')).toBeVisible();

	// So bedient man ein Monatsfeld: anklicken, Auswahlfenster mit Escape schließen.
	await page.locator('#monat').click();
	await page.keyboard.press('Escape');

	await expect(page.getByText('Bestellbericht erstellen')).toBeVisible();

	// Auch im Auswahlfeld des Jahresberichts.
	await page.getByRole('radio', { name: /Jahresbericht/ }).check();
	await page.locator('#jahr').click();
	await page.keyboard.press('Escape');
	await expect(page.getByText('Bestellbericht erstellen')).toBeVisible();
});

// Die Gegenrichtung: Ohne Fokus in einem Feld muss der Kurzbefehl weiter funktionieren —
// sonst wäre der Fehler nur gegen den Verlust der Funktion eingetauscht.
test('Escape außerhalb von Eingabefeldern führt weiter zur Ausleihe', async ({ page }) => {
	await uiLogin(page);
	await menuepunkt(page, 'Bestellungen').click();
	await expect(page.getByRole('tab', { name: 'Bestellhistorie', exact: true })).toBeVisible();

	await page.locator('body').click({ position: { x: 5, y: 5 } });
	await page.keyboard.press('Escape');

	await expect(page.locator('#omnibox-input')).toBeVisible();
});

// Wer die Theke nicht hat, bleibt, wo er ist. Der Wechsel dorthin und zurück baute „Mein Portal“ neu
// auf: Der offene Reiter war weg, und was in seinen Feldern stand.
test('Escape lässt eine Lehrkraft in ihrem Reiter', async ({ page }) => {
	const email = 'e2e-escape-kollegium@test.local';
	seedBenutzer(email, 'kollegium');
	await uiLogin(page, email);
	const reiter = page.getByRole('tab', { name: 'Schulbücher' });
	await reiter.click();
	await expect(reiter).toHaveAttribute('aria-selected', 'true');

	await page.locator('body').click({ position: { x: 5, y: 5 } });
	await page.keyboard.press('Escape');
	// Ein Seitenwechsel käme mit dem nächsten Bild; erst danach zählt, dass er ausblieb.
	await page.evaluate(
		() => new Promise((fertig) => requestAnimationFrame(() => requestAnimationFrame(fertig)))
	);

	await expect(reiter).toHaveAttribute('aria-selected', 'true');
	await expect(page).toHaveURL(/\/kollegium-portal$/);
});

// Nur Escape führt zur Ausleihe. Eine andere Taste außerhalb eines Feldes, etwa ein Zeichen des
// Handscanners, bleibt auf der Seite.
test('Eine andere Taste außerhalb von Eingabefeldern bleibt auf der Seite', async ({ page }) => {
	await uiLogin(page);
	await menuepunkt(page, 'Bestellungen').click();
	const reiter = page.getByRole('tab', { name: 'Bestellhistorie', exact: true });
	await expect(reiter).toBeVisible();

	await page.locator('body').click({ position: { x: 5, y: 5 } });
	await page.keyboard.press('a');
	// Ein Seitenwechsel käme mit dem nächsten Bild; erst danach zählt, dass er ausblieb.
	await page.evaluate(
		() => new Promise((fertig) => requestAnimationFrame(() => requestAnimationFrame(fertig)))
	);

	await expect(reiter).toBeVisible();
	await expect(page.locator('#omnibox-input')).toHaveCount(0);
});

// Der zweite Teil derselben Fehlerklasse: Ein aufgeklapptes Menü ist kein Eingabefeld,
// sein Auslöser ist ein Knopf. Die Feld-Ausnahme greift hier also nicht — das Menü muss
// den Tastendruck selbst als verarbeitet melden. Tat es keins, schloss Escape das Menü
// UND warf den Benutzer aus dem Schülerprofil in die Ausleihe.
test('Escape in einem offenen Menü schliesst nur das Menü', async ({ page }) => {
	const s = uniqueSuffix();
	seedSQL(`
		INSERT INTO schueler (barcode_id, vorname, nachname, klasse, abgaenger_jahr, ist_abgaenger)
		VALUES ('E2E-ESC-${s}', 'Escmenue${s}', 'Testschueler', '9a',
		        EXTRACT(YEAR FROM CURRENT_DATE)::int + 3, false);
	`);

	await uiLogin(page);
	await menuepunkt(page, 'Leserdatei').click();
	// Ueber den zugaenglichen Namen statt ueber den Platzhalter: Der Platzhaltertext ist
	// Beschriftung und aendert sich (am 10.08.2026 beim Zusammenlegen der Suchfelder auf
	// components/ui/Suchfeld.svelte). Der aria-label sagt, WAS das Feld ist.
	await page.getByRole('searchbox', { name: 'Leser suchen' }).fill(`Escmenue${s}`);
	await page.getByText(`Escmenue${s} Testschueler`).first().click();
	await expect(page.getByRole('heading', { name: new RegExp(`Escmenue${s}`) })).toBeVisible();

	await page.getByRole('button', { name: 'Ausweisseiten wählen' }).click();
	await page.keyboard.press('Escape');

	// Das Profil steht noch — nur das Menü ist zu.
	await expect(page.getByRole('heading', { name: new RegExp(`Escmenue${s}`) })).toBeVisible();
});

// Was offen über der Ansicht liegt, nimmt die Taste für sich: Escape schließt nur die Galerie der
// Vorlagen, und der Designer bleibt. Der Router hört als Erster auf das Fenster; ein preventDefault
// in der Galerie käme danach (escapeSchliesst).
test('Escape schließt die Vorlagen-Galerie, der Designer bleibt offen', async ({ page }) => {
	await uiLogin(page);
	await gehZu(page, '/druck-center');
	await page.getByRole('tab', { name: 'Ausweis-Design' }).click();
	const knopf = page.getByRole('button', { name: /Vorlage wählen/ });
	await knopf.click();
	const galerie = page.getByRole('dialog', { name: 'Design-Vorlagen' });
	await expect(galerie).toBeVisible();

	await page.keyboard.press('Escape');

	await expect(galerie).toHaveCount(0);
	// Ein Seitenwechsel käme mit dem nächsten Bild; erst danach zählt, dass er ausblieb.
	await page.evaluate(
		() => new Promise((fertig) => requestAnimationFrame(() => requestAnimationFrame(fertig)))
	);
	await expect(knopf).toBeVisible();
	await expect(page).toHaveURL(/\/druck-center$/);
});
