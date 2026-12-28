<!-- @component LusdVorschau — was der LUSD-Import ändert, vor dem Import als Vorschau, danach als
     Ergebnis. Oben steht, was jemand klären muss; was leer ist, fehlt. -->
<script>
	import Icon from '../ui/Icon.svelte';
	import LusdUmbenennungen from './LusdUmbenennungen.svelte';
	import { modusInfo, rubriken } from './lusdVorschauRubriken.js';
	import { formatZahl } from '../../utils/format.js';

	/**
	 * @type {{
	 *   ergebnis: import('./lusdVorschauRubriken.js').LusdPreviewResult,
	 *   gewaehlt: import('svelte/reactivity').SvelteSet<number>,
	 *   abgeschlossen?: boolean,
	 *   darfKarenz?: boolean,
	 *   darfZuordnen?: boolean
	 * }}
	 */
	let {
		ergebnis,
		gewaehlt,
		abgeschlossen = false,
		darfKarenz = false,
		darfZuordnen = false
	} = $props();

	// Ohne Satz für „Nichts zu klären“: Er stünde auch unter der Warnung vor auffällig vielen Ehemaligen.
	/** @type {{ key: import('./lusdVorschauRubriken.js').Rubrik['gruppe'], titel: string, leer?: string }[]} */
	const GRUPPEN = [
		{ key: 'klaeren', titel: 'Zu klären' },
		{ key: 'aendert', titel: 'Ändert sich', leer: 'Keine Änderungen' },
		{ key: 'bleibt', titel: 'Bleibt' }
	];

	const info = $derived(modusInfo(ergebnis.modus));
	const gefuellt = $derived(
		rubriken(ergebnis, darfKarenz, darfZuordnen).filter((r) => r.items.length > 0)
	);
	const paare = $derived(ergebnis.umbenennungen ?? []);
	// Nach dem Import ist über die Paare entschieden, zu klären ist an ihnen nichts mehr.
	const paareGruppe = $derived(abgeschlossen ? 'aendert' : 'klaeren');
	// Ein angekreuztes Paar ändert einen Datensatz, steht aber unter „Zu klären“.
	const paarGewaehlt = $derived(paare.some((p) => gewaehlt.has(p.zeile)));
</script>

<div class="space-y-4">
	<p
		class="text-body-small-emphasized rounded-xl p-3 {info.warn
			? 'bg-error-container text-on-error-container'
			: 'text-on-surface-variant'}"
	>
		{info.text}
	</p>
	<div class="space-y-8">
		{#each GRUPPEN as gruppe (gruppe.key)}
			{const zeilen = $derived(gefuellt.filter((r) => r.gruppe === gruppe.key))}
			{const mitPaaren = $derived(paare.length > 0 && gruppe.key === paareGruppe)}
			{#if zeilen.length > 0 || mitPaaren || gruppe.leer}
				<section aria-label={gruppe.titel}>
					<h4 class="text-title-small text-on-surface-variant">{gruppe.titel}</h4>
					{#if zeilen.length > 0 || mitPaaren}
						<div class="divide-y divide-outline-variant">
							{#if mitPaaren}<LusdUmbenennungen {paare} {gewaehlt} {abgeschlossen} />{/if}
							{#each zeilen as rubrik (rubrik.key)}{@render rubrikZeile(rubrik)}{/each}
						</div>
					{:else}
						<p class="py-3 text-sm text-on-surface-variant">
							{paarGewaehlt ? 'Keine weiteren Änderungen' : gruppe.leer}
						</p>
					{/if}
				</section>
			{/if}
		{/each}
	</div>
</div>

{#snippet rubrikZeile(/** @type {import('./lusdVorschauRubriken.js').Rubrik} */ rubrik)}
	<details class="group py-1">
		<summary
			class="flex items-center justify-between py-3 cursor-pointer select-none marker:content-none [&::-webkit-details-marker]:hidden"
		>
			<div class="min-w-0 flex items-center gap-2 text-on-surface-variant">
				<Icon name="chevron_right" groesse={18} class="transition-transform group-open:rotate-90" />
				<div class="min-w-0">
					<p class="text-label-large text-on-surface">{rubrik.label}</p>
					<p class="text-xs text-on-surface-variant mt-0.5">{rubrik.hint}</p>
				</div>
			</div>
			<span class="text-lg font-black tabular-nums shrink-0 ml-4 {rubrik.valueClass}">
				{formatZahl(rubrik.items.length)}
			</span>
		</summary>
		<ul class="pb-2">
			{#each rubrik.items as item (item.id)}
				<li class="py-2 pl-5 flex items-center justify-between gap-3 text-xs">
					<span class="text-on-surface truncate text-body-small-emphasized">
						{`${item.vorname} ${item.nachname}`}
					</span><span class="text-on-surface-variant font-mono shrink-0">
						{item.alte_klasse && item.neue_klasse
							? `${item.alte_klasse} → ${item.neue_klasse}`
							: item.neue_klasse || item.alte_klasse || '–'}
					</span>
				</li>
			{/each}
		</ul>
	</details>
{/snippet}
