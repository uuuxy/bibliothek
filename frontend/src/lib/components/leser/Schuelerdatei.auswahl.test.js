import { describe, it, expect, vi, afterEach } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';

const MIA = { id: 'l1', vorname: 'Mia', nachname: 'Muster', art: 'schueler', klasse: '7a' };
vi.mock('../../apiFetch.js', async (original) => ({
	.../** @type {any} */ (await original()),
	apiFetch: vi.fn(async (/** @type {string} */ pfad) =>
		Response.json(pfad.includes('q=zzz') ? [] : pfad.startsWith('/api/schueler?') ? [MIA] : [])
	),
	apiGet: vi.fn(async () => [])
}));

import { authStore } from '../../stores/authStore.svelte.js';
import Schuelerdatei from './Schuelerdatei.svelte';

// Ein Wechsel von Suche oder Reiter leert die Markierung (docs/sweeps.md, „Unsichtbar markiert“):
// Zurück bei der alten Suche stünde der Haken sonst wieder da, ohne dass ihn jemand gesetzt hat.
describe('Leserdatei: die Markierung für den Ausweisdruck', () => {
	const vorher = authStore.currentUser;
	afterEach(() => (authStore.currentUser = vorher));
	const haken = () =>
		/** @type {HTMLInputElement} */ (
			screen.getByLabelText('Mia Muster für den Ausweisdruck auswählen')
		);

	it('geht mit einer neuen Suche und mit dem Reiter', async () => {
		authStore.currentUser = /** @type {any} */ ({ rolle: 'admin', permissions: ['*'] });
		render(Schuelerdatei);
		await fireEvent.click(
			await screen.findByLabelText('Mia Muster für den Ausweisdruck auswählen')
		);
		expect(haken().checked).toBe(true);

		const suche = screen.getByLabelText('Leser suchen');
		await fireEvent.input(suche, { target: { value: 'zzz' } });
		await fireEvent.input(suche, { target: { value: '' } });
		await waitFor(() => expect(haken().checked).toBe(false));

		await fireEvent.click(haken());
		await fireEvent.click(screen.getByRole('tab', { name: 'Papierkorb' }));
		await fireEvent.click(screen.getByRole('tab', { name: 'Aktive Leser' }));
		await screen.findByLabelText('Mia Muster für den Ausweisdruck auswählen');
		expect(haken().checked).toBe(false);
	});
});
