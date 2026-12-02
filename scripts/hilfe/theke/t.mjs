// Die Bilder zu „Titel bearbeiten“: der Weg dorthin und das Formular in vier Ausschnitten. Gemessen wird
// gegen die Stellen, die in der Hilfe stehen; weicht eine ab, sagt es die Ausgabe.
import { readFileSync, writeFileSync } from 'node:fs';
import { seite, ruhe, browser, W, H, ABLAGE } from '../aufnahme/h.mjs';
const roh = (n) => `${ABLAGE}/theke/roh/${n}.png`;
// Mit einer früheren Messung (masse-titel.json) als Argument nennt die Ausgabe, welche Stelle gewandert ist.
const alt = process.argv[2] ? JSON.parse(readFileSync(process.argv[2], 'utf8')) : null;
const HF = 1960, masse = { felder: {} };
let anders = 0;
const p = await seite('leitung@schule.example');
const pz = async (l, hoehe = H) => { const r = await l.first().boundingBox().catch(() => null); return r && { x: +(r.x / W * 100).toFixed(2), y: +(r.y / hoehe * 100).toFixed(2), b: +(r.width / W * 100).toFixed(2), h: +(r.height / hoehe * 100).toFixed(2) }; };
const bild = (n) => p.screenshot({ path: roh(n), animations: 'disabled' });
const weg = async (n, l) => { masse[n] = await pz(l); const a = alt?.[n]; const gleich = !a || (masse[n] && ['x', 'y', 'b', 'h'].every((k) => Math.abs(masse[n][k] - a[k]) < 0.3)); if (!gleich) { anders++; console.log('ANDERS', n, JSON.stringify(masse[n]), 'bisher', JSON.stringify(a)); } };
const aus = p.getByRole('button', { name: 'Navigation ausklappen' }); if (await aus.count()) await aus.click();
await p.mouse.move(1000, 12); await ruhe(p, 900);
const ziel = p.locator('aside button, aside a').filter({ hasText: /^\s*Medienkatalog\s*$/ }).first();
await weg('menue', ziel); await bild('t1-menue');
await ziel.click(); await p.mouse.move(1000, 12); await ruhe(p, 900);
console.log('Reiter:', (await p.getByRole('tab').allInnerTexts()).join(' | '));
await weg('reiter', p.getByRole('tab', { name: 'Titel-Verwaltung' })); await bild('t2-katalog');
await p.getByRole('tab', { name: 'Titel-Verwaltung' }).click(); await p.mouse.move(1000, 12); await ruhe(p, 900);
await weg('titel', p.getByRole('button', { name: 'Deutsch 9' })); await bild('t3-liste');
await p.getByRole('button', { name: 'Deutsch 9' }).first().click(); await p.mouse.move(1000, 12); await ruhe(p, 900);
await bild('t4-formular');
await p.setViewportSize({ width: W, height: HF }); await ruhe(p, 900);
const felder = {
	schliessen: p.getByRole('button', { name: 'Schließen' }), speichern: p.getByRole('button', { name: 'Speichern', exact: true }),
	isbn: p.getByRole('textbox', { name: 'ISBN' }), titel: p.getByRole('textbox', { name: 'Titel', exact: true }), verlag: p.getByRole('textbox', { name: 'Verlag' }),
	schlagworte: p.getByRole('combobox', { name: 'Schlagworte' }), art: p.getByRole('group', { name: 'Art des Buchs' }), signatur: p.getByRole('combobox', { name: 'Signatur' }),
	fach: p.getByRole('combobox', { name: 'Fach' }), bestand: p.getByRole('spinbutton', { name: 'Aktueller Bestand' })
};
for (const [n, l] of Object.entries(felder)) {
	const r = await pz(l, HF), a = alt?.felder?.[n];
	masse.felder[n] = r;
	if (alt && (!a || !r || Math.abs(r.x - a.x) > 0.3 || Math.abs(r.y - a.y) > 0.3)) { anders++; console.log('ANDERS', n, JSON.stringify(r), 'bisher', JSON.stringify(a)); }
}
await p.screenshot({ path: roh('t5-felder'), animations: 'disabled' });
console.log('Stellen abweichend:', anders);
writeFileSync(`${ABLAGE}/theke/masse-titel.json`, JSON.stringify(masse));
await browser.close();
