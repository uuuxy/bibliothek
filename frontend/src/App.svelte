<script>
	import OpacSuche from './lib/components/katalog/OpacSuche.svelte';
	import Ladekreis from './lib/components/ui/Ladekreis.svelte';
	import Monitor from './lib/monitor/Monitor.svelte';
	import BestellBestaetigung from './lib/components/bestellungen/BestellBestaetigung.svelte';

	import { authStore } from './lib/stores/authStore.svelte.js';
	import { uiStore } from './lib/stores/uiStore.svelte.js';
	import { starteHintergrundAbrufe } from './lib/stores/hintergrundAbrufe.svelte.js';
	import { appState } from './inventur/lib/store.svelte.js';
	import { druckWarteschlange } from './lib/stores/druckWarteschlange.svelte.js';
	import { leerlaufSperre } from './lib/stores/leerlaufSperre.svelte.js';
	import { bewacheOffeneAnmeldung } from './lib/stores/offeneAnmeldung.js';
	import { offlineSync } from './lib/stores/offlineSync.svelte.js';
	// Reißt die Live-Leitung ab, folgt die Anwendung der Anmeldung am Server.
	import './lib/stores/leitungsAbriss.js';

	import Anmeldung from './lib/components/auth/Anmeldung.svelte';
	import Sperrbildschirm from './lib/components/auth/Sperrbildschirm.svelte';
	import Anwendungsrahmen from './lib/components/layout/Anwendungsrahmen.svelte';
	import OfflineAnzeige from './lib/components/layout/OfflineAnzeige.svelte';
	import SnackbarAnzeige from './lib/components/layout/SnackbarAnzeige.svelte';
	import AbholfachDialog from './lib/components/ui/AbholfachDialog.svelte';
	import BestaetigungsDialog from './lib/components/ui/BestaetigungsDialog.svelte';
	import ThekenDaten from './lib/components/layout/ThekenDaten.svelte';
	import { initTooltips } from './lib/actions/tooltip.js';

	const _currentPath = window.location.pathname;
	// Angemeldet füllt die Anwendung genau das Fenster unter dem Band (auf Papier läuft sie weiter,
	// print-flow); die öffentlichen Seiten und die Anmeldung wachsen mit ihrem Inhalt.
	const oeffentlich =
		['/katalog', '/monitor'].includes(_currentPath) || _currentPath.startsWith('/bestellung/');
	const fensterhoch = $derived(authStore.isLoggedIn && !oeffentlich);

	// Boot-Restore: bestehende Session aus dem Cookie wiederherstellen,
	// bevor Login-Screen oder App gerendert werden (sonst: F5 = UI-Logout).
	// Nicht auf den öffentlichen Seiten: Eine gesperrte Anmeldung nähme dort jeden Klick weg, und
	// wer dort sucht, hielte die Sperre des Personals auf. Ihre Frist läuft dort im Stillen weiter.
	if (oeffentlich) bewacheOffeneAnmeldung();
	else authStore.restoreSession();

	// Was auf diesem Rechner noch wartet, zeigt das Band jedem Konto und schon der Anmeldeseite.
	if (!oeffentlich) offlineSync.beobachte();

	// Ein Zuhörer für alle Sprechblasen (data-tip). Muss vor jedem Bildschirm stehen,
	// weil er delegiert arbeitet und die Elemente erst später entstehen.
	$effect(() => initTooltips());

	// Hinter der Sperre nach Inaktivität beantwortet der Server nichts: Die Abrufe ruhen.
	$effect(() => {
		if (!authStore.isLoggedIn || !authStore.currentUser || leerlaufSperre.gesperrt) return;
		// Das Aufräumen nimmt die Zahlen an der Seitenleiste mit (hintergrundAbrufe).
		return starteHintergrundAbrufe(authStore.currentUser);
	});

	// Inaktivitäts-Wächter (Theke leeren, Sperrbildschirm): gilt für JEDE angemeldete
	// Sitzung, nicht nur den Kiosk — auch Schülerverwaltung und Mahnwesen zeigen PII.
	// Fristen kommen aus den Einstellungen (/api/einstellungen/sitzung), 0 = aus.
	$effect(() => {
		if (!authStore.isLoggedIn) {
			leerlaufSperre.stop();
			return;
		}
		leerlaufSperre.start();
		leerlaufSperre.ladeFristen();
		return () => leerlaufSperre.stop();
	});

	$effect(() => {
		if (druckWarteschlange.copies) {
			// 'druck-center' ist der App-Route-Name (Router.svelte); 'labels' ist nur der
			// INTERNE Unter-Tab in DruckCenter. Vorher stand hier 'labels' — den kennt der
			// Router nicht, also rendert <main> nichts → weiße Seite beim Etikettendruck.
			uiStore.activeTab = 'druck-center';
		}
	});

	$effect(() => {
		if (appState.triggerStudentScan && uiStore.activeTab !== 'kiosk') {
			uiStore.activeTab = 'kiosk';
		}
	});

	$effect(() => {
		if (!authStore.isLoggedIn) return;
		const checker = setInterval(() => {
			// Timeout auf 25 Sekunden erhöht (Backend pingt alle 15s, plus Puffer für window.print)
			if (Date.now() - authStore.lastHeartbeatTime > 25000) authStore.heartbeatOk = false;
		}, 1000);
		return () => clearInterval(checker);
	});
