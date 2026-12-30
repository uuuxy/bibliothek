import { describe, it, expect, vi, afterEach } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';
import OpacSuche from './OpacSuche.svelte';
import { programmstand } from '../../stores/programmstand.svelte.js';
import { schule } from '../../stores/schule.svelte.js';

// Der öffentliche Katalog zeigt höchstens 50 Titel (internal/api/portal/opac.go). Bis zum 23.09.2026 stand
// über der Liste dann „50 Treffer" — die Kappung des Servers, nicht die Zahl der Bücher.
// Seitdem nennt der Server alle im Kopf X-Treffer-Gesamt.

/** @param {number} anzahl @param {number} gesamt */
function antwort(anzahl, gesamt) {
	const titel = Array.from({ length: anzahl }, (_, i) => ({
		id: `t${i}`,
		titel: `Buch ${i}`,
		autor: '',
		verfuegbar: 1,
		gesamt: 1
	}));
	return {
		ok: true,
		json: async () => titel,
		headers: new Headers({ 'X-Treffer-Gesamt': String(gesamt) })
	};
}

/** Beim Öffnen holt der Katalog den Namen der Schule und die neuen Bücher; jede andere Anfrage ist
 *  eine Suche.
 *  @param {(...angaben: any[]) => Promise<any>} abruf @param {string} [name]
 *  @param {() => Promise<any>} [neu] */
function stelleSuche(abruf, name = 'Testschule', neu = async () => antwort(0, 0)) {
	const schule = { name, strasse: 'Schulweg 1', plz: '12345', ort: 'Musterstadt' };
	vi.stubGlobal('fetch', async (/** @type {string} */ url, /** @type {any} */ optionen) => {
		if (url === '/api/public/opac/neu') return neu();
		return url === '/api/public/schule'
			? { ok: true, json: async () => schule, headers: new Headers() }
			: abruf(url, optionen);
	});
}

/** @param {any} screen @param {string} text */
async function suche(screen, text) {
	// Erst die Antwort über die Schule öffnet den Katalog.
	await vi.advanceTimersByTimeAsync(0);
	await fireEvent.input(screen.getByRole('searchbox', { name: 'Im Medienkatalog suchen' }), {
		target: { value: text }
	});
	await vi.advanceTimersByTimeAsync(400);
}

afterEach(() => {
	schule.name = '';
});

describe('OpacSuche: Zahl der Treffer', () => {
	afterEach(() => {
		vi.useRealTimers();
		vi.unstubAllGlobals();
	});

	it('nennt die Gesamtzahl, wenn der Katalog bei 50 abschneidet', async () => {
		vi.useFakeTimers();
		stelleSuche(vi.fn(async () => antwort(50, 312)));
		const screen = render(OpacSuche);
		await suche(screen, 'Buch');
		expect(screen.getByText(/50 von 312 Treffern/)).toBeTruthy();
	});

	it('schreibt die Zahl allein, wenn alle Treffer da sind', async () => {
		vi.useFakeTimers();
		stelleSuche(vi.fn(async () => antwort(3, 3)));
		const screen = render(OpacSuche);
		await suche(screen, 'Buch');
		expect(screen.getByText('3 Treffer')).toBeTruthy();
		expect(screen.queryByText(/von 312 Treffern/)).toBeNull();
	});
});

// Reihe und Sprache stehen zwischen Autor und Bestand, jede nur, wo der Server sie nennt.
describe('OpacSuche: Reihe und Sprache', () => {
	afterEach(() => {
		vi.useRealTimers();
		vi.unstubAllGlobals();
	});

	it('zeigt beide Zeilen am Treffer, der sie trägt, und sonst keine', async () => {
		vi.useFakeTimers();
		const basis = { autor: 'Erika Muster', verfuegbar: 2, gesamt: 2 };
		stelleSuche(
			vi.fn(async () => ({
				ok: true,
				json: async () => [
					{ ...basis, id: 'a', titel: 'Buch A', reihe: 'EinFach Deutsch' },
					{ ...basis, id: 'b', titel: 'Buch B', sprache: 'Deutsch, Türkisch' },
					{ ...basis, id: 'c', titel: 'Buch C' }
				],
				headers: new Headers({ 'X-Treffer-Gesamt': '3' })
			}))
		);
		const screen = render(OpacSuche);
		await suche(screen, 'Buch');

		const zeilen = ['Buch A', 'Buch B', 'Buch C'].map((titel) =>
			[
				.../** @type {HTMLElement} */ (
					screen.getByRole('heading', { name: titel }).parentElement
				).querySelectorAll('p')
			].map((p) => p.textContent)
		);
		expect(zeilen).toEqual([
			['Erika Muster', 'Reihe: EinFach Deutsch', '2 von 2 verfügbar'],
			['Erika Muster', 'Sprache: Deutsch, Türkisch', '2 von 2 verfügbar'],
			['Erika Muster', '2 von 2 verfügbar']
		]);
	});
});

