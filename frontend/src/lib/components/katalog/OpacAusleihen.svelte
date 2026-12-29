<script>
	/**
	 * @component OpacAusleihen — „Deine Ausleihen“ im öffentlichen Katalog: nach der Anmeldung, was
	 * der Schüler vorgemerkt und was er ausgeliehen hat, die nächste Rückgabe oben, mit „Verlängern“,
	 * wo es geht.
	 */
	import Button from '../ui/Button.svelte';
	import BuchZeile from '../ui/BuchZeile.svelte';
	import Icon from '../ui/Icon.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import SuchZustand from '../ui/SuchZustand.svelte';
	import AusleihListe from '../portal/AusleihListe.svelte';
	import OpacAnmelden from './OpacAnmelden.svelte';
	import { fokusAuffangen } from '../ui/fokusAuffangen.svelte.js';
	import { loeschtVormerkung } from '../../utils/vormerkungLoeschen.js';
	import { vormerkungStand } from '../../utils/vormerkungStand.js';

	/** @type {{ eigenes: ReturnType<typeof import('./eigenesKonto.svelte.js').erzeugeEigenesKonto> }} */
	let { eigenes } = $props();
	const konto = $derived(eigenes.konto);

	/** @type {HTMLElement | undefined} */
	let bereich = $state();
	/** @type {HTMLElement | undefined} */
	let kopf = $state();
	fokusAuffangen(
		() => konto,
		() => bereich,
		() => kopf
	);
</script>

<div bind:this={bereich}>
	{#if konto}
		<div class="flex w-full max-w-3xl items-center justify-between gap-3">
			<h2
				bind:this={kopf}
				tabindex="-1"
				class="min-w-0 wrap-break-word text-title-medium text-on-surface outline-none"
			>
				{konto.klasse ? `${konto.name}, Klasse ${konto.klasse}` : konto.name}
			</h2>
			<Button variant="ghost" onclick={eigenes.abmelden}>Abmelden</Button>
		</div>
		{#if konto.vormerkungen.length > 0}
			<h3 class="mt-4 text-title-medium text-on-surface">Vorgemerkt</h3>
			<ul class="mb-6 w-full max-w-3xl divide-y divide-outline-variant">
				{#each konto.vormerkungen as v (v.id)}
					<BuchZeile
						titel={v.titel}
						coverUrl={v.cover_url}
						isbn={v.isbn}
						chip={{
							text: vormerkungStand(v),
							ton: v.status === 'abholbereit' ? 'erfolg' : 'warten'
						}}
						symbolAktion
					>
						{#snippet aktion()}
							<Button
								variant="symbol"
								size="sm"
								loeschen
								onclick={() => eigenes.loesche(v)}
								disabled={loeschtVormerkung.has(v.id)}
								data-tip="Vormerkung löschen"
								aria-label="Vormerkung löschen"
							>
								{#if loeschtVormerkung.has(v.id)}
									<Ladekreis size="sm" farbe="aktuell" />
								{:else}
									<Icon name="delete" />
								{/if}
							</Button>
						{/snippet}
					</BuchZeile>
				{/each}
			</ul>
			<h3 class="text-title-medium text-on-surface">Ausgeliehen</h3>
		{/if}
		{#if konto.ausleihen.length > 0}
			<AusleihListe ausleihen={konto.ausleihen} mitFrist onverlaengern={eigenes.verlaengere} />
		{:else}
			<SuchZustand
				symbol="menu_book"
				titel="Keine Ausleihen"
				hinweis="Fehlt hier etwas, sag der Bibliothek Bescheid"
			/>
		{/if}
	{:else}
		<OpacAnmelden {eigenes} />
	{/if}
</div>
