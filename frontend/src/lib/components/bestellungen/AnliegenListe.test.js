import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, fireEvent, waitFor, within } from '@testing-library/svelte';
import AnliegenListe from './AnliegenListe.svelte';
import { apiFetch } from '../../apiFetch.js';
import { authStore } from '../../stores/authStore.svelte.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { FENSTER_BLOCKIERT } from '../../utils/listenDruck.js';

vi.mock('../../apiFetch.js', () => ({
	apiFetch: vi.fn(),
	registriereSitzungAbgelaufenHandler: vi.fn(),
	FRIST_MAILVERSAND_MS: 1000,
	leseApiFehler: vi.fn(async (/** @type {any} */ res) => JSON.parse(await res.text()).error)
}));
// Die Zettel-Leiste meldet sich bei den Meldungen an, damit sie ihr ausweichen (ui/AuswahlLeiste).
vi.mock('../../stores/snackbars.svelte.js', () => ({
	snackbars: { addToast: vi.fn(), ausweichen: new Map() }
}));

// „Keine offenen Meldungen" ist eine Aussage über die Arbeit der Bibliothek: nichts zu tun.
// Bis zum 12.09.2026 stand derselbe Satz da, wenn der Abruf gescheitert war
// (`anliegen = res.ok ? await res.json() : []`) — die Wünsche und Meldungen des
// Kollegiums blieben dann liegen, ohne dass jemand davon wusste (Register,
// Bestands-Durchgang 10.09.2026).

// Die Knöpfe stehen nur mit dem Recht handle_reports da (wie die Tür es verlangt).
beforeEach(() => {
	authStore.currentUser = /** @type {any} */ ({ rolle: 'admin', permissions: ['*'] });
});

describe('AnliegenListe', () => {
	beforeEach(() => {
		vi.mocked(apiFetch).mockReset();
	});

	it('unterscheidet „nichts zu tun“ von „nicht geladen“', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({
				ok: false,
				status: 503,
				text: async () => JSON.stringify({ error: 'Datenbank nicht erreichbar' })
			})
		);
		const { findByText, queryByText } = render(AnliegenListe);

		expect(await findByText('Datenbank nicht erreichbar')).toBeTruthy();
		expect(queryByText('Keine offenen Meldungen')).toBeNull();
	});

	it('leer bleibt leer', async () => {
		vi.mocked(apiFetch).mockResolvedValue(/** @type {any} */ ({ ok: true, json: async () => [] }));
		const { findByText } = render(AnliegenListe);
		expect(await findByText('Keine offenen Meldungen')).toBeTruthy();
	});

	// Ein Wunsch wartet auf die nächste Bestellung, ein Problem soll am selben Tag erledigt
	// werden. In einer Liste nach Alter stünde die Meldung von heute unter den Wünschen.
	it('stellt die Meldungen über die Wünsche, auch wenn der Wunsch älter ist', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({
				ok: true,
				json: async () => [
					{
						id: 'w',
						art: 'wunsch',
						titel_text: 'Alter Wunsch',
						klasse: '7A',
						erstellt_am: '2026-09-01T08:00:00Z'
					},
					{
						id: 'm',
						art: 'meldung',
						titel_text: 'Neue Meldung',
						klasse: '8G3',
						erstellt_am: '2026-10-05T08:00:00Z'
					}
				]
			})
		);
		const { findByRole, getAllByRole, container } = render(AnliegenListe);

		// Die Meldungen stehen ohne Zwischenüberschrift unter der Überschrift der Seite: Eine
		// zweite Zeile „Meldungen" stünde direkt unter der ersten.
		await findByRole('heading', { name: 'Wünsche' });
		expect(getAllByRole('heading', { level: 2 }).map((h) => h.textContent?.trim())).toEqual([
			'Meldungen'
		]);
		expect(getAllByRole('heading', { level: 3 }).map((h) => h.textContent?.trim())).toEqual([
			'Wünsche'
		]);
		const text = container.textContent ?? '';
		expect(text.indexOf('Neue Meldung')).toBeLessThan(text.indexOf('Alter Wunsch'));
	});

	it('zeigt einen Abschnitt nur, wenn er Einträge hat', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({
				ok: true,
				json: async () => [
					{
						id: 'w',
						art: 'wunsch',
						titel_text: 'Ein Wunsch',
						klasse: '7A',
						erstellt_am: '2026-09-01T08:00:00Z'
					}
				]
			})
		);
		const { findByRole, container } = render(AnliegenListe);

		await findByRole('heading', { name: 'Wünsche' });
		expect(container.querySelectorAll('section')).toHaveLength(1);
	});
});

