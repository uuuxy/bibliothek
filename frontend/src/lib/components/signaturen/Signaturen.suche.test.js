import { describe, it, expect, vi, beforeEach } from 'vitest';
import { cleanup, render, screen, fireEvent } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', async (original) => ({
	.../** @type {any} */ (await original()),
	apiGet: vi.fn()
}));

import { apiGet } from '../../apiFetch.js';
import { beginneSystematikVorn } from '../../../inventur/lib/store.svelte.js';
import Signaturen from './Signaturen.svelte';

// Die Suche über die Signaturen liest wie die übrigen Listen und die Titelsuche im Katalog:
// Umlaute, Akzente und groß und klein zählen nicht, jedes Wort für sich, in beliebiger Folge, über
// Kürzel und Namen. Die Liste trägt nur Regaladressen, den Teil vor „ / “, wie GET /api/signaturen
// sie liefert.
describe('Signaturen: Suche', () => {
	beforeEach(() => {
		beginneSystematikVorn();
		vi.mocked(apiGet).mockReset();
		vi.mocked(apiGet).mockImplementation(async (/** @type {string} */ pfad) =>
			pfad === '/api/signaturen'
				? [
						{ signatur: 'D Mül', name: 'Krimi und Thriller', titel: 2, exemplare: 2 },
						{ signatur: 'LMF Deu 7', name: 'Deutsch 7', titel: 3, exemplare: 30 },
						{ signatur: 'LMF Bio 7', name: '', titel: 2, exemplare: 25 },
						{ signatur: 'LMF Deu 8', name: 'Deutsch 8', titel: 3, exemplare: 30 }
					]
				: []
		);
	});

	/** @param {string} wert */
	async function suche(wert) {
		render(Signaturen);
		await screen.findByText('LMF Deu 7');
		await fireEvent.input(screen.getByLabelText('Signatur suchen'), { target: { value: wert } });
	}

	it('findet „Mül“ mit ausgeschriebenem Umlaut', async () => {
		await suche('d muel');
		expect(screen.getByText('D Mül')).toBeTruthy();
		expect(screen.queryByText('LMF Deu 7')).toBeNull();
	});

	it('findet eine Signatur über ihren Namen', async () => {
		await suche('krimi');
		expect(screen.getByText('D Mül')).toBeTruthy();
		expect(screen.queryByText('LMF Deu 7')).toBeNull();
	});

	it('findet mit „LMF 7“ alle Signaturen des 7. Jahrgangs', async () => {
		await suche('lmf 7');
		expect(screen.getByText('LMF Deu 7')).toBeTruthy();
		expect(screen.getByText('LMF Bio 7')).toBeTruthy();
		expect(screen.queryByText('LMF Deu 8')).toBeNull();
	});

	it('steht nach dem Weg in die Buchakte und zurück noch da', async () => {
		await suche('krimi');
		cleanup();
		render(Signaturen);
		expect(await screen.findByText('D Mül')).toBeTruthy();
		expect(screen.getByLabelText('Signatur suchen')).toHaveProperty('value', 'krimi');
		expect(screen.queryByText('LMF Deu 7')).toBeNull();
	});

	it('findet die Wörter in jeder Folge', async () => {
		await suche('7 deu');
		expect(screen.getByText('LMF Deu 7')).toBeTruthy();
		expect(screen.queryByText('LMF Bio 7')).toBeNull();
		expect(screen.queryByText('LMF Deu 8')).toBeNull();
	});
});
