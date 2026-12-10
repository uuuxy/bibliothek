<script>
	import { strichcodeBildUrl, strichcodeBildOptionenFuerElement } from '../utils/strichcodeBild.js';
	/**
	 * @file CanvasElement.svelte
	 * Ein Element auf dem Reißbrett des Ausweis-Designers: Darstellung je Elementart plus
	 * Auswahl-Ring und Skalier-Griffe, der Teil, der mit jeder Elementart wächst. Die
	 * Drag-/Resize-Mechanik bleibt in CanvasFlaeche.svelte: Die Fensterlistener und ihr
	 * Aufräumen gehören an eine Stelle.
	 */
	import Icon from '../components/ui/Icon.svelte';
	import { ausweisTitel } from '../components/leser/leserArt.js';
	import { NUMMER_FARBE } from './kartenFarben.js';

	/**
	 * @type {{
	 *   el: any, gewaehlt: boolean, leser: any, barcodeType: string,
	 *   onStartDrag: (e: PointerEvent, id: string) => void,
	 *   onStartResize: (e: PointerEvent, id: string, corner: 'nw'|'ne'|'sw'|'se') => void
	 * }}
	 */
	const { el, gewaehlt, leser, barcodeType, onStartDrag, onStartResize } = $props();

	const isBox = $derived(el.type === 'box');
	const isBarcode = $derived(
		el.type === 'barcode' || (typeof el.content === 'string' && el.content.includes('{{barcode}}'))
	);
	const isText = $derived(
		!isBarcode && ['header', 'address', 'name', 'validity', 'dokumenttyp', 'text'].includes(el.type)
	);
	const isImage = $derived(!isBarcode && (el.type === 'image' || el.type === 'logo'));
	const isPhoto = $derived(!isBarcode && el.type === 'photo');
</script>

<div
	role="presentation"
	onpointerdown={(e) => onStartDrag(e, el.id)}
	style="
      position: absolute;
      left: {el.x}mm; top: {el.y}mm;
      width: {el.width}mm; height: {el.height}mm;
      z-index: {el.zIndex};
      cursor: move;
    "
	class="{gewaehlt
		? 'ring-2 ring-primary ring-offset-0'
		: 'hover:ring-1 hover:ring-outline hover:ring-dashed'} rounded-xs"
>
	{#if isBox}
		<!-- Farbfläche: füllt ihre Box exakt (kein object-contain, kein Bild-Chrome) —
		     die SVG-Band-Bilder davor ließen am Kartenrand weiße Streifen stehen. -->
		<div
			class="w-full h-full"
			style="background-color: {el.style?.color ?? '#000000'}; border-radius: {el.style?.radius ??
				0}mm;"
		></div>
	{:else if isText}
		<div
			class="w-full h-full overflow-hidden leading-tight whitespace-pre-wrap"
			style="
          font-size: {el.style?.fontSize ?? 7}pt;
          color: {el.style?.color ?? 'inherit'};
          font-weight: {el.style?.fontWeight ?? 'normal'};
          text-align: {el.style?.textAlign ?? 'left'};
          font-family: {el.style?.fontFamily ?? 'inherit'};
          text-transform: {el.style?.textTransform ?? 'none'};
        "
		>
			{#if el.type === 'name'}
				{leser ? `${leser.vorname} ${leser.nachname}` : 'Max Mustermann'}
			{:else if el.type === 'dokumenttyp'}
				{ausweisTitel(leser?.art)}
			{:else if el.type === 'validity'}
				{`Gültig bis: 31.07.${leser?.ausweis_gueltig_bis ?? '–'}`}
			{:else}
				{el.content}
			{/if}
		</div>
	{:else if isImage}
		<!-- Der gestrichelte Rahmen ist Werkzeug der Leinwand, kein Teil der Karte: Er steht
		     auf den Rollen der Oberfläche. -->
		<div
			class="w-full h-full border border-dashed border-outline-variant bg-surface/50 flex items-center justify-center overflow-hidden rounded-xs"
		>
			{#if el.content}
				<img
					src={el.content}
					class="w-full h-full pointer-events-none {el.stretch ? 'object-fill' : 'object-contain'}"
					alt=""
				/>
			{:else}
				<span class="text-[5px] text-on-surface-variant font-bold pointer-events-none">
					{el.type === 'logo' ? 'LOGO' : 'BILD'}
				</span>
			{/if}
		</div>
	{:else if isPhoto}
		<!-- Das Zeichen wächst mit dem Rahmen: Die Zeichenfläche ist in kleinen Einheiten gebaut und
		     wird als Ganzes vergrößert, eine feste Größe in px passte nur zu einem Maß. -->
		<div
			class="w-full h-full border border-dashed border-outline-variant bg-surface flex flex-col items-center justify-center overflow-hidden rounded-sm text-on-surface-variant [container-type:size]"
		>
			<Icon name="person" class="[--icon-groesse:50cqmin] mb-1 opacity-40 pointer-events-none" />
			<span class="text-[5px] font-medium pointer-events-none">PASSBILD</span>
		</div>
	{:else if isBarcode}
		<div class="w-full h-full flex flex-col items-center justify-center">
			{#if leser}
				<!-- Dieselbe Größenregel wie auf dem Papier (Kartenseite), aus EINER Funktion. -->
				<img
					src={strichcodeBildUrl(
						leser.barcode_id,
						strichcodeBildOptionenFuerElement(el, barcodeType)
					)}
					class="max-w-full max-h-full object-contain pointer-events-none"
					alt="Barcode"
				/>
				<span
					class="font-bold text-[6.5pt] tracking-widest pointer-events-none"
					style="color: {NUMMER_FARBE};"
				>
					{leser.barcode_id}
				</span>
			{:else}
				<div class="text-[5px] text-on-surface-variant font-bold">BARCODE</div>
			{/if}
		</div>
	{/if}

	{#if gewaehlt}
		{@render resizeHandle('nw', 'top-0 left-0 cursor-nw-resize -translate-x-1/2 -translate-y-1/2')}
		{@render resizeHandle('ne', 'top-0 right-0 cursor-ne-resize translate-x-1/2 -translate-y-1/2')}
		{@render resizeHandle(
			'sw',
			'bottom-0 left-0 cursor-sw-resize -translate-x-1/2 translate-y-1/2'
		)}
		{@render resizeHandle(
			'se',
			'bottom-0 right-0 cursor-se-resize translate-x-1/2 translate-y-1/2'
		)}
	{/if}
</div>

{#snippet resizeHandle(/** @type {'nw'|'ne'|'sw'|'se'} */ corner, /** @type {string} */ posClass)}
	<div
		role="presentation"
		onpointerdown={(e) => onStartResize(e, el.id, corner)}
		class="absolute w-3 h-3 bg-surface-container-lowest border-2 border-primary rounded-full z-50 {posClass}"
	></div>
{/snippet}
