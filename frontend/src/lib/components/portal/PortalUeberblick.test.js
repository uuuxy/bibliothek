import { describe, it, expect, vi } from 'vitest';
import { render, screen, fireEvent, within } from '@testing-library/svelte';
import PortalUeberblick from './PortalUeberblick.svelte';

// Kamen die eigenen Reservierungen nicht, steht der Grund da. „Zurzeit wartet keine Reservierung"
// hieße, es gebe keine, und lüde dazu ein, denselben Satz noch einmal zu reservieren.
describe('PortalUeberblick: die eigenen Reservierungen kommen nicht', () => {
	it('zeigt den Grund statt „Zurzeit wartet keine Reservierung“ und lädt auf Wunsch neu', async () => {
		const onerneut = vi.fn();
		render(PortalUeberblick, {
			props: { reservierungen: [], ladefehler: 'Keine Verbindung zum Server', onerneut }
		});

		expect(screen.getByText('Deine Reservierungen konnten nicht geladen werden')).toBeTruthy();
		expect(screen.getByText('Keine Verbindung zum Server')).toBeTruthy();
		expect(screen.queryByText(/Zurzeit wartet keine Reservierung/)).toBeNull();

		await fireEvent.click(screen.getByRole('button', { name: 'Erneut versuchen' }));
		expect(onerneut).toHaveBeenCalled();
	});

	it('sagt ohne Fehler und ohne Reservierungen, dass keine wartet', () => {
		render(PortalUeberblick, { props: { reservierungen: [] } });
		expect(screen.getByText(/Zurzeit wartet keine Reservierung/)).toBeTruthy();
	});
});

// „Ist mein Satz durch?" heißt im Regal: welches Buch. Beide Listen zeigen es, dazu Klasse und Stand.
describe('PortalUeberblick: die eigenen Reservierungen', () => {
	const ZEILE = {
		id: 'r1',
		titel: 'Tschick',
		isbn: '9783120000001',
		cover_url: 'https://c.invalid/t.jpg',
		klasse: '8G3',
		anzahl: 28,
		erledigt: false,
		erstellt_am: '01.12.2026'
	};
	/** @param {Record<string, any>} felder */
	const zeile = (felder) => {
		render(PortalUeberblick, { props: { reservierungen: [{ ...ZEILE, ...felder }] } });
		return screen.getByRole('listitem');
	};
	/** @param {HTMLElement} el */
	const text = (el) => el.textContent?.replace(/\s+/g, ' ').trim();

	it.each([
		['offen', {}],
		['bereitgestellt', { erledigt: true, erledigt_am: '02.12.2026' }]
	])('zeigt das Cover: %s', (_, felder) => {
		const li = zeile(felder);
		expect(within(li).getByRole('button', { name: 'Cover von Tschick anzeigen' })).toBeTruthy();
		expect(li.querySelector('img')?.getAttribute('src')).toBe(
			'/api/images/cover?isbn=9783120000001&url=https%3A%2F%2Fc.invalid%2Ft.jpg'
		);
	});

	it('nennt an der offenen Klasse, Menge und Tag', () => {
		expect(text(zeile({}))).toContain('Tschick Klasse 8G3 · 28 Stück · seit 01.12.2026');
	});

	it('nennt an der bereitgestellten die Antwort der Bibliothek und den Tag', () => {
		const li = zeile({
			erledigt: true,
			erledigt_notiz: 'hinter der Theke',
			erledigt_am: '02.12.2026'
		});
		expect(text(li)).toContain('Klasse 8G3 · Bibliothek: „hinter der Theke“');
		expect(li.querySelector('[data-chip]')?.textContent?.trim()).toBe('bereit · 02.12.2026');
		expect(li.querySelector('[data-chip]')?.className).toContain('bg-success-container');
	});

	// Reservierungen aus der Zeit vor dem Zeitpunkt des Abschlusses haben keinen Tag.
	it('sagt ohne Tag nur „bereit“', () => {
		expect(zeile({ erledigt: true }).querySelector('[data-chip]')?.textContent?.trim()).toBe(
			'bereit'
		);
	});
});
