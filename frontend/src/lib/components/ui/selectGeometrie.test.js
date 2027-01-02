import { describe, it, expect, beforeEach } from 'vitest';
import { berechneBox, lageUnter, LISTE_MAX } from './selectGeometrie.js';

/** Ein Feld an dieser Stelle, so wie getBoundingClientRect es liefert. @param {number} top */
const feld = (top) =>
	/** @type {HTMLElement} */ (
		/** @type {unknown} */ ({
			getBoundingClientRect: () => ({ left: 100, top, bottom: top + 36, width: 240 })
		})
	);

describe('berechneBox', () => {
	beforeEach(() => {
		Object.defineProperty(window, 'innerHeight', { value: 600, configurable: true });
	});

	it('öffnet unter dem Feld, wenn die Liste dort Platz hat', () => {
		expect(berechneBox(feld(100), 3)).toEqual({ left: 100, top: 140, breite: 240 });
	});

	it('öffnet über dem Feld, wenn unten kein Platz ist und oben mehr', () => {
		// Drei Einträge sind 160 px hoch, unter dem Feld bleiben 64 px.
		expect(berechneBox(feld(500), 3).top).toBe(500 - 160 - 4);
	});

	it('rechnet die Trennlinie vor dem letzten Eintrag mit', () => {
		// Drei Einträge sind 160 px hoch, mit Linie 177 px; unter dem Feld bleiben 174 px.
		expect(berechneBox(feld(390), 3).top).toBe(430);
		expect(berechneBox(feld(390), 3, true).top).toBe(390 - 177 - 4);
	});

	it('rückt ins Fenster, wenn die Liste weder darunter noch darüber passt', () => {
		// Zehn Einträge: 320 px. Unter dem Feld 314 px, darüber 250 px. Nach unten geöffnet lag
		// der letzte Eintrag 10 px unter dem Fensterrand.
		expect(berechneBox(feld(250), 10).top).toBe(600 - LISTE_MAX - 8);
	});
});

describe('lageUnter mit eigener Breite, wie beim Kalender', () => {
	/** Der linke Rand einer 360 px breiten Fläche in einem Fenster dieser Breite. @param {number} fenster */
	const links = (fenster) => {
		Object.defineProperty(window, 'innerWidth', { value: fenster, configurable: true });
		return lageUnter(feld(100), 320, 360).left;
	};

	it('beginnt am Feld und rückt nach links, wenn sie sonst rechts hinausragte', () => {
		expect(links(1280)).toBe(100);
		expect(links(440)).toBe(440 - 360 - 8);
	});

	it('steht mittig, wenn das Fenster kaum breiter ist als sie', () => {
		expect(links(370)).toBe(5);
		expect(links(360)).toBe(0);
	});
});
