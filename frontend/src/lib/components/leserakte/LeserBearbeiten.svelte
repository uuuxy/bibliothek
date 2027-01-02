<script>
	import LeserakteFelder from '../leser/LeserakteFelder.svelte';
	import { erzeugeKlassenVorschlaege } from '../leser/klassenVorschlaege.svelte.js';
	import { onMount } from 'svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import Button from '../ui/Button.svelte';
	import { erzeugeDialogAnfrage } from '../ui/dialogAnfrage.svelte.js';
	import { snackbars } from '../../stores/snackbars.svelte.js';
	import { verwerfenBestaetigen } from '../../stores/bestaetigung.svelte.js';
	import { schuetzeUngespeichertes } from '../../stores/verlassenSchutz.svelte.js';
	import { useLeserakteFormular } from './useLeserakteFormular.svelte.js';
	import { useLeserAnlage } from './useLeserAnlage.svelte.js';
	import { leserArtText } from '../leser/leserArt.js';
	import { scanSchutz } from '../../utils/scanSchutz.js';
	import Icon from '../ui/Icon.svelte';

	// Die Klasse wird gewählt, nicht getippt, damit kein Tippfehler eine Klasse anlegt.
	const klassenListe = erzeugeKlassenVorschlaege();
	onMount(klassenListe.lade);

	/**
	 * Ohne `leser` legt die Seite einen neuen Leser an (Leserdatei, „Leser anlegen“): dieselbe Maske,
	 * leer, und `onSave` bekommt die Kennung des neuen Lesers. `nochOffen` ist falsch, wenn die Maske
	 * schon zu war, als die Antwort kam: Dann schließt der Aufrufer keine später geöffnete.
	 * @type {{
	 *   leser: any,
	 *   onClose: () => void,
	 *   onSave: (id: string, nochOffen: boolean) => void,
	 * }}
	 */
	let { leser, onClose, onSave } = $props();
	// Jedes Öffnen baut die Maske neu auf: nochOffen() ist falsch, sobald diese hier zu ist.
	const { nochOffen } = erzeugeDialogAnfrage(() => true).beginne();

	// Getter statt Werte: So liest der Hook bei jedem Zugriff das aktuelle Prop. Direkt
	// übergeben wären es Schnappschüsse vom Aufbau der Komponente — `speichere()` hätte das
	// PATCH dann an den zuvor geöffneten Schüler geschickt. Siehe useLeserakteFormular.
	//
	// Das Hook-Objekt wird GEHALTEN und nicht ganz auseinandergenommen: `eingaben` ist ein
	// Proxy und überlebt die Destrukturierung, ein einfacher Wert nicht. `speichert` und
	// `kontoVorhanden` sind Getter auf $state — einmal herausdestrukturiert, stünde für
	// immer der Wert vom Aufbau der Komponente da (der Speichern-Knopf hätte nie
	// „Wird gespeichert …" gezeigt). Gelesen werden sie deshalb über `formular.`, dort wo sie
	// gebraucht werden.
	//
	// Die Meldungen gehen an die gemeinsame Anzeige (SnackbarAnzeige.svelte): Die Maske schließt
	// mit dem Speichern, eine eigene Meldung verschwände mit ihr.
	const formular = useLeserakteFormular({
		getStudent: () => leser,
		onSave: (id) => onSave(id, nochOffen()),
		showSnackbar: (msg, type) => snackbars.addToast(msg, type)
	});
	const { eingaben, uebernimmLeser, speichere, hatUngespeichertes } = formular;

	/** @type {HTMLElement | undefined} */
	let bereich = $state();
	const anlage = useLeserAnlage({
		eingaben,
		getBereich: () => bereich,
		onAngelegt: (id) => onSave(id, nochOffen()),
		showSnackbar: (msg, type) => snackbars.addToast(msg, type)
	});
	const speichert = $derived(formular.speichert || anlage.speichert);

	// Der Effekt verfolgt `student` über den Getter in uebernimmLeser — wechselt das Prop,
	// wird das Formular neu befüllt statt die alten Werte zu behalten.
	$effect(() => {
		uebernimmLeser();
	});

	// Ungespeichertes geht nur nach Rückfrage verloren, wie an der Buchmaske: am Zurück-Knopf,
	// beim Wechsel der Seite und beim Neuladen oder Schließen des Fensters.
	schuetzeUngespeichertes(hatUngespeichertes);
	async function zurueck() {
		if (hatUngespeichertes() && !(await verwerfenBestaetigen())) return;
		onClose();
	}
