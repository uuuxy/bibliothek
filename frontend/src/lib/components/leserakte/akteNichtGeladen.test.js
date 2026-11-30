import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';

// leseApiFehler bleibt echt (ARCHITEKTUR.md 8.14).
vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn(),
	apiClient: { post: vi.fn() }
}));

import { apiFetch, apiClient } from '../../apiFetch.js';
import { serverAntwort } from '../../serverAntwort.js';
import { authStore } from '../../stores/authStore.svelte.js';
import Leserakte from './Leserakte.svelte';

const apiFetchMock = vi.mocked(apiFetch);

beforeEach(() => {
	apiFetchMock.mockReset();
});

// Kam die Akte nicht, stand „Die Daten dieses Lesers konnten nicht abgerufen werden", gleich ob
// der Server ablehnte oder keine Verbindung bestand; sein Grund fehlte.
describe('Leserakte: Akte nicht geladen', () => {
	it('nennt den Grund des Servers und lädt mit „Erneut versuchen" nach', async () => {
		apiFetchMock.mockResolvedValue(serverAntwort(503, { error: 'Datenbank nicht erreichbar' }));
		render(Leserakte, { leser: { id: 'A' }, onDeselect: vi.fn() });

		await waitFor(() => expect(screen.getByText('Akte nicht geladen')).toBeTruthy());
		expect(screen.getByText('Datenbank nicht erreichbar')).toBeTruthy();

		apiFetchMock.mockImplementation(async (url) =>
			String(url) === '/api/schueler/A'
				? serverAntwort(200, { id: 'A', vorname: 'Anna', nachname: 'Probe', klasse: '05A' })
				: serverAntwort(200, [])
		);
		await fireEvent.click(screen.getByRole('button', { name: 'Erneut versuchen' }));
		await waitFor(() => expect(screen.queryByText('Akte nicht geladen')).toBeNull());
	});

	it('nennt ohne Verbindung den Satz der Verbindung', async () => {
		vi.spyOn(console, 'error').mockImplementation(() => {});
		apiFetchMock.mockRejectedValue(new Error('Keine Verbindung zum Server'));
		render(Leserakte, { leser: { id: 'A' }, onDeselect: vi.fn() });

		await waitFor(() => expect(screen.getByText('Keine Verbindung zum Server')).toBeTruthy());
	});
});

// Das getippte Ablaufjahr gilt für den Ausdruck dieses einen Lesers. Bliebe es beim Wechsel
// stehen, trüge der nächste Ausweis das Jahr eines anderen Schülers.
describe('Leserakte: Ablaufjahr beim Wechsel des Lesers', () => {
	it('fällt auf den Vorschlag des nächsten Lesers zurück', async () => {
		authStore.currentUser = /** @type {any} */ ({
			rolle: 'mitarbeiter',
			permissions: ['view_students']
		});
		apiFetchMock.mockImplementation(async (url) => {
			if (String(url) === '/api/schueler/A')
				return serverAntwort(200, {
					id: 'A',
					vorname: 'Anna',
					nachname: 'A',
					klasse: '05A',
					ausweis_gueltig_bis: 2030
				});
			if (String(url) === '/api/schueler/B')
				return serverAntwort(200, {
					id: 'B',
					vorname: 'Ben',
					nachname: 'B',
					klasse: '09A',
					ausweis_gueltig_bis: 2027
				});
			return serverAntwort(200, []);
		});
		const ansicht = render(Leserakte, { leser: { id: 'A' }, onDeselect: vi.fn() });
		const jahr = () =>
			/** @type {HTMLInputElement} */ (screen.getByLabelText('Ablaufjahr des Ausweises'));
		await waitFor(() => expect(jahr().value).toBe('2030'));

		await fireEvent.input(jahr(), { target: { value: '2041' } });
		await waitFor(() => expect(jahr().value).toBe('2041'));

		await ansicht.rerender({ leser: { id: 'B' } });
		await waitFor(() => expect(jahr().value).toBe('2027'));
	});
});

