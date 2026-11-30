import { describe, it, expect, vi, beforeEach } from 'vitest';
import { createRawSnippet } from 'svelte';
import { render, screen, fireEvent } from '@testing-library/svelte';
import EingabeDialog from './EingabeDialog.svelte';

const onbestaetigen = vi.fn();
const feld = () => /** @type {HTMLInputElement} */ (screen.getByLabelText('Name'));
const knopf = () => screen.getByRole('button', { name: 'Umbenennen' });

const oeffne = () =>
	render(EingabeDialog, {
		open: true,
		titel: '„Deutsch“ umbenennen',
		aktion: 'Umbenennen',
		gueltig: true,
		onclose: () => {},
		onbestaetigen,
		children: createRawSnippet(() => ({
			render: () => '<input aria-label="Name" value="Deutsch" />'
		}))
	});

/**
 * Tippt Zeichen und Enter im festen Abstand; liefert das Enter.
 * @param {HTMLElement} ziel @param {string} text @param {number} abstand
 */
function tippe(ziel, text, abstand) {
	let zeit = 1000;
	/** @param {string} key */
	const druecke = (key) => {
		const e = new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true });
		Object.defineProperty(e, 'timeStamp', { value: (zeit += abstand) });
		ziel.dispatchEvent(e);
		return e;
	};
	for (const key of text) {
		druecke(key);
		if (ziel instanceof HTMLInputElement) ziel.value += key;
	}
	return druecke('Enter');
}

// Ein Handscanner tippt in das Feld mit dem Fokus und endet mit Enter. Im Dialog „Fach umbenennen“
// hieße das Fach danach nach der Nummer des Buchs, an allen seinen Büchern.
describe('EingabeDialog: Scan', () => {
	beforeEach(() => {
		onbestaetigen.mockClear();
	});

	it('ein Scan ins offene Feld bestätigt nichts, und das Feld steht wie davor', () => {
		oeffne();
		expect(tippe(feld(), 'B-00123', 5).defaultPrevented).toBe(true);
		expect(feld().value).toBe('Deutsch');
		expect(onbestaetigen).not.toHaveBeenCalled();
	});

	it('das Enter eines Scans drückt auch den Knopf nicht', () => {
		oeffne();
		expect(tippe(knopf(), 'B-00123', 5).defaultPrevented).toBe(true);
	});

	it('wer tippt, bestätigt mit Enter', async () => {
		oeffne();
		expect(tippe(feld(), ' als Fremdsprache', 120).defaultPrevented).toBe(false);
		expect(feld().value).toBe('Deutsch als Fremdsprache');
		await fireEvent.submit(/** @type {HTMLFormElement} */ (feld().form));
		expect(onbestaetigen).toHaveBeenCalledTimes(1);
	});
});
