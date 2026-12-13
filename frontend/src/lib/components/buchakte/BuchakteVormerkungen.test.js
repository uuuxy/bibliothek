import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent, waitFor, within } from '@testing-library/svelte';
import BuchakteVormerkungen from './BuchakteVormerkungen.svelte';
import { apiFetch, apiClient } from '../../apiFetch.js';
import { loeschenBestaetigen } from '../../stores/bestaetigung.svelte.js';
import { authStore } from '../../stores/authStore.svelte.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { serverAntwort } from '../../serverAntwort.js';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn(),
	apiClient: { post: vi.fn() }
}));
vi.mock('../../stores/bestaetigung.svelte.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	loeschenBestaetigen: vi.fn(async () => true)
}));

const antwort = (/** @type {any} */ daten, ok = true) =>
	/** @type {any} */ ({ ok, json: async () => daten });

const VORMERKUNG = {
	id: 'v1',
	erstellt_am: '2026-09-20T10:00:00Z',
	schueler_name: 'Ida Imker',
	notiz: 'Referat'
};

beforeEach(() => {
	vi.mocked(apiFetch).mockReset();
	vi.mocked(apiClient.post).mockReset();
	vi.mocked(loeschenBestaetigen).mockClear();
	authStore.currentUser = /** @type {any} */ ({
		rolle: 'mitarbeiter',
		permissions: ['view_students']
	});
	for (const t of [...snackbars.toasts]) snackbars.removeToast(t.id);
});

