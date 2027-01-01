// Gate gegen Barrieren, die nur VERHALTEN zeigt — axe sieht sie nicht:
//   1. Ein Dialog nimmt den Fokus, hält ihn (Tab kreist), und gibt ihn beim Schließen an
//      den Auslöser zurück (WCAG 2.4.3, 2.1.2). Gemessen am 08.09.2026: EIN Tab verließ
//      den Dialog; 22 von 24 Dialogen hängen an Dialog.svelte, der Fix sitzt dort.
//   2. Tabellen tragen eine Beschriftung und ihre Kopfzellen einen scope (1.3.1) — im
//      Bauteil ui/Tabelle, nicht in 147 einzelnen <th>.
//   3. Wer im System „Bewegung reduzieren" wählt, bekommt keine Animation (2.3.3) —
//      eine Regel in app.css für alle 107 Animationen.
//
// Dieses Gate wurde vor dem ersten Fix ROT gesehen (09.09.2026).
import { test, expect } from '@playwright/test';
import { uiLogin, gehZu, seedSQL, uniqueSuffix, imFenster } from './helpers.js';

/** Liegt der Fokus innerhalb des Dialogs? */
const fokusImDialog = (/** @type {import('@playwright/test').Page} */ page) =>
	page.evaluate(() => {
		const dialog = document.querySelector('[role="dialog"]');
		return !!dialog && dialog.contains(document.activeElement);
	});

test('Dialog: Fokus wandert hinein, kreist darin und kehrt zum Auslöser zurück', async ({
	page
}) => {
	await uiLogin(page);
	await gehZu(page, '/berechtigungen');
	const ausloeser = page.getByRole('button', { name: 'Benutzer anlegen', exact: true });
	await ausloeser.click();
	await expect(page.getByRole('dialog')).toBeVisible();

	await expect(page.locator('#vorname'), 'Fokus nach dem Öffnen im ersten Feld').toBeFocused();
	for (let i = 0; i < 25; i++) {
		await page.keyboard.press('Tab');
		expect(await fokusImDialog(page), `Fokus nach ${i + 1}× Tab`).toBe(true);
	}
	for (let i = 0; i < 5; i++) {
		await page.keyboard.press('Shift+Tab');
		expect(await fokusImDialog(page), `Fokus nach ${i + 1}× Shift+Tab`).toBe(true);
	}

	await page.keyboard.press('Escape');
	await expect(page.getByRole('dialog')).toHaveCount(0);
	await expect(ausloeser, 'Fokus kehrt zum Auslöser zurück').toBeFocused();
});

// Ein Kreuz hat nur ein Fenster ohne „Abbrechen“, hier die Kamera. Beim Öffnen bekommt es den Fokus
// (erstes Element), die Blase aber nur von der Tastatur: Nach einem Mausklick hat das Kreuz keinen
// sichtbaren Fokus, eine Blase stünde ohne Anlass da.
test('Dialog: Das Kreuz zeigt seine Blase nur, wenn die Tastatur den Dialog geöffnet hat', async ({
	page
}) => {
	await uiLogin(page);
	await gehZu(page, '/medienkatalog');
	await page.getByRole('tab', { name: 'Titel-Verwaltung' }).click();
	await page.getByRole('button', { name: 'Titel anlegen' }).first().click();
	const ausloeser = page.getByRole('button', { name: 'ISBN scannen' });
	const kreuz = page
		.getByRole('dialog', { name: 'ISBN scannen' })
		.getByRole('button', { name: 'Schließen', exact: true });
	const blase = page.locator('[data-tooltip-blase]');

	await ausloeser.click();
	await expect(kreuz, 'mit der Maus geöffnet').toBeFocused();
	await expect(blase, 'mit der Maus geöffnet').toBeHidden();

	await page.keyboard.press('Escape');
	await expect(ausloeser).toBeFocused();
	await page.keyboard.press('Enter');
	await expect(kreuz, 'mit der Tastatur geöffnet').toBeFocused();
	await expect(blase, 'mit der Tastatur geöffnet').toHaveText('Schließen');
});