// Die Tür verlangt handle_reports, nicht „Klassensätze bereitstellen“: Ohne das Recht lehnte sie das
// Abhaken mit 403 ab, und der Knopf steht nicht da; mit ihm steht er da, auch ohne bestellen zu dürfen.
describe('AnliegenListe: Recht zum Erledigen', () => {
	it.each([
		[['view_orders'], false],
		[['view_orders', 'create_orders', 'handle_requests'], false],
		[['view_orders', 'handle_reports'], true]
	])('mit %j steht „Abhaken“ da: %s', async (permissions, da) => {
		authStore.currentUser = /** @type {any} */ ({ rolle: 'mitarbeiter', permissions });
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({
				ok: true,
				json: async () => [
					{
						id: 'm',
						art: 'meldung',
						titel_text: 'Neue Meldung',
						klasse: '8G3',
						erstellt_am: '2026-10-05T08:00:00Z'
					}
				]
			})
		);
		const { findByText, queryByRole } = render(AnliegenListe);
		expect(await findByText('Neue Meldung')).toBeTruthy();
		expect(queryByRole('button', { name: 'Abhaken' }) !== null).toBe(da);
	});
});

// Die Bibliothek sucht das Buch. Eine Meldung am Treffer trägt es, eine ohne Buch nicht.
describe('AnliegenListe: das Buch der Meldung', () => {
	/** @param {Record<string, any>[]} zeilen */
	async function liste(...zeilen) {
		authStore.currentUser = /** @type {any} */ ({ rolle: 'admin', permissions: ['*'] });
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({
				ok: true,
				json: async () =>
					zeilen.map((z, i) => ({
						id: `m${i}`,
						art: 'meldung',
						titel_text: 'Markl Biologie 2',
						klasse: '8G3',
						von: 'A. Beispiel',
						erstellt_am: '2026-12-01T08:00:00Z',
						...z
					}))
			})
		);
		const s = render(AnliegenListe);
		return await s.findAllByRole('listitem');
	}

	it('zeigt am Buch das Cover, ohne Buch das Symbol', async () => {
		const [mit, ohne] = await liste(
			{ titel_id: 't1', isbn: '9783120000001', cover_url: 'https://c.invalid/m.jpg' },
			{ titel_text: 'Beamer in Raum 12' }
		);
		expect(
			within(mit).getByRole('button', { name: 'Cover von Markl Biologie 2 anzeigen' })
		).toBeTruthy();
		expect(mit.querySelector('img')?.getAttribute('src')).toContain('isbn=9783120000001');
		expect(within(ohne).queryByRole('button', { name: /^Cover von/ })).toBeNull();
		expect(ohne.querySelector('[data-icon="menu_book"]')).not.toBeNull();
	});

	// Ein Buch ohne Cover ist ein Buch: der Anfangsbuchstabe, nicht das Symbol.
	it('zeigt am Buch ohne Cover den Platzhalter', async () => {
		const [zeile] = await liste({ titel_id: 't1' });
		expect(
			within(zeile)
				.getByRole('button', { name: /^Cover von/ })
				.textContent?.trim()
		).toBe('M');
		expect(zeile.querySelector('[data-icon="menu_book"]')).toBeNull();
	});

	it('nennt Klasse, Person, Tag und was nicht stimmt', async () => {
		const [zeile] = await liste({ kommentar: 'falsche Auflage' });
		expect(zeile.textContent?.replace(/\s+/g, ' ')).toContain(
			'Klasse 8G3 · A. Beispiel · 01.12.2026 · „falsche Auflage“'
		);
	});

	// Die Klasse ist am Formular freiwillig.
	it('lässt die Klasse weg, wenn keine angegeben ist', async () => {
		const [zeile] = await liste({ klasse: '' });
		expect(zeile.textContent).not.toContain('Klasse');
		expect(zeile.textContent).toContain('A. Beispiel');
	});
});

