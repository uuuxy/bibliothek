<!-- @component BuecherlisteLeiste — die Aktionen zu den angekreuzten Büchern in „Suche & Filter“:
     alle Treffer ankreuzen und die Bücherliste drucken. Gedruckt wird, was die Seite geladen hat,
     dieselben Zahlen wie auf den Kacheln; nur die Namen der Signaturen kommen dazu. -->
<script>
	import AuswahlLeiste from '../../../lib/components/ui/AuswahlLeiste.svelte';
	import Button from '../../../lib/components/ui/Button.svelte';
	import Icon from '../../../lib/components/ui/Icon.svelte';
	import { baueBuecherlisteDruckHtml } from '../../../lib/utils/buecherlisteDruck.js';
	import { formatZahl } from '../../../lib/utils/format.js';
	import { druckeDokument, FENSTER_BLOCKIERT } from '../../../lib/utils/listenDruck.js';
	import { ladeSignaturen } from '../../../lib/utils/signaturen.js';
	import { melde } from '$lib/store.svelte.js';
	import { istGewaehlt, leereAuswahl, suchwoerterDerAuswahl } from '$lib/buecherAuswahl.svelte.js';

	/** @type {{
	 *   buecher: any[][],
	 *   treffer: any[],
	 *   onalle: () => void
	 * }} je angekreuztem Buch seine Auflagen; die Treffer der laufenden Suche */
	let { buecher, treffer, onalle } = $props();

	// Geladen mit dem ersten Kreuz, damit das Druckfenster beim Klick sofort aufgeht: Nach einer
	// Wartezeit hält der Browser es für unverlangt.
	const namen = ladeSignaturen();

	async function drucken() {
		const html = baueBuecherlisteDruckHtml(buecher, {
			suchwoerter: suchwoerterDerAuswahl(buecher),
			signaturen: await namen
		});
		if (!druckeDokument(html)) melde(FENSTER_BLOCKIERT, 'warning');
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
	<!-- Am Telefon bleibt das Symbol, damit auch das X in die Leiste passt. -->
	<Button onclick={drucken}>
		<Icon name="print" />
		<span class="@max-sm:sr-only">Liste drucken</span>
	</Button>
</AuswahlLeiste>
