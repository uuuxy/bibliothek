<script module>
	// Was unter einer wählbaren Zeile steht und zu ihr gehört (bestellungen/NotizZeile), reicht wie
	// sie 16 px über die Liste hinaus und rückt ab sm bis zum Text ein: Rand 16, Kästchen in seiner
	// Schicht 40, Bild 40, dazwischen je 16 px. Schmaler nimmt es die ganze Zeile; unter dem Text
	// blieben bei 390 px 182 px, zu wenig für „Bereitstellen & Mail senden“ in einer Zeile.
	export const UNTER_WAEHLBARER_ZEILE = '-mx-4 pr-4 pl-4 sm:pl-32';
</script>

<script>
	/**
	 * @component BuchZeile
	 * Eine Listenzeile, in der zu einem Buch etwas ansteht: die Arbeitslisten des Bestellwesens
	 * (Klassensatz-Reservierungen, Meldungen) und die eigenen im Kollegiums-Portal. Gesucht wird
	 * das Buch, im Regal wie beim Büchertausch; wer es will, steht gleich darunter. Also, nach dem
	 * Material-3-„list item":
	 *  - links das Cover (ZeilenBild), ohne Buch und für ein Gerät ein Symbol im selben Platz,
	 *  - Headline = Titel (body-large 16), dazu ein Chip für die Art,
	 *  - Supporting = Klasse (betont, immer vorn) · Nebentext · Zitat, dazu der Stand als Chip. Der
	 *    Text bricht um: Was eine Lehrkraft meldet, steht sonst nirgends ganz,
	 *  - rechts die Anzahl groß (title-large 22) mit Beschriftung darunter,
	 *  - ganz rechts die Aktion als Snippet; die Liste entscheidet, was dort steht.
	 *
	 * Niedrige Zeilen stehen mittig, hohe oben („Leading element alignment (vertical) when height
	 * is 88dp or taller: Top"): Jeder Teil ist wenigstens so hoch wie das Cover und darin mittig.
	 * Bleiben Bild und Text weniger als 320 px, rutschen Anzahl und Aktion unter sie. Ohne
	 * Container-Abfrage: In einem Container stünde die Großansicht des Covers (position: fixed) in
	 * älteren Browsern an der falschen Stelle.
	 *
	 * @prop {string} titel - das Buch; daraus auch der Name des Covers und sein Platzhalter
	 * @prop {string} [titelId] - der Titel öffnet dann die Buchakte (statistik/TitelZurAkte)
	 * @prop {string} [vorsatz] - steht in der Headline vor dem Titel („Meldung: ")
	 * @prop {string} [klasse]
	 * @prop {{ id: string, name: string }} [leser] - nach der Klasse; der Name öffnet die Leserakte
	 *   (mahnwesen/NameZurAkte)
	 * @prop {string} [neben] - Person · Datum, nach der Klasse
	 * @prop {string} [notiz] - Zitat der Lehrkraft, hinter dem Nebentext
	 * @prop {string} [coverUrl]
	 * @prop {string} [isbn]
	 * @prop {boolean} [ohneBuch] - die Zeile gehört zu keinem Titel des Katalogs
	 * @prop {import('./iconNamen.js').IconName | ''} [symbol] - statt des Covers, für ein Gerät
	 * @prop {{ text: string, ton?: string, tip?: string }} [chip] - Stand, hinter dem Nebentext
	 * @prop {{ text: string, ton?: string }} [art] - Chip an der Headline (Wunsch / Meldung)
	 * @prop {number} [anzahl]
	 * @prop {import('svelte').Snippet} [aktion]
	 * @prop {boolean} [symbolAktion] - die Aktion ist ein einzelner Symbolknopf; er bleibt auch am
	 *   Handy neben dem Text
	 * @prop {{ gewaehlt: boolean, etikett: string, onumschalten: () => void }} [auswahl] - ein
	 *   Kästchen vorn (M3 Lists: „Position controls at the leading or trailing end", vorn wie in den
	 *   Tabellen). Gewählt trägt die ganze Zeile `secondary-container` („The selected state applies
	 *   to the entire list item"); die Zeile reicht dafür 16 px über die Liste hinaus, der Text
	 *   bleibt bündig mit der Überschrift.
	 */
	import Kaestchen from './Kaestchen.svelte';
	import StatusChip from './StatusChip.svelte';
	import ZeilenBild from './ZeilenBild.svelte';
	import TitelZurAkte from '../statistik/TitelZurAkte.svelte';
	import NameZurAkte from '../mahnwesen/NameZurAkte.svelte';

	/** @type {{ titel: string, titelId?: string, leser?: { id: string, name: string }, vorsatz?: string, klasse?: string, neben?: string, notiz?: string, coverUrl?: string, isbn?: string, ohneBuch?: boolean, symbol?: import('./iconNamen.js').IconName | '', chip?: { text: string, ton?: string, tip?: string }, art?: { text: string, ton?: string }, anzahl?: number, aktion?: import('svelte').Snippet, symbolAktion?: boolean, auswahl?: { gewaehlt: boolean, etikett: string, onumschalten: () => void } }} */
	let {
		titel,
		titelId = '',
		leser = undefined,
		vorsatz = '',
		klasse = '',
		neben = '',
		notiz = '',
		coverUrl = '',
		isbn = '',
		ohneBuch = false,
		symbol = '',
		chip = undefined,
		art = undefined,
		anzahl = undefined,
		aktion = undefined,
		symbolAktion = false,
		auswahl = undefined
	} = $props();

	const rest = $derived([neben, notiz ? `„${notiz}“` : ''].filter(Boolean).join(' · '));
