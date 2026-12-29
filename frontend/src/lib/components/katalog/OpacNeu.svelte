<script>
	/**
	 * @component OpacNeu — womit der Katalog öffnet, solange niemand sucht: „Neu eingetroffen“ mit den
	 * Büchern des Flur-Monitors, ohne neue Bücher die Bitte zu suchen.
	 *
	 * @prop {any[] | null} neue - die Seite behält sie: Nach einer Suche stehen sie gleich wieder da;
	 *   null, bis der Server zum ersten Mal antwortet
	 * @prop eigenes, onvormerken - wie in OpacTreffer
	 */
	import { onMount } from 'svelte';
	import SuchZustand from '../ui/SuchZustand.svelte';
	import OpacTreffer from './OpacTreffer.svelte';
	import { apiFetch } from '../../apiFetch.js';
	import { NACHLADEN_MS } from '../../monitor/monitorTakt.svelte.js';

	/** @type {{ neue: any[] | null, eigenes: ReturnType<typeof import('./eigenesKonto.svelte.js').erzeugeEigenesKonto>, onvormerken?: (buch: any) => void }} */
	let { neue = $bindable(), eigenes, onvormerken = undefined } = $props();

	async function lade() {
		const res = await apiFetch('/api/public/opac/neu').catch(() => null);
		// Ohne Antwort bleibt der alte Stand; die Suche geht weiter und nennt ihren Fehler selbst.
		neue = res?.ok ? await res.json() : (neue ?? []);
	}

	onMount(() => {
		lade();
		const takt = setInterval(lade, NACHLADEN_MS);
		return () => clearInterval(takt);
	});
</script>

{#if neue?.length}
	<OpacTreffer
		ueberschrift="Neu eingetroffen"
		ergebnisse={neue}
		gesamt={neue.length}
		{eigenes}
		{onvormerken}
	/>
{:else if neue}
	<SuchZustand
		symbol="menu_book"
		titel="Suche nach einem Buch"
		hinweis="Titel, Autor oder ISBN eingeben"
	/>
{/if}