// Ein Handscanner wartet nicht: Ausweis, Buch, Buch, und die Akte des nächsten Lesers lädt noch, wenn die
// erste Buchung sie neu lädt. Käme dabei der vorige Leser zurück, stünde seine Akte da, und die nächsten
// Scans gingen an den neuen.
describe('Leserakte: Neuladen, während der nächste Leser lädt', () => {
	it('lädt den neuen Leser und holt den vorigen nicht zurück', async () => {
		/** @type {() => void} */
		let gibB = () => {};
		const bKam = new Promise((ja) => (gibB = () => ja(undefined)));
		apiFetchMock.mockImplementation(async (url) => {
			const id = /schueler\/([AB])$/.exec(String(url))?.[1];
			if (!id) return serverAntwort(200, []);
			if (id === 'B') await bKam;
			return serverAntwort(200, { id, vorname: 'Kind', nachname: id, klasse: '05A' });
		});
		const ansicht = render(Leserakte, { leser: { id: 'A' }, onDeselect: vi.fn() });
		await waitFor(() => expect(screen.getAllByText('Kind A').length).toBeGreaterThan(0));

		await ansicht.rerender({ leser: { id: 'B' } });
		const neu = /** @type {any} */ (ansicht.component).ladeNeu();
		gibB();
		await neu;
		await waitFor(() => expect(screen.getAllByText('Kind B').length).toBeGreaterThan(0));
		expect(screen.queryByText('Kind A'), 'die Akte des vorigen Lesers').toBeNull();
	});
});

// Wer aus der Akte zusammenführt, die dabei aufgeht, hört die Meldung dazu selbst: Sein Platz lädt die Akte
// still neu und findet den Leser nicht mehr. Kommt das vor der Antwort an, gehört er trotzdem zur
// verbliebenen Akte; nur wer inzwischen einen anderen Leser geöffnet hat, bleibt dort.
describe('Leserakte: Zusammenführen und die eigene Meldung', () => {
	/** Die Akte von A mit offenem Dialog, in dem B bleibt; gib() lässt die Antwort kommen. */
	async function fuehreInBZusammen() {
		authStore.currentUser = /** @type {any} */ ({ rolle: 'admin', permissions: ['*'] });
		let aIstWeg = false;
		/** @type {() => void} */
		let gib = () => {};
		apiFetchMock.mockImplementation(async (url, optionen) => {
			const u = String(url);
			if (u.includes('zusammenfuehren-kandidaten'))
				return serverAntwort(200, [
					{ id: 'B', vorname: 'Kind', nachname: 'B', klasse: '05A', barcode_id: 'S-B' }
				]);
			if (optionen?.method === 'POST') throw new Error(`unerwartet ${u}`);
			const id = /schueler\/([ABC])$/.exec(u)?.[1];
			if (!id) return serverAntwort(200, []);
			if (id === 'A' && aIstWeg) return serverAntwort(404, { error: 'Leser nicht gefunden' });
			return serverAntwort(200, {
				id,
				vorname: 'Kind',
				nachname: id,
				klasse: '05A',
				art: 'schueler'
			});
		});
		vi.mocked(apiClient.post).mockImplementation(() => {
			aIstWeg = true;
			const erg = { ziel_id: 'B', vorname: 'Kind', nachname: 'B', ausleihen: 1, schaeden: 0 };
			return new Promise((ja) => (gib = () => ja(serverAntwort(200, { ...erg, vormerkungen: 0 }))));
		});
		const onMerged = vi.fn();
		const props = { leser: { id: 'A' }, onDeselect: vi.fn(), startReiter: 'stammdaten', onMerged };
		const ansicht = render(Leserakte, /** @type {any} */ (props));
		await fireEvent.click(
			await screen.findByRole('button', { name: 'Mit anderem Datensatz zusammenführen' })
		);
		await fireEvent.input(screen.getByLabelText('Anderen Datensatz suchen'), {
			target: { value: 'Kind B' }
		});
		await fireEvent.click(await screen.findByRole('button', { name: /Kind B/ }));
		await fireEvent.click(screen.getByRole('radio', { name: 'Kind B, Ausweis S-B' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Zusammenführen' }));
		expect(apiClient.post).toHaveBeenCalledOnce();
		return { ansicht, onMerged, gib: () => gib() };
	}

	it('folgt der verbliebenen Akte, auch wenn die eigene schon weg ist', async () => {
		const { ansicht, onMerged, gib } = await fuehreInBZusammen();
		await /** @type {any} */ (ansicht.component).ladeNeu({ still: true });
		await screen.findByText('Leser nicht gefunden');

		gib();
		await waitFor(() => expect(onMerged).toHaveBeenCalledWith('B'));
		await waitFor(() => expect(screen.getAllByText('Kind B').length).toBeGreaterThan(0));
	});

	it('wer inzwischen einen anderen Leser geöffnet hat, bleibt dort', async () => {
		const { ansicht, onMerged, gib } = await fuehreInBZusammen();
		await ansicht.rerender({ leser: { id: 'C' } });
		await waitFor(() => expect(screen.getAllByText('Kind C').length).toBeGreaterThan(0));

		gib();
		await new Promise((r) => setTimeout(r, 20));
		expect(onMerged).not.toHaveBeenCalled();
		expect(screen.getAllByText('Kind C').length).toBeGreaterThan(0);
	});
});
