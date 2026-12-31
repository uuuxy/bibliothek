import { describe, it, expect, beforeEach, vi, afterEach } from 'vitest';
import { authStore } from './authStore.svelte.js';
import { leerlaufSperre } from './leerlaufSperre.svelte.js';
import { omniboxStore } from './omnibox.svelte.js';

// Nach jedem Fall die Zeitgeber der Theke stoppen. `scanfeldWiederScharfstellen` plant
// einen Fokussprung über 50 ms, der `document` anfasst — endet die Datei vorher, baut
// Vitest jsdom ab, und der Rückruf reisst den GANZEN Lauf rot („Unhandled Errors:
// document is not defined"), obwohl jeder Test grün ist. Genau so stand die CI am
// 16.09.2026. Belegt in stores/omniboxZeitgeber.test.js.
afterEach(() => omniboxStore.stoppeZeitgeber());

import { uiStore } from './uiStore.svelte.js';
import { mahnwesenStore } from './mahnwesen.svelte.js';
import { bescheideStore } from './bescheide.svelte.js';
import { abholfachStore, erzeugeAbholfachHinweis } from './abholfach.svelte.js';
import { bestaetigen, bestaetigungStore } from './bestaetigung.svelte.js';
import { snackbars } from './snackbars.svelte.js';
import { appState } from '../../inventur/lib/store.svelte.js';
import { offlineSync } from './offlineSync.svelte.js';
import { istGewaehlt, schalteAuswahlUm } from '../../inventur/lib/buecherAuswahl.svelte.js';
import { erstelleTitelListe } from '../../inventur/lib/titelListe.svelte.js';
import { bestellStore } from './bestellStore.svelte.js';
import { buecherstapel } from './buecherstapel.svelte.js';
import { druckWarteschlange } from './druckWarteschlange.svelte.js';
import { etikettenStore } from './etiketten.svelte.js';

