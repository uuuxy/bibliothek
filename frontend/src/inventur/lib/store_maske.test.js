import { describe, it, expect, beforeEach } from 'vitest';
import {
	akteUnterMaske,
	appState,
	beginneKatalogVorn,
	kehreZurueckAusMaske,
	oeffneMaske,
	vergissGesuchtes,
	vergissTitel
} from './store.svelte.js';
import { uiStore } from '../../lib/stores/uiStore.svelte.js';

// Woher die Maske der Titel-Verwaltung aufging (appState.maskeAus) und wohin sie zurückführt. Dass
// jedes Schließen den Weg nimmt, prüft TitelVerwaltung.rueckweg.test.js, den Rollstand der Browser.

const BUCH = { id: 'a', title: 'Mathe 9' };

beforeEach(() => {
	vergissGesuchtes();
	beginneKatalogVorn();
	uiStore.verlasseOhneRueckfrage('media_catalog');
	uiStore.buchakteAus = 'kiosk';
});

describe('Maske der Titel-Verwaltung: der Weg zurück', () => {
	it('vom Stift in „Suche & Filter“ in die Suche', () => {
		oeffneMaske(BUCH);
		expect([appState.katalogReiter, appState.bookToEdit, akteUnterMaske()]).toEqual([
			'admin',
			BUCH,
			false
		]);

		kehreZurueckAusMaske();
		expect([uiStore.activeTab, appState.katalogReiter, appState.maskeAus]).toEqual([
			'media_catalog',
			'catalog',
			null
		]);
	});

	it('aus der Buchakte in dieselbe Akte; solange die Maske offen ist, liegt die Akte darunter', () => {
		oeffneMaske(BUCH, 'a');
		expect(akteUnterMaske()).toBe(true);

		kehreZurueckAusMaske();
		expect([uiStore.activeTab, appState.activeBookId, appState.katalogReiter]).toEqual([
			'book_detail',
			'a',
			'catalog'
		]);
		expect(akteUnterMaske()).toBe(false);
	});

	it('ist der Titel der Akte gelöscht, dorthin, wohin ihr Pfeil führte', () => {
		oeffneMaske(BUCH, 'a');
		vergissTitel(['a']);
		expect(akteUnterMaske()).toBe(true);

		kehreZurueckAusMaske();
		expect([uiStore.activeTab, appState.activeBookId]).toEqual(['kiosk', null]);
	});

	it('ging ein anderer Titel in ihm auf, in seine Akte', () => {
		oeffneMaske(BUCH, 'a');
		vergissTitel(['b']);

		kehreZurueckAusMaske();
		expect([uiStore.activeTab, appState.activeBookId]).toEqual(['book_detail', 'a']);
	});

	it('ohne Herkunft bleibt die Titel-Verwaltung stehen', () => {
		appState.katalogReiter = 'admin';
		kehreZurueckAusMaske();
		expect([uiStore.activeTab, appState.katalogReiter]).toEqual(['media_catalog', 'admin']);
	});

	it('auf einer anderen Seite liegt keine Akte unter der Maske', () => {
		oeffneMaske(BUCH, 'a');
		uiStore.verlasseOhneRueckfrage('kiosk');
		expect(akteUnterMaske()).toBe(false);
	});
});
