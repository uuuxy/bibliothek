// Aufnahme eines Blatts: Jeder Schritt läuft am Programm, wird an der Datenbank geprüft und als Bild mit
// markierter Stelle festgehalten. Daraus entsteht strecken.json für bau.mjs.
import { writeFileSync, readFileSync, existsSync, mkdirSync } from 'node:fs';
import { scanneWieScanner, querySQL, seedSQL, W, H, ABLAGE } from '../aufnahme/h.mjs';
const T = `${ABLAGE}/theke`;
export { seite, ruhe, browser, querySQL, seedSQL } from '../aufnahme/h.mjs';
/** Fester Ort der Aufnahmen: Ein Pfad ab dem Arbeitsordner landete in fremden Ordnern. */
export const rohPfad = (n) => `${T}/roh/${n}.png`;
const DATEI = `${T}/strecken.json`, BELEGE = `${T}/belege.json`;
mkdirSync(`${T}/roh`, { recursive: true });
const lies = (f) => (existsSync(f) ? JSON.parse(readFileSync(f, 'utf8')) : {});
let belege = [];
export function pruefe(was, ist, soll) {
	const gut = soll instanceof RegExp ? soll.test(ist) : String(ist) === String(soll);
	belege.push(`${gut ? 'ok' : 'ANDERS'}: ${was} — ${String(ist).replace(/\s+/g, ' ').slice(0, 260)}`);
	console.log((gut ? '  ok     ' : '  ANDERS ') + was + ' — ' + String(ist).replace(/\s+/g, ' ').slice(0, 260) + (gut ? '' : ` (erwartet ${soll})`));
}
export const bei = (nr) => querySQL(`SELECT coalesce(string_agg(l.vorname, ','), 'frei') FROM ausleihen a LEFT JOIN buecher_exemplare e ON e.id = a.exemplar_id LEFT JOIN geraete g ON g.id = a.geraet_id JOIN leser l ON l.id = a.schueler_id WHERE coalesce(e.barcode_id, g.barcode_id) = '${nr}' AND a.rueckgabe_am IS NULL;`);
// Alles wieder wie am Anfang: keine Ausleihe, keine Vormerkung, keine Forderung, keine Sperre.
export const frisch = () => seedSQL(`TRUNCATE ausleihen, vormerkungen, schadensfaelle, schadensersatz_bescheide, nachbuch_meldungen CASCADE;
UPDATE leser SET is_manually_blocked = false, ist_gesperrt = false, block_reason = NULL;
UPDATE buecher_exemplare SET ist_ausleihbar = true, ist_ausgesondert = false, aussonderung_grund = NULL, ausgesondert_am = NULL, zustand_notiz = NULL;
UPDATE geraete SET ist_ausleihbar = true, ist_ausgesondert = false;`);
export const leser = { mia: 'S-10001', jonas: 'S-10002', lea: 'S-10003', tim: 'S-10004', ida: 'S-10005', ben: 'S-10006', nora: 'S-10007', max: 'S-10008', finn: 'S-10009', emma: 'S-10010', karla: 'A-10011' };
export const scan = async (p, nr, ms = 1400) => { await scanneWieScanner(p, nr); await p.waitForTimeout(ms); };
export const zu = async (p) => { await p.keyboard.press('Escape'); await p.waitForTimeout(450); };
// Eine Ausleihe zur Vorbereitung, über die Theke gebucht.
export const leihe = async (p, ausweis, ...nummern) => { await scan(p, ausweis, 500); for (const n of nummern) { await scan(p, n, 500); } await zu(p); };
export const still = async (p) => { await p.evaluate(() => document.querySelectorAll('[aria-label="Schließen"]').forEach((b) => b.closest('[role=status],[role=alert]') && b.click())); await p.waitForTimeout(300); };
// Stellen, die in jedem Blatt vorkommen.
export const feld = (p) => p.locator('form:has(#omnibox-input)');
export const meldung = (p, t) => p.locator('div.fixed [role=status], div.fixed [role=alert]').filter({ hasText: t }).filter({ has: p.locator('button[aria-label="Schließen"]') });
export const akte = async (p) => (await p.locator('main h3').allInnerTexts()).map((t) => t.replace(/\s+/g, ' ').trim()).filter((t) => t !== 'Offene Ausleihen').join(',');
export const balken = (p) => p.locator('main .bg-error.text-on-error').first();

export function strecke(id, p, kopf = {}) {
	belege = [];
	const s = { b: W, h: H, bilder: [], stellen: {}, staende: [], ...kopf };
	console.log('== ' + id);
	async function bild() {
		await p.mouse.move(W - 12, 12); await p.waitForTimeout(250); await p.evaluate(() => document.fonts.ready);
		const n = `${id}-${s.bilder.length + 1}`;
		await p.screenshot({ path: rohPfad(n), animations: 'disabled' });
		s.bilder.push(n + '.webp'); return s.bilder.length - 1;
	}
	return {
		/** Ein Stand: Bild und markierte Stelle. `alt` behält das letzte Bild, nur die Stelle wechselt. */
		async stand(schritt, wo, hier, lage = 'unten', { alt = false, rand = 0, blick } = {}) {
			const nr = alt ? s.bilder.length - 1 : await bild();
			const r = await wo.first().boundingBox(); if (!r) throw new Error(`${id}: Stelle fehlt (${hier})`);
			const rund = await wo.first().evaluate((e) => Number.parseFloat(getComputedStyle(e).borderTopLeftRadius) || 4);
			const x = Math.max(0, r.x - rand), y = Math.max(0, r.y - rand), b = Math.min(W - x, r.width + 2 * rand), h = Math.min(H - y, r.height + 2 * rand);
			const pz = (v, g) => +((v / g) * 100).toFixed(2), key = 's' + s.staende.length;
			s.stellen[key] = { x: pz(x, W), y: pz(y, H), b: pz(b, W), h: pz(h, H), rund: Math.round(Math.min(rund, 999)), blick: blick ?? pz(b > W * 0.42 ? x + W * 0.16 : x + b / 2, W) };
			s.staende.push([schritt - 1, nr, key, hier, lage]);
		},
		async ende(text, { alt = false } = {}) {
			const nr = alt ? s.bilder.length - 1 : await bild();
			s.staende.push([-1, nr, '', '', '']); s.ende = text;
			const alle = lies(DATEI); alle[id] = s; writeFileSync(DATEI, JSON.stringify(alle, null, 1));
			const b = lies(BELEGE); b[id] = belege; writeFileSync(BELEGE, JSON.stringify(b, null, 1));
			console.log(`  ${s.bilder.length} Bilder, ${s.staende.length} Stände`);
		},
		pruefe
	};
}
