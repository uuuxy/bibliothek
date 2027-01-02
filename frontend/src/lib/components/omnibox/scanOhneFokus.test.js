import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import {
	istTippzeichen,
	meldeUebrigeScans,
	nimmScansAn,
	nimmtTastenAn,
	tasteInsScanfeld,
	thekenTasten
} from './scanOhneFokus.js';
import { bestaetigen, bestaetigungStore } from '../../stores/bestaetigung.svelte.js';
import { leerlaufSperre } from '../../stores/leerlaufSperre.svelte.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { spieleFehlerton } from '../../utils/audio.js';
import { scanSchutz } from '../../utils/scanSchutz.js';
import { tippe as tippeMitEnter } from '../../utils/scanTippen.js';
import { escapeSchliesst } from '../ui/escapeSchliesst.js';

vi.mock('../../utils/audio.js', () => ({ spieleFehlerton: vi.fn() }));

// Die Theke lenkt ein getipptes Zeichen ins Scanfeld, wenn es sonst ins Leere fiele. Wo die
// Tastatur einem anderen gehört — Feld, Dialog, offenes Menü, laufende Buchung —, bleibt sie
// dort. Den Weg im Browser prüft e2e/kiosk-scannerfokus.spec.js; jsdom kennt keine Lage der
// Elemente, deshalb steht elementFromPoint hier als Attrappe.

/** @param {string} key @param {KeyboardEventInit} [mehr] */
const taste = (key, mehr = {}) => new KeyboardEvent('keydown', { key, ...mehr });

describe('istTippzeichen', () => {
	it('nimmt Buchstaben, Ziffern und den Bindestrich eines Barcodes', () => {
		for (const k of ['B', 'b', '7', '-']) expect(istTippzeichen(taste(k))).toBe(true);
		expect(istTippzeichen(taste('B', { shiftKey: true }))).toBe(true);
	});

	it('lässt Leertaste, Steuertasten und Kürzel beim Element', () => {
		for (const k of [' ', 'Enter', 'Tab', 'Escape', 'ArrowDown', 'Shift', 'Dead'])
			expect(istTippzeichen(taste(k))).toBe(false);
		expect(istTippzeichen(taste('c', { ctrlKey: true }))).toBe(false);
		expect(istTippzeichen(taste('c', { metaKey: true }))).toBe(false);
		expect(istTippzeichen(taste('q', { altKey: true }))).toBe(false);
	});
});

describe('istTippzeichen: das keydown, mit dem Chrome ein Feld ausfüllt', () => {
	it('hat keine Taste und ist kein Zeichen', () => {
		expect(istTippzeichen(/** @type {any} */ (new Event('keydown')))).toBe(false);
	});
});

describe('nimmtTastenAn', () => {
	/** @param {string} html */
	const element = (html) => {
		document.body.innerHTML = html;
		return document.querySelector('[data-ziel]');
	};
	afterEach(() => (document.body.innerHTML = ''));

	it('Felder, Auswahllisten und Menüs behalten die Tastatur', () => {
		for (const html of [
			'<input data-ziel />',
			'<input type="date" data-ziel />',
			'<textarea data-ziel></textarea>',
			'<button role="combobox" data-ziel></button>',
			'<div role="listbox"><div role="option" tabindex="0" data-ziel></div></div>',
			'<div role="menu"><button role="menuitem" data-ziel></button></div>'
		])
			expect(nimmtTastenAn(element(html)), html).toBe(true);
	});

	it('Knöpfe, Reiter, Kästchen, Treffer der Theke und die leere Seite tippen nichts', () => {
		for (const html of [
			'<button data-ziel></button>',
			'<button role="tab" data-ziel></button>',
			'<input type="checkbox" data-ziel />',
			'<main tabindex="-1" data-ziel></main>',
			'<div id="omnibox-dropdown" role="listbox"><div role="option" tabindex="-1" data-ziel></div></div>'
		])
			expect(nimmtTastenAn(element(html)), html).toBe(false);
		expect(nimmtTastenAn(null)).toBe(false);
	});
});

