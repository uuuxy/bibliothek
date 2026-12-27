import { afterEach, describe, expect, it, vi } from 'vitest';
import { baueNachbuchPayload, ordneNachScan } from './offlineNachbuchPayload.js';

/** @typedef {import('./offlineWarteschlange.js').OfflineEintrag} OfflineEintrag */

const FUENF_MINUTEN = 5 * 60 * 1000;

/** @param {Partial<OfflineEintrag>} felder @returns {OfflineEintrag} */
const scan = (felder) => ({
	id: 'scan',
	art: 'rueckgabe',
	barcode: 'B-10234',
	leser_id: null,
	gescannt_am: Date.now(),
	...felder
});

// Der Server bucht die Portion in ihrer Reihenfolge. Die Warteschlange ordnet nach der Wanduhr;
// sprang sie zwischen zwei Scans zurück, stünde eine Rückgabe vor ihrer Ausleihe.
describe('ordneNachScan', () => {
	afterEach(() => vi.restoreAllMocks());

	const kennungen = (/** @type {OfflineEintrag[]} */ q) => ordneNachScan(q).map((e) => e.id);

	it('ordnet nach dem Uhr-Anker, wenn die Wanduhr zwischen zwei Scans zurücksprang', () => {
		const anker = Math.round(performance.now());
		const ursprung = Math.round(performance.timeOrigin ?? 0);
		const ausleihe = scan({
			id: 'ausleihe',
			art: 'ausleihe',
			leser_id: 'L-1',
			mono: anker - 20000,
			ursprung
		});
		// Zehn Sekunden später gescannt, aber die Wanduhr ging da fünf Minuten nach.
		const rueckgabe = scan({
			id: 'rueckgabe',
			gescannt_am: Date.now() - FUENF_MINUTEN,
			mono: anker - 10000,
			ursprung
		});

		// So liefert ladeWarteschlange die beiden: nach der Wanduhr, die Rückgabe zuerst.
		const geordnet = ordneNachScan([rueckgabe, ausleihe]);
		expect(geordnet.map((e) => e.id)).toEqual(['ausleihe', 'rueckgabe']);

		const { eintraege } = baueNachbuchPayload(geordnet);
		expect(eintraege.map((e) => e.schluessel)).toEqual(['ausleihe', 'rueckgabe']);
		expect(Date.parse(eintraege[1].gescannt_am) - Date.parse(eintraege[0].gescannt_am)).toBe(10000);
	});

	// Ein Kind gibt ab, die Seite wird neu geladen, das nächste leiht dasselbe Buch aus; dann kommt
	// das Netz zurück und stellt die Uhr. Ginge die Ausleihe zuerst hinaus, nähme die Rückgabe sie
	// gleich wieder weg.
	it('hält die Reihenfolge über ein Neuladen, wenn die Wanduhr danach zurückspringt', () => {
		const jetzt = Date.now();
		const mono = Math.round(performance.now());
		const vorDemNeuladen = scan({
			id: 'vor dem Neuladen',
			gescannt_am: jetzt - 60000,
			mono: 4711,
			ursprung: 1
		});
		const danach = scan({
			id: 'danach',
			art: 'ausleihe',
			leser_id: 'L-2',
			gescannt_am: jetzt - 10000,
			mono: mono - 10000,
			ursprung: Math.round(performance.timeOrigin ?? 0)
		});
		expect(kennungen([vorDemNeuladen, danach]), 'ohne Sprung').toEqual([
			'vor dem Neuladen',
			'danach'
		]);

		const echt = Date.now.bind(Date);
		vi.spyOn(Date, 'now').mockImplementation(() => echt() - FUENF_MINUTEN);

		expect(kennungen([vorDemNeuladen, danach])).toEqual(['vor dem Neuladen', 'danach']);
		const { eintraege } = baueNachbuchPayload([vorDemNeuladen, danach]);
		const abstand = Date.parse(eintraege[1].gescannt_am) - Date.parse(eintraege[0].gescannt_am);
		expect(Math.abs(abstand - 50000), 'derselbe Sprung für beide').toBeLessThan(1000);
	});

	// Ein Scan ohne Anker kommt aus einer eingespielten Sicherung, vielleicht von einem anderen
	// Rechner: Der Sprung dieser Uhr sagt über ihn nichts.
	it('lässt den Zeitpunkt eines Scans ohne Anker stehen', () => {
		const vorhin = Date.now() - 60000;
		const echt = Date.now.bind(Date);
		vi.spyOn(Date, 'now').mockImplementation(() => echt() - FUENF_MINUTEN);

		const { eintraege } = baueNachbuchPayload([scan({ gescannt_am: vorhin })]);
		expect(Date.parse(eintraege[0].gescannt_am)).toBe(vorhin);
	});
});
