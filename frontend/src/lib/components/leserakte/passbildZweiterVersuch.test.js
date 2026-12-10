import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, screen, fireEvent } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiClient: { post: vi.fn() }
}));

import { apiClient } from '../../apiFetch.js';
import { serverAntwort } from '../../serverAntwort.js';
import WebcamAufnahme from './WebcamAufnahme.svelte';

// Scheitert die Aufnahme selbst, holt „Erneut versuchen" eine zweite Kamera. Die erste muss davor
// angehalten sein: Sonst liefe sie weiter, auch nach dem Schließen des Dialogs, in Chromium,
// Firefox und WebKit. Ein gescheitertes Speichern nennt dagegen ein eigener Dialog, und der
// Zuschnitt bleibt stehen (WebcamAufnahme.test.js).
describe('Passbild: der zweite Versuch nach einer gescheiterten Aufnahme', () => {
	/** @type {{ stop: import('vitest').Mock }[]} */
	let spuren;
	/** @type {import('vitest').Mock} */
	let kamera;

	beforeEach(() => {
		vi.useFakeTimers();
		spuren = [];
		kamera = vi.fn(async () => {
			const spur = { stop: vi.fn() };
			spuren.push(spur);
			return { getTracks: () => [spur] };
		});
		Object.defineProperty(navigator, 'mediaDevices', {
			configurable: true,
			value: { getUserMedia: kamera }
		});
		HTMLMediaElement.prototype.play = vi.fn(async () => {});
		vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue(
			/** @type {any} */ ({ drawImage: vi.fn() })
		);
		vi.spyOn(HTMLCanvasElement.prototype, 'toDataURL').mockReturnValue('data:image/jpeg;base64,AA');
	});

	afterEach(() => {
		vi.useRealTimers();
		vi.restoreAllMocks();
	});

	/** Das erste Bild der Kamera; vorher nimmt der Dialog nichts auf. */
	async function erstesBild() {
		const video = /** @type {HTMLVideoElement} */ (document.querySelector('video'));
		Object.defineProperty(video, 'videoWidth', { configurable: true, value: 1920 });
		Object.defineProperty(video, 'videoHeight', { configurable: true, value: 1080 });
		await fireEvent(video, new Event('loadedmetadata'));
	}

	it('hält die erste Kamera an, bevor es die zweite holt', async () => {
		vi.mocked(HTMLCanvasElement.prototype.toDataURL).mockImplementationOnce(() => {
			throw new Error('Zeichenfläche verloren');
		});
		vi.mocked(apiClient.post).mockResolvedValueOnce(
			serverAntwort(200, { url: '/api/schueler/s1/photo' })
		);
		const onCapture = vi.fn();
		const { unmount } = render(WebcamAufnahme, {
			props: { leserKennung: 's1', onCapture, onClose: vi.fn() }
		});
		await vi.advanceTimersByTimeAsync(50);
		await erstesBild();

		await fireEvent.click(screen.getByRole('button', { name: 'Foto aufnehmen' }));
		await vi.advanceTimersByTimeAsync(50);
		expect(screen.getByText('Aufnahme fehlgeschlagen: Zeichenfläche verloren')).toBeTruthy();
		expect(spuren[0].stop, 'hinter der Meldung läuft die Kamera weiter').toHaveBeenCalled();

		await fireEvent.click(screen.getByRole('button', { name: 'Erneut versuchen' }));
		await vi.advanceTimersByTimeAsync(50);
		expect(kamera).toHaveBeenCalledTimes(2);
		expect(spuren[0].stop, 'die erste Kamera läuft neben der zweiten weiter').toHaveBeenCalled();
		await erstesBild();

		await fireEvent.click(screen.getByRole('button', { name: 'Foto aufnehmen' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Speichern' }));
		await vi.advanceTimersByTimeAsync(50);
		expect(onCapture).toHaveBeenCalledTimes(1);

		unmount();
		expect(spuren[1].stop).toHaveBeenCalled();
	});
});
