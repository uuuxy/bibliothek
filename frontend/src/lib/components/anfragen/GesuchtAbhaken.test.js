import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, fireEvent, waitFor } from '@testing-library/svelte';
import GesuchtAbhaken from './GesuchtAbhaken.svelte';
import { apiFetch, apiClient } from '../../apiFetch.js';
import { authStore } from '../../stores/authStore.svelte.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { abholfachStore } from '../../stores/abholfach.svelte.js';

// leseApiFehler bleibt echt, wie in schadenVorschlag.test.js; der Vorschlag kommt über apiFetch,
// Rückgabe und Verlust über apiClient.post.
vi.mock('../../apiFetch.js', async (importOriginal) => ({
	...(await importOriginal()),
	apiFetch: vi.fn(),
	apiClient: { post: vi.fn() }
}));
vi.mock('../../stores/snackbars.svelte.js', () => ({
	snackbars: { addToast: vi.fn(), ausweichen: new Map() }
}));

// „Abhaken“ an einem gesuchten Buch fragt nach dem Ausgang: Gefunden bucht die Rückgabe über die
// Tür der Theke, nicht gefunden meldet den Verlust. Beides beendet die Ausleihe, erst dann geht die
// Zeile (onerledigt).
const meldung = {
	id: 'a1',
	titel_text: 'Andorra',
	barcode_id: '4000000000108',
	exemplar_id: 'e1',
	leser_id: 'l1',
	leser_art: 'schueler'
};

/** @param {number} status @param {any} rumpf */
const antwort = (status, rumpf) =>
	/** @type {any} */ ({ ok: status < 300, status, json: async () => rumpf, text: async () => '' });

function oeffne() {
	const onerledigt = vi.fn();
	const screen = render(GesuchtAbhaken, { meldung, onerledigt });
	return { screen, onerledigt };
}

/** @param {any} screen @param {string} name */
async function waehle(screen, name) {
	await fireEvent.click(screen.getByRole('button', { name: /Abhaken/ }));
	await fireEvent.click(screen.getByRole('menuitem', { name }));
}

beforeEach(() => {
	vi.clearAllMocks();
	authStore.currentUser = /** @type {any} */ ({ rolle: 'admin', permissions: ['*'] });
	vi.mocked(apiFetch).mockResolvedValue(antwort(200, { betrag: 12.5, herleitung: 'Neuwert' }));
});
afterEach(() => abholfachStore.verwirf());