// Der Bedienerwechsel an der Theke.
//
// Die Omnibox-Stores sind Modul-Singletons: Sie überleben das Abmelden. Bis zum
// 31.08.2026 leerte nur der Inaktivitäts-Wächter die Theke — wer sich ABMELDETE, ließ
// das geladene Schülerprofil samt Ausleihen, Sperren und Mahnstufen für den nächsten
// Bediener stehen. Genau der Handover-Fall, gegen den der Timer gebaut wurde, nur
// schneller.
describe('Theken-Übergabe', () => {
	beforeEach(() => {
		vi.stubGlobal('fetch', vi.fn().mockResolvedValue({ ok: true, status: 200 }));
		omniboxStore.aktiverLeser = { id: 's1', vorname: 'Mia', nachname: 'Muster' };
		omniboxStore.eingabe = 'Mül';
		omniboxStore.sperrHinweis = {
			message: 'Gesperrt: Ausweismissbrauch',
			query: 'S-1',
			art: 'leser'
		};
		uiStore.requestedStudentId = 's1';
	});

	it('Abmelden leert die Theke — kein Profil für den nächsten Bediener', () => {
		authStore.handleLogout();
		expect(omniboxStore.aktiverLeser, 'Schülerprofil überlebt das Abmelden').toBeNull();
		expect(omniboxStore.sperrHinweis, 'Sperrgrund (PII) überlebt das Abmelden').toBeNull();
		expect(omniboxStore.eingabe).toBe('');
		expect(uiStore.requestedStudentId).toBeNull();
	});

	// Die Speicher hinter Mahnwesen und Medienkatalog überleben das Abmelden wie die der Theke. Hinter
	// dem Inaktivitäts-Wächter arbeitet dieselbe Person weiter, dort bleiben sie.
	it('Abmelden leert auch Mahnliste, Bescheide, Abgänger, Medienkatalog, Systematik, Berichte und Bestellungen', async () => {
		const kind = { schueler_id: 's1', name: 'Mia Muster', klasse: '05A', medien: [] };
		vi.stubGlobal(
			'fetch',
			vi.fn(async (url) => {
				if (String(url).includes('erkennen')) return Response.json({ treffer: { id: 'e1' } });
				return Response.json(
					String(url).includes('mahnwesen')
						? { klassen: [{ klasse: '05A', schueler: [kind] }] }
						: [{ id: 'b1', schueler_id: 's1', schueler_name: 'Mia Muster', status: 'offen' }]
				);
			})
		);
		const namen = () => [
			...mahnwesenStore.gefilterteSchueler,
			...bescheideStore.liste,
			...bescheideStore.ausstehend
		];
		const buch = { id: 'b1' };
		await mahnwesenStore.lade();
		await bescheideStore.lade();
		const titel = erstelleTitelListe(() => 'mit');
		await titel.lade();
		appState.katalogReiter = 'admin';
		appState.systematikReiter = 'faecher';
		appState.systematikSignatur = 'Kri';
		appState.berichteReiter = 'statistiken';
		appState.statistikAuswahl.medientyp = 'lmf';
		const gesucht = {
			katalogSuche: 'Wetter',
			systematikSuche: 'Krimi',
			abgaengerFilter: { suche: 'Mia', klasse: '10a' },
			mahnlisteGezeigt: 150,
			anfragenReiter: 'meldungen',
			bestellReiter: 'historie',
			bestellhistorie: { topf: 'land', geoeffnet: 'o1', stand: 900 }
		};
		Object.assign(appState, gesucht);
		appState.rennerFilter.suche = 'Momo';
		schalteAuswahlUm(buch, 'Wetter');
		await buecherstapel.scanne('B-1');
		const offen = { searchQuery: 'Wetter', bestandsAnsicht: 'ohne', activeBookId: 'b1' };
		const maskeAus = { reiter: 'catalog', ausAkte: true, akte: 'b1' };
		Object.assign(appState, offen, { selectedBook: buch, bookToEdit: buch, maskeAus });

		leerlaufSperre.thekeLeeren();
		expect(appState).toMatchObject({ ...offen, selectedBook: buch, bookToEdit: buch, maskeAus });
		expect(appState).toMatchObject({ ...gesucht, rennerFilter: { suche: 'Momo' } });
		expect(namen()).toHaveLength(3);
		expect([appState.katalogReiter, istGewaehlt(buch)]).toEqual(['admin', true]);
		expect(buecherstapel.buecher).toHaveLength(1);
		expect(titel.buecher).toHaveLength(1);
		expect([appState.systematikReiter, appState.systematikSignatur]).toEqual(['faecher', 'Kri']);
		expect([appState.berichteReiter, appState.statistikAuswahl.medientyp]).toEqual([
			'statistiken',
			'lmf'
		]);

		authStore.handleLogout();
		expect(namen()).toEqual([]);
		expect(appState.katalogReiter).toBe('catalog');
		expect([titel.buecher, titel.sichtLaedt]).toEqual([[], true]);
		expect([appState.systematikReiter, appState.systematikSignatur]).toEqual(['signaturen', '']);
		expect([appState.berichteReiter, appState.statistikAuswahl.medientyp]).toEqual([
			'zugangsbuch',
			''
		]);
		expect(istGewaehlt(buch)).toBe(false);
		expect([buecherstapel.buecher, buecherstapel.auswahl.anzahl]).toEqual([[], 0]);
		expect(appState.rennerFilter.suche).toBe('');
		expect(appState).toMatchObject({
			searchQuery: '',
			katalogSuche: '',
			systematikSuche: '',
			abgaengerFilter: { suche: '', klasse: '' },
			mahnlisteGezeigt: 50,
			anfragenReiter: 'vormerkungen',
			bestellReiter: 'bestellungen',
			bestellhistorie: { topf: '', geoeffnet: null, stand: 0 },
			bestandsAnsicht: 'mit',
			activeBookId: null,
			selectedBook: null,
			bookToEdit: null,
			maskeAus: null
		});
	});

	// Beide liegen in App.svelte außerhalb der Anwendung. Über „Abmelden“ am Sperrbildschirm stünde die
	// Rückfrage von vorher sonst über der Anmeldemaske; gesperrt bleibt sie gestellt.
	it('Abmelden nimmt die offene Rückfrage und die Meldung mit', async () => {
		const antwort = bestaetigen({ titel: 'Titel löschen?', text: 'Verliehen an Mia Muster' });
		snackbars.addToast('Geladen: Mia Muster', 'success');

		leerlaufSperre.thekeLeeren();
		expect(bestaetigungStore.anfrage?.text).toBe('Verliehen an Mia Muster');
		expect(snackbars.toasts).toHaveLength(1);

		authStore.handleLogout();
		expect(bestaetigungStore.anfrage).toBeNull();
		expect(await antwort, 'geschlossen heißt nein').toBe(false);
		expect(snackbars.toasts).toEqual([]);
	});

	// Auch der Hinweis aufs Abholfach liegt dort und nennt Namen. Die Ansicht, die einbuchte, ist nach
	// dem Abmelden weg, ihre Antwort kommt trotzdem.
	it('Abmelden nimmt den Hinweis aufs Abholfach mit, auch den einer späten Antwort', () => {
		const nenne = erzeugeAbholfachHinweis();
		const exemplar = { barcode_id: 'B-7', titel: 'Sternenfahrt', abholfach: 'Mia Muster, 05A' };
		void nenne([exemplar]);

		leerlaufSperre.thekeLeeren();
		expect(abholfachStore.exemplare).toEqual([exemplar]);

		authStore.handleLogout();
		expect(abholfachStore.exemplare).toEqual([]);
		void nenne([exemplar]);
		expect(abholfachStore.exemplare, 'stünde neben der Anmeldemaske').toEqual([]);
	});

	it('nach dem Ablauf der Sitzung steht nur deren Meldung da', () => {
		authStore.isLoggedIn = true;
		snackbars.addToast('Geladen: Mia Muster', 'success');
		authStore.sitzungAbgelaufen();
		expect(snackbars.toasts.map((t) => t.message)).toEqual([
			'Sitzung abgelaufen, bitte neu anmelden'
		]);
	});

	// Auch über den Sperrbildschirm und den Ablauf der Sitzung, nicht nur über die Seitenleiste.
	it('Abmelden stellt Bildschirm und Adresse auf den Anfang', () => {
		authStore.isLoggedIn = true;
		uiStore.activeTab = 'settings';
		uiStore.isInitialRouteMatched = true;
		window.history.pushState(null, '', '/einstellungen');
		authStore.sitzungAbgelaufen();
		expect(uiStore.activeTab, 'das nächste Konto sähe den Bildschirm des vorigen').toBe('kiosk');
		expect(uiStore.isInitialRouteMatched, 'sonst bliebe die Adresse im Verlauf').toBe(false);
		expect(window.location.pathname).toBe('/');
	});

	// Der Sperrbildschirm und die abgelaufene Sitzung melden ab, ohne die Maske zu fragen; deren
	// Wächter hielte den Wechsel sonst auf, und das nächste Konto begänne in ihr.
	it('Abmelden stellt den Bildschirm auch dann auf den Anfang, wenn eine Maske Ungespeichertes hält', () => {
		authStore.isLoggedIn = true;
		uiStore.activeTab = 'students_dir';
		uiStore.verlassenSperre = () => true;
		try {
			authStore.sitzungAbgelaufen();
			expect(uiStore.activeTab, 'das nächste Konto sähe die Maske des vorigen').toBe('kiosk');
			expect(uiStore.blockierterWechsel).toBeNull();
		} finally {
			uiStore.verlassenSperre = null;
			uiStore.blockierterWechsel = null;
		}
	});

	// Den Bogen, der im Druck-Center liegen blieb, druckte sonst das nächste Konto noch einmal.
	it('Abmelden leert auch Etikettenbogen, Titelwahl im Druck-Center, Suche und Barcode-Wahl der Bestellung', async () => {
		vi.stubGlobal(
			'fetch',
			vi.fn(async () => Response.json([{ id: 'e1', barcode_id: 'B-1' }]))
		);
		await etikettenStore.waehleTitel({ id: 't1', titel: 'Faust' });
		druckWarteschlange.copies = [{ barcode_id: 'B-2', titel: 'Woyzeck' }];
		bestellStore.searchQuery = 'Faust';
		bestellStore.searchResults = [{ titel: 'Faust' }];
		bestellStore.attachBarcodes = true;
		const steht = () => ({
			auftrag: druckWarteschlange.copies?.length ?? 0,
			titel: etikettenStore.gewaehlterTitel?.id ?? null,
			exemplare: etikettenStore.vorhandeneExemplare.length,
			suche: etikettenStore.suche,
			bestellsuche: bestellStore.searchQuery,
			treffer: bestellStore.searchResults.length,
			barcodes: bestellStore.attachBarcodes
		});

		const vorher = steht();
		expect(vorher).toEqual({
			auftrag: 1,
			titel: 't1',
			exemplare: 1,
			suche: 'Faust',
			bestellsuche: 'Faust',
			treffer: 1,
			barcodes: true
		});
		leerlaufSperre.thekeLeeren();
		expect(steht(), 'hinter dem Wächter arbeitet dieselbe Person weiter').toEqual(vorher);
		authStore.handleLogout();
		expect(steht()).toEqual({
			auftrag: 0,
			titel: null,
			exemplare: 0,
			suche: '',
			bestellsuche: '',
			treffer: 0,
			barcodes: false
		});
		expect(etikettenStore.bogen).toEqual([]);
	});

	// Die Warteschlange ohne Netz bleibt liegen, ihre nächste Portion ginge ohne Sitzung hinaus. Hinter
	// dem Inaktivitäts-Wächter arbeitet dieselbe Person weiter, die Runde läuft.
	it('Abmelden beendet die laufende Nachbuch-Runde, der Inaktivitäts-Wächter nicht', () => {
		const beende = vi.spyOn(offlineSync, 'beendeRunde');
		try {
			leerlaufSperre.thekeLeeren();
			expect(beende).not.toHaveBeenCalled();
			authStore.handleLogout();
			expect(beende).toHaveBeenCalledOnce();
		} finally {
			beende.mockRestore();
		}
	});

	it('der Inaktivitäts-Wächter räumt dieselbe Liste', () => {
		leerlaufSperre.thekeLeeren();
		expect(omniboxStore.aktiverLeser).toBeNull();
		expect(omniboxStore.sperrHinweis).toBeNull();
		expect(omniboxStore.eingabe).toBe('');
	});
});
