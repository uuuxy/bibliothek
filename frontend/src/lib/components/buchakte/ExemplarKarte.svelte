<script>
	import ExemplarBarcodeBearbeiten from './ExemplarBarcodeBearbeiten.svelte';
	import ExemplarStatusBearbeiten from './ExemplarStatusBearbeiten.svelte';
	import ExemplarZustand from './ExemplarZustand.svelte';
	import { exemplarStatus } from './exemplarStatus.js';
	import StatusChip from '../ui/StatusChip.svelte';
	import Kaestchen from '../ui/Kaestchen.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import Icon from '../ui/Icon.svelte';
	import Button from '../ui/Button.svelte';
	import { aufgedruckteNummer } from '../../utils/altsoftwareEtikett.js';

	/**
	 * Einzelne Exemplar-Karte. Verwaltet ihren eigenen Bearbeitungsmodus
	 * (Barcode/Status) lokal; Auswahl, Löschen und Etikett laufen über Callbacks zum Eltern-Tab.
	 * `loescht`: Das Löschen läuft; der Papierkorb ist bis zur Antwort gesperrt.
	 * `onAbholfach`: Der Status hat eine Vormerkung berührt: Ein Wartender bekommt das Exemplar, dann
	 * wird er genannt, oder es lag im Fach oder war im Regal vorgemerkt, und ein anderes tritt an seine
	 * Stelle (leer).
	 * `alleVorgemerkt`: Im Regal ist für andere keins übrig (exemplarStatus).
	 * @type {{ ex: any, alleVorgemerkt?: boolean, gewaehlt: boolean, darfBearbeiten?: boolean, darfLoeschen?: boolean, loescht?: boolean, onToggleSelect: () => void, onDelete: () => void, onEtikett?: () => void, onAbholfach?: (fuer: string) => void }}
	 */
	let {
		ex,
		alleVorgemerkt = false,
		gewaehlt,
		darfBearbeiten = false,
		darfLoeschen = false,
		loescht = false,
		onToggleSelect,
		onDelete,
		onEtikett,
		onAbholfach
	} = $props();

	let barcodeBearbeiten = $state(false);

	let zustandBearbeiten = $state(false);
	const status = $derived(exemplarStatus(ex, alleVorgemerkt));
	// Platzhalter (AUTO-, SYS-) bekommen statt des Etikett-Knopfs „Barcode scannen".
	const platzhalter = $derived(/^(AUTO|SYS)-/.test(ex.barcode_id));
</script>

<!-- Die Karte ist kein Knopf: In ihr liegen Barcode-Feld, Stift und Papierkorb, und ein
     Bedienelement im Bedienelement lässt sich nicht bedienen. Ausgewählt wird über das
     Kästchen. Sie trägt einen Rahmen und keinen Schatten. -->
<div
	class="rounded-xl border bg-surface-container-lowest p-4 transition-colors {gewaehlt
		? 'border-primary bg-primary-container/30 ring-1 ring-primary'
		: 'border-outline-variant'}"
>
	<!-- Zwei Aktionsbereiche, der Barcode und der Status, je mit seinen Symbolknöpfen. Ist die
	     Karte zu schmal für beide, steht der Status darunter. Abstand 16 px, auch zwischen den
	     Zeilen: So berühren sich die Trefferflächen von 48 px nicht. -->
	<div class="mb-3 flex flex-wrap items-center justify-between gap-4">
		{#if barcodeBearbeiten}
			<div class="min-w-0 flex-1">
				<!-- Ein Platzhalter (AUTO-, SYS-) öffnet das Feld leer für den Scanner. -->
				<ExemplarBarcodeBearbeiten
					{ex}
					vorgabe={platzhalter ? '' : aufgedruckteNummer(ex.barcode_id)}
					onDone={() => (barcodeBearbeiten = false)}
				/>
			</div>
		{:else}
			{const nummer = $derived(aufgedruckteNummer(ex.barcode_id))}
			<div class="flex items-center gap-3">
				{#if darfBearbeiten || darfLoeschen}
					<Kaestchen
						checked={gewaehlt}
						onchange={onToggleSelect}
						aria-label="Exemplar {nummer} auswählen"
					/>
				{/if}
				<!-- Chip-Form (siehe StatusChip), die Warnfarbe heißt Platzhalternummer; nowrap,
				     weil „Barcode scannen" sonst wortweise umbrach. -->
				<div class="flex flex-wrap items-center gap-2">
					<span
						class="rounded-md px-2 py-0.5 font-mono text-label-medium whitespace-nowrap {platzhalter
							? 'bg-warning-container text-on-warning-container'
							: 'bg-primary-container text-on-primary-container'}"
					>
						{nummer}
					</span>
					{#if darfBearbeiten}
						{#if platzhalter}
							<button
								class="text-label-medium px-2 py-1 bg-warning-container text-on-warning-container rounded-lg cursor-pointer flex items-center gap-1 whitespace-nowrap"
								onclick={() => (barcodeBearbeiten = true)}
							>
								<Icon name="add" groesse={18} />
								Barcode scannen
							</button>
						{:else}
							<div class="flex items-center gap-4">
								{#if onEtikett}
									<button
										class="icon-btn text-on-surface-variant"
										aria-label="Etikett für {nummer} im Druck-Center drucken"
										data-tip="Etikett im Druck-Center drucken"
										onclick={onEtikett}
									>
										<Icon name="print" />
									</button>
								{/if}
								<button
									class="icon-btn text-on-surface-variant"
									aria-label="Barcode zuweisen oder ändern"
									data-tip="Barcode zuweisen oder ändern"
									onclick={() => (barcodeBearbeiten = true)}
								>
									<Icon name="edit" />
								</button>
							</div>
						{/if}
					{/if}
				</div>
			</div>
		{/if}
		<div class="flex items-center gap-2">
			<StatusChip {...status} />
			{#if !zustandBearbeiten}
				<div class="flex items-center gap-4">
					{#if darfBearbeiten}
						<button
							aria-label="Status ändern"
							data-tip="Status ändern"
							class="icon-btn text-on-surface-variant"
							onclick={() => {
								zustandBearbeiten = true;
							}}
						>
							<Icon name="edit" />
						</button>
					{/if}
					<!-- Ein ausgesondertes Exemplar ist schon ausgebucht; zurück kommt es über den Status. -->
					{#if darfLoeschen && !ex.ist_ausgesondert}
						<Button
							variant="symbol"
							size="sm"
							loeschen
							aria-label="Exemplar löschen"
							data-tip="Exemplar löschen"
							onclick={onDelete}
							disabled={loescht}
						>
							{#if loescht}
								<Ladekreis size="sm" farbe="aktuell" />
							{:else}
								<Icon name="delete" />
							{/if}
						</Button>
					{/if}
				</div>
			{/if}
		</div>
	</div>
	{#if zustandBearbeiten}
		<ExemplarStatusBearbeiten
			{ex}
			onDone={() => (zustandBearbeiten = false)}
			onGespeichert={(fuer) => {
				if (fuer || ex.im_abholfach || ex.ist_vorgemerkt) onAbholfach?.(fuer ?? '');
			}}
		/>
	{:else}
		<ExemplarZustand {ex} />
	{/if}
</div>
