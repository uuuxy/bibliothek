<script>
	import { authStore } from './stores/authStore.svelte.js';
	import { uiStore } from './stores/uiStore.svelte.js';
	import { leerlaufSperre } from './stores/leerlaufSperre.svelte.js';
	import {
		akteUnterMaske,
		appState,
		beginneAbgaengerVorn,
		beginneBerichteVorn,
		beginneBestellungenVorn,
		beginneKatalogVorn,
		beginneMahnlisteVorn,
		beginneRennerVorn,
		beginneSystematikVorn,
		verlasseBuchakte
	} from '../inventur/lib/store.svelte.js';
	import { erlaubteBildschirme } from './menue.js';
	import { escapeGehoertJemandAnderem } from './escapeRegel.js';

	import Berechtigungen from './components/benutzer/Berechtigungen.svelte';
	import Omnibox from './components/omnibox/Omnibox.svelte';
	import Buchakte from './components/buchakte/Buchakte.svelte';
	import Bestellwesen from './components/bestellungen/Bestellwesen.svelte';
	import Inventur from './components/inventur/Inventur.svelte';
	import Medienkatalog from './components/katalog/Medienkatalog.svelte';
	import Berichte from './components/berichte/Berichte.svelte';
	import Schuelerdatei from './components/leser/Schuelerdatei.svelte';
	import Schulklassen from './components/leser/Schulklassen.svelte';
	import KollegiumPortal from './components/portal/KollegiumPortal.svelte';
	import Mahnwesen from './components/mahnwesen/Mahnwesen.svelte';
	import StatistikDetail from './components/statistik/StatistikDetail.svelte';
	import Einstellungen from './components/einstellungen/Einstellungen.svelte';
	import DruckCenter from './components/etiketten/DruckCenter.svelte';
	import SystemLogs from './components/system/SystemLogs.svelte';
	import Abgaenger from './components/leser/Abgaenger.svelte';
	import LmfPlan from './components/lmfplan/LmfPlan.svelte';
	import Systematik from './components/systematik/Systematik.svelte';
	import Hilfe from './components/hilfe/Hilfe.svelte';
	import RouteFallback from './components/layout/RouteFallback.svelte';
	import {
		applyPathToState,
		currentTargetPath,
		verlasseGesperrtenBildschirm
	} from './routenAnwenden.js';

	// ── Wer darf welchen Bildschirm? Eine Regel, nicht zwei ────────────────────
	// Der Router liest dieselbe Regel wie das Menü nur ab (erlaubteBildschirme und
	// bildschirmGesperrt bei darfSehen in menue.js): Eine zweite Liste liefe auseinander, und
	// ein Menüpunkt, der beim Klick wortlos an die Theke wirft, sieht aus wie ein Defekt der
	// Seite dahinter.

	function oeffneTitel(book) {
		// Ein in der Omnibox angeklicktes Buch soll die Detail-/Akte-Ansicht dieses Buchs
		// öffnen (book_detail → Buchakte via bookId, inkl. Deep-Link /medienkatalog/buch/{id}) —
		// NICHT den allgemeinen Medienkatalog.
		if (!book?.id) return;
		appState.activeBookId = book.id;
		uiStore.activeTab = 'book_detail';
	}

	// Wohin der Pfeil der Buchakte führt (uiStore.buchakteAus), sonst in den Katalog; von der Seite
	// eines Fachs zum Fach (unten am Aufruf: Der Effekt, der fachSeite zurücksetzt, liest sie nicht).
	/** @type {Record<string, string>} */
	const WEG_ZURUECK = {
		kiosk: 'zur Ausleihe',
		orders: 'zur Bestellung',
		systematik: 'zu den Signaturen',
		berichte: 'zur Statistik',
		stats_detail: 'zu den beliebtesten Titeln'
	};

	// Routing effects
	$effect(() => {
		if (authStore.isLoggedIn && authStore.currentUser) {
			const path = window.location.pathname;
			const erlaubt = erlaubteBildschirme(authStore.currentUser);
			// Eine Adresse, die keinen Bildschirm zeigt („/“, alt, gesperrt), bleibt nicht im Verlauf:
			// „Zurück“ führte auf sie und von dort wieder hierher.
			let ersetzt = !uiStore.isInitialRouteMatched;

			if (!uiStore.isInitialRouteMatched && path !== '/') {
				applyPathToState(path);
			}
			uiStore.isInitialRouteMatched = true;

			// Gesperrten Bildschirm auf den ERSTEN erlaubten zurückstellen — für den
			// Helfer ist das der Kiosk (Gruppe „Kiosk" steht in menue.js oben), für die
			// Lehrkraft ihr Portal. Kein Rollenname im Router: Wer eine Rolle ergänzt,
			// pflegt ihre Rechte in menue.js und hier gar nichts.
			if (verlasseGesperrtenBildschirm(erlaubt)) ersetzt = true;

			// Aus einer Akte zurück steht die Seite, wie sie war; von anderswo beginnt sie vorn. Die Maske,
			// die aus der Buchakte aufging, gehört zu ihr.
			const offen = uiStore.leserakteAus ?? (akteUnterMaske() ? 'book_detail' : uiStore.activeTab);
			if (offen !== 'book_detail') {
				uiStore.buchakteAus = offen in WEG_ZURUECK ? offen : 'media_catalog';
				if (offen !== 'media_catalog') beginneKatalogVorn();
				if (offen !== 'systematik') beginneSystematikVorn();
				if (offen !== 'berichte' && offen !== 'stats_detail') beginneBerichteVorn();
				if (offen !== 'stats_detail') beginneRennerVorn();
				if (offen !== 'mahnwesen') beginneMahnlisteVorn();
				if (offen !== 'graduates') beginneAbgaengerVorn();
				if (offen !== 'orders') beginneBestellungenVorn();
			}

			const targetPath = currentTargetPath();
			if (targetPath && path !== targetPath) {
				window.history[ersetzt ? 'replaceState' : 'pushState'](null, '', targetPath);
			}
		}
	});

	// Escape-Regel: escapeRegel.js (Theke, außer die Taste gehört schon jemandem).
	$effect(() => {
		/** @param {KeyboardEvent} e */
		function beiTaste(e) {
			if (e.key !== 'Escape' || uiStore.activeTab === 'kiosk') return;
			if (escapeGehoertJemandAnderem(e)) return;
			// Wer die Theke nicht hat, bleibt: Hin und zurück baute die Seite neu auf.
			if (!erlaubteBildschirme(authStore.currentUser).has('kiosk')) return;
			uiStore.activeTab = 'kiosk';
		}
		function beiVerlaufswechsel() {
			// Hinter der Sperre bleibt der Bildschirm, wie er ist: Die Zurück-Taste des
			// Browsers verließe sonst die offene Maske. Die Adresszeile geht zurück.
			if (leerlaufSperre.gesperrt) {
				window.history.pushState(null, '', currentTargetPath());
				return;
			}
			applyPathToState(window.location.pathname);
			// Verlassen-Schutz hat angehalten (uiStore): Adresszeile auf den offenen Tab zurück.
			if (uiStore.blockierterWechsel !== null) {
				window.history.pushState(null, '', currentTargetPath());
			}
		}
		window.addEventListener('keydown', beiTaste);
		window.addEventListener('popstate', beiVerlaufswechsel);
		return () => {
			window.removeEventListener('keydown', beiTaste);
			window.removeEventListener('popstate', beiVerlaufswechsel);
		};
	});
