<!-- @component StatistikFaecher — die Analyse „Fächer“ der Statistik: je Fach die Exemplare im
     Bestand, die Ausleihen im gewählten Zeitraum und die Ausleihen je Exemplar, sortierbar.
     Ein eigenes Bauteil neben der Titeltabelle der Renner und Ladenhüter, weil die Zeilen Fächer
     sind: kein Cover, kein Autor, vier Zahlenspalten. Ein Fach öffnet die Seite seiner Titel;
     drucke() ruft das Symbol im Kopf der Karte. -->
<script>
	import { appState } from '../../../inventur/lib/store.svelte.js';
	import { uiStore } from '../../stores/uiStore.svelte.js';
	import { snackbars } from '../../stores/snackbars.svelte.js';
	import { formatZahl as num } from '../../utils/format.js';
	import { druckeDokument, FENSTER_BLOCKIERT, ORDNUNG } from '../../utils/listenDruck.js';
	import { baueFaecherDruckHtml, fachName, quoteText } from '../../utils/statistikDruck.js';
	import Tabelle from '../ui/Tabelle.svelte';
	import TabelleSortierKopf, { naechsteSortierung, ordne } from '../ui/TabelleSortierKopf.svelte';

	/** @typedef {{ fach: string, exemplare: number, ausleihen: number }} FachZeile */
	/** @type {{ faecher: FachZeile[] }} */
	let { faecher } = $props();

	const name = (/** @type {FachZeile} */ f) => fachName(f.fach);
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

	/** @param {string} fach */
	function oeffneFach(fach) {
		appState.fachSeite = { fach, gezeigt: 50 };
		uiStore.activeTab = 'stats_detail';
	}

	/** Druckt die Fächer in der Ordnung, in der sie die Tabelle zeigt. */
	export function drucke() {
		const html = baueFaecherDruckHtml(geordnet, appState.statistikAuswahl);
		if (!druckeDokument(html)) snackbars.addToast(FENSTER_BLOCKIERT, 'warning');
	}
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
				<td>
					<!-- Wie der Titel bei den Rennern (TitelZurAkte): Text in der Zeile, unterstrichen beim Zeigen. -->
					<button
						type="button"
						onclick={() => oeffneFach(f.fach)}
						class="block max-w-full min-w-0 cursor-pointer truncate rounded text-left hover:underline text-body-medium-emphasized {f.fach
							? 'text-on-surface'
							: 'text-on-surface-variant'}"
					>
						{name(f)}
					</button>
				</td>
				<td class="tabular-nums text-right">{num(f.exemplare)}</td>
				<td class="tabular-nums text-right">{num(f.ausleihen)}</td>
				<td class="tabular-nums text-right text-body-medium-emphasized">{quoteText(f)}</td>
			</tr>
		{/each}
	</tbody>
</Tabelle>
