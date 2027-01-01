<!-- @component ExemplarBarcodeDialog — der Barcode eines Exemplars: scannen, eintippen oder „Interne ID
     generieren“. Ein Scan ist hier die Eingabe und speichert sofort. Die Form kommt aus
     ui/EingabeDialog. Steht nur da, solange es offen ist, und gehört deshalb zu einem Exemplar. -->
<script>
	import { apiFetch, apiClient, leseApiFehler } from '../../apiFetch.js';
	import EingabeDialog from '../ui/EingabeDialog.svelte';
	import Button from '../ui/Button.svelte';
	import Feld from '../ui/Feld.svelte';
	import { erzeugeDialogAnfrage } from '../ui/dialogAnfrage.svelte.js';
	import { aufgedruckteNummer } from '../../utils/altsoftwareEtikett.js';
	import { normalisiereScan } from '../../utils/scanEinordnen.js';

	/** platzhalter: Das Exemplar trägt noch eine Nummer AUTO-… oder SYS-…; das Feld beginnt leer.
	 * @type {{ ex: any, platzhalter?: boolean, onclose: () => void }} */
	let { ex, platzhalter = false, onclose } = $props();

	// Arbeitskopie vom Öffnen: Als $derived überschriebe jede Änderung an ex, was gerade getippt oder
	// gescannt wird.
	// svelte-ignore state_referenced_locally
	let neuerBarcode = $state(platzhalter ? '' : aufgedruckteNummer(ex.barcode_id));
	/** @type {HTMLInputElement | undefined} */
	let feld = $state();
	let barcodeFehler = $state('');
	let verlangt = $state(false);
	// Solange gespeichert wird, nimmt das Fenster keinen zweiten Auftrag an.
	let speichert = $state(false);
	const barcode = $derived(normalisiereScan(neuerBarcode));
	const hinweis = $derived(
		verlangt && !barcode
			? 'Bitte einen Barcode scannen oder eintragen. Gespeichert wird erst mit ihm.'
			: barcodeFehler
	);

	const anfrage = erzeugeDialogAnfrage(() => true);
	async function speichereBarcode() {
		if (speichert || !barcode) return;
		const neu = barcode;
		if ([ex.barcode_id, aufgedruckteNummer(ex.barcode_id)].includes(neu)) return onclose();
		barcodeFehler = '';
		speichert = true;
		const lauf = anfrage.beginne();
		const amFeld = (/** @type {string} */ text) => {
			barcodeFehler = text;
			// Markiert wie beim Öffnen: Was jemand jetzt tippt, ersetzt die abgelehnte Nummer.
			feld?.focus();
			feld?.select();
		};
		try {
			const res = await apiClient.put(`/api/buecher/exemplare/${ex.id}/barcode`, { barcode: neu });
			if (res.ok) {
				ex.barcode_id = neu;
				lauf.erfolg(`Barcode ${aufgedruckteNummer(neu)} gespeichert`);
				if (lauf.nochOffen()) onclose();
			} else {
				lauf.fehler(await leseApiFehler(res, 'Fehler beim Speichern'), amFeld);
			}
		} catch {
			lauf.scheitert('Netzwerkfehler beim Speichern', 'Nicht gespeichert', speichereBarcode);
		} finally {
			speichert = false;
		}
	}

	/** Die Nummer ersetzt, was im Feld steht, auch nach einem Klick hinein. @param {string} nummer */
	function uebernimmScan(nummer) {
		if (speichert) return;
		neuerBarcode = nummer;
		speichereBarcode();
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

<EingabeDialog
	open={true}
	titel={platzhalter ? 'Barcode scannen' : 'Barcode ändern'}
	aktion={speichert ? 'Wird gespeichert …' : 'Speichern'}
	gueltig={barcode !== ''}
	gesperrt={speichert}
	bind:verlangt
	onscan={uebernimmScan}
	{onclose}
	onbestaetigen={speichereBarcode}
>
	<!-- Die Nummer ist beim Öffnen markiert: Was jemand tippt, ersetzt sie. -->
	<Feld
		bind:value={neuerBarcode}
		bind:element={feld}
		etikett="Barcode"
		onfocus={(e) => e.currentTarget.select()}
		ungueltig={!!hinweis}
		hint={hinweis}
		feld="font-mono"
	/>
	<Button type="button" variant="ghost" class="-ml-3" onclick={generateInternalId}>
		Interne ID generieren
	</Button>
</EingabeDialog>