</script>

<!-- Full Page View (Replaces the side sheet) -->
<!-- no-print wie das Raster der Akte: Gedruckt wird aus der offenen Akte nur die Ausleih-Quittung.
     scanSchutz: Ein Scan gilt der Ausweisnummer oder der Bemerkung; an einem Namen hinge er am Text, und
     auf „Speichern“ oder „Zurück“ drückte sein Enter den Knopf. -->
<div
	class="no-print w-full h-full bg-surface-container-lowest flex flex-col animate-fade-in"
	{@attach scanSchutz()}
>
	<!-- ── Header ─────────────────────────────────────────────────────────── -->
	<!-- Im schmalen Fenster steht der Titel unter Zurück und „Speichern“: Dazwischen passt er nicht
	     (M3 App bars: „Don’t truncate the headline text“, „Don’t wrap text in a small app bar“). -->
	<header
		class="shrink-0 flex items-center gap-4 px-8 py-5 border-b border-outline-variant max-sm:flex-wrap max-sm:px-4"
	>
		<!-- M3, App bars: „A back arrow, which returns to the previous screen“, derselbe
		     Symbolknopf wie in Buchakte, Statistik, Bestellung und Einstellungen. -->
		<Button
			variant="symbol"
			class="shrink-0"
			onclick={zurueck}
			aria-label="Zurück"
			data-tip="Zurück"
		>
			<Icon name="arrow_back" />
		</Button>

		<div class="min-w-0 flex-1 max-sm:order-last max-sm:basis-full">
			<!-- Der Titel nennt die Art statt fest „Schüler": Hier wird jeder Leser bearbeitet,
			     auch eine Lehrkraft, und beim Anlegen die gewählte Art. -->
			<h2 class="text-xl text-on-surface leading-tight">
				{#if leser}{leserArtText(leser.art)} bearbeiten{:else}{leserArtText(eingaben.art)} anlegen{/if}
			</h2>
			{#if leser}
				<p class="text-sm text-on-surface-variant font-medium mt-0.5">
					{leser.vorname}
					{leser.nachname}{leser.barcode_id ? ` · ${leser.barcode_id}` : ''}
				</p>
			{/if}
		</div>

		<Button
			size="lg"
			onclick={leser ? speichere : anlage.legeAn}
			disabled={speichert}
			class="ml-auto shrink-0 px-6"
		>
			{#if speichert}
				<!-- Im schmalen Fenster bleibt das Wort: Mit dem längeren rutschte der Knopf beim Speichern
				     in eine eigene Zeile. -->
				<Ladekreis size="sm" farbe="aktuell" />
				<span class="max-sm:hidden">Wird gespeichert …</span>
				<span class="sm:hidden">Speichern</span>
			{:else}
				<Icon name="check" />
				Speichern
			{/if}
		</Button>
	</header>

	<!-- ── Scrollable Body ────────────────────────────────────────────────── -->
	<div
		bind:this={bereich}
		class="@container flex-1 overflow-y-auto px-8 py-6 space-y-8 max-sm:px-4"
	>
		<!-- Die Felder enden an der Breite der Masken (max-w-maske) wie in der Buchmaske; Kopf
		     und Bildlauf bleiben breit. Haben zwei Masken von mindestens 616 px Platz (@7xl),
		     stehen die Kontaktdaten rechts daneben, und die Seite passt ohne Scrollen ins Fenster
		     (M3 Layout, Large & extra-large: „A two-pane layout is recommended for large and
		     extra-large breakpoints“). -->
		<div
			class="flex max-w-maske flex-col gap-8 @7xl:grid @7xl:max-w-none @7xl:grid-cols-[repeat(2,minmax(0,var(--container-maske)))] @7xl:items-start @7xl:gap-x-12"
		>
			<LeserakteFelder
				{eingaben}
				klassen={klassenListe.liste}
				klassenFehler={klassenListe.ladefehler}
				lusdVerknuepft={!!leser?.lusd_id}
				kontoVorhanden={formular.kontoVorhanden}
				neu={!leser}
				fehler={anlage.meldungen}
			/>
		</div>

		<!-- Bottom spacing -->
		<div class="h-4"></div>
	</div>
</div>
