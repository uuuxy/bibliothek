<script>
	/**
	 * @component SchlagwortTabelle
	 * Die Zeilen der Schlagwort-Pflege (Schlagworte): Wort mit Verweisen, Titelzahl,
	 * Filter-Schalter, Menü — und vorn das Kästchen zum Markieren, für das Löschen mehrerer
	 * Wörter auf einmal (docs/OFFEN.md 4.20, wie die bisherige Bibliothekssoftware „Datenbearbeitung").
	 *
	 * Bauform nach M3 Lists: „Use checkboxes to select multiple items", „The selected state
	 * applies to the entire list item" — die markierte Zeile trägt aria-selected, Tabelle färbt
	 * sie secondary-container. Zählung als „trailing text", Schalter „to toggle settings on or
	 * off", das Menü als „supplementary action … in the trailing position".
	 */
	import Tabelle from '../ui/Tabelle.svelte';
	import TabelleSortierKopf from '../ui/TabelleSortierKopf.svelte';
	import Kaestchen from '../ui/Kaestchen.svelte';
	import { mehrfachauswahl } from '../../actions/mehrfachauswahl.js';
	import { formatZahl } from '../../utils/format.js';
	import Switch from '../ui/Switch.svelte';
	import Menue from '../ui/Menue.svelte';
	import { menueEintraege } from './schlagwortPflege.js';

	/** @typedef {import('./schlagwortPflege.js').SchlagwortZeile} Zeile */

	/** @type {{
	 *   zeilen: Zeile[],
	 *   auswahl: Set<string>,
	 *   onumschalten: (id: string) => void,
	 *   onalle: () => void,
	 *   onfilter: (z: Zeile, an: boolean) => void,
	 *   onwahl: (z: Zeile, id: string) => void,
	 *   sortierung?: { spalte: string, absteigend: boolean },
	 *   onsortiere?: (spalte: string) => void
	 * }} */
	let { zeilen, auswahl, onumschalten, onalle, onfilter, onwahl, sortierung, onsortiere } =
		$props();
	// Geordnet wird am Server (schlagwortPflegeListe.svelte.js), die Köpfe sagen nur, wonach.
	const kopf = $derived({ sortierung, onsortiere });

	const markiert = $derived(zeilen.filter((z) => auswahl.has(z.id)).length);
	const alle = $derived(zeilen.length > 0 && markiert === zeilen.length);
</script>

<div class="overflow-x-auto" {@attach mehrfachauswahl}>
	<Tabelle beschriftung="Schlagworte mit Titelzahl, Filter und Aktionen">
		<thead>
			<tr>
				<th class="w-10">
					<!-- Ohne Zeilen gesperrt: Kaestchen hält einen eigenen Stand, solange `checked` sich
					     nicht ändert — über einer leeren Liste blieb es sonst angehakt. -->
					<Kaestchen
						data-auswahl-alle
						checked={alle}
						indeterminate={markiert > 0 && !alle}
						disabled={zeilen.length === 0}
						onchange={onalle}
						aria-label="Alle angezeigten Schlagworte auswählen"
					/>
				</th>
				<TabelleSortierKopf {...kopf} spalte="wort" text="Schlagwort" />
				<TabelleSortierKopf {...kopf} spalte="titel" text="Titel" class="text-right" />
				<TabelleSortierKopf {...kopf} spalte="filter" text="Filter im Portal" />
				<th><span class="sr-only">Aktionen</span></th>
			</tr>
		</thead>
		<tbody>
			{#each zeilen as z (z.id)}
				<tr aria-selected={auswahl.has(z.id)}>
					<td>
						<Kaestchen
							checked={auswahl.has(z.id)}
							onchange={() => onumschalten(z.id)}
							aria-label="„{z.wort}“ auswählen"
						/>
					</td>
					<td>
						<div>{z.wort}</div>
						{#if z.verweis_auf_id}
							<div class="text-xs text-on-surface-variant">Verweis auf „{z.verweis_auf}“</div>
						{:else if z.verweise.length}
							<div class="text-xs text-on-surface-variant">auch: {z.verweise.join(', ')}</div>
						{/if}
					</td>
					<td class="text-right tabular-nums">{z.verweis_auf_id ? '' : formatZahl(z.titel)}</td>
					<td>
						{#if !z.verweis_auf_id}
							<Switch
								checked={z.ist_filter}
								etikett="„{z.wort}“ als Filter im Portal"
								onchange={(an) => onfilter(z, an)}
							/>
						{/if}
					</td>
					<td class="w-12 text-right">
						<Menue
							etikett="Aktionen für „{z.wort}“"
							eintraege={menueEintraege(z)}
							onwahl={(id) => onwahl(z, id)}
						/>
					</td>
				</tr>
			{/each}
		</tbody>
	</Tabelle>
</div>
