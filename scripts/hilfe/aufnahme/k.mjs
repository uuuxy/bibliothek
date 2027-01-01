// Aufnahmen der Hilfe: karte() = eine Seite mit nummerierten Stellen, strecke() = zum Durchklicken. Jede Stelle wird am
// laufenden Programm gesucht; was nicht da ist, meldet die Ausgabe.
import { readFileSync, writeFileSync, existsSync, mkdirSync, readdirSync } from 'node:fs';
import { ruhe, browser, R, ABLAGE } from './h.mjs';
export { seite, ruhe, browser, querySQL, seedSQL, uiLogin, scanneWieScanner, BASIS } from './h.mjs';
const O = ABLAGE + '/';
mkdirSync(O + 'roh', { recursive: true });
const TEXT = R + '/src/lib/components/hilfe/text/';
const lies = (f) => (existsSync(O + f) ? JSON.parse(readFileSync(O + f, 'utf8')) : {});
const merke = (f, k, v) => { const a = lies(f); a[k] = v; writeFileSync(O + f, JSON.stringify(a, null, 1)); };
/** Das Blatt, das eine Karte oder Strecke nennt. */
export function blatt(art, name) {
	let gefunden = null;
	for (const f of readdirSync(TEXT).filter((x) => x.endsWith('.txt'))) {
		let b = null;
		for (const z of readFileSync(TEXT + f, 'utf8').split('\n')) {
			if (z.startsWith('## ')) b = { titel: z.slice(3).split(' | ')[0], schritte: [], eintraege: [], da: false };
			else if (b && z.trim() === `@ ${art} ${name}`) b.da = true;
			else if (b && /^\d+\. /.test(z)) b.schritte.push(z.replace(/^\d+\. /, ''));
			else if (b) { const m = z.match(/^([-=]) (.+?): (.+)$/); if (m) b.eintraege.push(m[2]); }
			if (b?.da) gefunden = b;
		}
	}
	if (!gefunden) throw new Error(`Kein Blatt nennt „@ ${art} ${name}“`);
	return gefunden;
}
export const geh = async (p, pfad, ms = 900) => { await p.goto(pfad); await ruhe(p, ms); };
export const reiter = async (p, n) => { await p.getByRole('tab', { name: n }).first().click(); await ruhe(p, 700); };
export const knopf = async (p, n, ms = 700) => { await p.getByRole('button', { name: n }).first().click(); await ruhe(p, ms); };
const ROLLEN = ['button', 'tab', 'textbox', 'searchbox', 'combobox', 'spinbutton', 'checkbox', 'radio', 'switch', 'link', 'menuitem', 'columnheader', 'region', 'group'];
const sichtbar = async (l) => { const n = await l.count(); for (let i = 0; i < Math.min(n, 6); i++) { if (await l.nth(i).isVisible()) return l.nth(i); } return null; };
async function finde(raum, name) {
	// Der Kopf der Spalte, nach der die Liste schon ordnet, nennt die nächste Richtung (TabelleSortierKopf).
	const kopf = name.match(/^Nach (.+) sortieren$/), richtung = kopf ? ['absteigend', 'aufsteigend'].map((r) => `Nach ${kopf[1]} ${r} sortieren`) : [];
	for (const n of [name, name + '*', ...richtung]) for (const r of ROLLEN) { const l = await sichtbar(raum.getByRole(r, { name: n, exact: true })); if (l) return l; }
	const t = await sichtbar(raum.getByText(name, { exact: true })); if (t) return t;
	return (await sichtbar(raum.getByRole('button', { name }))) ?? (await sichtbar(raum.getByText(name)));
}
const raumVon = async (p) => (await sichtbar(p.getByRole('dialog'))) ?? p.locator('#hauptinhalt');
let werkbank;
/** Das ganze Fenster, erst danach zugeschnitten: Ein clip bei der Aufnahme spiegelt an seinem Rand die Unschärfe hinter
 *  einem Fenster, und die Buchstaben stünden dort doppelt. clip in ganzen Pixeln. */
