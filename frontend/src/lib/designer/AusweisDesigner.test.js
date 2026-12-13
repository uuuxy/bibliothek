import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render } from '@testing-library/svelte';
import { tick } from 'svelte';
import AusweisDesigner from './AusweisDesigner.svelte';
import { apiFetch } from '../apiFetch.js';
import { authStore } from '../stores/authStore.svelte.js';
import { idStore, resetDesign } from './idDesignerStore.svelte.js';
import { vergissDesignLadezustand } from './designSitzung.js';
import { serverAntwort } from '../serverAntwort.js';

// leseApiFehler bleibt echt: Die Meldung des Servers soll ankommen, wie sie der Bildschirm zeigt.
vi.mock('../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn()
}));
vi.mock('../stores/authStore.svelte.js', () => ({
	authStore: { currentUser: /** @type {any} */ (null) }
}));

// Raster-Fund 24.08.2026: Der Auto-Save ist auf 800 ms entprellt, und ein neuer Lauf des Effekts
// löscht den Timer. Beim Tippen ist das die Entprellung selbst — beim VERLASSEN des
// Bildschirms verwarf es die letzte Änderung: Die Anzeige stand noch auf „Speichert…",
// gespeichert wurde nie, und der nächste Ladevorgang holte den alten Stand zurück.
// Besonders tückisch, weil das Design zentral für alle Arbeitsplätze gilt: Der Verlust
// fällt erst auf, wenn ein ANDERER Arbeitsplatz den alten Stand druckt.

/** @param {boolean} ok @param {any} daten */
const antwort = (ok, daten) => /** @type {any} */ ({ ok, json: async () => daten });

/** Microtasks (Laden → applyDesign → Effekt-Neuplanung) durchlaufen lassen. */
const stillhalten = async () => {
	await tick();
	await new Promise((fertig) => setTimeout(fertig, 0));
	await tick();
};

const schreibende = () =>
	vi.mocked(apiFetch).mock.calls.filter(([, optionen]) => optionen?.method === 'PUT');

/** Ob die Leinwand Zeiger und Fokus abweist; jsdom spiegelt die Eigenschaft nicht ins Attribut. */
const leinwandTraege = () => {
	/** @type {any} */
	let el = document.querySelector('[data-ausweis-vorschau]');
	if (!el) throw new Error('keine Leinwand im Dokument');
	while (el) {
		if (el.inert === true) return true;
		el = el.parentElement;
	}
	return false;
};

/** Länger als die Entprellung des Auto-Save. */
const entprellungAbwarten = () => new Promise((fertig) => setTimeout(fertig, 900));

beforeEach(() => {
	authStore.currentUser = { rolle: 'admin' };
	resetDesign();
	// resetDesign lässt Druckart und geladenen Stand stehen. CI mischt die Reihenfolge der Tests
	// (--sequence.shuffle), ein Test darf also nicht erben, was ein anderer umgestellt hat.
	idStore.printMode = 'card';
	vergissDesignLadezustand();
	vi.mocked(apiFetch).mockReset();
	vi.mocked(apiFetch).mockImplementation(async (_url, optionen) =>
		// Das GET antwortet wie beim Erststart: nur der Kopf der Schule, die Leinwand nimmt ihre Vorgaben.
		optionen?.method === 'PUT' ? antwort(true, { status: 'gespeichert' }) : antwort(true, {})
	);
});

describe('AusweisDesigner: bis zur Antwort des Servers', () => {
	// Eine Änderung vor der Antwort überschriebe applyDesign still, gespeichert würde sie auch nicht.
	it('nimmt keine Eingabe an und zeigt ab 200 ms den Ladekreis', async () => {
		/** @type {(wert: any) => void} */
		let antworte = () => {};
		vi.mocked(apiFetch).mockImplementation(
			() =>
				new Promise((fertig) => {
					antworte = fertig;
				})
		);
		const { queryByRole } = render(AusweisDesigner);
		await stillhalten();
		expect(leinwandTraege()).toBe(true);
		expect(queryByRole('progressbar')).toBeNull();

		await new Promise((fertig) => setTimeout(fertig, 250));
		await tick();
		expect(queryByRole('progressbar')).not.toBeNull();

		antworte(antwort(true, {}));
		await stillhalten();
		expect(leinwandTraege()).toBe(false);
		expect(queryByRole('progressbar')).toBeNull();
	});

	// „Erneut versuchen" steht auf derselben Fläche.
	it('bleibt nach einem gescheiterten Laden bedienbar', async () => {
		vi.spyOn(console, 'error').mockImplementation(() => {});
		vi.mocked(apiFetch).mockImplementation(async () => {
			throw new Error('kein Netz');
		});
		const { getByRole, queryByRole } = render(AusweisDesigner);
		await stillhalten();
		expect(getByRole('button', { name: 'Erneut versuchen' })).toBeTruthy();
		expect(leinwandTraege()).toBe(false);
		expect(queryByRole('progressbar')).toBeNull();
	});
});

