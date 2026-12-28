import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { langerDruck } from './langerDruck.js';

// M3, Selection: „On touch devices, select items using: Long press touch“. Android wartet 400 ms
// und lässt dem Finger 8 dp Spielraum (ViewConfiguration).

/** @type {HTMLElement} */
let kachel;
/** @type {HTMLButtonElement} */
let knopf;
/** @type {import('vitest').Mock | undefined} */
let tat;
let geoeffnet = vi.fn();
/** @type {() => void} */
let baueAb;

/** @param {string} art @param {PointerEventInit} [init] */
function zeiger(art, init = {}) {
	knopf.dispatchEvent(
		new PointerEvent(art, {
			bubbles: true,
			cancelable: true,
			pointerType: 'touch',
			isPrimary: true,
			...init
		})
	);
}
/** @param {number} detail */
const klick = (detail) =>
	knopf.dispatchEvent(new MouseEvent('click', { bubbles: true, cancelable: true, detail }));
const menue = () => {
	const e = new MouseEvent('contextmenu', { bubbles: true, cancelable: true });
	knopf.dispatchEvent(e);
	return e.defaultPrevented;
};

beforeEach(() => {
	vi.useFakeTimers();
	tat = vi.fn();
	geoeffnet = vi.fn();
	document.body.innerHTML = '<div><button>Titel</button></div>';
	kachel = /** @type {HTMLElement} */ (document.querySelector('div'));
	knopf = /** @type {HTMLButtonElement} */ (document.querySelector('button'));
	knopf.addEventListener('click', geoeffnet);
	baueAb = langerDruck(() => tat)(kachel);
});

afterEach(() => {
	baueAb();
	vi.useRealTimers();
});

describe('langerDruck', () => {
	it('löst nach 400 ms aus und öffnet beim Loslassen nichts', () => {
		zeiger('pointerdown');
		vi.advanceTimersByTime(399);
		expect(tat).not.toHaveBeenCalled();
		vi.advanceTimersByTime(1);
		expect(tat).toHaveBeenCalledTimes(1);
		zeiger('pointerup');
		klick(1);
		expect(geoeffnet).not.toHaveBeenCalled();
	});

	it('lässt ein kurzes Tippen durch', () => {
		zeiger('pointerdown');
		vi.advanceTimersByTime(200);
		zeiger('pointerup');
		klick(1);
		vi.advanceTimersByTime(1000);
		expect(tat).not.toHaveBeenCalled();
		expect(geoeffnet).toHaveBeenCalledTimes(1);
	});

	it('nimmt den nächsten Tipp nach einem langen Druck wieder an', () => {
		zeiger('pointerdown');
		vi.advanceTimersByTime(400);
		zeiger('pointerup');
		zeiger('pointerdown');
		zeiger('pointerup');
		klick(1);
		expect(geoeffnet).toHaveBeenCalledTimes(1);
	});

	it('bricht ab, wenn der Finger rollt; 8 px Zittern zählen nicht', () => {
		zeiger('pointerdown', { clientX: 10, clientY: 10 });
		zeiger('pointermove', { clientX: 10, clientY: 18 });
		vi.advanceTimersByTime(400);
		expect(tat).toHaveBeenCalledTimes(1);

		zeiger('pointerdown', { clientX: 10, clientY: 10 });
		zeiger('pointermove', { clientX: 10, clientY: 19 });
		vi.advanceTimersByTime(400);
		expect(tat).toHaveBeenCalledTimes(1);

		zeiger('pointerdown');
		zeiger('pointercancel');
		vi.advanceTimersByTime(400);
		expect(tat).toHaveBeenCalledTimes(1);
	});

	it('gilt nur für den Finger und nur für den ersten', () => {
		zeiger('pointerdown', { pointerType: 'mouse' });
		vi.advanceTimersByTime(1000);
		zeiger('pointerdown', { isPrimary: false });
		vi.advanceTimersByTime(1000);
		expect(tat).not.toHaveBeenCalled();
	});

	// Chrome auf Android öffnet zum Bild sein Menü, oft kurz vor Ablauf der Zeit.
	it('nimmt dem Browser das Kontextmenü und löst dann schon aus', () => {
		zeiger('pointerdown');
		vi.advanceTimersByTime(380);
		expect(menue()).toBe(true);
		expect(tat).toHaveBeenCalledTimes(1);
		vi.advanceTimersByTime(1000);
		expect(tat).toHaveBeenCalledTimes(1);
	});

	it('lässt der Maus ihr Kontextmenü', () => {
		zeiger('pointerdown', { pointerType: 'mouse', button: 2 });
		expect(menue()).toBe(false);
	});

	it('hält einen Klick der Tastatur nicht auf', () => {
		zeiger('pointerdown');
		vi.advanceTimersByTime(400);
		zeiger('pointerup');
		klick(0);
		expect(geoeffnet).toHaveBeenCalledTimes(1);
	});

	it('tut ohne Tat nichts, auch nicht am Kontextmenü', () => {
		const vorige = tat;
		tat = undefined;
		zeiger('pointerdown');
		vi.advanceTimersByTime(1000);
		expect(menue()).toBe(false);
		zeiger('pointerup');
		klick(1);
		expect(geoeffnet).toHaveBeenCalledTimes(1);
		expect(vorige).not.toHaveBeenCalled();
	});

	it('löst nach dem Abbau nicht mehr aus', () => {
		zeiger('pointerdown');
		baueAb();
		vi.advanceTimersByTime(1000);
		expect(tat).not.toHaveBeenCalled();
	});
});
