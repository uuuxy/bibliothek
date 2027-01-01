import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent, waitFor, within } from '@testing-library/svelte';
import AnliegenListe from './AnliegenListe.svelte';
import { apiClient, apiFetch, leseApiFehler } from '../../apiFetch.js';
import { authStore } from '../../stores/authStore.svelte.js';
import { bestaetigungStore } from '../../stores/bestaetigung.svelte.js';
import { uiStore } from '../../stores/uiStore.svelte.js';
import { appState } from '../../../inventur/lib/store.svelte.js';

vi.mock('../../apiFetch.js', () => ({
	apiFetch: vi.fn(),
	apiClient: { post: vi.fn() },
	registriereSitzungAbgelaufenHandler: vi.fn(),
	FRIST_MAILVERSAND_MS: 1000,
	leseApiFehler: vi.fn()
}));
vi.mock('../../stores/snackbars.svelte.js', () => ({
	snackbars: { addToast: vi.fn(), ausweichen: new Map() }
}));
/** Was die Liste auf ein Signal hin tut. @type {Record<string, () => unknown>} */
let bei = {};
vi.mock('../../liveEvents.js', () => ({
	abonniereNeuladen: (/** @type {string} */ name, /** @type {() => unknown} */ holeNeu) => {
		bei[name] = holeNeu;
		return () => delete bei[name];
	}
}));

// Ein gesuchtes Buch steht unter „Meldungen“ zwischen den Meldungen der Lehrkräfte. Name und Titel
// führen zur Akte; „Abhaken“ fragt im Fenster nach dem Ausgang, denn es geht nur mit Rückgabe oder
// Verlust (GesuchtAbhaken.svelte, internal/repository/ausleihe_gesucht.go).
const gesucht = {
	id: 'g',
	art: 'gesucht',
	titel_text: 'Andorra',
	titel_id: 't1',
	klasse: '08B',
	kommentar: 'Sagt, am 10.12. abgegeben',
	erstellt_am: '2026-12-15T09:00:00Z',
	leser_id: 'l1',
	leser_name: 'Ida Birke',
	leser_art: 'schueler',
	barcode_id: '4000000000108',
	exemplar_id: 'e1'
};
const meldung = {
	id: 'm',
	art: 'meldung',
	titel_text: 'Mathematik 8',
	klasse: '08A',
	von: 'Anna Beispiel',
	erstellt_am: '2026-12-11T08:00:00Z'
};
const wunsch = {
	id: 'w',
	art: 'wunsch',
	titel_text: 'Atlas',
	klasse: '05A',
	erstellt_am: '2026-09-01T08:00:00Z'
};

/** Jede Abfrage der Liste bekommt diese Antwort. @param {any[]} liste */
const antwortet = (liste) =>
	vi.mocked(apiFetch).mockResolvedValue(/** @type {any} */ ({ ok: true, json: async () => liste }));

/** @param {any[]} liste */
function lade(liste) {
	antwortet(liste);
	return render(AnliegenListe);
}

beforeEach(() => {
	bei = {};
	vi.mocked(apiFetch).mockReset();
	vi.mocked(apiClient.post).mockReset();
	bestaetigungStore.antworten(null);
	authStore.currentUser = /** @type {any} */ ({ rolle: 'admin', permissions: ['*'] });
});