// Der Katalog hat keine Anmeldung und keine Live-Leitung: Von einem Update erfährt ein offenes
// Fenster nur aus der Antwort auf die Suche.
describe('OpacSuche: neue Fassung', () => {
	afterEach(() => {
		vi.useRealTimers();
		vi.unstubAllGlobals();
		programmstand.eigener = '';
		programmstand.server = '';
	});

	it('zeigt nach der Suche den Hinweis, wenn der Server einen anderen Stand nennt', async () => {
		vi.useFakeTimers();
		programmstand.eigener = '/assets/index-alt111.js';
		const res = antwort(3, 3);
		res.headers.set('X-Oberflaechenstand', '/assets/index-neu222.js');
		stelleSuche(vi.fn(async () => res));
		const screen = render(OpacSuche);
		expect(screen.queryByRole('status')).toBeNull();

		await suche(screen, 'Buch');
		expect(screen.getByRole('status').textContent).toContain(
			'Eine neue Fassung des Programms ist eingespielt'
		);
		expect(screen.getByText('3 Treffer')).toBeTruthy();
	});
});

// Scheiterte die Suche, stand „Keine Titel gefunden" da: Der Katalog hätte das Buch nicht,
// während nur der Server nicht antwortete.
describe('OpacSuche: die Suche scheitert', () => {
	afterEach(() => {
		vi.useRealTimers();
		vi.unstubAllGlobals();
	});

	it('nennt den Grund des Servers statt „Keine Titel gefunden" und sucht auf Wunsch neu', async () => {
		vi.useFakeTimers();
		const abruf = vi.fn(async () => ({
			ok: false,
			status: 503,
			headers: new Headers(),
			text: async () => JSON.stringify({ error: 'Die Datenbank antwortet nicht' })
		}));
		stelleSuche(abruf);
		const screen = render(OpacSuche);
		await suche(screen, 'Buch');

		expect(screen.getByText('Katalog nicht geladen')).toBeTruthy();
		expect(screen.getByText('Die Datenbank antwortet nicht')).toBeTruthy();
		expect(screen.queryByText('Keine Titel gefunden')).toBeNull();

		abruf.mockImplementation(async () => /** @type {any} */ (antwort(3, 3)));
		await fireEvent.click(screen.getByRole('button', { name: 'Erneut versuchen' }));
		await vi.waitFor(() => expect(screen.getByText('3 Treffer')).toBeTruthy());
		expect(screen.queryByText('Katalog nicht geladen')).toBeNull();
	});

	it('sagt ohne Netz auf Deutsch, dass der Server nicht erreichbar ist', async () => {
		vi.useFakeTimers();
		stelleSuche(
			vi.fn(async () => {
				throw new TypeError('Failed to fetch');
			})
		);
		const screen = render(OpacSuche);
		await suche(screen, 'Buch');

		expect(screen.getByText('Keine Verbindung zum Server')).toBeTruthy();
		expect(screen.queryByText(/Failed to fetch/)).toBeNull();
		expect(screen.queryByText('Keine Titel gefunden')).toBeNull();
	});
});

