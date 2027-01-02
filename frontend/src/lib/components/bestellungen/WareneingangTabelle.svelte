<script>
	import BuchCover from '../ui/BuchCover.svelte';
	import Button from '../ui/Button.svelte';
	import Tabelle from '../ui/Tabelle.svelte';
	import Kaestchen from '../ui/Kaestchen.svelte';
	import { mehrfachauswahl } from '../../actions/mehrfachauswahl.js';
	import LadeFehler from '../ui/LadeFehler.svelte';
	import BestellStandChip from './BestellStandChip.svelte';
	import { bestellStore } from '../../stores/bestellStore.svelte.js';
	import { anzahlText } from '../../utils/format.js';
	import { MITTEL } from './mittel.js';

	/**
	 * @component WareneingangTabelle
	 * Rendert die Liste der erwarteten Lieferungen gruppiert nach Lieferant.
	 *
	 * @prop {any[]} incomingShipments - Array der erwarteten Lieferungen.
	 * @prop {number} totalItems - Gesamtanzahl der Exemplare.
	 * @prop {string[]} gewaehlteExemplare - Bindable Array mit ausgewählten Exemplar-IDs.
	 */
	let { incomingShipments = [], totalItems = 0, gewaehlteExemplare = $bindable([]) } = $props();

	// Hinter dem Händler der Topf: Zwei Bestellungen eines gemischten Warenkorbs kommen vom selben
	// Händler am selben Tag. Eine Alt-Bestellung ohne Zuordnung nennt keinen.
	/** @param {any} group */
	const kopfzeile = (group) =>
		group.mittel in MITTEL
			? `${group.supplierName} · ${MITTEL[group.mittel].label}`
			: group.supplierName;

	let alleGewaehlt = $derived(
		gewaehlteExemplare.length > 0 &&
			gewaehlteExemplare.length ===
				incomingShipments.flatMap((/** @type {any} */ s) =>
					s.items.flatMap((/** @type {any} */ i) => i.exemplar_ids || [])
				).length
	);

	function toggleAll() {
		if (alleGewaehlt) {
			gewaehlteExemplare = [];
		} else {
			gewaehlteExemplare = incomingShipments.flatMap((s) =>
				s.items.flatMap((/** @type {any} */ i) => i.exemplar_ids || [])
			);
		}
	}

	/**
	 * @param {Event} e
	 * @param {string[]} ids
	 */
	function schalteAuswahlUm(e, ids) {
		const target = /** @type {HTMLInputElement} */ (e.target);
		if (target.checked) {
			gewaehlteExemplare = [...gewaehlteExemplare, ...ids];
		} else {
			gewaehlteExemplare = gewaehlteExemplare.filter((id) => !ids.includes(id));
		}
	}
</script>

<div {@attach mehrfachauswahl}>
	<div class="flex flex-wrap items-center justify-between gap-x-4 gap-y-1 mb-3">
		<h3 class="text-title-medium text-on-surface-variant">
			{anzahlText(totalItems, 'Exemplar', 'Exemplare')} erwartet
		</h3>
		{#if incomingShipments.length > 0}
			<Button variant="ghost" size="sm" class="ml-auto" onclick={toggleAll} data-auswahl-alle>
				{alleGewaehlt ? 'Auswahl aufheben' : 'Alle auswählen'}
			</Button>
		{/if}
	</div>

	<!-- Ohne eigenen Scrollkasten: Die Positionen scrollen mit der Seite, der Name des
	     Lieferanten bleibt dabei oben stehen. -->
	<div>
		<!-- Kam der Zulauf nicht, steht der Grund da: „Keine Positionen im Zulauf" hieße, es sei
		     nichts unterwegs. Scheitert nur das Auffrischen, bleibt die Liste von vorhin stehen. -->
		{#if bestellStore.nichtGeladen.zulauf && incomingShipments.length === 0}
			<LadeFehler
				titel="Zulauf nicht geladen"
				text={bestellStore.nichtGeladen.zulauf}
				onerneut={() => bestellStore.loadIncomingShipments()}
			/>
		{:else if incomingShipments.length === 0}
			<div class="py-12 text-center text-sm font-medium text-on-surface-variant">
				Keine Positionen im Zulauf
			</div>
		{:else}
			<!-- Die Liste lädt neu, während jemand sie liest: Die Schlüssel halten jede Bestellung an ihren
			     Zeilen und jede Zeile an ihrem Titel. An der Stelle in der Liste stünde der Fokus auf dem
			     nächsten Titel, wenn ein anderer Platz den Titel darüber einbucht, und die Leertaste
			     markierte den falschen. role="status" liest vor, wenn der Stand ohne Zutun wechselt. -->
			{#each incomingShipments as group (group.id)}
				<div
					data-gruppe={group.id}
					role="status"
					class="sticky top-0 z-10 flex flex-wrap items-center justify-between gap-x-4 gap-y-1 border-b border-outline-variant bg-surface/80 px-4 py-3 backdrop-blur-sm"
				>
					<div class="text-on-surface text-body-large-emphasized">{kopfzeile(group)}</div>
					<div class="flex flex-wrap items-center gap-x-3 gap-y-1">
						<BestellStandChip bestellung={group} />
						<div class="text-body-small-emphasized text-on-surface-variant">
							Bestellt am {group.date}
						</div>
					</div>
				</div>
				<Tabelle beschriftung="Bestellte Exemplare im Zulauf">
					<tbody>
						{#each group.items as item (item.titel_id)}
							{const gewaehlt = $derived(
								item.exemplar_ids.every((/** @type {string} */ id) =>
									gewaehlteExemplare.includes(id)
								)
							)}
							<tr aria-selected={gewaehlt}>
								<td class="w-12">
									<Kaestchen
										checked={gewaehlt}
										onchange={(e) => schalteAuswahlUm(e, item.exemplar_ids || [])}
										aria-label="{item.titel} auswählen"
									/>
								</td>
								<td class="w-20 shrink-0">
									<BuchCover
										coverUrl={item.cover_url}
										isbn={item.isbn}
										titel={item.titel}
										groesse="gross"
										dekorativ
									/>
								</td>
								<td class="text-body-medium-emphasized">{item.titel}</td>
								<td class="text-right tabular-nums">{item.menge}</td>
							</tr>
						{/each}
					</tbody>
				</Tabelle>
			{/each}
		{/if}
	</div>
</div>