</script>

<ThekenDaten />

<div
	class="app {fensterhoch
		? 'print-flow flex h-screen flex-col'
		: 'min-h-screen'} bg-surface text-on-surface font-sans selection:bg-surface-container-highest selection:text-on-surface"
>
	<!-- Das Band steht über dem Inhalt in der Spalte und schiebt ihn hinunter, statt das Scanfeld zu
	     verdecken (M2 Banners: „sharing the same elevation as screen content“). -->
	<OfflineAnzeige
		verbindungVerloren={authStore.isLoggedIn && !authStore.heartbeatOk && !leerlaufSperre.gesperrt}
	/>
	{#if _currentPath === '/katalog'}
		<OpacSuche />
	{:else if _currentPath === '/monitor'}
		<Monitor />
	{:else if _currentPath.startsWith('/bestellung/')}
		<!-- Bestätigungs-Link an den Lieferanten: Der Token steht IM Pfad, deshalb ein
		     Präfix-Vergleich statt Gleichheit. Muss vor dem Login-Zweig stehen — der
		     Lieferant hat kein Konto und darf keinen Anmeldebildschirm sehen. -->
		<BestellBestaetigung />
	{:else}
		<!-- Ein Verbindungsverlust hält die Theke nicht mit einem Vollbild an, er steht im
		     Offline-Band (unten durchgereicht): eine Lage, eine Zeile. -->
		{#if !authStore.sessionChecked}
			<!-- Boot-Restore läuft — kurzer neutraler Zustand statt Login-Flackern -->
			<div class="fixed inset-0 flex items-center justify-center">
				<Ladekreis etikett="Programm lädt" size="lg" />
			</div>
		{:else if !authStore.isLoggedIn}
			<Anmeldung />
		{:else}
			{#if leerlaufSperre.gesperrt}
				<Sperrbildschirm />
			{/if}
			<!-- Gesperrt bleibt die Anwendung stehen, aber ausgeblendet und träge: Was getippt
			     und nicht gespeichert ist, überlebt die Sperre. Die Druckvorschau (Strg+P)
			     zeigt sie nicht, Tab erreicht sie nicht, Screenreader lesen sie nicht. Nach einem
			     Start in die Sperre steht nichts dahinter. -->
			{#if !leerlaufSperre.gesperrt || leerlaufSperre.anwendungSteht}
				<Anwendungsrahmen verdeckt={leerlaufSperre.gesperrt} />
			{/if}
		{/if}
	{/if}
	<!-- Meldungen, der Hinweis aufs Abholfach und eine offene Rückfrage nennen Namen und Titel:
	     Hinter der Sperre sind sie nicht zu sehen. Hinweis und Rückfrage stehen nach dem
	     Aufschließen wieder da. -->
	{#if !leerlaufSperre.gesperrt}
		<SnackbarAnzeige />
		<AbholfachDialog />
		<BestaetigungsDialog />
	{/if}
</div>

<style>
	/* M3, Applying easing and duration: Was auf den Bildschirm tritt, läuft 400 ms auf
	   „Emphasized decelerate“. */
	@keyframes fadeIn {
		from {
			opacity: 0;
		}
		to {
			opacity: 1;
		}
	}
	@keyframes slideUp {
		from {
			opacity: 0;
			transform: translateY(8px);
		}
		to {
			opacity: 1;
			transform: none;
		}
	}
	/* Ohne „forwards“: Solange die Deckkraft an einer Animation hängt, zeichnet der Schleier eines
	   Fensters darin nur den eigenen Zweig unscharf, und die Schrift dahinter bleibt scharf stehen.
	   `isolate` hält die Ebenen der Seite auch danach unter der aufgeklappten Navigation. */
	:global(.animate-fade-in) {
		isolation: isolate;
		animation: fadeIn 400ms cubic-bezier(0.05, 0.7, 0.1, 1);
	}
	:global(.animate-slide-up) {
		isolation: isolate;
		animation: slideUp 400ms cubic-bezier(0.05, 0.7, 0.1, 1);
	}

	@media print {
		:global(body) {
			background: white !important;
			color: black !important;
		}
		.app {
			background: white !important;
		}
		:global(.no-print) {
			display: none !important;
		}
	}
</style>
