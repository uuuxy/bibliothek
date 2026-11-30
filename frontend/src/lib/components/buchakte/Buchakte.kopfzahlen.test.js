import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent, waitFor } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', async (original) => ({
	.../** @type {any} */ (await original()),
	apiFetch: vi.fn(),
	apiClient: { put: vi.fn() }
}));
vi.mock('../../stores/bestaetigung.svelte.js', () => ({
	loeschenMitGrund: vi.fn(async () => ({ grund: 'BESCHAEDIGUNG', zusatz: false }))
}));

import { apiClient, apiFetch } from '../../apiFetch.js';
import { serverAntwort } from '../../serverAntwort.js';
import { appState } from '../../../inventur/lib/store.svelte.js';
import { authStore } from '../../stores/authStore.svelte.js';
import Buchakte from './Buchakte.svelte';

// „1 von 2 verfügbar" im Kopf und „Exemplare 2" am Reiter zählen dieselben Karten. Aus dem Katalog
// geöffnet kam die Zahl im Kopf mit dem Titel und blieb stehen, wenn jemand ein Exemplar als verloren
// vermerkte oder mehrere löschte.
describe('Buchakte: der Kopf zählt die Karten', () => {
	const imRegal = (/** @type {string} */ id) => ({
		id,
		barcode_id: `B-${id}`,
		ist_ausleihbar: true,
		ist_verfuegbar: true,
		im_bestand: true,
		ist_ausgesondert: false,
		zustand_notiz: ''
	});
	const verliehen = (/** @type {string} */ id) => ({ ...imRegal(id), ist_verfuegbar: false });
	const bestellt = (/** @type {string} */ id) => ({
		...imRegal(id),
		ist_ausleihbar: false,
		im_bestand: false
	});

	/** @type {any[]} */
	let amServer = [];
	let exemplareScheitern = false;

	beforeEach(() => {
		exemplareScheitern = false;
		authStore.currentUser = /** @type {any} */ ({ rolle: 'admin', permissions: ['*'] });
		// So kommt der Titel aus dem Katalog: mit den Zahlen von dort.
		appState.selectedBook = /** @type {any} */ ({
			id: 't1',
			title: 'Momo',
			gesamt: 9,
			verfuegbar: 7
		});
		vi.mocked(apiFetch).mockReset();
		vi.mocked(apiFetch).mockImplementation(async (url, optionen) => {
			if (optionen?.method === 'DELETE') {
				amServer = amServer.filter((ex) => !String(url).includes(`/${ex.id}`));
				return serverAntwort(200, {});
			}
			if (!String(url).endsWith('/exemplare')) return serverAntwort(200, []);
			return exemplareScheitern
				? serverAntwort(500, { error: 'weg' })
				: serverAntwort(200, structuredClone(amServer));
		});
		vi.mocked(apiClient.put).mockReset();
	});

	/** @param {any[]} exemplare */
	async function oeffne(...exemplare) {
		amServer = exemplare;
		const screen = render(Buchakte, { titelId: 't1', onBack: vi.fn() });
		await fireEvent.click(await screen.findByRole('tab', { name: /^Exemplare/ }));
		return screen;
	}
	/** @param {any} screen */
	const kopf = (screen) =>
		screen
			.getByText('verfügbar', { selector: 'dt' })
			.parentElement.querySelector('dd')
			.textContent.trim();

	it('gleich nach dem Öffnen, auch wenn der Katalog eine andere Zahl mitbrachte', async () => {
		const screen = await oeffne(imRegal('e1'), verliehen('e2'), bestellt('e3'));
		expect(kopf(screen)).toBe('1 von 2');
	});

	it('nach „Verloren“ an einem Exemplar', async () => {
		vi.mocked(apiClient.put).mockResolvedValue(serverAntwort(200, { im_bestand: false }));
		const screen = await oeffne(imRegal('e1'), imRegal('e2'));
		expect(kopf(screen)).toBe('2 von 2');

		await fireEvent.click(screen.getAllByRole('button', { name: 'Status ändern' })[0]);
		await fireEvent.click(screen.getByRole('combobox', { name: 'Status des Exemplars' }));
		await fireEvent.click(await screen.findByRole('option', { name: /Verloren/ }));
		await fireEvent.click(screen.getByRole('button', { name: 'Speichern' }));

		expect(await screen.findByRole('tab', { name: 'Exemplare 1 im Bestand' })).toBeTruthy();
		expect(kopf(screen)).toBe('1 von 1');
	});

	it('nach dem Löschen mehrerer markierter Exemplare', async () => {
		const screen = await oeffne(imRegal('e1'), imRegal('e2'), imRegal('e3'));
		for (const nummer of ['B-e1', 'B-e2']) {
			await fireEvent.click(screen.getByLabelText(`Exemplar ${nummer} auswählen`));
		}
		await fireEvent.click(screen.getByRole('button', { name: 'Löschen' }));

		expect(await screen.findByRole('tab', { name: 'Exemplare 1 im Bestand' })).toBeTruthy();
		expect(kopf(screen)).toBe('1 von 1');
	});

	// Ein bestelltes Exemplar stand nie im Bestand, sein Löschen ändert die Zahl nicht.
	it.each([
		['ein verfügbares', 0, '0 von 1'],
		['ein verliehenes', 1, '1 von 1'],
		['ein bestelltes', 2, '1 von 2']
	])('nach dem Löschen eines Exemplars: %s', async (_, karte, erwartet) => {
		const screen = await oeffne(imRegal('e1'), verliehen('e2'), bestellt('e3'));
		await fireEvent.click(screen.getAllByRole('button', { name: 'Exemplar löschen' })[karte]);
		await waitFor(() =>
			expect(screen.getAllByRole('button', { name: 'Exemplar löschen' })).toHaveLength(2)
		);
		expect(kopf(screen)).toBe(erwartet);
	});

	// „0 von 0" wäre eine Aussage über den Bestand, die niemand geprüft hat.
	it('nennt die Zahlen des Titels, wenn die Liste der Exemplare nicht kam', async () => {
		exemplareScheitern = true;
		const screen = await oeffne();
		expect(kopf(screen)).toBe('7 von 9');
	});
});
