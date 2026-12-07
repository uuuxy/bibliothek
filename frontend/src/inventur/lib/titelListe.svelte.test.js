import { describe, it, expect, vi, beforeEach } from 'vitest';

vi.mock('./admin_api.js', () => ({ holeBuecherListe: vi.fn() }));

import { holeBuecherListe } from './admin_api.js';
import { erstelleTitelListe, vergissTitelListen } from './titelListe.svelte.js';
import { keineAenderungen, merkeAenderungen, mitAenderungen } from './titelListeAenderungen.js';
import { appState } from './store.svelte.js';

/** Eine Antwort, die der Test selbst freigibt. */
function spaeteAntwort() {
	/** @type {(wert: any[]) => void} */
	let gib = () => {};
	const versprechen = new Promise((fertig) => (gib = fertig));
	return { versprechen, gib };
}

// Die Liste lädt beim Öffnen der Seite; bei 13.000 Titeln dauert das. Was die Maske in dieser
// Zeit ändert, kennt die Antwort nicht.
describe('Titelliste: Änderungen während des Ladens', () => {
	beforeEach(() => {
		vi.clearAllMocks();
		vergissTitelListen();
	});

	it('ein Titel, der während des Ladens gespeichert wurde, steht nach der Antwort oben', async () => {
		const antwort = spaeteAntwort();
		vi.mocked(holeBuecherListe).mockReturnValueOnce(/** @type {any} */ (antwort.versprechen));
		const liste = erstelleTitelListe();
		const laden = liste.lade();

		const neu = { id: 'neu', title: 'Eben gespeichert' };
		liste.buecher = [neu, ...liste.buecher];
		antwort.gib([
			{ id: 'a', title: 'Alt A' },
			{ id: 'b', title: 'Alt B' }
		]);
		await laden;

		expect(liste.buecher.map((b) => b.id)).toEqual(['neu', 'a', 'b']);
		expect(liste.wirdGeladen).toBe(false);
	});

	it('ein geänderter Titel behält seinen neuen Stand, ein gelöschter bleibt gelöscht', async () => {
		const erste = [
			{ id: 'a', title: 'Alt A' },
			{ id: 'b', title: 'Alt B' }
		];
		vi.mocked(holeBuecherListe).mockResolvedValueOnce(erste);
		const liste = erstelleTitelListe();
		await liste.lade();

		const antwort = spaeteAntwort();
		vi.mocked(holeBuecherListe).mockReturnValueOnce(/** @type {any} */ (antwort.versprechen));
		const laden = liste.lade();
		const geaendert = { id: 'a', title: 'Neu A' };
		liste.buecher = liste.buecher.map((b) => (b.id === 'a' ? geaendert : b));
		liste.buecher = liste.buecher.filter((b) => b.id !== 'b');
		antwort.gib([
			{ id: 'a', title: 'Alt A' },
			{ id: 'b', title: 'Alt B' },
			{ id: 'c', title: 'Alt C' }
		]);
		await laden;

		expect(liste.buecher).toEqual([geaendert, { id: 'c', title: 'Alt C' }]);
	});

	it('ohne laufenden Abruf gilt die Liste, wie sie gesetzt wurde, und der nächste Abruf ersetzt sie', async () => {
		vi.mocked(holeBuecherListe).mockResolvedValueOnce([{ id: 'a' }]);
		const liste = erstelleTitelListe();
		await liste.lade();
		liste.buecher = [{ id: 'neu' }, ...liste.buecher];
		expect(liste.buecher.map((b) => b.id)).toEqual(['neu', 'a']);

		vi.mocked(holeBuecherListe).mockResolvedValueOnce([{ id: 'a' }, { id: 'neu' }]);
		await liste.lade();
		expect(liste.buecher.map((b) => b.id)).toEqual(['a', 'neu']);
	});

	it('nur die Antwort des jüngsten Abrufs gilt', async () => {
		const alte = spaeteAntwort();
		vi.mocked(holeBuecherListe).mockReturnValueOnce(/** @type {any} */ (alte.versprechen));
		vi.mocked(holeBuecherListe).mockResolvedValueOnce([{ id: 'treffer' }]);
		const liste = erstelleTitelListe();
		const erster = liste.lade();
		await liste.lade();
		alte.gib([{ id: 'a' }, { id: 'b' }]);
		await erster;

		expect(liste.buecher.map((b) => b.id)).toEqual(['treffer']);
	});
});

// Ein gescheitertes Laden ist keine Abmeldung: Die Suche der Seite lädt nur, solange
// appState.adminAuthenticated gilt, und blieb nach einem Fehler des Servers stehen.
describe('Titelliste: der Abruf scheitert', () => {
	beforeEach(() => {
		vi.clearAllMocks();
		vergissTitelListen();
		appState.adminAuthenticated = true;
	});

	it('nennt den Grund und lässt die Anmeldung stehen', async () => {
		vi.mocked(holeBuecherListe).mockRejectedValueOnce(
			new Error('Ein interner Serverfehler ist aufgetreten')
		);
		const liste = erstelleTitelListe();

		await liste.lade();

		expect(liste.ladefehler).toBe('Ein interner Serverfehler ist aufgetreten');
		expect(appState.adminAuthenticated).toBe(true);
		expect(liste.wirdGeladen).toBe(false);
	});

	it('ein gelungener Abruf danach räumt den Grund', async () => {
		vi.mocked(holeBuecherListe)
			.mockRejectedValueOnce(new Error('Ein interner Serverfehler ist aufgetreten'))
			.mockResolvedValueOnce([{ id: 'a' }]);
		const liste = erstelleTitelListe();

		await liste.lade();
		await liste.lade();

		expect(liste.ladefehler).toBe('');
		expect(liste.buecher.map((b) => b.id)).toEqual(['a']);
	});
});

