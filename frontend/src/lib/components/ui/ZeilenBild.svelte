<script>
	/**
	 * @component ZeilenBild — das Bild am Anfang einer Listenzeile, 56 px hoch (M3 Lists, leading
	 * image): das Cover des Buchs, beim Zeigen groß (CoverVorschau). Steht kein Buch dahinter, zeigt
	 * es ein Symbol in der Fläche des Covers, damit die Texte der Zeilen bündig bleiben („A leading
	 * icon should provide a quick visual cue that relates to the item's label text“).
	 *
	 * @prop {string} titel
	 * @prop {string} [coverUrl]
	 * @prop {string} [isbn] Ohne sie zeigt der Server nur ein Cover, das bei ihm gespeichert ist
	 * @prop {import('./iconNamen.js').IconName | ''} [symbol] statt eines Covers
	 */
	import BuchCover from './BuchCover.svelte';
	import CoverVorschau from './CoverVorschau.svelte';
	import Icon from './Icon.svelte';

	/** @type {{ titel: string, coverUrl?: string, isbn?: string, symbol?: import('./iconNamen.js').IconName | '' }} */
	let { titel, coverUrl = '', isbn = '', symbol = '' } = $props();
</script>

{#if symbol}
	<span class="flex h-14 aspect-2/3 shrink-0 items-center justify-center text-on-surface-variant">
		<Icon name={symbol} />
	</span>
{:else}
	<div class="flex shrink-0">
		<CoverVorschau {isbn} {coverUrl} {titel}>
			<BuchCover {coverUrl} {isbn} {titel} groesse="liste" dekorativ nurGespeichert />
		</CoverVorschau>
	</div>
{/if}
