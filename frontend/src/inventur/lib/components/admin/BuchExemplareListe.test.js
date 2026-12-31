import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';

// leseApiFehler bleibt echt (ARCHITEKTUR.md 8.14).
vi.mock('../../../../lib/apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn()
}));
vi.mock('../../../../lib/stores/bestaetigung.svelte.js', () => ({
	loeschenMitGrund: vi.fn()
}));
vi.mock('$lib/store.svelte.js', () => ({ melde: vi.fn() }));

import { apiFetch } from '../../../../lib/apiFetch.js';
import { loeschenMitGrund } from '../../../../lib/stores/bestaetigung.svelte.js';
import BuchExemplareListe from './BuchExemplareListe.svelte';
import { serverAntwort } from '../../../../lib/serverAntwort.js';
import { authStore } from '../../../../lib/stores/authStore.svelte.js';

/** @param {any} koerper */
const antwort = (koerper) => /** @type {any} */ ({ ok: true, json: async () => koerper });
/** @param {string} nummer @param {any} [zusatz] */
const exemplar = (nummer, zusatz = {}) => ({
	id: `e-${nummer}`,
	barcode_id: `B-${nummer}`,
	ist_ausleihbar: true,
	ist_verfuegbar: true,
	ist_ausgesondert: false,
	im_bestand: true,
	...zusatz
});

beforeEach(() => {
	vi.clearAllMocks();
	authStore.currentUser = /** @type {any} */ ({ rolle: 'admin', permissions: ['*'] });
});
afterEach(() => (authStore.currentUser = null));

