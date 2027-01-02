import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, cleanup, fireEvent, waitFor } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn(),
	apiClient: { post: vi.fn(), patch: vi.fn() },
	registriereSitzungAbgelaufenHandler: vi.fn()
}));
vi.mock('../../utils/audio.js', () => ({
	spieleErfolgston: vi.fn(),
	spieleFehlerton: vi.fn()
}));
vi.mock('../../../inventur/lib/store.svelte.js', () => ({ melde: vi.fn(), appState: {} }));

import OmniboxAktiverLeser from './OmniboxAktiverLeser.svelte';
import { omniboxStore } from '../../stores/omnibox.svelte.js';
import { authStore } from '../../stores/authStore.svelte.js';
import { apiFetch } from '../../apiFetch.js';

// So kommt der Leser aus der Antwort auf den Scan an (internal/api/theke/theken_leser.go): ohne
// Abgangsjahr, Sperrgrund, Foto und Forderungen.
const AUS_DEM_SCAN = {
	id: 'l-1',
	art: 'schueler',
	barcode_id: 'S-1',
	vorname: 'Hanna',
	nachname: 'Beispiel',
	klasse: '07A',
	ist_gesperrt: false,
	is_manually_blocked: false
};

/** @param {string[]} rechte */
function melde(rechte) {
	authStore.currentUser = /** @type {any} */ ({ rolle: 'helfer', permissions: rechte });
}

beforeEach(() => {
	vi.mocked(apiFetch).mockReset();
	vi.mocked(apiFetch).mockResolvedValue(
		/** @type {any} */ ({ ok: true, status: 200, json: async () => [] })
	);
	omniboxStore.aktiverLeser = AUS_DEM_SCAN;
});

afterEach(() => {
	omniboxStore.aktiverLeser = null;
	omniboxStore.stoppeZeitgeber();
	cleanup();
});

// Die Akte steht hinter view_students, die Theke hängt an perform_actions. Der Helfer bekam bei
// jedem Scan „Akte nicht geladen" mit einem Knopf „Erneut versuchen", der nie etwas ändern konnte.
describe('Der geladene Leser an der Theke', () => {
	it('nimmt beim Schließen die Nummern nicht gebuchter Scans mit', async () => {
		melde(['perform_actions']);
		const screen = render(OmniboxAktiverLeser);
		omniboxStore.rueckmeldung.nenneNichtGebucht(['B-2']);
		await fireEvent.click(screen.getByRole('button', { name: 'Leser schließen' }));
		expect(omniboxStore.aktiverLeser).toBeNull();
		expect(
			omniboxStore.rueckmeldung.fehler,
			'am nächsten Konto ginge B-2 an das falsche Kind'
		).toBe('');
	});

	it('zeigt ohne view_students, was der Scan trägt, und fragt den Server nichts', () => {
		melde(['perform_actions', 'view_books']);
		const screen = render(OmniboxAktiverLeser);

		expect(screen.getByRole('heading', { name: 'Hanna Beispiel' })).toBeTruthy();
		expect(screen.getByText('Klasse 07A')).toBeTruthy();
		expect(screen.getByText('S-1')).toBeTruthy();
		expect(screen.getByText('Aktiv')).toBeTruthy();
		expect(screen.getByText(/Recht „Leserdatei anzeigen“/)).toBeTruthy();
		expect(screen.queryByText('Akte nicht geladen')).toBeNull();
		expect(screen.queryByText('Offene Forderungen')).toBeNull();
		expect(screen.queryByText(/^Abgang/)).toBeNull();
		expect(apiFetch).not.toHaveBeenCalled();
	});

	it('nennt eine Sperre auch ohne view_students', () => {
		melde(['perform_actions']);
		omniboxStore.aktiverLeser = { ...AUS_DEM_SCAN, is_manually_blocked: true };
		const screen = render(OmniboxAktiverLeser);

		expect(screen.getByText('Ausleihe gesperrt')).toBeTruthy();
		expect(screen.getByText('Gesperrt')).toBeTruthy();
	});

	it('schließt ohne view_students wie die Akte', async () => {
		melde(['perform_actions']);
		const screen = render(OmniboxAktiverLeser);

		await fireEvent.click(screen.getByRole('button', { name: 'Leser schließen' }));
		expect(omniboxStore.aktiverLeser).toBeNull();
	});

	it('öffnet mit view_students die Akte', async () => {
		melde(['perform_actions', 'view_students']);
		render(OmniboxAktiverLeser);

		await waitFor(() => expect(apiFetch).toHaveBeenCalledWith('/api/schueler/l-1'));
	});
});