</script>

<!-- min-h-0: Die Hülle ist so hoch wie der Hauptbereich, der rollt; darin kann die Statistik
     ihre Fläche auf die Höhe des Fensters begrenzen. -->
<div class="print-flow flex min-h-0 flex-1 flex-col">
	{#if uiStore.activeTab === 'kiosk'}
		<div class="flex-1 flex flex-col w-full animate-fade-in">
			<Omnibox onSelectBook={oeffneTitel} />
		</div>
	{:else if uiStore.activeTab === 'orders'}
		<div class="w-full animate-fade-in"><Bestellwesen /></div>
	{:else if uiStore.activeTab === 'stats_detail'}
		<div class="w-full animate-fade-in"><StatistikDetail /></div>
	{:else if uiStore.activeTab === 'system-logs'}
		<div class="w-full animate-fade-in h-full"><SystemLogs /></div>
	{:else if uiStore.activeTab === 'druck-center'}
		<div class="w-full animate-fade-in h-full"><DruckCenter /></div>
	{:else if uiStore.activeTab === 'media_catalog'}
		<div class="w-full animate-fade-in"><Medienkatalog /></div>
	{:else if uiStore.activeTab === 'berichte'}
		<div class="w-full animate-fade-in"><Berichte /></div>
	{:else if uiStore.activeTab === 'inventory'}
		<div class="w-full animate-fade-in"><Inventur /></div>
	{:else if uiStore.activeTab === 'students_dir'}
		<div class="w-full animate-fade-in"><Schuelerdatei /></div>
	{:else if uiStore.activeTab === 'schulklassen'}
		<div class="w-full animate-fade-in"><Schulklassen /></div>
	{:else if uiStore.activeTab === 'graduates'}
		<div class="w-full animate-fade-in"><Abgaenger /></div>
	{:else if uiStore.activeTab === 'schuljahr'}
		<div class="w-full animate-fade-in"><LmfPlan /></div>
	{:else if uiStore.activeTab === 'systematik'}
		<div class="w-full animate-fade-in"><Systematik /></div>
	{:else if uiStore.activeTab === 'mahnwesen'}
		<div class="w-full animate-fade-in"><Mahnwesen /></div>
	{:else if uiStore.activeTab === 'kollegium_portal'}
		<div class="w-full animate-fade-in"><KollegiumPortal konto={authStore.currentUser} /></div>
	{:else if uiStore.activeTab === 'berechtigungen'}
		<div class="w-full animate-fade-in"><Berechtigungen /></div>
	{:else if uiStore.activeTab === 'settings'}
		<div class="w-full animate-fade-in"><Einstellungen /></div>
	{:else if uiStore.activeTab === 'hilfe'}
		<Hilfe />
	{:else if uiStore.activeTab === 'book_detail'}
		<div class="w-full animate-fade-in">
			<Buchakte
				titelId={appState.activeBookId}
				zurueck={uiStore.buchakteAus === 'stats_detail' && appState.fachSeite.fach !== null
					? 'zum Fach'
					: WEG_ZURUECK[uiStore.buchakteAus]}
				onBack={verlasseBuchakte}
			/>
		</div>
	{:else}
		<!-- Unbekannter Tab: sichtbarer Fallback statt lautloser weißer Seite. -->
		<RouteFallback />
	{/if}
</div>
