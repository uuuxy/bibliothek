<!-- @component PassbildSucher — das laufende Kamerabild der Passbild-Aufnahme (WebcamAufnahme).

     Ein Kamerabild steht auf Schwarz, die Hilfslinien gehören zum Bild. Der helle Bereich ist der
     Ausschnitt, mit dem der Zuschnitt beginnt (passbildAusschnitt.js). Der Sucher steht in beiden
     Designs dunkel, die Linien hell: Googles Kamera-Beispiel legt außen einen dunklen Schleier über das
     Bild und zeichnet den Ring beim Suchen weiß (ML Kit Material Showcase). -->
<script>
	import Icon from '../ui/Icon.svelte';
	import Button from '../ui/Button.svelte';
	import { PASSBILD_BILDFORM } from './passbildAusschnitt.js';

	/** @type {{ video?: HTMLVideoElement | null, bildform: number, bildDa: boolean, onBild: () => void, onAufnehmen: () => void }} */
	let { video = $bindable(null), bildform, bildDa, onBild, onAufnehmen } = $props();

	const hochkant = $derived(bildform < PASSBILD_BILDFORM);
</script>

<!-- Der Sucher hat die Form des Kamerabilds und höchstens 60 % der Fensterhöhe. Über dem
     Bild liegt links und rechts (hochkant: oben und unten) ein Schleier; der helle Bereich
     dazwischen hat die Form des Passbilds, das Oval darin ist die Hilfslinie fürs Gesicht. -->
<div
	class="schema-dunkel relative mx-auto overflow-hidden rounded-xl bg-surface"
	style:aspect-ratio={bildform}
	style:width="min(100%, calc(60vh * {bildform}))"
>
	<video
		bind:this={video}
		autoplay
		playsinline
		muted
		onloadedmetadata={onBild}
		onresize={onBild}
		class="h-full w-full object-cover"
	></video>
	<div class="pointer-events-none absolute inset-0 flex {hochkant ? 'flex-col' : ''}">
		<div class="flex-1 bg-scrim/32"></div>
		<div
			data-testid="passbild-ausschnitt"
			class="flex aspect-4/5 shrink-0 items-center justify-center border border-on-surface {hochkant
				? 'w-full'
				: 'h-full'}"
		>
			<!-- Helle Striche auf einem dunklen Ring: zu sehen vor heller wie vor dunkler Wand. -->
			<div
				class="h-[72%] w-[72%] rounded-[50%] border border-dashed border-on-surface outline outline-scrim/60"
			></div>
		</div>
		<div class="flex-1 bg-scrim/32"></div>
	</div>
</div>

<div class="flex items-center justify-between gap-4">
	<p class="text-sm text-on-surface-variant">
		Nach der Aufnahme lässt sich der Ausschnitt anpassen
	</p>
	<!-- Tonal: Die Aufnahme führt zum Zuschnitt, gefüllt ist das abschließende „Speichern“ (M3
	     Buttons: gefüllt für „final actions that complete a flow, like Save“, tonal „Next“). -->
	<Button variant="tonal" onclick={onAufnehmen} disabled={!bildDa} class="shrink-0">
		<Icon name="photo_camera" />
		Foto aufnehmen
	</Button>
</div>
