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

	const art = { bubbles: true, cancelable: true };

	/** Drückt, ohne dass ein Klick daraus wird. @param {string} id @param {string} [womit] */
	function druecke(id, womit = 'mouse') {
		el(id).dispatchEvent(new PointerEvent('pointerdown', { ...art, pointerType: womit }));
	}

	/** Drückt und klickt, wie es der Browser meldet: `folge` zählt die Drücke an derselben Stelle.
	 * @param {string} id @param {number} [folge] */
	function klicke(id, folge = 1) {
		druecke(id);
		el(id).dispatchEvent(new MouseEvent('click', { ...art, detail: folge }));
	}

	/** Tippt wie Safari am iPhone, wo jeder Klick 1 zählt.
	 * @param {string} id @param {number} zeit @param {number} [x] @param {number} [y] */
	function tippe(id, zeit, x = 100, y = 100) {
		druecke(id, 'touch');
		const klick = new MouseEvent('click', { ...art, clientX: x, clientY: y, detail: 1 });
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

	// Aus einem Druck auf einen abgeschalteten Knopf wird kein Klick, der Browser zählt ihn aber mit.
	it('nimmt den Klick an, sobald ein abgeschalteter Knopf frei ist, den jemand schon drückt', () => {
		for (const id of ['zweites', 'umkehr']) {
			klicke('erstes');
			angekommen = [];
			druecke(id);
			druecke(id);
			klicke(id, 3);
			expect(angekommen, id).toEqual([id]);
		}

		klicke('umkehr', 4);
		expect(angekommen, 'einmal gewirkt, dann gilt data-einmal').toEqual(['umkehr']);
	});

	it('nimmt ihn nicht an, wenn die Folge woanders begann als am abgeschalteten Knopf', () => {
		klicke('erstes');
		druecke('zweites');
		klicke('zweites', 3);
		druecke('erstes');
		klicke('zweites', 2);

		expect(angekommen).toEqual(['erstes']);
	});

	it('zählt eine lange Folge auf demselben Knopf ganz', () => {
		for (let i = 1; i <= 60; i++) klicke('erstes', i);

		expect(angekommen).toHaveLength(60);
	});

	it('gilt für Zeilen und für die Fläche hinter einem Fenster', () => {
		klicke('zeile1');
		klicke('zeile2', 2);
		klicke('zeile1');
		klicke('schleier', 2);

		expect(angekommen).toEqual(['zeile1', 'zeile1']);
	});

	it('hält zwei Bedienelemente jeder Art auseinander', () => {
		for (const html of [
			'<a></a>',
			'<input>',
			'<select></select>',
			'<textarea></textarea>',
			'<summary></summary>',
			'<li></li>',
			'<div role="button"></div>',
			'<div role="option"></div>'
		]) {
			el('schleier').innerHTML = html + html;
			[...el('schleier').children].forEach((kind, i) => (kind.id = `kind${i}`));
			angekommen = [];
			klicke('kind0');
			klicke('kind1', 2);
			expect(angekommen, html).toEqual(['kind0']);
		}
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
		klicke('umkehr');
		el('umkehr').dispatchEvent(new MouseEvent('click', { bubbles: true, detail: 0 }));

		expect(angekommen).toEqual(['erstes', 'zweites', 'umkehr', 'umkehr']);
	});

	it('erkennt zweimal schnelles Tippen an Zeit und Stelle', () => {
		tippe('erstes', 1000);
		tippe('zweites', 1300, 110);
		expect(angekommen).toEqual(['erstes']);

		tippe('umkehr', 3000);
		tippe('umkehr', 3499);
		expect(angekommen).toEqual(['erstes', 'umkehr']);
	});

	it('nimmt beim Tippen 24 px als dieselbe Stelle, waagerecht wie senkrecht', () => {
		for (const [x, y, gilt] of /** @type {const} */ ([
			[123, 100, false],
			[100, 123, false],
			[124, 100, true],
			[100, 124, true]
		])) {
			angekommen = [];
			tippe('erstes', 1000);
			tippe('zweites', 1300, x, y);
			expect(angekommen, `${x}/${y}`).toEqual(gilt ? ['erstes', 'zweites'] : ['erstes']);
		}
	});

	it('zählt beim Tippen den abgeschalteten Knopf mit', () => {
		tippe('erstes', 1000);
		druecke('zweites', 'touch');
		tippe('zweites', 1400);
		expect(angekommen, 'die Folge begann am ersten Knopf').toEqual(['erstes']);

		druecke('zweites', 'touch');
		tippe('zweites', 3000);
		expect(angekommen).toEqual(['erstes', 'zweites']);
	});

	it('lässt langsames Tippen gelten und schnelles an einer anderen Stelle', () => {
		tippe('erstes', 1000);
		tippe('zweites', 1500);
		tippe('erstes', 1600, 148);

		expect(angekommen).toEqual(['erstes', 'zweites', 'erstes']);
	});
});
