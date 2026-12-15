import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', async (original) => ({
	.../** @type {any} */ (await original()),
	apiPut: vi.fn()
}));

import { apiPut } from '../../apiFetch.js';
import FachFarbe from './FachFarbe.svelte';

/** @param {string} [etikett_farbe] */
function zeige(etikett_farbe) {
	const ongeaendert = vi.fn();
	render(FachFarbe, {
		fach: { id: 'f1', bezeichnung: 'Biologie', etikett_farbe },
		ongeaendert
	});
	return ongeaendert;
}

const oeffne = () =>
	fireEvent.click(screen.getByRole('button', { name: 'Etikettfarbe von „Biologie“' }));

// Die Farbe der Signaturetiketten wählt ein Menü mit einem Farbfeld je Farbe; die gewählte trägt
// den Haken. Gespeichert wird nur die Farbe: Ein Name, den ein anderer Platz inzwischen geändert
// hat, ginge sonst verloren.
describe('FachFarbe', () => {
	// In Klammern: Gäbe der Schritt die Attrappe zurück, riefe Vitest sie nach dem Test als
	// Aufräumschritt auf.
	beforeEach(() => {
		vi.mocked(apiPut).mockReset();
	});

	it('bietet „Keine Farbe“ und die Farben an, die gewählte mit Haken', async () => {
		zeige('#4a86e8');
		await oeffne();
		const eintraege = screen.getAllByRole('menuitemradio');
		expect(eintraege.map((e) => e.textContent?.trim())).toEqual([
			'Keine Farbe',
			'Rot',
			'Orange',
			'Gelb',
			'Grün',
			'Hellgrün',
			'Blau',
			'Lila',
			'Rosa',
			'Grau'
		]);
		const gewaehlt = eintraege.filter((e) => e.getAttribute('aria-checked') === 'true');
		expect(gewaehlt.map((e) => e.textContent?.trim())).toEqual(['Blau']);
	});

	it('speichert nur die gewählte Farbe und lädt dann die Liste neu', async () => {
		vi.mocked(apiPut).mockResolvedValue({});
		const ongeaendert = zeige();
		await oeffne();
		await fireEvent.click(screen.getByRole('menuitemradio', { name: 'Grün' }));
		expect(apiPut).toHaveBeenCalledWith('/api/systematics/f1', { etikett_farbe: '#16a766' });
		await waitFor(() => expect(ongeaendert).toHaveBeenCalledOnce());
	});

	it('nimmt die Farbe mit „Keine Farbe“ weg und schickt nichts für die schon gewählte', async () => {
		vi.mocked(apiPut).mockResolvedValue({});
		zeige('#fb4c2f');
		await oeffne();
		await fireEvent.click(screen.getByRole('menuitemradio', { name: 'Rot' }));
		expect(apiPut).not.toHaveBeenCalled();
		await oeffne();
		await fireEvent.click(screen.getByRole('menuitemradio', { name: 'Keine Farbe' }));
		expect(apiPut).toHaveBeenCalledWith('/api/systematics/f1', { etikett_farbe: '' });
	});

	it('lädt nach einer Ablehnung nicht neu; die Meldung zeigt apiPut', async () => {
		vi.mocked(apiPut).mockRejectedValue(
			Object.assign(new Error('Dieses Fach gibt es nicht mehr'), { handled: true })
		);
		const ongeaendert = zeige();
		await oeffne();
		await fireEvent.click(screen.getByRole('menuitemradio', { name: 'Blau' }));
		await waitFor(() => expect(apiPut).toHaveBeenCalledOnce());
		expect(ongeaendert).not.toHaveBeenCalled();
	});
});
