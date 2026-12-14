import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, fireEvent, screen, waitFor } from '@testing-library/svelte';

// leseApiFehler bleibt echt (ARCHITEKTUR.md 8.14).
vi.mock('../../../lib/apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn(),
	apiClient: { post: vi.fn() }
}));

import { apiFetch, apiClient } from '../../../lib/apiFetch.js';
import { serverAntwort } from '../../../lib/serverAntwort.js';
import { authStore } from '../../../lib/stores/authStore.svelte.js';
import { bestaetigungStore } from '../../../lib/stores/bestaetigung.svelte.js';
import { snackbars } from '../../../lib/stores/snackbars.svelte.js';
import { vergissTitelListen } from '$lib/titelListe.svelte.js';
import { appState } from '$lib/store.svelte.js';
import TitelVerwaltung from './TitelVerwaltung.svelte';

// Eine Anfrage läuft weiter, wenn die Maske schließt. Ihre Antwort gilt dem Titel, aus dessen
// Maske sie kam: Die inzwischen geöffnete schließt sie nicht, und hinein schreibt sie nichts.

/** @param {string} id @param {string} title @param {string} isbn */
const titel = (id, title, isbn) => ({
	id,
	title,
	isbn,
	author: 'Autor',
	subject: 'Mathematik',
	medientyp: 'Buch',
	istLernmittel: false,
	signatur: 'Ma 9',
	coverUrl: '',
	stock: 1,
	standorte: [],
	schlagworte: [],
	gesamt: 1,
	verfuegbar: 1,
	imZulauf: 0
});
const MATHE = titel('a', 'Mathe 9', '');
const DEUTSCH = titel('b', 'Deutsch 9', '9783060130764');
const PHYSIK = titel('c', 'Physik 9', '9783551551672');
const VORSCHAU = { titel_id: 'b', titel: 'Deutsch 9', exemplare_danach: 2, quelle_id: 'a' };

/** @type {(wert: any) => void} */
let gib = () => {};
const spaeter = () => new Promise((ja) => (gib = ja));

/** Alles antwortet sofort, nur `wartend` (Methode und Pfad) erst mit gib(). @param {string} wartend */
function server(wartend) {
	vi.mocked(apiFetch).mockImplementation(async (url, optionen) => {
		const pfad = String(url);
		const methode = optionen?.method ?? 'GET';
		if (`${methode} ${pfad}` === wartend) return /** @type {any} */ (spaeter());
		if (pfad.startsWith('/api/books/vorhanden')) return serverAntwort(200, { vorhanden: null });
		if (pfad.includes('loeschfolgen'))
			return serverAntwort(200, { titel: 1, im_haus: 1, verliehen: [] });
		if (pfad.includes('/zusammenfuehren?')) return serverAntwort(200, VORSCHAU);
		if (methode === 'POST') return serverAntwort(201, { id: 'neu', stock: 1 });
		const liste = [MATHE, DEUTSCH, PHYSIK];
		if (/^\/api\/books(\?|$)/.test(pfad)) return serverAntwort(200, liste);
		const einer = liste.find((t) => pfad === `/api/books/${t.id}`);
		return serverAntwort(200, einer ?? []);
	});
	vi.mocked(apiClient.post).mockImplementation(/** @type {any} */ (spaeter));
}

const feld = (/** @type {string} */ id) =>
	/** @type {HTMLInputElement} */ (document.getElementById(id));
const klicke = (/** @type {string} */ name) =>
	fireEvent.click(screen.getByRole('button', { name }));
const tippe = (/** @type {string} */ id, /** @type {string} */ value) =>
	fireEvent.input(feld(id), { target: { value } });
const meldungen = () => snackbars.toasts.map((t) => t.message);

/** Öffnet die Maske eines Titels der Liste. @param {string} name */
async function oeffne(name) {
	await fireEvent.click(await screen.findByRole('button', { name }));
	await waitFor(() => expect(feld('buch-titel')?.value).toBe(name));
}

/** Schließt die Maske; steht Ungespeichertes darin, mit „Verwerfen“. */
async function schliesse() {
	await klicke('Schließen');
	if (bestaetigungStore.anfrage) bestaetigungStore.antworten(true);
	await waitFor(() => expect(feld('buch-titel')).toBeNull());
}

beforeEach(() => {
	vi.clearAllMocks();
	authStore.currentUser = /** @type {any} */ ({ rolle: 'admin', permissions: ['*'] });
	vergissTitelListen();
	appState.searchQuery = '';
	appState.bestandsAnsicht = 'mit';
});
afterEach(() => {
	for (const toast of [...snackbars.toasts]) snackbars.removeToast(toast.id);
	bestaetigungStore.antworten(null);
	authStore.currentUser = null;
});

