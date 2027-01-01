import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, fireEvent, waitFor } from '@testing-library/svelte';
import GesuchtAbhaken from './GesuchtAbhaken.svelte';
import { apiFetch, apiClient } from '../../apiFetch.js';
import { serverAntwort } from '../../serverAntwort.js';
import { authStore } from '../../stores/authStore.svelte.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { abholfachStore } from '../../stores/abholfach.svelte.js';
import { bestaetigungStore } from '../../stores/bestaetigung.svelte.js';
import { uiStore } from '../../stores/uiStore.svelte.js';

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

// Das Fenster hinter „Abhaken“ an einem gesuchten Buch fragt nach dem Ausgang: Gefunden bucht die
// Rückgabe über die Tür der Theke, nicht gefunden meldet den Verlust. Beides beendet die Ausleihe, erst
// dann geht die Zeile (onerledigt), und das Fenster schließt.
const andorra = {
	id: 'a1',
	titel_text: 'Andorra',
	barcode_id: '4000000000108',
	exemplar_id: 'e1',
	klasse: '08B',
	leser_id: 'l1',
	leser_name: 'Ida Birke',
	leser_art: 'schueler'
};
const momo = { ...andorra, id: 'a2', titel_text: 'Momo', exemplar_id: 'e2', leser_id: 'l2' };

/** @param {any} [zeile] @param {(id: string) => Promise<boolean>} [istNochOffen] */
function oeffne(zeile = andorra, istNochOffen = async () => true) {
	const onerledigt = vi.fn();
	const onclose = vi.fn();
	const s = render(GesuchtAbhaken, { zeile, istNochOffen, onerledigt, onclose });
	onclose.mockImplementation(() => s.rerender({ zeile: null }));
	return {
		...s,
		onerledigt,
		onclose,
		punkt: (/** @type {string} */ name) =>
			/** @type {HTMLInputElement} */ (s.getByRole('radio', { name })),
		knopf: (/** @type {string} */ name) =>
			/** @type {HTMLButtonElement} */ (s.getByRole('button', { name })),
		betrag: () => /** @type {HTMLInputElement} */ (s.getByLabelText(/Ersatzbetrag/))
	};
}

/** „Nicht gefunden“ gewählt, der Vorschlag des Servers ist da.
 * @param {any} [zeile] @param {(id: string) => Promise<boolean>} [istNochOffen] */
async function nichtGefunden(zeile, istNochOffen) {
	const s = oeffne(zeile, istNochOffen);
	await fireEvent.click(s.punkt('Nicht gefunden, verloren'));
	await waitFor(() => expect(s.knopf('Verloren melden').disabled).toBe(false));
	return s;
}

beforeEach(() => {
	vi.clearAllMocks();
	bestaetigungStore.antworten(null);
	authStore.currentUser = /** @type {any} */ ({ rolle: 'admin', permissions: ['*'] });
	vi.mocked(apiFetch).mockResolvedValue(
		serverAntwort(200, { betrag: 12.5, herleitung: 'Neuwert' })
	);
});
afterEach(() => abholfachStore.verwirf());

