<!--
  @component MahnwesenAktionen
  Die Knopfzeile des Mahnwesens. Sie steht in der Werkzeugzeile unter der Suchpille
  (MahnwesenSuchleiste), rechts neben dem Klassenfilter, so wie „Neuer Schüler" in
  SchuelerdateiLeiste: Über den Reitern schöbe sie die Suchpille als einzige Seite nach
  unten.

  Bei einer Auswahl uebernimmt sie den Auswahl-Modus (wie Gmail/Drive): Nur noch die auf
  die Markierung bezogenen Aktionen sind sichtbar.

  Den Mahnlauf-Dialog rendert nicht diese Komponente, sondern Mahnwesen.svelte auf
  oberster Ebene: Ein Overlay hat in einem Flex-Container mit `print:hidden` nichts
  verloren.
-->
<script>
	import { mahnwesenStore } from '../../stores/mahnwesen.svelte.js';
	import { bescheideStore } from '../../stores/bescheide.svelte.js';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import Button from '../ui/Button.svelte';
	import { snackbars } from '../../stores/snackbars.svelte.js';
	import { baueMahnlisteDruckHtml } from '../../utils/mahnlisteDruck.js';
	import { druckeDokument, FENSTER_BLOCKIERT } from '../../utils/listenDruck.js';
	import Icon from '../ui/Icon.svelte';

	/**
	 * onBescheid bekommt die ID des einen markierten Schülers. Als Prop, weil den Dialog
	 * Mahnwesen.svelte auf oberster Ebene rendert — ein Overlay hat in dieser Flex-Zeile
	 * mit `print:hidden` nichts verloren (dieselbe Regel wie beim Mahnlauf-Dialog).
	 * @type {{ onMahnlauf: () => void, onBescheid: (schuelerId: string) => void, darfBescheid: boolean, darfMahnen: boolean }}
	 */
	let { onMahnlauf, onBescheid, darfBescheid, darfMahnen } = $props();

	// Der Bescheid ist ein Einzelfall, kein Massenlauf: Jeder Betrag ist eine
	// Ermessensentscheidung, und jede Referenznummer wird unwiderruflich verbraucht.
	// Deshalb erscheint der Knopf nur bei GENAU EINER Markierung.
	const einzelnMarkiert = $derived(
		mahnwesenStore.gewaehlteKennungen.size === 1 ? [...mahnwesenStore.gewaehlteKennungen][0] : ''
	);

	// Wen „Alle anmahnen" erreicht: die Kinder der Klassen, nicht die Ehemaligen.
	let countAlle = $derived(
		mahnwesenStore.versandKlassen.reduce(
			(/** @type {number} */ sum, /** @type {any} */ k) => sum + k.schueler.length,
			0
		)
	);

	// Druckt die Liste, wie Reiter, Klassenfilter und Suche sie gerade zeigen. Das Blatt
	// entsteht im Browser aus den geladenen Zeilen und zählt keine Mahnung.
	function listeDrucken() {
		const html = baueMahnlisteDruckHtml(mahnwesenStore.gefilterteSchueler, {
			ansicht: mahnwesenStore.stufenFilter,
			klasse: mahnwesenStore.gewaehlteKlasse,
			suche: mahnwesenStore.suche
		});
		if (!druckeDokument(html)) snackbars.addToast(FENSTER_BLOCKIERT, 'warning');
	}
</script>

{#if mahnwesenStore.gewaehlteKennungen.size > 0}
	<Button
		variant="secondary"
		onclick={mahnwesenStore.waehleKeine}
		aria-label="Auswahl aufheben"
		data-tip="Auswahl aufheben"
		class="icon-btn px-2 text-on-surface-variant"
	>
		<Icon name="close" />
	</Button>
	<span class="text-body-medium-emphasized text-on-surface">
		{mahnwesenStore.gewaehlteKennungen.size} ausgewählt
	</span>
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
	{#if darfBescheid && einzelnMarkiert}
		<!-- Umrandet: In der Werkzeugzeile trägt allein „Mahnbriefe drucken" Gewicht (M3 Toolbars:
		     „Avoid emphasizing more than one action at a time“). In einer Zeile der Forderungen ist
		     „Bescheid erstellen" dagegen die Hauptaktion und steht tonal. -->
		<Button variant="secondary" onclick={() => onBescheid(einzelnMarkiert)}>
			<Icon name="description" />
			Bescheid erstellen
		</Button>
	{/if}
{:else}
	<!-- Wie in Verwaltungsprotokoll und Logbuch: Symbol und Wort. -->
	<!-- Lädt beide Listen der Seite: die Mahnliste und die Forderungen im Reiter „Schadensersatz". -->
	<Button
		variant="secondary"
		onclick={() => {
			mahnwesenStore.lade();
			bescheideStore.lade();
		}}
	>
		<Icon name="refresh" />
		Aktualisieren
	</Button>

	<!-- Beide Knöpfe wirken auf die Mahnliste; im Reiter „Schadensersatz“ zeigt die Seite die
	     Forderungen, also stehen sie dort nicht (M3 Toolbars: „actions related to the current page“). -->
	{#if mahnwesenStore.stufenFilter !== 'Schadensersatz'}
		<Button
			variant="secondary"
			onclick={listeDrucken}
			disabled={mahnwesenStore.gefilterteSchueler.length === 0}
		>
			<Icon name="print" />
			Liste drucken
		</Button>

		<!-- „Alle anmahnen" ist die einzige E-Mail-Aktion, nur hier steht das Umschlag-Symbol.
	     Nur mit dem Recht der Route dahinter (send_dunning, entschieden in Mahnwesen.svelte).
	     „Liste drucken" bleibt: Das Blatt entsteht im Browser und zählt keine Mahnung. Solange
	     ein Mahnlauf läuft, startet kein zweiter (sammelversand.svelte.js). -->
		{#if darfMahnen && countAlle > 0}
			<Button
				variant="danger"
				onclick={() => onMahnlauf()}
				disabled={mahnwesenStore.mahnlauf.laeuft}
				aria-label="Alle anmahnen: Mahnlauf konfigurieren und per E-Mail versenden"
				class="shrink-0"
			>
				{#if mahnwesenStore.mahnlauf.laeuft}
					<Ladekreis size="sm" farbe="aktuell" etikett="Mahnlauf läuft" />
				{:else}
					<Icon name="mail" />
				{/if}
				Alle anmahnen
			</Button>
		{/if}
	{/if}
{/if}
