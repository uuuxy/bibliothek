<!-- @component PortalMeldungen — die eigenen Meldungen der Lehrkraft mit ihrem Stand. Steht
     unter der Suche des Portals, solange nichts gesucht wird; „Problem melden" steht am
     Treffer und, findet die Suche nichts, im leeren Zustand (PortalProblemOhneBuch). -->
<script>
	import BuchZeile from '../ui/BuchZeile.svelte';
	import LadeFehler from '../ui/LadeFehler.svelte';

	/** @typedef {{ id: string, art: string, titel_text: string, titel_id?: string, isbn?: string, cover_url?: string, klasse: string, kommentar?: string, erstellt_am: string, erledigt_am?: string, erledigt_notiz?: string }} Anliegen */

	// Die Liste gehört dem Portal (eigeneAnliegen): Nach dem Absenden einer Meldung liest es
	// sie neu.
	/** @type {{ anliegen: Anliegen[], onaktualisiert: () => void | Promise<void>, ladefehler?: boolean }} */
	let { anliegen, onaktualisiert, ladefehler = false } = $props();
	const eigene = $derived(anliegen);
</script>

<section class="flex w-full max-w-3xl flex-col gap-3">
	<!-- Ein gescheiterter erster Abruf sagt nichts über die Meldungen — dann steht hier der
	     Ausfall und nicht die leere Liste. „Nichts da" ließe eine abgeschickte Meldung als
	     verloren erscheinen, und der nächste Schritt wäre, sie noch einmal zu schicken. -->
	{#if ladefehler}
		<LadeFehler
			onerneut={onaktualisiert}
			titel="Deine Meldungen konnten nicht geladen werden"
			text="Bitte später noch einmal versuchen. Schon abgeschickte Meldungen sind nicht verloren, sie sind bei der Bibliothek."
		/>
	{:else if eigene.length > 0}
		<h2 class="text-title-medium text-on-surface">Deine Meldungen</h2>
		<ul class="divide-y divide-outline-variant">
			{#each eigene as a (a.id)}
				<BuchZeile
					vorsatz={a.art === 'wunsch' ? 'Wunsch: ' : 'Meldung: '}
					titel={a.titel_text}
					coverUrl={a.cover_url}
					isbn={a.isbn}
					ohneBuch={!a.titel_id}
					klasse={a.klasse}
					neben={a.erledigt_am && a.erledigt_notiz ? `Bibliothek: „${a.erledigt_notiz}“` : ''}
					chip={a.erledigt_am ? { text: 'Erledigt', ton: 'erfolg' } : { text: 'Offen' }}
				/>
			{/each}
		</ul>
	{/if}
</section>