// „Speichern“ wartet auf eine laufende ISBN-Abfrage, damit deren Angaben mitgehen. Wer in der Zeit
// verwirft, will nichts speichern: weder den verworfenen Titel noch den, der jetzt offen ist.
describe('TitelVerwaltung: „Verwerfen“, während „Speichern“ auf die ISBN-Abfrage wartet', () => {
	const ISBN = '9783791504544';
	const gesendet = () =>
		vi
			.mocked(apiFetch)
			.mock.calls.filter(([, o]) => ['POST', 'PUT'].includes(o?.method ?? ''))
			.map(([url, o]) => `${o?.method} ${url}`);

	/** Neuer Titel mit ISBN und Signatur, „Speichern“ wartet auf die Katalogdienste. */
	async function speichernWartet() {
		server(`GET /api/lookup/${ISBN}`);
		render(TitelVerwaltung);
		await fireEvent.click(await screen.findByRole('button', { name: 'Titel anlegen' }));
		await tippe('buch-isbn', ISBN);
		await tippe('buch-signatur', 'Dra 1');
		await fireEvent.blur(feld('buch-isbn'));
		await waitFor(() =>
			expect(vi.mocked(apiFetch).mock.calls.map(([url]) => url)).toContain(`/api/lookup/${ISBN}`)
		);
		await klicke('Speichern');
		expect(gesendet(), 'wartet noch').toEqual([]);
	}
	const antworte = async () => {
		gib(serverAntwort(200, { title: 'Drachenreiter' }));
		await new Promise((r) => setTimeout(r, 30));
	};

	it('der verworfene Titel wird nicht angelegt', async () => {
		await speichernWartet();
		await schliesse();
		await antworte();
		expect(gesendet()).toEqual([]);
	});

	// Mit einem Ausblenden (`out:`) lebte die Maske so lange noch und stünde über der Liste. Die
	// Attrappe in vitest.setup.js meldet jede Bewegung sofort als beendet, hier dauert sie wie im Browser.
	it('die Maske ist sofort weg, ohne auszublenden', async () => {
		await speichernWartet();
		const bewegung = vi.spyOn(Element.prototype, 'animate').mockImplementation((_bilder, dauer) => {
			const animation = /** @type {any} */ ({ onfinish: null, cancel: () => {}, currentTime: 0 });
			const ms = typeof dauer === 'object' ? Number(dauer.duration) : 0;
			setTimeout(() => animation.onfinish?.(), ms);
			return animation;
		});
		try {
			await klicke('Schließen');
			bestaetigungStore.antworten(true);
			await antworte();
			expect(feld('buch-titel'), 'die Maske blendet noch aus').toBeNull();
			expect(gesendet()).toEqual([]);
		} finally {
			bewegung.mockRestore();
		}
	});

	it('steht die Frage noch da, gilt ihre Antwort: „Bleiben“ lässt die Maske, wie sie ist', async () => {
		await speichernWartet();
		await klicke('Schließen');
		await antworte();
		expect(gesendet(), 'gespeichert, bevor jemand geantwortet hat').toEqual([]);
		bestaetigungStore.antworten(false);
		expect(feld('buch-titel')?.value).toBe('Drachenreiter');

		await klicke('Speichern');
		await waitFor(() => expect(gesendet()).toEqual(['POST /api/books']));
	});

	it('der inzwischen geöffnete Titel wird nicht gespeichert und bleibt offen', async () => {
		await speichernWartet();
		await schliesse();
		await oeffne('Deutsch 9');
		await tippe('buch-titel', 'Deutsch 9 ne');
		await antworte();
		expect(gesendet()).toEqual([]);
		expect(feld('buch-titel')?.value).toBe('Deutsch 9 ne');
	});
});

