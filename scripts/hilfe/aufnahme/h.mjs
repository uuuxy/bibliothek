// Gemeinsames für die Aufnahmen: Anmelden, Scannen, Datenbank, Bild und Stelle. Die Instanz stellt
// frisch.sh auf; Bilder und Messungen landen in HILFE_ABLAGE, nie im Repository.
import { createRequire } from 'node:module';
export const R = new URL('../../../frontend', import.meta.url).pathname;
export const BASIS = process.env.E2E_BASE_URL ?? 'http://localhost:8101';
// Die Datenbank gehört wie BASIS der Wegwerf-Instanz: Ohne Vorgabe schriebe seedSQL in den lokalen Stack.
process.env.E2E_DB_CONTAINER ||= 'hilfe-lauf';
export const ABLAGE = process.env.HILFE_ABLAGE ?? '/tmp/hilfe-aufnahme';
const { chromium } = createRequire(R + '/package.json')('@playwright/test');
export const { uiLogin, scanneWieScanner, querySQL, seedSQL, apiPost } = await import(R + '/e2e/helpers.js');
export const W = 1180, H = 660;
export const browser = await chromium.launch({ channel: process.env.AUFNAHME_KANAL, args: ['--lang=de-DE'] });
export async function seite(email, { b = W, h = H, scale = 2 } = {}) {
	const ctx = await browser.newContext({ baseURL: BASIS, viewport: { width: b, height: h }, locale: 'de-DE', deviceScaleFactor: scale });
	const p = await ctx.newPage(); p.setDefaultTimeout(7000);
	await uiLogin(p, email); await p.mouse.move(b - 12, 12); await ruhe(p);
	return p;
}
export const ruhe = async (p, ms = 500) => { await p.waitForTimeout(ms); };
