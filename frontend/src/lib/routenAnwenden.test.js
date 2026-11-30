import { describe, it, expect, beforeEach, afterEach } from 'vitest';
import { applyPathToState, currentTargetPath } from './routenAnwenden.js';
import { uiStore } from './stores/uiStore.svelte.js';
import { appState, beginneKatalogVorn } from '../inventur/lib/store.svelte.js';

// Die Signaturen hatten einmal eine eigene Seite. Ein alter Link oder ein Lesezeichen führt in den
// Reiter des Medienkatalogs, statt an die Theke.
describe('Adresse → Bildschirm: /signaturen', () => {
	const zuruecksetzen = () => {
		beginneKatalogVorn();
		uiStore.activeTab = 'kiosk';
	};
	beforeEach(zuruecksetzen);
	afterEach(zuruecksetzen);

	it('öffnet den Reiter im Medienkatalog', () => {
		applyPathToState('/signaturen');
		expect(uiStore.activeTab).toBe('media_catalog');
		expect(appState.katalogReiter).toBe('signaturen');
		expect(currentTargetPath()).toBe('/medienkatalog');
	});

	// Steht der Katalog schon offen, nähme der Wechsel eine Maske mit ungespeicherten Eingaben mit.
	it('lässt den offenen Medienkatalog stehen', () => {
		uiStore.activeTab = 'media_catalog';
		appState.katalogReiter = 'admin';
		applyPathToState('/signaturen');
		expect(appState.katalogReiter).toBe('admin');
	});

	it('wer den Medienkatalog verlassen hat, beginnt dort vorn', () => {
		Object.assign(appState, { katalogReiter: 'signaturen', katalogSignatur: 'Kri' });
		beginneKatalogVorn();
		expect([appState.katalogReiter, appState.katalogSignatur]).toEqual(['catalog', '']);
	});
});
