import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, waitFor } from '@testing-library/svelte';

let erkannt = '';
const detect = vi.fn(async () => (erkannt ? [{ rawValue: erkannt }] : []));
vi.mock('$lib/components/scanner/barcodeErkennung.js', () => ({
	erzeugeBarcodeErkenner: vi.fn(async () => ({ detector: { detect } }))
}));

import KameraScanner from './KameraScanner.svelte';

// Die Kamera sieht denselben Strichcode in vielen Bildern hintereinander. Bis der Aufrufer sie
// abschaltet, wird er nur einmal gemeldet: Ein anderer Code zählt sofort, derselbe erst nach der
// Pause von drei Sekunden wieder.
describe('KameraScanner: ein Code wird einmal gemeldet', () => {
	let jetzt = 1_000_000;

	beforeEach(() => {
		erkannt = '';
		detect.mockClear();
		vi.spyOn(Date, 'now').mockImplementation(() => jetzt);
		Object.defineProperty(navigator, 'mediaDevices', {
			configurable: true,
			value: { getUserMedia: vi.fn(async () => ({ getTracks: () => [{ stop: vi.fn() }] })) }
		});
		HTMLMediaElement.prototype.play = vi.fn(async () => {});
		vi.spyOn(HTMLMediaElement.prototype, 'readyState', 'get').mockReturnValue(4);
		vi.stubGlobal('requestAnimationFrame', (/** @type {FrameRequestCallback} */ f) =>
			setTimeout(() => f(0), 0)
		);
	});

	afterEach(() => {
		vi.restoreAllMocks();
		vi.unstubAllGlobals();
	});

	/** Wartet, bis die Erkennung noch einige Bilder gesehen hat. */
	async function weitereBilder() {
		const stand = detect.mock.calls.length;
		await waitFor(() => expect(detect.mock.calls.length).toBeGreaterThan(stand + 2), {
			timeout: 2000
		});
	}

	it('meldet denselben Code einmal, einen anderen sofort, denselben nach der Pause wieder', async () => {
		const onDecode = vi.fn();
		const ansicht = render(KameraScanner, { props: { onDecode, onStatusChange: vi.fn() } });
		await waitFor(() => expect(detect).toHaveBeenCalled(), { timeout: 2000 });

		erkannt = 'B-1';
		await weitereBilder();
		expect(onDecode.mock.calls).toEqual([['B-1']]);

		erkannt = 'B-2';
		await weitereBilder();
		expect(onDecode.mock.calls).toEqual([['B-1'], ['B-2']]);

		jetzt += 3001;
		await weitereBilder();
		expect(onDecode.mock.calls).toEqual([['B-1'], ['B-2'], ['B-2']]);

		// Hält die Schleife an, bevor das Aufräumen die Attrappen zurücknimmt.
		ansicht.unmount();
	});

	// Angehalten wird, wenn die Theke geleert, der Bildschirm gesperrt oder die Kamera geschlossen
	// wird. Das letzte Bild steckt dann womöglich noch in der Erkennung.
	it('meldet aus dem Bild vor dem Anhalten nichts mehr und liest danach nur in einer Schleife', async () => {
		/** @type {((codes: { rawValue: string }[]) => void)[]} */
		const gib = [];
		const haengt = () => new Promise((/** @type {(codes: any) => void} */ ja) => gib.push(ja));
		detect.mockImplementationOnce(haengt).mockImplementationOnce(haengt);
		const onDecode = vi.fn();
		const ansicht = render(KameraScanner, { props: { onDecode, onStatusChange: vi.fn() } });
		await waitFor(() => expect(gib).toHaveLength(1), { timeout: 2000 });

		ansicht.component.stopScanner();
		ansicht.component.startScanner();
		await waitFor(() => expect(gib).toHaveLength(2), { timeout: 2000 });
		gib[0]([{ rawValue: 'B-1' }]);
		await new Promise((weiter) => setTimeout(weiter, 150));

		expect(onDecode, 'der Code von vor dem Anhalten').not.toHaveBeenCalled();
		expect(detect, 'die alte Schleife läuft neben der neuen').toHaveBeenCalledTimes(2);
		ansicht.unmount();
	});
});
