<!-- @component BuecherlisteLeiste — die Aktionen zu den angekreuzten Büchern in „Suche & Filter“:
     alle Treffer ankreuzen, ihnen ein Schlagwort geben und die Bücherliste drucken. Gedruckt wird, was
     die Seite geladen hat, dieselben Zahlen wie auf den Kacheln; nur die Namen der Signaturen kommen
     dazu. -->
<script>
	import AuswahlLeiste from '../../../lib/components/ui/AuswahlLeiste.svelte';
	import Button from '../../../lib/components/ui/Button.svelte';
	import Icon from '../../../lib/components/ui/Icon.svelte';
	import { baueBuecherliste } from '../../../lib/utils/buecherlisteDruck.js';
	import { formatZahl } from '../../../lib/utils/format.js';
	import { druckeListe } from '../../../lib/utils/listenDruck.js';
	import { ladeSignaturen } from '../../../lib/utils/signaturen.js';
	import { istGewaehlt, leereAuswahl, suchwoerterDerAuswahl } from '$lib/buecherAuswahl.svelte.js';
	import SchlagwortDialog from '$lib/components/SchlagwortDialog.svelte';

	/** @type {{
	 *   buecher: any[][],
	 *   treffer: any[],
	 *   darfBearbeiten: boolean,
	 *   onalle: () => void,
	 *   onGeaendert: () => Promise<void> | void
	 * }} je angekreuztem Buch seine Auflagen; die Treffer der laufenden Suche */
	let { buecher, treffer, darfBearbeiten, onalle, onGeaendert } = $props();

	let vergibtSchlagwort = $state(false);

	// Geladen mit dem ersten Kreuz, damit der Tab beim Klick sofort aufgeht: Nach einer Wartezeit
	// hält der Browser ihn für unverlangt.
	const namen = ladeSignaturen();

	async function drucken() {
		const suchwoerter = suchwoerterDerAuswahl(buecher);
		druckeListe(baueBuecherliste(buecher, { suchwoerter, signaturen: await namen }));
	}
</script>

<AuswahlLeiste
	satz="{formatZahl(buecher.length)} ausgewählt"
	beschriftung="Aktionen für die ausgewählten Bücher"
	onleeren={leereAuswahl}
>
	{#if !treffer.every(istGewaehlt)}
		<Button variant="ghost" class="@max-xl:hidden" onclick={onalle}>
			Alle {formatZahl(treffer.length)} auswählen
		</Button>
	{/if}
	{#if darfBearbeiten}
		<!-- Umrandet wie die Änderungen in den übrigen Leisten: Gewicht trägt „Liste drucken“. -->
		<Button
			variant="secondary"
			class="@max-3xl:px-2"
			data-tip="Schlagwort hinzufügen"
			onclick={() => (vergibtSchlagwort = true)}
		>
			<Icon name="label" />
			<span class="@max-3xl:sr-only">Schlagwort hinzufügen</span>
		</Button>
	{/if}
	<!-- Im schmalen Fenster bleibt das Symbol, damit auch das X in die Leiste passt. -->
	<Button class="@max-md:px-2" data-tip="Liste drucken" onclick={drucken}>
		<Icon name="print" />
		<span class="@max-md:sr-only">Liste drucken</span>
	</Button>
</AuswahlLeiste>

<SchlagwortDialog
	open={vergibtSchlagwort}
	{buecher}
	onclose={() => (vergibtSchlagwort = false)}
	{onGeaendert}
/>
