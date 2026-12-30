import { describe, it, expect, beforeEach, afterEach } from 'vitest';
import { richteDoppelklickSchutzEin } from './doppelklick.js';

// Der erste Klick eines Doppelklicks gab ein Buch zurück, die nächste Zeile rückte unter den Zeiger,
// und der zweite gab auch ihres zurück.
describe('Doppelklick (utils/doppelklick.js)', () => {
	/** @type {() => void} */
	let abmelden;
	/** @type {string[]} */
	let angekommen;
	/** @param {string} id */
	const el = (id) => /** @type {HTMLElement} */ (document.getElementById(id));
	/** @param {Event} e */
	const merke = (e) => angekommen.push(/** @type {Element} */ (e.target).id);

	beforeEach(() => {
		document.body.innerHTML = `
			<table><tbody>
				<tr id="zeile1"><td><button id="erstes"><span id="bild1">x</span></button></td></tr>
				<tr id="zeile2"><td><button id="zweites">x</button></td></tr>
			</tbody></table>
			<button id="umkehr" data-einmal><span id="symbol">x</span></button>
			<label id="etikett">Fertig <input type="checkbox" id="kaestchen"></label>
			<div id="schleier"></div>`;
		angekommen = [];
		document.body.addEventListener('click', merke);
		abmelden = richteDoppelklickSchutzEin(document);
	});
	afterEach(() => {
		abmelden();
		document.body.removeEventListener('click', merke);
	});

	/** Drückt und klickt, wie es der Browser meldet: `folge` zählt die Klicks an derselben Stelle.
	 * @param {string} id @param {number} [folge] */
	function klicke(id, folge = 1) {
		const art = { bubbles: true, cancelable: true };
		el(id).dispatchEvent(new PointerEvent('pointerdown', { ...art, pointerType: 'mouse' }));
		el(id).dispatchEvent(new MouseEvent('click', { ...art, detail: folge }));
	}

	/** Tippt wie Safari am iPhone, wo jeder Klick 1 zählt.
	 * @param {string} id @param {number} zeit @param {number} [x] */
	function tippe(id, zeit, x = 100) {
		const art = { bubbles: true, cancelable: true, clientX: x, clientY: 100 };
		el(id).dispatchEvent(new PointerEvent('pointerdown', { ...art, pointerType: 'touch' }));
		const klick = new MouseEvent('click', { ...art, detail: 1 });
		Object.defineProperty(klick, 'timeStamp', { value: zeit });
		el(id).dispatchEvent(klick);
	}

	it('nimmt den zweiten Klick nicht an, wenn inzwischen ein anderer Knopf dort steht', () => {
		klicke('erstes');
		klicke('zweites', 2);
		klicke('zweites', 3);
		expect(angekommen).toEqual(['erstes']);

		klicke('zweites');
		expect(angekommen, 'der nächste einzelne Klick gilt').toEqual(['erstes', 'zweites']);
	});

	it('lässt schnelle Klicks auf denselben Knopf gelten, auch wenn sein Symbol wechselt', () => {
		klicke('zweites');
		klicke('bild1');
		el('erstes').innerHTML = '<span id="bild3">y</span>';
		klicke('bild3', 2);
		klicke('erstes', 3);

		expect(angekommen).toEqual(['zweites', 'bild1', 'bild3', 'erstes']);
	});

	it('nimmt ihn an einem Knopf mit data-einmal auch dort nicht an', () => {
		klicke('symbol');
		klicke('symbol', 2);
		expect(angekommen).toEqual(['symbol']);

		klicke('symbol');
		expect(angekommen, 'der nächste einzelne Klick gilt').toEqual(['symbol', 'symbol']);
	});

	it('gilt für Zeilen und für die Fläche hinter einem Fenster', () => {
		klicke('zeile1');
		klicke('zeile2', 2);
		klicke('zeile1');
		klicke('schleier', 2);

		expect(angekommen).toEqual(['zeile1', 'zeile1']);
	});

	it('kreuzt ein Kästchen, das eben erst dort steht, nicht an, auch nicht über seinen Text', () => {
		const kaestchen = /** @type {HTMLInputElement} */ (el('kaestchen'));
		for (const davor of ['erstes', 'schleier']) {
			klicke(davor);
			klicke('etikett', 2);
			expect(kaestchen.checked, `nach einem Klick auf „${davor}“`).toBe(false);
		}

		klicke('etikett');
		expect(kaestchen.checked).toBe(true);
	});

	// Chrome reicht den Klick auf den Text mit derselben Zahl an das Kästchen weiter.
	it('lässt den Klick durch, den ein Text an sein Kästchen weiterreicht', () => {
		klicke('etikett');
		klicke('etikett', 2);
		const weitergereicht = new MouseEvent('click', { bubbles: true, cancelable: true, detail: 2 });
		el('kaestchen').dispatchEvent(weitergereicht);

		expect(weitergereicht.defaultPrevented).toBe(false);
		expect(angekommen.at(-1)).toBe('kaestchen');
	});

	it('lässt die Tastatur in Ruhe, auch gleich nach einem verschluckten Klick', () => {
		klicke('erstes');
		klicke('zweites', 2);
		el('zweites').dispatchEvent(new MouseEvent('click', { bubbles: true, detail: 0 }));

		expect(angekommen).toEqual(['erstes', 'zweites']);
	});

	it('erkennt zweimal schnelles Tippen an Zeit und Stelle', () => {
		tippe('erstes', 1000);
		tippe('zweites', 1300, 110);
		expect(angekommen).toEqual(['erstes']);

		tippe('umkehr', 3000);
		tippe('umkehr', 3499);
		expect(angekommen).toEqual(['erstes', 'umkehr']);
	});

	it('lässt langsames Tippen gelten und schnelles an einer anderen Stelle', () => {
		tippe('erstes', 1000);
		tippe('zweites', 1500);
		tippe('erstes', 1600, 148);

		expect(angekommen).toEqual(['erstes', 'zweites', 'erstes']);
	});
});
