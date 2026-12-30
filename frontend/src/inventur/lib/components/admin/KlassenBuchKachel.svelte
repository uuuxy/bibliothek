<!-- @component KlassenBuchKachel — ein Titel im Klassensatz, gebaut wie die Katalog-Kachel
     (BuchKarte): ohne Rahmen, der Bestand als Chip auf dem Cover, Fach und Titel beim Zeigen
     in der Einblendung. Den Titel trägt das Cover, für Hilfstechnik steht er als Überschrift da.
     Die Hinweise der Klasse stehen sichtbar unter dem Cover, wenn es welche gibt: Eine Warnung
     wie „Auflagen in der Klasse" versteckt sich nicht hinter dem Zeigen, das es am Tablet nicht
     gibt. ISBN, Prüfdatum und Stift fehlen: Hier zählt, was die Klasse hat und ob der
     Bestand reicht. -->
<script module>
	import { KACHEL, RASTER_ABSTAND } from '../BuchKarte.svelte';

	/** Das Raster dieser Kacheln in Klassensätzen und Portal, gemessen an der Karte (@container):
	 *  mindestens 176 px je Buch. Passen keine zwei davon, stehen am Handy zwei schmalere
	 *  nebeneinander wie im Medienkatalog (BuchRasterStartseite), unter 260 px Platz eins. */
	export const KLASSEN_RASTER = `grid grid-cols-1 @min-[16.25rem]:grid-cols-2 @min-[23rem]:grid-cols-[repeat(auto-fill,minmax(11rem,1fr))] ${RASTER_ABSTAND}`;

	/** Nur in der schmalen Karte ist die Kachel selbst das Maß: Rand des Platzhalters und Lage des
	 *  Bestands folgen dort der Kachel des Medienkatalogs (@max-[12rem]). */
	const HUELLE = `group @max-[23rem]:@container ${KACHEL}`;
</script>

<script>
	import BuchCover from '../../../../lib/components/ui/BuchCover.svelte';
	import BestandChip from '../BestandChip.svelte';
	import CoverEinblendung from '../CoverEinblendung.svelte';
	import {
		auflagenDerKlasse,
		auflagenAufschluesselung
	} from '../../../../lib/utils/auflagenText.js';

	/**
	 * @type {{
	 *   titel: {
	 *     id: string,
	 *     isbn: string,
	 *     title: string,
	 *     subject: string,
	 *     coverUrl: string,
	 *     verfuegbar?: number,
	 *     gesamt?: number,
	 *     imZulauf?: number,
	 *     quelle?: string,
	 *     leser?: number,
	 *     auflagen?: { id: string, auflage?: string, erscheinungsjahr?: number, kinder: number }[],
	 *     auflagenBestand?: { auflage?: string, erscheinungsjahr?: number, gesamt_bestand: number }[]
	 *   },
	 *   onEdit?: (book: any) => void,
	 *   bearbeitbar?: boolean,
	 *   onwahl?: (book: any) => void,
	 *   gewaehlt?: boolean
	 * }}
	 * bearbeitbar=false: reine Ansicht (Kollegiums-Portal). Ohne den Schalter
	 * wäre jede Kachel dort ein Knopf, hinter dem für die Rolle ein 403 liegt. onwahl macht die
	 * Ansicht zum Knopf, der die Angaben im Seitenblatt zeigt (SchulbuchBlatt); gewaehlt trägt
	 * den Ring der angetippten Kachel.
	 */
	let {
		titel,
		onEdit = undefined,
		bearbeitbar = true,
		onwahl = undefined,
		gewaehlt = false
	} = $props();

	/** Was ein Klick tut: bearbeiten (Klassensätze) oder die Angaben zeigen (Portal). */
	const aktion = $derived(
		bearbeitbar ? () => onEdit?.(titel) : onwahl ? () => onwahl?.(titel) : undefined
	);

	const hinweise = $derived(
		Boolean(titel.auflagenBestand?.length || titel.quelle === 'ausleihe' || titel.auflagen?.length)
	);
</script>

