<!-- @component StatistikFaecher — die Analyse „Fächer“ der Statistik: je Fach die Exemplare im
     Bestand, die Ausleihen im gewählten Zeitraum und die Ausleihen je Exemplar, sortierbar.
     Ein eigenes Bauteil neben der Titeltabelle der Renner und Ladenhüter, weil die Zeilen Fächer
     sind: kein Cover, kein Autor, vier Zahlenspalten. -->
<script>
	import { formatZahl as num } from '../../utils/format.js';
	import { ORDNUNG } from '../../utils/listenDruck.js';
	import Tabelle from '../ui/Tabelle.svelte';
	import TabelleSortierKopf, { naechsteSortierung, ordne } from '../ui/TabelleSortierKopf.svelte';

	/** @typedef {{ fach: string, exemplare: number, ausleihen: number }} FachZeile */
	/** @type {{ faecher: FachZeile[] }} */
	let { faecher } = $props();

	const name = (/** @type {FachZeile} */ f) => f.fach || 'Ohne Fach';
	// Ohne Exemplar im Bestand gibt es keine Quote; solche Zeilen stehen beim Pfeil nach unten am Ende.
	const quote = (/** @type {FachZeile} */ f) => (f.exemplare > 0 ? f.ausleihen / f.exemplare : -1);
	/** @type {Record<string, (a: FachZeile, b: FachZeile) => number>} */
	const SPALTEN = {
		fach: (a, b) => ORDNUNG.compare(name(a), name(b)),
		exemplare: (a, b) => a.exemplare - b.exemplare,
		ausleihen: (a, b) => a.ausleihen - b.ausleihen,
		quote: (a, b) => quote(a) - quote(b)
	};
	// Vorgabe: die gefragtesten Fächer zuerst, gemessen an ihrem Bestand.
	let sortierung = $state.raw({ spalte: 'quote', absteigend: true });
	const geordnet = $derived(ordne(faecher, sortierung, SPALTEN, SPALTEN.fach));
	const sortiere = (/** @type {string} */ spalte) =>
		(sortierung = naechsteSortierung(sortierung, spalte));
	const EINE_STELLE = { minimumFractionDigits: 1, maximumFractionDigits: 1 };
</script>

<p class="text-sm text-on-surface-variant mb-3">
	Ausleihen im gewählten Zeitraum, geteilt durch die Exemplare des Fachs im Bestand
</p>
<Tabelle beschriftung="Fächer: Exemplare und Ausleihen je Fach" sticky>
	<thead>
		<tr>
			<TabelleSortierKopf {sortierung} onsortiere={sortiere} spalte="fach" text="Fach" />
			<TabelleSortierKopf
				{sortierung}
				onsortiere={sortiere}
				spalte="exemplare"
				text="Exemplare"
				class="text-right"
			/>
			<TabelleSortierKopf
				{sortierung}
				onsortiere={sortiere}
				spalte="ausleihen"
				text="Ausleihen"
				class="text-right"
			/>
			<TabelleSortierKopf
				{sortierung}
				onsortiere={sortiere}
				spalte="quote"
				text="Ausleihen je Exemplar"
				class="text-right"
			/>
		</tr>
	</thead>
	<tbody>
		{#each geordnet as f (f.fach)}
			<tr>
				<td class={f.fach ? '' : 'text-on-surface-variant'}>{name(f)}</td>
				<td class="tabular-nums text-right">{num(f.exemplare)}</td>
				<td class="tabular-nums text-right">{num(f.ausleihen)}</td>
				<td class="tabular-nums text-right text-body-medium-emphasized">
					{f.exemplare > 0 ? quote(f).toLocaleString('de-DE', EINE_STELLE) : '–'}
				</td>
			</tr>
		{/each}
	</tbody>
</Tabelle>