// GET /api/buecher/titel/{id}/exemplare antwortet mit dem nackten Array (AntworteJSON,
// internal/api/katalog/titel_exemplare.go) — so lesen es die Buchakte (useBuchakte) und das Druck-Center
// (etiketten.svelte.js). Die Maske las einmal `json.data`, bekam undefined und zeigte bei jedem
// Titel „Exemplare (0)".
describe('BuchExemplareListe', () => {
	it('zeigt die Exemplare, die der Server liefert', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			antwort([exemplar('000101'), exemplar('000102', { ist_ausleihbar: false })])
		);
		const screen = render(BuchExemplareListe, { formular: { id: 't-1', stock: 2 } });

		expect(await screen.findByText('B-000101')).toBeTruthy();
		expect(screen.getByText('B-000102')).toBeTruthy();
		expect(screen.getByRole('heading', { name: '2 Exemplare' })).toBeTruthy();
		expect(screen.queryByText(/Nicht im Bestand/)).toBeNull();
		expect(apiFetch).toHaveBeenCalledWith('/api/buecher/titel/t-1/exemplare', expect.anything());
	});

	// Über der Liste stand „Exemplare (5)" neben dem Bestand 2: Ausgesonderte und bestellte
	// Exemplare standen mit darin, beide als „Gesperrt", und „Exemplar löschen" an einem
	// ausgesonderten endete mit „nicht gefunden".
	it('listet nur den Bestand und nennt, was nicht dazu zählt', async () => {
		const draussen = { ist_ausleihbar: false, im_bestand: false };
		vi.mocked(apiFetch).mockResolvedValue(
			antwort([
				exemplar('1'),
				exemplar('2'),
				exemplar('3', { ...draussen, ist_ausgesondert: true }),
				exemplar('4', { ...draussen, ist_ausgesondert: true }),
				exemplar('5', draussen)
			])
		);
		const screen = render(BuchExemplareListe, { formular: { id: 't-1', stock: 2 } });

		expect(await screen.findByRole('heading', { name: '2 Exemplare' })).toBeTruthy();
		expect(screen.queryByText('B-3')).toBeNull();
		expect(screen.queryByText('B-5')).toBeNull();
		expect(
			screen.getByText('Nicht im Bestand: 2 ausgesondert, 1 bestellt; sie stehen in der Buchakte')
		).toBeTruthy();
		expect(screen.getAllByRole('button', { name: 'Exemplar löschen' })).toHaveLength(2);
	});

	// Zurückgelegt wird irgendein Exemplar. Stünde „Reserviert“ an einem von zweien, suchte jemand
	// genau diese Nummer; die Buchakte nennt es genauso.
	it('nennt ein Buch im Regal erst „Reserviert“, wenn für andere keins übrig ist', async () => {
		const vorgemerkt = { ist_vorgemerkt: true };
		vi.mocked(apiFetch).mockResolvedValue(antwort([exemplar('1', vorgemerkt), exemplar('2')]));
		const eins = render(BuchExemplareListe, { formular: { id: 't-1', stock: 2 } });
		expect(await eins.findAllByText('Verfügbar')).toHaveLength(2);
		expect(eins.queryByText('Reserviert')).toBeNull();
		eins.unmount();

		vi.mocked(apiFetch).mockResolvedValue(
			antwort([exemplar('1', vorgemerkt), exemplar('2', { ist_verfuegbar: false })])
		);
		const keins = render(BuchExemplareListe, { formular: { id: 't-1', stock: 2 } });
		expect(await keins.findByText('Reserviert')).toBeTruthy();
		expect(keins.getByText('Ausgeliehen')).toBeTruthy();
	});

	it('ein gelöschtes Exemplar verlässt die Liste und zählt als ausgesondert', async () => {
		vi.mocked(apiFetch).mockImplementation(async (url, optionen) => {
			if (optionen?.method === 'DELETE') return antwort({});
			if (String(url).endsWith('/exemplare')) return antwort([exemplar('1'), exemplar('2')]);
			return antwort({ stock: 1 });
		});
		vi.mocked(loeschenMitGrund).mockResolvedValue({ grund: 'BESCHAEDIGUNG', zusatz: false });
		const formular = { id: 't-1', stock: 2, stockGesehen: 2 };
		const screen = render(BuchExemplareListe, { formular });
		await screen.findByText('B-1');

		await fireEvent.click(screen.getAllByRole('button', { name: 'Exemplar löschen' })[0]);

		expect(await screen.findByRole('heading', { name: '1 Exemplar' })).toBeTruthy();
		expect(apiFetch, 'der gewählte Grund geht mit').toHaveBeenCalledWith(
			'/api/buecher/exemplare/e-1',
			expect.objectContaining({
				method: 'DELETE',
				body: JSON.stringify({ grund: 'BESCHAEDIGUNG' })
			})
		);
		expect(screen.getByText(/Nicht im Bestand: 1 ausgesondert;/)).toBeTruthy();
		expect(formular.stock, 'die Zahl im Feld kommt vom Server').toBe(1);
	});

	// Die Zahl im Feld und die Liste darunter sind derselbe Bestand: Das Feld legt beim
	// Speichern Exemplare an oder sondert aus. Beide stehen deshalb unter einer Überschrift.
	it('führt Bestand und Zähldatum über der Liste', async () => {
		vi.mocked(apiFetch).mockResolvedValue(antwort([exemplar('1'), exemplar('2')]));
		const screen = render(BuchExemplareListe, {
			formular: { id: 't-1', stock: 2, lastCounted: '2026-09-02' }
		});
		const zeile = await screen.findByText('B-1');
		const bestand = /** @type {HTMLInputElement} */ (screen.getByLabelText('Aktueller Bestand'));
		expect(bestand.id).toBe('buch-bestand');
		expect(bestand.value).toBe('2');
		expect(/** @type {HTMLInputElement} */ (screen.getByLabelText('Zähldatum')).value).toBe(
			'02.09.2026'
		);
		const ueberschrift = screen.getByRole('heading', { name: '2 Exemplare' });
		const FOLGT = Node.DOCUMENT_POSITION_FOLLOWING;
		expect(
			ueberschrift.compareDocumentPosition(bestand) & FOLGT,
			'Feld nach der Überschrift'
		).toBeTruthy();
		expect(bestand.compareDocumentPosition(zeile) & FOLGT, 'Liste nach dem Feld').toBeTruthy();
	});

	// Ein neuer Titel hat noch keine Liste; die Zahl der Exemplare wird trotzdem hier gesetzt.
	it('ein neuer Titel: die Felder stehen unter „Exemplare“, gefragt und gelistet wird nichts', () => {
		const screen = render(BuchExemplareListe, { formular: { id: null, stock: 1 } });
		expect(screen.getByRole('heading', { name: 'Exemplare' })).toBeTruthy();
		expect(/** @type {HTMLInputElement} */ (screen.getByLabelText('Aktueller Bestand')).value).toBe(
			'1'
		);
		expect(screen.getByLabelText('Zähldatum')).toBeTruthy();
		expect(apiFetch).not.toHaveBeenCalled();
		expect(screen.queryByRole('progressbar', { name: 'Exemplare laden' })).toBeNull();
		expect(screen.queryByText('Kein Exemplar im Bestand')).toBeNull();
	});

	it('ohne Exemplar im Bestand sagt die Liste das', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			antwort([exemplar('1', { im_bestand: false, ist_ausgesondert: true })])
		);
		const screen = render(BuchExemplareListe, { formular: { id: 't-1', stock: 0 } });

		expect(await screen.findByText('Kein Exemplar im Bestand')).toBeTruthy();
		expect(screen.getByText(/Nicht im Bestand: 1 ausgesondert;/)).toBeTruthy();
	});
});

