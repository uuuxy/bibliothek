import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, fireEvent } from '@testing-library/svelte';

// Kommt eine Liste nicht, steht ihr Grund da: „Noch keine Signatur" und „Noch kein Buch trägt diese
// Signatur" wären falsche Auskünfte.
vi.mock('../../apiFetch.js', async (original) => ({
	.../** @type {any} */ (await original()),
	apiGet: vi.fn()
}));

import { apiGet } from '../../apiFetch.js';
import Signaturen from './Signaturen.svelte';
import SignaturRegal from './SignaturRegal.svelte';

const GRUND = 'Die Datenbank antwortet nicht';

describe('Signaturen: eine Liste kommt nicht', () => {
	beforeEach(() => {
		vi.mocked(apiGet).mockReset();
		vi.mocked(apiGet).mockRejectedValue(new Error(GRUND));
	});

	it('die Signaturen zeigen den Grund statt „Noch keine Signatur" und laden neu', async () => {
		render(Signaturen);
		await vi.waitFor(() => expect(screen.getByText('Signaturen nicht geladen')).toBeTruthy());
		expect(screen.getByText(GRUND)).toBeTruthy();
		expect(screen.queryByText('Noch keine Signatur')).toBeNull();

		vi.mocked(apiGet).mockResolvedValue([
			{ signatur: 'Kri', name: 'Krimi', titel: 1, exemplare: 1 }
		]);
		await fireEvent.click(screen.getByRole('button', { name: 'Erneut versuchen' }));
		expect(await screen.findByText('Krimi')).toBeTruthy();
	});

	it('die Bücher zeigen den Grund statt „Noch kein Buch" und laden neu', async () => {
		render(SignaturRegal, {
			props: { gruppe: { signatur: 'LMF Deu 7', name: '', titel: 3, exemplare: 9 } }
		});
		await vi.waitFor(() => expect(screen.getByText('Bücher nicht geladen')).toBeTruthy());
		expect(screen.getByText(GRUND)).toBeTruthy();
		expect(screen.queryByText(/Noch kein Buch/)).toBeNull();

		vi.mocked(apiGet).mockResolvedValue({ buecher: [], gekappt: false });
		await fireEvent.click(screen.getByRole('button', { name: 'Erneut versuchen' }));
		await vi.waitFor(() => expect(screen.getByText(/Noch kein Buch/)).toBeTruthy());
	});
});