describe('GesuchtAbhaken: gefunden', () => {
	it('nennt die Zeile, die es verdeckt; „Gefunden“ ist vorgewählt und fragt nichts weiter', async () => {
		const s = oeffne();
		const fenster = s.getByRole('dialog', { name: 'Gesuchtes Buch abhaken' });

		expect(fenster.textContent).toContain(
			'Andorra · Exemplar 4000000000108 · Klasse 08B · Ida Birke'
		);
		expect(s.getByRole('group', { name: 'Wie ist die Suche ausgegangen?' })).toBeTruthy();
		expect(s.punkt('Gefunden').checked).toBe(true);
		expect(s.punkt('Nicht gefunden, verloren').checked).toBe(false);
		expect(s.queryAllByRole('textbox')).toHaveLength(0);
		await waitFor(() => expect(document.activeElement).toBe(s.punkt('Gefunden')));
	});

	it('bucht die Rückgabe an der Tür der Theke, ohne Leser, und schließt', async () => {
		/** @type {(antwort: any) => void} */
		let antworte = () => {};
		vi.mocked(apiClient.post).mockReturnValue(new Promise((fertig) => (antworte = fertig)));
		const zahl = vi.spyOn(uiStore, 'fetchOffeneAnliegen');
		const s = oeffne();
		expect(s.knopf('Zurückbuchen').className).toContain('bg-primary');

		await fireEvent.click(s.knopf('Zurückbuchen'));

		expect(s.knopf('Wird zurückgebucht …').disabled).toBe(true);
		expect(s.knopf('Abbrechen').disabled).toBe(false);
		antworte(serverAntwort(200, { type: 'rueckgabe', book: { titel: 'Andorra (Schulausgabe)' } }));
		await waitFor(() => expect(s.queryByRole('dialog')).toBeNull());
		expect(s.onerledigt).toHaveBeenCalledWith('a1');
		expect(zahl, 'die Zahl am Menüpunkt').toHaveBeenCalledTimes(1);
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

	it('nennt das Abholfach, wenn jemand das Buch vorgemerkt hat', async () => {
		vi.mocked(apiClient.post).mockResolvedValue(
			serverAntwort(200, {
				type: 'rueckgabe',
				book: { titel: 'Andorra' },
				has_vormerkung: true,
				vormerkung_user: 'Ben Ahorn (7a)'
			})
		);
		const s = oeffne();

		await fireEvent.click(s.knopf('Zurückbuchen'));

		await waitFor(() => expect(s.onerledigt).toHaveBeenCalled());
		expect(abholfachStore.exemplare).toEqual([
			{ barcode_id: '4000000000108', titel: 'Andorra', abholfach: 'Ben Ahorn (7a)' }
		]);
	});

	// Kam es inzwischen an einem anderen Platz zurück und wartet jemand darauf, legt der Scan es zurück.
	it('nennt das Abholfach auch, wenn das Buch schon zurück war', async () => {
		vi.mocked(apiClient.post).mockResolvedValue(
			serverAntwort(200, {
				type: 'abholfach',
				book: { titel: 'Andorra' },
				has_vormerkung: true,
				vormerkung_user: 'Ben Ahorn, 7a'
			})
		);
		const s = oeffne();

		await fireEvent.click(s.knopf('Zurückbuchen'));

		await waitFor(() => expect(s.onerledigt).toHaveBeenCalled());
		expect(snackbars.addToast).toHaveBeenCalledWith('„Andorra“ war schon zurück', 'success');
		expect(abholfachStore.exemplare).toEqual([
			{ barcode_id: '4000000000108', titel: 'Andorra', abholfach: 'Ben Ahorn, 7a' }
		]);
	});

	it.each([
		[
			'unter der Nummer steht kein verliehenes Buch mehr',
			serverAntwort(200, { type: 'search_results' }),
			'Zur Nummer gehört kein verliehenes Buch'
		],
		[
			'der Server lehnt ab',
			serverAntwort(409, { error: 'Dieses Buchexemplar ist aktuell nicht ausgeliehen' }),
			'Dieses Buchexemplar ist aktuell nicht ausgeliehen'
		]
	])('sagt es in „Nicht zurückgebucht“ und bleibt offen: %s', async (_fall, res, grund) => {
		vi.mocked(apiClient.post).mockResolvedValue(res);
		const s = oeffne();

		await fireEvent.click(s.knopf('Zurückbuchen'));

		await waitFor(() => expect(bestaetigungStore.anfrage?.titel).toBe('Nicht zurückgebucht'));
		expect(bestaetigungStore.anfrage?.text).toBe(grund);
		expect(s.getByRole('dialog', { name: 'Gesuchtes Buch abhaken' })).toBeTruthy();
		expect(s.onerledigt).not.toHaveBeenCalled();
		expect(snackbars.addToast).not.toHaveBeenCalled();
	});
});

// Das Fenster bleibt stehen, wenn ein anderer Platz die Zeile erledigt. Gebucht träfe es dann den, der das
// Buch inzwischen hat.
describe('GesuchtAbhaken: fragt erst, ob die Zeile noch offen ist', () => {
	it.each([
		['Zurückbuchen', oeffne],
		['Verloren melden', nichtGefunden]
	])('„%s“ bucht sonst nichts, sagt es und schließt', async (knopf, vorbereitet) => {
		const istNochOffen = vi.fn(async () => false);
		const s = await vorbereitet(andorra, istNochOffen);

		await fireEvent.click(s.knopf(knopf));

		await waitFor(() => expect(s.queryByRole('dialog')).toBeNull());
		expect(istNochOffen).toHaveBeenCalledWith('a1');
		expect(apiClient.post).not.toHaveBeenCalled();
		expect(s.onerledigt).toHaveBeenCalledWith('a1');
		expect(snackbars.addToast).toHaveBeenCalledWith(
			'„Andorra“ war schon zurück oder als verloren gemeldet',
			'success'
		);
	});

	it('meldet, was beim Klick dastand, auch wenn sich die Felder während der Frage ändern', async () => {
		/** @type {(offen: boolean) => void} */
		let antworte = () => {};
		vi.mocked(apiClient.post).mockResolvedValue(serverAntwort(200, { status: 'ok' }));
		const s = await nichtGefunden(andorra, () => new Promise((fertig) => (antworte = fertig)));

		await fireEvent.click(s.knopf('Verloren melden'));
		expect(s.knopf('Wird gemeldet …').disabled).toBe(true);
		await fireEvent.input(s.betrag(), { target: { value: '' } });
		await fireEvent.input(s.getByLabelText(/Grund/), { target: { value: '' } });
		await fireEvent.click(s.punkt('Gefunden'));
		antworte(true);

		await waitFor(() => expect(s.queryByRole('dialog')).toBeNull());
		expect(apiClient.post).toHaveBeenCalledTimes(1);
		expect(apiClient.post).toHaveBeenCalledWith(
			'/api/damage/report',
			expect.objectContaining({ beschreibung: 'Verloren', betrag: 12.5 })
		);
	});
});

describe('GesuchtAbhaken: nicht gefunden', () => {
	it('fragt Grund und Betrag im selben Fenster, nennt die Forderung und meldet den Verlust', async () => {
		vi.mocked(apiClient.post).mockResolvedValue(serverAntwort(200, { status: 'ok' }));
		const s = await nichtGefunden();

		expect(s.getAllByRole('dialog')).toHaveLength(1);
		expect(s.getByText(/Die Ausleihe wird beendet und eine Forderung angelegt/)).toBeTruthy();
		expect(/** @type {HTMLInputElement} */ (s.getByLabelText(/Grund/)).value).toBe('Verloren');
		expect(s.betrag().value).toBe('12,50');
		expect(s.getByText('Neuwert')).toBeTruthy();
		expect(s.getByText('* Pflichtfeld')).toBeTruthy();
		expect(s.knopf('Verloren melden').className, 'rot: Die Ausleihe endet').toContain('bg-error');
		expect(apiFetch).toHaveBeenCalledWith('/api/buecher/exemplare/e1/ersatzwert-vorschlag');

		await fireEvent.click(s.knopf('Verloren melden'));

		await waitFor(() => expect(s.queryByRole('dialog')).toBeNull());
		expect(s.onerledigt).toHaveBeenCalledWith('a1');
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
		vi.mocked(apiClient.post).mockResolvedValue(serverAntwort(200, { status: 'ok' }));
		const s = await nichtGefunden();
		expect(s.queryByText(/Mit 0 € entsteht keine Forderung/)).toBeNull();

		await fireEvent.input(s.betrag(), { target: { value: '0' } });

		expect(s.getByText(/Mit 0 € entsteht keine Forderung/)).toBeTruthy();
		await fireEvent.click(s.knopf('Verloren melden'));
		await waitFor(() => expect(s.onerledigt).toHaveBeenCalled());
		expect(vi.mocked(apiClient.post).mock.calls[0][1]).toMatchObject({ betrag: 0 });
		expect(snackbars.addToast).toHaveBeenCalledWith(
			'Verlust oder Schaden gebucht, das Exemplar ist ausgesondert. Mit 0 € entsteht keine Forderung.',
			'success'
		);
	});

	it('fragt beim Kollegium keinen Betrag, denn dort entsteht keine Forderung', async () => {
		vi.mocked(apiClient.post).mockResolvedValue(serverAntwort(200, { status: 'ok' }));
		const s = await nichtGefunden({ ...andorra, klasse: '', leser_art: 'lehrkraft' });

		expect(s.getByRole('dialog').textContent).toContain('Exemplar 4000000000108 · Ida Birke');
		expect(s.getByText(/Eine Forderung entsteht nicht/)).toBeTruthy();
		expect(s.queryByLabelText(/Ersatzbetrag/)).toBeNull();
		expect(apiFetch).not.toHaveBeenCalledWith(expect.stringContaining('ersatzwert-vorschlag'));
		await fireEvent.click(s.knopf('Verloren melden'));
		await waitFor(() => expect(s.onerledigt).toHaveBeenCalled());
		expect(vi.mocked(apiClient.post).mock.calls[0][1]).toMatchObject({ betrag: 0 });
	});

	it('ein leerer Betrag steht als Fehler am Feld, und gemeldet wird nichts', async () => {
		const s = await nichtGefunden();
		await fireEvent.input(s.betrag(), { target: { value: '' } });

		await fireEvent.click(s.knopf('Verloren melden'));

		await waitFor(() => expect(s.getByText('Bitte den Ersatzbetrag eintragen')).toBeTruthy());
		expect(document.activeElement).toBe(s.betrag());
		expect(apiClient.post).not.toHaveBeenCalled();
	});

	it('behält den eingetragenen Betrag, wenn jemand die Punkte hin und her wählt', async () => {
		const s = await nichtGefunden();
		await fireEvent.input(s.betrag(), { target: { value: '5' } });

		await fireEvent.click(s.punkt('Gefunden'));
		expect(s.queryByLabelText(/Ersatzbetrag/)).toBeNull();
		await fireEvent.click(s.punkt('Nicht gefunden, verloren'));

		expect(s.betrag().value).toBe('5,00');
	});

	it('nennt den Grund in „Nicht gemeldet“, bleibt offen und meldet auf Wunsch noch einmal', async () => {
		vi.mocked(apiClient.post).mockResolvedValueOnce(
			serverAntwort(409, { error: 'Ausleihe beendet' })
		);
		const s = await nichtGefunden();

		await fireEvent.click(s.knopf('Verloren melden'));

		await waitFor(() => expect(bestaetigungStore.anfrage?.titel).toBe('Nicht gemeldet'));
		expect(bestaetigungStore.anfrage?.text).toBe('Ausleihe beendet');
		expect(s.onclose).not.toHaveBeenCalled();
		vi.mocked(apiClient.post).mockResolvedValue(serverAntwort(200, { status: 'ok' }));
		bestaetigungStore.antworten(true);
		await waitFor(() => expect(s.onerledigt).toHaveBeenCalledWith('a1'));
		expect(apiClient.post).toHaveBeenCalledTimes(2);
	});
});

describe('GesuchtAbhaken: das nächste Buch und die Rechte', () => {
	it('beginnt beim nächsten Buch vorn, mit dessen Vorschlag', async () => {
		const s = await nichtGefunden();
		await fireEvent.input(s.getByLabelText(/Grund/), { target: { value: 'Nirgends zu finden' } });
		await fireEvent.input(s.betrag(), { target: { value: '5' } });
		await fireEvent.click(s.knopf('Abbrechen'));
		/** @type {(antwort: any) => void} */
		let antworte = () => {};
		vi.mocked(apiFetch).mockReturnValue(new Promise((fertig) => (antworte = fertig)));

		await s.rerender({ zeile: momo });

		expect(s.punkt('Gefunden').checked).toBe(true);
		await fireEvent.click(s.punkt('Nicht gefunden, verloren'));
		expect(s.betrag().value, 'nicht der Betrag vom Buch davor').toBe('0,00');
		expect(s.getByText('Vorschlag wird berechnet …')).toBeTruthy();
		expect(s.knopf('Verloren melden').disabled).toBe(true);
		antworte(serverAntwort(200, { betrag: 7, herleitung: 'Neuwert' }));
		await waitFor(() => expect(s.betrag().value).toBe('7,00'));
		expect(s.knopf('Verloren melden').disabled).toBe(false);
		expect(apiFetch).toHaveBeenLastCalledWith('/api/buecher/exemplare/e2/ersatzwert-vorschlag');
		expect(/** @type {HTMLInputElement} */ (s.getByLabelText(/Grund/)).value).toBe('Verloren');
	});

	it('eine späte Antwort zum Buch davor ändert den Betrag nicht', async () => {
		/** @type {(antwort: any) => void} */
		let spaet = () => {};
		vi.mocked(apiFetch).mockReturnValueOnce(new Promise((fertig) => (spaet = fertig)));
		const s = oeffne();
		await fireEvent.click(s.knopf('Abbrechen'));
		await s.rerender({ zeile: momo });
		await fireEvent.click(s.punkt('Nicht gefunden, verloren'));
		await waitFor(() => expect(s.betrag().value).toBe('12,50'));

		spaet(serverAntwort(200, { betrag: 99, herleitung: 'Zu Andorra' }));
		await new Promise((fertig) => setTimeout(fertig));

		expect(s.betrag().value).toBe('12,50');
		expect(s.queryByText('Zu Andorra')).toBeNull();
	});

	it.each([
		['report_damage', 'Nicht gefunden, verloren', 'Gefunden', 'Verloren melden'],
		['perform_actions', 'Gefunden', 'Nicht gefunden, verloren', 'Zurückbuchen']
	])('mit %s allein ist „%s“ gewählt und „%s“ gesperrt', async (recht, gewaehlt, zu, knopf) => {
		authStore.currentUser = /** @type {any} */ ({
			rolle: 'helfer',
			permissions: ['view_students', recht]
		});
		const s = oeffne();

		expect(s.punkt(gewaehlt).checked).toBe(true);
		expect(s.punkt(gewaehlt).disabled).toBe(false);
		expect(s.punkt(zu).disabled).toBe(true);
		await waitFor(() => expect(s.knopf(knopf).disabled).toBe(false));
		// Der Vorschlag hängt am selben Recht wie die Meldung; ohne es lehnte der Server ihn ab.
		expect(vi.mocked(apiFetch).mock.calls.some(([url]) => String(url).includes('vorschlag'))).toBe(
			recht === 'report_damage'
		);
	});

	it('ohne beide Rechte ist nichts zu buchen', () => {
		authStore.currentUser = /** @type {any} */ ({
			rolle: 'helfer',
			permissions: ['view_students']
		});
		const s = oeffne();

		expect(s.punkt('Gefunden').disabled).toBe(true);
		expect(s.punkt('Nicht gefunden, verloren').disabled).toBe(true);
		expect(s.knopf('Zurückbuchen').disabled).toBe(true);
		expect(s.knopf('Abbrechen').disabled).toBe(false);
	});
});
