<script>
	import { onMount } from 'svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import { slide } from 'svelte/transition';
	import { beginntOben } from '../../actions/beginntOben.js';
	import { standardAccelerate, standardDecelerate } from '../../utils/bewegung.js';
	import { useInventur } from './useInventur.svelte.js';
	import { erzeugeAbholfachHinweis } from '../../stores/abholfach.svelte.js';
	import { authStore } from '../../stores/authStore.svelte.js';
	import { hatRecht } from '../../menue.js';
	import { holeScansInsFeld } from '../omnibox/scanOhneFokus.js';
	import InventurStartDialog from './InventurStartDialog.svelte';
	import Button from '../ui/Button.svelte';
	import SuchZustand from '../ui/SuchZustand.svelte';
	import Suchpille from '../ui/Suchpille.svelte';
	import FehlbestandBericht from './FehlbestandBericht.svelte';
	import InventurLaeufe from './InventurLaeufe.svelte';
	import ScanRueckmeldung from './ScanRueckmeldung.svelte';
	import InventurLaufAktionen from './InventurLaufAktionen.svelte';
	import Seitenrahmen from '../layout/Seitenrahmen.svelte';
	import { rollstandBehalten } from '../ui/rollstandBehalten.svelte.js';
	import Icon from '../ui/Icon.svelte';
	import { formatZahl } from '../../utils/format.js';

	const ablauf = useInventur();
	rollstandBehalten(() => ablauf.status !== 'idle' || ablauf.fehlbestand.length > 0);

	// Der Menüpunkt hängt an inventory_scan. Starten, Abschließen, Verwerfen und die früheren Läufe
	// verlangen manage_inventory (internal/api/routen_theke.go); ohne das Recht bleibt das Scannen.
	const darfVerwalten = $derived(hatRecht(authStore.currentUser, 'manage_inventory'));
	// Was fehlt, endgültig aus dem Katalog zu nehmen lässt sich nicht zurücknehmen: ein eigenes Recht.
	const darfLoeschen = $derived(hatRecht(authStore.currentUser, 'delete_losses'));

	// $state, weil der $effect unten auf das Feld wartet: Es entsteht erst, wenn die Inventur läuft,
	// und ohne Fokus ginge jeder Scan ins Leere.
	let barcodeInputEl = $state();

	// Ein gefundenes Buch, auf das jemand wartet, gehört ins Abholfach (wie nach dem Wareneingang).
	const nenneAbholfach = erzeugeAbholfachHinweis();

	const focusInput = () => barcodeInputEl?.focus();

	$effect(() => {
		if (ablauf.status === 'active' && !ablauf.scanLaeuft) focusInput();
	});

	// Wie an der Theke: Nach einem Klick neben das Feld geht der nächste Scan trotzdem hinein.
	$effect(() => holeScansInsFeld('inventur-scan', ablauf.scanInsFenster));

	onMount(async () => {
		await ablauf.ladeOffeneLaeufe();
		if (!darfVerwalten) return;
		await ablauf.ladeSignaturen();
		await ablauf.ladeFaecher();
		await ablauf.frueher.lade();
	});

	// Gefunden sind die erwarteten Exemplare, die nicht mehr fehlen; ein verliehenes oder gesperrtes
	// Buch im Regal zählt nicht, der Abschluss erwartet es nicht. Der Anteil für Zahl und Balken.
	const gefunden = $derived(ablauf.stand.erwartet - ablauf.stand.fehlend);
	const prozent = $derived(
		ablauf.stand.erwartet === 0 ? 0 : Math.round((gefunden / ablauf.stand.erwartet) * 100)
	);
</script>

