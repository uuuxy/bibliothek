// Die Blätter, die bis a4 kein Bild hatten. Läuft als Letztes: Er verändert Plan, Klassen und Katalog.
import { seite, ruhe, browser, geh, reiter, knopf, karte, strecke, tu, querySQL, seedSQL, BASIS } from './k.mjs';
import { R } from './h.mjs';
const { apiPut } = await import(R + '/e2e/helpers.js');
const nur = process.argv[2]; const t = async (n, f) => { if (!nur || nur === n) await tu(n, f); };
const S1 = { b: 1180, h: 660, scale: 1.5 }, K = { b: 1180, h: 900, scale: 2 };
const frei = async (p) => p.context().close();
const meldung = async (p) => (await p.locator('div.fixed [role=status], div.fixed [role=alert]').allInnerTexts()).join(' | ').replace(/\s+/g, ' ').slice(0, 220);
const verwaltung = async (p, titel) => { await geh(p, '/medienkatalog'); await reiter(p, 'Titel-Verwaltung'); await p.getByRole('button', { name: titel, exact: true }).first().click(); await ruhe(p, 1200); };
await t('titelzusammen', async () => {
	seedSQL("INSERT INTO buecher_titel (titel, autor, signatur, ist_lernmittel) SELECT 'Wald im Winter', 'Beispiel, Anna', 'Nat / Bei', false WHERE NOT EXISTS (SELECT 1 FROM buecher_titel WHERE titel = 'Wald im Winter')");
	seedSQL("INSERT INTO buecher_exemplare (titel_id, barcode_id, ist_ausleihbar) SELECT id, 'B-61001', true FROM buecher_titel WHERE titel = 'Wald im Winter' AND NOT EXISTS (SELECT 1 FROM buecher_exemplare WHERE barcode_id = 'B-61001')");
	const p = await seite('leitung@schule.example', S1); await verwaltung(p, 'Wald im Winter'); await knopf(p, 'Zusammenführen', 900); const d = p.getByRole('dialog'); const s = strecke(p, 'titelzusammen');
	const f = d.getByRole('searchbox').or(d.getByRole('textbox')).first(); await s.stand(1, f, 'Anderen Titel suchen'); await f.fill('Der Wald'); await ruhe(p, 1200); const z = d.getByRole('button', { name: /Der Wald im Winter/ }).first(); await s.stand(1, z, 'Anklicken', 'oben'); await z.click(); await ruhe(p, 1200);
	await s.stand(2, d.getByText('Danach:').locator('xpath=ancestor::p[1]'), '„Danach“ lesen', 'oben'); const b = d.getByRole('button', { name: 'Zusammenführen', exact: true }); await s.stand(3, b, 'Zusammenführen', 'oben'); await b.click(); await ruhe(p, 1500); console.log('  Meldung:', await meldung(p)); await s.ende('Aus zwei Einträgen ist einer geworden.'); await frei(p);
});
await t('titelloeschen', async () => {
	seedSQL("INSERT INTO buecher_titel (titel, autor, signatur, ist_lernmittel) SELECT 'Altes Lexikon', 'Vorlage, Udo', 'Nat / Vor', false WHERE NOT EXISTS (SELECT 1 FROM buecher_titel WHERE titel = 'Altes Lexikon')");
	seedSQL("INSERT INTO buecher_exemplare (titel_id, barcode_id, ist_ausleihbar) SELECT id, 'B-6101' || g, true FROM buecher_titel, generate_series(1, 2) g WHERE titel = 'Altes Lexikon' AND NOT EXISTS (SELECT 1 FROM buecher_exemplare WHERE barcode_id = 'B-61011')");
	const p = await seite('leitung@schule.example', S1); await geh(p, '/medienkatalog'); await p.getByRole('button', { name: 'Altes Lexikon', exact: true }).first().click(); await ruhe(p, 1000); const s = strecke(p, 'titelloeschen'); const k = p.getByRole('button', { name: 'Titel löschen' }); await s.stand(1, k, 'Titel löschen'); await k.click(); await ruhe(p, 900);
	const d = p.getByRole('dialog').or(p.getByRole('alertdialog')).first(); console.log('  Fenster:', (await d.innerText()).replace(/\s+/g, ' ').slice(0, 200)); await s.stand(2, d.getByText('Alter Bestand', { exact: true }), 'Grund wählen', 'oben'); const b = d.getByRole('button', { name: 'Löschen', exact: true }); await s.stand(3, b, 'Löschen', 'oben'); await b.click(); await ruhe(p, 1500); console.log('  Meldung:', await meldung(p)); await s.ende('Der Titel ist gelöscht.'); await frei(p);
});
await t('lmfaktion', async () => {
	const p = await seite('admin@schule.example', { b: 1180, h: 660, scale: 1.5 }); await geh(p, '/einstellungen'); await p.getByRole('navigation', { name: /Kategorien|Einstellungen/ }).getByRole('button', { name: /^LMF-Aktionen/ }).click(); await ruhe(p, 900); const s = strecke(p, 'lmfaktion');
	const k = p.getByRole('combobox', { name: 'Klasse' }); await s.stand(1, k, 'Klasse wählen'); await k.click(); await ruhe(p, 400); await p.getByRole('option', { name: '07A' }).click(); await ruhe(p, 400); const f = p.getByRole('textbox', { name: /Neues Rückgabedatum/ }); await f.fill('31.07.2027'); await p.evaluate(() => document.activeElement?.blur()); await ruhe(p, 300); await s.stand(1, f, 'Datum eintragen');
	const b = p.getByRole('button', { name: 'Klassen-LMF global verlängern' }); await s.stand(2, b, 'Verlängern', 'oben'); await b.click(); await ruhe(p, 900); const d = p.getByRole('dialog').or(p.getByRole('alertdialog')).first(); console.log('  Rückfrage:', (await d.innerText().catch(() => 'keine')).replace(/\s+/g, ' ').slice(0, 200)); const j = d.getByRole('button').last(); await s.stand(2, j, 'Bestätigen', 'oben'); await j.click(); await ruhe(p, 1500); console.log('  Meldung:', await meldung(p)); await s.ende('Alle Schulbücher der Klasse haben das neue Datum.'); await frei(p);
});
await t('planspeichern', async () => {
	const p = await seite('leitung@schule.example', S1); await geh(p, '/schuljahr', 1500); const s = strecke(p, 'planspeichern'); const k = p.getByRole('button', { name: 'Plan speichern' }); await s.stand(1, k, 'Plan speichern'); await k.click(); await ruhe(p, 1800); console.log('  Meldung:', await meldung(p));
	const v = p.getByRole('button', { name: 'Veröffentlichen', exact: true }).first(); await s.stand(2, v, 'Veröffentlichen'); await ruhe(p, 6000); await v.click(); await ruhe(p, 900); const d = p.getByRole('dialog').or(p.getByRole('alertdialog')).first(); console.log('  Rückfrage:', (await d.innerText()).replace(/\s+/g, ' ').slice(0, 260)); const j = d.getByRole('button').last(); await s.stand(2, j, 'Bestätigen', 'oben'); await j.click(); await ruhe(p, 1800); console.log('  Meldung:', await meldung(p)); await s.ende('Das Kollegium sieht den Plan.'); await frei(p);
});
await t('portalplan', async () => { const p = await seite('lehrkraft@schule.example', { b: 1180, h: 700, scale: 2 }); await geh(p, '/kollegium-portal'); await reiter(p, 'LMF-Plan'); await ruhe(p, 600); await karte(p, 'portalplan', { bis: p.locator('#hauptinhalt tbody tr').last() }); await frei(p); });
await t('portalklassen', async () => { const p = await seite('lehrkraft@schule.example', { b: 1180, h: 900, scale: 2 }); await geh(p, '/kollegium-portal'); await reiter(p, 'Klassensätze'); const k = p.getByRole('button', { name: /07A/ }).first(); await k.click(); await ruhe(p, 900); await karte(p, 'portalklassen', { bis: p.getByTestId('klassensatz-aus-ausleihen').first(), ueber: { Klasse: k, Buch: p.locator('img[src*="muster-mathe7"]').first() } }); await frei(p); });
await t('abgaenger', async () => {
	const zeile = (i, v, n, k, b, u) => ({ id: `a0000000-0000-4000-8000-00000000000${i}`, vorname: v, nachname: n, klasse: k, barcode_id: `S-1010${i}`, offene_buecher: b, ueberfaellig: u, ist_gesperrt: false });
	const p = await seite('mitarbeit@schule.example', { b: 1180, h: 620, scale: 2 }); await p.route('**/api/abgaenger', (r) => r.fulfill({ json: { fenster: { offen: true, von: '01.05.', bis: '31.07.' }, abgaenger: [zeile(1, 'Rosa', 'Rose', '10R1', 3, 1), zeile(2, 'Otto', 'Ginster', '10R1', 1, 0), zeile(3, 'Vera', 'Veilchen', '09H1', 2, 0), zeile(4, 'Karl', 'Klee', '13', 1, 0)] } }));
	await geh(p, '/abgaenger', 1200); await karte(p, 'abgaenger', { bis: p.locator('#hauptinhalt tbody tr').last(), ueber: { 'Abgänger suchen': p.locator('#hauptinhalt').locator('div:has(> input[type=search])').first(), 'Alle Klassen': p.locator('#grad-klasse'), Zeile: p.locator('#hauptinhalt tbody tr').nth(1) } });
	await karte(p, 'kontoauszuege', { bis: p.locator('#hauptinhalt tbody tr').last() }); await frei(p);
});
await t('haendler', async () => {
	const id = querySQL("SELECT id FROM bestellungen_verlauf WHERE bestaetigungs_token_hash IS NOT NULL AND mittel = 'land' AND bestaetigt_am IS NULL ORDER BY bestelldatum LIMIT 1"); const adm = await seite('admin@schule.example'); const a = await apiPut(adm, `/api/bestellungen/${id}/bestaetigungs-link`, {}); const link = (await a.json()).link ?? ''; console.log('  Link:', a.status(), link.replace(/[^/]+$/, '…')); await frei(adm);
	const c = await browser.newContext({ baseURL: BASIS, viewport: { width: 1000, height: 960 }, locale: 'de-DE', deviceScaleFactor: 2 }); const p = await c.newPage(); p.setDefaultTimeout(7000); await p.goto(new URL(link).pathname); await ruhe(p, 1200); const raum = p.locator('main').or(p.locator('body')).first();
	await karte(p, 'haendler', { raum, rand: 40, ueber: { 'Bestellung jetzt bestätigen': p.getByRole('button', { name: /bestätigen/ }).last() } }); await c.close();
});
// Der Plan steht (planspeichern); danach kommen zwei Klassen dazu: 06A fehlt ihm, 12A lässt die Regel aus.
const sechs = `INSERT INTO leser (barcode_id, vorname, nachname, klasse, art, geburtsdatum, abgaenger_jahr) SELECT 'S-1020' || lpad(g::text, 2, '0'), (ARRAY['Ava','Bo','Cora','Dan','Ella','Fritz','Gina','Hugo','Ines','Jan'])[1 + g % 10], (ARRAY['Aster','Binse','Distel','Efeu','Farn','Ginster'])[1 + g % 6], '06A', 'schueler', '2015-01-01'::date + g, 2031 FROM generate_series(1, 26) g WHERE NOT EXISTS (SELECT 1 FROM leser WHERE barcode_id = 'S-102001')`;
await t('planeinplanen', async () => {
	seedSQL(sechs); seedSQL("INSERT INTO leser (barcode_id, vorname, nachname, klasse, art, geburtsdatum, abgaenger_jahr) SELECT 'S-10301', 'Rita', 'Rose', '12A', 'schueler', '2009-03-03', 2028 WHERE NOT EXISTS (SELECT 1 FROM leser WHERE barcode_id = 'S-10301')");
	const p = await seite('leitung@schule.example', { b: 1180, h: 1000, scale: 1.5 }); await geh(p, '/schuljahr', 1500); console.log('  Vorrat:', (await p.getByTestId('lmf-vorrat').innerText().catch(() => '-')).replace(/\s+/g, ' '));
	await karte(p, 'planeinplanen', { raum: p.locator('#hauptinhalt'), bis: p.locator('#hauptinhalt tbody tr').nth(1), ueber: { 'Noch nicht im Plan': p.getByTestId('lmf-vorrat').getByRole('button', { name: /06A/ }), 'Andere Klasse eintragen': p.getByRole('button', { name: 'Andere Klasse eintragen' }), 'Eine Klasse bleibt draußen, … Klassen bleiben draußen': p.getByRole('button', { name: /bleib(t|en) draußen/ }).first() } }); await frei(p);
});
await t('bedarf', async () => {
	seedSQL(sechs);
	const p = await seite('mitarbeit@schule.example', { b: 1180, h: 900, scale: 2 }); await geh(p, '/bestellungen', 1500); console.log('  Bedarf:', (await p.locator('section[aria-label=Bestellbedarf]').innerText()).replace(/\s+/g, ' ').slice(0, 200)); await karte(p, 'bedarf', { raum: p.locator('section[aria-label=Bestellbedarf]'), bis: p.locator('section[aria-label=Bestellbedarf] li').last(), ueber: { '… hinzufügen': p.locator('section[aria-label=Bestellbedarf] [data-hinzufuegen]').first(), 'Neue Auflage bestellen …': p.getByRole('button', { name: /^Weitere Aktionen zu/ }).first(), 'PDF-Bestellliste': p.getByRole('link', { name: 'PDF-Bestellliste' }), 'Weitere … anzeigen': null } }); await frei(p);
});
await browser.close();
