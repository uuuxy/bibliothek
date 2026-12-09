<script>
	/**
	 * @component PortalUeberblick
	 * Was unter der Suche des Kollegiums-Portals steht, solange nichts gesucht wird: die
	 * eigenen Reservierungen — die Antwort auf die Frage, mit der eine Lehrkraft das Portal
	 * öffnet („ist mein Satz durch?"). Darunter folgen die eigenen Meldungen
	 * (PortalMeldungen).
	 *
	 * Gezeigt werden nur die eigenen Reservierungen, offene und bereitgestellte. Die Antwort
	 * der Bibliothek („Bibliothek: …") steht hier dauerhaft und trägt auch, wenn die
	 * Bereit-Mail scheitert. Die Warteschlange aller steht als Abzeichen an den Suchtreffern.
	 *
	 * @typedef {{ id: string, titel: string, isbn?: string, cover_url?: string, klasse: string,
	 *   anzahl: number, erledigt: boolean, erledigt_notiz?: string, erledigt_am?: string,
	 *   erstellt_am: string }} MeineReservierung
	 */

	import BuchZeile from '../ui/BuchZeile.svelte';
	import LadeFehler from '../ui/LadeFehler.svelte';

	/** @type {{ reservierungen: MeineReservierung[], ladefehler?: string, onerneut?: () => void }} */
	let { reservierungen, ladefehler = '', onerneut } = $props();

	const offene = $derived(reservierungen.filter((r) => !r.erledigt));
	const bereitgestellte = $derived(reservierungen.filter((r) => r.erledigt));
</script>

<section class="flex w-full max-w-3xl flex-col gap-3 pt-4">
	<!-- Kamen sie nicht, steht der Grund da: „Zurzeit wartet keine Reservierung" hieße, es gebe
	     keine, und lüde dazu ein, denselben Satz noch einmal zu reservieren. -->
	{#if ladefehler}
		<LadeFehler
			titel="Deine Reservierungen konnten nicht geladen werden"
			text={ladefehler}
			{onerneut}
		/>
	{:else if reservierungen.length === 0}
		<p class="text-sm text-on-surface-variant">
			Zurzeit wartet keine Reservierung. Suche oben einen Titel, um einen Klassensatz zu
			reservieren.
		</p>
	{:else}
		{#if offene.length > 0}
			<h2 class="text-title-medium text-on-surface">Deine Reservierungen</h2>
			<ul class="divide-y divide-outline-variant">
				{#each offene as r (r.id)}
					<BuchZeile
						titel={r.titel || 'Titel nicht mehr im Katalog'}
						coverUrl={r.cover_url}
						isbn={r.isbn}
						klasse={r.klasse}
						neben="{r.anzahl} Stück · seit {r.erstellt_am}"
					/>
				{/each}
			</ul>
			<p class="text-xs text-on-surface-variant">
				Reservieren sperrt nichts, wer denselben Titel will, stellt sich an
			</p>
		{/if}
		{#if bereitgestellte.length > 0}
			<h2 class="text-title-medium text-on-surface">Bereitgestellt</h2>
			<ul class="divide-y divide-outline-variant">
				{#each bereitgestellte as r (r.id)}
					<BuchZeile
						titel={r.titel || 'Titel nicht mehr im Katalog'}
						coverUrl={r.cover_url}
						isbn={r.isbn}
						klasse={r.klasse}
						neben={r.erledigt_notiz ? `Bibliothek: „${r.erledigt_notiz}“` : ''}
						chip={{ text: r.erledigt_am ? `bereit · ${r.erledigt_am}` : 'bereit', ton: 'erfolg' }}
					/>
				{/each}
			</ul>
		{/if}
	{/if}
</section>
