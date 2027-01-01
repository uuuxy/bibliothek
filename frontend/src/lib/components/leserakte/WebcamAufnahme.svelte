<!-- @component WebcamAufnahme — Aufnahme des Passbilds mit der Webcam.

     Ein Dialog des Hauses (Modal). Dunkel ist nur der Sucher: Ein Kamerabild steht auf Schwarz,
     die Hilfslinien gehören zum Bild. Der Sucher zeigt das ganze Kamerabild und hell den
     Ausschnitt, mit dem der Zuschnitt beginnt: „Foto aufnehmen“ hält das Bild an, die Kamera geht
     aus, und gespeichert wird erst der Rahmen aus PassbildZuschnitt. Der erste Fokus liegt auf
     „Schließen" im Kopf und nicht auf der Aufnahme: An der Theke tippt der Handscanner blind und
     endet mit Enter; das schließt die Aufnahme, statt ein Foto zu machen. -->
<script>
	import Icon from '../ui/Icon.svelte';
	import { apiClient, leseApiFehler } from '../../apiFetch.js';
	import Dialog from '../ui/Dialog.svelte';
	import Button from '../ui/Button.svelte';
	import { onMount } from 'svelte';
	import { ruhtWennTraege } from '../../actions/ruhtWennTraege.js';
	import { halteAn, schneideAus } from './passbildAusschnitt.js';
	import PassbildSucher from './PassbildSucher.svelte';
	import PassbildZuschnitt from './PassbildZuschnitt.svelte';
	import { kamerafehlertext } from '../../utils/kamerafehler.js';
	import { fehlertext } from '../../utils/fehlertext.js';
	import { erzeugeDialogAnfrage } from '../ui/dialogAnfrage.svelte.js';

	/** @type {{ leserKennung: string, onCapture: (url: string, nochOffen: boolean) => void, onClose: () => void }} */
	let { leserKennung, onCapture, onClose } = $props();

	/** @type {HTMLVideoElement | null} */
	let videoEl = $state(null);
	/** @type {MediaStream | null} */
	let stream = $state(null);
	/** @type {string | null} */
	let kameraFehler = $state(null);
	let isCapturing = $state(false);
	// Breite zu Höhe des Kamerabilds. Der Sucher nimmt diese Form an, damit er das ganze Bild
	// zeigt; bis die Kamera sie nennt, gilt das angefragte Breitbild.
	let bildform = $state(16 / 9);
	// Das erste Bild ist da. Vorher gibt es nichts aufzunehmen, der Server bekäme ein leeres Foto.
	let bildDa = $state(false);
	/** @type {ReturnType<typeof halteAn> | null} Das angehaltene Bild, solange zugeschnitten wird. */
	let standbild = $state(null);
	/** @type {HTMLElement | null} */
	let inhalt = $state(null);

	// Jeder Halt zählt weiter: Kommt die Kamera eines Starts erst danach, hält er sie gleich an.
	let lauf = 0;
	const anfrage = erzeugeDialogAnfrage(() => true);

	function leseBildform() {
		const { videoWidth: breite = 0, videoHeight: hoehe = 0 } = videoEl ?? {};
		bildDa = breite > 0 && hoehe > 0;
		if (bildDa) bildform = breite / hoehe;
	}

	async function starteKamera() {
		// Ein Strom, der noch liefe, bliebe sonst auch nach dem Schließen an.
		stoppeKamera();
		const meiner = lauf;
		try {
			kameraFehler = null;
			const neu = await navigator.mediaDevices.getUserMedia({
				video: {
					width: { ideal: 1920 }, // High resolution for sharp details
					height: { ideal: 1080 },
					aspectRatio: { ideal: 1.7777777778 }, // Widescreen native
					facingMode: 'user'
				}
			});
			// Dialog zu, Sperre oder ein zweiter Start: Sonst brennte das Licht der Kamera weiter.
			if (meiner !== lauf) return neu.getTracks().forEach((track) => track.stop());
			stream = neu;
			if (videoEl) {
				videoEl.srcObject = stream;
			}
		} catch (err) {
			if (meiner === lauf) kameraFehler = kamerafehlertext(err);
		}
	}

	function nehmeFotoAuf() {
		if (!videoEl || !stream || !bildDa) return;
		try {
			standbild = halteAn(videoEl);
		} catch (err) {
			return scheitert(err);
		}
		stoppeKamera();
	}

	/** @param {import('./passbildAusschnitt.js').Rahmen} rahmen */
	async function speichere(rahmen) {
		if (!standbild || isCapturing) return;
		let bildDaten;
		try {
			bildDaten = schneideAus(standbild.leinwand, rahmen);
		} catch (err) {
			return scheitert(err);
		}
		await hochladen(bildDaten);
	}

	// Die Meldung mit „Erneut versuchen“ steht anstelle des Suchers; dahinter liefe die Kamera weiter.
	/** @param {unknown} err */
	function scheitert(err) {
		stoppeKamera();
		standbild = null;
		kameraFehler = 'Aufnahme fehlgeschlagen: ' + /** @type {any} */ (err).message;
	}

	// Der Knopf verschwindet mit dem Zuschnitt; der Fokus geht an den Dialog statt ins Leere.
	function neuAufnehmen() {
		standbild = null;
		/** @type {HTMLElement | null | undefined} */ (inhalt?.closest('[role="dialog"]'))?.focus();
		starteKamera();
	}

	// Scheitert das Hochladen, bleibt der Zuschnitt stehen, ein eigener Dialog nennt den Grund, und „Erneut
	// versuchen“ schickt dasselbe Bild (M3 Dialogs: „basic dialog when the confirming action fails“).
	/** @param {string} bildDaten */
	async function hochladen(bildDaten) {
		isCapturing = true;
		const auftrag = anfrage.beginne();
		const nochmal = () => hochladen(bildDaten);
		try {
			const res = await apiClient.post(`/api/schueler/${leserKennung}/photo`, {
				photo_data: bildDaten
			});
			if (!res.ok) {
				const grund = await leseApiFehler(res, 'Upload fehlgeschlagen');
				return auftrag.scheitert(grund, 'Nicht gespeichert', nochmal);
			}
			onCapture((await res.json()).url, auftrag.nochOffen());
		} catch (err) {
			auftrag.scheitert(fehlertext(err), 'Nicht gespeichert', nochmal);
		} finally {
			isCapturing = false;
		}
	}

	function stoppeKamera() {
		lauf++;
		bildDa = false;
		for (const track of stream?.getTracks() ?? []) track.stop();
		stream = null;
	}

	onMount(() => {
		starteKamera();
		return () => stoppeKamera();
	});