// Der Reiter hält zwei Abläufe: einen Schüler vormerken und eine Vormerkung löschen. Beide
// stehen hier, damit eine Umstellung der Oberfläche keinen von ihnen still bricht.
describe('BuchakteVormerkungen', () => {
	it('merkt einen gesuchten Schüler vor und lädt die Liste neu', async () => {
		vi.mocked(apiFetch).mockImplementation(async (adresse) =>
			String(adresse).startsWith('/api/schueler?q=')
				? antwort([
						{ id: 's1', vorname: 'Ida', nachname: 'Imker', klasse: '07A', barcode_id: 'A-1' }
					])
				: antwort([VORMERKUNG])
		);
		vi.mocked(apiClient.post).mockResolvedValue(antwort({}));
		const screen = render(BuchakteVormerkungen, {
			vormerkungen: [],
			titel: { id: 't1' },
			ladeAlles: () => {}
		});

		await fireEvent.click(screen.getByRole('button', { name: 'Schüler vormerken' }));
		await fireEvent.input(screen.getByLabelText('Schüler suchen'), {
			target: { value: 'Ida' }
		});
		await fireEvent.click(screen.getByRole('button', { name: 'Suchen' }));
		await fireEvent.click(await screen.findByRole('button', { name: 'Auswählen' }));

		await waitFor(() =>
			expect(apiClient.post).toHaveBeenCalledWith('/api/vormerkungen', {
				titel_id: 't1',
				schueler_id: 's1',
				notiz: ''
			})
		);
		const tabelle = await screen.findByRole('table', { name: 'Vormerkungen' });
		expect(within(tabelle).getByText('Ida Imker')).toBeTruthy();
		expect(snackbars.toasts.map((t) => t.message)).toContain('Erfolgreich vorgemerkt');
	});

	// Angelegt ist angelegt: Scheitert danach das Nachladen der Liste, sagt die Meldung das zuerst
	// und nennt dann den Grund des Servers.
	it('nennt beim gescheiterten Nachladen die angelegte Vormerkung und den Grund', async () => {
		vi.mocked(apiFetch).mockImplementation(async (adresse) =>
			String(adresse).startsWith('/api/schueler?q=')
				? antwort([
						{ id: 's1', vorname: 'Ida', nachname: 'Imker', klasse: '07A', barcode_id: 'A-1' }
					])
				: serverAntwort(500, { error: 'Ein interner Serverfehler ist aufgetreten' })
		);
		vi.mocked(apiClient.post).mockResolvedValue(antwort({}));
		const screen = render(BuchakteVormerkungen, {
			vormerkungen: [],
			titel: { id: 't1' },
			ladeAlles: () => {}
		});

		await fireEvent.click(screen.getByRole('button', { name: 'Schüler vormerken' }));
		await fireEvent.input(screen.getByLabelText('Schüler suchen'), {
			target: { value: 'Ida' }
		});
		await fireEvent.click(screen.getByRole('button', { name: 'Suchen' }));
		await fireEvent.click(await screen.findByRole('button', { name: 'Auswählen' }));

		await waitFor(() =>
			expect(snackbars.toasts.map((t) => t.message)).toContain(
				'Vormerkung angelegt, die Liste konnte nicht neu geladen werden: Ein interner Serverfehler ist aufgetreten'
			)
		);
	});

	// M3, Tabs: „Text labels should clearly and succinctly describe the content within the
	// tab." Eine Überschrift darunter sagte dasselbe ein zweites Mal; die anderen Reiter der
	// Akte tragen keine.
	it('wiederholt den Namen des Reiters nicht als Überschrift', () => {
		const screen = render(BuchakteVormerkungen, {
			vormerkungen: [VORMERKUNG],
			titel: { id: 't1' },
			ladeAlles: () => {}
		});
		expect(screen.queryAllByRole('heading')).toEqual([]);
		expect(screen.getByRole('button', { name: 'Schüler vormerken' })).toBeTruthy();
	});

	it('löscht eine Vormerkung nach der Rückfrage', async () => {
		vi.mocked(apiFetch).mockResolvedValue(antwort({}));
		const screen = render(BuchakteVormerkungen, {
			vormerkungen: [VORMERKUNG],
			titel: { id: 't1' },
			ladeAlles: () => {}
		});

		await fireEvent.click(screen.getByRole('button', { name: 'Vormerkung löschen' }));

		await waitFor(() =>
			expect(apiFetch).toHaveBeenCalledWith('/api/vormerkungen/v1', { method: 'DELETE' })
		);
		expect(loeschenBestaetigen).toHaveBeenCalledWith('Vormerkung löschen?');
		expect(await screen.findByText('Keine Vormerkungen')).toBeTruthy();
	});

	// Eine abholbereite gibt ihr Exemplar frei: Der Server lässt den Nächsten nachrücken oder gibt
	// es ins Regal. Dann lädt die Akte neu; nach einer wartenden ändert sich sonst nichts.
	it('lädt die Akte nach dem Löschen einer abholbereiten Vormerkung neu', async () => {
		vi.mocked(apiFetch).mockResolvedValue(antwort({}));
		const ladeAlles = vi.fn();
		const screen = render(BuchakteVormerkungen, {
			vormerkungen: [
				{ ...VORMERKUNG, id: 'v1', status: 'abholbereit', schueler_name: 'Mia Moor' },
				{ ...VORMERKUNG, id: 'v2', status: 'wartend', schueler_name: 'Tom Tal' }
			],
			titel: { id: 't1' },
			ladeAlles
		});
		const loeschen = (/** @type {string} */ name) =>
			within(/** @type {HTMLElement} */ (screen.getByText(name).closest('tr'))).getByRole(
				'button',
				{ name: 'Vormerkung löschen' }
			);

		await fireEvent.click(loeschen('Tom Tal'));
		await waitFor(() => expect(screen.queryByText('Tom Tal')).toBeNull());
		expect(ladeAlles).not.toHaveBeenCalled();

		await fireEvent.click(loeschen('Mia Moor'));
		await waitFor(() => expect(ladeAlles).toHaveBeenCalledWith('t1'));
	});

	// Lehnt der Server die Suche ab, steht sein Grund da. „Keine Schüler gefunden" hieße, es gebe
	// den Schüler nicht.
	it('nennt bei einer abgelehnten Suche den Grund statt „Keine Schüler gefunden"', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			serverAntwort(403, { error: 'Keine Berechtigung für diese Aktion' })
		);
		const screen = render(BuchakteVormerkungen, {
			vormerkungen: [],
			titel: { id: 't1' },
			ladeAlles: () => {}
		});

		await fireEvent.click(screen.getByRole('button', { name: 'Schüler vormerken' }));
		await fireEvent.input(screen.getByLabelText('Schüler suchen'), {
			target: { value: 'Ida' }
		});
		await fireEvent.click(screen.getByRole('button', { name: 'Suchen' }));

		expect(await screen.findByText('Keine Berechtigung für diese Aktion')).toBeTruthy();
		expect(screen.queryByText('Keine Schüler gefunden')).toBeNull();
	});

	// Vor der Antwort hat niemand gesucht: „Keine Schüler gefunden" hieße, es gebe den Schüler nicht.
	it('sagt „Keine Schüler gefunden“ erst nach der Suche, und nicht zu einem neuen Text', async () => {
		vi.mocked(apiFetch).mockResolvedValue(antwort([]));
		const screen = render(BuchakteVormerkungen, {
			vormerkungen: [],
			titel: { id: 't1' },
			ladeAlles: () => {}
		});
		const nichts = () => screen.queryByText('Keine Schüler gefunden');
		/** @param {string} value */
		const tippe = (value) =>
			fireEvent.input(screen.getByLabelText('Schüler suchen'), { target: { value } });

		await fireEvent.click(screen.getByRole('button', { name: 'Schüler vormerken' }));
		await tippe('Ida');
		expect(nichts()).toBeNull();
		await fireEvent.click(screen.getByRole('button', { name: 'Suchen' }));
		expect(await screen.findByText('Keine Schüler gefunden')).toBeTruthy();
		await tippe('Ida Imker');
		expect(nichts()).toBeNull();
	});

	// Enter schickt das Formular ab, auch während eine Suche läuft: Nur die jüngste schreibt.
	it('eine ältere Antwort überschreibt die jüngere Suche nicht', async () => {
		/** @type {Record<string, (antwort: any) => void>} */
		const offen = {};
		vi.mocked(apiFetch).mockImplementation(
			(adresse) =>
				new Promise((fertig) => (offen[String(adresse).split('q=')[1].split('&')[0]] = fertig))
		);
		const screen = render(BuchakteVormerkungen, {
			vormerkungen: [],
			titel: { id: 't1' },
			ladeAlles: () => {}
		});
		await fireEvent.click(screen.getByRole('button', { name: 'Schüler vormerken' }));
		const feld = screen.getByLabelText('Schüler suchen');
		for (const wort of ['Meier', 'Schulz']) {
			await fireEvent.input(feld, { target: { value: wort } });
			await fireEvent.submit(/** @type {HTMLFormElement} */ (feld.closest('form')));
		}
		offen.Schulz(
			antwort([{ id: 's2', vorname: 'Uwe', nachname: 'Schulz', klasse: '07A', barcode_id: 'A-2' }])
		);
		await screen.findByRole('button', { name: 'Auswählen' });
		offen.Meier(antwort([]));
		await new Promise((weiter) => setTimeout(weiter));
		expect(screen.getByRole('button', { name: 'Auswählen' })).toBeTruthy();
	});

	// Die Treffer gehören zum Suchtext: Unter dem leeren Feld wählte man sonst aus einer Liste, zu der
	// keine Suche mehr dasteht.
	it('zeigt unter dem geleerten Feld keine Treffer, auch keine verspäteten', async () => {
		/** @type {(antwort: any) => void} */
		let antworte = () => {};
		vi.mocked(apiFetch).mockImplementation(() => new Promise((fertig) => (antworte = fertig)));
		const ida = [{ id: 's1', vorname: 'Ida', nachname: 'Imker', klasse: '07A', barcode_id: 'A-1' }];
		const screen = render(BuchakteVormerkungen, {
			vormerkungen: [],
			titel: { id: 't1' },
			ladeAlles: () => {}
		});
		await fireEvent.click(screen.getByRole('button', { name: 'Schüler vormerken' }));
		const feld = screen.getByLabelText('Schüler suchen');
		const sucheIda = async () => {
			await fireEvent.input(feld, { target: { value: 'Ida' } });
			await fireEvent.click(screen.getByRole('button', { name: 'Suchen' }));
		};

		await sucheIda();
		antworte(antwort(ida));
		await screen.findByRole('button', { name: 'Auswählen' });
		await fireEvent.input(feld, { target: { value: '' } });
		expect(screen.queryByRole('button', { name: 'Auswählen' })).toBeNull();

		await sucheIda();
		await fireEvent.input(feld, { target: { value: '' } });
		antworte(antwort(ida));
		await new Promise((weiter) => setTimeout(weiter));
		expect(screen.queryByRole('button', { name: 'Auswählen' })).toBeNull();
		expect(screen.getByRole('button', { name: 'Suchen' })).toBeTruthy();
	});

	it('beginnt nach „Abbrechen“ leer, auch wenn die Suche danach noch antwortet', async () => {
		/** @type {(antwort: any) => void} */
		let antworte = () => {};
		vi.mocked(apiFetch).mockImplementation(() => new Promise((fertig) => (antworte = fertig)));
		const screen = render(BuchakteVormerkungen, {
			vormerkungen: [],
			titel: { id: 't1' },
			ladeAlles: () => {}
		});
		await fireEvent.click(screen.getByRole('button', { name: 'Schüler vormerken' }));
		await fireEvent.input(screen.getByLabelText('Schüler suchen'), { target: { value: 'Ida' } });
		await fireEvent.input(screen.getByLabelText('Interne Notiz'), { target: { value: 'Referat' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Suchen' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Abbrechen' }));
		antworte(
			antwort([{ id: 's1', vorname: 'Ida', nachname: 'Imker', klasse: '07A', barcode_id: 'A-1' }])
		);
		await new Promise((weiter) => setTimeout(weiter));

		await fireEvent.click(screen.getByRole('button', { name: 'Schüler vormerken' }));
		const wert = (/** @type {string} */ name) =>
			/** @type {HTMLInputElement} */ (screen.getByLabelText(name)).value;
		expect([wert('Schüler suchen'), wert('Interne Notiz')]).toEqual(['', '']);
		expect(screen.queryByRole('button', { name: 'Auswählen' })).toBeNull();
	});

	it('schreibt das Datum der Vormerkung als TT.MM.JJJJ', () => {
		const screen = render(BuchakteVormerkungen, {
			vormerkungen: [VORMERKUNG],
			titel: { id: 't1' },
			ladeAlles: () => {}
		});
		expect(screen.getByText('Wartet seit: 20.09.2026')).toBeTruthy();
	});

	// Wie in der Leserakte: Eine abholbereite Vormerkung stand hier als „wartet seit".
	it('nennt bei einer abholbereiten Vormerkung die Abholfrist', () => {
		const screen = render(BuchakteVormerkungen, {
			vormerkungen: [
				{ ...VORMERKUNG, status: 'abholbereit', bereitgestellt_bis: '2026-09-27T16:00:00Z' }
			],
			titel: { id: 't1' },
			ladeAlles: () => {}
		});
		expect(screen.getByText('Abholbereit bis: 27.09.2026')).toBeTruthy();
		expect(screen.queryByText(/Wartet seit/)).toBeNull();
	});
});