</script>

<li
	class="flex flex-wrap items-start gap-x-4 gap-y-2 py-3 {auswahl
		? '-mx-4 px-4'
		: ''} {auswahl?.gewaehlt ? 'bg-secondary-container' : ''}"
>
	<div class="flex min-w-0 grow {symbolAktion ? 'basis-48' : 'basis-80'} items-start gap-4">
		{#if auswahl}
			<div class="flex min-h-14 w-10 shrink-0 items-center justify-center">
				<Kaestchen
					checked={auswahl.gewaehlt}
					onchange={auswahl.onumschalten}
					aria-label={auswahl.etikett}
				/>
			</div>
		{/if}
		<div class="w-10 shrink-0">
			<ZeilenBild {titel} {coverUrl} {isbn} symbol={symbol || (ohneBuch ? 'menu_book' : '')} />
		</div>
		<div class="flex min-h-14 min-w-0 flex-1 flex-col justify-center">
			<p class="flex items-center gap-2 text-body-large-emphasized text-on-surface">
				{#if titelId}
					<TitelZurAkte id={titelId} {titel} rolle="text-body-large-emphasized" />
				{:else}
					<span class="truncate">{vorsatz}{titel}</span>
				{/if}
				{#if art}<StatusChip text={art.text} ton={art.ton ?? 'neutral'} />{/if}
			</p>
			<p class="mt-0.5 flex flex-wrap items-center gap-x-2 gap-y-1 text-sm text-on-surface-variant">
				<!-- Leer stünde der Text im Raster und rückte den Stand um den Abstand ein. -->
				{#if klasse || leser || rest}
					<span class="min-w-0 wrap-break-word">
						{#if klasse}
							<span class="text-body-medium-emphasized text-on-surface">Klasse {klasse}</span>
						{/if}
						{#if leser}{klasse ? '· ' : ''}<NameZurAkte
								id={leser.id}
								name={leser.name}
								etikett="Akte von {leser.name} öffnen"
								rolle=""
							/>{/if}
						{(klasse || leser) && rest ? `· ${rest}` : rest}
					</span>
				{/if}
				{#if chip}<StatusChip
						text={chip.text}
						ton={chip.ton ?? 'neutral'}
						tip={chip.tip ?? ''}
					/>{/if}
			</p>
		</div>
	</div>
	{#if anzahl != null || aktion}
		<div class="ml-auto flex min-h-14 flex-wrap items-center justify-end gap-x-4 gap-y-2">
			{#if anzahl != null}
				<!-- Feste Breite, damit die Zahlen aller Zeilen bündig stehen (tabular-nums). -->
				<div class="w-24 text-right">
					<p class="text-lg font-semibold tabular-nums leading-tight text-on-surface">{anzahl}</p>
					<p class="text-label-small text-on-surface-variant">
						{anzahl === 1 ? 'Exemplar' : 'Exemplare'}
					</p>
				</div>
			{/if}
			{@render aktion?.()}
		</div>
	{/if}
</li>
