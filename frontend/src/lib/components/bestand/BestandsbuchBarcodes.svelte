<!-- @component BestandsbuchBarcodes — die Barcodes einer Zeile im Zugangs- und Abgangsbuch.

     Am Bildschirm höchstens drei Zeilen, der Rest klappt auf: M3 Lists, „Limit supporting text to
     one to three lines“. Das Blatt nennt immer alle. -->
<script>
	import Button from '../ui/Button.svelte';
	import Icon from '../ui/Icon.svelte';
	import { schneidetAb } from '../../actions/blaseUeberfluessig.js';
	import { formatZahl } from '../../utils/format.js';

	/** @type {{ barcodes: string, anzahl: number }} */
	let { barcodes, anzahl } = $props();

	const teile = $derived(barcodes.split(', '));

	/** @type {HTMLElement | undefined} */
	let feld = $state();
	let breite = $state(0);
	let offen = $state(false);
	let gekuerzt = $state(false);

	// Ob drei Zeilen reichen, entscheidet die Breite der Spalte. Drei Barcodes passen immer hinein und
	// werden nicht gemessen; aufgeklappt gilt die letzte Messung weiter.
	$effect(() => {
		if (!feld || !breite || offen || teile.length <= 3) return;
		gekuerzt = schneidetAb(feld);
	});
</script>

<div bind:this={feld} bind:clientWidth={breite} class={offen ? '' : 'line-clamp-3'}>
	<!-- Ein Barcode bricht nicht an seinem Bindestrich um, nur zwischen zweien. -->
	{#each teile as teil, k (k)}{k > 0 ? ', ' : ''}<span class="whitespace-nowrap">
			{teil}
		</span>{/each}
</div>
{#if gekuerzt}
	<Button
		variant="ghost"
		size="sm"
		class="-ml-3 font-sans"
		aria-expanded={offen}
		onclick={() => (offen = !offen)}
	>
		{offen ? 'Weniger' : `Alle ${formatZahl(anzahl)} anzeigen`}
		<Icon
			name="expand_more"
			groesse={18}
			class="transition-transform {offen ? 'rotate-180' : ''}"
		/>
	</Button>
{/if}