describe('AnliegenListe: gesuchte Bücher', () => {
	it('zeigt Klasse, Name, Exemplar und Grund bei den Meldungen', async () => {
		const screen = lade([wunsch, meldung, gesucht]);
		const zeile = /** @type {HTMLElement} */ (
			(await screen.findByRole('button', { name: 'Andorra' })).closest('li')
		);
		expect((zeile.textContent ?? '').replace(/\s+/g, ' ')).toContain(
			'Klasse 08B · Ida Birke · Exemplar 4000000000108 · laut Schüler zurückgegeben, gesucht seit 15.12.2026 · „Sagt, am 10.12. abgegeben“'
		);
		expect(within(zeile).getByText('Gesucht')).toBeTruthy();
		expect(
			screen.getByRole('checkbox', { name: 'Andorra, gesucht bei Ida Birke auswählen' })
		).toBeTruthy();
		const text = screen.container.textContent ?? '';
		expect(text.indexOf('Andorra'), 'nicht unter „Wünsche“').toBeLessThan(text.indexOf('Wünsche'));
		expect(text).toContain('Meldungen der Lehrkräfte aus „Mein Portal“ und gesuchte Bücher');
	});

	it('„Abhaken“ ist überall derselbe Knopf und öffnet am gesuchten Buch das Fenster mit dem Ausgang', async () => {
		const screen = lade([wunsch, meldung, gesucht]);
		await screen.findByRole('button', { name: 'Andorra' });
		const knoepfe = screen.getAllByRole('button', { name: 'Abhaken' });
		expect(knoepfe).toHaveLength(3);
		expect(new Set(knoepfe.map((k) => k.outerHTML)).size).toBe(1);

		await fireEvent.click(
			within(
				/** @type {HTMLElement} */ (screen.getByRole('button', { name: 'Andorra' }).closest('li'))
			).getByRole('button', { name: 'Abhaken' })
		);

		const fenster = screen.getByRole('dialog', { name: 'Gesuchtes Buch abhaken' });
		expect(fenster.textContent).toContain(
			'Andorra · Exemplar 4000000000108 · Klasse 08B · Ida Birke'
		);
		expect(screen.getAllByRole('dialog')).toHaveLength(1);
		await fireEvent.click(within(fenster).getByRole('button', { name: 'Abbrechen' }));
		expect(screen.queryByRole('dialog')).toBeNull();
	});

	it('nach „Zurückbuchen“ geht die Zeile, und der Fokus steht am Anfang des Inhalts', async () => {
		const anfang = document.createElement('main');
		anfang.id = 'hauptinhalt';
		anfang.tabIndex = -1;
		document.body.append(anfang);
		const screen = lade([gesucht]);
		await fireEvent.click(await screen.findByRole('button', { name: 'Abhaken' }));
		vi.mocked(apiClient.post).mockResolvedValue(
			/** @type {any} */ ({
				ok: true,
				json: async () => ({ type: 'rueckgabe', book: { titel: 'Andorra' } })
			})
		);

		await fireEvent.click(screen.getByRole('button', { name: 'Zurückbuchen' }));

		await waitFor(() => expect(screen.getByText('Keine offenen Meldungen')).toBeTruthy());
		expect(screen.queryByRole('dialog')).toBeNull();
		await waitFor(() => expect(document.activeElement).toBe(anfang));
		anfang.remove();
	});

	// Die Türen dahinter haben eigene Rechte (GesuchtAbhaken), nicht das der Meldungen.
	it('zeigt „Abhaken“ am gesuchten Buch auch ohne das Recht für die Meldungen', async () => {
		authStore.currentUser = /** @type {any} */ ({
			rolle: 'helfer',
			permissions: ['view_students', 'perform_actions']
		});
		const screen = lade([meldung, gesucht]);
		await screen.findByText('Andorra');
		expect(screen.getAllByRole('button', { name: 'Abhaken' })).toHaveLength(1);
	});

	it('nennt beim Kollegium den Ausleiher', async () => {
		const screen = lade([{ ...gesucht, klasse: '', leser_art: 'lehrkraft' }]);
		const zeile = (await screen.findByRole('button', { name: 'Andorra' })).closest('li');
		expect(zeile?.textContent ?? '').toContain('laut Ausleiher zurückgegeben');
	});

	it('öffnet mit dem Namen die Leserakte und mit dem Titel die Buchakte', async () => {
		const oeffne = vi.spyOn(uiStore, 'oeffneAkte').mockImplementation(() => {});
		const screen = lade([gesucht]);

		await fireEvent.click(await screen.findByRole('button', { name: 'Akte von Ida Birke öffnen' }));
		expect(oeffne).toHaveBeenCalledWith('l1', 'ausleihen');
		await fireEvent.click(screen.getByRole('button', { name: 'Andorra' }));
		expect(appState.activeBookId).toBe('t1');
		expect(uiStore.activeTab).toBe('book_detail');
	});
});