async function zugeschnitten(p, clip) {
	werkbank ??= await (await browser.newContext()).newPage();
	const f = await p.evaluate(() => devicePixelRatio), ganz = (await p.screenshot({ animations: 'disabled' })).toString('base64');
	const teil = await werkbank.evaluate(async ([png, x, y, b, h]) => {
		const c = new OffscreenCanvas(b, h); c.getContext('2d').drawImage(await createImageBitmap(await (await fetch('data:image/png;base64,' + png)).blob()), -x, -y);
		const r = new FileReader(); r.readAsDataURL(await c.convertToBlob()); await new Promise((fertig) => (r.onload = fertig)); return r.result.split(',')[1];
	}, [ganz, clip.x * f, clip.y * f, clip.width * f, clip.height * f]);
	return Buffer.from(teil, 'base64');
}
async function bilde(p, name, clip, { maus, spaeter = false } = {}) {
	if (maus) await maus.first().hover({ force: true }); else await p.mouse.move(p.viewportSize().width - 6, 6);
	await ruhe(p, 650); await p.evaluate(() => document.fonts.ready);
	await p.evaluate(() => document.querySelectorAll('[data-tooltip-blase]').forEach((e) => (e.style.visibility = 'hidden')));
	const drueber = await p.evaluate(() => {
		const f = [...document.querySelectorAll('[role=dialog]')].findLast((e) => e.getBoundingClientRect().width > 0); if (!f) return [];
		const flaeche = f.closest('.fixed') ?? f, aus = new Set();
		for (let x = 20; x < innerWidth; x += innerWidth / 30) for (let y = 10; y < innerHeight; y += innerHeight / 24) { const e = document.elementFromPoint(x, y); if (e && !e.closest('[data-tooltip-blase]') && !flaeche.contains(e) && !e.contains(flaeche) && !e.closest('[role=status],[role=alert],[role=tooltip]')) aus.add((e.closest('button,a,input')?.innerText || e.tagName + '.' + (e.className + '').slice(0, 40)).trim().slice(0, 50)); }
		return [...aus];
	});
	if (drueber.length) console.log(`  ÜBER DEM FENSTER (${name}): ${drueber.join(' | ')}`);
	writeFileSync(O + `roh/${name}.png`, spaeter ? await zugeschnitten(p, clip) : await p.screenshot({ animations: 'disabled', clip }));
}
/** ueber: { Eintrag: Locator | null }; raum: Ausschnitt, sonst das offene Fenster oder der Inhalt; luft: Rand um ihn.
 *  ecken: { Eintrag: 'unten' | 'rechts' | 'daneben' }, wo die Zahl steht, wenn sie sonst auf einer anderen oder auf Text läge;
 *  'daneben' für bloßen Text (Reiter, Überschrift), an dem die Zahl auf der Ecke den letzten Buchstaben verdeckte. */
