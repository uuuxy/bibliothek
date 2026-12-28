<!-- @component Hauptbereich — das <main> der angemeldeten Anwendung.

     Genau eines: Mit verschachtelten Hauptbereichen landete ein Screenreader, der „zum
     Hauptinhalt" springt, irgendwo. Öffentliche Seiten (Katalog, Monitor, Login,
     Bestellbestätigung) tragen ihr <main> selbst.

     Die Überschrift ist unsichtbar: Sichtbare Seitenköpfe gibt es nicht, die Seitenleiste
     sagt, wo man ist. Ein Screenreader liest die Seitenleiste aber nicht mit und braucht
     einen Seitentitel. Der Name kommt aus dem Menü (menue.js: bildschirmTitel), damit es
     keine zweite Liste von Bildschirmnamen gibt.

     Jede Seite beginnt oben; aus der Buchakte und aus der Leserakte, die aus ihr aufging, zurück
     steht sie wieder dort, wo sie stand (rollstandBehalten), auch über die Maske, die aus der
     Buchakte aufging; was dort gewählt und gesucht war, steht in appState.

     id + tabindex: Ziel des Skip-Links (SkipLink.svelte); tabindex="-1" macht das
     Element programmatisch fokussierbar, ohne es in die Tab-Reihenfolge zu nehmen.
     Gate: e2e/barrierefreiheit-axe.spec.js (Gerüst).

     Der Hauptbereich rollt und reicht seitlich in den Rand des Anwendungsrahmens (dieselben
     Maße, -mx und px heben sich auf): Ein rollender Bereich schneidet ab, und ein Symbolknopf
     am Rand des Inhalts verlöre sonst den Teil seiner Trefferfläche, der über ihn hinausragt
     (e2e/icon-trefferflaechen.spec.js).

     relative: Ein absolut gesetztes Element ohne eigenen Bezugsrahmen, etwa ein Text nur für
     Bildschirmleser, gehört damit zu diesem Bereich. An einem Vorfahren gemessen, verlängerte es
     den, und neben diesem Bildlauf stünde ein zweiter. -->
<script>
	import { beginntOben } from '../../actions/beginntOben.js';
	import { uiStore } from '../../stores/uiStore.svelte.js';
	import { bildschirmTitel } from '../../menue.js';
	import { rollstandBehalten } from '../ui/rollstandBehalten.svelte.js';
	import { akteUnterMaske } from '../../../inventur/lib/store.svelte.js';

	/** @type {{ children: import('svelte').Snippet }} */
	let { children } = $props();

	rollstandBehalten(
		() => uiStore.activeTab === 'book_detail' || uiStore.leserakteAus || akteUnterMaske(),
		() => uiStore.activeTab
	);
</script>

<main
	id="hauptinhalt"
	tabindex="-1"
	class="print-flow relative -mx-4 flex min-h-0 flex-1 flex-col overflow-y-auto px-4 outline-none sm:-mx-6 sm:px-6"
>
	<h1 class="sr-only" {@attach beginntOben(() => uiStore.activeTab)}>
		{bildschirmTitel(uiStore.activeTab)}
	</h1>
	{@render children()}
</main>