// Eine langsame ältere Suche kam nach einer neueren an und überschrieb deren Treffer: Wer „Ma“
// tippte, kurz wartete und „Mathematik 7“ fertig schrieb, sah am Ende die Treffer für „Ma“.
describe('OpacSuche: Reihenfolge der Antworten', () => {
	afterEach(() => {
		vi.useRealTimers();
		vi.unstubAllGlobals();
	});

	it('zeigt die Treffer der neuesten Suche, auch wenn eine ältere später antwortet', async () => {
		vi.useFakeTimers();
		/** @type {(wert: any) => void} */
		let alteAntwort = () => {};
		const titel = (/** @type {string} */ name) => ({
			ok: true,
			json: async () => [{ id: name, titel: name, autor: '', verfuegbar: 1, gesamt: 1 }],
			headers: new Headers({ 'X-Treffer-Gesamt': '1' })
		});
		stelleSuche(
			vi
				.fn()
				.mockImplementationOnce(() => new Promise((erfuelle) => (alteAntwort = erfuelle)))
				.mockImplementationOnce(async () => titel('Mathematik 7 Arbeitsheft'))
		);
		const screen = render(OpacSuche);
		await suche(screen, 'Ma');
		await suche(screen, 'Mathematik 7');
		expect(screen.getByRole('heading', { name: 'Mathematik 7 Arbeitsheft' })).toBeTruthy();

		alteAntwort(titel('Malbuch'));
		await vi.advanceTimersByTimeAsync(0);
		expect(screen.queryByRole('heading', { name: 'Malbuch' })).toBeNull();
		expect(screen.getByRole('heading', { name: 'Mathematik 7 Arbeitsheft' })).toBeTruthy();
	});

	it('zeigt unter dem geleerten Feld sofort keine Treffer mehr, auch keine verspäteten', async () => {
		vi.useFakeTimers();
		/** @type {(wert: any) => void} */
		let spaeteAntwort = () => {};
		stelleSuche(
			vi
				.fn()
				.mockImplementationOnce(async () => antwort(3, 3))
				.mockImplementationOnce(() => new Promise((erfuelle) => (spaeteAntwort = erfuelle)))
		);
		const screen = render(OpacSuche);
		const leere = () =>
			fireEvent.input(screen.getByRole('searchbox', { name: 'Im Medienkatalog suchen' }), {
				target: { value: '' }
			});
		await suche(screen, 'Buch');
		expect(screen.getByText('3 Treffer')).toBeTruthy();
		await leere();
		expect(screen.queryByText('3 Treffer')).toBeNull();

		await suche(screen, 'Buch');
		await leere();
		spaeteAntwort(antwort(3, 3));
		await vi.advanceTimersByTimeAsync(100);
		expect(screen.queryByText('3 Treffer')).toBeNull();
	});
});

// Zwischen Tippen und Anfrage liegen 400 ms. Der Satz der Suche davor stünde sonst zum neuen Wort da.
describe('OpacSuche: „Keine Titel gefunden“', () => {
	afterEach(() => {
		vi.useRealTimers();
		vi.unstubAllGlobals();
	});

	it('gilt der Suche davor und geht mit dem nächsten Tastendruck', async () => {
		vi.useFakeTimers();
		stelleSuche(vi.fn(async () => antwort(0, 0)));
		const screen = render(OpacSuche);
		await suche(screen, 'Xyz');
		expect(screen.getByText('Keine Titel gefunden')).toBeTruthy();

		await fireEvent.input(screen.getByRole('searchbox'), { target: { value: 'Mathe' } });
		expect(screen.queryByText('Keine Titel gefunden')).toBeNull();
		await vi.advanceTimersByTimeAsync(400);
		expect(screen.getByText('Keine Titel gefunden')).toBeTruthy();
	});

	it('was gefunden ist, bleibt beim Weitertippen stehen', async () => {
		vi.useFakeTimers();
		stelleSuche(vi.fn(async () => antwort(1, 1)));
		const screen = render(OpacSuche);
		await suche(screen, 'Buch');
		await fireEvent.input(screen.getByRole('searchbox'), { target: { value: 'Buch 1' } });
		expect(screen.getByRole('heading', { name: 'Buch 0' })).toBeTruthy();
	});
});

describe('OpacSuche: Name der Schule', () => {
	afterEach(() => {
		vi.unstubAllGlobals();
	});

	it.each([
		['steht oben auf der Seite', 'Testschule', 'Testschule'],
		['heißt ohne Angabe in den Einstellungen „Schulbibliothek“', '', 'Schulbibliothek']
	])('%s', async (_, name, erwartet) => {
		stelleSuche(async () => antwort(0, 0), name);
		const screen = render(OpacSuche);
		await vi.waitFor(() =>
			expect(screen.getByRole('heading', { level: 1 }).textContent).toBe(erwartet)
		);
	});
});
