import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';

// leseApiFehler bleibt echt (ARCHITEKTUR.md 8.14).
vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn(),
	apiClient: { post: vi.fn(), put: vi.fn() }
}));
vi.mock('./titelLoeschen.js', () => ({
	loescheTitelMitRueckfrage: vi.fn(),
	meldungZumErgebnis: () => 'Ergebnis der Löschung'
}));
vi.mock('./exemplareLoeschen.js', () => ({
	frageGrundFuerExemplare: vi.fn(async () => 'BESCHAEDIGUNG'),
	loescheExemplarMitGrund: vi.fn()
}));

import { apiFetch, apiClient } from '../../apiFetch.js';
import { serverAntwort } from '../../serverAntwort.js';
import { appState } from '../../../inventur/lib/store.svelte.js';
import { authStore } from '../../stores/authStore.svelte.js';
import { bestaetigungStore } from '../../stores/bestaetigung.svelte.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { loescheTitelMitRueckfrage } from './titelLoeschen.js';
import { loescheExemplarMitGrund } from './exemplareLoeschen.js';
import Buchakte from './Buchakte.svelte';

// Die Akte bleibt beim Wechsel des Titels stehen. Was aus der Akte des vorigen noch unterwegs ist,
// schließt, lädt und beschreibt die des nächsten nicht.

/** @type {(wert?: any) => void} */
let gib = () => {};
const spaeter = () => /** @type {any} */ (new Promise((ja) => (gib = ja)));
const warte = () => new Promise((r) => setTimeout(r, 20));
const meldungen = () => snackbars.toasts.map((t) => t.message);
const klicke = (/** @type {string | RegExp} */ name) =>
	fireEvent.click(screen.getByRole('button', { name }));
const onBack = vi.fn();
/** Überschreibt eine Adresse, sobald der Test sie setzt. @type {Record<string, () => any>} */
let eigene = {};

beforeEach(() => {
	onBack.mockReset();
	eigene = {};
	appState.selectedBook = null;
	authStore.currentUser = /** @type {any} */ ({ rolle: 'admin', permissions: ['*'] });
	vi.mocked(apiFetch).mockReset();
	vi.mocked(apiFetch).mockImplementation(async (url) => {
		const adresse = String(url);
		if (eigene[adresse]) return eigene[adresse]();
		const [, id] = /(?:books\/|titel\/|titel_id=)([AB])/.exec(adresse) ?? [];
		if (adresse.startsWith('/api/books/'))
			return serverAntwort(200, { id, title: `Titel ${id}`, author: 'Ende' });
		if (adresse.endsWith('/exemplare'))
			return serverAntwort(200, [
				{ id: `e${id}`, barcode_id: `B-${id}`, ist_ausleihbar: true, im_bestand: true }
			]);
		if (adresse.startsWith('/api/vormerkungen'))
			return serverAntwort(200, [
				{ id: `v${id}`, schueler_name: `Kind ${id}`, status: 'abholbereit' }
			]);
		if (adresse.startsWith('/api/schueler?'))
			return serverAntwort(200, [{ id: 's1', vorname: 'Ida', nachname: 'Imker', klasse: '07A' }]);
		return serverAntwort(200, []);
	});
	vi.mocked(loescheTitelMitRueckfrage).mockImplementation(spaeter);
	vi.mocked(loescheExemplarMitGrund).mockImplementation(spaeter);
});
afterEach(() => {
	for (const toast of [...snackbars.toasts]) snackbars.removeToast(toast.id);
	authStore.currentUser = null;
});

async function akteVonA() {
	const ansicht = render(Buchakte, { titelId: 'A', onBack });
	await screen.findByRole('heading', { name: 'Titel A' });
	return {
		...ansicht,
		async zuB() {
			await ansicht.rerender({ titelId: 'B' });
			await screen.findByRole('heading', { name: 'Titel B' });
			vi.mocked(apiFetch).mockClear();
		}
	};
}

