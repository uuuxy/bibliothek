import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, waitFor } from '@testing-library/svelte';

// leseApiFehler bleibt echt (ARCHITEKTUR.md 8.14).
vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn(),
	apiClient: { post: vi.fn() }
}));

import { apiFetch } from '../../apiFetch.js';
import { serverAntwort } from '../../serverAntwort.js';
import { authStore } from '../../stores/authStore.svelte.js';
import Leserakte from './Leserakte.svelte';

// Sperren und Schaden melden haben je ein eigenes Recht, getrennt von „Leser bearbeiten“: Die Akte
// bietet ihre Knöpfe nur an, wer das Recht ihrer Tür hat (PATCH …/lock, POST /api/damage/report).
const buch = {
	id: 'x-1',
	ausleihe_id: 'a-1',
	barcode_id: 'B-1',
	titel: 'Der Zauberberg',
	ausgeliehen_am: '2026-11-01T10:00:00Z',
	rueckgabe_frist: '2026-11-15T10:00:00Z'
};

beforeEach(() => {
	vi.mocked(apiFetch).mockImplementation(async (url) =>
		String(url) === '/api/schueler/A'
			? serverAntwort(200, {
					id: 'A',
					vorname: 'Anna',
					nachname: 'Probe',
					klasse: '05A',
					entliehene_buecher: [buch]
				})
			: serverAntwort(200, [])
	);
});

/** @param {string[]} rechte */
async function oeffneAkteMit(rechte) {
	authStore.currentUser = /** @type {any} */ ({
		rolle: 'mitarbeiter',
		permissions: ['view_students', ...rechte]
	});
	render(Leserakte, { leser: { id: 'A' }, onDeselect: vi.fn() });
	await waitFor(() => expect(screen.getAllByText('Der Zauberberg').length).toBeGreaterThan(0));
}

describe('Leserakte: Sperren und Schaden melden', () => {
	it('bietet mit „Leser bearbeiten“ allein keinen der beiden Knöpfe', async () => {
		await oeffneAkteMit(['edit_students']);
		expect(screen.getByRole('button', { name: 'Bearbeiten' })).toBeTruthy();
		expect(screen.queryByRole('button', { name: 'Schüler sperren' })).toBeNull();
		expect(screen.queryByRole('button', { name: 'Verlust oder Schaden melden' })).toBeNull();
	});

	it('bietet beide mit ihren Rechten an', async () => {
		await oeffneAkteMit(['lock_students', 'report_damage']);
		expect(screen.getByRole('button', { name: 'Schüler sperren' })).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Verlust oder Schaden melden' })).toBeTruthy();
	});
});
