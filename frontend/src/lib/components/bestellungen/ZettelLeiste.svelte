<!-- @component ZettelLeiste — die Leiste der Arbeitslisten (Klassensätze, Meldungen), sobald
     Einträge markiert sind: Sie druckt je Eintrag einen Zettel für den zurückgelegten Stapel.
     Die Leiste ist ui/AuswahlLeiste; sie steht als letztes Kind der Spalte, die die Liste trägt. -->
<script>
	import AuswahlLeiste from '../ui/AuswahlLeiste.svelte';
	import Button from '../ui/Button.svelte';
	import Icon from '../ui/Icon.svelte';

	/** @type {{ druck: ReturnType<typeof import('./druckAuswahl.svelte.js').erzeugeDruckAuswahl>, beschriftung: string }} */
	let { druck, beschriftung } = $props();
</script>

{#if druck.markierte.length > 0}
	<AuswahlLeiste satz="{druck.markierte.length} ausgewählt" {beschriftung} onleeren={druck.leeren}>
		<Button onclick={druck.druckeZettel}>
			<Icon name="print" />
			Zettel drucken
		</Button>
	</AuswahlLeiste>
{/if}
