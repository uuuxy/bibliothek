<!-- @component Die Zusammenfassung der Bestellung: Lieferant, Summe je Topf, Gesamt und der eine
     Knopf, der die Mail an den Händler schickt. Wie die Zusammenfassung im Warenkorb des Google
     Store steht sie neben der Liste und bleibt beim Scrollen stehen (Bestellwesen.svelte); was
     sich bedienen lässt, steht in der Liste. -->
<script>
	import { bestellStore } from '../../stores/bestellStore.svelte.js';
	import { bestaetigen } from '../../stores/bestaetigung.svelte.js';
	import { snackbars } from '../../stores/snackbars.svelte.js';
	import { bestellFrage, ohnePreisSatz, ZAHLWORT } from './bestellMeldung.js';
	import Select from '../ui/Select.svelte';
	import Kaestchen from '../ui/Kaestchen.svelte';
	import Button from '../ui/Button.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import LadeFehler from '../ui/LadeFehler.svelte';
	import { formatEuro, formatZahl, anzahlText } from '../../utils/format.js';

	const anzahlBestellungen = $derived(bestellStore.gruppen.length);
	const exemplare = $derived(anzahlText(bestellStore.totalQty, 'Exemplar', 'Exemplare'));
	const ohnePreis = $derived(bestellStore.preiseErfassen ? ohnePreisSatz(bestellStore.cart) : '');

	// Die Mail an den Händler lässt sich nicht zurückholen: Erst zeigt das Fenster, was hinausgeht,
	// und bestellt wird nur, was es zeigte. Warenkorb und Lieferanten teilen alle, die bestellen
	// dürfen; ändert ein anderer Rechner etwas daran, geht nichts hinaus. Ist die Rückfrage
	// abgeschaltet (Einstellungen › Bestellwesen), sendet der Knopf sofort.
	async function ausloesen() {
		if (!bestellStore.rueckfrage) return bestellStore.submitOrder();
		const frage = bestellFrage(bestellStore);
		// Titel und Barcodes nennt das Fenster nicht, hinaus gehen sie doch: Tauscht jemand ein Buch
		// gegen ein anderes, sähe es ohne Preise aus wie zuvor.
		const stand = () =>
			JSON.stringify([
				bestellFrage(bestellStore),
				bestellStore.attachBarcodes,
				bestellStore.cart.map((p) => [p.id, p.mittel, p.menge])
			]);
		const gezeigt = stand();
		const lieferant = JSON.stringify(bestellStore.selectedSupplier);
		const nochGleich = () => {
			if (stand() === gezeigt) return true;
			const was =
				JSON.stringify(bestellStore.selectedSupplier) === lieferant ? 'Warenkorb' : 'Lieferant';
			snackbars.addToast(`Nicht gesendet, der ${was} hat sich inzwischen geändert`, 'warning');
			return false;
		};
		if ((await bestaetigen(frage)) && nochGleich()) await bestellStore.submitOrder(nochGleich);
	}
</script>

