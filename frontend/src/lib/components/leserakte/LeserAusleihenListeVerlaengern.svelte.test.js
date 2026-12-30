import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent, waitFor } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn()
}));
vi.mock('../../../inventur/lib/store.svelte.js', () => ({ melde: vi.fn() }));

import { apiFetch } from '../../apiFetch.js';
import { melde } from '../../../inventur/lib/store.svelte.js';
import { serverAntwort } from '../../serverAntwort.js';
import { authStore } from '../../stores/authStore.svelte.js';
import LeserAusleihenListe from './LeserAusleihenListe.svelte';
import { richteDoppelklickSchutzEin } from '../../utils/doppelklick.js';

// Ging die Antwort auf „Verlängern" verloren, verlängerte der zweite Klick noch einmal: Aus 21
// Tagen wurden 42 (Probe in Chromium, Firefox und WebKit). Die Liste schickt die
// Frist mit, die sie zeigt; steht am Server schon eine andere, kommt die jetzige in die Zeile.
describe('Ausleihliste: Verlängern', () => {
	const buch = () => ({
		id: 'ex-1',
		ausleihe_id: 'a-1',
		barcode_id: 'B-1',
		titel: 'Der Zauberberg',
		autor: 'Mann',
		ist_dauerleihe: false,
		ausgeliehen_am: '2026-09-01T10:00:00Z',
		rueckgabe_frist: '2026-09-28T11:00:00Z'
	});

	// Wie im Programm ein tiefes $state (useLeserakte, akte): Nur dann zeigt die Zeile ein neues Datum.
	const beobachtet = () => {
		const ausleihen = $state([buch()]);
		return ausleihen;
	};

	beforeEach(() => {
		vi.mocked(apiFetch).mockReset();
		vi.mocked(melde).mockReset();
		authStore.currentUser = { rolle: 'mitarbeiter', permissions: ['extend_loans'] };
	});

	// Beide Knöpfe hängen an extend_loans, die Akte selbst an view_students. Ab Werk hält eine
	// Rolle beide Rechte; fehlt extend_loans, lehnte der Server den Knopf ab. Das Pflegen des
	// Katalogs (edit_books) allein öffnet sie nicht mehr.
	it('bietet ohne extend_loans weder das Verlängern noch das Ändern des Datums an', () => {
		authStore.currentUser = { rolle: 'mitarbeiter', permissions: ['view_students', 'edit_books'] };
		const screen = render(LeserAusleihenListe, { ausleihen: beobachtet() });

		expect(screen.queryByRole('button', { name: 'Ausleihe verlängern' })).toBeNull();
		expect(screen.queryByRole('button', { name: 'Rückgabedatum bearbeiten' })).toBeNull();
		expect(screen.getByText('28.09.2026'), 'das Datum bleibt lesbar').toBeTruthy();
	});

	it('bietet mit extend_loans beides an', () => {
		const screen = render(LeserAusleihenListe, { ausleihen: beobachtet() });

		expect(screen.getByRole('button', { name: 'Ausleihe verlängern' })).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Rückgabedatum bearbeiten' })).toBeTruthy();
	});

	// Eine Dauerleihe des Kollegiums hat keine Frist: Der Knopf meldete „verlängert bis …“,
	// und die Zeile zeigte weiter „Dauerleihe“.
	it('bietet an der Dauerleihe kein Verlängern an', () => {
		const screen = render(LeserAusleihenListe, {
			ausleihen: [{ ...buch(), ist_dauerleihe: true }]
		});

		expect(screen.queryByRole('button', { name: 'Ausleihe verlängern' })).toBeNull();
		expect(screen.getByText('Dauerleihe'), 'die Zeile steht da').toBeTruthy();
	});

	it('verlängert bei einem Doppelklick einmal, auch wenn die Antwort dazwischen kommt', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			serverAntwort(200, { neues_rueckgabe_datum: '2026-10-19T11:00:00Z' })
		);
		const schutzAus = richteDoppelklickSchutzEin(document);
		const screen = render(LeserAusleihenListe, { ausleihen: beobachtet() });
		const knopf = screen.getByRole('button', { name: 'Ausleihe verlängern' });
		await fireEvent.pointerDown(knopf);
		await fireEvent.click(knopf, { detail: 1 });
		await waitFor(() => expect(knopf).toHaveProperty('disabled', false));
		await fireEvent.pointerDown(knopf);
		await fireEvent.click(knopf, { detail: 2 });
		schutzAus();

		expect(apiFetch).toHaveBeenCalledOnce();
	});

	it('schickt die gezeigte Frist mit, an die Ausleihe und nicht an das Exemplar', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			serverAntwort(200, { neues_rueckgabe_datum: '2026-10-19T11:00:00Z' })
		);
		const screen = render(LeserAusleihenListe, { ausleihen: beobachtet() });

		await fireEvent.click(screen.getByRole('button', { name: 'Ausleihe verlängern' }));

		await waitFor(() => expect(apiFetch).toHaveBeenCalledTimes(1));
		const [adresse, optionen] = /** @type {any} */ (vi.mocked(apiFetch).mock.calls[0]);
		expect(adresse).toBe('/api/ausleihen/a-1/verlaengern');
		expect(JSON.parse(optionen.body)).toEqual({ frist_bisher: '2026-09-28T11:00:00Z' });
	});

	it('sagt es, wenn der Server nicht zu erreichen ist, und lässt es noch einmal versuchen', async () => {
		vi.spyOn(console, 'error').mockImplementation(() => {});
		vi.mocked(apiFetch).mockRejectedValue(new TypeError('Failed to fetch'));
		const screen = render(LeserAusleihenListe, { ausleihen: beobachtet() });
		const knopf = screen.getByRole('button', { name: 'Ausleihe verlängern' });

		await fireEvent.click(knopf);

		await waitFor(() =>
			expect(melde).toHaveBeenCalledWith('Netzwerkfehler bei der Verlängerung', 'error')
		);
		expect(knopf).toHaveProperty('disabled', false);
		expect(screen.getByText('28.09.2026'), 'die Frist bleibt').toBeTruthy();
	});

	it('nennt den Grund, wenn die Frist stehen bleibt, und lässt sie in der Zeile', async () => {
		const grund = 'Nicht verlängert: Abschlussklassen geben spätestens vor den Sommerferien zurück';
		vi.mocked(apiFetch).mockResolvedValue(serverAntwort(409, { error: grund }));
		const screen = render(LeserAusleihenListe, { ausleihen: beobachtet() });

		await fireEvent.click(screen.getByRole('button', { name: 'Ausleihe verlängern' }));

		await waitFor(() => expect(melde).toHaveBeenCalledWith(grund, 'info'));
		expect(screen.getByText('28.09.2026')).toBeTruthy();
	});

	it('zeigt nach 409 die jetzige Frist in der Zeile und nennt sie', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			serverAntwort(409, {
				error: 'Die Frist steht schon auf dem 18.11.2026',
				rueckgabe_frist: '2026-11-18T11:00:00Z'
			})
		);
		const screen = render(LeserAusleihenListe, { ausleihen: beobachtet() });

		await fireEvent.click(screen.getByRole('button', { name: 'Ausleihe verlängern' }));

		await waitFor(() =>
			expect(melde).toHaveBeenCalledWith('Die Frist steht schon auf dem 18.11.2026', 'info')
		);
		expect(screen.container.textContent).toContain('18.11.2026');
	});
});
