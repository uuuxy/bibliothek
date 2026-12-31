<script>
	import LeserTreffer from './LeserTreffer.svelte';
	import TitelTreffer from './TitelTreffer.svelte';
	import { aufgedruckteNummer } from '../../utils/altsoftwareEtikett.js';
	import { formatZahl } from '../../utils/format.js';
	import { gruppiereTreffer } from '../../utils/trefferGruppen.js';

	let { suchTreffer, markierterTreffer, onSelect } = $props();

	const gruppen = $derived(gruppiereTreffer(suchTreffer));

	/**
	 * Beschriftet eine Ergebnisgruppe. Die Liste ist serverseitig auf 10 begrenzt —
	 * ohne den Zusatz "von N" behauptet die Überschrift, es gäbe nur zehn Treffer,
	 * und wer weiter tippen müsste, sieht keinen Anlass dazu.
	 * @param {import('../../utils/trefferGruppen.js').Gruppe} gruppe
	 */
	function gruppenTitel({ titel, zeilen, gesamt }) {
		if (gesamt > zeilen.length) return `${titel} · ${zeilen.length} von ${formatZahl(gesamt)}`;
		return `${titel} · ${zeilen.length}`;
	}
</script>

<!-- Solide Fläche statt Milchglas: Die Liste schwebt über Inhalt und muss von ihm
     getrennt sein, sonst steht Text auf Text. Ein flacher Schatten leistet das
     (Material-3-Elevation 2). Gruppen brauchen keine eigenen Wrapper: Die Überschrift ist
     ein Geschwister der Zeilen, kein Elternteil. M3-Listen kennen keine Gruppenüberschrift; sie
     steht in title-small wie die Abschnittsüberschrift der Navigationsleiste. -->
<div
	id="omnibox-dropdown"
	role="listbox"
	aria-label="Suchergebnisse"
	class="absolute top-full left-0 right-0 mt-2 z-50 max-h-[60vh] overflow-y-auto overscroll-contain bg-surface-container rounded-sm shadow-level2 py-2"
>
	{#each gruppen as gruppe (gruppe.art)}
		<div class="px-4 pt-3 pb-2 text-title-small text-on-surface-variant">
			{gruppenTitel(gruppe)}
		</div>
		{#each gruppe.zeilen as zeile, i (i)}
			{const index = $derived(gruppe.ab + i)}
			{const gewaehlt = $derived(markierterTreffer === index)}
			{#if gruppe.art === 'leser'}
				<LeserTreffer leser={zeile} {index} {gewaehlt} {onSelect} />
			{:else if gruppe.art === 'exemplar'}
				<TitelTreffer
					treffer={{ ...zeile, signatur: zeile.signatur || zeile.titel_signatur }}
					nummer={aufgedruckteNummer(zeile.barcode)}
					{index}
					{gewaehlt}
					{onSelect}
				/>
			{:else}
				<TitelTreffer treffer={zeile} {index} {gewaehlt} {onSelect} />
			{/if}
		{/each}
	{/each}
</div>
