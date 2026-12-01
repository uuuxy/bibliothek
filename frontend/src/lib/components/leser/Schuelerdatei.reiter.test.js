import { describe, it, expect, vi, afterEach } from 'vitest';
import { render, screen, fireEvent } from '@testing-library/svelte';
import { tick } from 'svelte';

vi.mock('../../apiFetch.js', async (original) => ({
	.../** @type {any} */ (await original()),
	apiFetch: vi.fn(async () => Response.json([])),
	apiGet: vi.fn(async () => [])
}));

import { authStore } from '../../stores/authStore.svelte.js';
import Schuelerdatei from './Schuelerdatei.svelte';

// Beim Entsperren gelten die Rechte von dann. Der Papierkorb nennt gelöschte Leser.
describe('Leserdatei: Das Recht zu löschen fällt weg, während der Papierkorb offen ist', () => {
	const vorher = authStore.currentUser;
	afterEach(() => (authStore.currentUser = vorher));

	it('der Reiter geht samt Inhalt, es stehen die aktiven Leser', async () => {
		authStore.currentUser = /** @type {any} */ ({ rolle: 'admin', permissions: ['*'] });
		render(Schuelerdatei);
		await fireEvent.click(await screen.findByRole('tab', { name: 'Papierkorb' }));
		expect(screen.queryByLabelText('Leser suchen')).toBeNull();

		authStore.currentUser = /** @type {any} */ ({
			rolle: 'mitarbeiter',
			permissions: ['view_students']
		});
		await tick();
		expect(screen.queryByRole('tab', { name: 'Papierkorb' })).toBeNull();
		expect(screen.getByRole('tab', { name: 'Aktive Leser' }).ariaSelected).toBe('true');
		expect(screen.getByLabelText('Leser suchen')).toBeTruthy();
	});
});
