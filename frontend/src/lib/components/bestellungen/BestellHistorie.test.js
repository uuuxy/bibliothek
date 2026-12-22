import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent, waitFor } from '@testing-library/svelte';

const leitung = vi.hoisted(() => ({
	/** @type {Map<string, Set<() => void>>} */
	hoerer: new Map(),
	/** @param {string} name */
	sende(name) {
		for (const holeNeu of this.hoerer.get(name) ?? []) holeNeu();
	}
}));
vi.mock('../../liveEvents.js', async (original) => ({
	.../** @type {any} */ (await original()),
	abonniereNeuladen: (/** @type {string} */ name, /** @type {() => void} */ holeNeu) => {
		if (!leitung.hoerer.has(name)) leitung.hoerer.set(name, new Set());
		leitung.hoerer.get(name)?.add(holeNeu);
		return () => leitung.hoerer.get(name)?.delete(holeNeu);
	}
}));
vi.mock('../../apiFetch.js', async (original) => ({
	.../** @type {any} */ (await original()),
	apiGet: vi.fn()
}));

import { apiGet } from '../../apiFetch.js';
import { beginneBestellungenVorn } from '../../../inventur/lib/store.svelte.js';
import BestellHistorie from './BestellHistorie.svelte';

// Topf und offene Bestellung überleben die Seite, damit sie nach der Buchakte noch dastehen; vorn
// beginnt sie im Programm über den Router.
beforeEach(() => beginneBestellungenVorn());

const holen = vi.mocked(apiGet);
const SUMMEN = {
	gesamt: 1,
	jahr: 2026,
	betrag_im_jahr: 0,
	exemplare_im_jahr: 2,
	offene_bestaetigungen: 0,
	mails_gescheitert: 0,
	nach_mittel: []
};
/** @param {string} lieferant @param {string} mittel */
const bestellung = (lieferant, mittel) => ({
	id: lieferant,
	bestelldatum: '2026-10-01T08:00:00Z',
	lieferant_name: lieferant,
	lieferant_email: 'handel@example.org',
	kundennummer: '',
	mittel,
	anzahl_exemplare: 2,
	gesamtbetrag: 0
});

