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
	beginneAbgaengerVorn,
	beginneAnfragenVorn,
	beginneBerichteVorn,
	beginneBestellungenVorn,
	beginneKatalogVorn,
	beginneMahnlisteVorn,
	beginneRennerVorn,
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

	it('wer eine der drei Seiten verlassen hat, beginnt dort vorn; die anderen bleiben', () => {
		const statistik = { zeitraum: 'monat', medientyp: 'lmf', analyse: 'ladenhueter' };
		Object.assign(appState, {
			katalogReiter: 'admin',
			systematikReiter: 'schlagworte',
			systematikSignatur: 'Kri',
			berichteReiter: 'statistiken',
			statistikAuswahl: statistik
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
		expect([appState.berichteReiter, appState.statistikAuswahl]).toEqual([
			'statistiken',
			statistik
		]);

		beginneBerichteVorn();
		expect([appState.berichteReiter, appState.statistikAuswahl]).toEqual([
			'zugangsbuch',
			{ zeitraum: 'all', medientyp: '', analyse: 'renner' }
		]);
		expect(appState.katalogReiter).toBe('admin');
	});

	// Suchwort, Zahl der Zeilen und Rollstand bleiben nur für den Weg in die Akte und zurück.
	it('auch das Gesuchte der Seiten beginnt vorn; die Auswahl der Statistik bleibt dabei', () => {
		Object.assign(appState, { katalogSuche: 'Wetter', katalogGezeigt: 150, titelGezeigt: 100 });
		beginneKatalogVorn();
		expect([appState.katalogSuche, appState.katalogGezeigt, appState.titelGezeigt]).toEqual([
			'',
			50,
			50
		]);

		Object.assign(appState, {
			systematikSuche: 'Krimi',
			systematikStelle: { signatur: 'Kri', stand: 900 }
		});
		beginneSystematikVorn();
		expect(appState.systematikSuche).toBe('');
		expect(appState.systematikStelle).toEqual({ signatur: '', stand: 0 });

		appState.statistikAuswahl.zeitraum = 'monat';
		appState.rennerFilter = { suche: 'Momo', fach: 'Deutsch', systematik: 'Kri' };
		beginneRennerVorn();
		expect(appState.rennerFilter).toEqual({ suche: '', fach: 'alle', systematik: 'alle' });
		expect(appState.statistikAuswahl.zeitraum).toBe('monat');
		appState.rennerFilter.suche = 'Momo';
		beginneBerichteVorn();
		expect(appState.rennerFilter.suche).toBe('');

		const abgaengerFilter = { suche: 'Mia', klasse: '10a' };
		Object.assign(appState, { mahnlisteGezeigt: 150, abgaengerFilter });
		beginneMahnlisteVorn();
		expect([appState.mahnlisteGezeigt, appState.abgaengerFilter]).toEqual([50, abgaengerFilter]);
		beginneAbgaengerVorn();
		expect(appState.abgaengerFilter).toEqual({ suche: '', klasse: '' });
	});

	it('auch „Anfragen“ beginnt vorn, unabhängig von „Bestellungen“', () => {
		Object.assign(appState, { anfragenReiter: 'meldungen', bestellReiter: 'historie' });
		beginneBestellungenVorn();
		expect([appState.anfragenReiter, appState.bestellReiter]).toEqual([
			'meldungen',
			'bestellungen'
		]);
		appState.bestellReiter = 'historie';
		beginneAnfragenVorn();
		expect([appState.anfragenReiter, appState.bestellReiter]).toEqual(['vormerkungen', 'historie']);
		beginneBestellungenVorn();
	});

	it('auch „Bestellungen“ beginnt vorn: Reiter, Topf, offene Bestellung, Stelle und Ordnung der Historie', () => {
		const bestellhistorie = {
			topf: 'land',
			geoeffnet: 'b1',
			stand: 900,
			sortierung: { spalte: 'lieferant', absteigend: false }
		};
		Object.assign(appState, { bestellReiter: 'historie', bestellhistorie });
		beginneBerichteVorn();
		expect([appState.bestellReiter, appState.bestellhistorie]).toEqual([
			'historie',
			bestellhistorie
		]);
		beginneBestellungenVorn();
		expect([appState.bestellReiter, appState.bestellhistorie]).toEqual([
			'bestellungen',
			{ topf: '', geoeffnet: null, stand: 0, sortierung: { spalte: 'datum', absteigend: true } }
		]);
	});
});

// Bestandsbücher und Bestellberichte hatten eine eigene Seite. Ein Lesezeichen führt auf ihren Reiter
// unter „Berichte“, statt an die Theke.
describe('Adresse → Bildschirm: Berichte', () => {
	const zuruecksetzen = () => {
		uiStore.activeTab = 'kiosk';
		beginneBerichteVorn();
	};
	beforeEach(zuruecksetzen);
	afterEach(zuruecksetzen);

	it.each([
		['/bestandsbuecher', 'zugangsbuch'],
		['/bestellberichte', 'bestellberichte'],
		['/statistiken', 'statistiken'],
		['/statistiken/ladenhueter', 'statistiken']
	])('%s öffnet „Berichte“ mit dem Reiter %s', (adresse, reiter) => {
		applyPathToState(adresse);
		expect(uiStore.activeTab).toBe('berichte');
		expect(appState.berichteReiter).toBe(reiter);
		expect(currentTargetPath()).toBe('/berichte');
	});

	// „Zurück“ des Browsers aus der Buchakte: Dort steht der Reiter, von dem aus sie geöffnet wurde.
	it('die eigene Adresse lässt den Reiter, wie er ist', () => {
		appState.berichteReiter = 'statistiken';
		applyPathToState('/berichte');
		expect(uiStore.activeTab).toBe('berichte');
		expect(appState.berichteReiter).toBe('statistiken');
	});

	it('die beliebtesten Titel haben ihre eigene Adresse', () => {
		applyPathToState('/statistiken/renner');
		expect(uiStore.activeTab).toBe('stats_detail');
		expect(currentTargetPath()).toBe('/statistiken/renner');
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