describe('GesuchtAbhaken', () => {
	it('bucht „Gefunden“ als Rückgabe an der Tür der Theke, ohne Leser', async () => {
		vi.mocked(apiClient.post).mockResolvedValue(
			antwort(200, { type: 'rueckgabe', book: { titel: 'Andorra (Schulausgabe)' } })
		);
		const { screen, onerledigt } = oeffne();

		await waehle(screen, 'Gefunden, zurückbuchen');

		await waitFor(() => expect(onerledigt).toHaveBeenCalled());
		const [url, rumpf] = vi.mocked(apiClient.post).mock.calls[0];
		expect(url).toBe('/api/action');
		expect(rumpf).toMatchObject({ query: '4000000000108' });
		expect(rumpf).not.toHaveProperty('active_leser_id');
		expect(snackbars.addToast, 'der Titel, den der Server bucht').toHaveBeenCalledWith(
			'„Andorra (Schulausgabe)“ zurückgebucht',
			'success'
		);
		expect(abholfachStore.offen).toBe(false);
	});

	it('nennt nach „Gefunden“ das Abholfach, wenn jemand das Buch vorgemerkt hat', async () => {
		vi.mocked(apiClient.post).mockResolvedValue(
			antwort(200, {
				type: 'rueckgabe',
				book: { titel: 'Andorra' },
				has_vormerkung: true,
				vormerkung_user: 'Ben Ahorn (7a)'
			})
		);
		const { screen, onerledigt } = oeffne();

		await waehle(screen, 'Gefunden, zurückbuchen');

		await waitFor(() => expect(onerledigt).toHaveBeenCalled());
		expect(abholfachStore.exemplare).toEqual([
			{ barcode_id: '4000000000108', titel: 'Andorra', abholfach: 'Ben Ahorn (7a)' }
		]);
	});

	// Kam es inzwischen an einem anderen Platz zurück und wartet jemand darauf, legt der Scan es zurück.
	it('nennt das Abholfach auch, wenn das Buch schon zurück war', async () => {
		vi.mocked(apiClient.post).mockResolvedValue(
			antwort(200, {
				type: 'abholfach',
				book: { titel: 'Andorra' },
				has_vormerkung: true,
				vormerkung_user: 'Ben Ahorn, 7a'
			})
		);
		const { screen, onerledigt } = oeffne();

		await waehle(screen, 'Gefunden, zurückbuchen');

		await waitFor(() => expect(onerledigt).toHaveBeenCalled());
		expect(snackbars.addToast).toHaveBeenCalledWith('„Andorra“ war schon zurück', 'success');
		expect(abholfachStore.exemplare).toEqual([
			{ barcode_id: '4000000000108', titel: 'Andorra', abholfach: 'Ben Ahorn, 7a' }
		]);
	});

	it('lässt die Zeile stehen, wenn unter der Nummer kein verliehenes Buch mehr steht', async () => {
		vi.mocked(apiClient.post).mockResolvedValue(antwort(200, { type: 'search_results' }));
		const { screen, onerledigt } = oeffne();

		await waehle(screen, 'Gefunden, zurückbuchen');

		await waitFor(() =>
			expect(snackbars.addToast).toHaveBeenCalledWith(
				'Nicht zurückgebucht, zur Nummer gehört kein verliehenes Buch',
				'error'
			)
		);
		expect(onerledigt).not.toHaveBeenCalled();
	});

	it('meldet „Nicht gefunden“ als Verlust, ohne die Wahl des Dialogs', async () => {
		vi.mocked(apiClient.post).mockResolvedValue(antwort(200, { status: 'ok' }));
		const { screen, onerledigt } = oeffne();

		await waehle(screen, 'Nicht gefunden, verloren …');

		expect(screen.getByText('Verlust oder Schaden melden')).toBeTruthy();
		expect(screen.queryByText('Was ist passiert?')).toBeNull();
		expect(screen.queryAllByRole('radio')).toHaveLength(0);
		await waitFor(() =>
			expect(screen.getByRole('button', { name: 'Melden' }).hasAttribute('disabled')).toBe(false)
		);
		expect(apiFetch).toHaveBeenCalledWith('/api/buecher/exemplare/e1/ersatzwert-vorschlag');

		await fireEvent.click(screen.getByRole('button', { name: 'Melden' }));

		await waitFor(() => expect(onerledigt).toHaveBeenCalled());
		expect(apiClient.post).toHaveBeenCalledWith('/api/damage/report', {
			loan_id: 'a1',
			schueler_id: 'l1',
			copy_id: 'e1',
			beschreibung: 'Verloren',
			art: 'nicht_zurueckgegeben',
			betrag: 12.5
		});
	});

	it('sagt bei 0 €, dass keine Forderung entsteht', async () => {
		vi.mocked(apiClient.post).mockResolvedValue(antwort(200, { status: 'ok' }));
		const { screen, onerledigt } = oeffne();
		await waehle(screen, 'Nicht gefunden, verloren …');
		await waitFor(() =>
			expect(screen.getByRole('button', { name: 'Melden' }).hasAttribute('disabled')).toBe(false)
		);
		expect(screen.queryByText(/Mit 0 € entsteht keine Forderung/)).toBeNull();

		await fireEvent.input(screen.getByLabelText(/Ersatzbetrag/), { target: { value: '0' } });

		expect(screen.getByText(/Mit 0 € entsteht keine Forderung/)).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Melden' }));
		await waitFor(() => expect(onerledigt).toHaveBeenCalled());
		expect(vi.mocked(apiClient.post).mock.calls[0][1]).toMatchObject({ betrag: 0 });
		expect(snackbars.addToast).toHaveBeenCalledWith(
			'Verlust oder Schaden gebucht, das Exemplar ist ausgesondert. Mit 0 € entsteht keine Forderung.',
			'success'
		);
	});

	it('sperrt eine Wahl ohne das Recht ihrer Tür', async () => {
		authStore.currentUser = /** @type {any} */ ({
			rolle: 'helfer',
			permissions: ['view_students', 'report_damage']
		});
		const { screen } = oeffne();

		await fireEvent.click(screen.getByRole('button', { name: /Abhaken/ }));

		expect(
			screen.getByRole('menuitem', { name: 'Gefunden, zurückbuchen' }).getAttribute('aria-disabled')
		).toBe('true');
		expect(
			screen
				.getByRole('menuitem', { name: 'Nicht gefunden, verloren …' })
				.getAttribute('aria-disabled')
		).toBeNull();
	});
});
