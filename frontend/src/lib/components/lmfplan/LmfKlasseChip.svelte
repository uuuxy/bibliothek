<!-- @component LmfKlasseChip — ein Chip im Planer nach Material 3: Radius 8 px,
     Höhe 32 px, im Set (M3: „Don't display a single chip by itself. Chips should
     appear in a set"). Mit `onentfernen` ist er ein Input-Chip mit dem Pflicht-× zum
     Entfernen (Klasse aus einer geteilten Stunde, freier Tag); mit `onklick` ein
     Assist-Chip, und der beginnt nach M3 mit einem Verb („Write assist chips like
     buttons: start with a verb") — „12T3 einplanen", „Tag freihalten". Eine einzelne
     Klasse in einer Zeile ist deshalb kein Chip, sondern Text (LmfPlanZeile). `hinweis`
     hängt eine leise Einordnung an („ohne Schüler"), ohne einen zweiten Chip zu bauen.
     Mit `ziehbar` lässt sich der Assist-Chip in die Tabelle ziehen (Drop auf eine
     Zeile = davor einplanen); der Name reist im dataTransfer als `text/lmf-klasse`.
     Mit `onentfernen` und `onklick` ist der Name des Input-Chips selbst ein Knopf: Klick
     tauscht die Klasse (LmfPlanKlassenZelle), das × nimmt sie heraus. -->
<script>
	import Icon from '../ui/Icon.svelte';

	/** @type {{ name: string, verb?: string, hinweis?: string, ziehbar?: boolean, onentfernen?: () => void, onklick?: () => void }} */
	let {
		name,
		verb = 'einplanen',
		hinweis = '',
		ziehbar = false,
		onentfernen = undefined,
		onklick = undefined
	} = $props();

	/** @param {DragEvent} e */
	function ziehstart(e) {
		e.dataTransfer?.setData('text/lmf-klasse', name);
		if (e.dataTransfer) e.dataTransfer.effectAllowed = 'move';
	}
</script>

{#if onklick && !onentfernen}
	<button
		type="button"
		onclick={onklick}
		draggable={ziehbar}
		ondragstart={ziehbar ? ziehstart : undefined}
		class="inline-flex h-8 cursor-pointer items-center gap-1 rounded-md border border-outline px-4 text-label-large whitespace-nowrap text-on-surface"
		data-tip="{name} {verb}{hinweis ? `, ${hinweis}` : ''}"
	>
		<Icon name="add" />
		{name}
		{verb}
		{#if hinweis}<span class="font-normal text-on-surface-variant">· {hinweis}</span>{/if}
	</button>
{:else}
	<span
		class="inline-flex h-8 items-center gap-1 rounded-md border border-outline text-label-large whitespace-nowrap text-on-surface-variant {onklick
			? 'pl-0'
			: 'pl-4'} {onentfernen ? 'pr-0' : 'pr-4'}"
	>
		{#if onklick}
			<button
				type="button"
				onclick={onklick}
				class="flex h-8 cursor-pointer items-center gap-1 rounded-l-md pl-4 pr-1"
				data-tip="{name} gegen eine andere Klasse tauschen"
			>
				{name}
				{#if hinweis}<span class="font-normal">· {hinweis}</span>{/if}
			</button>
		{:else}
			{name}
			{#if hinweis}<span class="font-normal">· {hinweis}</span>{/if}
		{/if}
		{#if onentfernen}
			<button
				type="button"
				onclick={onentfernen}
				class="icon-btn h-8 w-8"
				data-tip="{name} aus dem Plan nehmen"
				aria-label="{name} aus dem Plan nehmen"
			>
				<Icon name="close" />
			</button>
		{/if}
	</span>
{/if}
