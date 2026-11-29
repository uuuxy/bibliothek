import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, fireEvent, cleanup, waitFor } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiClient: { post: vi.fn() }
}));

import { apiClient } from '../../apiFetch.js';
import WebcamAufnahme from './WebcamAufnahme.svelte';

const spur = { stop: vi.fn() };

beforeEach(() => {
	vi.clearAllMocks();
	Object.defineProperty(navigator, 'mediaDevices', {
		configurable: true,
		value: { getUserMedia: vi.fn(async () => ({ getTracks: () => [spur] })) }
	});
});
afterEach(cleanup);

/** @param {any} screen */
const knopf = (screen) =>
	/** @type {HTMLButtonElement} */ (screen.getByRole('button', { name: 'Foto aufnehmen' }));

/** Das erste Bild der Kamera. @param {HTMLElement} wurzel */
async function erstesBild(wurzel) {
	const video = /** @type {HTMLVideoElement} */ (wurzel.querySelector('video'));
	Object.defineProperty(video, 'videoWidth', { configurable: true, value: 1920 });
	Object.defineProperty(video, 'videoHeight', { configurable: true, value: 1080 });
	await fireEvent(video, new Event('loadedmetadata'));
}

const oeffne = () =>
	render(WebcamAufnahme, { leserKennung: 's1', onCapture: vi.fn(), onClose: vi.fn() });

describe('WebcamAufnahme', () => {
	// Vor dem ersten Bild gibt es nichts aufzunehmen: Der Server bekäme ein leeres Foto.
	it('nimmt erst auf, wenn das erste Bild da ist', async () => {
		const screen = oeffne();
		await waitFor(() => expect(navigator.mediaDevices.getUserMedia).toHaveBeenCalled());
		expect(knopf(screen).disabled).toBe(true);
		await fireEvent.click(knopf(screen));
		expect(apiClient.post).not.toHaveBeenCalled();
		await erstesBild(document.body);
		expect(knopf(screen).disabled).toBe(false);
	});

	// Die Meldung steht anstelle des Suchers; eine Kamera, die dahinter weiterliefe, sähe niemand.
	it('hält die Kamera an, wenn die Aufnahme scheitert', async () => {
		vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue(null);
		const screen = oeffne();
		await waitFor(() => expect(navigator.mediaDevices.getUserMedia).toHaveBeenCalled());
		await erstesBild(document.body);
		spur.stop.mockClear();
		await fireEvent.click(knopf(screen));
		await waitFor(() =>
			expect(screen.getByRole('alert').textContent).toContain('Aufnahme fehlgeschlagen')
		);
		expect(spur.stop).toHaveBeenCalled();

		// „Erneut versuchen“ startet neu, und wieder zählt erst das erste Bild.
		await fireEvent.click(screen.getByRole('button', { name: 'Erneut versuchen' }));
		await waitFor(() => expect(knopf(screen)).toBeTruthy());
		expect(knopf(screen).disabled).toBe(true);
	});
});
