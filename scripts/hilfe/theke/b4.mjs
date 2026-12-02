import { rohPfad, strecke, seite, ruhe, scan, zu, still, leihe, frisch, bei, pruefe, akte, feld, meldung, leser, browser, balken, querySQL, seedSQL } from './a.mjs';
const p = await seite('mitarbeit@schule.example'); frisch();
const nur = process.argv.slice(2); const los = (n) => !nur.length || nur.includes(n);
const alleMeldungen = (q = p) => q.locator('div.fixed [role=status], div.fixed [role=alert]').allInnerTexts().then((x) => x.map((t) => t.replace(/\s+/g, ' ').trim()).filter((t) => t.length > 5).join(' ## '));
const rot = (q = p) => balken(q).innerText({ timeout: 800 }).catch(() => '').then((t) => t.replace(/\s+/g, ' '));
const alarm = (q = p) => q.getByRole('alertdialog'); const alarmText = async (q = p) => (await alarm(q).innerText({ timeout: 1500 }).catch(() => 'kein Fenster')).replace(/\s+/g, ' ');
const vorm = () => querySQL("SELECT coalesce(string_agg(l.vorname || ' ' || v.status || ' ' || coalesce(to_char(v.bereitgestellt_bis AT TIME ZONE 'Europe/Berlin', 'DD.MM.YYYY'), '-'), ', '), 'keine') FROM vormerkungen v JOIN leser l ON l.id = v.schueler_id;");
if (los('vorgemerkt')) {
	frisch(); await leihe(p, leser.finn, 'B-40025'); await leihe(p, leser.emma, 'B-40026'); await leihe(p, leser.ida, 'B-40027'); await still(p);
	seedSQL("INSERT INTO vormerkungen (titel_id, schueler_id) SELECT t.id, l.id FROM buecher_titel t, leser l WHERE t.titel='Sternenfahrt' AND l.barcode_id='S-10007';");
	const s = strecke('vorgemerkt', p);
	await s.stand(1, feld(p), 'Buch scannen');
	await scan(p, 'B-40025');
	pruefe('Fenster', await alarmText(), /Achtung! Vorgemerkt! Dieses Medium wurde reserviert Achtung: Exemplar nicht ins Regal stellen! „Sternenfahrt" Vorgemerkt für: Nora Eiche, 07A Verstanden/);
	pruefe('Buch', bei('B-40025'), 'frei'); pruefe('Vormerkung', vorm(), /Nora abholbereit/);
	await still(p);
	await s.stand(2, alarm(p), 'Für wen ist es?', 'unten');
	await s.stand(3, alarm(p).getByRole('button', { name: 'Verstanden' }), 'Hier klicken', 'unten', { alt: true });
	await alarm(p).getByRole('button', { name: 'Verstanden' }).click(); await p.waitForTimeout(700);
	pruefe('danach offen', await akte(p), 'Finn Fichte');
	await zu(p); await still(p);
	await s.stand(4, feld(p), 'Noras Ausweis scannen');
	await scan(p, leser.nora); await still(p);
	const band = p.locator('main .bg-primary-container').filter({ hasText: 'Abholfach' }).first();
	pruefe('Zeile', (await band.innerText()).replace(/\s+/g, ' '), /Für Nora liegt im Abholfach bereit, bitte direkt mitgeben: „Sternenfahrt" \(bis 04\.12\.2026\)/);
	await s.stand(4, band, 'Das steht dann da');
	await s.stand(5, feld(p), 'Buch scannen');
	await scan(p, 'B-40025'); pruefe('Buch bei', bei('B-40025'), 'Nora'); pruefe('Vormerkung danach', vorm(), 'keine'); pruefe('Zeile nach der Ausleihe', await band.count(), /^0$/);
	await s.stand(5, meldung(p, 'ausgeliehen'), 'Das steht dann da', 'oben');
	await still(p); await s.ende('Fertig. Nora hat ihr Buch.'); await zu(p);
	// An jemand anderen, und ein anderes Exemplar desselben Titels an die Wartende
	frisch(); await leihe(p, leser.finn, 'B-40025'); await leihe(p, leser.emma, 'B-40026'); await leihe(p, leser.ida, 'B-40027');
	seedSQL("INSERT INTO vormerkungen (titel_id, schueler_id) SELECT t.id, l.id FROM buecher_titel t, leser l WHERE t.titel='Sternenfahrt' AND l.barcode_id IN ('S-10007');");
	await scan(p, 'B-40025'); await alarm(p).getByRole('button', { name: 'Verstanden' }).click(); await p.waitForTimeout(400); await zu(p); await still(p);
	await scan(p, leser.max); await scan(p, 'B-40025'); pruefe('Abholfach-Buch an Max', `${bei('B-40025')} | rot: ${await rot()} | Fenster: ${await alarmText()}`, /frei/); await zu(p); await zu(p);
	await scan(p, 'B-40026'); pruefe('zweites Exemplar kommt zurück', `Fenster: ${await alarmText()} | ${await alleMeldungen()} | ${vorm()}`, /kein Fenster \| .*erfolgreich zurückgegeben/s); await zu(p); await zu(p); await still(p);
	await scan(p, leser.nora); await scan(p, 'B-40026'); pruefe('Nora nimmt das andere Exemplar', `${bei('B-40026')} | ${await alleMeldungen()} | ${vorm()}`, /Nora/); await zu(p); await still(p);
	// Gegenprobe: ein Scan bei offenem Fenster wird nicht gebucht, Escape schließt es
	frisch(); await leihe(p, leser.finn, 'B-40025'); await leihe(p, leser.emma, 'B-40026'); await leihe(p, leser.ida, 'B-40027');
	seedSQL("INSERT INTO vormerkungen (titel_id, schueler_id) SELECT t.id, l.id FROM buecher_titel t, leser l WHERE t.titel='Sternenfahrt' AND l.barcode_id='S-10007';");
	await scan(p, 'B-40025'); await scan(p, 'B-40026'); pruefe('Scan bei offenem Fenster', `${bei('B-40026')} | Fenster: ${(await alarmText()).slice(0, 40)}`, /Emma .*Vorgemerkt/); await zu(p); pruefe('Escape schließt das Fenster', await alarm(p).count(), 0); await zu(p); await still(p);
}
if (los('blockiert')) {
	frisch(); seedSQL(`UPDATE leser SET is_manually_blocked = true, block_reason = 'Bücher mehrfach nicht zurückgegeben' WHERE barcode_id = 'S-10006';`);
	await zu(p); await still(p); await scan(p, leser.ben); await still(p);
	const s = strecke('blockiert', p);
	await s.stand(1, feld(p), 'Buch scannen');
	await scan(p, 'B-40019');
	pruefe('Fenster', await alarmText(), /Ausleihe blockiert/); console.log('  ', await alarmText()); pruefe('Buch', bei('B-40019'), 'frei');
	await s.stand(1, alarm(p), 'Lies den Grund', 'unten');
	await s.stand(2, alarm(p).getByRole('button', { name: 'Sperre aufheben' }), 'Hier klicken', 'unten', { alt: true });
	await alarm(p).getByRole('button', { name: 'Sperre aufheben' }).click(); await p.waitForTimeout(1500);
	pruefe('Buch nach dem Aufheben', bei('B-40019'), 'Ben'); pruefe('Sperre', querySQL("SELECT is_manually_blocked FROM leser WHERE barcode_id='S-10006'"), 'f'); pruefe('Meldung', await alleMeldungen(), /ausgeliehen an Ben/);
	await s.stand(3, meldung(p, 'ausgeliehen'), 'Das steht dann da', 'oben');
	await still(p); await s.ende('Fertig. Die Sperre ist weg, das Buch ist ausgeliehen.'); await zu(p);
	// Offene Forderung: einmalig ignorieren
	seedSQL("INSERT INTO schadensfaelle (exemplar_id, schueler_id, beschreibung, betrag) SELECT e.id, l.id, 'Wasserschaden', 12.50 FROM buecher_exemplare e, leser l WHERE e.barcode_id='B-40014' AND l.barcode_id='S-10008';");
	await scan(p, leser.max); await scan(p, 'B-40020'); pruefe('offene Forderung', await alarmText(), /Einmalig ignorieren/); await still(p); await p.screenshot({ path: rohPfad('blockiert-forderung'), animations: 'disabled' });
	await alarm(p).getByRole('button', { name: 'Einmalig ignorieren' }).click(); await p.waitForTimeout(1400); pruefe('einmalig ignoriert', `${bei('B-40020')} | ${await alleMeldungen()}`, /Max/); await still(p);
	await scan(p, 'B-40021'); pruefe('das nächste Buch fragt wieder', await alarmText(), /blockiert/); await zu(p); pruefe('Abbrechen/Escape', bei('B-40021'), 'frei');
	await scan(p, 'B-50001'); pruefe('Schulbuch trotz Forderung', `${bei('B-50001')} | ${await alleMeldungen()}`, /Max/); await still(p);
	await scan(p, 'B-40020'); pruefe('Zurückgeben geht', `${bei('B-40020')} | ${await alleMeldungen()}`, /frei/); await still(p); await zu(p);
	// Schulbuch bei Sperre von Hand
	seedSQL(`UPDATE leser SET is_manually_blocked = true, block_reason = 'Bücher mehrfach nicht zurückgegeben' WHERE barcode_id = 'S-10006';`);
	await scan(p, leser.ben); await scan(p, 'B-50002'); pruefe('Schulbuch bei Sperre von Hand', `${bei('B-50002')} | ${await alarmText()}`, /frei.*blockiert/); await zu(p); await scan(p, 'B-40019'); pruefe('gesperrt, Rückgabe geht', bei('B-40019'), 'frei'); await still(p); await zu(p);
	// Überfällig
	frisch(); await leihe(p, leser.emma, 'B-40026'); seedSQL("UPDATE ausleihen SET ausgeliehen_am = now() - interval '60 days', rueckgabe_frist = now() - interval '30 days';");
	await scan(p, leser.emma); await scan(p, 'B-40019'); pruefe('überfällig', await alarmText(), /überfälliges Medium/); await zu(p); await zu(p);
	// Ausleihlimit 5
	frisch(); await leihe(p, leser.mia, 'B-40004', 'B-40007', 'B-40013', 'B-40019', 'B-40025'); await still(p); await scan(p, leser.mia); await scan(p, 'B-40005'); pruefe('Ausleihlimit', `${bei('B-40005')} | Fenster: ${await alarmText()} | rot: ${await rot()}`, /frei/); await still(p); await p.screenshot({ path: rohPfad('limit'), animations: 'disabled' }); await scan(p, 'B-50010'); pruefe('Schulbuch über dem Limit', bei('B-50010'), 'Mia'); await zu(p); await still(p);
	// Helfer
	frisch(); seedSQL(`UPDATE leser SET is_manually_blocked = true, block_reason = 'Bücher mehrfach nicht zurückgegeben' WHERE barcode_id = 'S-10006';`);
	const h = await seite('helfer@schule.example', { scale: 1 }); await scan(h, leser.ben); await scan(h, 'B-40019'); pruefe('Helfer, Sperre', await alarmText(h), /Abbrechen/); await h.screenshot({ path: rohPfad('blockiert-helfer'), animations: 'disabled' }); await zu(h); await zu(h);
	seedSQL("INSERT INTO schadensfaelle (exemplar_id, schueler_id, beschreibung, betrag) SELECT e.id, l.id, 'Wasserschaden', 12.50 FROM buecher_exemplare e, leser l WHERE e.barcode_id='B-40014' AND l.barcode_id='S-10008';");
	await scan(h, leser.max); await scan(h, 'B-40020'); pruefe('Helfer, Forderung', await alarmText(h), /Abbrechen/); await h.context().close();
}
await browser.close();
