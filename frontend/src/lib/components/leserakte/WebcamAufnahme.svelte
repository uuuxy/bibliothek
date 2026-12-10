<!-- @component WebcamAufnahme — Aufnahme des Passbilds mit der Webcam.

     Ein Dialog des Hauses (Modal). Dunkel ist nur der Sucher: Ein Kamerabild steht auf Schwarz,
     die Hilfslinien gehören zum Bild. Der Sucher zeigt das ganze Kamerabild; hell bleibt der
     Ausschnitt, der gespeichert wird (passbildAusschnitt.js). Der erste Fokus liegt auf
     „Schließen" im Kopf und nicht auf der Aufnahme: An der Theke tippt der Handscanner blind und
     endet mit Enter, das nähme sonst ein Foto auf und ersetzte das vorhandene. -->
<script>
	import Icon from '../ui/Icon.svelte';
	import { apiClient, leseApiFehler } from '../../apiFetch.js';
	import Dialog from '../ui/Dialog.svelte';
	import Button from '../ui/Button.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import { onMount } from 'svelte';
	import { ruhtWennTraege } from '../../actions/ruhtWennTraege.js';
	import { passbildAusschnitt, PASSBILD_BILDFORM } from './passbildAusschnitt.js';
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
	const hochkant = $derived(bildform < PASSBILD_BILDFORM);
	// Das erste Bild ist da. Vorher gibt es nichts aufzunehmen, der Server bekäme ein leeres Foto.
	let bildDa = $state(false);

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

	async function nehmeFotoAuf() {
		if (!videoEl || !stream || !bildDa || isCapturing) return;
		let bildDaten;
		try {
			const a = passbildAusschnitt(videoEl.videoWidth, videoEl.videoHeight);
			const canvas = document.createElement('canvas');
			canvas.width = a.breite;
			canvas.height = a.hoehe;
			const ctx = canvas.getContext('2d');
			if (!ctx) throw new Error('Zeichenfläche nicht verfügbar');
			ctx.drawImage(videoEl, a.x, a.y, a.breite, a.hoehe, 0, 0, a.breite, a.hoehe);
			bildDaten = canvas.toDataURL('image/jpeg', 0.95);
		} catch (err) {
			// Die Meldung mit „Erneut versuchen“ steht anstelle des Suchers; dahinter liefe die Kamera weiter.
			stoppeKamera();
			kameraFehler = 'Aufnahme fehlgeschlagen: ' + /** @type {any} */ (err).message;
			return;
		}
		await hochladen(bildDaten);
	}

	// Scheitert das Hochladen, bleibt der Sucher stehen, ein eigener Dialog nennt den Grund, und „Erneut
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

<Dialog open={true} onclose={onClose} size="lg" ebene="darueber" beschriftetDurch="webcam-titel">
	{#snippet header()}
		<h3 id="webcam-titel" class="dialog-titel">Passbild aufnehmen</h3>
	{/snippet}
	<!-- Hinter der Sperre läuft keine Kamera (wie KameraScanner). -->
	<div
		class="space-y-4 p-6"
		use:ruhtWennTraege={{ anhalten: stoppeKamera, fortsetzen: starteKamera }}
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
		{:else}
			<!-- Der Sucher hat die Form des Kamerabilds und höchstens 60 % der Fensterhöhe. Über dem
			     Bild liegt links und rechts (hochkant: oben und unten) ein Schleier; der helle Bereich
			     dazwischen hat die Form des Passbilds, das Oval darin ist die Hilfslinie fürs Gesicht. -->
			<div
				class="relative mx-auto overflow-hidden rounded-xl bg-inverse-surface"
				style:aspect-ratio={bildform}
				style:width="min(100%, calc(60vh * {bildform}))"
			>
				<video
					bind:this={videoEl}
					autoplay
					playsinline
					onloadedmetadata={leseBildform}
					onresize={leseBildform}
					class="h-full w-full object-cover"
				></video>
				<div class="pointer-events-none absolute inset-0 flex {hochkant ? 'flex-col' : ''}">
					<div class="flex-1 bg-scrim/32"></div>
					<div
						data-testid="passbild-ausschnitt"
						class="flex aspect-4/5 shrink-0 items-center justify-center border border-outline-variant {hochkant
							? 'w-full'
							: 'h-full'}"
					>
						<!-- Helle Striche auf einem dunklen Ring: zu sehen vor heller wie vor dunkler Wand. -->
						<div
							class="h-[72%] w-[72%] rounded-[50%] border border-dashed border-outline-variant outline outline-scrim/32"
						></div>
					</div>
					<div class="flex-1 bg-scrim/32"></div>
				</div>
			</div>

			<div class="flex items-center justify-between gap-4">
				<p class="text-sm text-on-surface-variant">
					Gespeichert wird der helle Ausschnitt im Hochformat 4:5
				</p>
				<Button onclick={nehmeFotoAuf} disabled={isCapturing || !bildDa} class="shrink-0">
					{#if isCapturing}
						<Ladekreis size="sm" farbe="aktuell" />
						Wird gespeichert …
					{:else}
						<Icon name="photo_camera" />
						Foto aufnehmen
					{/if}
				</Button>
			</div>
		{/if}
	</div>
</Dialog>
