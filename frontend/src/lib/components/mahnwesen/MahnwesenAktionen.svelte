<!--
  @component MahnwesenAktionen
  Die Knopfzeile des Mahnwesens. Sie steht in der Werkzeugzeile unter der Suchpille
  (MahnwesenSuchleiste), rechts neben dem Klassenfilter, so wie „Neuer Schüler" in
  SchuelerdateiLeiste: Über den Reitern schöbe sie die Suchpille als einzige Seite nach
  unten.

  Alle Knöpfe wirken auf die ganze Liste. Was auf angekreuzte Kinder wirkt, steht unten in der
  Leiste (MahnwesenAuswahl).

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

	/** @type {{ onMahnlauf: () => void, darfMahnen: boolean }} */
	let { onMahnlauf, darfMahnen } = $props();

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