describe('tasteInsScanfeld', () => {
	/** @type {HTMLInputElement} */
	let feld;
	/** @type {HTMLButtonElement} */
	let knopf;

	beforeEach(() => {
		document.body.innerHTML =
			'<input id="omnibox-input" role="combobox" /><button id="knopf">Bezahlt</button><input id="grund" />';
		feld = /** @type {HTMLInputElement} */ (document.getElementById('omnibox-input'));
		knopf = /** @type {HTMLButtonElement} */ (document.getElementById('knopf'));
		document.elementFromPoint = () => feld;
	});
	afterEach(() => (document.body.innerHTML = ''));

	const bereit = () => true;

	it('holt den Fokus vom Knopf ins Scanfeld', () => {
		knopf.focus();
		tasteInsScanfeld(taste('B'), bereit);
		expect(document.activeElement).toBe(feld);
	});

	it('holt ihn auch, wenn nichts den Fokus hat', () => {
		tasteInsScanfeld(taste('4'), bereit);
		expect(document.activeElement).toBe(feld);
	});

	it('holt ihn in das Feld, das die Seite nennt', () => {
		const stapel = /** @type {HTMLInputElement} */ (document.getElementById('grund'));
		document.elementFromPoint = () => stapel;
		knopf.focus();
		tasteInsScanfeld(taste('B'), bereit, 'grund');
		expect(document.activeElement).toBe(stapel);
	});

	it('lässt ein anderes Feld tippen', () => {
		const grund = /** @type {HTMLInputElement} */ (document.getElementById('grund'));
		grund.focus();
		tasteInsScanfeld(taste('B'), bereit);
		expect(document.activeElement).toBe(grund);
	});

	it('wartet, solange eine Buchung läuft oder ein Dialog der Theke offen ist', () => {
		knopf.focus();
		tasteInsScanfeld(taste('B'), () => false);
		expect(document.activeElement).toBe(knopf);
	});

	it('bleibt weg, wenn etwas über dem Scanfeld liegt', () => {
		knopf.focus();
		document.elementFromPoint = () => document.body;
		tasteInsScanfeld(taste('B'), bereit);
		expect(document.activeElement).toBe(knopf);
	});

	it('bleibt weg, solange ein Menü offen ist', () => {
		document.body.insertAdjacentHTML('beforeend', '<div role="menu"></div>');
		knopf.focus();
		tasteInsScanfeld(taste('B'), bereit);
		expect(document.activeElement).toBe(knopf);
	});

	it('holt ihn bei offener Trefferliste: Sie gehört zum Scanfeld', () => {
		document.body.insertAdjacentHTML(
			'beforeend',
			'<div id="omnibox-dropdown" role="listbox"></div>'
		);
		tasteInsScanfeld(taste('B'), bereit);
		expect(document.activeElement).toBe(feld);
	});

	it('lässt Enter und Kürzel beim Knopf', () => {
		knopf.focus();
		tasteInsScanfeld(taste('Enter'), bereit);
		tasteInsScanfeld(taste('c', { ctrlKey: true }), bereit);
		expect(document.activeElement).toBe(knopf);
	});
});

// Was nach einem Enter geschieht, hängt daran, wer getippt hat (omniboxEingabe.svelte.js): Ein Scan,
// den niemand kennt, gibt den Fehlerton, ein getippter Name behält seine Trefferliste.
describe('thekenTasten: wer hat das Enter geschickt?', () => {
	/** @type {HTMLInputElement} */
	let feld;
	const theke = {
		scanfeldBereit: () => true,
		rueckfrageOffen: () => false,
		scanBeiRueckfrage: vi.fn(),
		vomScanner: false
	};
	/** @type {boolean[]} */
	let beimAbschicken;
	const tasten = thekenTasten(theke);

	beforeEach(() => {
		document.body.innerHTML = '<form><input id="omnibox-input" /></form>';
		feld = /** @type {HTMLInputElement} */ (document.getElementById('omnibox-input'));
		document.elementFromPoint = () => feld;
		beimAbschicken = [];
		feld.form?.addEventListener('submit', (e) => {
			e.preventDefault();
			beimAbschicken.push(theke.vomScanner);
		});
		window.addEventListener('keydown', tasten, true);
	});
	afterEach(() => {
		window.removeEventListener('keydown', tasten, true);
		document.body.innerHTML = '';
	});

	it('der Scanner am Ende eines Scans, der Mensch nach getipptem Text', () => {
		tippeMitEnter(feld, '4006381333931');
		tippeMitEnter(feld, 'Mustermann', 120);
		tippeMitEnter(feld, 'B-4711');

		expect(beimAbschicken).toEqual([true, false, true]);
	});

	it('der Scanner auch dann, wenn erst das erste Zeichen dem Feld den Fokus gibt', () => {
		tippeMitEnter(document.body, 'B-4711');

		expect(theke.vomScanner).toBe(true);
	});
});

