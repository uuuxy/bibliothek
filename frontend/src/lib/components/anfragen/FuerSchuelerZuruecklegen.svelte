<!-- @component FuerSchuelerZuruecklegen — die Bücher, die Schüler reserviert haben und die im Regal
     stehen: Jemand holt sie und scannt sie, hier (anfragenScan.js) oder an der Theke, dann liegen sie im
     Abholfach. Zurückgelegt wird irgendein Exemplar; eine Nummer nennt die Liste nicht, sonst suchte
     jemand danach. -->
<script>
	import { formatDatum } from '../../utils/format.js';
	import BuchZeile from '../ui/BuchZeile.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import LadeFehler from '../ui/LadeFehler.svelte';
	import { erzeugeLiveListe } from './liveListe.svelte.js';
	import { platzTeile } from './platzTeile.js';

	/** @typedef {{ id: string, titel: string, isbn?: string, cover_url?: string, signatur?: string, standort?: string, klasse: string, schueler_name: string, erstellt_am: string, verfuegbar: number }} VormerkungImRegal */

	/** @type {ReturnType<typeof erzeugeLiveListe<VormerkungImRegal>>} */
	const vormerkungen = erzeugeLiveListe('/api/vormerkungen/zuruecklegen', 'zurueckzulegen');

	/** @param {VormerkungImRegal} v */
	const neben = (v) =>
		[v.schueler_name, ...platzTeile(v), formatDatum(v.erstellt_am)].filter(Boolean).join(' · ');
</script>

<section>
	<h2 class="text-lg text-on-surface">Für Schüler zurücklegen</h2>
	{#if vormerkungen.ladefehler}
		<LadeFehler
			titel="Reservierungen nicht geladen"
			text={vormerkungen.ladefehler}
			onerneut={vormerkungen.erneut}
		/>
	{:else if !vormerkungen.liste}
		<div class="flex justify-center py-6">
			<Ladekreis etikett="Reservierungen laden" size="lg" />
		</div>
	{:else if vormerkungen.liste.length === 0}
		<p class="text-sm text-on-surface-variant">Zurzeit gibt es nichts zurückzulegen</p>
	{:else}
		<p class="text-sm text-on-surface-variant">
			Hol das Buch aus dem Regal und scanne es, dann liegt es für das Kind bereit
		</p>
		<ul class="divide-y divide-outline-variant">
			{#each vormerkungen.liste as v (v.id)}
				<BuchZeile
					titel={v.titel}
					coverUrl={v.cover_url}
					isbn={v.isbn}
					klasse={v.klasse}
					neben={neben(v)}
					chip={{ text: `${v.verfuegbar} verfügbar`, ton: 'erfolg' }}
				/>
			{/each}
		</ul>
	{/if}
</section>
