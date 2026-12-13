<!-- @component TitelZusammenfuehren — der Knopf „Zusammenführen" in der Maske eines Titels; er
     öffnet TitelZusammenfuehrenDialog („Mit anderem Titel zusammenführen"). Die Maske zeigt ihn nur mit dem Recht
     merge_books: Danach gibt es einen der beiden Titel nicht mehr, und niemand trennt sie wieder.
     Der Dialog hängt nicht hier, sondern an der Wurzel der Maske: In der stehenden Spalte
     (sticky) läge er unter der Exemplarliste. -->
<script>
	import Icon from '../../../../lib/components/ui/Icon.svelte';
	import Button from '../../../../lib/components/ui/Button.svelte';
	import { uiStore } from '../../../../lib/stores/uiStore.svelte.js';
	import { verwerfenBestaetigen } from '../../../../lib/stores/bestaetigung.svelte.js';

	/** @type {{ offen: boolean }} */
	let { offen = $bindable(false) } = $props();

	// Nach dem Zusammenführen lädt die Maske den Titel neu, und was darin noch nicht gespeichert
	// ist, ginge verloren. Deshalb fragt der Knopf vorher wie jeder Wechsel der Ansicht.
	async function oeffnen() {
		if (uiStore.verlassenSperre?.() && !(await verwerfenBestaetigen('Verwerfen und weiter')))
			return;
		offen = true;
	}
</script>

<Button
	variant="secondary"
	onclick={oeffnen}
	class="w-full sm:w-auto"
	data-tip="Ein Buch, das zweimal im Katalog steht, zu einem Titel machen"
>
	<Icon name="merge" />
	Zusammenführen
</Button>
