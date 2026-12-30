import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { ABGESCHIRMT, stelleSperrSchildAuf } from './sperrSchild.js';

// Die Anwendung bleibt hinter dem Sperrbildschirm stehen. Ihre Bauteile hören an window und
// document auf Tasten und Zeiger: Der Router deutet Escape als „zurück an die Theke", ein
// Dialog schließt sich, ein Menü klappt zu. Am Sperrbildschirm darf davon nichts ankommen.
describe('sperrSchild', () => {
	let gesperrt = false;
	// Der Rechner hat länger geschlafen als die Frist: Gesperrt wird erst mit der nächsten Eingabe.
	let verschlafen = false;
	/** @type {() => void} */
	let abbauen;
	/** @type {HTMLElement} */
	let sperre;
	/** @type {HTMLInputElement} */
	let passwort;
	/** @type {HTMLButtonElement} */
	let band;
	/** Zuhörer, wie Bauteile der Anwendung sie anmelden — alle NACH dem Schild. */
	const anwendung = {
		fensterFang: vi.fn(),
		fenster: vi.fn(),
		dokument: vi.fn()
	};
	const amFeld = vi.fn();
	const amSperrbildschirm = vi.fn();

	beforeEach(() => {
		gesperrt = false;
		verschlafen = false;
		abbauen = stelleSperrSchildAuf({
			get gesperrt() {
				return gesperrt;
			},
			sperreNachSchlaf: () => (gesperrt = verschlafen)
		});
		sperre = document.createElement('div');
		sperre.setAttribute('data-sperrbildschirm', '');
		passwort = document.createElement('input');
		sperre.append(passwort);
		band = document.createElement('button');
		document.body.append(sperre, band);
		for (const name of ['keydown', 'pointerdown']) {
			window.addEventListener(name, anwendung.fensterFang, true);
			window.addEventListener(name, anwendung.fenster);
			document.addEventListener(name, anwendung.dokument);
			passwort.addEventListener(name, amFeld);
			sperre.addEventListener(name, amSperrbildschirm);
		}
		vi.clearAllMocks();
	});

	afterEach(() => {
		for (const name of ['keydown', 'pointerdown']) {
			window.removeEventListener(name, anwendung.fensterFang, true);
			window.removeEventListener(name, anwendung.fenster);
			document.removeEventListener(name, anwendung.dokument);
		}
		abbauen();
		sperre.remove();
		band.remove();
	});

	/** @param {EventTarget} ziel @param {string} name */
	const loese = (ziel, name) => ziel.dispatchEvent(new Event(name, { bubbles: true }));

	it.each(['keydown', 'pointerdown'])(
		'ohne Sperre erreicht %s jeden Zuhörer',
		(/** @type {string} */ name) => {
			loese(passwort, name);
			expect(anwendung.fensterFang).toHaveBeenCalledTimes(1);
			expect(anwendung.fenster).toHaveBeenCalledTimes(1);
			expect(anwendung.dokument).toHaveBeenCalledTimes(1);
		}
	);

	it.each(['keydown', 'pointerdown'])(
		'gesperrt, %s im Passwortfeld: Der Sperrbildschirm bekommt es, die Anwendung an document und window nicht',
		(/** @type {string} */ name) => {
			gesperrt = true;
			loese(passwort, name);
			expect(amFeld).toHaveBeenCalledTimes(1);
			expect(amSperrbildschirm).toHaveBeenCalledTimes(1);
			expect(anwendung.fenster).not.toHaveBeenCalled();
			expect(anwendung.dokument).not.toHaveBeenCalled();
		}
	);

	it.each([
		['auf dem Seitenkörper (kein Feld hat den Fokus)', () => document.body],
		['auf einem Knopf außerhalb des Sperrbildschirms', () => band]
	])('gesperrt, Taste %s: erreicht niemanden', (_name, ziel) => {
		gesperrt = true;
		loese(ziel(), 'keydown');
		expect(anwendung.fensterFang).not.toHaveBeenCalled();
		expect(anwendung.fenster).not.toHaveBeenCalled();
		expect(anwendung.dokument).not.toHaveBeenCalled();
	});

	// Beim Loslassen klickt der Browser, was dann unter dem Finger liegt. Sperrte erst das Antippen, war das
	// „Abmelden“ am Sperrbildschirm.
	it('gesperrt klickt ein Antippen nichts, das außerhalb des Sperrbildschirms begann', () => {
		const klicktNichts = (/** @type {EventTarget} */ ziel) => {
			const e = new Event('touchend', { bubbles: true, cancelable: true });
			ziel.dispatchEvent(e);
			return e.defaultPrevented;
		};
		expect(klicktNichts(band), 'ohne Sperre').toBe(false);
		gesperrt = true;
		expect(klicktNichts(band)).toBe(true);
		expect(klicktNichts(passwort), 'am Sperrbildschirm').toBe(false);
	});

	it('abgebaut hält er nichts mehr fern', () => {
		gesperrt = true;
		abbauen();
		loese(band, 'keydown');
		expect(anwendung.fensterFang).toHaveBeenCalledTimes(1);
		expect(anwendung.fenster).toHaveBeenCalledTimes(1);
	});

	describe('nach dem Schlaf des Rechners', () => {
		beforeEach(() => {
			verschlafen = true;
		});
		/** @param {EventTarget} ziel @param {number} zeit  Millisekunden, wie der Browser sie an die Taste schreibt */
		function druecke(ziel, zeit) {
			const e = new KeyboardEvent('keydown', { key: '1', bubbles: true, cancelable: true });
			Object.defineProperty(e, 'timeStamp', { value: zeit });
			ziel.dispatchEvent(e);
			return e;
		}

		it.each(['keydown', 'pointerdown'])(
			'sperrt %s und kommt in der Anwendung nicht mehr an',
			(/** @type {string} */ name) => {
				const amKnopf = vi.fn();
				band.addEventListener(name, amKnopf);
				loese(band, name);
				expect(gesperrt).toBe(true);
				expect(amKnopf, 'Enter speicherte sonst die offene Maske').not.toHaveBeenCalled();
				expect(anwendung.fensterFang).not.toHaveBeenCalled();
				expect(anwendung.fenster).not.toHaveBeenCalled();
			}
		);

		// Der Sperrbildschirm nimmt den Fokus noch während der ersten Taste: Der Rest des Scans träfe das
		// Passwortfeld und ginge mit seinem Enter als Passwort zum Server.
		it('verschluckt einen Scan, der sperrt, bis zur letzten Taste', () => {
			const tasten = [druecke(band, 1000)];
			for (let i = 1; i <= 6; i++) tasten.push(druecke(passwort, 1000 + i * 40));
			expect(tasten.every((e) => e.defaultPrevented)).toBe(true);
			expect(amFeld).not.toHaveBeenCalled();

			expect(druecke(passwort, 1000 + 6 * 40 + 90).defaultPrevented, 'von Hand getippt').toBe(
				false
			);
			expect(amFeld).toHaveBeenCalledTimes(1);
		});
	});

	it('nach dem Aufschließen hört die Anwendung wieder', () => {
		gesperrt = true;
		loese(document.body, 'keydown');
		gesperrt = false;
		loese(document.body, 'keydown');
		expect(anwendung.fenster).toHaveBeenCalledTimes(1);
	});

	it('schirmt Tasten, Zeiger und Berührung ab', () => {
		for (const name of ['keydown', 'pointerdown', 'click', 'wheel', 'touchstart', 'contextmenu']) {
			expect(ABGESCHIRMT, name).toContain(name);
		}
	});
});
