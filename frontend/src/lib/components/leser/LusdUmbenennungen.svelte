<!-- @component LusdUmbenennungen — die Paare aus einem Bestandsschüler und einer Zeile der
     Datei, die dieselbe Person sein könnten (Backend: internal/lusd/paarung.go, klassensprung.go).

     Der Export der Schule hat keine Schüler-ID; eine Namensänderung oder Datumskorrektur
     in der LUSD ergäbe sonst Abgänger + Neuanlage, ein gleicher Name über mehr als einen
     Jahrgang eine falsche Zuordnung. Der Admin kreuzt an, welche Paare stimmen: bestätigt
     heißt, der bestehende Datensatz (Ausweis, Bücher, Historie) übernimmt die Zeile.
     „sicher" (Schuleintritt trifft) ist vorangekreuzt, „vermutlich" nicht. -->
<script>
	import Icon from '../ui/Icon.svelte';
	import Kaestchen from '../ui/Kaestchen.svelte';
	import { mehrfachauswahl } from '../../actions/mehrfachauswahl.js';
	import { SvelteSet } from 'svelte/reactivity';
	import { anzahlText } from '../../utils/format.js';

	/**
	 * @type {{
	 *   paare: import('./lusdVorschauRubriken.js').UmbenennungDiff[],
	 *   gewaehlt: SvelteSet<number>,
	 *   abgeschlossen?: boolean
	 * }}
	 */
	let { paare, gewaehlt = new SvelteSet(), abgeschlossen = false } = $props();

	/** @param {number} zeile */
	function umschalten(zeile) {
		if (gewaehlt.has(zeile)) gewaehlt.delete(zeile);
		else gewaehlt.add(zeile);
	}

	/** @param {string | undefined} iso */
	function datum(iso) {
		if (!iso) return '';
		const [j, m, t] = iso.split('-');
		return `${t}.${m}.${j}`;
	}

	const bestaetigte = $derived(paare.filter((p) => p.bestaetigt).length);
</script>

{#if paare.length > 0}
	<details class="group py-1" open>
		<summary
			class="flex items-center justify-between py-3 cursor-pointer select-none marker:content-none [&::-webkit-details-marker]:hidden"
		>
			<div class="min-w-0 flex items-center gap-2">
				<Icon name="person_edit" class="text-primary" />
				<div class="min-w-0">
					<p class="text-label-large text-on-surface">Vermutlich dieselbe Person</p>
					<p class="text-xs text-on-surface-variant mt-0.5">
						{#if abgeschlossen}
							{bestaetigte} von {anzahlText(paare.length, 'Paar', 'Paaren')} bestätigt. Bestätigte Schüler
							behielten ihren Datensatz, die übrigen Zeilen wurden neu angelegt.
						{:else}
							Ein Schüler aus dem Bestand und eine Zeile der Datei, die dieselbe Person sein
							könnten, etwa nach einer Namensänderung oder Datumskorrektur in der LUSD. Angekreuzt
							heißt: derselbe Datensatz übernimmt die Angaben der Zeile, Ausweis und Bücher bleiben.
							Nicht angekreuzt: Die Zeile wird neu angelegt, der Datensatz gilt als nicht in der
							Datei.
						{/if}
					</p>
				</div>
			</div>
			<span class="text-lg font-black tabular-nums shrink-0 ml-4 text-primary">{paare.length}</span>
		</summary>
		<ul class="divide-y divide-outline-variant pb-2" use:mehrfachauswahl>
			{#each paare as p (p.zeile)}
				<li class="py-2 pl-5 text-xs">
					<label class="flex items-start gap-3 cursor-pointer">
						{#if abgeschlossen}
							<span class="size-4.5 shrink-0 text-primary" aria-hidden="true">
								{#if p.bestaetigt}<Icon name="check_circle" groesse={18} />{/if}
							</span>
						{:else}
							<Kaestchen
								checked={gewaehlt.has(p.zeile)}
								onchange={() => umschalten(p.zeile)}
								aria-label="Paar bestätigen: {p.alt_vorname} {p.alt_nachname} ist {p.neu_vorname} {p.neu_nachname}"
							/>
						{/if}
						<span class="min-w-0 flex-1 space-y-0.5">
							<span class="flex flex-wrap items-center gap-x-2 gap-y-0.5">
								<span class="text-on-surface text-body-small-emphasized">
									{p.alt_vorname}
									{p.alt_nachname}
									<span class="font-mono text-on-surface-variant">{p.alt_klasse}</span>
								</span>
								<Icon name="arrow_forward" groesse={18} class="text-on-surface-variant" />
								<span class="text-on-surface text-body-small-emphasized">
									{p.neu_vorname}
									{p.neu_nachname}
									<span class="font-mono text-on-surface-variant">{p.neu_klasse}</span>
								</span>
								{#if p.sicher}
									<span
										class="rounded-full bg-primary-container text-on-primary-container px-2 py-0.5 text-label-small"
									>
										sicher
									</span>
								{:else}
									<span
										class="rounded-full bg-surface-container-high text-on-surface-variant px-2 py-0.5 text-label-small"
									>
										vermutlich
									</span>
								{/if}
								{#if p.war_abgaenger}
									<span
										class="rounded-full bg-surface-container-high text-on-surface-variant px-2 py-0.5 text-label-small"
									>
										bereits ehemalig
									</span>
								{/if}
								{#if abgeschlossen && p.bestaetigt}
									<span class="text-primary text-body-small-emphasized">bestätigt</span>
								{/if}
							</span>
							<span class="block text-on-surface-variant">
								{p.grund}{#if p.alt_geburtsdatum && p.neu_geburtsdatum && p.alt_geburtsdatum !== p.neu_geburtsdatum}&nbsp;·
									Geburtsdatum {datum(p.alt_geburtsdatum)} → {datum(p.neu_geburtsdatum)}{/if}
							</span>
						</span>
					</label>
				</li>
			{/each}
		</ul>
	</details>
{/if}