// Ein zweiter Auftrag vor der Antwort schickte eine zweite Anfrage: Nach „Erfolgreich vorgemerkt"
// stand „Dieser Schüler hat den Titel bereits vorgemerkt", nach „Vormerkung gelöscht" stand
// „Vormerkung nicht gefunden", in Chromium, Firefox und WebKit.
describe('BuchakteVormerkungen: ein Auftrag zur Zeit', () => {
	const leereWarteschlange = () => new Promise((weiter) => setTimeout(weiter));

	it('schickt bei einem zweiten Klick auf „Auswählen" vor der Antwort keine zweite Vormerkung', async () => {
		/** @type {(antwort: any) => void} */
		let liefere = () => {};
		vi.mocked(apiFetch).mockImplementation(async () =>
			antwort([{ id: 's1', vorname: 'Ida', nachname: 'Imker', klasse: '07A', barcode_id: 'A-1' }])
		);
		vi.mocked(apiClient.post).mockImplementation(() => new Promise((fertig) => (liefere = fertig)));
		const screen = render(BuchakteVormerkungen, {
			vormerkungen: [],
			titel: { id: 't1' },
			ladeAlles: () => {}
		});
		await fireEvent.click(screen.getByRole('button', { name: 'Schüler vormerken' }));
		await fireEvent.input(screen.getByLabelText('Schüler suchen'), {
			target: { value: 'Ida' }
		});
		await fireEvent.click(screen.getByRole('button', { name: 'Suchen' }));
		const knopf = /** @type {HTMLButtonElement} */ (
			await screen.findByRole('button', { name: 'Auswählen' })
		);

		await fireEvent.click(knopf);
		await fireEvent.click(knopf);
		await leereWarteschlange();

		expect(apiClient.post, 'eine zweite Vormerkung vor der Antwort').toHaveBeenCalledTimes(1);
		expect(knopf.disabled, 'gesperrt, solange das Vormerken läuft').toBe(true);

		liefere(serverAntwort(503, { error: 'Datenbank nicht erreichbar' }));
		await waitFor(() => expect(knopf.disabled).toBe(false));
	});

	it('schickt bei einem zweiten Auftrag zum Löschen vor der Antwort keine zweite Anfrage', async () => {
		/** @type {(antwort: any) => void} */
		let liefere = () => {};
		vi.mocked(apiFetch).mockImplementation(() => new Promise((fertig) => (liefere = fertig)));
		const screen = render(BuchakteVormerkungen, {
			vormerkungen: [VORMERKUNG],
			titel: { id: 't1' },
			ladeAlles: () => {}
		});
		const knopf = /** @type {HTMLButtonElement} */ (
			screen.getByRole('button', { name: 'Vormerkung löschen' })
		);

		await fireEvent.click(knopf);
		await waitFor(() => expect(apiFetch).toHaveBeenCalledTimes(1));
		await fireEvent.click(knopf);
		await leereWarteschlange();

		expect(apiFetch, 'ein zweites DELETE vor der Antwort').toHaveBeenCalledTimes(1);
		expect(knopf.disabled, 'gesperrt, solange das Löschen läuft').toBe(true);

		liefere(serverAntwort(503, { error: 'Datenbank nicht erreichbar' }));
		await waitFor(() => expect(knopf.disabled).toBe(false));
	});
});

// Die Primärfarbe trägt, was man anklickt (Material 3, Buttons: „the label text color must always
// be recognizable from non-button text and elements“). Der Name hier ist kein Knopf.
describe('BuchakteVormerkungen: der Name', () => {
	it('steht in der Textfarbe, nicht in der Farbe eines Knopfes', () => {
		const screen = render(BuchakteVormerkungen, {
			vormerkungen: [VORMERKUNG],
			titel: { id: 't1' },
			ladeAlles: () => {}
		});
		const name = screen.getByText('Ida Imker');
		expect(name.closest('button')).toBeNull();
		expect(name.classList.contains('text-primary')).toBe(false);
		// Die Zelle erbt die Textfarbe von ui/Tabelle.
		expect(
			[...name.classList].filter((k) => /^text-(primary|on-|error|secondary|tertiary)/.test(k))
		).toEqual([]);
		expect(name.closest('table')?.classList.contains('text-on-surface')).toBe(true);
	});
});