// „Suche & Filter“, die Titel-Verwaltung und „Klasse & Bücher zuweisen“ zeigen dieselbe Liste.
// Bei 15.000 Titeln dauert der Abruf; wer den Reiter wechselt, wartet nicht jedes Mal darauf.
describe('Titelliste: eine Liste für alle Seiten', () => {
	beforeEach(() => {
		vi.clearAllMocks();
		vergissTitelListen();
	});

	it('die nächste Seite zeigt die Liste sofort und frischt sie im Hintergrund auf', async () => {
		vi.mocked(holeBuecherListe).mockResolvedValueOnce([{ id: 'a' }]);
		await erstelleTitelListe(() => 'mit').lade();

		const antwort = spaeteAntwort();
		vi.mocked(holeBuecherListe).mockReturnValueOnce(/** @type {any} */ (antwort.versprechen));
		const zweite = erstelleTitelListe(() => 'mit');
		const laden = zweite.lade();

		expect(zweite.sichtLaedt).toBe(false);
		expect(zweite.buecher.map((b) => b.id)).toEqual(['a']);
		antwort.gib([{ id: 'a' }, { id: 'b' }]);
		await laden;
		expect(zweite.buecher.map((b) => b.id)).toEqual(['a', 'b']);
	});

	it('was die Maske auf einer Seite speichert, steht auch auf der anderen', async () => {
		vi.mocked(holeBuecherListe).mockResolvedValueOnce([{ id: 'a' }]);
		const verwaltung = erstelleTitelListe(() => 'mit');
		await verwaltung.lade();

		verwaltung.buecher = [{ id: 'neu' }, ...verwaltung.buecher];

		expect(erstelleTitelListe(() => 'mit').buecher.map((b) => b.id)).toEqual(['neu', 'a']);
	});

	it('die Titel ohne Exemplar sind eine eigene Liste', async () => {
		vi.mocked(holeBuecherListe).mockResolvedValueOnce([{ id: 'a' }]);
		await erstelleTitelListe(() => 'mit').lade();

		const ohne = erstelleTitelListe(() => 'ohne');
		expect(ohne.sichtLaedt).toBe(true);
		expect(ohne.buecher).toEqual([]);
	});

	it('nach dem Abmelden lädt das nächste Konto die Liste selbst', async () => {
		vi.mocked(holeBuecherListe).mockResolvedValueOnce([{ id: 'a' }]);
		const liste = erstelleTitelListe(() => 'mit');
		await liste.lade();

		vergissTitelListen();

		expect(liste.sichtLaedt).toBe(true);
		expect(liste.buecher).toEqual([]);
	});

	it('eine Antwort, die erst nach dem Abmelden kommt, gilt nicht', async () => {
		const antwort = spaeteAntwort();
		vi.mocked(holeBuecherListe).mockReturnValueOnce(/** @type {any} */ (antwort.versprechen));
		const liste = erstelleTitelListe(() => 'mit');
		const laden = liste.lade();

		vergissTitelListen();
		antwort.gib([{ id: 'a' }]);
		await laden;

		expect(liste.buecher).toEqual([]);
		expect(liste.sichtLaedt).toBe(true);
		expect(liste.wirdGeladen).toBe(false);
	});
});

describe('Titelliste: die Rechnung', () => {
	it('legt Neues in der Reihenfolge des Speicherns oben an, das Jüngste zuerst', () => {
		const aenderungen = keineAenderungen();
		const eins = { id: '1' };
		const zwei = { id: '2' };
		merkeAenderungen([], [eins], aenderungen);
		merkeAenderungen([eins], [zwei, eins], aenderungen);
		expect(mitAenderungen([{ id: 'a' }], aenderungen).map((b) => b.id)).toEqual(['2', '1', 'a']);
	});

	it('legt einen Titel, den die Antwort schon kennt, nicht doppelt an', () => {
		const aenderungen = keineAenderungen();
		const neu = { id: 'neu', title: 'von der Maske' };
		merkeAenderungen([], [neu], aenderungen);
		expect(mitAenderungen([{ id: 'a' }, { id: 'neu', title: 'vom Server' }], aenderungen)).toEqual([
			{ id: 'a' },
			neu
		]);
	});

	it('vergisst einen Titel, der während des Ladens angelegt und wieder gelöscht wurde', () => {
		const aenderungen = keineAenderungen();
		const neu = { id: 'neu' };
		merkeAenderungen([], [neu], aenderungen);
		merkeAenderungen([neu], [], aenderungen);
		expect(mitAenderungen([{ id: 'a' }], aenderungen)).toEqual([{ id: 'a' }]);
	});
});
