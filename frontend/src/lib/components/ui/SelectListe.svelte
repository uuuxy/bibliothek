<!-- @component SelectListe — die Menüfläche des M3-Auswahlfelds und des Felds mit
     Vorschlägen (Select, VorschlagFeld).

     Eigene Datei aus zwei Gründen: Sie ist ein eigenes Bauteil (M3 nennt das
     „menu" und gibt ihm eigene Maße — 4-px-Ecken, 8-px-Innenabstand,
     48-px-Zeilen), und sie hält Select.svelte flach.

     POSITION FIXED, nicht absolute: Die Liste öffnet sich regelmäßig in einem
     Container mit overflow-y-auto (Formularspalten, Tabellen, Dialoge).
     Absolut positioniert würde sie dort abgeschnitten — dieselbe Falle, die in
     CoverVorschau schon dokumentiert ist. -->
<script>
	import Icon from './Icon.svelte';
	import MenueVorschau from './MenueVorschau.svelte';

	/**
	 * @type {{
	 *   options: Array<{ value: any, label: string, disabled?: boolean, zusatz?: string, neu?: boolean }>,
	 *   value: any,
	 *   aktiv: number,
	 *   box: { left: number, top: number, breite: number },
	 *   kennung: string,
	 *   zeilenKennung: (i: number) => string,
	 *   onwaehlen: (i: number) => void,
	 *   onaktiv: (i: number) => void,
	 *   onelement: (el: HTMLDivElement | undefined) => void,
	 *   vorschau?: import('svelte').Snippet<[any]>
	 * }}
	 */
	let {
		options,
		value,
		aktiv,
		box,
		kennung,
		zeilenKennung,
		onwaehlen,
		onaktiv,
		onelement,
		vorschau = undefined
	} = $props();

	/** @type {HTMLDivElement | undefined} */
	let el = $state();

	// Select braucht den Knoten, um Klicks außerhalb von Klicks in der Liste zu
	// unterscheiden.
	$effect(() => onelement(el));

	// Der aktive Eintrag muss sichtbar bleiben, sonst wandert die Auswahl blind. Das
	// Scrollen gehört hierher: Diese Datei hält die Liste, Select hält nur den Index.
	$effect(() => {
		if (aktiv < 0) return;
		el?.querySelector(`[data-i="${aktiv}"]`)?.scrollIntoView({ block: 'nearest' });
	});
</script>

{#snippet zeile(/** @type {(typeof options)[number]} */ o, /** @type {number} */ i)}
	<div
		data-i={i}
		id={zeilenKennung(i)}
		role="option"
		aria-selected={o.value === value}
		aria-disabled={o.disabled || undefined}
		tabindex="-1"
		onclick={() => onwaehlen(i)}
		onkeydown={() => {}}
		onpointerenter={() => onaktiv(i)}
		class="m3-state flex h-12 cursor-pointer items-center gap-3 px-3 text-base
			{o.disabled ? 'cursor-default opacity-40' : ''}
			{o.value === value
			? 'bg-secondary-container text-on-secondary-container'
			: i === aktiv
				? 'bg-on-surface/8 text-on-surface'
				: 'text-on-surface'}"
	>
		{#if o.neu}
			<Icon name="add" groesse={24} class="text-on-surface-variant" />
		{/if}
		<span class="min-w-0 flex-1 truncate">{o.label}</span>
		<!-- M3 nennt das „List item trailing text“; Schrift und Farbe wie in material-web
		     (list-item-trailing-supporting-text: label-small, on-surface-variant). -->
		{#if o.zusatz}
			<span class="shrink-0 text-label-small text-on-surface-variant">{o.zusatz}</span>
		{/if}
		{#if o.value === value}
			<Icon name="check" groesse={24} />
		{/if}
	</div>
{/snippet}

<!-- Ein Klick in die Liste lässt den Fokus, wo er ist: Ein Textfeld mit Vorschlägen schlösse
     beim Verlassen seine Liste, bevor der Klick ankommt. Das Polster unten hält eine markierte
     Zeile über der stehenden letzten. -->
<div
	bind:this={el}
	id={`${kennung}-liste`}
	role="listbox"
	tabindex="-1"
	style="position:fixed; left:{box.left}px; top:{box.top}px; width:{box.breite}px; z-index:60;"
	class="max-h-80 overflow-y-auto rounded-sm bg-surface-container py-2 shadow-level2 {options.at(-1)
		?.neu
		? 'scroll-pb-19'
		: ''}"
	onmousedown={(e) => e.preventDefault()}
>
	{#each options as o, i (o.value)}
		{#if o.neu && i > 0}
			<!-- Die Zeile, die anlegt, steht hinter einer Trennlinie und bleibt beim Rollen unten
			     stehen, samt dem Polster der Liste. M3 Menus: „Use a divider for … Text fields with
			     a dropdown menu“, darüber und darunter 8 dp. -->
			<div role="presentation" class="sticky -bottom-2 -mb-2 bg-surface-container py-2">
				<div class="border-t border-outline-variant pt-2">{@render zeile(o, i)}</div>
			</div>
		{:else}
			{@render zeile(o, i)}
		{/if}
	{/each}
	{#if !options.length}
		<div class="flex h-12 items-center px-3 text-sm text-on-surface-variant">
			Keine Auswahl verfügbar
		</div>
	{/if}
</div>

<!-- Die Vorschau zum markierten Eintrag (ui/MenueVorschau), etwa die Cover unter einer Signatur. -->
{#if vorschau && options[aktiv] && !options[aktiv].neu}
	<MenueVorschau liste={el} {aktiv} wert={options[aktiv].value} inhalt={vorschau} />
{/if}