describe('Buchakte: die Antwort kommt, wenn schon etwas anderes offen ist', () => {
	it('„Titel löschen“: die Akte des nächsten Titels bleibt offen', async () => {
		const akte = await akteVonA();
		await klicke('Titel löschen');
		await akte.zuB();

		gib({ geloescht: ['A'], geblieben: [] });
		await waitFor(() => expect(meldungen()).toEqual(['Ergebnis der Löschung']));

		expect(onBack).not.toHaveBeenCalled();
	});

	it('„Titel löschen“: wer die Akte verlassen hat, bleibt, wo er ist', async () => {
		const akte = await akteVonA();
		await klicke('Titel löschen');
		akte.unmount();

		gib({ geloescht: ['A'], geblieben: [] });
		await waitFor(() => expect(meldungen()).toEqual(['Ergebnis der Löschung']));

		expect(onBack).not.toHaveBeenCalled();
	});

	it('„Titel löschen“: steht der gelöschte Titel wieder da, führt die Akte zurück', async () => {
		const akte = await akteVonA();
		await klicke('Titel löschen');
		await akte.zuB();
		await akte.rerender({ titelId: 'A' });
		await screen.findByRole('heading', { name: 'Titel A' });

		gib({ geloescht: ['A'], geblieben: [] });
		await waitFor(() => expect(meldungen()).toEqual(['Ergebnis der Löschung']));

		expect(onBack).toHaveBeenCalledOnce();
	});

	it('„Titel löschen“: bleibt der Titel, lädt nicht der nächste neu', async () => {
		const akte = await akteVonA();
		await klicke('Titel löschen');
		await akte.zuB();

		gib({ geloescht: [], geblieben: ['A'] });
		await waitFor(() => expect(meldungen()).toEqual(['Ergebnis der Löschung']));
		await warte();

		expect(apiFetch).not.toHaveBeenCalled();
	});

	it('Exemplare löschen: der nächste Titel behält, was darin markiert ist', async () => {
		const akte = await akteVonA();
		await fireEvent.click(screen.getByRole('tab', { name: 'Exemplare' }));
		await fireEvent.click(screen.getByLabelText('Exemplar B-A auswählen'));
		await klicke('Löschen');
		await akte.zuB();
		await fireEvent.click(screen.getByLabelText('Exemplar B-B auswählen'));

		gib();
		await waitFor(() => expect(meldungen()).toEqual(['1 Exemplar erfolgreich gelöscht']));
		await warte();

		expect(apiFetch).not.toHaveBeenCalled();
		expect(screen.getByText('1 ausgewählt')).toBeTruthy();
	});

	it('Exemplar freigeben: der nächste Titel lädt nicht neu', async () => {
		vi.mocked(apiClient.put).mockImplementation(spaeter);
		const akte = await akteVonA();
		await fireEvent.click(screen.getByRole('tab', { name: 'Exemplare' }));
		await klicke('Status ändern');
		await klicke('Speichern');
		await akte.zuB();

		gib(serverAntwort(200, { abholfach_fuer: 'Kind C' }));
		await waitFor(() => expect(meldungen()).toHaveLength(1));
		await warte();

		expect(apiFetch).not.toHaveBeenCalled();
	});

	it('Vormerkung löschen: der nächste Titel lädt nicht neu', async () => {
		eigene['/api/vormerkungen/vA'] = spaeter;
		const akte = await akteVonA();
		await fireEvent.click(screen.getByRole('tab', { name: 'Vormerkungen' }));
		await klicke('Vormerkung löschen');
		bestaetigungStore.antworten(true);
		await akte.zuB();

		gib(serverAntwort(200, {}));
		await waitFor(() => expect(meldungen()).toEqual(['Vormerkung gelöscht']));
		await warte();

		expect(apiFetch).not.toHaveBeenCalled();
	});

	it('Vormerken: die Liste des vorigen Titels kommt nicht unter den nächsten', async () => {
		vi.mocked(apiClient.post).mockResolvedValue(serverAntwort(201, {}));
		const akte = await akteVonA();
		await fireEvent.click(screen.getByRole('tab', { name: 'Vormerkungen' }));
		await klicke('Schüler vormerken');
		await fireEvent.input(screen.getByLabelText('Schüler suchen'), { target: { value: 'Ida' } });
		await klicke('Suchen');
		eigene['/api/vormerkungen?titel_id=A'] = spaeter;
		await fireEvent.click(await screen.findByRole('button', { name: 'Auswählen' }));
		await waitFor(() => expect(meldungen()).toEqual(['Erfolgreich vorgemerkt']));
		await akte.zuB();
		expect(screen.getByText('Kind B')).toBeTruthy();

		gib(serverAntwort(200, [{ id: 'vA', schueler_name: 'Kind A' }]));
		await warte();

		expect(screen.queryByText('Kind A')).toBeNull();
		expect(screen.getByText('Kind B')).toBeTruthy();
	});
});
