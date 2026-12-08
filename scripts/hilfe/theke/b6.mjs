import { rohPfad, strecke, seite, ruhe, zu, still, leihe, frisch, bei, pruefe, akte, feld, meldung, leser, browser, balken, querySQL, seedSQL, scan as scanNetz } from './a.mjs';
const nur = process.argv.slice(2); const los = (n) => !nur.length || nur.includes(n);
const TOENE = new Map([['1320,880', 'zwei Töne abwärts'], ['880,1320', 'zwei Töne aufwärts'], ['220,180', 'Fehlerton']]);
const alle = (q) => q.locator('[role=status], [role=alert]').allInnerTexts().then((x) => x.map((t) => t.replace(/\s+/g, ' ').trim()).filter((t) => t.length > 5).join(' ## '));
const rot = (q) => balken(q).innerText({ timeout: 800 }).catch(() => '').then((t) => t.replace(/\s+/g, ' '));
// Ohne Netz über die Tastatur: Eine zusätzliche Sitzung des Werkzeugs schaltete sonst das Netz-Zeichen des Browsers um.
const tippe = async (p, nr, ms = 1400) => { await p.locator('#omnibox-input').focus(); await p.keyboard.type(nr, { delay: 1 }); await p.keyboard.press('Enter'); await p.waitForTimeout(ms); };
// Das Band ohne Netz (layout/OfflineAnzeige.svelte), erkannt an Rolle und je Zustand einem festen Teil seines Satzes: Die Lage ändert sich mit der Gestaltung, Rolle und Klasse teilt es mit den Hinweisen an der Theke.
const band = (p) => p.getByRole('status').filter({ hasText: /Keine Verbindung\. Scannen|noch nicht im System|aus dem Nachbuchen|darf an der Theke nicht buchen|sich nicht buchen:|Warteschlange nicht lesbar/ });
if (los('farben')) {
	// Der Rand leuchtet 300 ms, das Feld 1 s: Für das Bild laufen diese Zeitgeber nicht ab.
	const p = await seite('mitarbeit@schule.example'); frisch();
	await p.addInitScript(() => { const w = window.setTimeout; window.setTimeout = (f, ms, ...a) => (window.__halt && ms >= 250 && ms <= 1100 ? 0 : w(f, ms, ...a)); });
	await p.reload(); await ruhe(p, 2500); await p.addStyleTag({ content: '.screen-flash{animation:none!important;opacity:1!important}' });
	const foto = async (n) => { await ruhe(p, 900); await p.mouse.move(1168, 12); await p.screenshot({ path: rohPfad(n) }); console.log('  ', n, await alle(p), '| rot:', await rot(p), '| Leuchten:', await p.evaluate(() => document.querySelector('.screen-flash')?.className)); };
	await leihe(p, leser.jonas, 'B-40025'); await scanNetz(p, leser.mia); await still(p);
	await p.evaluate(() => (window.__halt = true)); await scanNetz(p, 'B-40007', 200); await foto('farbe-gruen');
	await p.reload(); await ruhe(p, 2500); await p.addStyleTag({ content: '.screen-flash{animation:none!important;opacity:1!important}' }); await scanNetz(p, leser.mia); await still(p);
	await p.evaluate(() => (window.__halt = true)); await scanNetz(p, 'B-40025', 200); await foto('farbe-orange');
	await p.reload(); await ruhe(p, 2500); await p.addStyleTag({ content: '.screen-flash{animation:none!important;opacity:1!important}' }); await scanNetz(p, leser.mia); await still(p);
	await p.evaluate(() => (window.__halt = true)); await scanNetz(p, 'B-99999', 200); await foto('farbe-rot');
	await p.context().close();
}
if (los('toene')) {
	// Welcher Ton bei welchem Vorgang: Die Tonhöhen werden mitgeschrieben.
	const p = await seite('mitarbeit@schule.example', { scale: 1 }); frisch();
	await p.addInitScript(() => { window.__toene = []; const o = OscillatorNode.prototype.start; OscillatorNode.prototype.start = function (...a) { window.__toene.push([this.type, this.frequency.value]); return o.apply(this, a); }; const s = AudioParam.prototype.setValueAtTime; AudioParam.prototype.setValueAtTime = function (v, t) { window.__werte ??= []; window.__werte.push(Math.round(v * 100) / 100); return s.call(this, v, t); }; window.__farben = []; new MutationObserver((m) => m.forEach((x) => x.addedNodes.forEach((n) => n.className && String(n.className).includes('screen-flash--') && window.__farben.push(/screen-flash--(\w+)/.exec(String(n.className))[1])))).observe(document, { childList: true, subtree: true }); });
	await p.reload(); await ruhe(p, 2500);
	const ton = async (was, f) => { await p.evaluate(() => { window.__werte = []; window.__farben = []; }); await f(); await p.waitForTimeout(300); const [w, fa] = await p.evaluate(() => [window.__werte.filter((x) => x > 100), window.__farben]); const name = TOENE.get(w.join()) ?? (w.join() || 'kein Ton'); console.log(`  ${was}: ${name}, Rand ${fa.join('+') || 'ohne'}`); };
	await leihe(p, leser.jonas, 'B-40025', 'B-40026'); await ton('Ausweis', () => scanNetz(p, leser.mia)); await ton('Ausleihe', () => scanNetz(p, 'B-40007')); await ton('Rückgabe', () => scanNetz(p, 'B-40007')); await ton('Buch bei jemand anderem', () => scanNetz(p, 'B-40025'));
	await ton('unbekanntes Buch', () => scanNetz(p, 'B-99999')); await ton('unbekannter Ausweis', () => scanNetz(p, 'S-99999')); await ton('Lehrkraft', () => scanNetz(p, leser.karla)); await zu(p);
	await ton('freies Buch ohne Akte', () => scanNetz(p, 'B-40004')); await scanNetz(p, leser.mia); await ton('Gerät, Fenster', () => scanNetz(p, 'G-00001')); await ton('Scan bei offenem Fenster', () => scanNetz(p, 'B-40004')); await ton('Alles vollständig', async () => { await p.getByRole('button', { name: /Alles vollst/ }).click(); await p.waitForTimeout(1000); }); await zu(p);
	seedSQL(`UPDATE leser SET is_manually_blocked = true, block_reason = 'x' WHERE barcode_id = 'S-10006';`); await scanNetz(p, leser.ben); await ton('blockiert', () => scanNetz(p, 'B-40004')); await zu(p); await zu(p);
	seedSQL("INSERT INTO vormerkungen (titel_id, schueler_id) SELECT t.id, l.id FROM buecher_titel t, leser l WHERE t.titel='Sternenfahrt' AND l.barcode_id='S-10007';"); await ton('vorgemerktes Buch zurück', () => scanNetz(p, 'B-40026')); await zu(p); await zu(p);
	await p.getByRole('button', { name: 'Schnellrückgabe' }).click(); await ton('Schnellrückgabe, nicht verliehen', () => scanNetz(p, 'B-40004')); await scanNetz(p, leser.mia); await scanNetz(p, 'B-40008'); await zu(p); await p.getByRole('button', { name: 'Schnellrückgabe' }).click(); await ton('Schnellrückgabe, verliehen', () => scanNetz(p, 'B-40008')); await zu(p);
	await scanNetz(p, leser.finn); await scanNetz(p, 'B-40010'); await ton('Schulbuch zweimal', () => scanNetz(p, 'B-40011')); await zu(p);
	await p.context().setOffline(true); await ruhe(p, 2500); await ton('ohne Netz: Ausweis', () => tippe(p, leser.mia)); await ton('ohne Netz: Buch', () => tippe(p, 'B-40013')); await ton('ohne Netz: Gerät', () => tippe(p, 'G-00001')); await ton('ohne Netz: unklare Nummer', () => tippe(p, '12345'));
	await p.context().close();
}
if (los('ohnenetz')) {
	const p = await seite('mitarbeit@schule.example'); frisch(); await p.reload(); await ruhe(p, 2500); await leihe(p, leser.jonas, 'B-40013'); await still(p); await ruhe(p, 1500);
	await p.context().setOffline(true); await ruhe(p, 3000);
	const s = strecke('ohnenetz', p);
	pruefe('Band', (await band(p).innerText()).replace(/\s+/g, ' '), /Keine Verbindung\. Scannen geht weiter, die Buchungen folgen von selbst\./);
	await s.stand(1, band(p), 'Das steht oben');
	await s.stand(2, feld(p), 'Ausweis scannen', 'unten', { alt: true });
	await tippe(p, leser.mia); pruefe('Ausweis', await meldung(p, 'gemerkt').innerText(), /Ohne Netz gemerkt: Ausweis „S-10001"\. Die folgenden Bücher werden ihm zugeordnet\./); pruefe('keine Akte', await akte(p), '');
	await s.stand(2, meldung(p, 'gemerkt'), 'Das steht dann da', 'oben');
	await still(p); await s.stand(3, feld(p), 'Buch scannen');
	await tippe(p, 'B-40007'); pruefe('Buch', await meldung(p, 'gespeichert').innerText(), /Offline: Aktion für „B-40007“ gespeichert/); pruefe('Band', (await band(p).innerText()).replace(/\s+/g, ' '), /1 Vorgang nur auf diesem Rechner, noch nicht im System\. Sobald die Verbindung zurück ist, geschieht das von selbst\. Vorher bitte sichern\./);
	await s.stand(3, meldung(p, 'gespeichert'), 'Das steht dann da', 'oben');
	await still(p); await s.stand(4, band(p), 'Das steht oben');
	// Sicherung speichern: was dabei herauskommt
	const [dl] = await Promise.all([p.waitForEvent('download', { timeout: 5000 }).catch(() => null), band(p).getByRole('button', { name: 'Sicherung speichern' }).click()]); await ruhe(p, 800); console.log('  Sicherung:', dl ? dl.suggestedFilename() : 'kein Download', '|', await alle(p));
	// Rückgabe nach einem Ausweis: über die Schnellrückgabe
	await still(p); await p.getByRole('button', { name: 'Schnellrückgabe' }).click(); await ruhe(p, 400); await tippe(p, 'B-40013'); console.log('  Rückgabe über Schnellrückgabe:', await alle(p)); await p.getByRole('button', { name: 'Schnellrückgabe' }).click(); await still(p);
	const t0 = Date.now(); await p.context().setOffline(false);
	for (let i = 0; i < 80; i++) { await p.waitForTimeout(1000); if (!(await band(p).count())) break; }
	console.log(`  Band weg nach ${((Date.now() - t0) / 1000).toFixed(0)} s | ${await alle(p)}`);
	pruefe('gebucht', `${bei('B-40007')} ${bei('B-40013')}`, 'Mia frei');
	await s.ende('Fertig. Die Verbindung ist zurück, alles ist gebucht.');
	await p.context().close();
}
if (los('nachbuchen')) {
	const p = await seite('mitarbeit@schule.example'); frisch(); await p.reload(); await ruhe(p, 2500); await leihe(p, leser.jonas, 'B-40013'); await still(p); await ruhe(p, 1500);
	await p.context().setOffline(true); await ruhe(p, 3000); await tippe(p, leser.mia); await tippe(p, 'B-40013'); await p.context().setOffline(false);
	for (let i = 0; i < 80; i++) { await p.waitForTimeout(1000); if (/Nachbuchen/.test(await band(p).innerText().catch(() => ''))) break; }
	console.log('  nach dem Nachbuchen:', await alle(p)); await ruhe(p, 1500);
	await p.screenshot({ path: rohPfad('nachbuchen-meldung'), animations: 'disabled' }); await still(p);
	const s = strecke('nachbuchen', p); const k = band(p).getByRole('button', { name: '1 Meldung' });
	pruefe('Band', (await band(p).innerText()).replace(/\s+/g, ' '), /1 Buchung aus dem Nachbuchen braucht einen Blick/);
	await s.stand(1, k, 'Hier klicken');
	await k.click(); await ruhe(p, 900); const d = p.getByRole('dialog'); const z = d.locator('tbody tr').first();
	pruefe('Fenster', (await d.innerText()).replace(/\s+/g, ' '), /Meldungen aus dem Nachbuchen/); console.log('  ', (await z.innerText()).replace(/\s+/g, ' '));
	await p.evaluate(() => document.activeElement?.blur()); await ruhe(p, 500); await s.stand(2, z, 'Buch, Person und was geschah', 'oben');
	await s.stand(3, z.getByRole('button', { name: 'Erledigt' }), 'Hier klicken', 'unten', { alt: true });
	await z.getByRole('button', { name: 'Erledigt' }).click(); await ruhe(p, 1200); pruefe('danach', (await d.innerText()).replace(/\s+/g, ' ').slice(-60), /Nichts offen/); pruefe('quittiert', querySQL("SELECT count(*) FROM nachbuch_meldungen WHERE quittiert_am IS NOT NULL"), '1');
	await s.stand(4, d.getByRole('button', { name: 'Schließen' }).first(), 'Hier klicken');
	await d.locator('label').filter({ hasText: 'Auch erledigte zeigen' }).click(); await ruhe(p, 900); console.log('  auch erledigte:', (await d.innerText()).replace(/\s+/g, ' ').slice(-160)); await d.locator('label').filter({ hasText: 'Auch erledigte zeigen' }).click(); await ruhe(p, 600);
	await zu(p); await ruhe(p, 600); pruefe('Band weg', await band(p).count(), 0);
	await s.ende('Fertig. Das Band ist weg.');
	await p.context().close();
	const h = await seite('helfer@schule.example', { scale: 1 }); seedSQL("UPDATE nachbuch_meldungen SET quittiert_am = NULL, quittiert_von = NULL"); await h.reload(); await ruhe(h, 3500); pruefe('Helfer sieht', await alle(h), /Bitte die Bibliothek ansprechen/); pruefe('Helfer ohne Knopf „Meldung“', await band(h).getByRole('button', { name: /Meldung/ }).count(), 0); await h.context().close();
}
if (los('abgeschrieben')) {
	// Ein verloren gemeldetes Buch kommt ohne Netz zurück, und einmal geht nur die Antwort am Netz verloren.
	const p = await seite('mitarbeit@schule.example', { scale: 1 }); frisch(); await p.reload(); await ruhe(p, 2500);
	// Verloren gemeldet über die Maske an der Theke, wie es ein Mensch tut.
	const verliere = async (nr, wer) => { await scanNetz(p, wer, 700); await scanNetz(p, nr, 1000); await still(p); await p.locator('main tbody tr').filter({ hasText: querySQL(`SELECT t.titel FROM buecher_titel t JOIN buecher_exemplare e ON e.titel_id = t.id WHERE e.barcode_id = '${nr}';`).trim() }).first().getByRole('button', { name: 'Verlust oder Schaden melden' }).click(); await p.waitForTimeout(1300); await p.getByRole('dialog').getByRole('button', { name: 'Melden', exact: true }).click(); await p.waitForTimeout(1300); await still(p); await zu(p); };
	await verliere('B-40019', leser.mia); await verliere('B-40020', leser.ida); await still(p); await zu(p); await ruhe(p, 800);
	const meldungen = () => querySQL("SELECT string_agg(ergebnis || ' [' || coalesce(grund, '') || ']', ' ## ' ORDER BY gescannt_am) FROM nachbuch_meldungen WHERE quittiert_am IS NULL");
	await p.getByRole('button', { name: 'Schnellrückgabe' }).click(); await p.context().setOffline(true); await ruhe(p, 3000); await tippe(p, 'B-40019'); await p.context().setOffline(false);
	for (let i = 0; i < 80 && !/nur_reaktiviert/.test(meldungen()); i++) await p.waitForTimeout(1000);
	pruefe('verlorenes Buch ohne Netz zurück', meldungen(), /^nur_reaktiviert \[.*Buch war abgeschrieben/s);
	pruefe('wieder im Bestand', querySQL("SELECT ist_ausleihbar || '/' || ist_ausgesondert FROM buecher_exemplare WHERE barcode_id = 'B-40019';"), /^true\/false$/);
	await p.getByRole('button', { name: 'Schnellrückgabe' }).click(); await zu(p); await still(p); seedSQL('DELETE FROM nachbuch_meldungen;');
	// Die Antwort geht verloren: Der Server bucht, der Rechner erfährt es nicht und schickt beim Nachbuchen noch einmal.
	await scanNetz(p, leser.finn); await still(p);
	let verloren = 0; const weg = async (r) => { if (r.request().method() === 'POST' && !verloren) { verloren++; await r.fetch().catch(() => {}); return r.abort('connectionreset'); } return r.continue(); };
	await p.route('**/api/**', weg); await scanNetz(p, 'B-40020'); await p.unroute('**/api/**', weg);
	for (let i = 0; i < 90 && !/nur_reaktiviert/.test(meldungen()); i++) await p.waitForTimeout(1000);
	pruefe('Antwort ging verloren', String(verloren), /^1$/);
	pruefe('Meldung nennt die fehlende Ausleihe', meldungen(), /^nur_reaktiviert \[.*Ausgeliehen ist es nicht\./s);
	pruefe('ausgeliehen ist es nicht', bei('B-40020'), 'frei');
	await p.reload(); await ruhe(p, 3000); await band(p).getByRole('button', { name: /Meldung/ }).first().click(); await ruhe(p, 900);
	pruefe('So steht es in der Liste', (await p.getByRole('dialog').innerText()).replace(/\s+/g, ' '), /Buch war abgeschrieben und ist wieder im Umlauf.*Ausgeliehen ist es nicht/s);
	await p.context().close();
}
await browser.close();
