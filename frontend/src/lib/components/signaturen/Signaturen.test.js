import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, screen, fireEvent, waitFor, within } from '@testing-library/svelte';
import { tick } from 'svelte';

vi.mock('../../apiFetch.js', async (original) => ({
	.../** @type {any} */ (await original()),
	apiGet: vi.fn(),
	apiClient: { post: vi.fn(), put: vi.fn() },
	apiDelete: vi.fn()
}));
vi.mock('../../stores/snackbars.svelte.js', () => ({ snackbars: { addToast: vi.fn() } }));
vi.mock('../../stores/bestaetigung.svelte.js', async (original) => ({
	.../** @type {any} */ (await original()),
	loeschenBestaetigen: vi.fn(async () => true)
}));

import { apiDelete, apiGet, apiClient } from '../../apiFetch.js';
import { loeschenBestaetigen } from '../../stores/bestaetigung.svelte.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { uiStore } from '../../stores/uiStore.svelte.js';
import { authStore } from '../../stores/authStore.svelte.js';
import { appState, beginneSystematikVorn } from '../../../inventur/lib/store.svelte.js';
import Signaturen from './Signaturen.svelte';

const apiPost = apiClient.post;
const apiPut = apiClient.put;
/** Die Antwort des Servers mit diesem Rumpf. @param {any} daten */
const ok = (daten) => /** @type {any} */ ({ ok: true, status: 200, json: async () => daten });

const Kri = { signatur: 'Kri', name: 'Krimi', titel: 12, exemplare: 20 };
const KLIMA = { signatur: 'Klima', name: 'Klima und Umwelt', titel: 0, exemplare: 0 };
const OHNE_NAMEN = { signatur: 'LMF Deu 7', name: '', titel: 1, exemplare: 90 };
const BUCH = {
	titel_id: 't1',
	signatur: 'Kri / Abc',
	titel: 'Der Fall',
	autor: 'Abc, Anna',
	exemplare: 2,
	verliehen: 1
};

/** @type {any[]} */
let liste;
/** @type {{ buecher: any[], gekappt: boolean }} */
let antwort;

/** Die Zeile einer Signatur in der Liste links. @param {string} name */
const zeile = (name) =>
	within(screen.getByRole('list')).getByRole('button', { name: new RegExp(name) });
/** Der Bereich rechts. */
const rechts = () => within(screen.getByRole('region', { name: 'Bücher der Signatur' }));
/** @param {string} name */
const knopf = (name) => screen.queryByRole('button', { name });

async function oeffne() {
	render(Signaturen);
	await screen.findByText('Krimi');
}

