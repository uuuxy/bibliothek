import { strecke, seite, ruhe, scan, zu, still, leihe, frisch, bei, pruefe, akte, feld, meldung, leser, browser, balken, querySQL } from './a.mjs';
const p = await seite('mitarbeit@schule.example'); frisch();
const nur = process.argv.slice(2); const los = (n) => !nur.length || nur.includes(n);

if (los('ausleihen')) {
	frisch(); await zu(p); await still(p);
	const s = strecke('ausleihen', p);
	await s.stand(1, feld(p), 'Ausweis scannen');
	await scan(p, leser.mia); await still(p);
	pruefe('Akte offen', await akte(p), 'Mia Sommer');
	await s.stand(2, feld(p), 'Buch scannen');
	await scan(p, 'B-40007');
	pruefe('Buch bei', bei('B-40007'), 'Mia');
	pruefe('Meldung', await meldung(p, 'ausgeliehen').innerText(), /„Der Wald im Winter" ausgeliehen an Mia/);
	await s.stand(2, meldung(p, 'ausgeliehen'), 'Das steht dann da', 'oben');
	await still(p);
	await s.stand(3, feld(p), 'Nächsten Ausweis scannen');
	await scan(p, leser.jonas); await still(p);
	pruefe('nächster Ausweis öffnet die nächste Akte', await akte(p), 'Jonas Winter');
	pruefe('das Buch bleibt bei', bei('B-40007'), 'Mia');
	await s.ende('Fertig. Jetzt ist Jonas dran.');
	// Falsches Buch: noch einmal scannen gibt es zurück.
	await scan(p, leser.mia); await scan(p, 'B-40007');
	pruefe('erneut gescannt: zurückgegeben', bei('B-40007'), 'frei');
	await zu(p); await still(p);
}
if (los('zuruecknehmen')) {
	frisch(); await leihe(p, leser.mia, 'B-40007'); await still(p);
	const s = strecke('zuruecknehmen', p);
	await s.stand(1, feld(p), 'Buch scannen');
	await scan(p, 'B-40007');
	pruefe('Buch', bei('B-40007'), 'frei');
	pruefe('Meldung', await meldung(p, 'zurückgegeben').innerText(), /„Der Wald im Winter" erfolgreich zurückgegeben/);
	pruefe('Akte geht auf', await akte(p), 'Mia Sommer');
	await s.stand(2, meldung(p, 'zurückgegeben'), 'Das steht dann da', 'oben');
	await still(p);
	await s.stand(3, p.getByRole('button', { name: /schließen/i }).first(), 'Escape drücken oder hier klicken', 'unten');
	await zu(p);
	pruefe('Akte zu', await akte(p), '');
	await s.ende('Fertig. Das Feld ist frei für das nächste Buch.');
	// Gegenprobe zum Hinweis: ohne Escape geht das nächste freie Buch an Mia.
	await leihe(p, leser.mia, 'B-40007'); await scan(p, 'B-40007'); await scan(p, 'B-40004');
	pruefe('ohne Escape: freies Buch danach bei', bei('B-40004'), 'Mia');
	await zu(p); await still(p);
}
if (los('ohneausweis')) {
	frisch(); await still(p);
	const s = strecke('ohneausweis', p);
	await s.stand(1, feld(p), 'Namen tippen');
	await p.locator('#omnibox-input').pressSequentially('som', { delay: 60 }); await p.waitForTimeout(1300);
	const treffer = p.getByRole('option', { name: /Mia Sommer/ });
	pruefe('Treffer', await treffer.innerText(), /Mia Sommer\s+07A\s+S-10001/);
	await s.stand(2, treffer, 'Hier klicken');
	await treffer.click(); await ruhe(p, 900);
	pruefe('Akte offen', await akte(p), 'Mia Sommer');
	await s.ende('Fertig. Die Akte ist offen, du kannst Bücher scannen.');
	await zu(p);
	await p.locator('#omnibox-input').pressSequentially('som', { delay: 60 }); await p.waitForTimeout(1300); await p.keyboard.press('ArrowDown'); await p.keyboard.press('Enter'); await ruhe(p, 900);
	pruefe('auch mit Pfeil nach unten und Enter', await akte(p), 'Mia Sommer'); await zu(p); await still(p);
	await p.locator('#omnibox-input').pressSequentially('07A', { delay: 60 }); await p.waitForTimeout(1300); pruefe('Suche nach der Klasse', (await p.getByRole('option').allInnerTexts()).map((t) => t.replace(/\s+/g, ' ')).join(' | ') || 'kein Treffer', /^kein Treffer$/); await zu(p);
	for (const t of ['sommer mia', 'mia', 'S-10001']) { await p.locator('#omnibox-input').pressSequentially(t, { delay: 60 }); await p.waitForTimeout(1300); pruefe(`Suche „${t}“`, (await p.getByRole('option').allInnerTexts()).map((x) => x.replace(/\s+/g, ' ')).join(' | ') || 'kein Treffer', /Mia Sommer/); await zu(p); }
}
if (los('akteschliessen')) {
	frisch(); await leihe(p, leser.mia, 'B-40007'); await scan(p, leser.mia); await still(p);
	const s = strecke('akteschliessen', p);
	const kreuz = p.getByRole('button', { name: /schließen/i }).first();
	pruefe('Name des Kreuzes', await kreuz.getAttribute('aria-label'), /schließen/);
	await s.stand(1, kreuz, 'Hier klicken');
	await kreuz.click(); await p.waitForTimeout(500);
	pruefe('Akte zu', await akte(p), ''); pruefe('Cursor im Scanfeld', await p.evaluate(() => document.activeElement?.id), 'omnibox-input');
	await s.ende('Fertig. Die Theke ist leer.');
	await scan(p, leser.mia); await p.locator('#omnibox-input').pressSequentially('abc'); await zu(p);
	pruefe('Escape schließt die Akte und leert das Feld', `${await akte(p)}|${await p.locator('#omnibox-input').inputValue()}`, '|');
}
await browser.close();