// Eine Rückfrage der Theke (Sperre, Vormerkung, Zubehör) hat den Fokus auf einem Knopf, und
// ein Scan endet mit Enter: Er drückte den Knopf, die Rückfrage war weg, gebucht war nichts.
// Den Weg im Browser prüft e2e/theke-scan-reihe.spec.js.
describe('thekenTasten: ein Scan bei offener Rückfrage', () => {
	/** @type {HTMLInputElement} */
	let feld;
	/** @type {HTMLButtonElement} */
	let knopf;
	let offen = false;
	const scanBeiRueckfrage = vi.fn();
	const amKnopf = vi.fn();
	/** @type {(e: KeyboardEvent) => void} */
	let tasten;

	beforeEach(() => {
		document.body.innerHTML =
			'<input id="omnibox-input" role="combobox" /><button id="knopf">Verstanden</button>';
		feld = /** @type {HTMLInputElement} */ (document.getElementById('omnibox-input'));
		knopf = /** @type {HTMLButtonElement} */ (document.getElementById('knopf'));
		document.elementFromPoint = () => feld;
		knopf.addEventListener('keydown', amKnopf);
		offen = false;
		vi.clearAllMocks();
		tasten = thekenTasten({
			scanfeldBereit: () => !offen,
			rueckfrageOffen: () => offen,
			scanBeiRueckfrage,
			vomScanner: false
		});
		window.addEventListener('keydown', tasten, true);
	});
	afterEach(() => {
		window.removeEventListener('keydown', tasten, true);
		document.body.innerHTML = '';
	});

	/** @param {HTMLElement} ziel @param {string} key @param {number} zeit */
	function druecke(ziel, key, zeit) {
		const e = new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true });
		Object.defineProperty(e, 'timeStamp', { value: zeit });
		ziel.dispatchEvent(e);
		return e;
	}
	/** Tippt im Abstand eines Scanners. @param {HTMLElement} ziel @param {string} text @param {number} ab */
	const tippe = (ziel, text, ab) => [...text].forEach((key, i) => druecke(ziel, key, ab + i * 5));

	it('hält das Enter an, bevor der Knopf es bekommt, und meldet den Scan', () => {
		offen = true;
		knopf.focus();

		tippe(knopf, 'B-100045', 1000);
		const enter = druecke(knopf, 'Enter', 1040);

		expect(enter.defaultPrevented, 'das Enter drückte den Knopf').toBe(true);
		expect(amKnopf, 'acht Zeichen, kein Enter').toHaveBeenCalledTimes(8);
		expect(scanBeiRueckfrage).toHaveBeenCalledTimes(1);
		expect(document.activeElement, 'die Rückfrage behält die Tastatur').toBe(knopf);
	});

	it('zählt den Scan ganz, wenn die Rückfrage mittendrin aufgeht', () => {
		feld.focus();
		tippe(feld, 'B-100', 1000);
		// Die Antwort auf den Scan davor ist da: Die Rückfrage geht auf und nimmt den Fokus.
		offen = true;
		knopf.focus();
		tippe(knopf, '045', 1025);
		const enter = druecke(knopf, 'Enter', 1040);

		expect(enter.defaultPrevented, 'drei Zeichen im Dialog reichen allein nicht').toBe(true);
		expect(scanBeiRueckfrage).toHaveBeenCalledTimes(1);
	});

	it('lässt das Enter eines Menschen durch, auch gleich nach einem Scan', () => {
		offen = true;
		knopf.focus();
		tippe(knopf, 'B-100045', 1000);
		druecke(knopf, 'Enter', 1040);
		amKnopf.mockClear();

		const enter = druecke(knopf, 'Enter', 3000);

		expect(enter.defaultPrevented).toBe(false);
		expect(amKnopf, 'der Knopf bekommt das Enter').toHaveBeenCalledTimes(1);
		expect(scanBeiRueckfrage, 'nur der Scan davor').toHaveBeenCalledTimes(1);
	});

	it('lässt ohne Rückfrage das Enter eines Scans im Scanfeld', () => {
		feld.focus();
		tippe(feld, 'B-100045', 1000);
		const enter = druecke(feld, 'Enter', 1040);

		expect(enter.defaultPrevented, 'das Scanfeld bucht').toBe(false);
		expect(scanBeiRueckfrage).not.toHaveBeenCalled();
	});

	it('lenkt ein Zeichen weiter ins Scanfeld, wenn keine Rückfrage offen ist', () => {
		knopf.focus();
		druecke(knopf, 'B', 1000);
		expect(document.activeElement).toBe(feld);
	});
});

