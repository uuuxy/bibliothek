<!-- @component Die Bestellhistorie als Tabelle — eine Zeile je Bestellung.

     Eine Kopfzeile für alle Bestellungen statt vier Beschriftungen je Zeile: Der Inhalt
     ist ein gleichförmiger Datensatz mit festen Spalten, also eine Tabelle. Als Karten
     brauchte dieselbe Information rund das Dreifache an Höhe.

     Die Zeile führt in die Detailansicht, statt aufzuklappen und dieselben Angaben noch
     einmal untereinander zu zeigen: role="button" samt Tastaturbedienung, das Chevron zeigt
     nach rechts. Ihren Namen nimmt sie aus den Zellen: Eine eigene Beschriftung verdeckte den
     Stand der Bestellung vor dem Bildschirmleser (WCAG 2.5.3).

     Eigene Datei, weil die Historie den Detail-Zweig trägt: Beides zusammen läge über der
     200-Zeilen-Marke, die in diesem Projekt gilt.

     Jeder Kopf ordnet. Vorgabe ist die Reihenfolge des Servers, die neueste Bestellung zuerst; sie
     gilt auch bei Gleichstand. Die Ordnung steht in appState, weil die Liste der geöffneten
     Bestellung weicht und beim Zurückkehren wieder so dastehen soll. -->
<script module>
	import { ORDNUNG } from '../../utils/listenDruck.js';
	import { standRang } from './BestellStandChip.svelte';
	import { mittelBeschriftung } from './mittel.js';

	/** @type {Record<string, (a: any, b: any) => number>} */
	const SPALTE = {
		lieferant: (a, b) => ORDNUNG.compare(a.lieferant_name ?? '', b.lieferant_name ?? ''),
		mittel: (a, b) => ORDNUNG.compare(mittelBeschriftung(a.mittel), mittelBeschriftung(b.mittel)),
		stand: (a, b) => standRang(a) - standRang(b),
		exemplare: (a, b) => (a.anzahl_exemplare ?? 0) - (b.anzahl_exemplare ?? 0),
		betrag: (a, b) => (a.gesamtbetrag ?? 0) - (b.gesamtbetrag ?? 0)
	};
</script>

<script>
	import { appState } from '../../../inventur/lib/store.svelte.js';
	import { bestellStore } from '../../stores/bestellStore.svelte.js';
	import Tabelle from '../ui/Tabelle.svelte';
	import TabelleSortierKopf, {
		naechsteSortierung,
		ordne,
		wieGeliefert
	} from '../ui/TabelleSortierKopf.svelte';
	import Icon from '../ui/Icon.svelte';
	import StatusChip from '../ui/StatusChip.svelte';
	import BestellStandChip from './BestellStandChip.svelte';
	import { formatZahl } from '../../utils/format.js';

	/**
	 * @type {{
	 *   bestellungen: any[],
	 *   euro: (n: number) => string,
	 *   datum: (iso: string) => string,
	 *   onOeffnen: (id: string) => void
	 * }}
	 */
	let { bestellungen, euro, datum, onOeffnen } = $props();

	const geordnet = $derived(
		ordne(
			bestellungen,
			appState.bestellhistorie.sortierung,
			{ ...SPALTE, datum: wieGeliefert(bestellungen, true) },
			wieGeliefert(bestellungen)
		)
	);
	/** @param {string} spalte */
	const onsortiere = (spalte) => {
		const jetzt = appState.bestellhistorie.sortierung;
		appState.bestellhistorie.sortierung = naechsteSortierung(jetzt, spalte);
	};
	const kopf = $derived({ sortierung: appState.bestellhistorie.sortierung, onsortiere });
</script>

<!-- Flach auf der Seite wie jede Liste: Ein Rahmen machte sie zur Karte (docs/ARCHITEKTUR.md,
     Flächen und Form). -->
<div class="overflow-x-auto">
	<Tabelle beschriftung="Bestellhistorie">
		<thead>
			<tr>
				<TabelleSortierKopf {...kopf} spalte="datum" text="Datum" />
				<TabelleSortierKopf {...kopf} spalte="lieferant" text="Lieferant" />
				<!-- Eigene Spalte, weil der Status vorher IN der Lieferantenzelle stand: Die
			     trägt max-w-0 + truncate, und das Chip wurde auf wenige Pixel zerquetscht —
			     die Angabe war da, aber nicht lesbar. -->
				<!-- Der Topf (Migration 109): Land oder Schulträger. Eigene Spalte aus demselben
			     Grund wie die Bestätigung — in der Lieferantenzelle würde das Chip zerquetscht. -->
				<TabelleSortierKopf {...kopf} spalte="mittel" text="Topf" />
				<TabelleSortierKopf {...kopf} spalte="stand" text="Stand" />
				<TabelleSortierKopf {...kopf} spalte="exemplare" text="Exemplare" class="text-right" />
				{#if bestellStore.preiseErfassen}
					<TabelleSortierKopf {...kopf} spalte="betrag" text="Betrag" class="text-right" />
				{/if}
				<th class="w-8"><span class="sr-only">Bestellung öffnen</span></th>
			</tr>
		</thead>
		<tbody>
			{#each geordnet as b (b.id)}
				<tr
					role="button"
					tabindex="0"
					onclick={() => onOeffnen(b.id)}
					onkeydown={(e) => {
						if (e.key === 'Enter' || e.key === ' ') {
							e.preventDefault();
							onOeffnen(b.id);
						}
					}}
					class="cursor-pointer"
				>
					<td class="whitespace-nowrap tabular-nums text-body-medium-emphasized">
						{datum(b.bestelldatum)}
					</td>
					<!-- max-w-0 mit w-full: Die Zelle nimmt den Rest der Breite, und der Name kürzt sich
					     erst, wenn sie nicht reicht. Ganz steht er in der Bestellung, die die Zeile öffnet. -->
					<td class="w-full max-w-0">
						<span class="block truncate text-on-surface text-body-medium-emphasized">
							{b.lieferant_name}
						</span>
						<span class="block truncate text-sm text-on-surface-variant">
							{b.kundennummer ? 'Kd.-Nr. ' + b.kundennummer : b.lieferant_email}
						</span>
					</td>
					<td class="whitespace-nowrap">
						{#if b.mittel}
							<StatusChip ton="neutral" text={mittelBeschriftung(b.mittel)} />
						{:else}
							<span class="text-sm text-on-surface-variant">ohne Zuordnung</span>
						{/if}
					</td>
					<td class="whitespace-nowrap">
						<BestellStandChip bestellung={b} />
					</td>
					<td class="text-right whitespace-nowrap tabular-nums">
						{formatZahl(b.anzahl_exemplare)}
					</td>
					{#if bestellStore.preiseErfassen}
						<td class="text-right whitespace-nowrap tabular-nums text-body-medium-emphasized">
							{euro(b.gesamtbetrag)}
						</td>
					{/if}
					<!-- Chevron nach rechts: Die Zeile führt weiter, sie klappt nicht mehr auf. -->
					<td class="text-right">
						<Icon name="chevron_right" class="inline-block text-on-surface-variant" />
						<span class="sr-only">Bestellung öffnen</span>
					</td>
				</tr>
			{/each}
		</tbody>
	</Tabelle>
</div>