describe('TitelVerwaltung: die Antwort kommt, wenn schon ein anderer Titel offen ist', () => {
	it('Speichern: die Maske des anderen bleibt mit dem Getippten offen', async () => {
		server('PUT /api/books/a');
		render(TitelVerwaltung);
		await oeffne('Mathe 9');
		await tippe('buch-titel', 'Mathe 9 neu');
		await klicke('Speichern');
		await schliesse();
		await oeffne('Deutsch 9');
		await tippe('buch-titel', 'Deutsch 9 neu');

		gib(serverAntwort(200, { ...MATHE, title: 'Mathe 9 neu' }));
		await waitFor(() => expect(meldungen()).toContain('Buch gespeichert'));

		expect(feld('buch-titel')?.value, 'die zweite Maske').toBe('Deutsch 9 neu');
	});

	it('Speichern: auch der andere lässt sich speichern, solange die erste Antwort aussteht', async () => {
		server('PUT /api/books/a');
		render(TitelVerwaltung);
		await oeffne('Mathe 9');
		await tippe('buch-titel', 'Mathe 9 neu');
		await klicke('Speichern');
		await schliesse();
		await oeffne('Deutsch 9');
		await tippe('buch-titel', 'Deutsch 9 neu');
		await klicke('Speichern');

		await waitFor(() => expect(feld('buch-titel'), 'gespeichert und zu').toBeNull());
		expect(meldungen()).toContain('Buch gespeichert');
	});

	it('Speichern: der Bestand, den der Server nennt, steht nicht in der Maske des anderen', async () => {
		server('PUT /api/books/a');
		render(TitelVerwaltung);
		await oeffne('Mathe 9');
		await tippe('buch-bestand', '5');
		await klicke('Speichern');
		await schliesse();
		await oeffne('Deutsch 9');

		gib(serverAntwort(409, { error: 'Der Bestand wurde inzwischen geändert', bestand: 60 }));
		await waitFor(() => expect(meldungen()).toContain('Der Bestand wurde inzwischen geändert'));

		expect(feld('buch-bestand').value).toBe('1');
	});

	// Beide Ablehnungen stellen sonst eine Frage: „Die Eingaben dieser Maske werden dabei verworfen“
	// meinte dann die Maske des anderen.
	it.each([
		['die ISBN ist vergeben', {}],
		['ein Titel ohne ISBN heißt gleich', { gleicherTitel: true }]
	])(
		'Speichern: %s, als Meldung statt als Frage über der Maske des anderen',
		async (_fall, art) => {
			server('POST /api/books');
			render(TitelVerwaltung);
			await fireEvent.click(await screen.findByRole('button', { name: 'Titel anlegen' }));
			await tippe('buch-titel', 'Mathe 9');
			await tippe('buch-signatur', 'Ma 9');
			await klicke('Speichern');
			await schliesse();
			await oeffne('Deutsch 9');
			await tippe('buch-titel', 'Deutsch 9 neu');

			gib(serverAntwort(409, { error: 'Den Titel gibt es schon', vorhanden: { id: 'a' }, ...art }));
			await waitFor(() => expect(bestaetigungStore.anfrage ?? meldungen()[0]).toBeTruthy());

			expect(bestaetigungStore.anfrage).toBeNull();
			expect(meldungen()).toEqual(['Den Titel gibt es schon']);
			expect(feld('buch-titel')?.value).toBe('Deutsch 9 neu');
		}
	);

	it('Cover neu holen: ein neuer Titel bekommt das Cover des vorigen nicht', async () => {
		server('POST /api/books/a/refresh-cover');
		render(TitelVerwaltung);
		await oeffne('Mathe 9');
		await klicke('Cover neu holen');
		await schliesse();
		await klicke('Titel anlegen');
		await tippe('buch-titel', 'Neues Buch');
		await tippe('buch-signatur', 'Ne 1');

		gib(serverAntwort(200, { coverUrl: '/uploads/covers/mathe.webp' }));
		await waitFor(() => expect(meldungen()).toContain('Cover neu geholt'));
		await klicke('Speichern');
		await waitFor(() => expect(meldungen()).toContain('Buch gespeichert'));

		const angelegt = vi
			.mocked(apiFetch)
			.mock.calls.find(([url, o]) => url === '/api/books' && o?.method === 'POST');
		expect(JSON.parse(String(angelegt?.[1]?.body))).toMatchObject({
			title: 'Neues Buch',
			coverUrl: ''
		});
	});

	it('Löschen: die Maske des anderen bleibt offen', async () => {
		server('DELETE /api/books');
		render(TitelVerwaltung);
		await oeffne('Mathe 9');
		await klicke('Titel löschen');
		await waitFor(() => expect(bestaetigungStore.anfrage).not.toBeNull());
		bestaetigungStore.antworten(true, { grund: 'VERALTET', zusatz: false });
		await waitFor(() =>
			expect(vi.mocked(apiFetch)).toHaveBeenCalledWith(
				'/api/books',
				expect.objectContaining({ method: 'DELETE' })
			)
		);
		await schliesse();
		await oeffne('Deutsch 9');
		await tippe('buch-titel', 'Deutsch 9 neu');

		gib(serverAntwort(200, { geloescht: ['a'], geblieben: [] }));
		await waitFor(() => expect(meldungen()).toContain('Titel gelöscht'));

		expect(feld('buch-titel')?.value, 'die zweite Maske').toBe('Deutsch 9 neu');
	});

	it('Zusammenführen: der verbliebene Titel legt sich nicht über die Maske des anderen', async () => {
		server('nichts wartet außer dem Zusammenführen');
		render(TitelVerwaltung);
		await oeffne('Mathe 9');
		await klicke('Zusammenführen');
		await fireEvent.input(await screen.findByLabelText('Anderen Titel suchen'), {
			target: { value: 'Deutsch' }
		});
		await fireEvent.click(await screen.findByRole('button', { name: /9783060130764/ }));
		const bestaetigen = () => screen.getAllByRole('button', { name: 'Zusammenführen' }).at(-1);
		await waitFor(() => expect(bestaetigen()?.hasAttribute('disabled')).toBe(false));
		await fireEvent.click(/** @type {HTMLElement} */ (bestaetigen()));
		expect(apiClient.post).toHaveBeenCalledOnce();
		await klicke('Abbrechen');
		await schliesse();
		await oeffne('Physik 9');
		await tippe('buch-titel', 'Physik 9 neu');

		gib(serverAntwort(200, VORSCHAU));
		await waitFor(() => expect(meldungen().join()).toContain('Zusammengeführt'));
		await new Promise((r) => setTimeout(r, 20));

		expect(feld('buch-titel')?.value, 'die zweite Maske').toBe('Physik 9 neu');
	});
});
