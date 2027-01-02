<!-- @component BestandsbuchAbschnitt — ein Topf eines Bestandsbuchs oder die Aussonderungen im
     Schulbuch-Bestand: Überschrift mit Zahl, Tabelle und „Mehr laden".

     Der Bildschirm zeichnet zuerst 50 Zeilen, wie die Katalogsuche: Ein Zeitraum kann
     Zehntausende Zugänge haben, etwa am Tag eines Listenimports, und sie alle zu zeichnen hält
     die Seite Sekunden an. Vollständig bleiben die Zahl in der Überschrift und der Ausdruck.

     Geordnet wird nur nach dem Datum, auf- oder absteigend; absteigend ist das genaue Spiegelbild
     des Buchs. Der Ausdruck bleibt in der Reihenfolge des Buchs. -->
<script>
	import Abschnitt from '../ui/Abschnitt.svelte';
	import Button from '../ui/Button.svelte';
	import Tabelle from '../ui/Tabelle.svelte';
	import TabelleSortierKopf, {
		naechsteSortierung,
		ordne,
		wieGeliefert
	} from '../ui/TabelleSortierKopf.svelte';
	import BestandsbuchBarcodes from './BestandsbuchBarcodes.svelte';
	import { anzahlText, formatDatum, formatZahl } from '../../utils/format.js';

	const SCHRITT = 50;

	/**
	 * @type {{
	 *   abschnitt: { titel: string, exemplare: number, zeilen: any[] },
	 *   spalten: {kopf: string, feld: string, klasse?: string}[],
	 *   buchname: string,
	 *   nichts: import('svelte').Snippet
	 * }}
	 */
	let { abschnitt, spalten, buchname, nichts } = $props();

	let grenze = $state(SCHRITT);
	// Die Überschrift zählt Exemplare, „Mehr laden" Zeilen: Eine Zeile trägt alle Exemplare
	// eines Titels von einem Tag. Der Knopf nennt deshalb das Wort, sonst läse sich „noch 5 übrig"
	// als fünf Bücher.
	const exemplare = $derived(abschnitt.exemplare);
	const anzahl = $derived(abschnitt.zeilen.length);
	let sortierung = $state.raw({ spalte: 'datum', absteigend: false });
	const geordnet = $derived(
		ordne(abschnitt.zeilen, sortierung, { datum: wieGeliefert(abschnitt.zeilen) })
	);
	const sichtbar = $derived(geordnet.slice(0, grenze));
	/** @param {string} spalte */
	const onsortiere = (spalte) => (sortierung = naechsteSortierung(sortierung, spalte));
</script>

<Abschnitt
	titel="{abschnitt.titel} · {formatZahl(exemplare)} {exemplare === 1 ? 'Exemplar' : 'Exemplare'}"
/>
{#if anzahl === 0}
	{@render nichts()}
{:else}
	<Tabelle beschriftung="{buchname}, {abschnitt.titel}">
		<thead>
			<tr>
				{#each spalten as spalte (spalte.feld)}
					{#if spalte.feld === 'datum'}
						<TabelleSortierKopf {sortierung} {onsortiere} spalte="datum" text={spalte.kopf} />
					{:else}
						<th>{spalte.kopf}</th>
					{/if}
				{/each}
			</tr>
		</thead>
		<tbody>
			<!-- Nach der Zeile selbst, nicht nach ihrer Stelle: Aufgeklappt bleibt beim Sortieren, was
			     aufgeklappt war. -->
			{#each sichtbar as zeile (zeile)}
				<tr>
					{#each spalten as spalte (spalte.feld)}
						<td class={spalte.klasse ?? ''}>
							{#if spalte.feld === 'barcodes'}
								<BestandsbuchBarcodes barcodes={zeile.barcodes} anzahl={zeile.anzahl} />
							{:else}
								{spalte.feld === 'datum' ? formatDatum(zeile.datum) : zeile[spalte.feld]}
							{/if}
						</td>
					{/each}
				</tr>
			{/each}
		</tbody>
	</Tabelle>
	{#if grenze < anzahl}
		<div class="flex justify-center pt-2">
			<Button variant="secondary" onclick={() => (grenze += SCHRITT)}>
				Mehr laden, noch {anzahlText(anzahl - grenze, 'Zeile', 'Zeilen')} übrig
			</Button>
		</div>
	{/if}
{/if}
