<!-- @component Eine Bestellung als Beleg — Kopf, bestellte Titel, gelieferte Exemplare, mit dem,
     was nicht in eine Tabellenzeile passt: Cover und Exemplarnummern.

     Eigener Endpunkt statt breiterer Liste: /api/bestellhistorie ist auf 200 Bestellungen
     gedeckelt, WEIL sie ungedeckelt 2,45 MB gebraucht hat. Cover und Exemplarlisten an
     alle 200 zu hängen, holte genau das zurück — für Daten, von denen jeweils eine
     einzige Bestellung angesehen wird. -->
<script>
	import { onMount } from 'svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import { abonniereNeuladen } from '../../liveEvents.js';
	import { bestellStore } from '../../stores/bestellStore.svelte.js';
	import { uiStore } from '../../stores/uiStore.svelte.js';
	import { appState } from '../../../inventur/lib/store.svelte.js';
	import { erzeugeBestellLader } from './bestellLader.svelte.js';
	import BestellStatusBlock from './BestellStatusBlock.svelte';
	import BestellMailBlock from './BestellMailBlock.svelte';
	import BestellDetailPositionen from './BestellDetailPositionen.svelte';
	import BestellDetailExemplare from './BestellDetailExemplare.svelte';
	import Button from '../ui/Button.svelte';
	import LadeFehler from '../ui/LadeFehler.svelte';
	import StatusChip from '../ui/StatusChip.svelte';
	import { fokusAuffangen } from '../ui/fokusAuffangen.svelte.js';
	import BestellMittelDialog from './BestellMittelDialog.svelte';
	import BestellPreisDialog from './BestellPreisDialog.svelte';
	import { mittelBeschriftung } from './mittel.js';
	import { authStore } from '../../stores/authStore.svelte.js';
	import { hatRecht } from '../../menue.js';
	import { rechteDesReiters } from '../etiketten/druckCenterReiter.js';
	import Icon from '../ui/Icon.svelte';
	import { formatEuro, anzahlText, formatDatum } from '../../utils/format.js';

	/** @type {{ bestellungId: string, onBack: () => void }} */
	let { bestellungId, onBack } = $props();

	// Laden und die Regel der jüngsten Anfrage: bestellLader.svelte.js.
	const lader = erzeugeBestellLader(() => bestellungId);
	const bestellung = $derived(lader.bestellung);
	const laedt = $derived(lader.laedt);
	const fehler = $derived(lader.fehler);
	const laden = lader.laden;
	// Der Rückweg für den Topf: nur mit dem Recht, das auch bestellen darf (dieselbe Tür
	// wie der Endpunkt — UI entscheidet nach Recht, nicht nach Rolle).
	let mittelDialogOffen = $state(false);
	/** Die Position, deren Preis gerade geändert wird; null, solange der Dialog zu ist. */
	let preisPosition = $state(/** @type {any} */ (null));
	const darfKorrigieren = $derived(hatRecht(authStore.currentUser, 'create_orders'));
	// Ein Sprung auf eine Seite ohne das Recht endete an der Theke.
	const darfNachdruck = $derived(
		rechteDesReiters('nachdruck').every((recht) => hatRecht(authStore.currentUser, recht))
	);
	const darfTitel = $derived(hatRecht(authStore.currentUser, 'view_books'));
	/** @type {HTMLElement | undefined} */
	let wurzel = $state();
	// Der Block zur gescheiterten Mail verschwindet, wenn der Händler bestätigt.
	fokusAuffangen(
		() => bestellung,
		() => wurzel
	);

	// onMount statt $effect auf bestellungId: Die Historie zeigt Liste ODER Detail, der
	// Weg von einer Bestellung zur nächsten führt zwingend über den Zurück-Knopf. Damit
	// wird diese Komponente je Bestellung neu aufgebaut, und ein Effekt, der auf einen
	// Wechsel horcht, der nicht stattfinden kann, wäre nur eine Behauptung über den Ablauf.
	onMount(() => {
		void laden();
		return abonniereNeuladen('bestellstand', laden);
	});

	/** @param {any} pos */
	function zumNachdruck(pos) {
		uiStore.requestedEtikettenFilter = pos.titel_name;
		uiStore.requestedDruckCenterTab = 'nachdruck';
		uiStore.activeTab = 'druck-center';
	}

	/** @param {any} pos */
	function zumTitel(pos) {
		appState.activeBookId = pos.titel_id;
		uiStore.activeTab = 'book_detail';
	}
</script>

