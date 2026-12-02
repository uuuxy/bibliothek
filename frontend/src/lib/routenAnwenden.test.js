import { describe, it, expect, beforeEach, afterEach } from 'vitest';
import {
	applyPathToState,
	currentTargetPath,
	verlasseGesperrtenBildschirm
} from './routenAnwenden.js';
import { erlaubteBildschirme } from './menue.js';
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

	// „Zurück“ des Browsers auf das alte Lesezeichen, während ein anderer Reiter offen ist.
	it('führt auch dann auf „Signaturen“, wenn dort ein anderer Reiter offen ist', () => {
		applyPathToState('/signaturen');
		appState.systematikReiter = 'schlagworte';
		applyPathToState('/signaturen');
		expect(appState.systematikReiter).toBe('signaturen');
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

// Bestandsbücher und Bestellberichte hatten eine eigene Seite. Ein Lesezeichen führt auf ihren Reiter
// unter „Berichte“, statt an die Theke.
describe('Adresse → Bildschirm: Berichte', () => {
	const zuruecksetzen = () => {
		uiStore.activeTab = 'kiosk';
		uiStore.requestedBerichteReiter = null;
	};
	beforeEach(zuruecksetzen);
	afterEach(zuruecksetzen);

	it.each([
		['/bestandsbuecher', 'zugangsbuch'],
		['/bestellberichte', 'bestellberichte'],
		['/statistiken', 'statistiken']
	])('%s öffnet „Berichte“ mit dem Reiter %s', (adresse, reiter) => {
		applyPathToState(adresse);
		expect(uiStore.activeTab).toBe('berichte');
		expect(uiStore.requestedBerichteReiter).toBe(reiter);
		expect(currentTargetPath()).toBe('/berichte');
	});

	it('die eigene Adresse fordert keinen Reiter an', () => {
		applyPathToState('/berichte');
		expect(uiStore.activeTab).toBe('berichte');
		expect(uiStore.requestedBerichteReiter).toBeNull();
	});
});

// Wird ein Recht entzogen, während eine Maske ungespeicherte Eingaben hält, geht der Bildschirm
// trotzdem: „Bleiben“ ließe die Daten stehen, die das Konto nicht mehr sehen darf.
describe('Bildschirm ohne Recht', () => {
	afterEach(() => {
		uiStore.verlassenSperre = null;
		uiStore.blockierterWechsel = null;
		uiStore.activeTab = 'kiosk';
	});

	it('geht auch mit ungespeicherten Eingaben, ohne zu fragen', () => {
		uiStore.activeTab = 'students_dir';
		uiStore.verlassenSperre = () => true;
		expect(verlasseGesperrtenBildschirm(new Set(['kiosk', 'hilfe']))).toBe(true);
		expect(uiStore.activeTab).toBe('kiosk');
		expect(uiStore.blockierterWechsel, 'keine Rückfrage').toBeNull();
		expect(uiStore.verlassenSperre, 'der Wächter der Maske ist weg').toBeNull();
	});

	// Ein Konto, dessen Rechte keine eigene Seite öffnen, beginnt in der Hilfe, nicht an der Theke,
	// die es nicht hat (OFFEN 5.230).
	it('ein Konto ganz ohne Recht beginnt in der Hilfe', () => {
		uiStore.activeTab = 'kiosk';
		expect(
			verlasseGesperrtenBildschirm(erlaubteBildschirme({ rolle: 'helfer', permissions: [] }))
		).toBe(true);
		expect(uiStore.activeTab).toBe('hilfe');
	});

	it('ein erlaubter Bildschirm bleibt, sein Wächter auch', () => {
		uiStore.activeTab = 'students_dir';
		uiStore.verlassenSperre = () => true;
		expect(verlasseGesperrtenBildschirm(new Set(['kiosk', 'students_dir']))).toBe(false);
		expect(uiStore.activeTab).toBe('students_dir');
		expect(uiStore.verlassenSperre).not.toBeNull();
	});
});
