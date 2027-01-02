<!-- @component Bestand und Zähldatum eines Titels. Sie stehen im Abschnitt „Exemplare"
     (BuchExemplareListe): Die Zahl im Feld ist der Bestand, den die Liste darunter zeigt. -->
<script>
	import Feld from '../../../../lib/components/ui/Feld.svelte';
	import Datumsfeld from '../../../../lib/components/ui/Datumsfeld.svelte';
	import { bestandHinweis } from './buchFormularRegeln.js';

	let { formular = $bindable() } = $props();
</script>

<div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
	<Feld
		id="buch-bestand"
		etikett="Aktueller Bestand"
		type="number"
		bind:value={formular.stock}
		hint={bestandHinweis(formular.id, formular.stock)}
		feld="pr-14"
	>
		{#snippet nachlaufend()}Stück{/snippet}
	</Feld>
	<Datumsfeld id="buch-zaehldatum" etikett="Zähldatum" bind:value={formular.lastCounted} />
</div>
