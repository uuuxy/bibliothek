<script>
	import BuchKarte, { RASTER_ABSTAND } from './BuchKarte.svelte';
	import { mehrfachauswahl } from '../../../lib/actions/mehrfachauswahl.js';
	import { istGewaehlt } from '$lib/buecherAuswahl.svelte.js';

	/**
	 * @type {{
	 *   titelListe: any[],
	 *   onBookClick: (book: any) => void,
	 *   onwaehlen: (book: any) => void,
	 *   auswahlLaeuft: boolean,
	 *   onEditClick?: (book: any) => void
	 * }}
	 */
	let { titelListe, onBookClick, onwaehlen, auswahlLaeuft, onEditClick } = $props();
</script>

<!-- Feste Kachelbreite, variable Anzahl: mindestens 192 px, damit die ISBN in Festbreite in der
     Einblendung in eine Zeile passt; bei 960 px Inhalt sind das vier je Reihe. Passen keine zwei
     davon, stehen am Handy zwei schmalere nebeneinander (M3 Cards: „2 cards on a mobile screen row
     expand to 4 cards on a tablet screen row“), unter 260 px eine: Prüfdatum und Stift brauchen
     120 px. Gemessen wird der Platz, nicht das Fenster: Die ausgeklappte Navigation nimmt ihn mit.
     Den Abstand gibt RASTER_ABSTAND, gleich in Katalog, Klassensätzen und Portal. -->
<div class="@container">
	<div
		class="grid grid-cols-1 @min-[16.25rem]:grid-cols-2 @min-[25rem]:grid-cols-[repeat(auto-fill,minmax(12rem,1fr))] {RASTER_ABSTAND}"
		{@attach mehrfachauswahl}
	>
		{#each titelListe as book (book.id)}
			<BuchKarte
				titel={book}
				onclick={() => onBookClick(book)}
				gewaehlt={istGewaehlt(book)}
				{auswahlLaeuft}
				onwaehlen={() => onwaehlen(book)}
				onEditClick={onEditClick ? () => onEditClick(book) : undefined}
			/>
		{/each}
	</div>
</div>
