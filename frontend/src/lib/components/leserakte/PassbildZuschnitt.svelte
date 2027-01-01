<!-- @component PassbildZuschnitt — das angehaltene Kamerabild mit dem Rahmen, der gespeichert wird.

     Wie beim Profilbild im Google-Konto (Google-Hilfe „Change your Google Account picture, name &
     other info“): Der Rahmen lässt sich als Ganzes verschieben und an einer Ecke größer oder
     kleiner ziehen, mit dem Zeiger wie mit den Pfeiltasten („Move the entire crop square“, „Crop
     your photo from a corner“). Er beginnt am hellen Ausschnitt des Suchers, behält die Form des
     Passbilds und bleibt im Bild (passbildAusschnitt.js). Wie im Sucher steht das Bild in beiden
     Designs dunkel mit hellen Linien; nur der Fokusring folgt der Seite, weil er über das Bild
     hinausreicht. Der erste Fokus liegt auf dem Rahmen: Das Enter des Handscanners löst dort
     nichts aus. -->
<script>
	import { onMount } from 'svelte';
	import Button from '../ui/Button.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import {
		passbildAusschnitt,
		verschiebeRahmen,
		zieheEcke,
		inBildpunkten
	} from './passbildAusschnitt.js';

	/** @typedef {import('./passbildAusschnitt.js').Rahmen} Rahmen */
	/** @typedef {'nw' | 'ne' | 'se' | 'sw'} Ecke */

	/** @type {{ bild: { url: string, breite: number, hoehe: number }, speichert: boolean, onSpeichern: (rahmen: Rahmen) => void, onNeu: () => void }} */
	let { bild, speichert, onSpeichern, onNeu } = $props();

	// Einmal aus dem Bild angelegt: Eine neue Aufnahme bringt ein neues Bauteil mit.
	// svelte-ignore state_referenced_locally
	let rahmen = $state(passbildAusschnitt(bild.breite, bild.hoehe));
	/** @type {HTMLElement | null} */
	let flaeche = $state(null);
	/** @type {HTMLElement | null} */
	let rahmenEl = $state(null);

	const bildform = $derived(bild.breite / bild.hoehe);
	// Die Anzeige skaliert das Bild; Lage und Größe stehen deshalb in Prozent des Bilds.
	const links = $derived((rahmen.x / bild.breite) * 100);
	const oben = $derived((rahmen.y / bild.hoehe) * 100);
	const breite = $derived((rahmen.breite / bild.breite) * 100);
	const hoehe = $derived((rahmen.hoehe / bild.hoehe) * 100);

	/** @type {[Ecke, string, string][]} Ecke, Name, Zeiger; die Winkel sind um je 90° gedreht. */
	const ECKEN = [
		['nw', 'Ecke oben links ziehen', 'cursor-nwse-resize'],
		['ne', 'Ecke oben rechts ziehen', 'cursor-nesw-resize'],
		['se', 'Ecke unten rechts ziehen', 'cursor-nwse-resize'],
		['sw', 'Ecke unten links ziehen', 'cursor-nesw-resize']
	];
	const DREHUNG = { nw: '', ne: 'rotate-90', se: 'rotate-180', sw: '-rotate-90' };
	/** @type {Record<string, [number, number]>} */
	const PFEILE = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, -1], ArrowDown: [0, 1] };
	const PFEILTASTEN = 'ArrowLeft ArrowRight ArrowUp ArrowDown';

	/** @type {{ ecke: Ecke | undefined, start: Rahmen, x: number, y: number, mass: number } | null} */
	let zug = null;

	/**
	 * @param {Rahmen} start
	 * @param {Ecke | undefined} ecke ohne Ecke wird der ganze Rahmen verschoben
	 * @param {number} dx
	 * @param {number} dy
	 */
	const aendere = (start, ecke, dx, dy) =>
		ecke ? zieheEcke(ecke, start, dx, dy, bild) : verschiebeRahmen(start, dx, dy, bild);

	/**
	 * Zeiger und Pfeiltasten für den Rahmen (ohne Ecke) oder eine seiner Ecken. Ein Pfeil bewegt um
	 * ein Fünfzigstel der Bildbreite; der Weg des Zeigers wird in Bildpunkte umgerechnet.
	 * @param {Ecke} [ecke]
	 */
	function griff(ecke) {
		return {
			/** @param {PointerEvent} e */
			onpointerdown(e) {
				if (e.button !== 0 || !flaeche) return;
				const mass = bild.breite / flaeche.getBoundingClientRect().width;
				zug = { ecke, start: rahmen, x: e.clientX, y: e.clientY, mass };
				/** @type {HTMLElement} */ (e.currentTarget).setPointerCapture?.(e.pointerId);
			},
			/** @param {PointerEvent} e */
			onpointermove(e) {
				if (!zug) return;
				const { start, x, y, mass } = zug;
				rahmen = aendere(start, zug.ecke, (e.clientX - x) * mass, (e.clientY - y) * mass);
			},
			onpointerup: () => (zug = null),
			onpointercancel: () => (zug = null),
			/** @param {KeyboardEvent} e */
			onkeydown(e) {
				const pfeil = PFEILE[e.key];
				if (!pfeil) return;
				e.preventDefault();
				const schritt = bild.breite / 50;
				rahmen = aendere(rahmen, ecke, pfeil[0] * schritt, pfeil[1] * schritt);
			}
		};
	}

	onMount(() => rahmenEl?.focus({ preventScroll: true }));
