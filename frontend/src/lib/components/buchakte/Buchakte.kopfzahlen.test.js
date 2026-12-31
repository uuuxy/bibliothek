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

// „1 von 2 verfügbar" im Kopf zählt die Karten der Akte. Aus dem Katalog geöffnet kam die Zahl mit
// dem Titel und blieb stehen, wenn jemand ein Exemplar als verloren vermerkte oder mehrere löschte.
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

		await waitFor(() => expect(kopf(screen)).toBe('1 von 1'));
	});

	it('nach dem Löschen mehrerer markierter Exemplare', async () => {
		const screen = await oeffne(imRegal('e1'), imRegal('e2'), imRegal('e3'));
		for (const nummer of ['B-e1', 'B-e2']) {
			await fireEvent.click(screen.getByLabelText(`Exemplar ${nummer} auswählen`));
		}
		await fireEvent.click(screen.getByRole('button', { name: 'Löschen' }));

		await waitFor(() => expect(kopf(screen)).toBe('1 von 1'));
	});

	// Merkt ein Schüler den Titel vor, ist eins weniger verfügbar; der Kopf nennt es daneben, damit die
	// Zahlen aufgehen. Die Karten sagen es erst, wenn für andere keins übrig ist: Zurückgelegt wird
	// irgendeins, keins mit einer bestimmten Nummer.
	it('nennt die vorgemerkten im Regal und an den Karten erst, wenn keins übrig ist', async () => {
		const vorgemerkt = (/** @type {string} */ id) => ({ ...imRegal(id), ist_vorgemerkt: true });
		const eins = await oeffne(vorgemerkt('e1'), imRegal('e2'), verliehen('e3'));
		expect(kopf(eins)).toBe('1 von 3');
		expect(eins.getByText('reserviert').previousElementSibling?.textContent).toBe('1');
		expect(eins.getAllByText('Verfügbar')).toHaveLength(2);
		expect(eins.queryByText('Reserviert')).toBeNull();
		eins.unmount();

		const alle = await oeffne(vorgemerkt('e1'), vorgemerkt('e2'), verliehen('e3'));
		expect(kopf(alle)).toBe('0 von 3');
		expect(alle.getAllByText('Reserviert')).toHaveLength(2);
		expect(alle.getByText('Ausgeliehen')).toBeTruthy();
	});

	it('schweigt über Vorgemerkte, wenn es keine gibt', async () => {
		const screen = await oeffne(imRegal('e1'));
		expect(screen.queryByText('reserviert')).toBeNull();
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

// Die Reiter tragen keine Zahl: Ein Zähler am Reiter meldet etwas, das beim Ansehen verschwindet
// (M3 Tabs, Badges). Bestand und Ausleiher nennt der Kopf; kam die Liste nicht, nennt er keine Zahl.
describe('Buchakte: die Zahlen stehen im Kopf, nicht an den Reitern', () => {
	const ausleiher = { schueler_name: 'Mia', schueler_nachname: 'Ast', klasse: '7b' };
	/** @param {string} [scheitert] Teil der Adresse, deren Abruf scheitert */
	function oeffne(scheitert) {
		authStore.currentUser = /** @type {any} */ ({ rolle: 'admin', permissions: ['*'] });
		appState.selectedBook = /** @type {any} */ ({ id: 't1', title: 'Momo' });
		const listen = /** @type {Record<string, any[]>} */ ({
			'/exemplare': [{ id: 'e1', barcode_id: 'B-e1', im_bestand: true, ist_ausleihbar: true }],
			'/ausleiher': [ausleiher, { ...ausleiher, schueler_name: 'Ben' }],
			'/api/vormerkungen': [{ id: 'v1', erstellt_am: '2026-09-20T10:00:00Z', schueler_name: 'Ida' }]
		});
		vi.mocked(apiFetch).mockReset();
		vi.mocked(apiFetch).mockImplementation(async (url) => {
			if (scheitert && String(url).includes(scheitert)) return serverAntwort(500, { error: 'weg' });
			const liste = Object.entries(listen).find(([teil]) => String(url).includes(teil));
			return serverAntwort(200, liste ? liste[1] : []);
		});
		return render(Buchakte, { titelId: 't1', onBack: vi.fn() });
	}
	/** @param {any} screen @param {string} wort */
	const zahl = (screen, wort) =>
		screen
			.queryByText(wort, { selector: 'dt' })
			?.parentElement.querySelector('dd')
			.textContent.trim();

	it('nennt Ausleiher und Bestand im Kopf, die Reiter nur mit ihrem Namen', async () => {
		const screen = oeffne();
		await waitFor(() => expect(zahl(screen, 'Ausleiher')).toBe('2'));
		expect(zahl(screen, 'verfügbar')).toBe('0 von 1');
		const leiste = screen.getByRole('tablist', { name: 'Bereiche der Buchakte' });
		const namen = [...leiste.querySelectorAll('[role="tab"]')].map((r) => r.textContent?.trim());
		expect(namen).toEqual(['Ausleiher', 'Exemplare', 'Reservierungen', 'Historie']);
	});

	it('nennt keine Ausleiher, wenn ihre Liste nicht kam', async () => {
		const screen = oeffne('/ausleiher');
		expect(await screen.findByText(/Nicht geladen: Ausleiher/)).toBeTruthy();
		expect(zahl(screen, 'verfügbar')).toBe('0 von 1');
		expect(zahl(screen, 'Ausleiher')).toBeUndefined();
	});
});
