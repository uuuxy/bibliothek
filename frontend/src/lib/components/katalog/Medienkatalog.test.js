import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', async (original) => ({
	.../** @type {any} */ (await original()),
	apiFetch: vi.fn(async () => Response.json([])),
	apiGet: vi.fn(async () => [])
}));

import { authStore } from '../../stores/authStore.svelte.js';
import { appState } from '../../../inventur/lib/store.svelte.js';
import Medienkatalog from './Medienkatalog.svelte';

/** @param {string[]} permissions */
function oeffneFaecher(permissions) {
	authStore.currentUser = { rolle: 'mitarbeiter', permissions };
	appState.katalogReiter = 'faecher';
	const k = render(Medienkatalog);
	const reiter = [...k.container.querySelectorAll('[role=tab]')];
	const gewaehlt = reiter.filter((t) => t.getAttribute('aria-selected') === 'true');
	return {
		reiter: reiter.map((t) => t.textContent?.trim()),
		gewaehlt: gewaehlt.map((t) => t.textContent?.trim()),
		anlegen: () => k.findByRole('button', { name: 'Fach anlegen' })
	};
}

// Der Reiter „Fächer“ gehört dem Recht edit_books. Gemerkt ist er aber über das Recht hinaus: von
// dem, der vorher hier arbeitete, oder weil das Recht während der Sitzung entzogen wurde. Ohne das
// Recht stand dann die Seite „Fächer“ da, in der Leiste war kein Reiter gewählt.
describe('Medienkatalog: der Reiter „Fächer“', () => {
	beforeEach(() => {
		appState.katalogReiter = 'catalog';
	});

	it('steht ohne das Recht nicht da, auch wenn er gemerkt ist', async () => {
		const k = oeffneFaecher(['view_books']);
		expect(k.reiter).not.toContain('Fächer');
		expect(k.gewaehlt).toEqual(['Suche & Filter']);
		await expect(k.anlegen()).rejects.toThrow('Unable to find role="button"');
	});

	it('bleibt mit dem Recht gewählt', async () => {
		const k = oeffneFaecher(['view_books', 'edit_books']);
		expect(k.gewaehlt).toEqual(['Fächer']);
		expect(await k.anlegen()).toBeTruthy();
	});
});
