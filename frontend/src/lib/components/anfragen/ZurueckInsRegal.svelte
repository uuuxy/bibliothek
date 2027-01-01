<!-- @component ZurueckInsRegal — die Bücher, die niemand abgeholt hat und die noch im Abholfach liegen:
     Jemand stellt sie zurück und hakt sie ab. Gibt es keine, steht hier nichts. Für wen das Buch dort
     lag, nennt die Liste nicht: Zum Zurückstellen braucht es niemand. -->
<script>
	import { SvelteSet } from 'svelte/reactivity';
	import { apiFetch, leseApiFehler } from '../../apiFetch.js';
	import { erzeugeAbholfachHinweis } from '../../stores/abholfach.svelte.js';
	import { snackbars } from '../../stores/snackbars.svelte.js';
	import { fehlertext } from '../../utils/fehlertext.js';
	import BuchZeile from '../ui/BuchZeile.svelte';
	import Button from '../ui/Button.svelte';
	import Icon from '../ui/Icon.svelte';
	import LadeFehler from '../ui/LadeFehler.svelte';
	import { erzeugeLiveListe } from './liveListe.svelte.js';
	import { platzTeile } from './platzTeile.js';

	/** @typedef {{ id: string, barcode_id: string, titel: string, isbn?: string, cover_url?: string, signatur?: string, standort?: string }} NichtAbgeholtesExemplar */

	/** @type {ReturnType<typeof erzeugeLiveListe<NichtAbgeholtesExemplar>>} */
	const buecher = erzeugeLiveListe('/api/vormerkungen/nicht-abgeholt', 'zurueckzustellen');
	const nenneAbholfach = erzeugeAbholfachHinweis();
	/** Bücher, deren Abhaken läuft: Das nächste lässt sich schon vor der Antwort abhaken. */
	const laeuft = new SvelteSet();

	/** @param {NichtAbgeholtesExemplar} e */
	async function stelleZurueck(e) {
		if (laeuft.has(e.id)) return;
		laeuft.add(e.id);
		try {
			const res = await apiFetch(`/api/vormerkungen/nicht-abgeholt/${e.id}/zurueckgestellt`, {
				method: 'POST'
			});
			if (!res.ok) throw new Error(await leseApiFehler(res));
			// Wartet inzwischen jemand darauf, bleibt es im Abholfach.
			const { abholfach_fuer: abholfach } = await res.json();
			if (abholfach) void nenneAbholfach([{ barcode_id: e.barcode_id, titel: e.titel, abholfach }]);
			await buecher.laden();
		} catch (err) {
			snackbars.addToast(fehlertext(err), 'error');
		} finally {
			laeuft.delete(e.id);
		}
	}
</script>

{#if buecher.ladefehler || buecher.liste?.length}
	<section>
		<h2 class="text-lg text-on-surface">Zurück ins Regal</h2>
		{#if buecher.ladefehler}
			<LadeFehler
				titel="Bücher nicht geladen"
				text={buecher.ladefehler}
				onerneut={buecher.erneut}
			/>
		{:else}
			<p class="text-sm text-on-surface-variant">
				Nicht abgeholt: Stell das Buch aus dem Abholfach zurück ins Regal
			</p>
			<ul class="divide-y divide-outline-variant">
				{#each buecher.liste as e (e.id)}
					<BuchZeile
						titel={e.titel}
						coverUrl={e.cover_url}
						isbn={e.isbn}
						neben={platzTeile(e).filter(Boolean).join(' · ')}
					>
						{#snippet aktion()}
							<Button variant="tonal" onclick={() => stelleZurueck(e)} disabled={laeuft.has(e.id)}>
								<Icon name="check" />
								Im Regal
							</Button>
						{/snippet}
					</BuchZeile>
				{/each}
			</ul>
		{/if}
	</section>
{/if}
