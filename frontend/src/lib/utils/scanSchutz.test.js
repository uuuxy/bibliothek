import { afterEach, beforeEach, describe, it, expect, vi } from 'vitest';
import { snackbars } from '../stores/snackbars.svelte.js';
import { spieleFehlerton } from './audio.js';
import { erzeugeScanSchutz, scanErsetzt, scanSchutz } from './scanSchutz.js';
import { tippe } from './scanTippen.js';

vi.mock('./audio.js', () => ({ spieleFehlerton: vi.fn() }));

/** @param {Element} ziel @param {string} key @param {number} zeit */
function druecke(ziel, key, zeit) {
	const e = new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true });
	Object.defineProperty(e, 'timeStamp', { value: zeit });
	ziel.dispatchEvent(e);
	return e;
}

describe('scanSchutz: das Enter eines Scans gilt nicht', () => {
	it('hält das Enter an, bevor Feld und Formular es bekommen, und ruft beiScan', () => {
		const form = document.createElement('form');
		const feld = document.createElement('input');
		form.append(feld);
		document.body.append(form);
		const beiScan = vi.fn();
		const amFeld = vi.fn();
		feld.addEventListener('keydown', amFeld);
		const baueAb = scanSchutz(beiScan)(form);

		// Halb getipptes Passwort, dann der Scan: Der Browser setzt jedes Zeichen nach seinem
		// Tastendruck ein.
		feld.value = 'gehe';
		const eingaben = vi.fn();
		feld.addEventListener('input', eingaben);
		[...'B-00123'].forEach((key, i) => {
			druecke(feld, key, 1000 + i * 5);
			feld.value += key;
		});
		const enter = druecke(feld, 'Enter', 1040);
		expect(beiScan).toHaveBeenCalledTimes(1);
		expect(enter.defaultPrevented).toBe(true);
		expect(amFeld).toHaveBeenCalledTimes(7);
		expect(feld.value).toBe('gehe');
		expect(eingaben).toHaveBeenCalledTimes(1);

		// Großbuchstabe mitten im Scan: Die Umschalttaste beginnt keine neue Folge, sonst
		// bliebe das erste Zeichen des Scans im Feld stehen.
		druecke(feld, 'a', 2000);
		feld.value += 'a';
		druecke(feld, 'Shift', 2003);
		[...'B-00123'].forEach((key, i) => {
			druecke(feld, key, 2006 + i * 5);
			feld.value += key;
		});
		druecke(feld, 'Enter', 2045);
		expect(beiScan).toHaveBeenCalledTimes(2);
		expect(feld.value).toBe('gehe');
		amFeld.mockClear();

		const getippt = druecke(feld, 'Enter', 5000);
		expect(getippt.defaultPrevented).toBe(false);
		expect(amFeld).toHaveBeenCalledTimes(1);

		baueAb();
		form.remove();
	});

	// Der Scanner tippt an die Stelle des Cursors. Wer vorher in das Feld klickt, hätte sonst alte und
	// neue Nummer darin als eine.
	it.each([
		['am Ende', 7],
		['mittendrin', 3]
	])('ein Nummernfeld trägt danach genau die gescannte Nummer, Cursor %s', (_wo, cursor) => {
		const feld = document.createElement('input');
		feld.dataset.nimmtScan = '';
		document.body.append(feld);
		const beiScan = vi.fn();
		const baueAb = scanSchutz(beiScan)(feld);
		// Wer außen auf die Eingabe hört, erfährt den neuen Wert auch.
		const aussen = vi.fn();
		document.body.addEventListener('input', aussen, { once: true });
		const [alt, neu] = ['B-00123', '7688700012351'];
		feld.value = alt;
		let stelle = cursor;
		[...neu].forEach((key, i) => {
			// Nach dem dritten Zeichen stockt der Scanner kurz.
			druecke(feld, key, 9000 + i * 5 + (i > 2 ? 120 : 0));
			feld.setRangeText(key, stelle, stelle, 'end');
			stelle++;
		});
		expect(feld.value).toBe(alt.slice(0, cursor) + neu + alt.slice(cursor));
		druecke(feld, 'Enter', 9190);
		expect(feld.value).toBe(neu);
		expect(aussen).toHaveBeenCalledTimes(1);
		expect(beiScan).toHaveBeenCalledWith(neu);
		baueAb();
		feld.remove();
	});

	// „Ersatz für G-0042“: In einer Bemerkung ist die gescannte Nummer gewollt.
	it('freier Text behält die Nummer an der Stelle des Cursors', () => {
		const feld = document.createElement('input');
		feld.dataset.nimmtScan = 'text';
		feld.value = 'Ersatz für ';
		document.body.append(feld);
		const beiScan = vi.fn();
		const baueAb = scanSchutz(beiScan)(feld);
		[...'G-0042'].forEach((key, i) => {
			druecke(feld, key, 9000 + i * 5);
			feld.value += key;
		});
		const enter = druecke(feld, 'Enter', 9030);
		expect(feld.value).toBe('Ersatz für G-0042');
		expect(enter.defaultPrevented, 'das Enter speichert nicht').toBe(true);
		expect(beiScan).toHaveBeenCalledWith('G-0042');
		baueAb();
		feld.remove();
	});
});

