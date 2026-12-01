import { describe, it, expect, vi, afterEach } from 'vitest';
import { render, screen, fireEvent } from '@testing-library/svelte';
import { tick } from 'svelte';

vi.mock('../../apiFetch.js', async (original) => ({
	.../** @type {any} */ (await original()),
	apiFetch: vi.fn(async () => Response.json([])),
	apiGet: vi.fn(async () => [])
}));

import { authStore } from '../../stores/authStore.svelte.js';
import SystemLogs from './SystemLogs.svelte';

// Beim Entsperren gelten die Rechte von dann. Ohne Reiter stünde sonst eine leere Seite da.
describe('System-Logs: Das Recht des offenen Reiters fällt weg', () => {
	const vorher = authStore.currentUser;
	afterEach(() => (authStore.currentUser = vorher));

	it.each(['Verwaltungsprotokoll', 'Theken-Auskunft'])('„%s“ weicht dem Logbuch', async (name) => {
		authStore.currentUser = /** @type {any} */ ({ rolle: 'admin', permissions: ['*'] });
		render(SystemLogs);
		await fireEvent.click(screen.getByRole('tab', { name }));
		expect(screen.getByRole('tab', { name }).ariaSelected).toBe('true');

		authStore.currentUser = /** @type {any} */ ({
			rolle: 'mitarbeiter',
			permissions: ['view_logs']
		});
		await tick();
		expect(screen.queryByRole('tab', { name })).toBeNull();
		expect(screen.getByRole('tab', { name: 'Allgemeines Logbuch' }).ariaSelected).toBe('true');
	});
});
