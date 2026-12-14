import { describe, it, expect, vi, afterEach } from 'vitest';
import { render, screen, fireEvent } from '@testing-library/svelte';

const WERA = { id: 'e1', vorname: 'Wera', nachname: 'Weggegangen', art: 'schueler' };
vi.mock('../../apiFetch.js', async (original) => ({
	.../** @type {any} */ (await original()),
	apiFetch: vi.fn(async (/** @type {string} */ pfad) =>
		Response.json(pfad.startsWith('/api/schueler?') ? [WERA] : [])
	),
	apiGet: vi.fn(async () => [])
}));

import { apiFetch } from '../../apiFetch.js';
import { authStore } from '../../stores/authStore.svelte.js';
import { uiStore } from '../../stores/uiStore.svelte.js';
import Schuelerdatei from './Schuelerdatei.svelte';

// Die Akte baut die Liste ab. Das Suchwort der aktiven Leser hält schuelerSuche.svelte.js.
describe('Leserdatei: zurück aus der Akte', () => {
	const vorher = authStore.currentUser;
	afterEach(() => {
		authStore.currentUser = vorher;
		uiStore.activeTab = 'kiosk';
	});

	it('steht das Suchwort der Ehemaligen noch da, und die Liste dazu', async () => {
		authStore.currentUser = /** @type {any} */ ({ rolle: 'admin', permissions: ['*'] });
		render(Schuelerdatei);
		await fireEvent.click(await screen.findByRole('tab', { name: 'Ehemalige' }));
		const feld = () => screen.findByLabelText(/suchen/i);
		await fireEvent.input(await feld(), { target: { value: 'Wegge' } });

		await fireEvent.click(
			await screen.findByRole('button', { name: 'Profil von Wera Weggegangen anzeigen' })
		);
		await fireEvent.click(await screen.findByRole('button', { name: /schließen/i }));
		expect(screen.getByRole('tab', { name: 'Ehemalige' }).ariaSelected).toBe('true');
		expect(await feld()).toHaveProperty('value', 'Wegge');
		const gefragt = vi.mocked(apiFetch).mock.calls.map(([pfad]) => String(pfad));
		expect(gefragt.filter((pfad) => pfad.includes('status=ehemalige')).at(-1)).toContain('q=Wegge');
	});

	it.each(['mahnwesen', 'graduates'])('führt das Kreuz dorthin zurück: %s', async (liste) => {
		authStore.currentUser = /** @type {any} */ ({ rolle: 'admin', permissions: ['*'] });
		uiStore.activeTab = liste;
		uiStore.oeffneAkte('e1');
		render(Schuelerdatei);
		await fireEvent.click(await screen.findByRole('button', { name: 'Akte schließen' }));
		expect(uiStore.activeTab).toBe(liste);
	});
});