// Ein Dialog, der höher ist als das Fenster, rollt seinen Inhalt, und der Titel bleibt stehen
// (M3, Dialogs, Scrolling). Ohne das stand „Benutzer anlegen“ bei 600 px mit Titel und ersten
// Feldern über dem Fenster, und nichts brachte sie zurück.
test.describe('Dialog höher als das Fenster', () => {
	test.use({ viewport: { width: 1280, height: 600 } });

	test('rollt den Inhalt; Titel und Speichern bleiben erreichbar', async ({ page }) => {
		await uiLogin(page);
		await gehZu(page, '/berechtigungen');
		await page.getByRole('button', { name: 'Benutzer anlegen', exact: true }).click();
		const dialog = page.getByRole('dialog');
		const titel = dialog.getByRole('heading', { name: 'Benutzer anlegen' });
		const speichern = dialog.getByRole('button', { name: 'Speichern' });

		await expect(titel).toBeVisible();
		expect(await imFenster(titel), 'Titel nach dem Öffnen').toBe(true);
		await speichern.scrollIntoViewIfNeeded();
		expect(await imFenster(speichern), 'Speichern nach dem Rollen').toBe(true);
		expect(await imFenster(titel), 'Titel nach dem Rollen').toBe(true);
	});

	// Ohne Bereich sendet der Dialog nicht. Die Meldung steht an den Kästchen und kommt ins
	// Fenster, auch wenn „Speichern“ ganz unten geklickt wurde (M3, Dialogs: „Errors about the
	// dialog fields should always appear inline where they occur“).
	test('ohne Bereich: Meldung unter den Kästchen im Fenster, nichts gesendet', async ({ page }) => {
		await uiLogin(page);
		await gehZu(page, '/berechtigungen');
		await page.getByRole('button', { name: 'Benutzer anlegen', exact: true }).click();
		const dialog = page.getByRole('dialog');
		await dialog.locator('#vorname').fill('Probe');
		await dialog.locator('#nachname').fill('Bereich');
		await dialog.locator('#email').fill(`probe-bereich-${uniqueSuffix()}@schule.example`);
		for (const name of [
			'Bibliotheksbücher',
			'Lernmittel bis Jahrgang 10',
			'Lernmittel der Oberstufe'
		]) {
			await dialog.getByRole('checkbox', { name }).uncheck();
		}
		/** @type {string[]} */
		const gesendet = [];
		page.on('request', (r) => {
			if (r.method() !== 'GET' && new URL(r.url()).pathname.startsWith('/api/benutzer')) {
				gesendet.push(`${r.method()} ${r.url()}`);
			}
		});
		const speichern = dialog.getByRole('button', { name: 'Speichern' });
		await speichern.scrollIntoViewIfNeeded();
		await speichern.click();

		const meldung = dialog.getByRole('alert');
		await expect(meldung).toHaveText('Mindestens einen Bereich wählen');
		await expect(dialog.getByRole('checkbox', { name: 'Bibliotheksbücher' })).toBeFocused();
		expect(await imFenster(meldung), 'Meldung nach dem Klick').toBe(true);
		expect(gesendet, 'ohne Bereich geht nichts an den Server').toEqual([]);
	});

	// Lehnt der Server eine Angabe ab, steht sein Satz an ihrem Feld, im Fenster, und der Fokus ist
	// dort. Ein Band über dem Formular läge nach dem Klick oberhalb des Fensters. Die E-Mail ohne
	// Punkt und der Name aus Leerzeichen kommen am Browser vorbei; erst der Server lehnt sie ab.
	for (const fall of [
		{
			name: 'vergebene E-Mail',
			feld: 'email',
			wert: 'admin@schule.example',
			satz: 'Ein Konto mit dieser E-Mail-Adresse gibt es bereits'
		},
		{
			name: 'E-Mail ohne Punkt hinter dem @',
			feld: 'email',
			wert: 'probe@schule',
			satz: '„probe@schule“ ist keine E-Mail-Adresse'
		},
		{
			name: 'Vorname nur aus Leerzeichen',
			feld: 'vorname',
			wert: '   ',
			satz: 'Bitte einen Vornamen eintragen'
		}
	]) {
		test(`${fall.name}: Satz unter dem Feld im Fenster, Fokus dort`, async ({ page }) => {
			await uiLogin(page);
			await gehZu(page, '/berechtigungen');
			await page.getByRole('button', { name: 'Benutzer anlegen', exact: true }).click();
			const dialog = page.getByRole('dialog', { name: 'Benutzer anlegen' });
			const eingaben = {
				vorname: 'Probe',
				nachname: 'Abgelehnt',
				email: 'probe-neu@schule.example'
			};
			for (const [id, wert] of Object.entries({ ...eingaben, [fall.feld]: fall.wert })) {
				await dialog.locator(`#${id}`).fill(wert);
			}
			const speichern = dialog.getByRole('button', { name: 'Speichern' });
			await speichern.scrollIntoViewIfNeeded();
			await speichern.click();

			const feld = dialog.locator(`#${fall.feld}`);
			await expect(feld).toHaveAttribute('aria-invalid', 'true');
			await expect(feld).toBeFocused();
			const satz = dialog.getByText(fall.satz);
			await expect(satz).toBeVisible();
			expect(await imFenster(satz), 'Satz nach dem Klick').toBe(true);
		});
	}

	// Was kein Feld betrifft, meldet ein eigener Basic Dialog über dem Formular; das Formular bleibt
	// mit den Eingaben (M3, Dialogs: „General errors … should appear in a basic dialog“).
	test('Ablehnung ohne Feld: Dialog „Nicht gespeichert“, das Formular bleibt', async ({ page }) => {
		await uiLogin(page);
		await gehZu(page, '/berechtigungen');
		await page.getByRole('button', { name: 'Benutzer anlegen', exact: true }).click();
		const dialog = page.getByRole('dialog', { name: 'Benutzer anlegen' });
		await dialog.locator('#vorname').fill('Probe');
		await dialog.locator('#nachname').fill('Allgemein');
		const adresse = `probe-allgemein-${uniqueSuffix()}@schule.example`;
		await dialog.locator('#email').fill(adresse);
		await page.route('**/api/benutzer', (r) =>
			r.request().method() === 'POST'
				? r.fulfill({ status: 409, json: { error: 'Probe: Ablehnung ohne Feld' } })
				: r.continue()
		);
		const speichern = dialog.getByRole('button', { name: 'Speichern' });
		await speichern.scrollIntoViewIfNeeded();
		await speichern.click();

		const meldung = page.getByRole('dialog', { name: 'Nicht gespeichert' });
		await expect(meldung).toContainText('Probe: Ablehnung ohne Feld');
		expect(await imFenster(meldung), 'Meldung nach dem Klick').toBe(true);
		await meldung.getByRole('button', { name: 'Abbrechen' }).click();
		await expect(meldung).toBeHidden();
		await expect(dialog.locator('#email')).toHaveValue(adresse);
	});
});

