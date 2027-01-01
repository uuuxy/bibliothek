import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, fireEvent, waitFor, within } from '@testing-library/svelte';
import AnliegenListe from './AnliegenListe.svelte';
import { apiFetch } from '../../apiFetch.js';
import { authStore } from '../../stores/authStore.svelte.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { bestaetigungStore } from '../../stores/bestaetigung.svelte.js';
import { druckeListe, druckeZettel } from '../../utils/listenDruck.js';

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
vi.mock('../../utils/listenDruck.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	druckeListe: vi.fn(async () => true),
	druckeZettel: vi.fn(async () => true)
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
		const { findByText, queryByText, getByRole } = render(AnliegenListe);
		expect(getByRole('progressbar', { name: 'Meldungen laden' })).toBeTruthy();

		expect(await findByText('Datenbank nicht erreichbar')).toBeTruthy();
		expect(queryByText('Keine offenen Meldungen')).toBeNull();

		vi.mocked(apiFetch).mockResolvedValue(/** @type {any} */ ({ ok: true, json: async () => [] }));
		await fireEvent.click(getByRole('button', { name: 'Erneut versuchen' }));
		expect(await findByText('Keine offenen Meldungen')).toBeTruthy();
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

// Beim Abhaken schreibt die Bibliothek der Lehrkraft eine Notiz; sie geht mit der Mail hinaus. Was das
// Fenster selbst tut, prüft NotizDialog.test.js.
describe('AnliegenListe: Abhaken mit Notiz', () => {
	const ZEILEN = [
		['meldung', 'Markl Biologie 2', 'Seiten fehlen'],
		['meldung', 'Natura 7', ''],
		['wunsch', 'Lambacher 7', '']
	].map(([art, titel_text, kommentar], i) => ({
		id: `m${i}`,
		art,
		titel_text,
		kommentar,
		klasse: '8G3',
		von: 'A. Beispiel',
		erstellt_am: '2026-12-01T08:00:00Z'
	}));
	const FELD = 'Notiz für die Mail an die Lehrkraft';
	/** Was der Server zurzeit an offenen Meldungen nennt. */
	let offen = ZEILEN;

	/** @param {any} antwort */
	async function liste(antwort) {
		offen = ZEILEN;
		bestaetigungStore.antworten(null);
		vi.mocked(snackbars.addToast).mockReset();
		vi.mocked(apiFetch).mockReset();
		vi.mocked(apiFetch).mockImplementation(
			/** @type {any} */ (
				async (/** @type {string} */ url) =>
					String(url).endsWith('/erledigen')
						? antwort
						: { ok: true, status: 200, json: async () => offen }
			)
		);
		const s = render(AnliegenListe);
		/** @param {number} i */
		const abhaken = async (i) =>
			fireEvent.click((await s.findAllByRole('button', { name: 'Abhaken' }))[i]);
		const senden = () => fireEvent.click(s.getByRole('button', { name: 'Erledigt & Mail senden' }));
		return { ...s, abhaken, senden };
	}
	const erledigt = (/** @type {string} */ mail) => ({
		ok: true,
		status: 200,
		json: async () => ({ mail })
	});

	it('nennt im Fenster, was die Lehrkraft geschrieben hat, und lässt den Knopf in der Zeile', async () => {
		const s = await liste(erledigt('versendet'));
		await s.abhaken(0);
		const fenster = s.getByRole('dialog', { name: 'Meldung abhaken' });
		expect(fenster.textContent).toContain(
			'Markl Biologie 2 · Klasse 8G3 · A. Beispiel\n„Seiten fehlen“'
		);
		expect(s.getAllByRole('button', { name: 'Abhaken' })).toHaveLength(3);

		await fireEvent.click(s.getByRole('button', { name: 'Abbrechen' }));
		await s.abhaken(1);
		expect(s.getByRole('dialog').textContent).toContain('Natura 7 · Klasse 8G3 · A. Beispiel');
		expect(s.getByRole('dialog').textContent).not.toContain('„');
	});

	it('nennt einen Wunsch einen Wunsch', async () => {
		const s = await liste(erledigt('versendet'));
		await s.abhaken(2);
		expect(s.getByRole('dialog', { name: 'Wunsch abhaken' }).textContent).toContain('Lambacher 7');
	});

	it.each([
		['versendet', 'Erledigt, die Lehrkraft bekommt eine Mail', 'success'],
		[
			'fehlgeschlagen',
			'Erledigt, aber die Mail an die Lehrkraft konnte nicht versendet werden. Bitte selbst Bescheid geben.',
			'warning'
		],
		['keine_adresse', 'Erledigt, zum Konto ist keine Mail-Adresse hinterlegt', 'warning']
	])('schickt die Notiz mit und sagt, was aus der Mail wurde: %s', async (mail, text, art) => {
		const s = await liste(erledigt(mail));
		await s.abhaken(0);
		await fireEvent.input(s.getByLabelText(FELD), { target: { value: 'kommt im Januar' } });
		await s.senden();

		await waitFor(() => expect(s.queryByText('Markl Biologie 2')).toBeNull());
		await waitFor(() => expect(s.queryByRole('dialog')).toBeNull());
		expect(s.getByText('Natura 7')).toBeTruthy();
		expect(snackbars.addToast).toHaveBeenCalledWith(text, art);
		const ruf = vi.mocked(apiFetch).mock.calls.find(([url]) => String(url).endsWith('/erledigen'));
		expect(ruf?.[0]).toBe('/api/anliegen/m0/erledigen');
		expect(JSON.parse(/** @type {any} */ (ruf?.[1]).body)).toEqual({ notiz: 'kommt im Januar' });
		// Die Zahl am Menüpunkt zählte die Zeile noch mit, die gerade verschwunden ist.
		expect(apiFetch).toHaveBeenCalledWith('/api/anliegen/anzahl');
	});

	// Mit der Zeile verschwindet der Knopf, der den Fokus zurückbekäme; die nächste Tab-Taste begönne sonst
	// vor der Navigation.
	it('gibt den Fokus nach dem Abhaken an den Anfang des Inhalts', async () => {
		const anfang = document.createElement('main');
		anfang.id = 'hauptinhalt';
		anfang.tabIndex = -1;
		document.body.append(anfang);
		try {
			const s = await liste(erledigt('versendet'));
			const [knopf] = await s.findAllByRole('button', { name: 'Abhaken' });
			knopf.focus();
			await fireEvent.click(knopf);
			await waitFor(() => expect(document.activeElement).toBe(s.getByLabelText(FELD)));
			await s.senden();
			await waitFor(() => expect(document.activeElement).toBe(anfang));
		} finally {
			anfang.remove();
		}
	});

	// Die Liste lädt alle 30 Sekunden nach. Was jemand gerade schreibt, darf dabei nicht verschwinden; dass
	// ein anderer Platz schneller war, sagt das Absenden.
	it('behält das Fenster, wenn ein anderer Platz die Meldung inzwischen erledigt', async () => {
		vi.useFakeTimers({ toFake: ['setInterval', 'clearInterval'] });
		try {
			const s = await liste({ ok: false, status: 404, json: async () => ({}) });
			await s.abhaken(0);
			await fireEvent.input(s.getByLabelText(FELD), { target: { value: 'kommt im Januar' } });
			offen = ZEILEN.slice(1);
			vi.advanceTimersByTime(30_000);
			await waitFor(() => expect(s.getAllByRole('button', { name: 'Abhaken' })).toHaveLength(2));
			expect(/** @type {HTMLInputElement} */ (s.getByLabelText(FELD)).value).toBe(
				'kommt im Januar'
			);

			await s.senden();
			await waitFor(() => expect(s.queryByRole('dialog')).toBeNull());
			expect(snackbars.addToast).toHaveBeenCalledTimes(1);
			expect(snackbars.addToast).toHaveBeenCalledWith('Meldung war bereits erledigt', 'success');
			expect(bestaetigungStore.anfrage).toBeNull();
		} finally {
			vi.useRealTimers();
		}
	});

	it('lässt die Meldung stehen, wenn der Server ablehnt', async () => {
		const s = await liste({
			ok: false,
			status: 503,
			text: async () => JSON.stringify({ error: 'Datenbank nicht erreichbar' })
		});
		await s.abhaken(0);
		await s.senden();
		await waitFor(() => expect(bestaetigungStore.anfrage?.titel).toBe('Nicht abgehakt'));
		expect(bestaetigungStore.anfrage?.text).toBe('Datenbank nicht erreichbar');
		expect(s.getAllByRole('button', { name: 'Abhaken' })).toHaveLength(3);
		expect(s.getByRole('dialog', { name: 'Meldung abhaken' })).toBeTruthy();
		expect(snackbars.addToast).not.toHaveBeenCalled();
		bestaetigungStore.antworten(null);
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

	it('druckt die Meldungen und darunter die Wünsche', async () => {
		const s = zeige([WUNSCH, MELDUNG]);
		await s.findByText('Neue Meldung');

		await fireEvent.click(s.getByRole('button', { name: 'Liste drucken' }));

		const [liste] = vi.mocked(druckeListe).mock.lastCall ?? [];
		expect(liste?.titel).toBe('Meldungen der Lehrkräfte');
		expect(liste?.zeilen.map((/** @type {any} */ z) => z.gruppe ?? z.zellen[0])).toEqual([
			'Neue Meldung',
			'Wünsche',
			'Alter Wunsch'
		]);
	});

	it('druckt die Zettel in der Reihenfolge des Bildschirms, nicht in der des Servers', async () => {
		const s = zeige([WUNSCH, MELDUNG]);
		await s.findByText('Neue Meldung');

		const kaestchen = (/** @type {string} */ name) => s.getByRole('checkbox', { name });
		await fireEvent.click(kaestchen('Alter Wunsch für Klasse 7A auswählen'));
		await fireEvent.click(kaestchen('Neue Meldung für Klasse 8G3 auswählen'));
		await fireEvent.click(s.getByRole('button', { name: 'Zettel drucken' }));

		const [zettel] = vi.mocked(druckeZettel).mock.lastCall ?? [];
		expect(zettel?.map((z) => z.titel)).toEqual(['Neue Meldung', 'Alter Wunsch']);
	});

	it('sperrt „Liste drucken“, wenn nichts offen ist', async () => {
		const s = zeige([]);
		await s.findByText('Keine offenen Meldungen');
		expect(s.getByRole('button', { name: 'Liste drucken' })).toHaveProperty('disabled', true);
	});
});
