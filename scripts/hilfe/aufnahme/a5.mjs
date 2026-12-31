// Die Blätter, die bis a4 kein Bild hatten. Läuft als Letztes: Er verändert Plan, Klassen und Katalog.
import { seite, ruhe, browser, geh, reiter, knopf, karte, strecke, tu, querySQL, seedSQL, scanneWieScanner, BASIS } from './k.mjs';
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
// Vier Bücher verschiedener Titel wechseln den Standort; davor aufgenommen, stünde er in den Bildern der Buchakte.
await t('buecherstapel', async () => {
	const nummer = (titel) => querySQL(`SELECT e.barcode_id FROM buecher_exemplare e JOIN buecher_titel t ON t.id = e.titel_id WHERE t.titel = '${titel}' AND NOT e.ist_ausgesondert ORDER BY 1 DESC LIMIT 1`);
	const p = await seite('leitung@schule.example', S1); await geh(p, '/medienkatalog'); const s = strecke(p, 'buecherstapel'); const r = p.getByRole('tab', { name: 'Bücherstapel' }); await s.stand(1, r, 'Bücherstapel'); await r.click(); await ruhe(p, 700);
	for (const titel of ['Sternenfahrt', 'Die Insel der Vögel', 'Der Wald im Winter', 'Das Pferd am Deich']) { await scanneWieScanner(p, nummer(titel)); await ruhe(p, 500); }
	await s.stand(1, p.locator('#hauptinhalt').locator('div:has(> input[type=search])').first(), 'Bücher scannen'); const k = p.getByRole('button', { name: 'Standort ändern' }); await s.stand(2, k, 'Standort ändern', 'oben'); await k.click(); await ruhe(p, 900);
	const d = p.getByRole('dialog'); const f = d.getByLabel('Standort', { exact: true }); await f.fill('Magazin'); await p.evaluate(() => document.activeElement?.blur()); await ruhe(p, 300); await s.stand(3, f, 'Standort eintragen'); const b = d.getByRole('button', { name: 'Standort ändern' }); await s.stand(3, b, 'Standort ändern', 'oben'); await b.click(); await ruhe(p, 1500); console.log('  Meldung:', await meldung(p)); await s.ende('Alle vier Bücher haben den neuen Standort.'); await frei(p);
});
await t('lmfaktion', async () => {
	const p = await seite('admin@schule.example', { b: 1180, h: 660, scale: 1.5 }); await geh(p, '/einstellungen'); await p.getByRole('navigation', { name: /Kategorien|Einstellungen/ }).getByRole('button', { name: /^LMF-Aktionen/ }).click(); await ruhe(p, 900); const s = strecke(p, 'lmfaktion');
	const k = p.getByRole('combobox', { name: 'Klasse' }); await s.stand(1, k, 'Klasse wählen'); await k.click(); await ruhe(p, 400); await p.getByRole('option', { name: '07A' }).click(); await ruhe(p, 400); const f = p.getByRole('textbox', { name: /Neues Rückgabedatum/ }); await f.fill('31.07.2027'); await p.evaluate(() => document.activeElement?.blur()); await ruhe(p, 300); await s.stand(1, f, 'Datum eintragen');
	const b = p.getByRole('button', { name: 'Ausleihen der Klasse verlängern' }); await s.stand(2, b, 'Verlängern', 'oben'); await b.click(); await ruhe(p, 900); const d = p.getByRole('dialog').or(p.getByRole('alertdialog')).first(); console.log('  Rückfrage:', (await d.innerText().catch(() => 'keine')).replace(/\s+/g, ' ').slice(0, 200)); const j = d.getByRole('button').last(); await s.stand(2, j, 'Bestätigen', 'oben'); await j.click(); await ruhe(p, 1500); console.log('  Meldung:', await meldung(p)); await s.ende('Alle Schulbücher der Klasse haben das neue Datum.'); await frei(p);
});
await t('planspeichern', async () => {
	const p = await seite('leitung@schule.example', S1); await geh(p, '/schuljahr', 1500); const s = strecke(p, 'planspeichern'); const k = p.getByRole('button', { name: 'Plan speichern' }); await s.stand(1, k, 'Plan speichern'); await k.click(); await ruhe(p, 1800); console.log('  Meldung:', await meldung(p));
	const v = p.getByRole('button', { name: 'Veröffentlichen', exact: true }).first(); await s.stand(2, v, 'Veröffentlichen'); await ruhe(p, 6000); await v.click(); await ruhe(p, 900); const d = p.getByRole('dialog').or(p.getByRole('alertdialog')).first(); console.log('  Rückfrage:', (await d.innerText()).replace(/\s+/g, ' ').slice(0, 260)); const j = d.getByRole('button').last(); await s.stand(2, j, 'Bestätigen', 'oben'); await j.click(); await ruhe(p, 1800); console.log('  Meldung:', await meldung(p)); await s.ende('Das Kollegium sieht den Plan.'); await frei(p);
});
await t('portalplan', async () => { const p = await seite('lehrkraft@schule.example', { b: 1180, h: 700, scale: 2 }); await geh(p, '/kollegium-portal'); await reiter(p, 'LMF-Plan'); await ruhe(p, 600); await karte(p, 'portalplan', { bis: p.locator('#hauptinhalt tbody tr').last() }); await frei(p); });
await t('portalklassen', async () => { const p = await seite('lehrkraft@schule.example', { b: 1180, h: 900, scale: 2 }); await geh(p, '/kollegium-portal'); await reiter(p, 'Klassensätze'); const k = p.getByRole('button', { name: /07A/ }).first(); await k.click(); await ruhe(p, 900); await karte(p, 'portalklassen', { bis: p.getByTestId('klassensatz-aus-ausleihen').first(), ueber: { 'Klasse suchen': p.locator('#hauptinhalt').getByRole('searchbox').or(p.getByLabel('Klasse suchen')).first(), Klasse: k, Buch: p.locator('img[src*="muster-mathe7"]').first() } }); await frei(p); });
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
// Der Plan steht (planspeichern); danach kommen zwei Klassen dazu: 06A setzt der Planer selbst ein, 12A (Oberstufe) lässt die Regel aus.
const sechs = `INSERT INTO leser (barcode_id, vorname, nachname, klasse, art, geburtsdatum, abgaenger_jahr) SELECT 'S-1020' || lpad(g::text, 2, '0'), (ARRAY['Ava','Bo','Cora','Dan','Ella','Fritz','Gina','Hugo','Ines','Jan'])[1 + g % 10], (ARRAY['Aster','Binse','Distel','Efeu','Farn','Ginster'])[1 + g % 6], '06A', 'schueler', '2015-01-01'::date + g, 2031 FROM generate_series(1, 26) g WHERE NOT EXISTS (SELECT 1 FROM leser WHERE barcode_id = 'S-102001')`;
await t('planeinplanen', async () => {
	seedSQL(sechs); seedSQL("INSERT INTO leser (barcode_id, vorname, nachname, klasse, art, geburtsdatum, abgaenger_jahr) SELECT 'S-10301', 'Rita', 'Rose', '12A', 'schueler', '2009-03-03', 2028 WHERE NOT EXISTS (SELECT 1 FROM leser WHERE barcode_id = 'S-10301')");
	const p = await seite('leitung@schule.example', { b: 1180, h: 1000, scale: 1.5 }); await geh(p, '/schuljahr', 1500); console.log('  Vorrat:', (await p.getByTestId('lmf-vorrat').innerText().catch(() => '-')).replace(/\s+/g, ' '), '| Kopf:', (await p.getByTestId('lmf-plan-hinweis').innerText().catch(() => '-')).replace(/\s+/g, ' '));
	await karte(p, 'planeinplanen', { raum: p.locator('#hauptinhalt'), bis: p.locator('#hauptinhalt tbody tr').nth(1), ueber: { 'Neu eingeplant': p.getByTestId('lmf-plan-hinweis'), 'Oberstufe einplanen': p.getByRole('button', { name: 'Oberstufe einplanen' }), 'Andere Klasse eintragen': p.getByRole('button', { name: 'Andere Klasse eintragen' }), 'Eine Klasse bleibt draußen, … Klassen bleiben draußen': p.getByRole('button', { name: /bleib(t|en) draußen/ }).first() } }); await frei(p);
});
await t('bedarf', async () => {
	seedSQL(sechs);
	const p = await seite('mitarbeit@schule.example', { b: 1180, h: 900, scale: 2 }); await geh(p, '/bestellungen', 1500); console.log('  Bedarf:', (await p.locator('section[aria-label=Bestellbedarf]').innerText()).replace(/\s+/g, ' ').slice(0, 200)); await karte(p, 'bedarf', { raum: p.locator('section[aria-label=Bestellbedarf]'), bis: p.locator('section[aria-label=Bestellbedarf] li').last(), ueber: { '… hinzufügen': p.locator('section[aria-label=Bestellbedarf] [data-hinzufuegen]').first(), 'Neue Auflage bestellen …': p.getByRole('button', { name: /^Weitere Aktionen zu/ }).first(), 'Als PDF': p.getByRole('link', { name: 'Bestellliste als PDF' }), 'Weitere … anzeigen': null } }); await frei(p);
});
// Zuletzt, weil die Ausleihen für Karla und Emma sonst in Zahlen und Listen der übrigen Aufnahmen stünden; das Tablet hat Karla aus welt2.sql.
await t('portalausleihen', async () => {
	const leihe = (titel, tage, anzahl) => seedSQL(`INSERT INTO ausleihen (exemplar_id, schueler_id, ausgeliehen_am, rueckgabe_frist, ist_handapparat) SELECT e.id, l.id, now() - interval '${tage} days', now() + interval '300 days', true FROM buecher_exemplare e JOIN buecher_titel t ON t.id = e.titel_id JOIN leser l ON l.barcode_id = 'A-10011' WHERE t.titel = '${titel}' AND e.ist_ausleihbar AND NOT EXISTS (SELECT 1 FROM ausleihen a JOIN buecher_exemplare x ON x.id = a.exemplar_id WHERE a.rueckgabe_am IS NULL AND (x.id = e.id OR (x.titel_id = t.id AND a.schueler_id = l.id))) ORDER BY e.barcode_id LIMIT ${anzahl}`);
	leihe('Der Wald im Winter', 9, 1); leihe('Biologie 5/6', 45, 3);
	const p = await seite('lehrkraft@schule.example', { b: 1180, h: 700, scale: 2 }); await geh(p, '/kollegium-portal'); await reiter(p, 'Deine Ausleihen'); console.log('  Zeilen:', (await p.locator('#hauptinhalt li').allInnerTexts()).map((z) => z.replace(/\s+/g, ' ')).join(' | '));
	await karte(p, 'portalausleihen', { bis: p.locator('#hauptinhalt li').last(), ueber: { seit: p.locator('#hauptinhalt li').getByText('seit').first(), 'Stück': p.locator('#hauptinhalt li').getByText('Stück').first() } }); await frei(p);
});
// Das Schülerkonto im Katalog. Einen Verzeichnisdienst, an dem sich Schüler anmelden, hat die Instanz nicht: Was die Türen
// des Schülerkontos antworten, steht deshalb hier. Suche, Seite und Meldungen sind die des Programms.
const tag = (n) => new Date(Date.now() + n * 864e5).toISOString();
const buch = (titel, bild) => ({ titel, cover_url: `/uploads/muster-${bild}.png` });
const katalog = async ({ b, h, scale }, vormerkungen, danach = vormerkungen) => {
	const konto = { name: 'Mia Sommer', klasse: '07A', vormerkungen, ausleihen: [{ ausleihe_id: 'a1', barcode_id: 'B-40019', ist_geraet: false, rueckgabe_frist: tag(6), verlaengerbarkeit: 'moeglich', verlaengerungen: 0, noch_verlaengerbar: 2, ...buch('Kommissar Blau ermittelt', 'blau') }, { ausleihe_id: 'a2', barcode_id: 'B-40008', ist_geraet: false, rueckgabe_frist: tag(17), verlaengerbarkeit: 'hoechstzahl', verlaengerungen: 2, noch_verlaengerbar: 0, ...buch('Der Wald im Winter', 'wald') }] };
	const c = await browser.newContext({ baseURL: BASIS, viewport: { width: b, height: h }, locale: 'de-DE', deviceScaleFactor: scale, serviceWorkers: 'block' }); const p = await c.newPage(); p.setDefaultTimeout(7000);
	await p.route('**/api/public/schule', async (r) => { const a = await r.fetch(); await r.fulfill({ response: a, json: { ...(await a.json()), schuelerkonto: true } }); });
	await p.route('**/api/public/schuelerkonto', (r) => r.fulfill({ json: konto }));
	await p.route('**/api/public/schuelerkonto/anmelden', (r) => r.fulfill({ json: { token: 'aufnahme' } }));
	await p.route('**/api/public/schuelerkonto/vormerkungen', (r) => { const { titel_id } = r.request().postDataJSON(); konto.vormerkungen = danach.map((v) => ({ ...v, titel_id })); return r.fulfill({ status: 201, json: { id: 'v1' } }); });
	await p.route('**/api/public/schuelerkonto/ausleihen/a1/verlaengern', (r) => r.fulfill({ json: { ...konto.ausleihen[0], rueckgabe_frist: tag(27), verlaengerungen: 1, noch_verlaengerbar: 1 } }));
	await geh(p, '/katalog', 1200); return p;
};
const wartet = { id: 'v1', titel_id: 't1', status: 'wartend', erstellt_am: tag(0), ...buch('Sternenfahrt', 'stern') };
const eintragen = async (p) => { await p.getByLabel('Benutzername').fill('mia.sommer'); await p.getByLabel('Passwort', { exact: true }).fill('geheim'); await ruhe(p, 300); };
// Der erste Schritt beider Strecken: Der Katalog beginnt mit der Anmeldung.
const melde = async (p, s) => { await s.stand(1, p.locator('main form'), 'Benutzername und Passwort'); await eintragen(p); const a = p.getByRole('button', { name: 'Anmelden', exact: true }); await s.stand(1, a, 'Anmelden'); await a.click(); await ruhe(p, 1200); };
await t('schuelerkonto', async () => {
	const p = await katalog({ b: 760, h: 900, scale: 2 }, [{ id: 'v2', titel_id: 't2', status: 'abholbereit', erstellt_am: tag(-9), bereitgestellt_bis: tag(3), ...buch('Die Insel der Vögel', 'insel') }, wartet]);
	await eintragen(p); await knopf(p, 'Anmelden', 1200); await reiter(p, 'Deine Ausleihen');
	// Die Überschriften so breit wie ihr Wort: Die Zahl steht dann neben dem Wort statt am rechten Rand bei „Abmelden“.
	await p.evaluate(() => document.querySelectorAll('main h2').forEach((h) => (h.style.width = 'fit-content')));
	await karte(p, 'schuelerkonto', { raum: p.locator('main'), bis: p.locator('main li').last(), rand: 40, ecken: { 'Deine Ausleihen': 'daneben', Abmelden: 'unten', Reserviert: 'daneben', Ausgeliehen: 'daneben' } }); await frei(p);
});
await t('selbstverlaengern', async () => {
	const p = await katalog({ b: 1000, h: 760, scale: 1.5 }, []); const s = strecke(p, 'selbstverlaengern', { links: 0 }); await melde(p, s);
	const r = p.getByRole('tab', { name: 'Deine Ausleihen' }); await s.stand(2, r, 'Deine Ausleihen'); await r.click(); await ruhe(p, 700); const v = p.getByRole('button', { name: 'Kommissar Blau ermittelt verlängern' }); await s.stand(2, v, 'Verlängern'); await v.click(); await ruhe(p, 900);
	console.log('  Meldung:', await meldung(p)); await s.ende('Das Buch bleibt drei Wochen länger. In der Zeile steht der neue Tag.'); await frei(p);
});
// Vor „opac“: Dort ist „Sternenfahrt“ verliehen, hier steht es noch im Regal.
await t('selbstvormerken', async () => {
	const p = await katalog({ b: 1000, h: 760, scale: 1.5 }, [], [wartet]); const s = strecke(p, 'selbstvormerken', { links: 0 }); await melde(p, s); const f = p.getByRole('searchbox').first(); await s.stand(2, p.locator('div:has(> input[type=search])').first(), 'Buch suchen'); await f.fill('Sternenfahrt'); await ruhe(p, 1500); console.log('  Treffer:', (await p.locator('main .grid > div').first().innerText()).replace(/\s+/g, ' '));
	const v = p.getByRole('button', { name: 'Sternenfahrt reservieren' }); await s.stand(3, v, 'Reservieren'); await v.click(); await ruhe(p, 1500);
	console.log('  Meldung:', await meldung(p)); await s.ende('Das Buch ist reserviert. Es steht auch unter „Deine Ausleihen“.'); await frei(p);
});
// Von „Sternenfahrt“ ist nichts mehr da: Der Katalog nennt den Rückgabetag.
const verleiheSternenfahrt = () => seedSQL("INSERT INTO ausleihen (exemplar_id, schueler_id, ausgeliehen_am, rueckgabe_frist) SELECT e.id, l.id, now() - interval '4 days', now() + interval '17 days' FROM buecher_exemplare e JOIN buecher_titel t ON t.id = e.titel_id JOIN leser l ON l.barcode_id = 'S-10010' WHERE t.titel = 'Sternenfahrt' AND NOT EXISTS (SELECT 1 FROM ausleihen a WHERE a.exemplar_id = e.id AND a.rueckgabe_am IS NULL)");
await t('opac', async () => {
	verleiheSternenfahrt(); const c = await browser.newContext({ baseURL: BASIS, viewport: { width: 1000, height: 900 }, locale: 'de-DE', deviceScaleFactor: 1.5, serviceWorkers: 'block' }); const p = await c.newPage(); p.setDefaultTimeout(7000); await geh(p, '/katalog', 1500);
	const h = p.getByRole('heading', { name: 'Neu eingetroffen' }); await h.evaluate((e) => (e.style.width = 'fit-content'));
	await karte(p, 'opac', { raum: p.locator('body'), luft: 0, bis: p.locator('main .grid > div').nth(3), ueber: { 'Neu eingetroffen': h, 'Zurück bis': p.getByText(/^Zurück bis/).first() }, ecken: { 'Neu eingetroffen': 'daneben', 'Zurück bis': 'daneben' } }); await frei(p);
});
await browser.close();
