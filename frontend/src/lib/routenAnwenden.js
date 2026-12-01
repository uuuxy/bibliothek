/**
 * @file routenAnwenden.js
 * Adresse → Bildschirm und zurück, die beiden Richtungen derselben Zuordnung. Das ist keine
 * Darstellung, sondern Zuordnung: Es liest und setzt Stores und zeichnet nichts.
 *
 * Beide Funktionen sind die einzige Quelle für Initial-Match und popstate, damit eine neue
 * Route nicht in einer von zwei Kopien fehlt.
 */
import { uiStore } from './stores/uiStore.svelte.js';
import { appState } from '../inventur/lib/store.svelte.js';
import { pfadJeBildschirm } from './routenTabelle.js';

/**
 * Setzt Tab (+ ggf. Store-Parameter) aus einem Pfad.
 * @param {string} path
 */
export function applyPathToState(path) {
	if (path.startsWith('/medienkatalog/buch/')) {
		uiStore.activeTab = 'book_detail';
		appState.activeBookId = path.replace('/medienkatalog/buch/', '');
		return;
	}
	// Parametrisierte Sonderroute: der Tab braucht einen Zusatzparameter, passt nicht in pfadJeBildschirm.
	const statistikArt = path.startsWith('/statistiken/') && path.replace('/statistiken/', '');
	if (statistikArt && ['renner', 'ladenhueter'].includes(statistikArt)) {
		uiStore.activeTab = 'stats_detail';
		uiStore.statsDetailKind = /** @type {'renner'|'ladenhueter'} */ (statistikArt);
		return;
	}
	// Die Signaturen sind ein Reiter von „Systematik & Schlagworte“; ein alter Link führt dorthin.
	if (path === '/signaturen') {
		uiStore.activeTab = 'systematik';
		appState.systematikReiter = 'signaturen';
		return;
	}
	// Bestandsbücher und Bestellberichte sind Reiter von „Berichte“; ein alter Link führt dorthin.
	if (path === '/bestandsbuecher' || path === '/bestellberichte') {
		uiStore.activeTab = 'berichte';
		uiStore.requestedBerichteReiter =
			path === '/bestellberichte' ? 'bestellberichte' : 'zugangsbuch';
		return;
	}
	const passenderBildschirm = Object.keys(pfadJeBildschirm).find(
		(key) => pfadJeBildschirm[key] === path
	);
	if (passenderBildschirm) uiStore.activeTab = passenderBildschirm;
}

/** Zielpfad für den aktuellen Tab — inkl. der parametrisierten Sonderrouten. */
export function currentTargetPath() {
	if (uiStore.activeTab === 'book_detail' && appState.activeBookId) {
		return `/medienkatalog/buch/${appState.activeBookId}`;
	}
	if (uiStore.activeTab === 'stats_detail') {
		return `/statistiken/${uiStore.statsDetailKind}`;
	}
	return pfadJeBildschirm[uiStore.activeTab];
}
