import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', async (original) => ({
	.../** @type {any} */ (await original()),
	// Der Vorschlag zum Ersatzwert bleibt unterwegs: Die Suche wartet nicht auf ihn.
	apiFetch: vi.fn(() => new Promise(() => {})),
	apiClient: { post: vi.fn() }
}));
vi.mock('../../stores/snackbars.svelte.js', () => ({ snackbars: { addToast: vi.fn() } }));

import { apiClient } from '../../apiFetch.js';
import { serverAntwort } from '../../serverAntwort.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { useLeserakte } from './useLeserakte.svelte.js';
import SchadenMeldenDialog from './SchadenMeldenDialog.svelte';

// Ein Buch, das laut Leser zurückgegeben, aber nicht gefunden ist, wird gesucht: Die Ausleihe
// bleibt, und es entsteht keine Forderung. Deshalb fragt der Dialog nach keinem Betrag, und der
// Knopf ist nicht rot (internal/repository/ausleihe_gesucht.go).
const buch = { id: 'e1', ausleihe_id: 'a1', titel: 'Andorra', barcode_id: '4000000000108' };

beforeEach(() => {
	vi.clearAllMocks();
});

describe('Verlust oder Schaden melden: gesucht', () => {
	it('meldet ohne Betrag und ohne auf den Vorschlag zu warten', async () => {
		const onSubmit = vi.fn();
		const screen = render(SchadenMeldenDialog, { ausleihe: buch, onCancel: vi.fn(), onSubmit });
		const melden = /** @type {HTMLButtonElement} */ (screen.getByText('Melden').closest('button'));
		expect(melden.disabled, 'ein Verlust wartet auf den Vorschlag').toBe(true);
		expect(melden.className).toContain('bg-error');

		await fireEvent.click(screen.getByLabelText('Laut Schüler zurückgegeben, nicht gefunden'));
		const text = (screen.container.textContent ?? '').replace(/\s+/g, ' ');
		expect(screen.queryByLabelText(/Ersatzbetrag/)).toBeNull();
		expect(text).toContain('Die Ausleihe bleibt bestehen.');
		expect(melden.disabled).toBe(false);
		expect(melden.className).toContain('bg-primary');
		const grund = /** @type {HTMLInputElement} */ (screen.getByLabelText(/Grund/));
		expect(grund.value, 'die Vorgabe „Verloren“ passt zur Suche nicht').toBe('');

		await fireEvent.input(grund, { target: { value: 'Sagt, am 10.12. abgegeben' } });
		await fireEvent.click(melden);
		expect(onSubmit).toHaveBeenCalledWith('Sagt, am 10.12. abgegeben', 0, 'gesucht');
	});

	it('nennt beim Kollegium den Ausleiher und fehlt beim Gerät', () => {
		const kollege = render(SchadenMeldenDialog, {
			ausleihe: { ...buch, ohneForderung: true },
			onCancel: vi.fn(),
			onSubmit: vi.fn()
		});
		expect(kollege.getByLabelText('Laut Ausleiher zurückgegeben, nicht gefunden')).toBeTruthy();
		kollege.unmount();

		const geraet = render(SchadenMeldenDialog, {
			ausleihe: { ...buch, ist_geraet: true },
			onCancel: vi.fn(),
			onSubmit: vi.fn()
		});
		expect(geraet.queryByText(/nicht gefunden/)).toBeNull();
	});

	it('geht an die Ausleihe statt an die Schadensmeldung', async () => {
		vi.mocked(apiClient.post).mockResolvedValue(serverAntwort(200, { status: 'ok' }));
		const st = useLeserakte();
		st.oeffneSchaden(buch);

		expect(await st.meldeSchaden('L1', 'Notiz', 0, 'gesucht')).toBe('');
		expect(apiClient.post).toHaveBeenCalledWith('/api/ausleihen/a1/gesucht', { grund: 'Notiz' });
		expect(snackbars.addToast).toHaveBeenCalledWith(
			'Als gesucht gemeldet. Das Buch steht unter „Meldungen“ und wird nicht gemahnt.',
			'success'
		);
		expect(st.schadenOffen).toBe(false);
	});

	it('meldet Verlust und Schaden weiter mit Forderung', async () => {
		vi.mocked(apiClient.post).mockResolvedValue(serverAntwort(200, { status: 'ok' }));
		const st = useLeserakte();
		st.oeffneSchaden(buch);

		await st.meldeSchaden('L1', 'nass', 5, 'beschaedigt');
		expect(apiClient.post).toHaveBeenCalledWith('/api/damage/report', {
			loan_id: 'a1',
			schueler_id: 'L1',
			copy_id: 'e1',
			beschreibung: 'nass',
			art: 'beschaedigt',
			betrag: 5
		});
	});
});
