import { rohPfad, strecke, seite, ruhe, scan, zu, still, leihe, frisch, bei, pruefe, akte, feld, meldung, leser, browser, balken, querySQL, seedSQL } from './a.mjs';
const nur = process.argv.slice(2); const los = (n) => !nur.length || nur.includes(n);
const alle = (q) => q.locator('[role=status], [role=alert]').allInnerTexts().then((x) => x.map((t) => t.replace(/\s+/g, ' ').trim()).filter((t) => t.length > 5).join(' ## '));
const rot = (q) => balken(q).innerText({ timeout: 800 }).catch(() => '').then((t) => t.replace(/\s+/g, ' '));
const teil = (loc, n, rand = 0) => loc.screenshot({ path: rohPfad(n), animations: 'disabled' });
if (los('warnzeilen')) {
	const p = await seite('mitarbeit@schule.example'); frisch();
	// Zweite Auflage von Mathematik 7, zusammengefasst mit der ersten
	seedSQL(`INSERT INTO werke (id) SELECT gen_random_uuid() WHERE NOT EXISTS (SELECT 1 FROM werke);
	UPDATE buecher_titel SET werk_id = (SELECT id FROM werke LIMIT 1), auflage = '1. Auflage' WHERE titel = 'Mathematik 7' AND erscheinungsjahr = 2021;
	INSERT INTO buecher_titel (titel, autor, verlag, erscheinungsjahr, signatur, subject, ist_lernmittel, cover_url, cover_status, werk_id, auflage) SELECT 'Mathematik 7', 'Schulbuchhaus', 'Schulbuchhaus', 2025, 'LMF Mat 7', 'Mathematik', true, '/uploads/muster-mathe7.png', 'FOUND', (SELECT id FROM werke LIMIT 1), '2. Auflage' WHERE NOT EXISTS (SELECT 1 FROM buecher_titel WHERE auflage = '2. Auflage');
	INSERT INTO buecher_exemplare (titel_id, barcode_id, ist_ausleihbar) SELECT t.id, 'B-60001', true FROM buecher_titel t WHERE t.auflage = '2. Auflage' AND NOT EXISTS (SELECT 1 FROM buecher_exemplare WHERE barcode_id = 'B-60001');`);
	for (const [i, a] of [leser.mia, leser.tim, leser.ida, leser.ben, leser.nora, leser.max].entries()) await leihe(p, a, `B-5001${i}`, `B-5000${i + 1}`);
	await still(p); await scan(p, leser.lea); await still(p);
	const s = strecke('warnzeilen', p); const band = p.locator('main .bg-warning-container[role=status]');
	await s.stand(1, feld(p), 'Buch scannen');
	await scan(p, 'B-40010'); pruefe('Zeile', (await band.allInnerTexts()).map((t) => t.replace(/\s+/g, ' ')).join(' | '), /„Deutsch 9" hat sonst niemand in der 07A/); pruefe('Buch ist gebucht', bei('B-40010'), 'Lea'); console.log('  Meldung:', await alle(p));
	await still(p);
	await s.stand(1, band.first(), 'Das steht dann da'); await teil(band.first(), 'zeile-klasse');
	await s.stand(2, feld(p), 'Dasselbe Buch noch einmal scannen', 'unten');
	await scan(p, 'B-40010'); pruefe('erneut gescannt', bei('B-40010'), 'frei'); pruefe('Zeile weg', await band.count(), 0);
	await s.stand(2, meldung(p, 'zurückgegeben'), 'Das steht dann da', 'oben');
	await still(p); await s.ende('Fertig. Das Buch ist zurück, die Zeile ist weg.');
	await scan(p, 'B-50016'); pruefe('richtiges Buch: keine Zeile', await band.count(), 0); await still(p);
	await scan(p, 'B-50017'); pruefe('doppelt', (await band.allInnerTexts()).join(' | ').replace(/\s+/g, ' '), /Lea hat „Mathematik 7" jetzt zweimal/); pruefe('doppeltes Buch ist gebucht', bei('B-50017'), 'Lea'); await still(p); await teil(band.first(), 'zeile-doppelt');
	await scan(p, 'B-50017'); await scan(p, 'B-50016'); await still(p); pruefe('beide zurück, Zeile weg', `${bei('B-50016')} ${bei('B-50017')} ${await band.count()}`, 'frei frei 0');
	await scan(p, 'B-60001'); pruefe('andere Auflage', (await band.allInnerTexts()).join(' | ').replace(/\s+/g, ' '), /Auflage/); pruefe('andere Auflage ist gebucht', bei('B-60001'), 'Lea'); await still(p); await teil(band.first(), 'zeile-auflage');
	await scan(p, leser.mia); pruefe('nächster Leser: Zeile weg', await band.count(), 0); await scan(p, leser.lea); pruefe('zurück zu Lea: Zeile', await band.count(), 0); await zu(p);
	// Ein Bibliotheksbuch zweimal, zum Vergleich
	frisch(); await scan(p, leser.mia); await scan(p, 'B-40007'); await scan(p, 'B-40008'); pruefe('Bibliotheksbuch doppelt', (await band.allInnerTexts()).join(' | ').replace(/\s+/g, ' ') || 'keine Zeile', /^keine Zeile$/); await zu(p);
	await p.context().close();
}
if (los('stapel')) {
	const p = await seite('mitarbeit@schule.example'); frisch(); await leihe(p, leser.mia, 'B-40007'); await leihe(p, leser.jonas, 'B-40025'); await still(p);
	const s = strecke('stapel', p); const k = p.getByRole('button', { name: 'Schnellrückgabe' });
	await s.stand(1, k, 'Hier klicken');
	await k.click(); await p.waitForTimeout(500); pruefe('Feld', await p.locator('#omnibox-input').getAttribute('placeholder'), 'Schnellrückgabe: Bücher scannen');
	await s.stand(2, feld(p), 'Buch scannen');
	await scan(p, 'B-40007'); pruefe('Meldung', await meldung(p, 'zurückgegeben').innerText(), /„Der Wald im Winter" zurückgegeben, war bei Mia Sommer aus der 07A/); pruefe('Buch', bei('B-40007'), 'frei'); pruefe('keine Akte', await akte(p), '');
	await s.stand(2, meldung(p, 'zurückgegeben'), 'Das steht dann da', 'oben');
	await scan(p, 'B-40025'); pruefe('zweites Buch', `${bei('B-40025')} ${await alle(p)}`, /frei „Sternenfahrt" zurückgegeben, war bei Jonas Winter aus der 08B/); await still(p);
	await s.stand(3, k, 'Hier klicken');
	await k.click(); await p.waitForTimeout(500); pruefe('aus', await k.getAttribute('aria-pressed'), 'false');
	await s.ende('Fertig. Die Theke ist wieder wie am Anfang.');
	await k.click(); await scan(p, 'B-40004'); pruefe('freies Buch in der Schnellrückgabe', `${bei('B-40004')} | rot: ${await rot(p)}`, /frei/); await ruhe(p, 6500);
	await zu(p); pruefe('Escape schaltet aus', await k.getAttribute('aria-pressed'), 'false'); await k.click(); await scan(p, leser.mia); pruefe('Ausweis schaltet aus', `${await k.getAttribute('aria-pressed')} ${await akte(p)}`, 'false Mia Sommer'); await k.click(); await ruhe(p, 500); pruefe('Einschalten schließt die Akte', await akte(p), ''); await zu(p);
	await p.context().close();
}
if (los('fuenf')) {
	// Nach der eingestellten Zeit ohne Eingabe schließt sich die Akte: hier mit 1 Minute, die Vorgabe steht am Server.
	const p = await seite('mitarbeit@schule.example', { scale: 1 }); frisch();
	pruefe('Vorgabe am Server', await p.evaluate(() => fetch('/api/einstellungen/sitzung').then((r) => r.text())), /"theke_leeren_minuten":5/);
	await p.route('**/api/einstellungen/sitzung', (r) => r.fulfill({ json: { theke_leeren_minuten: 1, sperre_minuten: 15 } })); await p.reload(); await ruhe(p, 2500);
	await scan(p, leser.mia); pruefe('Akte offen', await akte(p), 'Mia Sommer'); await p.waitForTimeout(50000); pruefe('nach 50 s', await akte(p), 'Mia Sommer'); await p.waitForTimeout(15000); pruefe('nach 65 s', await akte(p), ''); await p.context().close();
}
await browser.close();
