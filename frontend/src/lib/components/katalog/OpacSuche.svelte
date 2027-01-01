<script>
	import { onMount } from 'svelte';
	import Button from '../ui/Button.svelte';
	import Icon from '../ui/Icon.svelte';
	import Wasserzeichen from '../ui/Wasserzeichen.svelte';
	import StatusChip from '../ui/StatusChip.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import OpacAnmelden from './OpacAnmelden.svelte';
	import OpacInhalt from './OpacInhalt.svelte';
	import { ABMELDEN_NACH_MS, erzeugeEigenesKonto } from './eigenesKonto.svelte.js';
	import { schule } from '../../stores/schule.svelte.js';
	import { nachLeerlauf } from '../../utils/leerlauf.js';

	const eigenes = erzeugeEigenesKonto();
	const konto = $derived(eigenes.konto);
	onMount(() => void schule.lade());
	$effect(() => {
		if (konto) return nachLeerlauf(ABMELDEN_NACH_MS, eigenes.beende);
	});
	// Mit dem Schülerkonto beginnt der Katalog mit der Anmeldung: ein Weg für alle, danach geht alles.
	// Zum Vorführen steht sie immer da, für den Demo-Zugang (beispielkonto.js).
	const mitAnmeldung = $derived(schule.schuelerkonto || schule.schueleransicht);
</script>

<!-- Der Zurück-Knopf holt die verlassene Seite so wieder, wie sie war, samt dem angemeldeten Kind. -->
<svelte:window onpagehide={eigenes.beende} />

{#if !schule.name}
	<!-- Erst die Antwort des Servers sagt, ob der Katalog mit der Anmeldung beginnt. -->
	<main class="flex min-h-screen items-center justify-center bg-surface">
		<Ladekreis etikett="Katalog lädt" size="lg" />
	</main>
{:else if mitAnmeldung && !konto}
	<OpacAnmelden {eigenes} />
{:else}
	<main class="min-h-screen bg-surface flex flex-col relative overflow-x-hidden">
		<Wasserzeichen />

		<header
			class="bg-surface-container-lowest border-b border-outline-variant px-6 py-4 flex flex-wrap items-center justify-between gap-x-3 gap-y-2 relative z-10"
		>
			<div class="flex items-center gap-3">
				<Icon name="menu_book" />
				<div>
					<h1 class="text-lg text-on-surface leading-tight">{schule.name}</h1>
					<p class="text-sm text-on-surface-variant">
						{konto ? 'Medienkatalog' : 'Öffentlicher Medienkatalog'}
					</p>
				</div>
			</div>
			{#if konto}
				{#if konto.demo}
					<div class="sm:ml-auto"><StatusChip text="Demo mit erfundenen Daten" /></div>
				{/if}
				<!-- Wer angemeldet ist, steht über beiden Reitern: Am Rechner für alle ist es vielleicht noch
				     das Kind davor. -->
				<div class="flex w-full items-center justify-between gap-3 sm:w-auto">
					<p class="min-w-0 wrap-break-word text-sm text-on-surface">
						{konto.klasse ? `${konto.name}, Klasse ${konto.klasse}` : konto.name}
					</p>
					<Button variant="ghost" onclick={eigenes.abmelden}>Abmelden</Button>
				</div>
			{:else}
				<StatusChip icon="verified_user" text="DSGVO-konform · Keine Namen sichtbar" />
			{/if}
		</header>

		<OpacInhalt {eigenes} />
	</main>
{/if}