// Der Reiter „Signaturen“: links die Signaturen mit Namen, rechts die Bücher der gewählten. Welche
// gewählt ist, steht in appState, damit der Weg zurück aus der Buchakte wieder dort landet.
describe('Signaturen', () => {
	beforeEach(() => {
		vi.clearAllMocks();
		beginneSystematikVorn();
		liste = [KLIMA, Kri, OHNE_NAMEN];
		antwort = { buecher: [BUCH], gekappt: false };
		vi.mocked(apiGet).mockImplementation(async (/** @type {string} */ pfad) =>
			pfad === '/api/signaturen' ? liste : antwort
		);
		vi.mocked(loeschenBestaetigen).mockResolvedValue(true);
		authStore.currentUser = {
			rolle: 'mitarbeiter',
			permissions: ['view_books', 'edit_systematik', 'edit_books']
		};
	});
	afterEach(() => {
		beginneSystematikVorn();
		authStore.currentUser = null;
	});

	// Anlegen gehört zum Buch (POST /api/signaturen, edit_books); wer nur die Listen pflegt, benennt
	// und löscht, bekommt den Knopf nicht.
	it('bietet „Signatur anlegen“ nur mit „Titel bearbeiten“ an', async () => {
		authStore.currentUser = {
			rolle: 'mitarbeiter',
			permissions: ['view_books', 'edit_systematik']
		};
		await oeffne();
		expect(knopf('Signatur anlegen')).toBeNull();
	});

	it('zeigt je Zeile Kürzel, Name und Zahl der Titel', async () => {
		await oeffne();
		expect(screen.getByRole('heading', { name: '3 Signaturen' })).toBeTruthy();
		expect(
			within(screen.getByRole('list'))
				.getAllByRole('button')
				.map((b) => b.textContent?.replace(/\s+/g, ' ').trim())
		).toEqual([
			'Klima Klima und Umwelt 0 Titel',
			'Kri Krimi 12 Titel',
			'LMF Deu 7 Ohne Namen 1 Titel'
		]);
		expect(rechts().getByText('Wähle links eine Signatur, um ihre Bücher zu sehen')).toBeTruthy();
	});

	it('zeigt rechts die Bücher der gewählten Signatur; ein Titel öffnet seine Akte', async () => {
		await oeffne();
		await fireEvent.click(zeile('Krimi'));
		expect(apiGet).toHaveBeenCalledWith(
			'/api/signaturen/buecher?signatur=Kri&sortierung=signatur&richtung=auf'
		);
		expect(zeile('Krimi').getAttribute('aria-current')).toBe('true');
		expect(zeile('Klima').getAttribute('aria-current')).toBeNull();
		expect(rechts().getByRole('heading').textContent?.replace(/\s+/g, ' ')).toContain(
			'Kri · Krimi · 12 Titel'
		);

		await fireEvent.click(await rechts().findByRole('button', { name: 'Der Fall' }));
		expect(appState.activeBookId).toBe('t1');
		expect(uiStore.activeTab).toBe('book_detail');
		uiStore.activeTab = 'kiosk';
	});

	// Ein Titel steht unter seiner Signatur und unter der eigenen von Exemplaren derselben Adresse.
	it('zeigt einen Titel unter zwei Signaturen derselben Adresse in zwei Zeilen', async () => {
		const zweite = { ...BUCH, signatur: 'Kri / Abc 2', exemplare: 1, verliehen: 0 };
		antwort = { buecher: [BUCH, zweite], gekappt: false };
		await oeffne();
		await fireEvent.click(zeile('Krimi'));
		expect(await rechts().findAllByRole('button', { name: 'Der Fall' })).toHaveLength(2);
	});

	// Der Weg zurück aus der Buchakte baut den Reiter neu auf; die Wahl steht noch.
	it('beginnt mit der Signatur, die vorher gewählt war', async () => {
		appState.systematikSignatur = 'Kri';
		await oeffne();
		expect(zeile('Krimi').getAttribute('aria-current')).toBe('true');
		expect(await rechts().findByRole('button', { name: 'Der Fall' })).toBeTruthy();
	});

	// Ab 1024 px rollen die Bücher in ihrem eigenen Bereich.
	it('steht dort, wo die Bücher standen; die einer anderen Signatur beginnen oben', async () => {
		Object.assign(appState, {
			systematikSignatur: 'Kri',
			systematikStelle: { signatur: 'Kri', stand: 900 }
		});
		const bereich = async () =>
			(await rechts().findByRole('table', { name: 'Bücher der Signatur' })).closest(
				'.overflow-x-auto'
			);
		await oeffne();
		expect((await bereich())?.scrollTop).toBe(900);

		await fireEvent.click(zeile('Klima'));
		await waitFor(() => expect(rechts().getByRole('heading').textContent).toContain('Klima'));
		expect((await bereich())?.scrollTop).toBe(0);
	});

	// Der Browser rollt weiter, bevor Svelte die gemeldete Stelle verarbeitet hat.
	it('rollt beim Rollen nicht auf die zuletzt gemeldete Stelle zurück', async () => {
		appState.systematikSignatur = 'Kri';
		await oeffne();
		const tabelle = await rechts().findByRole('table', { name: 'Bücher der Signatur' });
		const bereich = /** @type {HTMLElement} */ (tabelle.closest('.overflow-x-auto'));

		bereich.scrollTop = 300;
		bereich.dispatchEvent(new Event('scroll'));
		bereich.scrollTop = 340;
		await tick();

		expect(appState.systematikStelle).toEqual({ signatur: 'Kri', stand: 300 });
		expect(bereich.scrollTop).toBe(340);
	});

	// Die Liste ist bei 500 gekappt, darum ordnet der Server. Ohne Klick stehen die Bücher wie im
	// Regal, und der Pfeil steht bei „Signatur“.
	it('ordnet die Bücher am Server nach der geklickten Spalte, ein zweiter Klick dreht um', async () => {
		/** @param {string} name */
		const kopf = (name) => rechts().getByRole('columnheader', { name });
		await oeffne();
		await fireEvent.click(zeile('Krimi'));
		await rechts().findByRole('button', { name: 'Der Fall' });
		expect(kopf('Signatur').getAttribute('aria-sort')).toBe('ascending');

		await fireEvent.click(rechts().getByRole('button', { name: 'Nach Titel sortieren' }));
		expect(apiGet).toHaveBeenLastCalledWith(
			'/api/signaturen/buecher?signatur=Kri&sortierung=titel&richtung=auf'
		);
		await rechts().findByRole('button', { name: 'Der Fall' });
		await fireEvent.click(
			rechts().getByRole('button', { name: 'Nach Titel absteigend sortieren' })
		);
		expect(apiGet).toHaveBeenLastCalledWith(
			'/api/signaturen/buecher?signatur=Kri&sortierung=titel&richtung=ab'
		);
		await rechts().findByRole('button', { name: 'Der Fall' });
		expect(kopf('Titel').getAttribute('aria-sort')).toBe('descending');
		expect(kopf('Signatur').getAttribute('aria-sort')).toBe('none');
	});

	// Aus der Buchakte zurück steht die Liste geordnet wie vorher und an derselben Stelle; eine neue
	// Ordnung beginnt oben. Wer den Bereich verlässt, beginnt wieder beim Regal.
	it('behält Ordnung und Stelle auf dem Weg zurück, eine neue Ordnung beginnt oben', async () => {
		Object.assign(appState, {
			systematikSignatur: 'Kri',
			systematikStelle: { signatur: 'Kri', stand: 900 },
			systematikSortierung: { spalte: 'autor', absteigend: true }
		});
		const bereich = async () =>
			(await rechts().findByRole('table', { name: 'Bücher der Signatur' })).closest(
				'.overflow-x-auto'
			);
		await oeffne();
		expect(apiGet).toHaveBeenCalledWith(
			'/api/signaturen/buecher?signatur=Kri&sortierung=autor&richtung=ab'
		);
		expect((await bereich())?.scrollTop).toBe(900);

		await fireEvent.click(rechts().getByRole('button', { name: 'Nach Titel sortieren' }));
		expect((await bereich())?.scrollTop).toBe(0);
		expect(appState.systematikSortierung).toEqual({ spalte: 'titel', absteigend: false });

		beginneSystematikVorn();
		expect(appState.systematikSortierung).toEqual({ spalte: 'signatur', absteigend: false });
	});

	// Ein Klick, der die Tabelle dem Ladekreis überlässt, nimmt dem Kopf den Fokus (docs/sweeps.md).
	it('lässt die Bücher beim Ordnen stehen, der Fokus bleibt am Kopf', async () => {
		await oeffne();
		await fireEvent.click(zeile('Krimi'));
		const kopf = await rechts().findByRole('button', { name: 'Nach Titel sortieren' });
		vi.mocked(apiGet).mockReturnValue(new Promise(() => {}));

		kopf.focus();
		await fireEvent.click(kopf);
		expect(rechts().getByRole('button', { name: 'Der Fall' })).toBeTruthy();
		expect(document.activeElement?.closest('th')?.textContent).toContain('Titel');
	});

	it('sagt, wenn mehr Bücher da sind, als die Liste zeigt, und nennt die ganze Zahl', async () => {
		liste = [{ ...Kri, titel: 601 }];
		antwort = { buecher: [BUCH], gekappt: true };
		await oeffne();
		await fireEvent.click(zeile('Krimi'));
		expect(
			await rechts().findByText(/Die ersten 1 Titel\. Die übrigen findet die Suche/)
		).toBeTruthy();
		expect(rechts().getByRole('heading').textContent).toContain('601 Titel');
	});

	it('legt eine Signatur an, wählt sie und hebt die Suche auf', async () => {
		vi.mocked(apiPost).mockImplementation(async (_, daten) => {
			liste = [...liste, { ...daten, titel: 0, exemplare: 0 }];
			return ok(daten);
		});
		await oeffne();
		await fireEvent.input(screen.getByLabelText('Signatur suchen'), {
			target: { value: 'krimi' }
		});
		await fireEvent.click(/** @type {HTMLElement} */ (knopf('Signatur anlegen')));
		await fireEvent.input(screen.getByLabelText(/^Kürzel/), { target: { value: 'Bsp' } });
		await fireEvent.input(screen.getByLabelText(/^Name/), { target: { value: 'Beispielregal' } });
		await fireEvent.click(/** @type {HTMLElement} */ (knopf('Anlegen')));

		await waitFor(() => expect(zeile('Beispielregal').getAttribute('aria-current')).toBe('true'));
		expect(screen.getByRole('heading', { name: '4 Signaturen' })).toBeTruthy();
		expect(screen.queryByRole('dialog')).toBeNull();
	});

	it('benennt eine Signatur um, ohne ihre Bücher neu zu laden', async () => {
		vi.mocked(apiPut).mockImplementation(async (_, daten) => {
			liste = [{ ...Kri, name: daten.name }];
			return ok(daten);
		});
		await oeffne();
		await fireEvent.click(zeile('Krimi'));
		await rechts().findByRole('button', { name: 'Der Fall' });
		const abrufe = vi.mocked(apiGet).mock.calls.filter(([p]) => p.includes('buecher')).length;

		await fireEvent.click(/** @type {HTMLElement} */ (knopf('„Kri“ umbenennen')));
		await fireEvent.input(screen.getByLabelText(/^Name/), { target: { value: 'Thriller' } });
		await fireEvent.click(/** @type {HTMLElement} */ (knopf('Umbenennen')));
		await waitFor(() =>
			expect(rechts().getByRole('heading').textContent).toContain('Kri · Thriller')
		);
		expect(vi.mocked(apiGet).mock.calls.filter(([p]) => p.includes('buecher'))).toHaveLength(
			abrufe
		);
	});

	it('bietet das Löschen nur an einer Signatur ohne Buch an und fragt vorher', async () => {
		await oeffne();
		await fireEvent.click(zeile('Krimi'));
		expect(knopf('„Kri“ löschen')).toBeNull();

		antwort = { buecher: [], gekappt: false };
		await fireEvent.click(zeile('Klima'));
		expect(await rechts().findByText('Noch kein Buch trägt diese Signatur')).toBeTruthy();
		vi.mocked(apiDelete).mockImplementation(async () => (liste = [Kri]));
		await fireEvent.click(/** @type {HTMLElement} */ (knopf('„Klima“ löschen')));
		expect(loeschenBestaetigen).toHaveBeenCalledWith('Signatur „Klima“ löschen?');
		await waitFor(() => expect(apiDelete).toHaveBeenCalledWith('/api/signaturen?signatur=Klima'));
		await waitFor(() =>
			expect(rechts().getByText('Wähle links eine Signatur, um ihre Bücher zu sehen')).toBeTruthy()
		);
		expect(snackbars.addToast).toHaveBeenCalledWith('Signatur gelöscht', 'success');
	});

	it('schickt ein Kürzel mit Sonderzeichen ganz, und beim Löschen ruhen die Knöpfe', async () => {
		/** @type {() => void} */
		let fertig = () => {};
		vi.mocked(apiDelete).mockImplementation(
			() => new Promise((weiter) => (fertig = () => weiter(null)))
		);
		liste = [Kri, { signatur: 'Film/Dok & Co', name: 'Film', titel: 0, exemplare: 0 }];
		await oeffne();
		await fireEvent.click(zeile('Film/Dok'));
		const loeschen = /** @type {HTMLButtonElement} */ (knopf('„Film/Dok & Co“ löschen'));
		await fireEvent.click(loeschen);
		await waitFor(() =>
			expect(apiDelete).toHaveBeenCalledWith('/api/signaturen?signatur=Film%2FDok%20%26%20Co')
		);
		expect(loeschen.disabled).toBe(true);
		fertig();
		await waitFor(() => expect(loeschen.disabled).toBe(false));
	});

	it('zeigt beim ersten Laden, dass es lädt, und nicht „0 Signaturen“', async () => {
		/** @type {(wert: any) => void} */
		let kommt = () => {};
		vi.mocked(apiGet).mockImplementation(() => new Promise((weiter) => (kommt = weiter)));
		render(Signaturen);
		expect(screen.getByLabelText('Signaturen laden')).toBeTruthy();
		expect(screen.queryByRole('heading', { name: /Signaturen/ })).toBeNull();
		kommt([Kri]);
		expect(await screen.findByRole('heading', { name: '1 Signatur' })).toBeTruthy();
	});

	// Wer schnell zwei Signaturen nacheinander anklickt, sieht die Bücher der zweiten, auch wenn die
	// Antwort auf die erste später kommt.
	it('lässt eine verspätete Antwort nicht stehen', async () => {
		/** @type {Record<string, (wert: any) => void>} */
		const offen = {};
		vi.mocked(apiGet).mockImplementation((/** @type {string} */ pfad) =>
			pfad === '/api/signaturen'
				? Promise.resolve(liste)
				: new Promise((weiter) => (offen[pfad.split('=')[1].split('&')[0]] = weiter))
		);
		await oeffne();
		await fireEvent.click(zeile('Krimi'));
		await fireEvent.click(zeile('LMF Deu 7'));
		offen['LMF%20Deu%207']({ buecher: [{ ...BUCH, titel: 'Deutschbuch' }], gekappt: false });
		expect(await rechts().findByRole('button', { name: 'Deutschbuch' })).toBeTruthy();
		offen.Kri({ buecher: [BUCH], gekappt: false });
		await new Promise((weiter) => setTimeout(weiter));
		expect(rechts().queryByRole('button', { name: 'Der Fall' })).toBeNull();
	});

	it('löscht nichts, wenn die Rückfrage verneint wird', async () => {
		vi.mocked(loeschenBestaetigen).mockResolvedValue(false);
		await oeffne();
		await fireEvent.click(zeile('Klima'));
		await fireEvent.click(/** @type {HTMLElement} */ (knopf('„Klima“ löschen')));
		expect(apiDelete).not.toHaveBeenCalled();
	});
});
