import { strecke, seite, scan, zu, still, leihe, frisch, bei, pruefe, feld, meldung, leser, browser, balken, querySQL, seedSQL } from './a.mjs';
const p = await seite('mitarbeit@schule.example'); frisch();
const nur = process.argv.slice(2); const los = (n) => !nur.length || nur.includes(n);
const frist = (nr) => querySQL(`SELECT to_char(a.rueckgabe_frist AT TIME ZONE 'Europe/Berlin', 'DD.MM.YYYY') FROM ausleihen a JOIN buecher_exemplare e ON e.id = a.exemplar_id WHERE e.barcode_id = '${nr}' AND a.rueckgabe_am IS NULL;`);
const zeile = (t) => p.locator('main tbody tr').filter({ hasText: t });
const alleMeldungen = () => p.locator('div.fixed [role=status], div.fixed [role=alert]').allInnerTexts().then((x) => x.map((t) => t.replace(/\s+/g, ' ').trim()).filter((t) => t.length > 5).join(' ## '));

if (los('verlaengern')) {
	frisch(); await leihe(p, leser.mia, 'B-40019', 'B-40007', 'B-50010'); await still(p);
	const s = strecke('verlaengern', p);
	await s.stand(1, feld(p), 'Ausweis scannen');
	await scan(p, leser.mia); await still(p);
	const vorher = frist('B-40007');
	const knopf = zeile('Der Wald im Winter').getByRole('button', { name: 'Ausleihe verlängern' });
	pruefe('Sprechblase', await knopf.getAttribute('data-tip'), 'Um die Standard-Leihfrist verlängern');
	await s.stand(2, knopf, 'Hier klicken');
	await knopf.click(); await p.waitForTimeout(900);
	pruefe('Frist vorher → nachher', `${vorher} → ${frist('B-40007')}`, /→ \d/);
	pruefe('Meldung', await meldung(p, 'Verlängert').innerText(), /Verlängert bis/);
	await s.stand(3, meldung(p, 'Verlängert'), 'Das steht dann da', 'oben');
	await still(p); await s.ende('Fertig. Das neue Datum steht in der Zeile.');
	// Was sonst noch vorkommt
	await knopf.click(); await p.waitForTimeout(900); pruefe('zweites Mal', `${await alleMeldungen()} | ${frist('B-40007')}`, /Verlängert/); await still(p);
	const lm = frist('B-50010'); await zeile('Mathematik 7').getByRole('button', { name: 'Ausleihe verlängern' }).click(); await p.waitForTimeout(900); pruefe('Schulbuch verlängern', `${lm} → ${frist('B-50010')} | ${await alleMeldungen()}`, /^(\S+) → (?!\1)\S+ \| Verlängert bis/); await still(p);
	seedSQL(`UPDATE ausleihen SET ausgeliehen_am = now() - interval '60 days', rueckgabe_frist = now() - interval '30 days' WHERE exemplar_id = (SELECT id FROM buecher_exemplare WHERE barcode_id = 'B-40019');`);
	await zu(p); await scan(p, leser.mia); await zeile('Kommissar').getByRole('button', { name: 'Ausleihe verlängern' }).click(); await p.waitForTimeout(900); pruefe('überfälliges Buch verlängern', `${await alleMeldungen()} | ${frist('B-40019')}`, /^Verlängert bis (\S+) \| \1$/); await still(p);
	seedSQL(`UPDATE leser SET is_manually_blocked = true, block_reason = 'Bücher mehrfach nicht zurückgegeben' WHERE barcode_id = 'S-10001';`);
	await zu(p); await scan(p, leser.mia); const vs = frist('B-40007'); await zeile('Der Wald').getByRole('button', { name: 'Ausleihe verlängern' }).click(); await p.waitForTimeout(900); pruefe('gesperrter Leser, verlängern', `${vs} → ${frist('B-40007')} | ${await alleMeldungen()}`, /^(\S+) → \1 \| Die Ausleihe ist gesperrt und lässt sich nicht verlängern/); await still(p); await zu(p);
	const h = await seite('helfer@schule.example', { scale: 1 }); await scan(h, leser.mia); pruefe('Helfer sieht keinen Knopf „Ausleihe verlängern“', await h.getByRole('button', { name: 'Ausleihe verlängern' }).count(), 0); await h.context().close();
}
if (los('datum')) {
	frisch(); await leihe(p, leser.mia, 'B-40019', 'B-40007', 'B-50010'); await still(p); await scan(p, leser.mia); await still(p);
	const s = strecke('datum', p); const z = zeile('Der Wald im Winter');
	await s.stand(1, z.getByRole('button', { name: 'Rückgabedatum bearbeiten' }), 'Hier klicken');
	await z.getByRole('button', { name: 'Rückgabedatum bearbeiten' }).click(); await p.waitForTimeout(600);
	const f = p.getByRole('textbox', { name: 'Rückgabedatum' }).first();
	pruefe('Feld zeigt das alte Datum', await f.inputValue(), frist('B-40007'));
	await s.stand(2, f, 'Neues Datum eintragen');
	await f.fill('15.01.2027'); await p.waitForTimeout(400);
	const haken = p.getByRole('button', { name: 'Rückgabedatum speichern' });
	await s.stand(3, haken, 'Hier klicken');
	await haken.click(); await p.waitForTimeout(900);
	pruefe('Datenbank', frist('B-40007'), '15.01.2027');
	pruefe('Meldung', await meldung(p, 'gesetzt').innerText(), /Rückgabedatum auf 15\.01\.2027 gesetzt/);
	await s.stand(4, meldung(p, 'gesetzt'), 'Das steht dann da', 'oben');
	await still(p); await s.ende('Fertig. Das neue Datum steht in der Zeile.');
	for (const [was, d] of [['gestern', '30.11.2026'], ['Samstag', '16.01.2027'], ['Weihnachtsferien', '29.12.2026'], ['in drei Jahren', '15.01.2030']]) { await z.getByRole('button', { name: 'Rückgabedatum bearbeiten' }).click(); await p.waitForTimeout(400); await f.fill(d); await p.waitForTimeout(300); await haken.click({ timeout: 2500 }).catch(() => console.log('  Haken gesperrt')); await p.waitForTimeout(800); const datumMuster = d.replaceAll('.', String.raw`\.`); pruefe(`Datum ${was} (${d})`, `${await alleMeldungen()} | gespeichert: ${frist('B-40007')}`, was === 'gestern' ? /liegt vor dem Tag der Ausleihe.*gespeichert: 15\.01\.2027/s : new RegExp(`gespeichert: ${datumMuster}`)); await still(p); await p.getByRole('button', { name: 'Bearbeiten abbrechen' }).click({ timeout: 800 }).catch(() => {}); await p.waitForTimeout(200); }
	await zu(p); await zu(p);
}
if (los('schaden')) {
	frisch(); await leihe(p, leser.mia, 'B-40019', 'B-40007', 'B-50010'); await still(p); await scan(p, leser.mia); await still(p);
	const s = strecke('schaden', p); const z = zeile('Der Wald im Winter');
	const k = z.getByRole('button', { name: 'Verlust oder Schaden melden' });
	await s.stand(1, k, 'Hier klicken');
	await k.click(); await p.waitForTimeout(1300);
	const d = p.getByRole('dialog');
	console.log('  Fenster:', (await d.innerText()).replace(/\s+/g, ' '));
	const radio = d.locator('label').filter({ hasText: 'Beschädigt zurückgegeben' });
	await s.stand(2, radio, 'Hier klicken', 'oben', { rand: 2 });
	await radio.click(); await p.waitForTimeout(400);
	const grund = d.locator('#damage-reason');
	await s.stand(3, grund, 'Grund eintragen', 'oben');
	await grund.fill('Wasserschaden'); await p.waitForTimeout(300);
	const betrag = d.locator('#damage-amount');
	console.log('  Betrag:', await betrag.inputValue(), '|', (await d.innerText()).replace(/\s+/g, ' ').slice(-260));
	await s.stand(3, betrag, 'Betrag prüfen', 'oben');
	const melden = d.getByRole('button', { name: 'Melden', exact: true });
	await s.stand(4, melden, 'Hier klicken', 'oben', { alt: true });
	await melden.click(); await p.waitForTimeout(1200);
	pruefe('Ausleihe beendet', bei('B-40007'), 'frei');
	pruefe('Forderung', querySQL(`SELECT s.beschreibung || ' ' || s.betrag || ' ' || l.vorname FROM schadensfaelle s JOIN leser l ON l.id = s.schueler_id;`), /Wasserschaden .* Mia/);
	pruefe('Exemplar', querySQL(`SELECT ist_ausleihbar || '/' || ist_ausgesondert FROM buecher_exemplare WHERE barcode_id = 'B-40007';`), /^false\/true$/);
	pruefe('Meldung', await meldung(p, 'gebucht').innerText(), /Verlust oder Schaden gebucht/);
	await s.stand(4, meldung(p, 'gebucht'), 'Das steht dann da', 'oben');
	await still(p); await s.ende('Fertig. Die Forderung steht unter „Gebühren & Schäden“.');
	await p.getByRole('tab', { name: 'Gebühren & Schäden' }).click(); await p.waitForTimeout(900); pruefe('Reiter Gebühren & Schäden', (await p.locator('main').innerText()).replace(/\s+/g, ' ').slice(-400), /Wasserschaden/);
	pruefe('Kopf der Akte', (await p.locator('main').innerText()).replace(/\s+/g, ' ').match(/Offene Forderungen .{0,30}/)?.[0] ?? '', /Offene Forderungen 16,00/);
	await zu(p);
	// Verloren: gleiche Maske, und was passiert, wenn das Buch wieder auftaucht. Der Betrag von Hand: Ohne
	// Preis schlägt der Server 0 € vor, und 0 € legt keine Forderung an, die der Scan stornieren könnte.
	await scan(p, leser.mia); await zeile('Kommissar').getByRole('button', { name: 'Verlust oder Schaden melden' }).click(); await p.waitForTimeout(1300); await d.locator('#damage-amount').fill('12'); await d.getByRole('button', { name: 'Melden', exact: true }).click(); await p.waitForTimeout(1200); pruefe('Verloren gemeldet', `${bei('B-40019')} | ${await alleMeldungen()} | ${querySQL("SELECT ist_ausleihbar || '/' || ist_ausgesondert FROM buecher_exemplare WHERE barcode_id = 'B-40019';")}`, /frei/); await still(p); await zu(p);
	await scan(p, 'B-40019'); pruefe('verlorenes Buch wieder gescannt', `${await alleMeldungen()} | ${await balken(p).innerText().catch(() => '')} | Forderungen: ${querySQL("SELECT string_agg(art || ' storniert: ' || (storniert_am IS NOT NULL)::text, ', ' ORDER BY erstellt_am) FROM schadensfaelle;")} | Exemplar: ${querySQL("SELECT ist_ausleihbar || '/' || ist_ausgesondert FROM buecher_exemplare WHERE barcode_id = 'B-40019';")}`, /Buch reaktiviert.*storniert.*storniert: true \| Exemplar: true\/false/s); await still(p); await zu(p);
}
await browser.close();
