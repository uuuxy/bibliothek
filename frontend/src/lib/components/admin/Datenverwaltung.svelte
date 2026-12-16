<!--
  @component Datenverwaltung
  Import und Export der Katalogdaten: Listenimport (ISBN + Stückzahl), CSV-Export und die
  Offline-Sicherungen der Theke. Die Übernahme aus der bisherigen Bibliothekssoftware (Paketdatei) steht nur da, solange sie
  möglich ist oder ein Ergebnis zu zeigen hat (altsoftwarePaket.svelte.js, sichtbar).
-->
<script>
	import { onMount } from 'svelte';
	import AltsoftwarePaket from './AltsoftwarePaket.svelte';
	import { AltsoftwarePaket as Uebernahme } from './altsoftwarePaket.svelte.js';
	import Button from '../ui/Button.svelte';
	import Icon from '../ui/Icon.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import LadeFehler from '../ui/LadeFehler.svelte';
	import ListenImport from './ListenImport.svelte';
	import { exportiereCSV } from '../../../inventur/lib/admin_api.js';
	import OfflineSicherungenEinspielen from './OfflineSicherungenEinspielen.svelte';
	import { authStore } from '../../stores/authStore.svelte.js';
	import { hatRecht } from '../../menue.js';
	import { snackbars } from '../../stores/snackbars.svelte.js';

	// Hinein und hinaus sind zwei Rechte: Der Listenimport legt Titel an (POST /api/books/import),
	// der Export gibt den ganzen Katalog als Datei heraus (GET /api/admin/books/export).
	const darfImport = $derived(hatRecht(authStore.currentUser, 'import_export_books'));
	const darfExport = $derived(hatRecht(authStore.currentUser, 'export_books'));
	// Eingespieltes bucht der Abgleich unter dem nächsten Konto mit Buchungsrecht; einspielen darf daher
	// nur, wer selbst an der Theke buchen darf, wie im Band (OfflineAnzeige.svelte).
	const darfEinspielen = $derived(hatRecht(authStore.currentUser, 'perform_actions'));
	// Die Übernahme bringt auch Leser und Fotos mit und hat deshalb ein eigenes Recht.
	const darfUebernehmen = $derived(hatRecht(authStore.currentUser, 'import_altsoftware'));
	const uebernahme = new Uebernahme();
	const zeigtUebernahme = $derived(
		darfUebernehmen && (uebernahme.sichtbar || uebernahme.nichtGeladen)
	);

	// Der Satz nennt, was die Karte diesem Konto anbietet.
	const importBeitext = $derived(
		!darfImport
			? 'Übernimmt die Daten aus der bisherigen Bibliothekssoftware'
			: uebernahme.sichtbar
				? 'Übernimmt die Daten aus der bisherigen Bibliothekssoftware oder legt neue Titel und Exemplare aus einer Tabelle an'
				: 'Legt neue Titel und Exemplare aus einer Tabelle an'
	);

	onMount(() => {
		if (darfUebernehmen) uebernahme.lade();
		return () => uebernahme.beende();
	});

	let isExporting = $state(false);

	async function exportiere() {
		isExporting = true;
		try {
			await exportiereCSV();
		} catch (err) {
			snackbars.addToast(
				(err instanceof Error && err.message) || 'Der Katalog ließ sich nicht herunterladen',
				'error'
			);
		} finally {
			isExporting = false;
		}
	}
</script>

{#snippet adminCard(title, description, symbol, contentSnippet)}
	<!-- Flach über die volle Breite: keine Kachel mit Schatten, nur ein Trennstrich zwischen
	     den Abschnitten, wie in jeder anderen Einstellungs-Kategorie. -->
	<div class="border-outline-variant space-y-6 border-b pb-8">
		<div class="flex items-start gap-4">
			<div class="bg-primary-container text-on-primary-container rounded-full p-3">
				<Icon name={symbol} groesse={24} />
			</div>
			<div>
				<h3 class="text-title-medium text-on-surface">{title}</h3>
				<p class="mt-1 max-w-lg text-sm leading-relaxed text-on-surface-variant">{description}</p>
			</div>
		</div>
		<div class="pt-2">
			{@render contentSnippet()}
		</div>
	</div>
{/snippet}

<!-- Umrandet statt gefüllt: Das ist ein eigenes Werkzeug der Seite, kein Abschluss eines
     Ablaufs. Gefüllt ist hier nur der Import einer gewählten Datei. -->
{#snippet actionButton(label, symbol, onclick, laeuft)}
	<Button variant="secondary" size="lg" class="px-6" {onclick} disabled={laeuft}>
		{#if laeuft}
			<Ladekreis size="sm" farbe="aktuell" />
			<span>Wird ausgeführt …</span>
		{:else}
			<Icon name={symbol} />
			<span>{label}</span>
		{/if}
	</Button>
{/snippet}

{#snippet importContent()}
	<div class="flex flex-col gap-8">
		{#if zeigtUebernahme}
			{#if uebernahme.nichtGeladen}
				<LadeFehler
					knapp
					titel="Ob die Übernahme aus der bisherigen Bibliothekssoftware möglich ist, ließ sich nicht prüfen"
				/>
			{:else}
				<AltsoftwarePaket paket={uebernahme} />
			{/if}
			{#if darfImport}
				<div class="border-t border-outline-variant"></div>
			{/if}
		{/if}
		<ListenImport />
	</div>
{/snippet}

{#snippet exportContent()}
	<div class="flex flex-col gap-4">
		<div>
			{@render actionButton('Katalog als CSV herunterladen', 'download', exportiere, isExporting)}
		</div>
	</div>
{/snippet}

<!-- Titel und Beitext kommen vom KategorieRahmen (KategorieDetail.svelte). -->
<div class="space-y-8">
	<div class="grid grid-cols-1 gap-8">
		{#if darfImport || zeigtUebernahme}
			{@render adminCard('Daten importieren', importBeitext, 'upload', importContent)}
		{/if}
		{#if darfExport}
			{@render adminCard(
				'Daten exportieren',
				'Lädt den ganzen Katalog als CSV-Datei herunter, zum Weiterbearbeiten in einer Tabelle oder zum Aufheben',
				'download',
				exportContent
			)}
		{/if}
	</div>

	{#if darfEinspielen}
		<OfflineSicherungenEinspielen />
	{/if}
</div>
