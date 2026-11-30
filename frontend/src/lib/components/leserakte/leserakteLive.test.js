import { it, expect, vi, beforeEach } from 'vitest';

const leitung = vi.hoisted(() => ({
	/** @type {any} */ name: null,
	/** @type {any} */ holeNeu: null,
	/** @type {any} */ gilt: null
}));
vi.mock('../../liveEvents.js', () => ({
	abonniereNeuladen: (
		/** @type {string} */ name,
		/** @type {() => any} */ holeNeu,
		/** @type {(e: any) => boolean} */ gilt
	) => {
		Object.assign(leitung, { name, holeNeu, gilt });
		return () => {};
	}
}));

import { ladeAkteBeiAenderung } from './leserakteLive.js';

const ladeNeu = vi.fn();
let offen = /** @type {string | undefined} */ ('leser-1');

/** Gilt eine Live-Meldung, wie sie die Leitung zustellt, der offenen Akte? @param {object} inhalt */
function gilt(inhalt) {
	const data = JSON.stringify(inhalt);
	return leitung.gilt({ data });
}

beforeEach(() => {
	offen = 'leser-1';
	ladeNeu.mockReset();
	ladeAkteBeiAenderung(() => offen, ladeNeu);
});

// Theke und Leserdatei laden die offene Akte neu, wenn sich an den Ausleihen dieses Lesers etwas ändert.
it('gilt jeder Meldung für den Leser der offenen Akte, keiner für einen anderen', () => {
	expect(leitung.name).toBe('action');
	for (const event of ['ausleihe', 'rueckgabe', 'fremdrueckgabe', 'aenderung']) {
		expect(gilt({ event, student_id: 'leser-1' }), event).toBe(true);
		expect(gilt({ event, student_id: 'leser-2' }), event).toBe(false);
	}
});

// Eine ganze Klasse verlängert, Mahnbriefe gedruckt, ein Titel gelöscht: Die Meldung nennt keinen Leser, und
// jede offene Akte kann betroffen sein. Eine Buchung ohne Leser bekommt nur ein Platz, der keine Akte zeigt.
it('gilt einer Änderung ohne Leser, nicht aber einer Buchung ohne Leser', () => {
	expect(gilt({ event: 'aenderung' })).toBe(true);
	expect(gilt({ event: 'ausleihe' })).toBe(false);
	expect(gilt({ event: 'rueckgabe' })).toBe(false);
});

// Scheitert das Laden, holt die Leitung es nach (abonniereNeuladen); ohne offene Akte ist nichts zu holen.
it('reicht weiter, ob das Laden kam, und lädt ohne offene Akte nicht', async () => {
	ladeNeu.mockResolvedValueOnce(false).mockResolvedValueOnce(true);
	expect(await leitung.holeNeu()).toBe(false);
	expect(await leitung.holeNeu()).toBe(true);

	offen = undefined;
	expect(leitung.holeNeu()).toBe(true);
	expect(gilt({ event: 'ausleihe', student_id: 'leser-1' })).toBe(false);
	expect(ladeNeu).toHaveBeenCalledTimes(2);
});
