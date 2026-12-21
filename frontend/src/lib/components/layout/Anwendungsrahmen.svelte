<!-- @component Anwendungsrahmen — Seitenleiste und Arbeitsfläche der angemeldeten Anwendung.

     Eigenes Bauteil, weil App.svelte an der 200-Zeilen-Ratsche steht und der Rahmen eine
     zweite Aufgabe bekommen hat: Hinter dem Sperrbildschirm bleibt er stehen, damit
     Ungespeichertes die Sperre überlebt. `verdeckt` blendet ihn dann aus (hidden: nicht
     sichtbar, nicht in der Druckvorschau, nicht für Screenreader) und macht ihn träge
     (inert: kein Fokus, kein Klick). Tasten und Zeiger der ganzen Seite hält sperrSchild.js
     fern. -->
<script>
	import { authStore } from '../../stores/authStore.svelte.js';
	import { hatRecht } from '../../menue.js';
	import Router from '../../Router.svelte';
	import BackupHinweis from '../system/BackupHinweis.svelte';
	import Hauptbereich from './Hauptbereich.svelte';
	import NeueFassung from './NeueFassung.svelte';
	import Seitenleiste from './Seitenleiste.svelte';
	import SkipLink from './SkipLink.svelte';

	/** @type {{ verdeckt: boolean }} */
	let { verdeckt } = $props();
</script>

<div
	class="print-flow flex h-0 min-h-0 w-full flex-1 overflow-hidden"
	hidden={verdeckt}
	inert={verdeckt}
	data-anwendungsrahmen
>
	<SkipLink />
	<Seitenleiste />
	<!-- Die Arbeitsfläche ist weiß, nicht getönt: Auf getöntem Grund treten die Karten hervor,
	     und die Anwendung wirkt in Kacheln gezwängt. Getrennt wird durch Linien, über die volle
	     Breite. Hauptbereich.svelte reicht mit denselben Maßen in den seitlichen Rand. Der Rand
	     ist Googles: „In compact layouts, use 16dp margins", ab medium 24 dp (M3, Breakpoints).
	     relative: Ein absolut gesetztes Element ohne eigenen Bezugsrahmen, etwa ein Text nur für
	     Bildschirmleser, richtet sich nach diesem Bereich und scrollt mit ihm, statt die ganze
	     Seite über das Fenster hinaus zu verlängern. -->
	<div
		class="print-flow bg-surface-container-lowest relative flex w-full min-w-0 flex-1 flex-col overflow-y-auto px-4 py-6 sm:px-6"
	>
		<!-- Systemzustand, der eine Handlung braucht, steht über dem Inhalt —
		     nicht in der Navigation. Die neue Fassung sieht jeder; den Backup-Status alle, die
		     ihn lesen dürfen (GET /api/admin/system/backup-status verlangt view_system_status). -->
		<NeueFassung />
		{#if hatRecht(authStore.currentUser, 'view_system_status')}
			<BackupHinweis />
		{/if}
		<Hauptbereich><Router /></Hauptbereich>
	</div>
</div>