// „Ladekabel vom Laptop fehlt noch“ muss sehen, wer gleich ausleiht, nicht erst, wer die Stammdaten
// aufschlägt.
describe('Die Bemerkung zum Leser', () => {
	/** Was der Server zu den Lesern weiß; eine offene Zusage steht für eine Akte, die noch lädt. @type {Record<string, any>} */
	let akten;
	beforeEach(() => {
		akten = {};
		vi.mocked(apiFetch).mockImplementation(async (pfad) => {
			const id = /^\/api\/schueler\/([^/]+)$/.exec(String(pfad))?.[1];
			const koerper = id
				? { ...AUS_DEM_SCAN, entliehene_buecher: [], ...(await akten[id]), id }
				: [];
			return /** @type {any} */ ({ ok: true, status: 200, json: async () => koerper });
		});
	});
	const zeile = () => document.querySelector('[role="status"]');

	it('steht über der Akte, mit ihren Absätzen', async () => {
		akten = { 'l-1': { bemerkung: 'Ladekabel vom Laptop fehlt noch\nMutter holt es ab' } };
		melde(['perform_actions', 'view_students']);
		const screen = render(OmniboxAktiverLeser);

		const text = await screen.findByText(/^Bemerkung: Ladekabel/);
		expect(text.textContent).toBe('Bemerkung: Ladekabel vom Laptop fehlt noch\nMutter holt es ab');
		expect(text.className).toContain('whitespace-pre-line');
		expect(zeile()?.querySelector('[data-icon]')?.getAttribute('data-icon')).toBe('info');
		const kopf = screen.getByRole('heading', { name: 'Hanna Beispiel' });
		expect(text.compareDocumentPosition(kopf) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
	});

	it('fehlt ohne Bemerkung und ohne das Recht an der Akte', async () => {
		melde(['perform_actions', 'view_students']);
		const screen = render(OmniboxAktiverLeser);
		expect(await screen.findByRole('heading', { name: 'Hanna Beispiel' })).toBeTruthy();
		expect(zeile()).toBeNull();
		cleanup();

		akten = { 'l-1': { bemerkung: 'Ladekabel fehlt' } };
		melde(['perform_actions']);
		render(OmniboxAktiverLeser);
		expect(zeile()).toBeNull();
	});

	it('geht mit dem Leser: Der nächste trägt nie die Bemerkung des vorigen', async () => {
		/** @type {(a: any) => void} */
		let zweite = () => {};
		akten = {
			'l-1': { bemerkung: 'Ladekabel fehlt' },
			'l-2': new Promise((fertig) => (zweite = fertig))
		};
		melde(['perform_actions', 'view_students']);
		const screen = render(OmniboxAktiverLeser);
		expect(await screen.findByText('Bemerkung: Ladekabel fehlt')).toBeTruthy();

		omniboxStore.aktiverLeser = { ...AUS_DEM_SCAN, id: 'l-2', vorname: 'Tom' };
		await waitFor(() => expect(apiFetch).toHaveBeenCalledWith('/api/schueler/l-2'));
		expect(zeile(), 'solange Toms Akte lädt').toBeNull();

		zweite({ vorname: 'Tom', bemerkung: 'Brille im Sekretariat' });
		expect(await screen.findByText('Bemerkung: Brille im Sekretariat')).toBeTruthy();

		omniboxStore.aktiverLeser = null;
		await waitFor(() => expect(zeile()).toBeNull());
	});
});
