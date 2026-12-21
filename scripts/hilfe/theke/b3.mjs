import { strecke, seite, scan, zu, still, leihe, frisch, bei, pruefe, akte, feld, meldung, leser, browser, balken, querySQL } from './a.mjs';
const p = await seite('mitarbeit@schule.example'); frisch();
const nur = process.argv.slice(2); const los = (n) => !nur.length || nur.includes(n);
const alleMeldungen = (q = p) => q.locator('div.fixed [role=status], div.fixed [role=alert]').allInnerTexts().then((x) => x.map((t) => t.replace(/\s+/g, ' ').trim()).filter((t) => t.length > 5).join(' ## '));
const rot = (q = p) => balken(q).innerText({ timeout: 800 }).catch(() => '').then((t) => t.replace(/\s+/g, ' '));
if (los('wieder')) {
	// Ein als verloren gemeldetes Buch taucht wieder auf
	await leihe(p, leser.mia, 'B-40019'); await scan(p, leser.mia); await p.locator('main tbody tr').filter({ hasText: 'Kommissar' }).getByRole('button', { name: 'Verlust oder Schaden melden' }).click(); await p.waitForTimeout(1300);
	// Ohne Preis schlägt der Server 0 € vor, und 0 € legt keine Forderung an; die Prüfung danach braucht eine.
	await p.getByRole('dialog').locator('#damage-amount').fill('12');
	await p.getByRole('dialog').getByRole('button', { name: 'Melden', exact: true }).click(); await p.waitForTimeout(1200); await still(p); await zu(p);
	await scan(p, 'B-40019'); pruefe('verlorenes Buch wieder gescannt, ohne Akte', `${await alleMeldungen()} | rot: ${await rot()} | ${querySQL("SELECT string_agg(beschreibung || ' ' || betrag || ' bezahlt ' || ist_bezahlt || ' storniert ' || (storniert_am IS NOT NULL), ', ') FROM schadensfaelle;").slice(0, 80)} | ${querySQL("SELECT ist_ausleihbar || '/' || ist_ausgesondert FROM buecher_exemplare WHERE barcode_id='B-40019'")}`, /Buch reaktiviert.*storniert true.*true\/false/s); await still(p); await zu(p);
}
if (los('geraet')) {
	frisch(); await zu(p); await still(p);
	const s = strecke('geraet', p);
	await s.stand(1, feld(p), 'Ausweis scannen');
	await scan(p, leser.mia); await still(p);
	await s.stand(2, feld(p), 'Gerät scannen');
	await scan(p, 'G-00001', 1200);
	const d = p.getByRole('dialog'); pruefe('Fenster', (await d.innerText()).replace(/\s+/g, ' '), /Zubehör prüfen Tablet 10 Zoll, Barcode G-00001\. Bitte prüfen, ob alles dabei ist: ✓ Ladekabel ✓ Stift ✓ Hülle Abbrechen Alles vollständig, weiter/);
	pruefe('nichts anzuhaken', await d.locator('input[type=checkbox]').count(), 0);
	pruefe('vor dem Klick', bei('G-00001'), 'frei');
	const k = d.getByRole('button', { name: 'Alles vollständig, weiter' });
	await s.stand(3, d.locator('ul'), 'Ist alles da?', 'oben', { rand: 4 });
	await s.stand(4, k, 'Hier klicken', 'unten', { alt: true });
	await k.click(); await p.waitForTimeout(1300);
	pruefe('danach', bei('G-00001'), 'Mia'); pruefe('Meldung', await meldung(p, 'ausgeliehen').innerText(), /„Tablet 10 Zoll“ ausgeliehen an Mia/);
	await s.stand(4, meldung(p, 'ausgeliehen'), 'Das steht dann da', 'oben');
	await still(p); await s.ende('Fertig. Das Gerät steht in der Liste.');
	await zu(p);
	await scan(p, 'G-00001', 1200); pruefe('Rückgabe ohne Ausweis: Fenster', (await d.innerText()).replace(/\s+/g, ' '), /Zubehör prüfen/); pruefe('noch bei', bei('G-00001'), 'Mia');
	await d.getByRole('button', { name: 'Abbrechen' }).click(); await p.waitForTimeout(500); pruefe('Abbrechen: bleibt bei', bei('G-00001'), 'Mia');
	await scan(p, 'G-00001', 1200); await k.click(); await p.waitForTimeout(1200); pruefe('zurück', `${bei('G-00001')} | ${await alleMeldungen()} | Akte: ${await akte(p)}`, /frei/); await still(p); await zu(p);
	await scan(p, 'G-00001', 1200); pruefe('freies Gerät ohne Akte', `${await rot()} | ${(await d.innerText({ timeout: 500 }).catch(() => 'kein Fenster'))}`, /Zubehör prüfen.*Alles vollständig, weiter/s); await zu(p); await zu(p);
	await leihe(p, leser.mia); await scan(p, leser.mia); await scan(p, 'G-00001', 1200); await k.click(); await p.waitForTimeout(1200); await zu(p); await still(p);
	await scan(p, leser.jonas); await scan(p, 'G-00001', 1200); pruefe('Gerät bei jemand anderem: Fenster', (await d.innerText({ timeout: 800 }).catch(() => 'kein Fenster')).replace(/\s+/g, ' '), /Zubehör prüfen.*Alles vollständig, weiter/s); await k.click({ timeout: 1500 }).catch(() => {}); await p.waitForTimeout(1200); pruefe('Gerät war bei Mia, Jonas offen', `${bei('G-00001')} | ${await alleMeldungen()} | rot: ${await rot()}`, /^frei \| .*wurde dort zurückgegeben\. Erneut scannen/s); await still(p); await zu(p); await zu(p);
}
if (los('lehrkraft')) {
	frisch(); await zu(p); await still(p);
	const s = strecke('lehrkraft', p);
	await s.stand(1, feld(p), 'Ausweis scannen');
	await scan(p, leser.karla);
	pruefe('Meldung', await meldung(p, 'Geladen').innerText(), /Geladen: Karla Kreide/); pruefe('Kopf', (await p.locator('main').innerText()).replace(/\s+/g, ' ').match(/Karla Kreide .{0,80}/)?.[0] ?? '', /Karla Kreide/);
	await still(p);
	await s.stand(2, feld(p), 'Buch scannen');
	await scan(p, 'B-40009'); pruefe('Buch bei', bei('B-40009'), 'Karla'); pruefe('Meldung', await meldung(p, 'ausgeliehen').innerText(), /ausgeliehen an Karla/);
	await still(p);
	const z = p.locator('main tbody tr').filter({ hasText: 'Der Wald' }).first(); pruefe('Zeile', (await z.innerText()).replace(/\s+/g, ' '), /Dauerleihe/);
	await s.stand(3, z.getByText('Dauerleihe'), 'Keine Frist', 'unten', { rand: 4 });
	pruefe('kein Knopf „Ausleihe verlängern“', await z.getByRole('button', { name: 'Ausleihe verlängern' }).count(), 0);
	pruefe('Knöpfe der Zeile', (await z.getByRole('button').evaluateAll((b) => b.map((x) => x.getAttribute('aria-label') + (x.disabled ? ' (aus)' : '')))).join(', '), /^(?!.*Ausleihe verlängern).*Rückgabedatum/s);
	pruefe('Knopf zum Sperren', await p.getByRole('button', { name: /sperren/i }).evaluateAll((b) => b.map((x) => x.innerText.trim() + (x.disabled ? ' (aus)' : ' (an)')).join(', ')), /aus/);
	await s.ende('Fertig. Das Buch bleibt bei Karla Kreide, bis es zurückkommt.');
	await zu(p); await scan(p, 'B-40009'); pruefe('Rückgabe ohne Ausweis', `${bei('B-40009')} | ${await alleMeldungen()}`, /frei/); await still(p); await zu(p);
	await scan(p, leser.karla); await scan(p, 'B-40009'); await p.locator('main tbody tr').filter({ hasText: 'Der Wald' }).first().getByRole('button', { name: 'Rückgabedatum bearbeiten' }).click({ timeout: 1500 }).then(() => pruefe('Rückgabedatum bei Lehrkraft', 'Stift ist da', /^Stift ist da$/)).catch(() => pruefe('Rückgabedatum bei Lehrkraft', 'kein Stift', /^Stift ist da$/));
	await zu(p); await zu(p); await still(p);
}
if (los('fremd')) {
	frisch(); await leihe(p, leser.jonas, 'B-40007'); await still(p); await scan(p, leser.mia); await still(p);
	const s = strecke('fremd', p);
	await s.stand(1, feld(p), 'Buch scannen');
	await scan(p, 'B-40007');
	pruefe('Buch', bei('B-40007'), 'frei'); pruefe('Meldung', await meldung(p, 'verbucht').innerText(), /„Der Wald im Winter“ war auf Jonas Winter verbucht und wurde dort zurückgegeben\. Erneut scannen, um es an Mia auszuleihen/);
	const band = p.locator('main .bg-warning-container').first(); pruefe('Zeile', (await band.innerText()).replace(/\s+/g, ' '), /Fremdrückgabe: Buch war auf Jonas Winter verbucht und wurde dort zurückgegeben und nicht auf Mia gebucht\. Erneut scannen, um es auszuleihen\./);
	await s.stand(1, band, 'Das steht dann da');
	await still(p);
	await s.stand(2, feld(p), 'Dasselbe Buch noch einmal scannen');
	await scan(p, 'B-40007'); pruefe('zweiter Scan', bei('B-40007'), 'Mia'); pruefe('Meldung', await meldung(p, 'ausgeliehen').innerText(), /ausgeliehen an Mia/);
	await s.stand(2, meldung(p, 'ausgeliehen'), 'Das steht dann da', 'oben');
	await still(p); await s.ende('Fertig. Das Buch ist jetzt bei Mia.');
	await zu(p);
}
await browser.close();
