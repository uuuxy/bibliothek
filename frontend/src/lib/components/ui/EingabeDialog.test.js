import { describe, it, expect, vi, beforeEach } from 'vitest';
import { createRawSnippet } from 'svelte';
import { render, screen } from '@testing-library/svelte';
import { tippe } from '../../utils/scanTippen.js';
import EingabeDialog from './EingabeDialog.svelte';

const onbestaetigen = vi.fn();
const feld = () => /** @type {HTMLInputElement} */ (screen.getByLabelText('Name'));
const knopf = () => screen.getByRole('button', { name: 'Umbenennen' });

/** @param {Record<string, any>} [angaben] */
const oeffne = (angaben = {}) =>
	render(EingabeDialog, {
		open: true,
		titel: '„Deutsch“ umbenennen',
		aktion: 'Umbenennen',
		gueltig: true,
		onclose: () => {},
		onbestaetigen,
		children: createRawSnippet(() => ({
			render: () => '<input aria-label="Name" value="Deutsch" />'
		})),
		...angaben
	});

// Ein Handscanner tippt in das Feld mit dem Fokus und endet mit Enter. Im Dialog „Fach umbenennen“
// hieße das Fach danach nach der Nummer des Buchs, an allen seinen Büchern.
describe('EingabeDialog: Scan', () => {
	beforeEach(() => {
		onbestaetigen.mockClear();
	});

	it('ein Scan ins offene Feld bestätigt nichts, und das Feld steht wie davor', () => {
		oeffne();
		expect(tippe(feld(), 'B-00123').defaultPrevented).toBe(true);
		expect(feld().value).toBe('Deutsch');
		expect(onbestaetigen).not.toHaveBeenCalled();
	});

	it('das Enter eines Scans drückt auch den Knopf nicht', () => {
		oeffne();
		expect(tippe(knopf(), 'B-00123').defaultPrevented).toBe(true);
	});

	// Der Barcode eines Exemplars: Dort ist der Scan die Eingabe.
	it('mit onscan bekommt die Maske die Nummer, gleich wo der Fokus steht', () => {
		const onscan = vi.fn();
		oeffne({ onscan });
		tippe(feld(), 'B-00123');
		tippe(knopf(), 'B-00456');
		expect(onscan.mock.calls).toEqual([['B-00123'], ['B-00456']]);
		expect(onbestaetigen).not.toHaveBeenCalled();
	});

	it('wer tippt, bestätigt mit Enter', () => {
		oeffne();
		expect(tippe(feld(), ' als Fremdsprache', 120).defaultPrevented).toBe(false);
		expect(feld().value).toBe('Deutsch als Fremdsprache');
		expect(onbestaetigen).toHaveBeenCalledTimes(1);
	});
});
