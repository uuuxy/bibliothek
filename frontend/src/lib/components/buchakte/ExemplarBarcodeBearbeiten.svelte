<script>
	import { apiFetch, apiClient, leseApiFehler } from '../../apiFetch.js';
	import Button from '../ui/Button.svelte';
	import Feld from '../ui/Feld.svelte';
	import { erzeugeDialogAnfrage } from '../ui/dialogAnfrage.svelte.js';
	import { aufgedruckteNummer } from '../../utils/altsoftwareEtikett.js';
	import { normalisiereScan } from '../../utils/scanEinordnen.js';

	/**
	 * Barcode-Editor eines Exemplars: Feld, „Interne ID generieren" und „Speichern".
	 * Setzt bei Erfolg ex.barcode_id und schließt via onDone, wie ExemplarStatusBearbeiten.
	 * @type {{ ex: any, vorgabe: string, onDone: () => void }}
	 */
	let { ex, vorgabe, onDone } = $props();

	// Arbeitskopie, einmal aus dem Prop befüllt: Als $derived überschriebe jede Änderung an
	// vorgabe, was gerade getippt oder gescannt wird.
	// svelte-ignore state_referenced_locally
	let neuerBarcode = $state(vorgabe);
	let barcodeFehler = $state('');
	/** @type {HTMLInputElement | undefined} */
	let feld = $state();
	// „Speichern" bleibt bei leerem Feld bedienbar: Der Klick nennt am Feld, was fehlt, bis
	// etwas darin steht (wie `verlangt` in BuchFormular).
	let verlangt = $state(false);
	// Solange gespeichert wird, nimmt der Editor keinen zweiten Auftrag an: Ein zweiter Scan hängt
	// sich an den Feldinhalt, und sein Enter speicherte beide Barcodes als einen.
	let speichert = $state(false);
	const hinweis = $derived(
		verlangt && !neuerBarcode.trim()
			? 'Bitte einen Barcode scannen oder eintragen. Gespeichert wird erst mit ihm.'
			: barcodeFehler
	);

	const anfrage = erzeugeDialogAnfrage(() => true);
	async function speichereBarcode() {
		if (speichert) return;
		const barcode = normalisiereScan(neuerBarcode);
		verlangt = true;
		if (!barcode) return feld?.focus();
		if ([ex.barcode_id, aufgedruckteNummer(ex.barcode_id)].includes(barcode)) return onDone();
		barcodeFehler = '';
		speichert = true;
		const lauf = anfrage.beginne();
		const amFeld = (/** @type {string} */ text) => (barcodeFehler = text);
		try {
			const res = await apiClient.put(`/api/buecher/exemplare/${ex.id}/barcode`, { barcode });
			if (res.ok) {
				ex.barcode_id = barcode;
				lauf.erfolg(`Barcode ${aufgedruckteNummer(barcode)} gespeichert`);
				if (lauf.nochOffen()) onDone();
			} else {
				lauf.fehler(await leseApiFehler(res, 'Fehler beim Speichern'), amFeld);
			}
		} catch {
			lauf.fehler('Netzwerkfehler beim Speichern', amFeld);
		} finally {
			speichert = false;
		}
	}

	async function generateInternalId() {
		const vorher = neuerBarcode;
		try {
			const res = await apiFetch('/api/barcode/next');
			if (res.ok) {
				const daten = await res.json();
				// Was inzwischen gescannt oder getippt ist, bleibt stehen.
				if (neuerBarcode !== vorher) return;
				neuerBarcode = daten.next_barcode;
				barcodeFehler = '';
			} else {
				barcodeFehler = await leseApiFehler(res, 'Fehler beim Generieren der ID');
			}
		} catch {
			barcodeFehler = 'Netzwerkfehler';
		}
	}
</script>

<!-- autofocus bewusst: Das Feld erscheint erst auf Klick und ersetzt an dieser Stelle den
     Barcode. Wer es öffnet, will sofort tippen oder scannen. -->
<Feld
	bind:value={neuerBarcode}
	bind:element={feld}
	aria-label="Barcode des Exemplars"
	autofocus
	onfocus={(e) => e.currentTarget.select()}
	ungueltig={!!hinweis}
	hint={hinweis}
	feld="font-mono"
	onkeydown={(e) => {
		if (e.key === 'Enter') speichereBarcode();
		if (e.key === 'Escape') onDone();
	}}
/>
<div class="mt-1 flex gap-2">
	<Button variant="secondary" size="sm" onclick={generateInternalId}>Interne ID generieren</Button>
	<Button size="sm" onclick={speichereBarcode} disabled={speichert}>Speichern</Button>
</div>