<div>
	<h2 class="pb-4 border-b border-outline-variant text-lg text-on-surface tracking-tight">
		Zusammenfassung
	</h2>
	<div class="pt-5 space-y-5">
		<div class="space-y-1.5">
			<label for="supplier" class="block text-sm font-medium text-on-surface-variant">
				Lieferant
			</label>
			<!-- Wie in den Bestellberichten: Kam die Liste nicht, wäre „Kein Lieferant angelegt" eine
			     falsche Auskunft. -->
			{#if bestellStore.nichtGeladen.lieferanten && bestellStore.suppliers.length === 0}
				<LadeFehler knapp titel="Lieferanten nicht geladen" />
			{:else}
				<Select
					id="supplier"
					bind:value={bestellStore.selectedSupplierId}
					options={bestellStore.suppliers.map((s) => ({
						value: s.id,
						label: s.name,
						zusatz: s.customerNumber
					}))}
					placeholder="Kein Lieferant angelegt"
				/>
			{/if}
		</div>

		{#if bestellStore.cart.length}
			<!-- Je Topf eine Bestellung mit eigener Summe nach dem Nachlass (Warenkorb.svelte); der
			     Topf in Title Small, der Betrag in Body Large. -->
			<ul class="space-y-4 border-b border-outline-variant pb-4">
				{#each bestellStore.gruppen as gruppe (gruppe.mittel)}
					<li>
						<div class="flex items-baseline justify-between gap-3">
							<p class="text-title-small text-on-surface">
								{gruppe.label}
								<span class="font-normal text-on-surface-variant">· {gruppe.traeger}</span>
							</p>
							{#if bestellStore.preiseErfassen}
								<span class="text-base text-on-surface tabular-nums">
									{formatEuro(gruppe.netto)}
								</span>
							{/if}
						</div>
						<p class="mt-0.5 text-sm text-on-surface-variant tabular-nums">
							{[
								anzahlText(gruppe.menge, 'Exemplar', 'Exemplare'),
								...(gruppe.satz === null ? [] : [`abzüglich ${gruppe.satz} % Nachlass`])
							].join(' · ')}
						</p>
					</li>
				{/each}
			</ul>

			<!-- Ohne Preiserfassung stuende hier dauerhaft 0,00 €: eine Summe, die wie ein
			     Betrag aussieht und keiner ist. Dann lieber die Menge, die feststeht. -->
			<div class="flex items-center justify-between">
				{#if bestellStore.preiseErfassen}
					<span class="text-body-medium-emphasized text-on-surface-variant">Gesamt</span>
					<span class="text-xl font-bold text-on-surface tabular-nums">
						{formatEuro(bestellStore.total)}
					</span>
				{:else}
					<span class="text-body-medium-emphasized text-on-surface-variant">Exemplare</span>
					<span class="text-xl font-bold text-on-surface tabular-nums">
						{formatZahl(bestellStore.totalQty)}
					</span>
				{/if}
			</div>
			<!-- Auch hier und nicht nur in der Rückfrage: Die lässt sich abschalten. -->
			{#if ohnePreis}
				<p class="-mt-4 text-right text-sm text-on-surface-variant">{ohnePreis}</p>
			{/if}
			<Kaestchen bind:checked={bestellStore.attachBarcodes} etikett="Barcodes mitschicken" />
			<!-- Eigener Block: Kästchen und Knopf sind beide inline; ab 600 px stand der Knopf
			     sonst in der Zeile des Kästchens, sobald beide hineinpassten. -->
			<div class="space-y-2">
				<Button
					size="lg"
					onclick={ausloesen}
					disabled={bestellStore.submitting || !bestellStore.selectedSupplier}
					class="w-full sm:w-auto"
				>
					{#if bestellStore.submitting}
						<Ladekreis size="sm" farbe="aktuell" />
						Wird gesendet …
					{:else if anzahlBestellungen > 1}
						{anzahlBestellungen} Bestellungen auslösen · {exemplare}
					{:else}
						Bestellung auslösen · {exemplare}
					{/if}
				</Button>
				{#if anzahlBestellungen > 1 && bestellStore.selectedSupplier}
					<!-- Kein Hinweis, der erschrickt, sondern die Ansage, was gleich passiert: Der
					     Händler bekommt je Topf eine Mail und stellt je Topf eine Rechnung — so will es
					     die getrennte Finanzierung. Fließtext in Body Medium (M3: Label nur in Bauteilen). -->
					<p class="text-sm text-on-surface-variant">
						{bestellStore.selectedSupplier.name} bekommt {ZAHLWORT[anzahlBestellungen] ??
							anzahlBestellungen} Mails, je Topf eine
					</p>
				{/if}
				{#if !bestellStore.selectedSupplier}
					<p class="text-label-small text-warning">Bitte zuerst einen Lieferanten wählen</p>
				{/if}
			</div>
		{/if}
	</div>
</div>