// Gescannt wird ein gesuchtes Buch auf dieser Seite (anfragenScan.js) oder an der Theke; beides meldet die
// Live-Leitung. Daneben schreibt vielleicht jemand eine Notiz an eine Lehrkraft.
describe('AnliegenListe: während sie offen steht', () => {
	const FELD = 'Notiz für die Mail an die Lehrkraft';
	/** Öffnet das Fenster am gesuchten Buch. @param {ReturnType<typeof lade>} screen */
	async function oeffneAusgang(screen) {
		const buch = (await screen.findByRole('button', { name: 'Andorra' })).closest('li');
		await fireEvent.click(
			within(/** @type {HTMLElement} */ (buch)).getByRole('button', { name: 'Abhaken' })
		);
	}
	/** Die nächste Abfrage wartet, bis der Test sie beantwortet. */
	function antwortWartet() {
		/** @type {(liste: any[]) => void} */
		let antworte = () => {};
		vi.mocked(apiFetch).mockImplementationOnce(
			() =>
				new Promise((fertig) => {
					antworte = (liste) => fertig(/** @type {any} */ ({ ok: true, json: async () => liste }));
				})
		);
		return (/** @type {any[]} */ liste) => antworte(liste);
	}
	/** Dasselbe für die Liste, die sich auf ein Signal hin neu holt. */
	function abrufWartet() {
		const antworte = antwortWartet();
		return { antworte, fertig: bei.action() };
	}

	it('nimmt ein gescanntes Buch heraus, und eine angefangene Notiz bleibt stehen', async () => {
		const screen = lade([meldung, gesucht]);
		await screen.findByRole('button', { name: 'Andorra' });
		await fireEvent.click(screen.getAllByRole('button', { name: 'Abhaken' })[0]);
		const feld = /** @type {HTMLInputElement} */ (screen.getByLabelText(FELD));
		await fireEvent.input(feld, { target: { value: 'kommt im Januar' } });

		const abruf = abrufWartet();
		await Promise.resolve();
		expect(screen.getByLabelText(FELD), 'kein Ladekreis statt der Liste').toBe(feld);
		abruf.antworte([meldung]);
		await abruf.fertig;

		await waitFor(() => expect(screen.queryByRole('button', { name: 'Andorra' })).toBeNull());
		expect(screen.getByLabelText(FELD)).toBe(feld);
		expect(feld.value).toBe('kommt im Januar');
		expect(uiStore.offeneAnliegen, 'die Zahl am Reiter').toBe(1);
	});

	it('das Fenster mit dem Ausgang bleibt stehen, wenn das Buch an einem anderen Platz zurückkommt', async () => {
		const screen = lade([meldung, gesucht]);
		await oeffneAusgang(screen);
		await fireEvent.click(screen.getByRole('radio', { name: 'Nicht gefunden, verloren' }));
		const grund = /** @type {HTMLInputElement} */ (screen.getByLabelText(/Grund/));
		await fireEvent.input(grund, { target: { value: 'Nirgends zu finden' } });

		const abruf = abrufWartet();
		abruf.antworte([meldung]);
		await abruf.fertig;

		await waitFor(() => expect(screen.queryByRole('button', { name: 'Andorra' })).toBeNull());
		expect(screen.getByLabelText(/Grund/)).toBe(grund);
		expect(grund.value).toBe('Nirgends zu finden');
	});

	// Die Liste holt sich alle 30 Sekunden und nach jedem Scan neu. Hinge das Fenster an der neuen Zeile,
	// käme der Vorschlag noch einmal und verdrängte den Betrag: Aus 0 € würde eine Forderung.
	it('ein Auffrischen der Liste lässt den eingetragenen Ersatzbetrag stehen', async () => {
		const screen = lade([gesucht]);
		await fireEvent.click(await screen.findByRole('button', { name: 'Abhaken' }));
		await fireEvent.click(screen.getByRole('radio', { name: 'Nicht gefunden, verloren' }));
		const melden = screen.getByRole('button', { name: 'Verloren melden' });
		await waitFor(() => expect(melden.hasAttribute('disabled')).toBe(false));
		const betrag = /** @type {HTMLInputElement} */ (screen.getByLabelText(/Ersatzbetrag/));
		await fireEvent.input(betrag, { target: { value: '5' } });

		vi.mocked(apiFetch).mockClear();
		await bei.action();
		await new Promise((fertig) => setTimeout(fertig));

		expect(vi.mocked(apiFetch).mock.calls.map(([url]) => url)).toEqual(['/api/anliegen/offen']);
		expect(betrag.value).toBe('5');
	});

	// Die Live-Leitung kann stehen: Dann zeigt die Liste das Buch noch, das schon der Nächste hat.
	it('„Zurückbuchen“ fragt erst nach der Zeile: Ist sie erledigt, bucht es nichts, und sie geht', async () => {
		const screen = lade([meldung, gesucht]);
		await oeffneAusgang(screen);
		antwortet([meldung]);

		await fireEvent.click(screen.getByRole('button', { name: 'Zurückbuchen' }));

		await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
		expect(apiClient.post).not.toHaveBeenCalled();
		expect(screen.queryByRole('button', { name: 'Andorra' })).toBeNull();
	});

	// Die neue Ausleihe meldet die Live-Leitung, und die Liste holt sich gerade neu.
	it('„Zurückbuchen“ hört auf die Antwort zu seiner Frage, nicht auf die Liste von vorher', async () => {
		const screen = lade([meldung, gesucht]);
		await oeffneAusgang(screen);
		const frage = antwortWartet();
		await fireEvent.click(screen.getByRole('button', { name: 'Zurückbuchen' }));
		const abruf = abrufWartet();

		frage([meldung]);

		await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
		expect(apiClient.post).not.toHaveBeenCalled();
		abruf.antworte([meldung]);
		await abruf.fertig;
	});

	it('„Zurückbuchen“ bucht nichts, wenn die Frage nach der Zeile scheitert, und nennt den Grund', async () => {
		const screen = lade([meldung, gesucht]);
		await oeffneAusgang(screen);
		vi.mocked(apiFetch).mockResolvedValue(/** @type {any} */ ({ ok: false, status: 500 }));
		vi.mocked(leseApiFehler).mockResolvedValue('Fehler beim Laden der Meldungen');

		await fireEvent.click(screen.getByRole('button', { name: 'Zurückbuchen' }));

		await waitFor(() => expect(bestaetigungStore.anfrage?.titel).toBe('Nicht zurückgebucht'));
		expect(bestaetigungStore.anfrage?.text).toBe('Fehler beim Laden der Meldungen');
		expect(apiClient.post).not.toHaveBeenCalled();
		expect(screen.getByRole('dialog', { name: 'Gesuchtes Buch abhaken' })).toBeTruthy();
	});

	it('ein Abruf von vorher bringt die abgehakte Zeile nicht zurück', async () => {
		const screen = lade([meldung, gesucht]);
		await fireEvent.click((await screen.findAllByRole('button', { name: 'Abhaken' }))[0]);

		const abruf = abrufWartet();
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({ ok: true, json: async () => ({ mail: 'versendet', anzahl: 1 }) })
		);
		await fireEvent.click(screen.getByRole('button', { name: 'Erledigt & Mail senden' }));
		await waitFor(() => expect(screen.queryByText('Mathematik 8')).toBeNull());

		abruf.antworte([meldung, gesucht]);
		await abruf.fertig;
		await Promise.resolve();
		expect(screen.queryByText('Mathematik 8')).toBeNull();
		expect(screen.getByRole('button', { name: 'Andorra' })).toBeTruthy();
	});
});