// Beim Abhaken schreibt die Bibliothek der Lehrkraft eine Notiz (NotizZeile); sie geht mit der Mail
// hinaus. Die Zeile steht unter der Meldung, zu der sie gehört.
describe('AnliegenListe: Abhaken mit Notiz', () => {
	const ZEILEN = ['Markl Biologie 2', 'Natura 7'].map((titel_text, i) => ({
		id: `m${i}`,
		art: 'meldung',
		titel_text,
		klasse: '8G3',
		erstellt_am: '2026-12-01T08:00:00Z'
	}));
	/** @type {(wert: any) => void} */
	let antworte = () => {};

	async function liste() {
		authStore.currentUser = /** @type {any} */ ({ rolle: 'admin', permissions: ['*'] });
		vi.mocked(apiFetch).mockReset();
		vi.mocked(apiFetch).mockImplementation(
			/** @type {any} */ (
				(/** @type {string} */ url) =>
					String(url).endsWith('/erledigen')
						? new Promise((fertig) => (antworte = fertig))
						: Promise.resolve({ ok: true, status: 200, json: async () => ZEILEN })
			)
		);
		const s = render(AnliegenListe);
		const [erste] = await s.findAllByRole('button', { name: 'Abhaken' });
		await fireEvent.click(erste);
		return s;
	}
	const FELD = 'Notiz für die Mail an die Lehrkraft';

	it('schickt die Notiz mit, zeigt währenddessen den Ladekreis und nimmt die Zeile heraus', async () => {
		const s = await liste();
		await fireEvent.input(s.getByLabelText(FELD), { target: { value: 'kommt im Januar' } });
		const senden = s.getByRole('button', { name: 'Erledigt & Mail senden' });
		await fireEvent.click(senden);

		const ruf = vi.mocked(apiFetch).mock.calls.find(([url]) => String(url).endsWith('/erledigen'));
		expect(ruf?.[0]).toBe('/api/anliegen/m0/erledigen');
		expect(JSON.parse(/** @type {any} */ (ruf?.[1]).body)).toEqual({ notiz: 'kommt im Januar' });
		expect(senden.textContent).not.toContain('Erledigt');
		expect(/** @type {HTMLButtonElement} */ (senden).disabled).toBe(true);

		antworte({ ok: true, status: 200, json: async () => ({ mail: 'versendet' }) });
		await waitFor(() => expect(s.queryByText('Markl Biologie 2')).toBeNull());
		expect(s.getByText('Natura 7')).toBeTruthy();
	});

	// Während die eine Meldung hinausgeht, kann die nächste schon geöffnet sein: Ihr Knopf wartet,
	// zeigt aber keinen Ladekreis, und „Abbrechen" ist nie gesperrt.
	it('sperrt an der nächsten Zeile das Senden, nicht das Abbrechen', async () => {
		const s = await liste();
		await fireEvent.click(s.getByRole('button', { name: 'Erledigt & Mail senden' }));
		await fireEvent.click(s.getByRole('button', { name: 'Abhaken' }));

		const senden = /** @type {HTMLButtonElement} */ (
			s.getByRole('button', { name: 'Erledigt & Mail senden' })
		);
		expect(senden.disabled).toBe(true);
		await fireEvent.click(s.getByRole('button', { name: 'Abbrechen' }));
		expect(s.queryByLabelText(FELD)).toBeNull();
	});

	it('beginnt jede Zeile mit leerer Notiz und lässt höchstens 500 Zeichen zu', async () => {
		const s = await liste();
		const feld = /** @type {HTMLInputElement} */ (s.getByLabelText(FELD));
		expect(feld.maxLength).toBe(500);
		expect(feld.placeholder).toBe(FELD);
		await fireEvent.input(feld, { target: { value: 'für die erste' } });
		await fireEvent.click(s.getByRole('button', { name: 'Abbrechen' }));
		const knoepfe = s.getAllByRole('button', { name: 'Abhaken' });
		await fireEvent.click(knoepfe[1]);
		expect(/** @type {HTMLInputElement} */ (s.getByLabelText(FELD)).value).toBe('');
	});
});

