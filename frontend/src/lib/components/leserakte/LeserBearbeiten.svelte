<script>
	import LeserakteFelder from '../leser/LeserakteFelder.svelte';
	import { erzeugeKlassenVorschlaege } from '../leser/klassenVorschlaege.svelte.js';
	import { onMount } from 'svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import Button from '../ui/Button.svelte';
	import { snackbars } from '../../stores/snackbars.svelte.js';
	import { verwerfenBestaetigen } from '../../stores/bestaetigung.svelte.js';
	import { schuetzeUngespeichertes } from '../../stores/verlassenSchutz.svelte.js';
	import { useLeserakteFormular } from './useLeserakteFormular.svelte.js';
	import { leserArtText } from '../leser/leserArt.js';
	import Icon from '../ui/Icon.svelte';

	// Die Klasse wird gewählt, nicht getippt, damit kein Tippfehler eine Klasse anlegt.
	const klassenListe = erzeugeKlassenVorschlaege();
	onMount(klassenListe.lade);

	/**
	 * @type {{
	 *   leser: any,
	 *   onClose: () => void,
	 *   onSave: () => void,
	 * }}
	 */
	let { leser, onClose, onSave } = $props();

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
		onSave: () => onSave(),
		showSnackbar: (msg, type) => snackbars.addToast(msg, type)
	});
	const { eingaben, uebernimmLeser, speichere, hatUngespeichertes } = formular;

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
<!-- no-print wie das Raster der Akte: Gedruckt wird aus der offenen Akte nur die Ausleih-Quittung. -->
<div class="no-print w-full h-full bg-surface-container-lowest flex flex-col animate-fade-in">
	<!-- ── Header ─────────────────────────────────────────────────────────── -->
	<header
		class="shrink-0 flex items-center justify-between gap-4 px-8 py-5 border-b border-outline-variant"
	>
		<div class="flex items-center gap-4 min-w-0">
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

			<div class="min-w-0">
				<!-- Der Titel nennt die Art statt fest „Schüler": Hier wird jeder Leser bearbeitet,
				     auch eine Lehrkraft. -->
				<h2 class="text-xl text-on-surface leading-tight">
					{leserArtText(leser?.art)} bearbeiten
				</h2>
				<p class="text-sm text-on-surface-variant font-medium mt-0.5">
					{leser?.vorname}
					{leser?.nachname}{leser?.barcode_id ? ` · ${leser.barcode_id}` : ''}
				</p>
			</div>
		</div>

		<div class="flex items-center gap-3 shrink-0">
			<Button size="lg" onclick={speichere} disabled={formular.speichert} class="px-6">
				{#if formular.speichert}
					<Ladekreis size="sm" farbe="aktuell" />
					Wird gespeichert …
				{:else}
					<Icon name="check" />
					Speichern
				{/if}
			</Button>
		</div>
	</header>

	<!-- ── Scrollable Body ────────────────────────────────────────────────── -->
	<div class="@container flex-1 overflow-y-auto px-8 py-6 space-y-8">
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
			/>
		</div>

		<!-- Bottom spacing -->
		<div class="h-4"></div>
	</div>
</div>