export async function karte(p, name, { raum, ueber = {}, rand = 14, bis, fokus = false, ecken = {}, luft } = {}) {
	const b = blatt('karte', name); raum ??= await raumVon(p);
	const kasten = await raum.boundingBox(); const stellen = {}, ohne = []; let unten = 0;
	for (const e of b.eintraege) {
		const teile = e in ueber ? [ueber[e] ?? []].flat() : (await Promise.all(e.split(/, (?=[A-ZÄÖÜ+])/).map((n) => finde(raum, n)))).filter(Boolean);
		let k = null;
		for (const l of teile) { const r = await l.first().boundingBox().catch(() => null); if (r) k = k ? { x: Math.min(k.x, r.x), y: Math.min(k.y, r.y), x2: Math.max(k.x2, r.x + r.width), y2: Math.max(k.y2, r.y + r.height) } : { x: r.x, y: r.y, x2: r.x + r.width, y2: r.y + r.height }; }
		if (!k) { ohne.push(e); continue; }
		stellen[e] = k; unten = Math.max(unten, k.y2);
	}
	const H = p.viewportSize().height, B = p.viewportSize().width;
	const inhalt = (await raum.getAttribute('id')) === 'hauptinhalt', r0 = luft ?? (inhalt ? -1 : 4); const clip = { x: Math.max(0, kasten.x - r0), y: Math.max(0, kasten.y - 4) }; clip.width = Math.min(B - clip.x, kasten.width + 2 * r0);
	clip.height = Math.min(H - clip.y, bis ? (await bis.first().boundingBox()).y + (await bis.first().boundingBox()).height + rand - clip.y : Math.max(unten + rand + 14 - clip.y, 120));
	const fenster = (await raum.getAttribute('role')) === 'dialog'; if (fenster) for (const k of Object.keys(clip)) clip[k] = Math.round(clip[k]);
	const pz = (v, g) => +((v / g) * 100).toFixed(2); const aus = {};
	for (const [e, k] of Object.entries(stellen)) { const br = k.x2 - k.x, ho = k.y2 - k.y; if (k.y2 > clip.y + clip.height + 2) { ohne.push(e + ' (unter dem Rand)'); continue; } aus[e] = { x: pz(k.x - clip.x, clip.width), y: pz(k.y - clip.y, clip.height), b: pz(br, clip.width), h: pz(ho, clip.height), ecke: ecken[e] ?? (br < 60 || k.y - clip.y < 12 ? 'unten' : 'rechts') }; }
	await bilde(p, 'k-' + name, clip, { spaeter: fenster }); merke('karten.json', name, { bild: { name: 'k-' + name, b: Math.round(clip.width), h: Math.round(clip.height) }, stellen: aus });
	console.log(`Karte ${name} (${b.titel}): ${Object.keys(aus).length}/${b.eintraege.length} Stellen, ${Math.round(clip.width)}×${Math.round(clip.height)}${ohne.length ? ' · OHNE: ' + ohne.join(' ¦ ') : ''}`);
}
/** Strecke: Bilder vom Inhalt (ohne Menü), je Stand eine Stelle. links: so viel Rand links wird abgeschnitten. */
export function strecke(p, name, { links = 64, schritte } = {}) {
	const b = blatt('klick', name); const { width: B, height: H } = p.viewportSize(); const clip = { x: links, y: 0, width: B - links, height: H };
	const s = { b: clip.width, h: clip.height, bilder: [], stellen: {}, staende: [], ...(schritte ? { schritte } : {}) }; const pz = (v, g) => +((v / g) * 100).toFixed(2);
	const bild = async (maus) => { const n = `s-${name}-${s.bilder.length + 1}`; await bilde(p, n, clip, { maus, spaeter: true }); s.bilder.push(n); return s.bilder.length - 1; };
	return {
		async stand(schritt, wo, hier, lage = 'unten', { alt = false, maus } = {}) {
			if (!alt) { await wo.first().scrollIntoViewIfNeeded().catch(() => {}); } const nr = alt && s.bilder.length ? s.bilder.length - 1 : await bild(maus); const r = await wo.first().boundingBox(); if (!r) throw new Error(`${name}: Stelle fehlt (${hier})`);
			const rund = await wo.first().evaluate((e) => Number.parseFloat(getComputedStyle(e).borderTopLeftRadius) || 4);
			const x = Math.max(0, r.x - clip.x), y = Math.max(0, r.y), br = Math.min(clip.width - x, r.width), ho = Math.min(H - y, r.height), key = 's' + s.staende.length;
			s.stellen[key] = { x: pz(x, clip.width), y: pz(y, H), b: pz(br, clip.width), h: pz(ho, H), rund: Math.round(Math.min(rund, 999)), blick: pz(br > clip.width * 0.42 ? x + clip.width * 0.16 : x + br / 2, clip.width) };
			s.staende.push([schritt - 1, nr, key, hier, lage]);
			if (schritt > (schritte ?? b.schritte).length) throw new Error(`${name}: Schritt ${schritt} gibt es nicht`);
		},
		async ende(text) { const nr = await bild(); s.staende.push([-1, nr, '', '', '']); s.ende = text; merke('strecken.json', name, s); console.log(`Strecke ${name} (${b.titel}): ${s.staende.length} Stände, ${s.bilder.length} Bilder`); }
	};
}
export const tu = async (was, f) => { try { await f(); } catch (e) { console.log('!! ' + was + ': ' + e.message.split('\n').slice(0, 2).join(' ').slice(0, 260)); } };
