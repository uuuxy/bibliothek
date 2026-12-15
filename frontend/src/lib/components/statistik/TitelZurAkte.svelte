<!-- @component TitelZurAkte — der Titel eines Buchs in den Listen der Statistik und in ui/BuchZeile.
     Die Statistik geht mit view_stats auf, die Buchakte mit view_books: Wer sie nicht öffnen darf,
     sieht den Titel als Text, sonst führte der Klick auf die Startseite (wie mahnwesen/NameZurAkte).
     rolle ist die Schriftrolle, wie dort. -->
<script>
	import { appState } from '../../../inventur/lib/store.svelte.js';
	import { authStore } from '../../stores/authStore.svelte.js';
	import { uiStore } from '../../stores/uiStore.svelte.js';
	import { erlaubteBildschirme } from '../../menue.js';

	/** @type {{ id: string, titel: string, rolle?: string }} */
	let { id, titel, rolle = 'text-body-medium-emphasized' } = $props();

	const akteOffen = $derived(erlaubteBildschirme(authStore.currentUser).has('media_catalog'));

	function oeffneAkte() {
		appState.activeBookId = id;
		uiStore.activeTab = 'book_detail';
	}
</script>

{#if akteOffen}
	<button
		type="button"
		onclick={oeffneAkte}
		class="block max-w-full min-w-0 cursor-pointer truncate rounded text-left text-on-surface hover:underline {rolle}"
		data-tip={titel}
	>
		{titel}
	</button>
{:else}
	<span class="block truncate text-on-surface {rolle}" data-tip={titel}>
		{titel}
	</span>
{/if}