</script>

<Dialog
	open={true}
	onclose={onClose}
	size="lg"
	ebene="darueber"
	beschriftetDurch="webcam-titel"
	kreuz
>
	{#snippet header()}
		<h3 id="webcam-titel" class="dialog-titel">Passbild aufnehmen</h3>
	{/snippet}
	<!-- Hinter der Sperre läuft keine Kamera (wie KameraScanner); ein angehaltenes Bild braucht keine. -->
	<div
		bind:this={inhalt}
		class="space-y-4 p-6"
		{@attach ruhtWennTraege({
			anhalten: stoppeKamera,
			fortsetzen: () => standbild ?? starteKamera()
		})}
	>
		{#if kameraFehler}
			<div
				role="alert"
				class="flex items-center gap-2 rounded-xl bg-error-container px-4 py-3 text-sm text-on-error-container"
			>
				<Icon name="warning" />
				<span>{kameraFehler}</span>
			</div>
			<div class="flex justify-end">
				<Button variant="secondary" onclick={starteKamera}>Erneut versuchen</Button>
			</div>
		{:else if standbild}
			<PassbildZuschnitt
				bild={standbild}
				speichert={isCapturing}
				onSpeichern={speichere}
				onNeu={neuAufnehmen}
			/>
		{:else}
			<PassbildSucher
				bind:video={videoEl}
				{bildform}
				{bildDa}
				onBild={leseBildform}
				onAufnehmen={nehmeFotoAuf}
			/>
		{/if}
	</div>
</Dialog>
