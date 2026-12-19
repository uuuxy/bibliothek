<script>
	/**
	 * @component PortalAusleihen
	 * „Deine Ausleihen“ im Kollegiums-Portal: was auf die angemeldete Person ausgeliehen ist,
	 * dieselbe Liste wie in ihrer Leserakte, hier nur zum Lesen. Gleiche Titel vom selben Tag
	 * stehen in einer Zeile, ein Klassensatz wären sonst 28 gleiche. Ohne Rückgabedatum:
	 * Ausleihen an das Kollegium haben keine Frist.
	 *
	 * @typedef {{ ausleihe_id: string, titel: string, isbn?: string, cover_url?: string,
	 *   ist_geraet: boolean, ausgeliehen_am: string }} Ausleihe
	 */
	import { onMount } from 'svelte';
	import { apiFetch } from '../../apiFetch.js';
	import { formatDatum } from '../../utils/format.js';
	import BuchZeile from '../ui/BuchZeile.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import LadeFehler from '../ui/LadeFehler.svelte';
	import SuchZustand from '../ui/SuchZustand.svelte';

	/** @type {Ausleihe[]} */
	let ausleihen = $state.raw([]);
	let laedt = $state(true);
	let ladefehler = $state(false);

	const zeilen = $derived.by(() => {
		/** @type {{ ausleihe: Ausleihe, seit: string, anzahl: number }[]} */
		const liste = [];
		for (const ausleihe of ausleihen) {
			const seit = formatDatum(ausleihe.ausgeliehen_am);
			const gleiche = liste.find(
				(z) =>
					z.seit === seit &&
					z.ausleihe.titel === ausleihe.titel &&
					z.ausleihe.isbn === ausleihe.isbn &&
					z.ausleihe.ist_geraet === ausleihe.ist_geraet
			);
			if (gleiche) gleiche.anzahl++;
			else liste.push({ ausleihe, seit, anzahl: 1 });
		}
		return liste;
	});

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
{:else if zeilen.length === 0}
	<SuchZustand
		symbol="menu_book"
		titel="Keine Ausleihen"
		hinweis="Fehlt hier etwas, sag der Bibliothek Bescheid"
	/>
{:else}
	<ul class="w-full max-w-3xl divide-y divide-outline-variant">
		{#each zeilen as { ausleihe, seit, anzahl } (ausleihe.ausleihe_id)}
			<BuchZeile
				titel={ausleihe.titel}
				coverUrl={ausleihe.cover_url}
				isbn={ausleihe.isbn}
				symbol={ausleihe.ist_geraet ? 'devices' : ''}
				neben={anzahl > 1 ? `${anzahl} Stück · seit ${seit}` : `seit ${seit}`}
			/>
		{/each}
	</ul>
{/if}
