import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';

vi.mock('$lib/components/scanner/barcodeErkennung.js', () => ({
	erzeugeBarcodeErkenner: vi.fn(async () => ({ detector: { detect: async () => [] } }))
}));

import StrichcodeScannerOverlay from './StrichcodeScannerOverlay.svelte';

// Das Fenster zum ISBN-Scannen deckt die Buchmaske ab und ist modal wie ui/Dialog: Der Fokus geht
// hinein, Tab bleibt darin, und beim Schließen kehrt er an den Kamera-Knopf zurück (M3 Dialogs,
// Accessibility: „focus should automatically land on the first interactive element“).
describe('StrichcodeScannerOverlay: Fokus wie in einem Dialog', () => {
	beforeEach(() => {
		// Die Kamera antwortet nie; das Fenster steht, ohne dass ein Bild kommt.
		Object.defineProperty(navigator, 'mediaDevices', {
			configurable: true,
			value: { getUserMedia: vi.fn(() => new Promise(() => {})) }
		});
		// jsdom rechnet kein Layout; ohne die Attrappe fände die Falle keinen Kandidaten.
		vi.spyOn(HTMLElement.prototype, 'getClientRects').mockReturnValue(
			/** @type {any} */ ([{ width: 1, height: 1 }])
		);
	});

	afterEach(() => {
		vi.restoreAllMocks();
		document.body.innerHTML = '';
	});

	it('ist ein benannter modaler Dialog, hält den Fokus und gibt ihn dem Kamera-Knopf zurück', async () => {
		const kameraKnopf = document.createElement('button');
		kameraKnopf.textContent = 'ISBN mit der Kamera scannen';
		document.body.append(kameraKnopf);
		kameraKnopf.focus();

		render(StrichcodeScannerOverlay, { props: { isScanning: true, onScan: vi.fn() } });

		const dialog = screen.getByRole('dialog', { name: 'ISBN scannen' });
		expect(dialog.getAttribute('aria-modal')).toBe('true');
		const kreuz = screen.getByRole('button', { name: 'Scanner schließen' });
		await waitFor(() => expect(document.activeElement).toBe(kreuz));

		// Tab vom letzten Halt führt zurück in den Dialog, nicht auf die Seite dahinter.
		const halte = [...dialog.querySelectorAll('button:not([disabled])')];
		/** @type {HTMLElement} */ (halte.at(-1)).focus();
		const taste = new KeyboardEvent('keydown', { key: 'Tab', bubbles: true, cancelable: true });
		document.activeElement?.dispatchEvent(taste);
		expect(taste.defaultPrevented).toBe(true);
		expect(dialog.contains(document.activeElement)).toBe(true);

		await fireEvent.click(kreuz);
		await waitFor(() => expect(document.activeElement).toBe(kameraKnopf));
	});
});
