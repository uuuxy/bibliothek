<script>
	import { mahnwesenStore } from '../../stores/mahnwesen.svelte.js';
	import MahnwesenReiter from './MahnwesenReiter.svelte';
	import MahnwesenSuchleiste from './MahnwesenSuchleiste.svelte';

	/** @type {{ onMahnlauf: () => void, darfMahnen: boolean }} */
	let { onMahnlauf, darfMahnen } = $props();
</script>

<!-- Register nach Dringlichkeit, darunter Suche, Filter und Knöpfe.

     Die Register hängen an geladenen Daten: ohne sie stünde dort „Alle 0", und das wäre
     neben der Fehlermeldung der Tabelle eine Behauptung statt einer Zahl. Suche und
     Werkzeugzeile stehen unabhängig davon — sie tragen den Rückweg „Neu laden". -->
{#if mahnwesenStore.daten && !mahnwesenStore.laedt}
	<MahnwesenReiter />
{/if}
<MahnwesenSuchleiste {onMahnlauf} {darfMahnen} />
