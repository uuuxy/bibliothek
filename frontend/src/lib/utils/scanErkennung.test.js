import { afterEach, describe, it, expect, vi } from 'vitest';
import {
	enterSpeichert,
	erzeugeScanErkennung,
	scanSchutz,
	SCAN_HOECHSTABSTAND_MS,
	SCAN_MINDESTZEICHEN,
	SCAN_RUHE_MS
} from './scanErkennung.js';

/**
 * Tippt eine Folge in die Erkennung und liefert, was sie zum Enter sagt.
 * @param {ReturnType<typeof erzeugeScanErkennung>} erkennung
 * @param {{ key: string, nach: number, repeat?: boolean, ctrlKey?: boolean }[]} folge  Abstand zur vorigen Taste in ms
 * @param {number} [start]
 */
function tippe(erkennung, folge, start = 1000) {
	let zeit = start;
	let ergebnis = false;
	for (const t of folge) {
		zeit += t.nach;
		ergebnis = erkennung.taste(
			/** @type {any} */ ({
				key: t.key,
				timeStamp: zeit,
				repeat: !!t.repeat,
				ctrlKey: !!t.ctrlKey,
				metaKey: false,
				altKey: false
			})
		);
	}
	return ergebnis;
}

/** @param {string} text @param {number} abstand */
const zeichen = (text, abstand) => [...text].map((key) => ({ key, nach: abstand }));
const ENTER = (/** @type {number} */ nach) => ({ key: 'Enter', nach });

// Am Sperrbildschirm steht der Fokus im Passwortfeld. Ein Scan ging als Passwort zum Server,
// jeder zählte als Fehlversuch, nach fünf war das Konto an diesem Rechner 15 Minuten gesperrt.
describe('scanErkennung: Scanner oder Mensch', () => {
	it('die Grenzen stehen fest', () => {
		expect([SCAN_MINDESTZEICHEN, SCAN_HOECHSTABSTAND_MS, SCAN_RUHE_MS]).toEqual([6, 50, 300]);
	});

	it.each([
		['Etikett eines Buchs', 'B-00123'],
		['EAN eines Etiketts aus der bisherigen Bibliothekssoftware', '7688700012351'],
		['Ausweis mit Großbuchstaben', 'A-104711']
	])('%s, vom Scanner getippt: Scan', (_name, nummer) => {
		expect(tippe(erzeugeScanErkennung(), [...zeichen(nummer, 5), ENTER(5)])).toBe(true);
	});

	it.each([40, 50])('ein Scanner mit %i ms je Zeichen: Scan', (ms) => {
		expect(tippe(erzeugeScanErkennung(), [...zeichen('7688700012351', ms), ENTER(ms)])).toBe(true);
	});

	it('Umschalttasten zwischen den Zeichen unterbrechen den Scan nicht', () => {
		const folge = [
			{ key: 'Shift', nach: 2 },
			{ key: 'B', nach: 2 },
			{ key: 'Shift', nach: 2 },
			...zeichen('-00123', 4),
			ENTER(4)
		];
		expect(tippe(erzeugeScanErkennung(), folge)).toBe(true);
	});

	it('ein Mensch, der schnell tippt: kein Scan', () => {
		expect(tippe(erzeugeScanErkennung(), [...zeichen('geheimesPasswort', 90), ENTER(120)])).toBe(
			false
		);
	});

	it('langsam getippt, das Enter kommt gleich danach: kein Scan', () => {
		expect(tippe(erzeugeScanErkennung(), [...zeichen('geheim123', 200), ENTER(5)])).toBe(false);
	});

	it('schnell getippt, aber das Enter kommt später: kein Scan', () => {
		expect(tippe(erzeugeScanErkennung(), [...zeichen('B-00123', 5), ENTER(400)])).toBe(false);
	});

	it('weniger Zeichen als die kürzeste Nummer: kein Scan', () => {
		expect(tippe(erzeugeScanErkennung(), [...zeichen('12345', 5), ENTER(5)])).toBe(false);
	});

	it('eingefügtes oder vom Browser ausgefülltes Passwort (kein Tastendruck) und Enter: kein Scan', () => {
		expect(tippe(erzeugeScanErkennung(), [ENTER(0)])).toBe(false);
	});

	// Chromium, WebFormControlElement::SetAutofillValue: „Simulate key events“ mit einem Event
	// ohne key, kein KeyboardEvent.
	it('das keydown, mit dem Chrome ein gespeichertes Passwort einsetzt: kein Fehler, kein Scan', () => {
		expect(erzeugeScanErkennung().taste(/** @type {any} */ (new Event('keydown')))).toBe(false);
	});

	it('eine gehaltene Taste: kein Scan', () => {
		const gehalten = [...'aaaaaaaa'].map((key) => ({ key, nach: 30, repeat: true }));
		expect(tippe(erzeugeScanErkennung(), [...gehalten, ENTER(30)])).toBe(false);
	});

	it('ein Kürzel oder eine andere Taste in der Folge bricht sie ab', () => {
		const folge = [
			...zeichen('B-00', 5),
			{ key: 'v', nach: 5, ctrlKey: true },
			...zeichen('123', 5)
		];
		expect(tippe(erzeugeScanErkennung(), [...folge, ENTER(5)])).toBe(false);
		const mitTab = [...zeichen('B-00123', 5), { key: 'Tab', nach: 5 }, ENTER(5)];
		expect(tippe(erzeugeScanErkennung(), mitTab)).toBe(false);
	});

	it('erst langsam getippt, dann ein Scan hinterher: Scan', () => {
		const folge = [...zeichen('ab', 300), { key: 'B', nach: 2000 }, ...zeichen('-00123', 5)];
		expect(tippe(erzeugeScanErkennung(), [...folge, ENTER(5)])).toBe(true);
	});

	it('nach einem Scan beginnt die Zählung neu', () => {
		const erkennung = erzeugeScanErkennung();
		expect(tippe(erkennung, [...zeichen('B-00123', 5), ENTER(5)])).toBe(true);
		expect(tippe(erkennung, [ENTER(5)], 1040), 'ein zweites Enter gleich danach').toBe(false);
	});

	// Die Seite „Anfragen“ hat kein Scanfeld, aus dem sie die Nummer läse (scanOhneFokus.js).
	it('nennt die Nummer des letzten Scans, Getipptes davor und danach nicht', () => {
		const erkennung = erzeugeScanErkennung();
		tippe(erkennung, [
			...zeichen('ab', 300),
			{ key: 'B', nach: 2000 },
			...zeichen('-00123', 5),
			ENTER(5)
		]);
		expect(erkennung.gescannt).toBe('B-00123');
		tippe(erkennung, [...zeichen('7688700012351', 5), ENTER(5)], 9000);
		expect(erkennung.gescannt).toBe('7688700012351');
		tippe(erkennung, [...zeichen('geheimesPasswort', 90), ENTER(90)], 20000);
		expect(erkennung.gescannt).toBe('');
	});

	// Ohne ihren Anfang wäre es eine andere Nummer, und „Barcode ändern“ speicherte sie.
	it.each([120, 300])('nennt die ganze Nummer, auch wenn der Scanner %i ms stockte', (ms) => {
		const erkennung = erzeugeScanErkennung();
		const folge = [
			{ key: '7', nach: 2000 },
			...zeichen('68', 5),
			{ key: '8', nach: ms },
			...zeichen('700012351', 5)
		];
		expect(tippe(erkennung, [...folge, ENTER(5)])).toBe(true);
		expect(erkennung.gescannt).toBe('7688700012351');
	});
});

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