describe('AusweisDesigner: Auto-Save nur nach einer Änderung', () => {
	// Das Öffnen schickte das unveränderte Design: Wer es nicht ändern darf, las „Speichern
	// fehlgeschlagen", und bei jedem anderen ging ein Schreibbefehl hinaus, ohne dass jemand
	// etwas angefasst hatte.
	it('schreibt beim Öffnen nichts', async () => {
		render(AusweisDesigner);
		await stillhalten();
		await entprellungAbwarten();

		expect(schreibende()).toEqual([]);
	});

	it('schickt eine Änderung nach der Entprellung einmal', async () => {
		render(AusweisDesigner);
		await stillhalten();

		idStore.front.theme = 'smaragd';
		await stillhalten();
		await entprellungAbwarten();

		expect(schreibende()).toHaveLength(1);
		expect(String(schreibende()[0][1]?.body)).toContain('smaragd');
	});
});

describe('AusweisDesigner: ohne das Recht „Ausweis-Design bearbeiten“', () => {
	beforeEach(() => {
		authStore.currentUser = { rolle: 'mitarbeiter', permissions: ['view_students'] };
	});

	it('schickt auch nach einer Änderung im Speicher nichts', async () => {
		const { unmount } = render(AusweisDesigner);
		await stillhalten();

		idStore.front.theme = 'smaragd';
		await stillhalten();
		await entprellungAbwarten();
		unmount();

		expect(schreibende()).toEqual([]);
	});

	// Material 3, States: „Disabled components can't be focused, dragged, or pressed."
	it('sperrt, was das Design ändert, und lässt Ansehen und Testdruck offen', async () => {
		const screen = render(AusweisDesigner);
		await stillhalten();
		const knopf = (/** @type {string|RegExp} */ name) =>
			/** @type {HTMLButtonElement} */ (screen.getByRole('button', { name }));

		for (const name of ['+ Text', '+ Fläche', '+ Bild', 'Standardwerte wiederherstellen']) {
			expect(knopf(name).disabled, name).toBe(true);
		}
		expect(knopf('Kartendrucker').disabled).toBe(true);
		expect(knopf('Etikettenbogen').disabled).toBe(true);
		expect(knopf(/Vorlage wählen/).disabled).toBe(true);
		expect(
			/** @type {HTMLButtonElement} */ (screen.getByRole('combobox', { name: 'Barcode-Typ' }))
				.disabled
		).toBe(true);

		expect(knopf(/Testdruck/).disabled).toBe(false);
		expect(knopf(/Rückseite/).disabled).toBe(false);
		expect(screen.getByText(/Ändern braucht das Recht „Ausweis-Design bearbeiten“/)).toBeTruthy();
		expect(leinwandTraege()).toBe(true);
	});

	it('zeigt dieselbe Bedienung ungesperrt, sobald das Recht da ist', async () => {
		authStore.currentUser = {
			rolle: 'leitung',
			permissions: ['view_students', 'edit_card_layout']
		};
		const screen = render(AusweisDesigner);
		await stillhalten();

		expect(
			/** @type {HTMLButtonElement} */ (screen.getByRole('button', { name: '+ Text' })).disabled
		).toBe(false);
		expect(leinwandTraege()).toBe(false);
	});

	// Das Ausweis-Design hat sein eigenes Recht (PUT /api/ausweis-layout).
	it.each([
		['Technik einstellen', 'manage_settings'],
		['Schule und Ausleihregeln einstellen', 'manage_school_settings']
	])('bleibt mit „%s“ allein gesperrt', async (_name, recht) => {
		authStore.currentUser = {
			rolle: 'mitarbeiter',
			permissions: ['view_students', recht]
		};
		const screen = render(AusweisDesigner);
		await stillhalten();

		expect(
			/** @type {HTMLButtonElement} */ (screen.getByRole('button', { name: '+ Text' })).disabled
		).toBe(true);
	});
});

