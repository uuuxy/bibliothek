<script>
	import BestellSuche from './BestellSuche.svelte';
	import Warenkorb from './Warenkorb.svelte';
	import Bestellbedarf from './Bestellbedarf.svelte';
	import { bestellStore } from '../../stores/bestellStore.svelte.js';
	import { warenkorb } from '../../stores/warenkorb.svelte.js';
	import { onMount } from 'svelte';

	// Der Warenkorb liegt auf dem Server und gehört allen, die bestellen dürfen: Er kommt beim
	// Öffnen und auf jedes Signal neu, auch nach einer Bestellung an einem anderen Platz.
	onMount(() => {
		void warenkorb.lade();
		return warenkorb.abonniere();
	});
</script>

<!-- Eine Liste: oben, was bestellt wird, darunter der Bestellbedarf, wie im Warenkorb des Google
     Store „Für später gespeichert" unter den Artikeln steht. @container: Die Zeilen brechen nach
     der Breite dieses Bereichs um, nicht nach der des Fensters. Kein Kartenrahmen; die Linie zur
     Zusammenfassung setzt Bestellwesen. -->
<div class="@container">
	<h2 class="pb-4 border-b border-outline-variant text-lg text-on-surface tracking-tight">
		Deine Bestellung
	</h2>
	<div class="pt-5 space-y-5">
		<BestellSuche />
		<Warenkorb />
		<Bestellbedarf
			vorschlaege={bestellStore.recommendations}
			onAddToCart={(/** @type {any} */ book, /** @type {number} */ menge) => {
				bestellStore.resetSearch();
				void bestellStore.addToCart(book, menge);
				return warenkorb.abgeschlossen();
			}}
		/>
	</div>
</div>