/** @param {string} html */
function baue(html) {
	document.body.innerHTML = html;
	return /** @param {string} wahl */ (wahl) =>
		/** @type {HTMLInputElement} */ (document.querySelector(wahl));
}

// Wer an der Ausleihe einen Namen zu tippen beginnt und dann den Ausweis nimmt, hatte „MülS-10001“ im Feld,
// und in einem Suchfeld hing der zweite Scan am ersten.
describe('scanErsetzt: ein Scan zählt auch hinter angefangenem Text', () => {
	afterEach(() => document.body.replaceChildren());

	it('das Feld trägt genau die Nummer, und das Enter geht weiter', () => {
		const $ = baue('<input value="Mül">');
		const baueAb = scanErsetzt($('input'));
		const aussen = vi.fn();
		document.body.addEventListener('input', () => aussen($('input').value));
		const enter = tippe($('input'), 'S-10001');
		expect($('input').value).toBe('S-10001');
		expect(aussen, 'die Bindung erfährt den Wert').toHaveBeenLastCalledWith('S-10001');
		expect(enter.defaultPrevented).toBe(false);

		baueAb();
		tippe($('input'), 'B-40001');
		expect($('input').value).toBe('S-10001B-40001');
	});

	it('getippter Text bleibt, wie er ist', () => {
		const $ = baue('<input value="Mül">');
		const baueAb = scanErsetzt($('input'));
		tippe($('input'), 'ler, Mia', 120);
		expect($('input').value).toBe('Müller, Mia');
		baueAb();
	});

	// Das Scanfeld bekommt den Fokus erst mit dem ersten Zeichen (scanOhneFokus.js): Dessen Tastendruck gilt
	// noch dem Knopf, und ohne ihn fehlte der Nummer die erste Stelle.
	it('das erste Zeichen zählt mit, auch wenn der Fokus noch auf einem Knopf stand', () => {
		const $ = baue('<button>Reiter</button><input>');
		const baueAb = scanErsetzt($('input'));
		[...'B-40001', 'Enter'].forEach((key, i) => {
			druecke($(i ? 'input' : 'button'), key, 1000 + i * 5);
			if (key !== 'Enter') $('input').value += key;
		});
		expect($('input').value).toBe('B-40001');
		baueAb();
	});

	it('ein Scan in ein anderes Feld lässt dieses stehen', () => {
		const $ = baue('<input id="hier" value="Mül"><input id="dort">');
		const baueAb = scanErsetzt($('#hier'));
		tippe($('#dort'), 'S-10001');
		expect($('#hier').value).toBe('Mül');
		baueAb();
	});
});

