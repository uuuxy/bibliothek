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

// Der Reiter hält zwei Abläufe: einen Schüler vormerken und eine Reservierung löschen. Beide
// stehen hier, damit eine Umstellung der Oberfläche keinen von ihnen still bricht.
describe('BuchakteVormerkungen', () => {
	it('merkt einen gesuchten Schüler vor und lädt die Akte neu', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			antwort([{ id: 's1', vorname: 'Ida', nachname: 'Imker', klasse: '07A', barcode_id: 'A-1' }])
		);
		vi.mocked(apiClient.post).mockResolvedValue(antwort({}));
		const ladeAlles = vi.fn();
		const screen = render(BuchakteVormerkungen, {
			vormerkungen: [],
			titel: { id: 't1' },
			ladeAlles
		});

		await fireEvent.click(screen.getByRole('button', { name: 'Für Schüler reservieren' }));
		await fireEvent.input(screen.getByLabelText('Schüler suchen'), {
			target: { value: 'Ida' }
		});
		await fireEvent.input(screen.getByLabelText('Interne Notiz'), { target: { value: 'eilt' } });
		await fireEvent.click(await screen.findByRole('button', { name: 'Auswählen' }));

		await waitFor(() => expect(ladeAlles).toHaveBeenCalledExactlyOnceWith('t1'));
		expect(apiClient.post).toHaveBeenCalledWith('/api/vormerkungen', {
			titel_id: 't1',
			schueler_id: 's1',
			notiz: 'eilt'
		});
		expect(snackbars.toasts.map((t) => t.message)).toContain('Erfolgreich reserviert');
		expect(screen.queryByRole('dialog')).toBeNull();
	});

	// Der Satz des Servers steht im Fenster; mit der nächsten Suche meint er niemanden mehr. Die Akte
	// lädt erst beim Schließen neu: Vielleicht steht die Reservierung schon, und ihr fehlt die Zeile.
	it('nennt den Grund, wenn der Server ablehnt, und lädt beim Schließen neu', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			antwort([{ id: 's1', vorname: 'Ida', nachname: 'Imker', klasse: '07A', barcode_id: 'A-1' }])
		);
		const grund = 'Dieser Schüler hat den Titel bereits reserviert';
		vi.mocked(apiClient.post).mockResolvedValue(serverAntwort(409, { error: grund }));
		const ladeAlles = vi.fn();
		const screen = render(BuchakteVormerkungen, {
			vormerkungen: [VORMERKUNG],
			titel: { id: 't1' },
			ladeAlles
		});

		await fireEvent.click(screen.getByRole('button', { name: 'Für Schüler reservieren' }));
		await fireEvent.input(screen.getByLabelText('Schüler suchen'), {
			target: { value: 'Ida' }
		});
		await fireEvent.click(await screen.findByRole('button', { name: 'Auswählen' }));

		const fenster = screen.getByRole('dialog', { name: 'Für Schüler reservieren' });
		expect((await within(fenster).findByRole('alert')).textContent).toBe(grund);
		expect(snackbars.toasts).toEqual([]);
		expect(ladeAlles).not.toHaveBeenCalled();

		// Auch der nächste Versuch beginnt ohne den Satz des letzten.
		vi.mocked(apiClient.post).mockReturnValueOnce(new Promise(() => {}));
		await fireEvent.click(screen.getByRole('button', { name: 'Auswählen' }));
		expect(within(fenster).queryByRole('alert')).toBeNull();

		await fireEvent.input(screen.getByLabelText('Schüler suchen'), { target: { value: 'Jan' } });
		expect(within(fenster).queryByRole('alert')).toBeNull();

		await fireEvent.click(screen.getByRole('button', { name: 'Abbrechen' }));
		expect(ladeAlles).toHaveBeenCalledExactlyOnceWith('t1');
	});

	it('lädt nichts neu, wenn jemand nur hineinsieht', async () => {
		const ladeAlles = vi.fn();
		const screen = render(BuchakteVormerkungen, {
			vormerkungen: [],
			titel: { id: 't1' },
			ladeAlles
		});
		await fireEvent.click(screen.getByRole('button', { name: 'Für Schüler reservieren' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Abbrechen' }));
		expect(screen.queryByRole('dialog')).toBeNull();
		expect(ladeAlles).not.toHaveBeenCalled();
	});

	// „Abbrechen“ ist auch beim Speichern nicht gesperrt; was danach ankommt, sagt die Meldung unten.
	it('meldet eine Ablehnung nach „Abbrechen“ unten auf der Seite', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			antwort([{ id: 's1', vorname: 'Ida', nachname: 'Imker', klasse: '07A', barcode_id: 'A-1' }])
		);
		/** @type {(antwort: any) => void} */
		let antworte = () => {};
		vi.mocked(apiClient.post).mockReturnValue(new Promise((ja) => (antworte = ja)));
		const screen = render(BuchakteVormerkungen, {
			vormerkungen: [],
			titel: { id: 't1' },
			ladeAlles: vi.fn()
		});
		await fireEvent.click(screen.getByRole('button', { name: 'Für Schüler reservieren' }));
		await fireEvent.input(screen.getByLabelText('Schüler suchen'), { target: { value: 'Ida' } });
		await fireEvent.click(await screen.findByRole('button', { name: 'Auswählen' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Abbrechen' }));
		expect(screen.queryByRole('dialog')).toBeNull();

		antworte(serverAntwort(409, { error: 'bereits reserviert' }));
		await waitFor(() =>
			expect(snackbars.toasts.map((t) => t.message)).toEqual(['bereits reserviert'])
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
		expect(screen.getByRole('button', { name: 'Für Schüler reservieren' })).toBeTruthy();
	});

	it('löscht eine Vormerkung nach der Rückfrage', async () => {
		vi.mocked(apiFetch).mockResolvedValue(antwort({}));
		const screen = render(BuchakteVormerkungen, {
			vormerkungen: [VORMERKUNG],
			titel: { id: 't1' },
			ladeAlles: () => {}
		});

		await fireEvent.click(screen.getByRole('button', { name: 'Reservierung löschen' }));

		await waitFor(() =>
			expect(apiFetch).toHaveBeenCalledWith('/api/vormerkungen/v1', { method: 'DELETE' })
		);
		expect(loeschenBestaetigen).toHaveBeenCalledWith('Reservierung löschen?');
		expect(await screen.findByText('Keine Reservierungen von Schülern')).toBeTruthy();
	});

	// Jede Vormerkung hält ein Exemplar fest, im Abholfach oder im Regal: Der Nächste rückt nach, oder
	// im Regal ist wieder eins mehr frei.
	it.each(['Mia Moor', 'Tom Tal'])('lädt die Akte nach dem Löschen neu: %s', async (name) => {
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
		const zeile = /** @type {HTMLElement} */ (screen.getByText(name).closest('tr'));
		await fireEvent.click(within(zeile).getByRole('button', { name: 'Reservierung löschen' }));

		await waitFor(() => expect(ladeAlles).toHaveBeenCalledExactlyOnceWith('t1'));
		expect(screen.queryByText(name)).toBeNull();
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

		await fireEvent.click(screen.getByRole('button', { name: 'Für Schüler reservieren' }));
		await fireEvent.input(screen.getByLabelText('Schüler suchen'), {
			target: { value: 'Ida' }
		});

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

		await fireEvent.click(screen.getByRole('button', { name: 'Für Schüler reservieren' }));
		await tippe('Ida');
		expect(nichts()).toBeNull();
		expect(await screen.findByText('Keine Schüler gefunden')).toBeTruthy();
		await tippe('Ida Imker');
		expect(nichts()).toBeNull();
	});

	// Wer weitertippt, sucht neu, während die erste Suche noch läuft: Nur die jüngste schreibt.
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
		await fireEvent.click(screen.getByRole('button', { name: 'Für Schüler reservieren' }));
		const feld = screen.getByLabelText('Schüler suchen');
		for (const wort of ['Meier', 'Schulz']) {
			await fireEvent.input(feld, { target: { value: wort } });
			await waitFor(() => expect(offen[wort]).toBeTruthy());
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
		await fireEvent.click(screen.getByRole('button', { name: 'Für Schüler reservieren' }));
		const feld = screen.getByLabelText('Schüler suchen');
		const sucheIda = async () => {
			vi.mocked(apiFetch).mockClear();
			await fireEvent.input(feld, { target: { value: 'Ida' } });
			await waitFor(() => expect(apiFetch).toHaveBeenCalledTimes(1));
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
		await fireEvent.click(screen.getByRole('button', { name: 'Für Schüler reservieren' }));
		await fireEvent.input(screen.getByLabelText('Schüler suchen'), { target: { value: 'Ida' } });
		await fireEvent.input(screen.getByLabelText('Interne Notiz'), { target: { value: 'Referat' } });
		await waitFor(() => expect(apiFetch).toHaveBeenCalledTimes(1));
		await fireEvent.click(screen.getByRole('button', { name: 'Abbrechen' }));
		antworte(
			antwort([{ id: 's1', vorname: 'Ida', nachname: 'Imker', klasse: '07A', barcode_id: 'A-1' }])
		);
		await new Promise((weiter) => setTimeout(weiter));

		await fireEvent.click(screen.getByRole('button', { name: 'Für Schüler reservieren' }));
		const wert = (/** @type {string} */ name) =>
			/** @type {HTMLInputElement} */ (screen.getByLabelText(name)).value;
		expect([wert('Schüler suchen'), wert('Interne Notiz')]).toEqual(['', '']);
		expect(screen.queryByRole('button', { name: 'Auswählen' })).toBeNull();
	});

	/** @param {number} anzahl */
	const kinder = (anzahl) =>
		Array.from({ length: anzahl }, (_, i) => ({
			id: `s${i}`,
			vorname: 'Ida',
			nachname: `Imker${i}`,
			klasse: '07A',
			barcode_id: `A-${i}`
		}));

	// Der Server kappt diese Suche nicht. Ohne die Zahl sähe es aus, als gäbe es das elfte Kind nicht.
	it.each([
		[10, null],
		[12, 'Schüler · 10 von 12']
	])('zeigt bei %i Treffern zehn und sagt, wenn es mehr sind', async (anzahl, satz) => {
		vi.mocked(apiFetch).mockResolvedValue(antwort(kinder(anzahl)));
		const screen = render(BuchakteVormerkungen, {
			vormerkungen: [],
			titel: { id: 't1' },
			ladeAlles: () => {}
		});
		await fireEvent.click(screen.getByRole('button', { name: 'Für Schüler reservieren' }));
		await fireEvent.input(screen.getByLabelText('Schüler suchen'), { target: { value: 'Ida' } });

		expect(await screen.findAllByRole('button', { name: 'Auswählen' })).toHaveLength(10);
		expect(screen.queryByText(/Schüler ·/)?.textContent?.trim() ?? null).toBe(satz);
	});

	// Gedrückt auf das eine Kind, losgelassen nach dem Tausch der Liste: Bliebe der Knopf stehen und
	// gehörte jetzt dem nächsten Kind, wäre für das falsche reserviert.
	it('gibt den Knopf eines Kindes beim Weitertippen nicht an ein anderes weiter', async () => {
		const [ida, jan] = kinder(2);
		vi.mocked(apiFetch).mockResolvedValue(antwort([ida, jan]));
		const screen = render(BuchakteVormerkungen, {
			vormerkungen: [],
			titel: { id: 't1' },
			ladeAlles: () => {}
		});
		await fireEvent.click(screen.getByRole('button', { name: 'Für Schüler reservieren' }));
		const feld = screen.getByLabelText('Schüler suchen');
		await fireEvent.input(feld, { target: { value: 'Im' } });
		const [vonIda, vonJan] = await screen.findAllByRole('button', { name: 'Auswählen' });

		vi.mocked(apiFetch).mockResolvedValue(antwort([jan]));
		await fireEvent.input(feld, { target: { value: 'Imker1' } });
		await waitFor(() => expect(vonIda.isConnected).toBe(false));
		expect(screen.getByRole('button', { name: 'Auswählen' })).toBe(vonJan);
	});

	it('fragt nicht mehr, wenn der Reiter vor dem Ende der Wartezeit zugeht', async () => {
		const screen = render(BuchakteVormerkungen, {
			vormerkungen: [],
			titel: { id: 't1' },
			ladeAlles: () => {}
		});
		await fireEvent.click(screen.getByRole('button', { name: 'Für Schüler reservieren' }));
		await fireEvent.input(screen.getByLabelText('Schüler suchen'), { target: { value: 'Ida' } });
		screen.unmount();
		await new Promise((weiter) => setTimeout(weiter, 300));
		expect(apiFetch).not.toHaveBeenCalled();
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

// Ein zweiter Auftrag vor der Antwort schickte eine zweite Anfrage: Nach „Erfolgreich reserviert"
// stand „Dieser Schüler hat den Titel bereits reserviert", nach „Reservierung gelöscht" stand
// „Reservierung nicht gefunden", in Chromium, Firefox und WebKit.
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
		await fireEvent.click(screen.getByRole('button', { name: 'Für Schüler reservieren' }));
		await fireEvent.input(screen.getByLabelText('Schüler suchen'), {
			target: { value: 'Ida' }
		});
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
			screen.getByRole('button', { name: 'Reservierung löschen' })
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