describe('BestellHistorie', () => {
	beforeEach(() => vi.clearAllMocks());

	// Leer heißt leer, ein Ladefehler heißt Ladefehler: Vorher blieb „Lade Bestellhistorie…"
	// für immer stehen, und nach einem gescheiterten Nachladen stand die alte Liste unter dem
	// neuen Filter.
	it('zeigt nach einem gescheiterten Laden den Ladefehler mit dem Weg zurück', async () => {
		holen.mockRejectedValue(new Error('Server nicht erreichbar'));
		const screen = render(BestellHistorie);

		const meldung = await screen.findByRole('alert');
		expect(meldung.textContent).toContain('Bestellhistorie nicht geladen');
		expect(screen.queryByText(/Lade Bestellhistorie/)).toBeNull();
		expect(screen.queryByText(/Noch keine Bestellungen aufgegeben/)).toBeNull();

		holen.mockReset();
		holen.mockImplementation(async (url) =>
			String(url).includes('uebersicht') ? SUMMEN : [bestellung('Buchhandlung Nord', 'land')]
		);
		await fireEvent.click(screen.getByRole('button', { name: 'Erneut versuchen' }));
		expect(await screen.findByText('Buchhandlung Nord')).toBeTruthy();
	});

	// Im Barrierebaum stand „Keine Bestellung wartet", obwohl der Abruf gar nicht geantwortet hatte.
	it('behauptet weder beim Laden noch nach einem Fehler, dass keine Bestellung wartet', async () => {
		holen.mockRejectedValue(new Error('Server nicht erreichbar'));
		const screen = render(BestellHistorie);
		expect(screen.queryByText(/Keine Bestellung wartet/)).toBeNull();

		await screen.findByRole('alert');
		expect(screen.queryByText(/Keine Bestellung wartet/)).toBeNull();

		holen.mockReset();
		holen.mockImplementation(async (url) => (String(url).includes('uebersicht') ? SUMMEN : []));
		await fireEvent.click(screen.getByRole('button', { name: 'Erneut versuchen' }));
		expect(await screen.findByText(/Keine Bestellung wartet/)).toBeTruthy();
	});

	// Zwei Filterwechsel kurz nacheinander: Es gilt die Antwort auf den jüngsten, auch wenn
	// die ältere später eintrifft.
	it('lässt eine späte Antwort auf den vorigen Filter die Liste nicht ersetzen', async () => {
		/** @type {(liste: any[]) => void} */
		let landFertig = () => {};
		holen.mockImplementation((url) => {
			const adresse = String(url);
			if (adresse.includes('uebersicht')) return Promise.resolve(SUMMEN);
			if (adresse.includes('mittel=land')) return new Promise((fertig) => (landFertig = fertig));
			if (adresse.includes('mittel=schultraeger'))
				return Promise.resolve([bestellung('Buchhandlung Süd', 'schultraeger')]);
			return Promise.resolve([bestellung('Buchhandlung Nord', 'land')]);
		});
		const screen = render(BestellHistorie);
		await screen.findByText('Buchhandlung Nord');

		await fireEvent.click(screen.getByRole('button', { name: 'Lernmittelfreiheit · Land' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Schülerbücherei · Schulträger' }));
		await screen.findByText('Buchhandlung Süd');

		landFertig([bestellung('Späte Antwort', 'land')]);
		await waitFor(() => expect(holen.mock.calls.length).toBeGreaterThanOrEqual(6));
		await Promise.resolve();

		expect(screen.queryByText('Späte Antwort')).toBeNull();
		expect(screen.getByText('Buchhandlung Süd')).toBeTruthy();
	});
});

// Aus einem Titel der Bestellung geht die Buchakte auf, und sie baut die Seite ab.
describe('BestellHistorie: beim Wiederkommen', () => {
	it('steht die Bestellung noch offen, und dahinter gilt der gewählte Topf', async () => {
		vi.clearAllMocks();
		const eine = { ...bestellung('Buchhandlung Nord', 'land'), mit_bestaetigung: true };
		const detail = { ...eine, positionen: [], exemplare: [], link_aktiv: true };
		holen.mockImplementation(async (url) => {
			if (String(url).includes('uebersicht')) return SUMMEN;
			return String(url) === `/api/bestellhistorie/${eine.id}` ? detail : [eine];
		});
		const seite = render(BestellHistorie);
		await seite.findByText('Buchhandlung Nord');
		await fireEvent.click(seite.getByRole('button', { name: 'Lernmittelfreiheit · Land' }));
		await fireEvent.click(seite.getByRole('button', { name: /Bestellung öffnen/ }));
		await seite.findByText('Warten auf den Händler');
		seite.unmount();

		holen.mockClear();
		const wieder = render(BestellHistorie);
		await wieder.findByText('Warten auf den Händler');
		await fireEvent.click(wieder.getByRole('button', { name: 'Zurück zur Bestellhistorie' }));
		await wieder.findByRole('button', { name: /Bestellung öffnen/ });
		expect(
			wieder.getByRole('button', { name: 'Lernmittelfreiheit · Land' }).getAttribute('aria-pressed')
		).toBe('true');
		const listen = holen.mock.calls
			.map(([url]) => String(url))
			.filter((url) => /historie(\?|$)/.test(url));
		expect(new Set(listen)).toEqual(new Set(['/api/bestellhistorie?mittel=land']));
	});
});

// Die Zeile über der Liste sagt, ob sie alles zeigt. Beim gefilterten Blick zählt die Zahl des
// Topfes: Sonst stünde über einer vollständigen Liste „1 von 137 Bestellungen“.
describe('BestellHistorie: die Liste zeigt nicht alles', () => {
	beforeEach(() => vi.clearAllMocks());

	it('zählt ohne Filter alle Bestellungen, mit Filter die des Topfes', async () => {
		holen.mockImplementation(async (url) =>
			String(url).includes('uebersicht')
				? { ...SUMMEN, gesamt: 137, nach_mittel: [{ mittel: 'land', gesamt: 1 }] }
				: [bestellung('Buchhandlung Nord', 'land')]
		);
		const screen = render(BestellHistorie);
		expect(await screen.findByText(/Die neuesten 1 von 137 Bestellungen\./)).toBeTruthy();

		await fireEvent.click(screen.getByRole('button', { name: 'Lernmittelfreiheit · Land' }));

		await waitFor(() => expect(screen.queryByText(/Die neuesten/)).toBeNull());
	});

	// Die übernommenen Alt-Bestellungen liegen alle in früheren Jahren. Zählte die Aufteilung
	// alle Jahre, stünde unter den Ausgaben des Jahres jedes Jahr „ohne Zuordnung: 0".
	it('teilt nur auf Töpfe auf, aus denen in diesem Jahr bestellt wurde', async () => {
		const imJahr = {
			mittel: 'land',
			gesamt: 3,
			anzahl_im_jahr: 1,
			betrag_im_jahr: 50,
			exemplare_im_jahr: 5
		};
		const nurFrueher = {
			mittel: '',
			gesamt: 300,
			anzahl_im_jahr: 0,
			betrag_im_jahr: 0,
			exemplare_im_jahr: 0
		};
		holen.mockImplementation(async (url) =>
			String(url).includes('uebersicht')
				? { ...SUMMEN, gesamt: 303, nach_mittel: [imJahr, nurFrueher] }
				: [bestellung('Buchhandlung Nord', 'land')]
		);
		const screen = render(BestellHistorie);
		expect(await screen.findByText('Buchhandlung Nord')).toBeTruthy();

		expect(screen.queryByText(/ohne Zuordnung:/)).toBeNull();
	});
});

// Bestätigt ein Händler, während die Liste offen ist, wechselt der Chip ohne Zutun.
describe('BestellHistorie: der Stand kommt, während die Liste offen ist', () => {
	const wartet = { ...bestellung('Buchhandlung Nord', 'land'), mit_bestaetigung: true };
	const bestaetigt = { ...wartet, bestaetigt_am: '2026-10-12T10:00:00Z' };
	/** @param {any[]} liste @param {object} [summen] */
	const antworte = (liste, summen = SUMMEN) =>
		holen.mockImplementation(async (url) => (String(url).includes('uebersicht') ? summen : liste));
	const listenAbrufe = () =>
		holen.mock.calls.filter(
			([url]) => String(url).startsWith('/api/bestellhistorie?') || url === '/api/bestellhistorie'
		).length;

	beforeEach(() => {
		vi.clearAllMocks();
		leitung.hoerer.clear();
	});

	// Dieselbe Zeile, nicht nur derselbe Text: Eine neu aufgebaute Liste nähme der Zeile den Fokus.
	it('wechselt den Chip und die Zahl im Kopf, ohne die Liste auszutauschen', async () => {
		const zeile = () =>
			screen.getByRole('button', { name: /Buchhandlung Nord.*Bestellung öffnen/ });
		antworte([wartet], { ...SUMMEN, offene_bestaetigungen: 1, mails_gescheitert: 1 });
		const screen = render(BestellHistorie);
		await screen.findByText('Wartet auf Händler');
		expect(
			screen.getByText('1 Bestellung wartet noch auf die Bestätigung des Händlers')
		).toBeTruthy();
		expect(screen.getByText('1 Bestellmail ist nicht rausgegangen')).toBeTruthy();
		const vorher = zeile();

		antworte([bestaetigt]);
		leitung.sende('bestellstand');

		expect(screen.queryByText(/Lade Bestellhistorie/)).toBeNull();
		expect(await screen.findByText('Bestätigt · 12.10.')).toBeTruthy();
		expect(screen.queryByText('Wartet auf Händler')).toBeNull();
		expect(screen.queryByText(/wartet noch|nicht rausgegangen/)).toBeNull();
		expect(zeile()).toBe(vorher);
	});

	// Die Liste zeigt weiter, was sie weiß, und apiGet nennt den Fehler. Ein Kasten „nicht geladen"
	// anstelle der Liste, nur weil das Auffrischen im Hintergrund scheiterte, nähme die Arbeit weg.
	it('scheitert das Auffrischen, bleibt die Liste stehen', async () => {
		antworte([wartet]);
		const screen = render(BestellHistorie);
		await screen.findByText('Buchhandlung Nord');

		holen.mockRejectedValue(new Error('Server nicht erreichbar'));
		leitung.sende('bestellstand');
		await new Promise((fertig) => setTimeout(fertig));

		expect(screen.getByText('Buchhandlung Nord')).toBeTruthy();
		expect(screen.queryByRole('alert')).toBeNull();
	});

	// Danach holt die Leitung nach (liveEvents.js); die Ansicht sagt ihr, ob die Antwort kam.
	it('meldet der Leitung, ob die Antwort kam', async () => {
		antworte([wartet]);
		const screen = render(BestellHistorie);
		await screen.findByText('Buchhandlung Nord');
		const holeNeu = () => [...(leitung.hoerer.get('bestellstand') ?? [])][0]();

		expect(await holeNeu()).toBe(true);

		holen.mockRejectedValue(new Error('Server nicht erreichbar'));
		expect(await holeNeu()).toBe(false);
	});

	// Unter dem neuen Filter stünde sonst die Liste des vorigen Topfes.
	it('scheitert der Wechsel des Filters, steht die alte Liste nicht unter dem neuen', async () => {
		antworte([wartet]);
		const screen = render(BestellHistorie);
		await screen.findByText('Buchhandlung Nord');

		holen.mockRejectedValue(new Error('Server nicht erreichbar'));
		await fireEvent.click(screen.getByRole('button', { name: 'Lernmittelfreiheit · Land' }));

		expect(await screen.findByRole('alert')).toBeTruthy();
		expect(screen.queryByText('Buchhandlung Nord')).toBeNull();
	});

	it('hinter einer geöffneten Bestellung lädt nur sie neu, der Rückweg dann die Liste', async () => {
		antworte([wartet]);
		const screen = render(BestellHistorie);
		await screen.findByText('Buchhandlung Nord');
		const detail = { ...wartet, positionen: [], exemplare: [], link_aktiv: true };
		holen.mockImplementation(async (url) =>
			String(url) === `/api/bestellhistorie/${wartet.id}` ? detail : [wartet]
		);
		await fireEvent.click(
			screen.getByRole('button', { name: /Buchhandlung Nord.*Bestellung öffnen/ })
		);
		await screen.findByText('Warten auf den Händler');
		const liste = listenAbrufe();
		const alle = holen.mock.calls.length;

		leitung.sende('bestellstand');

		await waitFor(() => expect(holen.mock.calls).toHaveLength(alle + 1));
		expect(holen.mock.calls.at(-1)?.[0]).toBe(`/api/bestellhistorie/${wartet.id}`);
		expect(listenAbrufe()).toBe(liste);
	});

	it('hört nach dem Verlassen nicht mehr zu', async () => {
		antworte([wartet]);
		const screen = render(BestellHistorie);
		await screen.findByText('Buchhandlung Nord');
		expect(leitung.hoerer.get('bestellstand')?.size).toBe(1);

		screen.unmount();

		expect(leitung.hoerer.get('bestellstand')?.size).toBe(0);
	});
});