<!-- Zwei Hüllen, ein Inhalt: Die Rolle „button" muss für svelte-check STATISCH am Element
     stehen (a11y_no_noninteractive_tabindex). Der Inhalt liegt einmal im Snippet. -->
{#snippet inhalt()}
	<!-- Zuerst die Überschrift: Der Name der bearbeitbaren Kachel beginnt so mit dem Titel. -->
	<h3 class="sr-only">{titel.title}</h3>
	<!-- Einblendung und Chip liegen auf dem Cover wie in der Katalog-Kachel (BuchKarteCover). -->
	<div class="relative">
		<!-- Beim Zeigen hellt nur das Cover auf, wie im Katalog, und nur, wo ein Klick etwas tut.
		     Die angetippte Kachel trägt einen Ring als outline: Dessen Abstand bleibt durchsichtig,
		     auch im dunklen Design. -->
		<div
			class="rounded-lg {gewaehlt ? 'outline-2 outline-offset-2 outline-primary' : ''} {aktion
				? 'm3-state'
				: ''}"
		>
			<BuchCover
				coverUrl={titel.coverUrl}
				isbn={titel.isbn}
				titel={titel.title}
				fach={titel.subject}
				groesse="kachel"
				dekorativ
			/>
		</div>
		<CoverEinblendung titel={titel.title} fach={titel.subject} nummer={titel.isbn} />
		<div class="absolute inset-x-2 bottom-2 flex @max-[12rem]:inset-x-1 @max-[12rem]:bottom-1">
			<BestandChip gesamt={titel.gesamt} verfuegbar={titel.verfuegbar} imZulauf={titel.imZulauf} />
		</div>
	</div>
	{#if hinweise}
		<div class="flex flex-col gap-0.5 text-sm wrap-break-word">
			{@render hinweiseDerKlasse()}
		</div>
	{/if}
{/snippet}

{#snippet hinweiseDerKlasse()}
	{#if titel.auflagenBestand?.length}
		<!-- Ein Buch in mehreren Auflagen (Portal „Schulbücher"):
			     Die Zahlen darüber sind die Summe; hier steht, woraus sie besteht — wie auf der
			     Kachel des Medienkatalogs. -->
		<span class="text-xs text-on-surface-variant" data-testid="schulbuch-auflagen">
			{auflagenAufschluesselung(titel.auflagenBestand)}
		</span>
	{/if}
	{#if titel.quelle === 'ausleihe'}
		<!-- Live aus den Ausleihen abgeleitet, nicht gespeichert: Mehr als die Hälfte der
			     Klasse hat den Titel. Die Handliste bleibt unangetastet. -->
		<span class="text-xs text-on-surface-variant" data-testid="klassensatz-aus-ausleihen">
			aus Ausleihen · {titel.leser} Leser
		</span>
	{/if}
	{#if titel.auflagen?.length}
		<!-- Gemischte Auflagen: Kinder der Klasse haben eine
			     andere Auflage als die der Kachel — andere Auflagen haben andere Seitenzahlen.
			     Begleittext unter dem Cover, in der Warnrolle wie die Zeile
			     an der Theke; auf der Fläche die Rolle selbst, nicht der Container. -->
		<div class="text-xs text-warning" data-testid="klassensatz-auflagen">
			<p>Auflagen in der Klasse</p>
			<ul>
				{#each auflagenDerKlasse(titel.auflagen, titel.id) as zeile, i (i)}
					<li>{zeile}</li>
				{/each}
			</ul>
		</div>
	{/if}
{/snippet}

{#if aktion}
	<div
		class="cursor-pointer rounded-lg {HUELLE}"
		onclick={aktion}
		aria-pressed={bearbeitbar ? undefined : gewaehlt}
		role="button"
		tabindex="0"
		onkeydown={(e) => {
			if (e.target !== e.currentTarget) return;
			if (e.key === 'Enter' || e.key === ' ') {
				e.preventDefault();
				aktion?.();
			}
		}}
	>
		{@render inhalt()}
		<!-- Der Name des Knopfs kommt aus seinem Inhalt und endet mit dem, was er tut: Ein fremder
		     aria-label verschwiege, was auf der Kachel steht (WCAG 2.5.3, Beschriftung im Namen). -->
		<span class="sr-only">{bearbeitbar ? 'bearbeiten' : 'Angaben zeigen'}</span>
	</div>
{:else}
	<div class={HUELLE}>
		{@render inhalt()}
	</div>
{/if}
