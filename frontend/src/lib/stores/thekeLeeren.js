// thekeLeeren.js — die Theken-Ansicht in einen Zustand ohne Personendaten bringen.
//
// Eigene Datei, weil zwei Anlässe dasselbe brauchen: der Inaktivitäts-Wächter
// (leerlaufSperre: Theke leeren nach der kurzen Frist, Sperrbildschirm nach der langen) und
// das ausdrückliche Abmelden. Die Omnibox-Stores sind Modul-Singletons; leerte die Abmeldung
// nur den authStore, sähe der nächste Bediener nach seiner Anmeldung das Profil des vorigen
// samt Ausleihen, Sperren und Mahnstufen.
//
// Zwei Kopien dieser Liste wären die schlechtere Lösung: Dann räumt die eine Stelle künftig
// ein Feld ab, das die andere stehen lässt.

import {
	beginneAbgaengerVorn,
	beginneAnfragenVorn,
	beginneBerichteVorn,
	beginneBestellungenVorn,
	beginneKatalogVorn,
	beginneMahnlisteVorn,
	beginneSystematikVorn,
	vergissGesuchtes
} from '../../inventur/lib/store.svelte.js';
import { vergissTitelListen } from '../../inventur/lib/titelListe.svelte.js';
import { abholfachStore } from './abholfach.svelte.js';
import { bescheideStore } from './bescheide.svelte.js';
import { bestaetigungStore } from './bestaetigung.svelte.js';
import { bestellStore } from './bestellStore.svelte.js';
import { buecherstapel } from './buecherstapel.svelte.js';
import { etikettenStore } from './etiketten.svelte.js';
import { mahnwesenStore } from './mahnwesen.svelte.js';
import { nachbuchMeldungen } from './nachbuchMeldungen.svelte.js';
import { offlineSync } from './offlineSync.svelte.js';
import { omniboxStore } from './omnibox.svelte.js';
import { snackbars } from './snackbars.svelte.js';
import { uiStore } from './uiStore.svelte.js';
import { warenkorb } from './warenkorb.svelte.js';

/**
 * Leert die Theke: kein geladener Schüler/Lehrer, keine Suchreste, keine Kamera.
 *
 * Der Kamera-Scanner dekodiert den Stream unabhängig von der Sichtbarkeit; liefe er
 * weiter, buchte ein vor die Kamera gehaltener Barcode hinter der Sperre. Ab dem Aufruf von
 * stop meldet er nichts mehr, auch nicht aus dem Bild, das noch in der Erkennung steckt.
 */
export function thekeLeeren() {
	// Zuerst: Eine Antwort auf einen Scan, der noch unterwegs ist, lüde sonst danach den Leser
	// wieder, und der nächste Bediener arbeitete auf dessen Konto.
	omniboxStore.verwirfLaufendeAntworten();
	const scanner = omniboxStore.kamera;
	omniboxStore.kamera = null;
	omniboxStore.kameraOffen = false;
	if (scanner) {
		try {
			Promise.resolve(scanner.stop()).catch(() => {});
		} catch {
			/* Scanner war schon aus */
		}
	}
	omniboxStore.aktiverLeser = null;
	// Auch der ohne Netz gemerkte Ausweis geht mit: Er ist zwar nur eine Nummer, aber er
	// entscheidet, WEM die naechsten Buecher zugeschrieben werden. Bliebe er stehen,
	// liehe der naechste Bediener auf die Karte des vorigen aus.
	omniboxStore.offlineAusweis = '';
	// Die Schnellrückgabe endet mit: Wer nach der Pause an die Theke kommt, findet sie im
	// gewöhnlichen Betrieb vor.
	omniboxStore.schalteSchnellrueckgabe(false);
	omniboxStore.suche.leere();
	// Die Meldungsliste nennt Namen und Klassen: Sie geht mit zu, wenn die Theke geleert
	// wird — sonst stünde sie nach fünf Minuten Pause offen vor dem nächsten Bediener.
	nachbuchMeldungen.schliesse();
	// Das rote Banner steht außerhalb der Akte und trägt die Nummern nicht gebuchter Scans; die
	// Zeile zur Fremdrückgabe nennt, bei wem das Buch war. Beide stünden sonst beim Nächsten da.
	omniboxStore.rueckmeldung.clearFehlerBanner();
	omniboxStore.nichtAusgeliehen = null;
	omniboxStore.vormerkungHinweis = null;
	omniboxStore.sperrHinweis = null;
	omniboxStore.prueflisteAnfrage = null;
	uiStore.requestedStudentId = null;
	uiStore.requestedStudentReiter = null;
}

