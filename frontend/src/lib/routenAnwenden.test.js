import { describe, it, expect, beforeEach, afterEach } from 'vitest';
import { applyPathToState, currentTargetPath } from './routenAnwenden.js';
import { uiStore } from './stores/uiStore.svelte.js';
import {
	appState,
	beginneKatalogVorn,
	beginneSystematikVorn
} from '../inventur/lib/store.svelte.js';

// Die Signaturen hatten einmal eine eigene Seite. Ein alter Link oder ein Lesezeichen führt in den
// Reiter unter „Systematik & Schlagworte“, statt an die Theke.
describe('Adresse → Bildschirm: /signaturen', () => {
	const zuruecksetzen = () => {
		beginneKatalogVorn();
		beginneSystematikVorn();
		uiStore.activeTab = 'kiosk';
	};
	beforeEach(zuruecksetzen);
	afterEach(zuruecksetzen);

	it('öffnet „Systematik & Schlagworte“, und dort beginnt der Reiter „Signaturen“', () => {
		applyPathToState('/signaturen');
		expect(uiStore.activeTab).toBe('systematik');
		expect(appState.systematikReiter).toBe('signaturen');
		expect(currentTargetPath()).toBe('/systematik');
	});

	it('die eigene Adresse führt auf denselben Bildschirm', () => {
		applyPathToState('/systematik');
		expect(uiStore.activeTab).toBe('systematik');
	});

	it('wer eine der beiden Seiten verlassen hat, beginnt dort vorn; die andere bleibt', () => {
		Object.assign(appState, {
			katalogReiter: 'admin',
			systematikReiter: 'schlagworte',
			systematikSignatur: 'Kri'
		});
		beginneKatalogVorn();
		expect(appState.katalogReiter).toBe('catalog');
		expect([appState.systematikReiter, appState.systematikSignatur]).toEqual([
			'schlagworte',
			'Kri'
		]);

		appState.katalogReiter = 'admin';
		beginneSystematikVorn();
		expect([appState.systematikReiter, appState.systematikSignatur]).toEqual(['signaturen', '']);
		expect(appState.katalogReiter).toBe('admin');
	});
});
