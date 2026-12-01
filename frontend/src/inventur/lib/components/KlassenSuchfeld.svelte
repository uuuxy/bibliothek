<!-- @component KlassenSuchfeld — Klassensuche mit Vorschlagsliste.

     Kein Select: Hier wird getippt und gefiltert, nicht aus einer festen Liste gewählt — bei
     über hundert Klassen ist Tippen der kürzere Weg. Der Verzug von 150 ms beim Verlassen
     hält die Liste offen, bis der Klick auf einen Eintrag ankommt.

     Es ist die eine Suche der Klassensatz-Seite und trägt deshalb die Suchpille von 48 px wie
     Medienkatalog, Portal und Theke. Der Pfeil sitzt als nachlaufendes Symbol darin, die
     Vorschlagsliste hängt an der Hülle. -->
<script>
	import Icon from '../../../lib/components/ui/Icon.svelte';
	import Suchpille from '../../../lib/components/ui/Suchpille.svelte';
	/**
	 * @type {{
	 *   klassenSuche: string,
	 *   isKlasseDropdownOpen: boolean,
	 *   klassen: string[] | null,
	 *   onSelectKlasse?: (klasse: string) => void,
	 *   class?: string
	 * }}
	 */
	let {
		klassenSuche = $bindable(''),
		isKlasseDropdownOpen = $bindable(false),
		// null, solange die Klassen nicht da sind: Dann weiß das Feld nicht, ob es die gesuchte gibt.
		klassen = null,
		onSelectKlasse,
		class: className = ''
	} = $props();
</script>

<div class={className}>
	<div class="relative w-full">
		<Suchpille
			id="klassensaetze-suchfeld"
			bind:wert={klassenSuche}
			etikett="Klasse suchen"
			platzhalter="Klasse suchen, z. B. 5f1 …"
			onfocus={() => (isKlasseDropdownOpen = true)}
			onblur={() => setTimeout(() => (isKlasseDropdownOpen = false), 150)}
		>
			{#snippet nachlaufend()}
				<Icon
					name="expand_more"
					class="pointer-events-none text-on-surface-variant transition-transform duration-200 {isKlasseDropdownOpen
						? 'rotate-180'
						: ''}"
				/>
			{/snippet}
		</Suchpille>
		{#if isKlasseDropdownOpen && klassen?.length}
			<ul
				class="absolute z-10 w-full mt-1.5 bg-surface-container rounded-sm shadow-level2 max-h-60 overflow-y-auto py-1"
			>
				{#each klassen as klasse (klasse)}
					<li>
						<button
							type="button"
							class="w-full text-left px-5 py-2.5 text-on-surface cursor-pointer text-sm font-medium"
							onclick={() => onSelectKlasse?.(klasse)}
						>
							Klasse {klasse}
						</button>
					</li>
				{/each}
			</ul>
		{:else if isKlasseDropdownOpen && klassen}
			<div
				class="absolute z-10 w-full mt-1.5 bg-surface-container rounded-sm shadow-level2 py-4 px-5 text-on-surface-variant text-center text-sm"
			>
				Keine Klasse gefunden
			</div>
		{/if}
	</div>
</div>
