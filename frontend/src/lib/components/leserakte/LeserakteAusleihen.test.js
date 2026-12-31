import { describe, it, expect, vi } from 'vitest';
import { render } from '@testing-library/svelte';

// Das echte Modul bleibt, weil authStore beim Laden einen Haken darin anmeldet.
vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn(async () => ({ ok: true, json: async () => ({}) })),
	apiClient: { post: vi.fn(async () => ({ ok: true, json: async () => ({}) })) }
}));

import LeserakteAusleihen from './LeserakteAusleihen.svelte';

// Rauchtest des Reiters: Ein nicht durchgereichtes Prop ließe still eine ganze Karte leer.
const daten = {
	buecher: [{ id: 'b1', titel: 'Der Hobbit', barcode_id: 'B-1', rueckgabe_frist: '2026-10-01' }],
	vormerkungen: [{ id: 'v1', titel: 'Momo', status: 'wartend', erstellt_am: '2026-09-01' }],
	onChanged: () => {}
};

describe('LeserakteAusleihen', () => {
	it('zeigt Ausleihen und Vormerkungen', () => {
		const screen = render(LeserakteAusleihen, daten);

		expect(screen.getByText(/Der Hobbit/)).toBeTruthy();
		expect(screen.getByText(/Momo/)).toBeTruthy();
	});

	// Eine leere Karte sähe aus wie „nichts reserviert": Der gescheiterte Abruf steht darüber.
	it('nennt die Listen, deren Abruf gescheitert ist', () => {
		const screen = render(LeserakteAusleihen, {
			...daten,
			fehlendeListen: [{ name: 'Reservierungen', grund: 'Datenbank nicht erreichbar' }]
		});
		const hinweis = screen.getByRole('alert');
		expect(hinweis.textContent).toMatch(
			/Nicht geladen: Reservierungen wegen „Datenbank nicht erreichbar“/
		);
	});

	it('schweigt, wenn alles geladen ist', () => {
		const screen = render(LeserakteAusleihen, { ...daten, fehlendeListen: [] });
		expect(screen.queryByRole('alert')).toBeNull();
	});
});