describe('scanSchutz ohne Empfänger: Ton und Meldung statt Stille', () => {
	beforeEach(() => {
		vi.mocked(spieleFehlerton).mockClear();
		snackbars.toasts = [];
	});
	afterEach(() => document.body.replaceChildren());

	const meldungen = () => snackbars.toasts.map((t) => t.message);
	/** @param {string} html @param {Parameters<typeof scanSchutz>} schutz */
	function fenster(html, ...schutz) {
		const $ = baue(`<div id="fenster">${html}</div>`);
		scanSchutz(...schutz)($('#fenster'));
		return $;
	}

	it('auf einem Knopf: er ist nicht gedrückt, und die Meldung nennt den Ausweg', () => {
		const $ = fenster('<button>Löschen</button>');
		expect(tippe($('button'), 'B-40001').defaultPrevented).toBe(true);
		expect(meldungen()).toEqual(['Der Scan zählt nicht: Erst das Fenster schließen, dann scannen']);
		expect(spieleFehlerton).toHaveBeenCalledTimes(1);
	});

	it.each([
		['aus der Beschriftung, ohne Sternchen', '<label for="n">Ausweisnummer<span>*</span></label>'],
		['aus aria-label', '', 'aria-label="Ausweisnummer"']
	])('nimmt ein Feld den Scan an, nennt sie dessen Namen: %s', (_wie, label, attribut = '') => {
		const $ = fenster(
			`<textarea data-nimmt-scan="text"></textarea><input aria-label="Barcode" data-nimmt-scan disabled>
			 ${label}<input id="n" ${attribut} data-nimmt-scan><input id="name" value="Mia">`
		);
		tippe($('#name'), 'S-10001');
		expect($('#name').value).toBe('Mia');
		expect(meldungen()).toEqual([
			'Der Scan zählt nicht: Erst in das Feld „Ausweisnummer“ klicken, dann scannen'
		]);
	});

	it.each([
		['für eine Nummer', '', 'S-10001'],
		['mit freiem Text', 'text', 'alt S-10001']
	])('in einem Feld %s zählt er, und niemand meldet etwas', (_feld, marke, danach) => {
		const $ = fenster(`<input value="alt " data-nimmt-scan="${marke}">`);
		tippe($('input'), 'S-10001');
		expect($('input').value).toBe(danach);
		expect(meldungen()).toEqual([]);
		expect(spieleFehlerton).not.toHaveBeenCalled();
	});

	it('mit Empfänger bekommt der die Nummer, und niemand meldet etwas', () => {
		const beiScan = vi.fn();
		const $ = fenster('<button>Abbrechen</button>', beiScan);
		tippe($('button'), 'B-40001');
		expect(beiScan).toHaveBeenCalledWith('B-40001');
		expect(meldungen()).toEqual([]);
	});

	it('gilt er gerade nicht, geht das Enter weiter', () => {
		const $ = fenster('<button>Löschen</button>', undefined, () => false);
		expect(tippe($('button'), 'B-40001').defaultPrevented).toBe(false);
		expect(meldungen()).toEqual([]);
	});
});

// Inventur und Bücherstapel: Die Rückfrage geht auf, während jemand ins Scanfeld scannt. Gezählt wird das
// Buch nicht, also steht seine Nummer auch nicht im Feld.
it('erzeugeScanSchutz für die ganze Seite stellt auch ein markiertes Feld wieder her', () => {
	const $ = baue('<input value="davor" data-nimmt-scan>');
	const beiScan = vi.fn();
	const schutz = erzeugeScanSchutz(() => true, beiScan);
	window.addEventListener('keydown', schutz, true);
	tippe($('input'), 'B-40001');
	window.removeEventListener('keydown', schutz, true);
	expect($('input').value).toBe('davor');
	expect(beiScan).toHaveBeenCalledWith('B-40001', false);
	document.body.replaceChildren();
});
