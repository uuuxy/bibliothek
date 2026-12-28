<!-- @component StatistikTitelZeilen — die Zeilen der Detailseite der Statistik: Cover, Titel zur Akte,
     Autor, Fach, Signatur und Jahr, bei den Titeln eines Fachs die Exemplare; rechts die Ausleihen.
     „Nie“ steht nur, wenn die Seite alle Zeiträume zählt und keine gelöschte Ausleihe den Titel als
     früher geliehen ausweist; sonst hieße 0: nicht in diesem Zeitraum. -->
<script>
	import BuchCover from '../ui/BuchCover.svelte';
	import TitelZurAkte from './TitelZurAkte.svelte';
	import { anzahlText } from '../../utils/format.js';
	import { signaturenDerZeile } from '../../utils/exemplarSignaturen.js';

	/** @type {{ zeilen: any[], alleZeitraeume: boolean }} */
	let { zeilen, alleZeitraeume } = $props();
	const exemplare = (/** @type {number} */ n) => anzahlText(n, 'Exemplar', 'Exemplare');
</script>

<ul class="divide-y divide-outline-variant border-t border-outline-variant">
	<!-- Key ist die Titel-ID: Titel+ISBN taugt nicht, zwei Titel dürfen gleich
	     heissen und beide ohne ISBN sein (doppelter Key = Absturz der Ansicht). -->
	{#each zeilen as row (row.id)}
		{const signaturen = $derived(signaturenDerZeile(row))}
		<li class="py-3.5 flex items-center gap-4">
			<BuchCover
				coverUrl={row.cover_url}
				isbn={row.isbn}
				titel={row.titel}
				nurGespeichert
				dekorativ
			/>
			<div class="min-w-0 flex-1">
				<TitelZurAkte id={row.id} titel={row.titel} />
				<p class="text-xs text-on-surface-variant truncate">
					{row.autor || '–'}
					{#if row.fachbereich}· {row.fachbereich}{/if}
					{#if signaturen}· <span class="font-mono">{signaturen}</span>{/if}
					{#if row.erscheinungsjahr}· {row.erscheinungsjahr}{/if}
					{#if row.exemplare !== undefined}· {exemplare(row.exemplare)}{/if}
				</p>
			</div>
			<div class="shrink-0 text-right">
				{#if row.count === 0 && alleZeitraeume && !row.frueher_geliehen}
					<span class="text-body-medium-emphasized text-warning">Nie</span>
				{:else}
					<span class="text-body-medium-emphasized text-on-surface tabular-nums">{row.count}×</span>
				{/if}
				<span class="block text-body-small-emphasized text-on-surface-variant">geliehen</span>
			</div>
		</li>
	{/each}
</ul>
