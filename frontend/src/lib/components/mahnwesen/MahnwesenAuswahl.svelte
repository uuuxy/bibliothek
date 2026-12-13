<!-- @component MahnwesenAuswahl — die Aktionen für die angekreuzten Kinder der Mahnliste, unten in der
     Leiste wie bei jeder anderen Liste (ui/AuswahlLeiste). -->
<script>
	import { mahnwesenStore } from '../../stores/mahnwesen.svelte.js';
	import AuswahlLeiste from '../ui/AuswahlLeiste.svelte';
	import Button from '../ui/Button.svelte';
	import Icon from '../ui/Icon.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';

	/**
	 * onBescheid bekommt die ID des einen angekreuzten Kindes; den Dialog rendert Mahnwesen.svelte.
	 * @type {{ onBescheid: (schuelerId: string) => void, darfBescheid: boolean, darfMahnen: boolean }}
	 */
	let { onBescheid, darfBescheid, darfMahnen } = $props();

	// Der Bescheid ist ein Einzelfall, kein Massenlauf: Jeder Betrag ist eine
	// Ermessensentscheidung, und jede Referenznummer wird unwiderruflich verbraucht.
	// Deshalb erscheint der Knopf nur bei genau einem angekreuzten Kind.
	const einzelnGewaehlt = $derived(
		mahnwesenStore.gewaehlteKennungen.size === 1 ? [...mahnwesenStore.gewaehlteKennungen][0] : ''
	);
</script>

{#if mahnwesenStore.gewaehlteKennungen.size > 0}
	<AuswahlLeiste
		satz="{mahnwesenStore.gewaehlteKennungen.size} ausgewählt"
		beschriftung="Aktionen für die ausgewählten Schüler"
		onleeren={mahnwesenStore.waehleKeine}
	>
		<!-- Der Druck zählt die Mahnung: nur mit dem Recht der Route dahinter (send_dunning). -->
		{#if darfMahnen}
			<Button onclick={mahnwesenStore.druckeGewaehlteMahnungen} disabled={mahnwesenStore.drucktPdf}>
				{#if mahnwesenStore.drucktPdf}
					<Ladekreis size="sm" farbe="aktuell" />
				{:else}
					<Icon name="print" />
				{/if}
				Mahnbriefe drucken
			</Button>
		{/if}
		{#if darfBescheid && einzelnGewaehlt}
			<!-- Umrandet: In der Leiste trägt allein „Mahnbriefe drucken“ Gewicht (M3 Toolbars:
			     „Avoid emphasizing more than one action at a time“). In einer Zeile der Forderungen ist
			     „Bescheid erstellen“ dagegen die Hauptaktion und steht tonal. -->
			<Button variant="secondary" onclick={() => onBescheid(einzelnGewaehlt)}>
				<Icon name="description" />
				Bescheid erstellen
			</Button>
		{/if}
	</AuswahlLeiste>
{/if}
