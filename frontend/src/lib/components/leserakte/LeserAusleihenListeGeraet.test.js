import { describe, it, expect } from 'vitest';
import { render } from '@testing-library/svelte';
import LeserAusleihenListe from './LeserAusleihenListe.svelte';
import LeserAusleihenKarte from './LeserAusleihenKarte.svelte';

// Ein verliehenes Gerät steht in der Akte wie ein Buch: zurückgeben und Verlust oder Schaden
// melden gehen wie beim Buch (OFFEN 5.202 entschieden: das Gerät wird ausgesondert).
describe('Ausleihliste: Gerät', () => {
	/** @param {boolean} geraet */
	const zeile = (geraet) => ({
		id: 'x-1',
		ausleihe_id: 'a-1',
		barcode_id: 'G-1',
		titel: geraet ? 'iPad 9' : 'Der Zauberberg',
		ist_geraet: geraet,
		ausgeliehen_am: '2026-11-01T10:00:00Z',
		rueckgabe_frist: '2026-11-15T10:00:00Z'
	});
	const aktionen = { onReturnClick: () => {}, onDamageClick: () => {} };

	it('bietet am Gerät „Verlust oder Schaden melden“ und nennt die Rückgabe des Geräts', () => {
		const screen = render(LeserAusleihenListe, { ausleihen: [zeile(true)], ...aktionen });
		expect(screen.getByRole('button', { name: 'Verlust oder Schaden melden' })).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Gerät zurückgeben' })).toBeTruthy();
	});

	it('nennt am Buch die gedruckte Nummer des alten Etiketts, am Gerät dessen Barcode', () => {
		const screen = render(LeserAusleihenListe, {
			ausleihen: [
				{ ...zeile(false), barcode_id: '7688700012351' },
				{ ...zeile(true), id: 'x-2' }
			],
			...aktionen
		});
		expect(screen.getByRole('cell', { name: '76887' })).toBeTruthy();
		expect(screen.getByRole('cell', { name: 'G-1' })).toBeTruthy();
		expect(screen.getByText('Der Zauberberg').getAttribute('data-tip')).toMatch(/ · 76887$/);
	});

	it('behält am Buch beide Aktionen', () => {
		const screen = render(LeserAusleihenListe, { ausleihen: [zeile(false)], ...aktionen });
		expect(screen.getByRole('button', { name: 'Verlust oder Schaden melden' })).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Buch zurückgeben' })).toBeTruthy();
	});

	// Zu einem Gerät gibt es kein Cover; der Knopf dafür öffnete nur einen Platzhalter.
	it('zeigt am Gerät das Gerätesymbol statt eines Covers, am Buch das Cover', () => {
		const geraet = render(LeserAusleihenListe, { ausleihen: [zeile(true)], ...aktionen });
		expect(geraet.queryByRole('button', { name: /^Cover von/ })).toBeNull();
		expect(geraet.container.querySelector('tbody [data-icon="devices"]')).not.toBeNull();
		geraet.unmount();

		const buch = render(LeserAusleihenListe, { ausleihen: [zeile(false)], ...aktionen });
		expect(buch.getByRole('button', { name: 'Cover von Der Zauberberg anzeigen' })).toBeTruthy();
	});

	it('zeigt am Buch das gespeicherte Cover, ein fremdes über den eigenen Server', () => {
		const buch = render(LeserAusleihenListe, {
			ausleihen: [{ ...zeile(false), isbn: '9783120000001', cover_url: 'https://c.invalid/z.jpg' }]
		});
		expect(buch.container.querySelector('tbody img')?.getAttribute('src')).toBe(
			'/api/images/cover?isbn=9783120000001&url=https%3A%2F%2Fc.invalid%2Fz.jpg'
		);
	});

	// 56 px, das Maß von M3 für das Bild in einer Listenzeile. Das Gerät hält denselben Platz frei,
	// damit die Titel bündig stehen.
	it('zeigt das Cover in 56 px und hält dem Gerät denselben Platz frei', () => {
		const buch = render(LeserAusleihenListe, { ausleihen: [zeile(false)] });
		const cover = buch.getByRole('button', { name: /^Cover von/ }).firstElementChild;
		expect(cover?.className).toMatch(/(^| )h-14( |$)/);
		expect(cover?.className).toMatch(/(^| )aspect-2\/3( |$)/);
		buch.unmount();

		const geraet = render(LeserAusleihenListe, { ausleihen: [zeile(true)] });
		const platz = geraet.container.querySelector('tbody [data-icon="devices"]')?.parentElement;
		expect(platz?.className).toMatch(/(^| )h-14( |$)/);
		expect(platz?.className).toMatch(/(^| )aspect-2\/3( |$)/);
	});

	it('die Karte zeigt die Liste; ohne Ausleihen steht dort der Leerzustand', () => {
		const voll = render(LeserAusleihenKarte, {
			ausleihen: [zeile(false), { ...zeile(true), id: 'x-2', ausleihe_id: 'a-2' }]
		});
		expect(voll.getByRole('table', { name: 'Ausleihen' })).toBeTruthy();
		// Die Zahl steht einmal, neben den Reitern (LeserakteReiter).
		expect(voll.queryByText('2 Ausleihen')).toBeNull();
		voll.unmount();

		const leer = render(LeserAusleihenKarte, { ausleihen: [] });
		expect(leer.queryByRole('table')).toBeNull();
		expect(leer.getByText('Keine Ausleihen')).toBeTruthy();
	});
});