// „Titel bearbeiten" hat kein <form>: Ohne diese Aktion speicherte dort nur der Klick.
describe('enterSpeichert: Enter in einem einzeiligen Feld speichert die Maske', () => {
	/** @param {string} html @param {HTMLElement} [huelle] */
	function maske(html, huelle = document.body) {
		const node = document.createElement('div');
		node.innerHTML = html;
		huelle.append(node);
		const speichern = vi.fn();
		const baueAb = enterSpeichert(speichern)(node);
		/** @param {string} wahl */
		const feld = (wahl) => /** @type {HTMLElement} */ (node.querySelector(wahl));
		return { node, speichern, feld, baueAb };
	}
	afterEach(() => document.body.replaceChildren());

	it('aus Text-, Zahl- und Datumsfeld; nach dem Abbau nicht mehr', () => {
		const { speichern, feld, baueAb } = maske(
			'<input id="t"><input id="z" type="number"><input id="d" type="date">'
		);
		const enter = druecke(feld('#t'), 'Enter', 1000);
		druecke(feld('#z'), 'Enter', 2000);
		druecke(feld('#d'), 'Enter', 3000);
		expect(speichern).toHaveBeenCalledTimes(3);
		expect(enter.defaultPrevented).toBe(true);

		baueAb();
		druecke(feld('#t'), 'Enter', 4000);
		expect(speichern).toHaveBeenCalledTimes(3);
	});

	it('das Enter am Ende eines Scans speichert nicht, ein getipptes danach schon', () => {
		const { speichern, feld } = maske('<input id="t">');
		[...'B-00123'].forEach((key, i) => druecke(feld('#t'), key, 1000 + i * 5));
		druecke(feld('#t'), 'Enter', 1040);
		expect(speichern).not.toHaveBeenCalled();

		druecke(feld('#t'), 'Enter', 5000);
		expect(speichern).toHaveBeenCalledTimes(1);
	});

	it('nimmt ein Feld Enter selbst, bleibt es dabei', () => {
		const { speichern, feld } = maske('<input id="t">');
		feld('#t').addEventListener('keydown', (e) => e.preventDefault());
		druecke(feld('#t'), 'Enter', 1000);
		expect(speichern).not.toHaveBeenCalled();
	});

	it('mehrzeiliges Feld, Kästchen und Knopf speichern nicht', () => {
		const { speichern, feld } = maske(
			'<textarea></textarea><input type="checkbox"><button type="button">Wahl</button>'
		);
		for (const wahl of ['textarea', 'input', 'button']) druecke(feld(wahl), 'Enter', 1000);
		expect(speichern).not.toHaveBeenCalled();
	});

	it('ein Dialog über der Maske behält Enter; liegt die Maske selbst im Dialog, speichert sie', () => {
		const ueber = maske('<div role="dialog"><input></div>');
		druecke(ueber.feld('input'), 'Enter', 1000);
		expect(ueber.speichern).not.toHaveBeenCalled();

		const dialog = document.createElement('div');
		dialog.setAttribute('role', 'dialog');
		document.body.append(dialog);
		const darin = maske('<input>', dialog);
		druecke(darin.feld('input'), 'Enter', 1000);
		expect(darin.speichern).toHaveBeenCalledTimes(1);
	});
});
