<!-- @component FachKarte — ein Fach im Portal-Reiter „Schulbücher", baugleich mit der
     Klassensatz-Karte (KlassenKarte): Zeile mit Zähler-Chip und Namen, Klick klappt die
     Bücher als Cover-Raster auf.

     Ein Fach sieht seine Bücher; das ist dieselbe Frage wie bei den Klassensätzen („was hat
     meine Klasse / mein Fach, und stimmt der Bestand?"), also dieselbe Bauform statt einer
     dritten. Die Zeile
     beantwortet „wie viel?" schon eingeklappt; das Raster beantwortet „was genau?" für das
     eine Fach, das man gerade ansieht. Der Druck-Knopf sitzt am Fach, nicht an der Seite:
     Der Fachsprecher exportiert sein Fach, nicht die ganze Schule. -->
<script>
	import Icon from '../ui/Icon.svelte';
	import Button from '../ui/Button.svelte';
	import StatusChip from '../ui/StatusChip.svelte';
	import KlassenBuchKachel from '../../../inventur/lib/components/admin/KlassenBuchKachel.svelte';
	import { RASTER_ABSTAND } from '../../../inventur/lib/components/BuchKarte.svelte';
	import { anzahlText, formatZahl, zulaufSatz } from '../../utils/format.js';

	/**
	 * @type {{
	 *   fach: { fach: string, titel: number, gesamt: number, verliehen: number, imZulauf?: number },
	 *   buecher: any[],
	 *   offen?: boolean,
	 *   exportUrl: string,
	 *   onToggle: () => void,
	 *   onwahl?: (book: any) => void,
	 *   gewaehltId?: string | null
	 * }}
	 */
	let { fach, buecher, offen = false, exportUrl, onToggle, onwahl, gewaehltId = null } = $props();

	const name = $derived(fach.fach || 'Ohne Fach');
	// Ist noch nichts da, aber etwas bestellt, sagt der Zähler das wie die Kacheln (bestandSatz).
	const bestand = $derived(
		!fach.gesamt && fach.imZulauf
			? zulaufSatz(fach.imZulauf)
			: anzahlText(fach.gesamt, 'Exemplar', 'Exemplare')
	);
	const rasterID = $derived(`schulbuecher-${(fach.fach || 'ohne-fach').replace(/\s+/g, '-')}`);
</script>

<div class="@container border-b border-outline-variant last:border-b-0">
	<div class="flex items-start justify-between gap-4 py-3 @lg:items-center">
		<!-- Die ganze Zeile schaltet um, nicht nur das Dreieck: Das Ziel ist so groß wie die
		     Aussage, die es betrifft (wie in KlassenKarte). -->
		<button
			type="button"
			onclick={onToggle}
			aria-expanded={offen}
			aria-controls={rasterID}
			class="flex min-w-0 flex-1 cursor-pointer items-start gap-3 rounded-lg py-1.5 text-left @lg:items-center @lg:py-1"
		>
			<Icon
				name="expand_more"
				class="text-on-surface-variant transition-transform {offen ? '' : '-rotate-90'}"
			/>
			<!-- Ohne Platz für alles in einer Zeile stehen die Zahlen unter dem Namen (M3 Lists:
			     „supporting text below the label text“), Pfeil und „Als PDF“ neben ihm. -->
			<span class="flex min-w-0 flex-1 flex-col gap-1 @lg:flex-row @lg:items-center @lg:gap-3">
				<span class="inline-flex min-w-26 shrink-0">
					<StatusChip ton="tonal" text={bestand} />
				</span>
				<span class="text-base font-medium wrap-break-word text-on-surface @max-lg:order-first">
					{name}
				</span>
				<span class="text-sm tabular-nums text-on-surface-variant">
					{formatZahl(fach.titel)} Titel{fach.verliehen
						? ` · ${formatZahl(fach.verliehen)} verliehen`
						: ''}
				</span>
			</span>
		</button>

		<Button
			href={exportUrl}
			download
			variant="ghost"
			class="shrink-0"
			data-tip="{name}: Bestandsliste als PDF, mit Buchbildern"
		>
			<Icon name="download" />
			Als PDF
		</Button>
	</div>

	{#if offen}
		<!-- Umbrechendes Raster, kein Karussell, wie bei den Klassensätzen: Pfeile auf :hover
		     gibt es am Tablet nicht. Abstand wie im Katalog (RASTER_ABSTAND). -->
		<div
			id={rasterID}
			class="grid grid-cols-[repeat(auto-fill,minmax(11rem,1fr))] {RASTER_ABSTAND} pt-1 pb-6"
			data-testid="schulbuecher-raster"
		>
			{#each buecher as book (book.id)}
				<KlassenBuchKachel
					titel={book}
					bearbeitbar={false}
					{onwahl}
					gewaehlt={book.id === gewaehltId}
				/>
			{/each}
		</div>
	{/if}
</div>
