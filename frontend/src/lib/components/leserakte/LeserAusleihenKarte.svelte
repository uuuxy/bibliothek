<script>
	import LeserAusleihenListe from './LeserAusleihenListe.svelte';
	import SuchZustand from '../ui/SuchZustand.svelte';

	/** @type {{ ausleihen: any[], onReturnClick?: (barcode: string) => void, onDamageClick?: (book: any) => void }} */
	let { ausleihen = [], onReturnClick = undefined, onDamageClick = undefined } = $props();
</script>

<div class="w-full h-full">
	{#if !ausleihen || ausleihen.length === 0}
		<SuchZustand symbol="menu_book" titel="Keine Ausleihen" />
	{:else}
		<LeserAusleihenListe {ausleihen} {onReturnClick} {onDamageClick} />
	{/if}
</div>