<Seitenrahmen>
	<!-- Der Bericht steht oben und überlebt das Zurücksetzen. Wer ihn aus der Liste der früheren
	     Inventuren öffnet, steht unter ihm; deshalb rollt die Seite jedes Mal nach oben. -->
	{#if ablauf.fehlbestand.length > 0}
		<div {@attach beginntOben(() => ablauf.fehlbestandNr)}>
			<FehlbestandBericht
				eintraege={ablauf.fehlbestand}
				etikett={ablauf.fehlbestandBezeichnung}
				onSchliessen={ablauf.fehlbestandSchliessen}
				onGefunden={async (id) => {
					void nenneAbholfach(await ablauf.fehlbestandGefunden(id));
				}}
				onEndgueltigLoeschen={darfLoeschen ? ablauf.fehlbestandEndgueltigLoeschen : undefined}
			/>
		</div>
	{/if}

	{#if ablauf.status === 'idle'}
		{#snippet startknopf()}
			<Button size="lg" onclick={() => (ablauf.startOffen = true)} class="px-6">
				<Icon name="add" />
				<span>Inventur starten</span>
			</Button>
		{/snippet}
		<!-- Läuft eine Inventur, steht sie oben (InventurLaeufe); ein Leerzustand darüber widerspräche ihr.
		     Kam die Liste nicht, steht dort nur der Ladefehler: „Keine Inventur aktiv“ wäre geraten. -->
		{#if !ablauf.nichtGeladen.laeufe && ablauf.offeneLaeufe.length === 0}
			<SuchZustand
				symbol="fact_check"
				titel="Keine Inventur aktiv"
				hinweis={darfVerwalten
					? 'Starte eine Inventur für die ganze Bibliothek oder nur für eine Signatur, ein Fach oder eine Klasse'
					: 'Eine Inventur starten darf, wer das Recht „Inventuren verwalten“ hat'}
				aktion={darfVerwalten ? startknopf : undefined}
			/>
		{/if}
		{#if ablauf.fehler}
			<!-- role="alert": Die Meldung erscheint, ohne dass der Fokus hierher wandert. -->
			<div
				role="alert"
				class="w-full max-w-lg mx-auto p-3 bg-warning-container rounded-lg text-sm text-on-warning-container"
			>
				{ablauf.fehler}
			</div>
		{/if}

		<InventurLaeufe {ablauf} {darfVerwalten} />
	{:else}
		<div class="space-y-6">
			<!-- M3 App bars: „A back arrow, which returns to the previous screen“. Die Inventur
			     bleibt offen und steht in der Übersicht mit „Fortsetzen“. -->
			<div class="flex h-16 items-center">
				<Button
					variant="symbol"
					class="-ml-1.5"
					aria-label="Zurück zur Übersicht"
					data-tip="Zurück zur Übersicht"
					onclick={ablauf.zurueckZurUebersicht}
					disabled={ablauf.schliesstAb}
				>
					<Icon name="arrow_back" />
				</Button>
			</div>
			<div class="p-6">
				<div class="flex justify-between items-end mb-4">
					<div>
						<span class="text-body-medium-emphasized text-on-surface-variant">
							Aktueller Fortschritt
						</span>
						<div class="text-2xl font-bold text-on-surface mt-1">
							{formatZahl(gefunden)} von {formatZahl(ablauf.stand.erwartet)}
							<span class="text-base font-medium text-on-surface-variant">erfasst</span>
						</div>
					</div>
					<div class="text-3xl font-bold text-primary">{prozent}%</div>
				</div>
				<!-- Spur und Anzeige wie der lineare Fortschritt in M3 (material-web.dev, Tokens
				     track-color: surface-container-highest, active-indicator-color: primary). -->
				<div class="w-full bg-surface-container-highest rounded-full h-3 overflow-hidden">
					<div
						class="bg-primary h-3 rounded-full transition-all duration-500"
						style="width: {prozent}%"
					></div>
				</div>
			</div>

			<!-- Das Feld bleibt während einer Anfrage bedienbar: Der nächste Scan wird eingereiht
			     (useInventur), gesperrt ginge er verloren. -->
			<form
				onsubmit={(e) => {
					e.preventDefault();
					ablauf.verarbeiteScan(ablauf.barcodeEingabe, focusInput);
				}}
			>
				<Suchpille
					id="inventur-scan"
					bind:element={barcodeInputEl}
					bind:wert={ablauf.barcodeEingabe}
					etikett="Barcode scannen"
					platzhalter="Barcode scannen …"
				>
					{#snippet nachlaufend()}
						{#if ablauf.scanLaeuft}
							<Ladekreis etikett="Scan wird gebucht" size="md" />
						{:else}
							<Icon name="barcode_scanner" class="text-on-surface-variant" />
						{/if}
					{/snippet}
				</Suchpille>
			</form>
			<!-- Die Rückmeldung zum letzten Scan (ScanRueckmeldung.svelte: Erfolg, Warnung,
			     Fehler auf eigenen Farbrollen). Das Einblenden bleibt hier, am {#if}. -->
			{#if ablauf.letzterScan}
				<div
					in:slide={{ duration: 250, easing: standardDecelerate }}
					out:slide={{ duration: 200, easing: standardAccelerate }}
				>
					<ScanRueckmeldung scan={ablauf.letzterScan} />
				</div>
			{/if}

			<InventurLaufAktionen {ablauf} {darfVerwalten} {focusInput} />
		</div>
	{/if}
</Seitenrahmen>

<InventurStartDialog
	open={ablauf.startOffen}
	{ablauf}
	onClose={() => {
		ablauf.startOffen = false;
		ablauf.leereFehler();
	}}
	onStart={ablauf.starteInventur}
/>
