<!-- @component EingabeChip — ein Input-Chip nach Material 3: ein Wert mit dem × zum Entfernen
     („required and must be used to remove the chip“, Chips › Input chips), 32 px hoch, 8 px Ecke,
     umrandet wie Googles Input-Chip ohne Auswahl (md.comp.input-chip), das × auf 32 × 32 px.
     ui/ChipFeld trägt ihn als Listeneintrag, die Klassenwahl der Klassensätze in einer Reihe. -->
<script>
	import Icon from './Icon.svelte';

	/** @type {{ text: string, entfernen: string, onentfernen: () => void, disabled?: boolean, tag?: 'li' | 'span' }} */
	let { text, entfernen, onentfernen, disabled = false, tag = 'span' } = $props();
</script>

<svelte:element
	this={tag}
	data-eingabe
	class="inline-flex h-8 items-center gap-1 rounded-md border border-outline pl-4 text-label-large text-on-surface-variant"
>
	{text}
	<button
		type="button"
		onclick={onentfernen}
		{disabled}
		class="icon-btn h-8 w-8 disabled:cursor-default disabled:opacity-40"
		data-tip={entfernen}
		aria-label={entfernen}
	>
		<Icon name="close" groesse={18} />
	</button>
</svelte:element>
