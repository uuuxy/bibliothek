<script>
	/**
	 * @component PortalAusleihen
	 * „Deine Ausleihen“ im Kollegiums-Portal: was auf die angemeldete Person ausgeliehen ist,
	 * dieselbe Liste wie in ihrer Leserakte, hier nur zum Lesen (AusleihListe).
	 */
	import { onMount } from 'svelte';
	import { apiFetch } from '../../apiFetch.js';
	import AusleihListe from './AusleihListe.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import LadeFehler from '../ui/LadeFehler.svelte';
	import SuchZustand from '../ui/SuchZustand.svelte';

	/** @type {import('./AusleihListe.svelte').Ausleihe[]} */
	let ausleihen = $state.raw([]);
	let laedt = $state(true);
	let ladefehler = $state(false);

	async function lade() {
		laedt = true;
		ladefehler = false;
		try {
			const res = await apiFetch('/api/ausleihen/eigene');
			if (res.ok) ausleihen = await res.json();
			else ladefehler = true;
		} catch {
			ladefehler = true;
		} finally {
			laedt = false;
		}
	}
	onMount(lade);
</script>

{#if laedt}
	<div class="flex justify-center py-16"><Ladekreis etikett="Ausleihen laden" size="lg" /></div>
{:else if ladefehler}
	<LadeFehler
		titel="Deine Ausleihen konnten nicht geladen werden"
		text="Das heißt nicht, dass nichts ausgeliehen ist"
		onerneut={lade}
	/>
{:else if ausleihen.length === 0}
	<SuchZustand
		symbol="menu_book"
		titel="Keine Ausleihen"
		hinweis="Fehlt hier etwas, sag der Bibliothek Bescheid"
	/>
{:else}
	<AusleihListe {ausleihen} />
{/if}
