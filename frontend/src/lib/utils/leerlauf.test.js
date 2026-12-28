import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { AKTIVITAETS_EREIGNISSE, nachLeerlauf } from './leerlauf.js';

const FRIST = 60_000;

describe('nachLeerlauf', () => {
	beforeEach(() => void vi.useFakeTimers());
	afterEach(() => void vi.useRealTimers());

	it('ruft nach der Frist ohne Bedienung, einmal', () => {
		const fn = vi.fn();
		const beende = nachLeerlauf(FRIST, fn);
		vi.advanceTimersByTime(FRIST - 1);
		expect(fn).not.toHaveBeenCalled();
		vi.advanceTimersByTime(1);
		expect(fn).toHaveBeenCalledTimes(1);
		beende();
	});

	it.each(AKTIVITAETS_EREIGNISSE)('beginnt mit %s von vorn', (ereignis) => {
		const fn = vi.fn();
		const beende = nachLeerlauf(FRIST, fn);
		vi.advanceTimersByTime(FRIST - 1);
		window.dispatchEvent(new Event(ereignis));
		vi.advanceTimersByTime(FRIST - 1);
		expect(fn).not.toHaveBeenCalled();
		vi.advanceTimersByTime(1);
		expect(fn).toHaveBeenCalledTimes(1);
		beende();
	});

	// Im Ruhezustand des Rechners steht der Zeitgeber still, die Uhr nicht: Wer ihn weckt, sähe
	// sonst, was der Vorige offen ließ.
	it('ruft nach dem Aufwachen des Rechners bei der ersten Bedienung', () => {
		const fn = vi.fn();
		const beende = nachLeerlauf(FRIST, fn);
		vi.setSystemTime(Date.now() + 8 * FRIST);
		window.dispatchEvent(new Event('pointermove'));
		expect(fn).toHaveBeenCalledTimes(1);
		beende();
	});

	it('ruft nicht mehr, wenn das Warten beendet ist', () => {
		const fn = vi.fn();
		nachLeerlauf(FRIST, fn)();
		window.dispatchEvent(new Event('keydown'));
		vi.advanceTimersByTime(2 * FRIST);
		expect(fn).not.toHaveBeenCalled();
	});
});