test('Tabellen: Beschriftung an der Tabelle, scope an jeder Kopfzelle', async ({ page }) => {
	// Leserdatei und Mahnwesen zeigen ohne Zeile keine Tabelle: Der Test legt einen Leser mit einem
	// überfälligen Buch selbst an, sonst hinge er an den Resten früherer Tests.
	const s = uniqueSuffix();
	seedSQL(`
		WITH t AS (INSERT INTO buecher_titel (titel) VALUES ('E2E-Tabelle ${s}') RETURNING id),
		ex AS (INSERT INTO buecher_exemplare (titel_id, barcode_id) SELECT id, 'B-TAB-${s}' FROM t RETURNING id),
		l AS (INSERT INTO schueler (barcode_id, vorname, nachname, klasse, abgaenger_jahr)
		      VALUES ('S-TAB-${s}', 'Tabelle', 'Probe-${s}', '07T', 2031) RETURNING id)
		INSERT INTO ausleihen (exemplar_id, schueler_id, rueckgabe_frist)
		SELECT ex.id, l.id, CURRENT_DATE - 30 FROM ex, l;
	`);
	try {
		await uiLogin(page);
		/** @type {string[]} */
		const befunde = [];
		for (const [name, pfad] of [
			['Leserdatei', '/schuelerdatei'],
			['Mahnwesen', '/mahnwesen'],
			// Nicht der Medienkatalog: Der ist ein Kachelraster ohne Tabelle.
			['Benutzer & Rechte', '/berechtigungen']
		]) {
			await gehZu(page, pfad);
			await page.locator('table').first().waitFor();
			const fund = await page.evaluate(() => {
				const tabellen = [...document.querySelectorAll('table')];
				const ohneName = tabellen.filter(
					(t) =>
						!t.querySelector('caption') &&
						!t.getAttribute('aria-label') &&
						!t.getAttribute('aria-labelledby')
				).length;
				const ohneScope = [...document.querySelectorAll('table th')].filter(
					(th) => !th.getAttribute('scope')
				).length;
				return { tabellen: tabellen.length, ohneName, ohneScope };
			});
			if (fund.ohneName)
				befunde.push(`${name}: ${fund.ohneName}/${fund.tabellen} Tabellen ohne Beschriftung`);
			if (fund.ohneScope) befunde.push(`${name}: ${fund.ohneScope} <th> ohne scope`);
		}
		expect(befunde).toEqual([]);
	} finally {
		seedSQL(`
			DELETE FROM ausleihen WHERE exemplar_id IN (SELECT id FROM buecher_exemplare WHERE barcode_id = 'B-TAB-${s}');
			DELETE FROM buecher_exemplare WHERE barcode_id = 'B-TAB-${s}';
			DELETE FROM buecher_titel WHERE titel = 'E2E-Tabelle ${s}';
			DELETE FROM leser WHERE barcode_id = 'S-TAB-${s}';
		`);
	}
});

test('Bewegung reduzieren: keine Animation, wenn das System es verlangt', async ({ page }) => {
	await page.emulateMedia({ reducedMotion: 'reduce' });
	await uiLogin(page);
	await gehZu(page, '/kiosk');
	const el = page.locator('.animate-fade-in').first();
	await el.waitFor();
	const dauer = await el.evaluate((n) => getComputedStyle(n).animationDuration);
	// Nicht „animation: none" verlangen — 0s genügt und lässt Endzustände stehen.
	expect(dauer, 'animationDuration bei prefers-reduced-motion').toBe('0s');
});