// „Anfragen“ hat kein Scanfeld. Den Weg im Browser prüft e2e/zuruecklegen.spec.js.
describe('nimmScansAn: ein Scan zählt, wo auch immer der Cursor steht', () => {
	const beiScan = vi.fn();
	const scanInsFenster = vi.fn();
	/** @type {(() => void)[]} */
	let danach = [];
	/** @param {string} id */
	const element = (id) => /** @type {HTMLInputElement} */ (document.getElementById(id));
	/** Wie ein Dialog, solange er offen steht. */
	const oeffneFenster = () => danach.push(escapeSchliesst(() => {})());

	beforeEach(() => {
		vi.clearAllMocks();
		document.body.innerHTML = '<button id="knopf">Im Regal</button><input id="notiz" />';
		element('knopf').focus();
		danach = [nimmScansAn(beiScan, scanInsFenster)];
	});
	afterEach(() => {
		for (const raeumeAuf of danach) raeumeAuf();
		leerlaufSperre.gesperrt = false;
		bestaetigungStore.antworten(false);
		document.body.innerHTML = '';
	});

	it('reicht jede Nummer weiter, und ihr Enter drückt den Knopf mit dem Fokus nicht', () => {
		expect(tippeMitEnter(element('knopf'), 'B-10001').defaultPrevented).toBe(true);
		expect(tippeMitEnter(document.body, '7688700012351').defaultPrevented).toBe(true);
		expect(beiScan.mock.calls).toEqual([['B-10001'], ['7688700012351']]);
		expect(scanInsFenster).not.toHaveBeenCalled();
	});

	it('lässt Enter und Getipptes beim Knopf', () => {
		expect(tippeMitEnter(element('knopf'), '').defaultPrevented).toBe(false);
		expect(tippeMitEnter(element('knopf'), 'B-10001', 120).defaultPrevented).toBe(false);
		expect(beiScan).not.toHaveBeenCalled();
	});

	it('zählt auch mit dem Cursor in einem Feld, und dort steht danach, was vorher dastand', () => {
		element('notiz').value = '24 von 30';
		element('notiz').focus();
		expect(tippeMitEnter(element('notiz'), 'B-10001').defaultPrevented).toBe(true);
		expect(element('notiz').value).toBe('24 von 30');
		expect(beiScan.mock.calls).toEqual([['B-10001']]);
	});

	it('am Sperrbildschirm zählt kein Scan, auch nicht über einem offenen Fenster', () => {
		leerlaufSperre.gesperrt = true;
		tippeMitEnter(element('knopf'), 'B-10001');
		oeffneFenster();
		tippeMitEnter(element('knopf'), 'B-10001');
		expect(beiScan).not.toHaveBeenCalled();
		expect(scanInsFenster).not.toHaveBeenCalled();
	});

	it('in einem offenen Fenster zählt er nicht, und das Feld darin steht wieder wie davor', () => {
		oeffneFenster();
		element('notiz').value = 'Bitte abholen';
		element('notiz').focus();
		expect(tippeMitEnter(element('notiz'), 'B-10001').defaultPrevented).toBe(true);
		expect(element('notiz').value).toBe('Bitte abholen');
		expect(scanInsFenster).toHaveBeenCalledTimes(1);
		expect(beiScan).not.toHaveBeenCalled();
	});

	it('bei einer Rückfrage zählt er nicht, auch bevor ihr Fenster gezeichnet ist', () => {
		void bestaetigen({ titel: 'Reservierung löschen?' });
		tippeMitEnter(element('knopf'), 'B-10001');
		expect(scanInsFenster).toHaveBeenCalledTimes(1);
		expect(beiScan).not.toHaveBeenCalled();
	});

	it('hört nach dem Verlassen der Seite nicht mehr zu', () => {
		danach.pop()?.();
		expect(tippeMitEnter(element('knopf'), 'B-10001').defaultPrevented).toBe(false);
		expect(beiScan).not.toHaveBeenCalled();
	});

	// Auf „Bestellen“ geht ein Fenster auf, in das man scannt („Auflage zuordnen“).
	it('ohne scanInsFenster bleibt der Scan dem Fenster, das offen steht', () => {
		danach.pop()?.();
		danach.push(nimmScansAn(beiScan));
		expect(tippeMitEnter(element('knopf'), 'B-10001').defaultPrevented).toBe(true);
		expect(beiScan.mock.calls).toEqual([['B-10001']]);

		oeffneFenster();
		element('notiz').focus();
		expect(tippeMitEnter(element('notiz'), 'B-10002').defaultPrevented).toBe(false);
		expect(element('notiz').value).toBe('B-10002');
		expect(beiScan).toHaveBeenCalledTimes(1);
	});
});