</script>

<!-- Das Bild steht wie im Sucher auf Schwarz, außerhalb des Rahmens unter dem Schleier. Rahmen und
     Ecken liegen über dem Beschnitt, damit die Griffe über den Rand des Bilds ragen dürfen; sie
     stehen nebeneinander, weil ein Knopf keine Knöpfe enthalten darf. -->
<div
	bind:this={flaeche}
	data-eingabe
	class="relative mx-auto select-none"
	style:aspect-ratio={bildform}
	style:width="min(100%, calc(60vh * {bildform}))"
>
	<div class="schema-dunkel absolute inset-0 overflow-hidden rounded-xl bg-surface">
		<img src={bild.url} alt="Aufnahme" draggable="false" class="h-full w-full object-cover" />
		<div class="absolute inset-x-0 top-0 bg-scrim/32" style:height="{oben}%"></div>
		<div class="absolute inset-x-0 bottom-0 bg-scrim/32" style:height="{100 - oben - hoehe}%"></div>
		<div
			class="absolute left-0 bg-scrim/32"
			style:top="{oben}%"
			style:height="{hoehe}%"
			style:width="{links}%"
		></div>
		<div
			class="absolute right-0 bg-scrim/32"
			style:top="{oben}%"
			style:height="{hoehe}%"
			style:width="{100 - links - breite}%"
		></div>
	</div>
	<div
		bind:this={rahmenEl}
		data-testid="passbild-ausschnitt"
		role="button"
		tabindex="0"
		aria-label="Ausschnitt verschieben"
		aria-keyshortcuts={PFEILTASTEN}
		class="absolute flex cursor-move touch-none items-center justify-center"
		style:left="{links}%"
		style:top="{oben}%"
		style:width="{breite}%"
		style:height="{hoehe}%"
		{...griff()}
	>
		<!-- Die Linie auf eigenem Element: Der Fokusring des Rahmens bleibt in den Farben der Seite. -->
		<span class="schema-dunkel absolute inset-0 border border-on-surface"></span>
		<div
			class="schema-dunkel h-[72%] w-[72%] rounded-[50%] border border-dashed border-on-surface outline outline-scrim/60"
		></div>
	</div>
	<!-- 48 px Trefferfläche, mittig auf jeder Ecke. Der Winkel ist hell auf einem dunklen Rand wie
	     das Oval: 4 px Linie auf 8 px Schleier, je 4 px über die Ecke hinaus. -->
	{#each ECKEN as [ecke, name, zeiger] (ecke)}
		<span
			role="button"
			tabindex="0"
			aria-label={name}
			aria-keyshortcuts={PFEILTASTEN}
			class="absolute size-12 -translate-x-1/2 -translate-y-1/2 touch-none {zeiger} {DREHUNG[ecke]}"
			style:left="{links + (ecke.endsWith('e') ? breite : 0)}%"
			style:top="{oben + (ecke.startsWith('s') ? hoehe : 0)}%"
			{...griff(ecke)}
		>
			<span class="absolute top-4.5 left-4.5 size-5.5 border-t-8 border-l-8 border-scrim/60"></span>
			<span
				class="schema-dunkel absolute top-5 left-5 size-5 border-t-4 border-l-4 border-on-surface"
			></span>
		</span>
	{/each}
</div>

<div class="flex items-center justify-between gap-4">
	<p class="text-sm text-on-surface-variant">Rahmen verschieben oder an einer Ecke ziehen</p>
	<div class="flex shrink-0 gap-2">
		<Button variant="ghost" onclick={onNeu} disabled={speichert}>Neu aufnehmen</Button>
		<Button onclick={() => onSpeichern(inBildpunkten(rahmen, bild))} disabled={speichert}>
			{#if speichert}
				<Ladekreis size="sm" farbe="aktuell" />
				Wird gespeichert …
			{:else}
				Speichern
			{/if}
		</Button>
	</div>
</div>