<div bind:this={wurzel} class="space-y-6">
	<div class="flex h-16 items-center">
		<Button
			variant="symbol"
			class="-ml-1.5"
			aria-label="Zurück zur Bestellhistorie"
			data-tip="Zurück zur Bestellhistorie"
			onclick={onBack}
		>
			<Icon name="arrow_back" />
		</Button>
	</div>

	{#if laedt}
		<div class="flex justify-center py-16"><Ladekreis etikett="Bestellung lädt" size="lg" /></div>
	{:else if fehler}
		<LadeFehler onerneut={laden} titel="Bestellung nicht geladen" text={fehler} />
	{:else if bestellung}
		<div
			class="flex flex-wrap items-start justify-between gap-4 border-b border-outline-variant pb-4"
		>
			<div>
				<div class="flex flex-wrap items-center gap-2">
					<h2 class="text-title-medium text-on-surface">{bestellung.lieferant_name}</h2>
					<!-- Der Topf gehört zum Beleg wie die Kundennummer: Er steht auf dem
					     Anschreiben, das der Händler bekommen hat (Migration 109). „ohne
					     Zuordnung" ist eine Alt-Bestellung, deren Topf nicht eindeutig war —
					     nie ein geratener. -->
					<StatusChip ton="neutral" text={mittelBeschriftung(bestellung.mittel)} />
					{#if darfKorrigieren}
						<Button variant="ghost" size="sm" onclick={() => (mittelDialogOffen = true)}>
							Topf ändern
						</Button>
					{/if}
				</div>
				<p class="mt-0.5 text-sm text-on-surface-variant">
					{formatDatum(bestellung.bestelldatum)}
					{#if bestellung.kundennummer}· Kd.-Nr. {bestellung.kundennummer}{/if}
				</p>
				<p class="text-sm text-on-surface-variant">{bestellung.lieferant_email}</p>
			</div>
			<div class="text-right">
				{#if bestellStore.preiseErfassen}
					<div class="text-body-small-emphasized text-on-surface-variant">Bestellwert</div>
					<div class="text-2xl font-black text-on-surface">
						{formatEuro(bestellung.gesamtbetrag)}
					</div>
					<!-- Der Bestellwert gilt nach dem Nachlass der Bestellung, wie im Preis-Dialog
					     („Nach 12 % Nachlass“). Eine Bestellung von vor dem Nachlass trägt keinen. -->
					{#if typeof bestellung.nachlass === 'number'}
						<div class="text-sm text-on-surface-variant">nach {bestellung.nachlass} % Nachlass</div>
					{/if}
				{/if}
				<div class="text-sm text-on-surface-variant tabular-nums">
					{anzahlText(bestellung.anzahl_exemplare, 'Exemplar', 'Exemplare')} bestellt
				</div>
			</div>
		</div>

		{#if bestellung.mail_gescheitert_am}
			<BestellMailBlock b={bestellung} darfSenden={darfKorrigieren} onAktualisieren={laden} />
		{/if}

		<!-- Unverändert dieselbe Komponente wie in der Historie: Der Bestätigungs-Ablauf
		     gehört an EINE Stelle. -->
		{#if bestellung.mit_bestaetigung}
			<BestellStatusBlock b={bestellung} darfAendern={darfKorrigieren} onAktualisieren={laden} />
		{/if}

		<BestellMittelDialog
			open={mittelDialogOffen}
			bestellungId={bestellung.id}
			aktuell={bestellung.mittel ?? ''}
			nachlassJeTopf={bestellung.nachlass_je_topf}
			perMailHinaus={bestellung.per_mail_hinaus}
			onclose={() => (mittelDialogOffen = false)}
			onAktualisieren={laden}
		/>

		<section>
			<h3 class="mb-2 text-title-medium text-on-surface">Bestellte Titel</h3>
			<BestellDetailPositionen
				positionen={bestellung.positionen}
				euro={formatEuro}
				onNachdruck={darfNachdruck ? zumNachdruck : undefined}
				onTitel={darfTitel ? zumTitel : undefined}
				darfPreis={darfKorrigieren}
				onPreis={(p) => (preisPosition = p)}
			/>
		</section>

		<BestellPreisDialog
			bestellungId={bestellung.id}
			position={preisPosition}
			nachlass={bestellung.nachlass}
			preiseWieBezahlt={bestellung.preise_wie_bezahlt}
			onclose={() => (preisPosition = null)}
			onAktualisieren={laden}
		/>

		<section>
			<h3 class="mb-2 text-title-medium text-on-surface">
				{bestellung.exemplare.length > 0
					? anzahlText(bestellung.exemplare.length, 'Exemplar', 'Exemplare')
					: 'Exemplare'} aus dieser Bestellung
			</h3>
			<BestellDetailExemplare exemplare={bestellung.exemplare} />
		</section>
	{/if}
</div>