// Den Weg im Browser prüft e2e/scan-ohne-feld.spec.js.
describe('meldeUebrigeScans: Ton und Meldung auf jeder Seite ohne eigenen Scan', () => {
	const SATZ = 'Der Scan zählt nicht: Erst in ein Feld klicken oder zur „Ausleihe“ gehen';
	/** @type {(() => void)[]} */
	let danach = [];
	/** @param {string} id */
	const element = (id) => /** @type {HTMLInputElement} */ (document.getElementById(id));
	const meldungen = () => snackbars.toasts.map((t) => t.message);

	beforeEach(() => {
		vi.clearAllMocks();
		snackbars.toasts = [];
		document.body.innerHTML = '<button id="knopf">Menge erhöhen</button><input id="suche" />';
		danach = [meldeUebrigeScans()];
	});
	afterEach(() => {
		for (const raeumeAuf of danach) raeumeAuf();
		leerlaufSperre.gesperrt = false;
		document.body.innerHTML = '';
	});

	it('drückt den Knopf mit dem Fokus nicht und sagt, dass der Scan nicht zählt', () => {
		element('knopf').focus();
		expect(tippeMitEnter(element('knopf'), 'B-10001').defaultPrevented).toBe(true);
		expect(meldungen()).toEqual([SATZ]);
		expect(spieleFehlerton).toHaveBeenCalledTimes(1);
	});

	it('sagt es auch, wenn nichts den Fokus hat', () => {
		tippeMitEnter(document.body, '9783161484100');
		expect(meldungen()).toEqual([SATZ]);
	});

	it('schweigt, wenn jemand tippt oder der Cursor in einem Feld steht', () => {
		element('knopf').focus();
		expect(tippeMitEnter(element('knopf'), '').defaultPrevented).toBe(false);
		expect(tippeMitEnter(element('knopf'), 'B-10001', 120).defaultPrevented).toBe(false);
		element('suche').focus();
		expect(tippeMitEnter(element('suche'), 'B-10001').defaultPrevented).toBe(false);
		expect(meldungen()).toEqual([]);
		expect(spieleFehlerton).not.toHaveBeenCalled();
	});

	it('kommt nach der Seite, die den Scan annimmt, auch wenn die später dazukommt', () => {
		const beiScan = vi.fn();
		danach.push(nimmScansAn(beiScan));
		tippeMitEnter(element('knopf'), 'B-10001');
		expect(beiScan).toHaveBeenCalledTimes(1);
		expect(meldungen()).toEqual([]);
	});

	it('kommt nach dem Fenster, das ihn selbst abweist', () => {
		document.body.innerHTML = '<div id="fenster"><button id="knopf">Löschen</button></div>';
		danach.push(scanSchutz()(element('fenster')));
		tippeMitEnter(element('knopf'), 'B-10001');
		expect(meldungen()).toEqual(['Der Scan zählt nicht: Erst das Fenster schließen, dann scannen']);
	});

	it('kommt nach der Zeile, die mit Enter aufgeht', () => {
		element('knopf').addEventListener('keydown', (e) => e.key === 'Enter' && e.preventDefault());
		tippeMitEnter(element('knopf'), 'B-10001');
		expect(meldungen()).toEqual([]);
	});

	it('überlässt den Scan am Sperrbildschirm der Sperre', () => {
		leerlaufSperre.gesperrt = true;
		expect(tippeMitEnter(element('knopf'), 'B-10001').defaultPrevented).toBe(false);
		expect(meldungen()).toEqual([]);
	});

	it('hört nach dem Abmelden nicht mehr zu', () => {
		danach.pop()?.();
		expect(tippeMitEnter(element('knopf'), 'B-10001').defaultPrevented).toBe(false);
		expect(meldungen()).toEqual([]);
	});
});