describe('AusweisDesigner: Auto-Save beim Verlassen', () => {
	it('schickt eine noch ausstehende Änderung sofort ab, statt sie zu verwerfen', async () => {
		const { unmount } = render(AusweisDesigner);
		await stillhalten();

		// Eine Änderung, wie sie die Auswahl des Hintergrunds macht — und dann sofort weg,
		// lange vor Ablauf der 800 ms. Smaragd trägt keine Seite als Vorgabe.
		idStore.front.theme = 'smaragd';
		await stillhalten();
		unmount();

		const put = vi.mocked(apiFetch).mock.calls.find(([, optionen]) => optionen?.method === 'PUT');
		expect(put, 'beim Verlassen muss der ausstehende Stand gespeichert werden').toBeTruthy();
		expect(String(put?.[1]?.body)).toContain('smaragd');
	});
});

// Das Design kannte keinen Änderungsstand: Ein Designer, der seit dem Vormittag offen stand,
// ersetzte mit seiner nächsten Änderung das ganze Design, das ein anderer Platz inzwischen
// gespeichert hatte. Jetzt schickt er den Stand mit, den er geladen hat, und der Server lehnt
// einen überholten ab.
describe('AusweisDesigner: ein anderer Platz hat inzwischen gespeichert', () => {
	const konflikt = () =>
		serverAntwort(409, {
			error:
				'Das Ausweis-Design wurde inzwischen an einem anderen Platz geändert. Nichts gespeichert.'
		});

	it('schickt den geladenen Stand mit und danach den aus der Antwort', async () => {
		vi.mocked(apiFetch).mockImplementation(async (_url, optionen) =>
			optionen?.method === 'PUT'
				? antwort(true, { status: 'gespeichert', stand: 'S2' })
				: antwort(true, { stand: 'S1' })
		);
		render(AusweisDesigner);
		await stillhalten();

		idStore.printMode = 'etikett';
		await entprellungAbwarten();
		idStore.printMode = 'card';
		await entprellungAbwarten();

		expect(schreibende().map(([url]) => url)).toEqual([
			'/api/ausweis-layout?stand=S1',
			'/api/ausweis-layout?stand=S2'
		]);
	});

	it('sagt es, speichert nicht wieder dasselbe und lädt auf Wunsch neu, ohne zu schreiben', async () => {
		let design = { stand: 'S1', printMode: 'card' };
		vi.mocked(apiFetch).mockImplementation(async (_url, optionen) =>
			optionen?.method === 'PUT' ? konflikt() : antwort(true, design)
		);
		const { findByText, getByRole, queryByRole, queryByText } = render(AusweisDesigner);
		await stillhalten();

		idStore.printMode = 'etikett';
		await entprellungAbwarten();

		expect(
			await findByText(
				'Speichern fehlgeschlagen: Das Ausweis-Design wurde inzwischen an einem anderen Platz geändert. Nichts gespeichert.'
			)
		).toBeTruthy();
		// „Erneut speichern" liefe wieder in den Konflikt.
		expect(queryByRole('button', { name: 'Erneut speichern' })).toBeNull();
		expect(schreibende()).toHaveLength(1);

		// Der andere Platz hat inzwischen den Etikettenbogen gewählt und auf S2 gespeichert.
		design = { stand: 'S2', printMode: 'card' };
		getByRole('button', { name: 'Neu laden und verwerfen' }).click();
		await stillhalten();
		await entprellungAbwarten();

		expect(idStore.printMode, 'die Änderung dieses Platzes ist verworfen').toBe('card');
		expect(queryByText(/Speichern fehlgeschlagen/)).toBeNull();
		expect(schreibende(), 'das eben Geladene wird nicht zurückgeschrieben').toHaveLength(1);

		// Die nächste Änderung geht auf dem neuen Stand hinaus.
		idStore.printMode = 'etikett';
		await entprellungAbwarten();
		expect(schreibende().at(-1)?.[0]).toBe('/api/ausweis-layout?stand=S2');
	});
});
