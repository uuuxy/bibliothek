import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, screen, fireEvent } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', async (original) => ({
	.../** @type {any} */ (await original()),
	apiGet: vi.fn(async () => [])
}));

import { apiGet } from '../../apiFetch.js';
import { appState, beginneSystematikVorn } from '../../../inventur/lib/store.svelte.js';
import { authStore } from '../../stores/authStore.svelte.js';
import Systematik from './Systematik.svelte';

/** @param {string} name */
const reiter = (name) => screen.getByRole('tab', { name });
const gewaehlt = () =>
	screen
		.getAllByRole('tab')
		.filter((r) => r.getAttribute('aria-selected') === 'true')
		.map((r) => r.textContent?.trim());

/** @param {string[]} permissions */
const meldeAn = (permissions) => {
	authStore.currentUser = /** @type {any} */ ({ rolle: 'mitarbeiter', permissions });
};

describe('Systematik & Schlagworte', () => {
	const vorher = authStore.currentUser;
	beforeEach(() => {
		vi.clearAllMocks();
		beginneSystematikVorn();
		meldeAn(['view_books', 'edit_systematik', 'edit_keywords']);
	});
	afterEach(() => {
		beginneSystematikVorn();
		authStore.currentUser = vorher;
	});

	it('trägt drei Reiter und beginnt mit den Signaturen', () => {
		render(Systematik);
		expect(screen.getByRole('tablist', { name: 'Systematik & Schlagworte' })).toBeTruthy();
		expect(screen.getAllByRole('tab').map((r) => r.textContent?.trim())).toEqual([
			'Signaturen',
			'Fächer',
			'Schlagworte'
		]);
		expect(gewaehlt()).toEqual(['Signaturen']);
		expect(screen.getByLabelText('Signatur suchen')).toBeTruthy();
	});

	it('zeigt je Reiter die Liste, die er nennt', async () => {
		render(Systematik);
		await fireEvent.click(reiter('Fächer'));
		expect(gewaehlt()).toEqual(['Fächer']);
		expect(await screen.findByRole('button', { name: 'Fach anlegen' })).toBeTruthy();
		expect(screen.queryByLabelText('Signatur suchen')).toBeNull();

		await fireEvent.click(reiter('Schlagworte'));
		expect(gewaehlt()).toEqual(['Schlagworte']);
		expect(screen.getByLabelText('Schlagwort suchen')).toBeTruthy();
		expect(screen.queryByRole('button', { name: 'Fach anlegen' })).toBeNull();

		await fireEvent.click(reiter('Signaturen'));
		expect(screen.getByLabelText('Signatur suchen')).toBeTruthy();
	});

	// Der Weg zurück aus der Buchakte baut die Seite neu auf.
	it('beginnt mit dem Reiter, der vorher offen war', () => {
		appState.systematikReiter = 'schlagworte';
		render(Systematik);
		expect(gewaehlt()).toEqual(['Schlagworte']);
	});

	// Der Server liest Fächer und die Bücher einer Signatur nur mit view_books; ohne das Recht ernteten
	// ihre Reiter 403 (frontend/e2e/rundgang-rechte.spec.js).
	describe('ohne view_books', () => {
		beforeEach(() => meldeAn(['edit_systematik', 'edit_keywords']));

		it('steht nur „Schlagworte“ da, und die beiden anderen laden nicht', async () => {
			render(Systematik);
			expect(screen.getAllByRole('tab').map((r) => r.textContent?.trim())).toEqual(['Schlagworte']);
			expect(gewaehlt()).toEqual(['Schlagworte']);
			expect(await screen.findByLabelText('Schlagwort suchen')).toBeTruthy();
			const geladen = vi.mocked(apiGet).mock.calls.map(([pfad]) => pfad);
			expect(geladen).not.toContain('/api/signaturen');
			expect(geladen).not.toContain('/api/systematics');
		});

		it('behält den gemerkten Reiter eines anderen, zeigt aber den ersten erlaubten', () => {
			appState.systematikReiter = 'faecher';
			render(Systematik);
			expect(gewaehlt()).toEqual(['Schlagworte']);
			expect(appState.systematikReiter).toBe('faecher');
		});
	});

	// Signaturen ordnen die Regale, Schlagworte dienen der Suche: zwei Aufgaben, zwei Rechte.
	it('zeigt ohne edit_keywords nur Signaturen und Fächer', () => {
		meldeAn(['view_books', 'edit_systematik']);
		render(Systematik);
		expect(screen.getAllByRole('tab').map((r) => r.textContent?.trim())).toEqual([
			'Signaturen',
			'Fächer'
		]);
	});

	it('nennt das fehlende Recht, wenn die Pflege ohne den Medienkatalog erlaubt ist', () => {
		meldeAn(['edit_systematik']);
		render(Systematik);
		expect(screen.queryByRole('tablist')).toBeNull();
		expect(screen.getByText(/brauchen zusätzlich das Recht „Medienkatalog anzeigen“/)).toBeTruthy();
		expect(apiGet).not.toHaveBeenCalled();
	});
});
