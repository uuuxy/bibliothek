import { describe, it, expect, vi, afterEach } from 'vitest';
import { render, screen } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', async (original) => ({
	.../** @type {any} */ (await original()),
	apiFetch: vi.fn(async () => Response.json([])),
	apiGet: vi.fn(async () => [])
}));

import { authStore } from '../../stores/authStore.svelte.js';
import Medienkatalog from './Medienkatalog.svelte';

// Signaturen, Fächer und Schlagworte stehen unter „Systematik & Schlagworte“. Stünde eine der Listen
// zusätzlich hier, wären es zwei Türen zur selben Ansicht.
describe('Medienkatalog: die Reiter', () => {
	const vorher = authStore.currentUser;
	afterEach(() => {
		authStore.currentUser = vorher;
	});

	it.each([
		['mit', ['view_books', 'edit_books']],
		['ohne', ['view_books']]
	])('sind %s edit_books dieselben drei', (_, permissions) => {
		authStore.currentUser = /** @type {any} */ ({ rolle: 'mitarbeiter', permissions });
		render(Medienkatalog);
		const reiter = screen.getAllByRole('tab');
		expect(reiter.map((r) => r.textContent?.trim())).toEqual([
			'Suche & Filter',
			'Titel-Verwaltung',
			'Geräte'
		]);
		expect(reiter.map((r) => r.getAttribute('aria-selected'))).toEqual(['true', 'false', 'false']);
	});

	// Im Bücherstapel werden Exemplare umgestellt oder gelöscht; wer keins von beidem darf, sieht ihn nicht.
	it.each([['edit_copies'], ['delete_copies']])('mit %s kommt der Bücherstapel dazu', (recht) => {
		authStore.currentUser = /** @type {any} */ ({
			rolle: 'mitarbeiter',
			permissions: ['view_books', recht]
		});
		render(Medienkatalog);
		expect(screen.getAllByRole('tab').map((r) => r.textContent?.trim())).toEqual([
			'Suche & Filter',
			'Titel-Verwaltung',
			'Geräte',
			'Bücherstapel'
		]);
	});
});
