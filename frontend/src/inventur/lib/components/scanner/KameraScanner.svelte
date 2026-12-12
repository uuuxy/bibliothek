<script>
	import { onMount, onDestroy } from 'svelte';
	import { erzeugeBarcodeErkenner } from '$lib/components/scanner/barcodeErkennung.js';
	import Button from '../../../../lib/components/ui/Button.svelte';
	import { ruhtWennTraege } from '../../../../lib/actions/ruhtWennTraege.js';
	import { fehlertext } from '../../../../lib/utils/fehlertext.js';
	import { kamerafehlertext } from '../../../../lib/utils/kamerafehler.js';

	let { onDecode, onStatusChange, showControls = true, scanning = $bindable(false) } = $props();

	/** @type {HTMLVideoElement|null} */
	let videoEl = $state(null);
	/** @type {MediaStream|null} */
	let stream = null;
	/** @type {any} */
	let animFrameId = null;
	/** @type {any} */
	let erkenner = null;
	let starting = false;
	// Jeder Halt zählt weiter. Ein Start, dessen Kamera erst nach einem Halt kommt (Dialog zu,
	// Sperre, „Stoppen"), hält ihren Strom sofort an; sonst brennte ihr Licht weiter, und niemand
	// hielte sie mehr an.
	let lauf = 0;
	let lastDecoded = '';
	let lastDecodeTime = 0;
	let fehlerInFolge = 0;

	// Cooldown: gleichen Code nicht doppelt innerhalb von 3 Sekunden melden
	const DECODE_COOLDOWN_MS = 3000;

	onMount(() => {
		// Schließt der Dialog vor dem Start, startet nichts mehr.
		const verzoegerung = setTimeout(startScanner, 300);
		return () => clearTimeout(verzoegerung);
	});

	onDestroy(() => {
		stopScanner();
	});

	export async function startScanner() {
		if (scanning || starting) return;
		starting = true;
		const meiner = lauf;

		try {
			const erkennung = await erzeugeBarcodeErkenner();
			if (meiner !== lauf) return;
			if (!erkennung) {
				onStatusChange('Barcode-Erkennung wird von diesem Browser nicht unterstützt');
				return;
			}
			erkenner = erkennung.detector;

			// Kamera-Stream starten
			const neu = await navigator.mediaDevices.getUserMedia({
				video: {
					facingMode: { ideal: 'environment' },
					width: { ideal: 1280 },
					height: { ideal: 720 }
				},
				audio: false
			});
			if (meiner !== lauf) {
				neu.getTracks().forEach((/** @type {MediaStreamTrack} */ t) => t.stop());
				return;
			}
			stream = neu;

			if (videoEl) {
				videoEl.srcObject = stream;
				await videoEl.play();
			}
			// Ein Halt während play() hat den Strom schon angehalten.
			if (meiner !== lauf) return;

			scanning = true;
			onStatusChange('Kamera aktiv. Barcode scannen.');

			// Scan-Schleife starten
			scanLoop(meiner);
		} catch (error) {
			if (meiner !== lauf) return;
			console.error('Kamerafehler:', error);
			onStatusChange(kamerafehlertext(error));
		} finally {
			// Ein überholter Start gibt die Sperre nicht frei: Sie gehört dem Start nach dem Halt.
			if (meiner === lauf) starting = false;
		}
	}

	/** Endet mit ihrem Lauf: Auch ein Bild, das beim Halt in der Erkennung steckt, bucht nichts mehr.
	 * @param {number} meiner */
	function scanLoop(meiner) {
		if (meiner !== lauf || !videoEl || !erkenner) return;

		animFrameId = requestAnimationFrame(async () => {
			if (!videoEl || videoEl.readyState < 2) {
				// Video noch nicht bereit, nächsten Frame abwarten
				scanLoop(meiner);
				return;
			}

			try {
				const barcodes = await erkenner.detect(videoEl);
				if (meiner !== lauf) return;
				fehlerInFolge = 0;
				if (barcodes && barcodes.length > 0) {
					const code = barcodes[0].rawValue;
					const now = Date.now();

					// Cooldown prüfen: gleichen Code nicht doppelt melden
					if (code !== lastDecoded || now - lastDecodeTime > DECODE_COOLDOWN_MS) {
						lastDecoded = code;
						lastDecodeTime = now;
						onDecode(code);
					}
				}
			} catch (fehler) {
				if (meiner !== lauf) return;
				// Ein einzelnes misslungenes Bild ist belanglos. Scheitert jedes Bild, arbeitet
				// die Erkennung nicht, und das sähe aus wie „Kamera läuft, findet nur nichts":
				// Nach drei Bildern in Folge wird der Grund gemeldet; danach wird weiter
				// gescannt, falls es an einzelnen Bildern lag.
				fehlerInFolge += 1;
				if (fehlerInFolge === 3) {
					const text = fehlertext(fehler);
					onStatusChange(`Erkennung meldet: ${text}`);
				}
			}

			// Nächsten Frame nach kurzer Pause analysieren (~15fps)
			setTimeout(() => scanLoop(meiner), 66);
		});
	}

	export async function stopScanner() {
		lauf++;
		// Ein Start, der noch wartet, ist damit überholt; der nächste darf beginnen.
		starting = false;
		scanning = false;

		if (animFrameId) {
			cancelAnimationFrame(animFrameId);
			animFrameId = null;
		}

		if (stream) {
			stream.getTracks().forEach((/** @type {MediaStreamTrack} */ t) => t.stop());
			stream = null;
		}

		if (videoEl) {
			videoEl.srcObject = null;
		}

		erkenner = null;
	}

	export function restart() {
		stopScanner().then(() => startScanner());
	}
</script>

<!-- Hinter der Sperre läuft keine Kamera: Der Bereich wird träge, der Strom ruht und läuft
     nach dem Aufschließen wieder an. Der Sucher steht im dunklen Schema (styles/rollen.css). -->
<div
	class="schema-dunkel relative overflow-hidden rounded-xl border border-outline-variant bg-surface min-h-56 aspect-4/3 w-full max-w-sm mx-auto"
	use:ruhtWennTraege={{ anhalten: stopScanner, fortsetzen: startScanner }}
>
	<!-- Ausgeschriebenes Schluss-Tag: <video /> ist kein void-Element, die selbstschliessende
	     Form ist mehrdeutig und wird von Svelte angemahnt. -->
	<video
		bind:this={videoEl}
		autoplay
		playsinline
		muted
		class="absolute inset-0 h-full w-full object-cover"
	></video>
	<!-- Scan-Rahmen Overlay -->
	{#if scanning}
		<div class="absolute inset-0 flex items-center justify-center pointer-events-none">
			<div
				class="border-2 border-primary rounded-lg opacity-60 animate-pulse"
				style="width: 80%; height: 40%;"
			></div>
		</div>
	{/if}
</div>

{#if showControls}
	<div class="mt-4 flex gap-3 justify-center">
		<Button size="lg" onclick={startScanner} disabled={scanning} class="px-5">Starten</Button>
		<Button size="lg" variant="secondary" onclick={stopScanner} disabled={!scanning} class="px-5">
			Stoppen
		</Button>
	</div>
{/if}
