<!-- @component FehlbestandTabelle — die Zeilen des Fehlbestands, sortierbar über die Köpfe.

     Eine eigene Datei, damit FehlbestandBericht unter 200 Zeilen bleibt. Vorgabe ist die
     Reihenfolge des Regals, wie der Server sie liefert (Signatur, dann Titel); „Gefunden“ zeigt
     zuerst, was noch fehlt. Der Ausdruck bleibt beim Regal: Er ist zum Absuchen. -->
<script module>
	import { ORDNUNG } from '../../utils/listenDruck.js';

	/** Noch zu suchen, gefunden, anderswo schon endgültig gelöscht. @param {any} e */
	const stand = (e) => (e.gefunden_am ? 1 : e.exemplar_id ? 0 : 2);
	/** @param {any} a @param {any} b */
	const nachTitel = (a, b) => ORDNUNG.compare(a.titel ?? '', b.titel ?? '');
	/** @param {any} a @param {any} b */
	const nachStand = (a, b) => stand(a) - stand(b);
</script>

<script>
	import Tabelle from '../ui/Tabelle.svelte';
	import TabelleSortierKopf, {
		naechsteSortierung,
		ordne,
		wieGeliefert
	} from '../ui/TabelleSortierKopf.svelte';
	import Kaestchen from '../ui/Kaestchen.svelte';
	import StatusChip from '../ui/StatusChip.svelte';
	import { aufgedruckteNummer } from '../../utils/altsoftwareEtikett.js';

	/** @type {{ eintraege: any[], gefundenLaeuft: Set<string>, ongefunden: (exemplarId: string) => void }} */
	let { eintraege, gefundenLaeuft, ongefunden } = $props();

	let sortierung = $state.raw({ spalte: 'signatur', absteigend: false });
	const geordnet = $derived.by(() => {
		const regal = wieGeliefert(eintraege);
		return ordne(
			eintraege,
			sortierung,
			{ signatur: regal, titel: nachTitel, gefunden: nachStand },
			regal
		);
	});
	/** @param {string} spalte */
	const onsortiere = (spalte) => (sortierung = naechsteSortierung(sortierung, spalte));
</script>

<div class="overflow-x-auto">
	<Tabelle beschriftung="Fehlbestand">
		<thead>
			<tr>
				<TabelleSortierKopf {sortierung} {onsortiere} spalte="signatur" text="Signatur" />
				<TabelleSortierKopf {sortierung} {onsortiere} spalte="titel" text="Titel" />
				<th>Barcode</th>
				<!-- Zum Abhaken beim Regal-Absuchen: mit Tastatur/Maus am Bildschirm,
				     oder auf dem Ausdruck mit dem Stift — beides bleibt möglich. -->
				<TabelleSortierKopf
					{sortierung}
					{onsortiere}
					spalte="gefunden"
					text="Gefunden"
					class="w-24 text-center no-print"
				/>
			</tr>
		</thead>
		<tbody>
			{#each geordnet as e (e.barcode_id)}
				{const istGefunden = $derived(Boolean(e.gefunden_am))}
				<tr>
					<td class="whitespace-nowrap">{e.signatur || '–'}</td>
					<!-- w-full: Die Zelle nimmt den Rest der Breite, und ein langer Titel läuft um.
					     Gekürzt stünde der Rest nur in einer Sprechblase, die ohne Maus nicht erscheint. -->
					<td class="w-full">
						<span
							class="block text-body-medium-emphasized {istGefunden
								? 'text-on-surface-variant line-through'
								: 'text-on-surface'}"
						>
							{e.titel}
						</span>
						{#if e.autor}
							<span class="block text-sm text-on-surface-variant">{e.autor}</span>
						{/if}
					</td>
					<td class="font-mono whitespace-nowrap">{aufgedruckteNummer(e.barcode_id)}</td>
					<td class="text-center no-print">
						{#if istGefunden}
							<StatusChip ton="erfolg" text="Gefunden" />
						{:else if e.exemplar_id}
							<!-- Der Haken steht, solange der Fund verbucht wird; scheitert er, geht er weg,
							     sonst stünde ein Buch als gefunden da, das weiter fehlt. -->
							<Kaestchen
								checked={gefundenLaeuft.has(e.exemplar_id)}
								disabled={gefundenLaeuft.has(e.exemplar_id)}
								onclick={() => ongefunden(e.exemplar_id)}
								aria-label="{e.titel} als gefunden markieren und zurück in Umlauf bringen"
							/>
						{:else}
							<span
								role="img"
								class="text-sm text-on-surface-variant"
								data-tip="Bereits endgültig gelöscht"
								aria-label="Bereits endgültig gelöscht"
							>
								–
							</span>
						{/if}
					</td>
				</tr>
			{/each}
		</tbody>
	</Tabelle>
</div>