// Die Bücherei arbeitet die Liste auf Papier ab: auf dem Blatt dieselben Einträge in derselben
// Reihenfolge wie auf dem Bildschirm.
describe('AnliegenListe: Liste drucken', () => {
	const MELDUNG = {
		id: 'm',
		art: 'meldung',
		titel_text: 'Neue Meldung',
		klasse: '8G3',
		erstellt_am: '2026-10-05T08:00:00Z'
	};
	const WUNSCH = {
		id: 'w',
		art: 'wunsch',
		titel_text: 'Alter Wunsch',
		klasse: '7A',
		erstellt_am: '2026-09-01T08:00:00Z'
	};

	/** @param {any[]} liste */
	function zeige(liste) {
		vi.mocked(apiFetch).mockReset();
		vi.mocked(snackbars.addToast).mockReset();
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({ ok: true, json: async () => liste })
		);
		return render(AnliegenListe);
	}

	afterEach(() => {
		vi.restoreAllMocks();
	});

	function druckFenster() {
		const fenster = {
			document: { open: vi.fn(), write: vi.fn(), close: vi.fn() },
			focus: vi.fn(),
			print: vi.fn()
		};
		vi.spyOn(window, 'open').mockReturnValue(/** @type {any} */ (fenster));
		return fenster;
	}

	it('druckt die Meldungen und darunter die Wünsche', async () => {
		const fenster = druckFenster();
		const s = zeige([WUNSCH, MELDUNG]);
		await s.findByText('Neue Meldung');

		await fireEvent.click(s.getByRole('button', { name: 'Liste drucken' }));

		const html = fenster.document.write.mock.calls[0][0];
		expect(html).toContain('<h1>Meldungen der Lehrkräfte</h1>');
		expect(html.indexOf('Neue Meldung')).toBeLessThan(html.indexOf('Wünsche'));
		expect(html.indexOf('Wünsche')).toBeLessThan(html.indexOf('Alter Wunsch'));
		expect(fenster.print).toHaveBeenCalledTimes(1);
	});

	it('druckt die Zettel in der Reihenfolge des Bildschirms, nicht in der des Servers', async () => {
		const fenster = druckFenster();
		const s = zeige([WUNSCH, MELDUNG]);
		await s.findByText('Neue Meldung');

		const kaestchen = (/** @type {string} */ name) => s.getByRole('checkbox', { name });
		await fireEvent.click(kaestchen('Alter Wunsch für Klasse 7A auswählen'));
		await fireEvent.click(kaestchen('Neue Meldung für Klasse 8G3 auswählen'));
		await fireEvent.click(s.getByRole('button', { name: 'Zettel drucken' }));

		const html = fenster.document.write.mock.calls[0][0];
		expect(html.indexOf('Neue Meldung')).toBeGreaterThan(-1);
		expect(html.indexOf('Neue Meldung')).toBeLessThan(html.indexOf('Alter Wunsch'));
	});

	it('sperrt „Liste drucken“, wenn nichts offen ist', async () => {
		const s = zeige([]);
		await s.findByText('Keine offenen Meldungen');
		expect(s.getByRole('button', { name: 'Liste drucken' })).toHaveProperty('disabled', true);
	});

	it('meldet, wenn der Browser das Druckfenster nicht öffnet', async () => {
		vi.spyOn(window, 'open').mockReturnValue(null);
		const s = zeige([MELDUNG]);
		await s.findByText('Neue Meldung');

		await fireEvent.click(s.getByRole('button', { name: 'Liste drucken' }));

		expect(snackbars.addToast).toHaveBeenCalledWith(FENSTER_BLOCKIERT, 'warning');
	});
});