/**
 * Beim Abmelden auch, was der Inaktivitäts-Wächter stehen lässt, weil hinter ihm dieselbe Person
 * weiterarbeitet. Diese Speicher überleben das Abmelden wie die der Theke: Mahnliste und Bescheide
 * nennen Namen, im Medienkatalog stünde der Nächste im Reiter, vor den Kreuzen, dem Bücherstapel und
 * dem Suchwort des Vorigen, unter „Systematik & Schlagworte“ bei dessen Signatur, unter „Berichte“
 * und „Anfragen“ auf dessen Reiter, bei den Abgängern vor dessen Suchwort, unter „Bestellungen“ vor
 * dessen geöffneter Bestellung.
 */
export function leereBeimAbmelden() {
	thekeLeeren();
	// Rückfrage, Meldung und der Hinweis aufs Abholfach liegen in App.svelte neben der Anmeldung und
	// nennen Namen. Die Rückfrage gilt damit als nicht beantwortet.
	bestaetigungStore.antworten(null);
	abholfachStore.verwirf();
	for (const { id } of snackbars.toasts) snackbars.removeToast(id);
	mahnwesenStore.verwirf();
	beginneMahnlisteVorn();
	bescheideStore.verwirf();
	// Ein Konto ohne das Recht zu bestellen sähe sonst im Bestellbedarf den Warenkorb des vorigen.
	warenkorb.verwirf();
	bestellStore.verwirf();
	// Den liegen gebliebenen Bogen druckte das nächste Konto noch einmal. Papier und Startfeld gehören
	// zum Drucker und bleiben.
	etikettenStore.leereDruckauftrag();
	etikettenStore.suche = etikettenStore.gewaehlteKlasse = '';
	etikettenStore.verarbeiteSuche();
	etikettenStore.wechsleKlasse();
	// Die Warteschlange ohne Netz bleibt für die nächste Anmeldung liegen; ihre laufende Runde endet.
	offlineSync.beendeRunde();
	beginneKatalogVorn();
	buecherstapel.leere();
	vergissGesuchtes();
	beginneSystematikVorn();
	beginneBerichteVorn();
	beginneAbgaengerVorn();
	beginneAnfragenVorn();
	beginneBestellungenVorn();
	// Die Titelliste des Medienkatalogs lädt das nächste Konto selbst, mit seinen Rechten.
	vergissTitelListen();
	// Das nächste Konto beginnt wie nach dem Laden der Seite: Der Bildschirm des vorigen bleibt
	// nicht offen, und seine Adresse ersetzt Router.svelte, statt sie im Verlauf zu lassen. Der
	// Wächter einer Maske mit Ungespeichertem fragt nicht mehr: Wer abmeldet, hat entschieden.
	uiStore.verlasseOhneRueckfrage('kiosk');
	uiStore.isInitialRouteMatched = false;
	window.history.replaceState(null, '', '/');
}

/**
 * Ob der Server ein anderes Konto nennt als das dieses Fensters: Dann wurde in einem anderen Fenster
 * ab- und neu angemeldet, und das neue beginnt wie nach dem Abmelden. Verglichen wird die Adresse,
 * denn nur sie kennt auch eine gesperrt geladene Anmeldung.
 * @param {any} bisher  authStore.currentUser
 * @param {any} neu  das Konto laut Server
 */
export function istAnderesKonto(bisher, neu) {
	return (bisher?.email ?? '') !== (neu?.email ?? '');
}
