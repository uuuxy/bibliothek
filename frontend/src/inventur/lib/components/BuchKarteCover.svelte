<!-- @component BuchKarteCover — das Cover der Katalogkachel mit Titel, Bestand und Standort.

     Text auf einem Bild braucht nach Material 3 eine Unterlage (Cards, Guidelines: „Add a
     translucent scrim or bounding shape beneath the text or icon to help ensure proper
     contrast"). Der Titel liegt deshalb beim Zeigen auf einer Fläche im Surface-Ton, die im
     hellen wie im dunklen Design zum Text passt, und die Chips sind deckend. Ohne Bild trägt
     der Platzhalter von BuchCover Fach, Jahrgang und Titel.

     Mit onwaehlen steht oben rechts das Kästchen (material-components-android, Card:
     checkedIconGravity TOP_END, Abstand 8 dp). M3, Selection: „When selection is secondary,
     checkboxes … are displayed: As a single checkbox for that item on hover. For all items after
     one item is selected“. Läuft die Auswahl, ist das ganze Cover sein Etikett. -->
<script>
	import BuchCover from '../../../lib/components/ui/BuchCover.svelte';
	import StatusChip from '../../../lib/components/ui/StatusChip.svelte';
	import Kaestchen from '../../../lib/components/ui/Kaestchen.svelte';
	import BestandChip from './BestandChip.svelte';
	import CoverEinblendung from './CoverEinblendung.svelte';

	/**
	 * @type {{
	 *   titel: string,
	 *   coverUrl?: string,
	 *   isbn?: string,
	 *   nummerArt?: string,
	 *   fach?: string,
	 *   auflage?: string,
	 *   aufschluesselung?: string,
	 *   gesamt?: number,
	 *   verfuegbar?: number,
	 *   imZulauf?: number,
	 *   signaturen?: string[],
	 *   gewaehlt?: boolean,
	 *   auswahlLaeuft?: boolean,
	 *   onwaehlen?: () => void
	 * }}
	 */
	let {
		titel,
		coverUrl = '',
		isbn = '',
		nummerArt = 'ISBN',
		fach = '',
		auflage = '',
		aufschluesselung = '',
		gesamt,
		verfuegbar,
		imZulauf,
		signaturen = [],
		gewaehlt = false,
		auswahlLaeuft = false,
		onwaehlen = undefined
	} = $props();

	// Der Chip kürzt, was nicht passt (M3 Chips: „Chips should truncate when the full label can't fit
	// on screen“); alle Signaturen nennt die Sprechblase.
	const signaturText = $derived(signaturen.join(' · '));
</script>

<div
	class="group/cover relative"
	data-waehlbar={onwaehlen ? '' : undefined}
	data-auswahl={auswahlLaeuft ? '' : undefined}
>
	<!-- Der Knopf trägt die Semantik (Tastatur, Screenreader) mit dem Titel als Namen, die
	     Überschrift macht die Kacheln für Hilfstechnik einzeln anspringbar. Einen eigenen
	     Handler hat er nicht: Sein Klick steigt zur Kachel auf und öffnet dort die Akte, ein
	     Handler hier navigierte doppelt. Die Zustandsschicht beim Zeigen trägt er selbst: Die
	     Kachel hat keinen Rahmen, den sie füllen könnte. Er liegt über dem Cover, statt es zu
	     umschließen: Fach und Titel des Platzhalters stünden sonst als Text in einem Knopf, der nur
	     den Titel als Namen trägt (WCAG 2.5.3). -->
	<BuchCover {coverUrl} {isbn} {titel} {fach} groesse="kachel" dekorativ />
	<h2 class="absolute inset-0">
		<button type="button" class="block size-full cursor-pointer rounded-lg">
			<span class="sr-only">{titel}</span>
		</button>
	</h2>

	<!-- Die Auflage gehört zum Titel: Zwei Kacheln „Lambacher Schweizer 7" sind zwei verschiedene
	     Bücher, und das sieht man sonst nirgends. -->
	<CoverEinblendung {titel} {fach} zeilen={[auflage, aufschluesselung]} nummer={isbn} {nummerArt} />

	{#if gewaehlt}
		<div
			class="pointer-events-none absolute inset-0 rounded-lg bg-primary/16 ring-2 ring-primary"
		></div>
	{/if}

	<!-- In der schmalen Kachel am Handy steht die Signatur über dem Bestand, wenn beide nicht
	     nebeneinander passen: Sie sagt, wo das Buch steht. -->
	<div
		class="absolute inset-x-2 bottom-2 flex items-center gap-2 @max-[12rem]:inset-x-1 @max-[12rem]:bottom-1 @max-[12rem]:flex-wrap-reverse @max-[12rem]:justify-between @max-[12rem]:gap-1"
	>
		<BestandChip {gesamt} {verfuegbar} {imZulauf} />
		{#if signaturText}
			<span class="ml-auto flex min-w-0 @max-[12rem]:ml-0">
				<StatusChip
					text={signaturText}
					icon="location_on"
					tip="{signaturen.length > 1 ? 'Signaturen' : 'Signatur'} {signaturText}"
					kuerzen
				/>
			</span>
		{/if}
	</div>

	<!-- Unsichtbar nimmt das Kästchen keinen Finger an: Ohne Zeiger wäre es ein Knopf, den man
	     nicht sieht. Der Klick bleibt hier, sonst öffnete die Kachel die Akte gleich mit. -->
	{#if onwaehlen}
		<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
		<!-- svelte-ignore a11y_click_events_have_key_events -->
		<label
			class="absolute top-0 right-0 {auswahlLaeuft
				? 'size-full cursor-pointer'
				: 'pointer-events-none opacity-0 transition-opacity group-hover:pointer-events-auto group-hover:opacity-100 has-focus-visible:opacity-100'}"
			onclick={(e) => e.stopPropagation()}
		>
			<span
				class="absolute top-2 right-2 grid size-8 place-items-center rounded-full bg-surface-container-lowest"
			>
				<Kaestchen checked={gewaehlt} onchange={onwaehlen} aria-label="{titel} auswählen" />
			</span>
		</label>
	{/if}
</div>