// Ein zweiter Auftrag vor der Antwort schickte ein zweites DELETE: Nach „Exemplar erfolgreich
// gelöscht" stand „Exemplar nicht gefunden oder schon ausgebucht", in Chromium, Firefox und
// WebKit.
describe('BuchExemplareListe: Exemplar löschen', () => {
	// Die Maske öffnet mit edit_books; DELETE /api/buecher/exemplare/{id} verlangt delete_copies.
	it('steht ohne delete_copies an keinem Exemplar', async () => {
		authStore.currentUser = /** @type {any} */ ({
			rolle: 'mitarbeiter',
			permissions: ['view_books', 'edit_books', 'delete_books']
		});
		vi.mocked(apiFetch).mockResolvedValue(antwort([exemplar('1')]));
		const screen = render(BuchExemplareListe, { formular: { id: 't-1', stock: 1 } });

		expect(await screen.findByText('B-1')).toBeTruthy();
		expect(screen.queryByRole('button', { name: 'Exemplar löschen' })).toBeNull();
	});

	it('schickt kein zweites DELETE, solange das erste läuft', async () => {
		/** @type {(antwort: any) => void} */
		let liefere = () => {};
		vi.mocked(apiFetch).mockImplementation(async (_url, optionen) =>
			optionen?.method === 'DELETE'
				? new Promise((fertig) => (liefere = fertig))
				: antwort([exemplar('1')])
		);
		vi.mocked(loeschenMitGrund).mockResolvedValue({ grund: 'BESCHAEDIGUNG', zusatz: false });
		const deletes = () =>
			vi.mocked(apiFetch).mock.calls.filter(([, optionen]) => optionen?.method === 'DELETE').length;
		const screen = render(BuchExemplareListe, { formular: { id: 't-1', stock: 1 } });
		const knopf = /** @type {HTMLButtonElement} */ (
			await screen.findByRole('button', { name: 'Exemplar löschen' })
		);

		await fireEvent.click(knopf);
		await vi.waitFor(() => expect(deletes()).toBe(1));
		await fireEvent.click(knopf);
		await new Promise((weiter) => setTimeout(weiter));

		expect(deletes(), 'ein zweites DELETE vor der Antwort').toBe(1);
		expect(knopf.disabled, 'gesperrt, solange das Löschen läuft').toBe(true);

		liefere(serverAntwort(503, { error: 'Datenbank nicht erreichbar' }));
		await vi.waitFor(() => expect(knopf.disabled).toBe(false));
	});
});
