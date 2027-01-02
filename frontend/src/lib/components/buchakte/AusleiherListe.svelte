<!-- @component AusleiherListe — wer dieses Buch gerade hat, eine Zeile je Exemplar.
     Ein Klick auf den Namen legt den Schüler-Barcode in den Scan-Kanal und springt
     zurück: derselbe Weg wie ein Scan am Pult. Ohne das Recht zu scannen bleibt der Name Text.

     Überfällig trägt Farbe, Zeichen und für Vorleseprogramme das Wort, wie in der Leserakte
     (UeberfaelligZeichen.svelte); ein gesuchtes Buch trägt den Chip der Leserakte. -->
<script>
	import GesuchtChip from './GesuchtChip.svelte';
	import UeberfaelligZeichen from './UeberfaelligZeichen.svelte';
	import SuchZustand from '../ui/SuchZustand.svelte';
	import { appState } from '../../../inventur/lib/store.svelte.js';
	import { authStore } from '../../stores/authStore.svelte.js';
	import { hatRecht } from '../../menue.js';
	import { istUeberfaellig } from '../../utils/ueberfaellig.js';
	import { aufgedruckteNummer } from '../../utils/altsoftwareEtikett.js';

	/**
	 * @type {{
	 *   zeilen: any[],
	 *   onBack: () => void,
	 *   fmtDate: (d: string) => string
	 * }}
	 */
	let { zeilen, onBack, fmtDate } = $props();

	const darfScannen = $derived(hatRecht(authStore.currentUser, 'perform_actions'));
</script>

{#snippet leser(/** @type {any} */ b)}
	{b.schueler_name}
	{b.schueler_nachname}
	<span class="text-xs font-normal text-on-surface-variant ml-1">
		· {b.klasse || 'Klasse unbekannt'}
	</span>
{/snippet}

<div class="w-full">
	<ul class="divide-y divide-outline-variant">
		{#each zeilen as b, _i (_i)}
			<!-- Dauerleihe (Kollegium): keine Frist, nie überfällig — wie in der Akte. -->
			{const dauerleihe = $derived(!!b.ist_dauerleihe)}
			{const ueberfaellig = $derived(istUeberfaellig(b))}
			<li class="px-5 py-3.5 flex items-center justify-between group max-sm:px-0">
				<div class="flex items-center gap-3 min-w-0">
					<div
						class="w-9 h-9 rounded-full bg-surface-container-highest text-on-surface-variant flex items-center justify-center text-label-medium shrink-0"
					>
						{b.schueler_name?.[0] ?? ''}{b.schueler_nachname?.[0] ?? ''}
					</div>
					<div class="min-w-0">
						<div class="flex min-w-0 items-center gap-2">
							{#if darfScannen}
								<button
									onclick={() => {
										appState.triggerStudentScan = b.schueler_barcode;
										onBack();
									}}
									class="text-body-medium-emphasized text-on-surface hover:underline text-left cursor-pointer min-w-0 wrap-break-word sm:truncate block rounded"
								>
									{@render leser(b)}
								</button>
							{:else}
								<p
									class="min-w-0 text-body-medium-emphasized text-on-surface wrap-break-word sm:truncate"
								>
									{@render leser(b)}
								</p>
							{/if}
							{#if b.gesucht_seit}
								<GesuchtChip seit={b.gesucht_seit} />
							{/if}
						</div>
						<p class="text-xs text-on-surface-variant font-mono mt-0.5">
							Exemplar: <span class="whitespace-nowrap">
								{aufgedruckteNummer(b.exemplar_barcode)}
							</span>
						</p>
					</div>
				</div>
				<div class="text-right shrink-0 ml-4 flex gap-6 items-center">
					<div class="text-right hidden sm:block">
						<p class="text-label-small text-on-surface-variant">Ausgeliehen</p>
						<p class="text-body-medium-emphasized text-on-surface-variant">
							{fmtDate(b.ausgeliehen_am)}
						</p>
					</div>
					<div class="text-right">
						<p class="text-label-small text-on-surface-variant">Rückgabe bis</p>
						<p
							class="flex items-center justify-end gap-1 text-body-medium-emphasized {ueberfaellig
								? 'text-error'
								: 'text-on-surface'}"
						>
							{dauerleihe ? 'ohne Frist' : fmtDate(b.rueckgabe_frist)}
							{#if ueberfaellig}
								<UeberfaelligZeichen />
							{/if}
						</p>
					</div>
				</div>
			</li>
		{/each}
	</ul>
	{#if zeilen.length === 0}
		<SuchZustand symbol="search" titel="Keine Ausleihen gefunden" />
	{/if}
</div>
