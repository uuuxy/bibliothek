<script>
	/**
	 * @file Eigenschaften.svelte
	 * Eigenschaften des ausgewählten Ausweis-Elements. Was JEDES Element hat, steht
	 * hier: Lage, Größe, Ebene, Sichtbarkeit. Die artspezifischen Teile hängen an
	 * el.type — Schrift in EigenschaftenText, Bild-Upload weiter unten; photo und
	 * barcode bringen ihre Bedienung am Element selbst mit.
	 */
	import { idStore, bringForward, sendBackward, entferne } from './idDesignerStore.svelte.js';
	import EigenschaftenText from './EigenschaftenText.svelte';
	import EigenschaftenLeer from './EigenschaftenLeer.svelte';
	import { elementName } from './elementName.js';
	import ZahlenFeld from './ZahlenFeld.svelte';
	import { KARTE_BREITE_MM, KARTE_HOEHE_MM, mitMass } from './kartenRand.js';
	import Switch from '../components/ui/Switch.svelte';
	import { nimmDatei } from '../utils/dateiwahl.js';
	import { leseKartenBild, passeRahmenAnsBild } from './kartenBild.js';
	import { snackbars } from '../stores/snackbars.svelte.js';
	import { fehlertext } from '../utils/fehlertext.js';
	import Icon from '../components/ui/Icon.svelte';
	import Button from '../components/ui/Button.svelte';

	/** @type {{ gewaehlteKennung: string|null, side: 'front'|'back', gesperrt?: boolean }} */
	const { gewaehlteKennung, side, gesperrt = false } = $props();

	/** Currently selected element object (live reference — mutations are reactive). */
	const el = $derived(
		gewaehlteKennung
			? ((side === 'front' ? idStore.front.elements : idStore.back.elements).find(
					(e) => e.id === gewaehlteKennung
				) ?? null)
			: null
	);

	const isTextType = $derived(
		el && ['header', 'address', 'name', 'validity', 'dokumenttyp', 'text'].includes(el.type)
	);
	const isImageType = $derived(el && (el.type === 'image' || el.type === 'logo'));
	const isBoxType = $derived(el && el.type === 'box');
	// Dynamisch heisst: Der Inhalt kommt aus den Leserdaten, nicht aus dem Eingabefeld.
	// Beim Dokumenttyp ist es die Art — „Schülerausweis" oder „Lehrerausweis".
	const isDynamic = $derived(el && ['name', 'validity', 'dokumenttyp'].includes(el.type));

	const fontFamilies = [
		{ label: 'System', zusatz: 'Standard', value: 'inherit' },
		{ label: 'Inter', value: 'Inter, system-ui, sans-serif' },
		{ label: 'Serif', value: 'Georgia, serif' },
		{ label: 'Monospace', value: 'ui-monospace, monospace' }
	];

	/** @param {Event} e */
	async function ladeBildHoch(e) {
		const file = nimmDatei(e);
		// Das Element von jetzt: Bis die Datei gelesen ist, kann schon ein anderes gewählt sein.
		const element = el;
		if (!file || !element) return;
		try {
			element.content = await leseKartenBild(file);
			passeRahmenAnsBild(element);
		} catch (err) {
			snackbars.addToast(fehlertext(err), 'error');
		}
	}

	function loesche() {
		if (!el) return;
		entferne(side, el.id);
	}
</script>

<div
	class="w-full lg:w-80 bg-surface-container-lowest border border-outline-variant p-5 rounded-xl space-y-5 shrink-0 text-left overflow-y-auto max-h-[80vh]"
>
	{#if !el}
		<EigenschaftenLeer {side} {gesperrt} />
	{:else}
		<div class="flex items-center justify-between">
			<h3 class="text-title-medium text-on-surface">{elementName(el)}</h3>
			{#if !['header', 'address', 'logo', 'photo', 'name', 'validity', 'barcode'].includes(el.id)}
				<Button
					variant="symbol"
					size="sm"
					loeschen
					onclick={loesche}
					data-tip="Element löschen"
					aria-label="Element löschen"
				>
					<Icon name="delete" />
				</Button>
			{/if}
		</div>

		<!-- Visibility -->
		<div class="flex items-center justify-between">
			<label for="designer-element-sichtbar" class="text-sm font-medium text-on-surface-variant">
				Sichtbar
			</label>
			<Switch id="designer-element-sichtbar" bind:checked={el.show} />
		</div>

		<!-- Position & Size -->
		<div class="space-y-2 pt-2 border-t border-outline-variant">
			<span class="text-xs font-medium text-on-surface-variant block">Position &amp; Größe</span>
			<div class="grid grid-cols-2 gap-2">
				<ZahlenFeld
					etikett="X"
					value={el.x}
					min={0}
					max={KARTE_BREITE_MM - el.width}
					step={0.5}
					onInput={(v) => Object.assign(el, mitMass(el, 'x', v))}
				/>
				<ZahlenFeld
					etikett="Y"
					value={el.y}
					min={0}
					max={KARTE_HOEHE_MM - el.height}
					step={0.5}
					onInput={(v) => Object.assign(el, mitMass(el, 'y', v))}
				/>
				<ZahlenFeld
					etikett="Breite"
					value={el.width}
					min={3}
					max={KARTE_BREITE_MM - el.x}
					step={0.5}
					onInput={(v) => Object.assign(el, mitMass(el, 'width', v))}
				/>
				<ZahlenFeld
					etikett="Höhe"
					value={el.height}
					min={2}
					max={KARTE_HOEHE_MM - el.y}
					step={0.5}
					onInput={(v) => Object.assign(el, mitMass(el, 'height', v))}
				/>
			</div>
		</div>

		<!-- Z-Index -->
		<div class="flex items-center gap-2 pt-2 border-t border-outline-variant">
			<span class="text-xs font-medium text-on-surface-variant flex-1">Ebene {el.zIndex}</span>
			{#each [{ zeichen: '▲', richtung: 'vorne', schiebe: bringForward }, { zeichen: '▼', richtung: 'hinten', schiebe: sendBackward }] as k (k.richtung)}
				<button
					onclick={() => k.schiebe(side, el.id)}
					class="icon-btn text-label-small bg-surface-container text-on-surface"
					data-tip="Nach {k.richtung}"
					aria-label="Ebene nach {k.richtung} verschieben"
				>
					{k.zeichen}
				</button>
			{/each}
		</div>

		{#if isTextType && el.style}
			<EigenschaftenText {el} istDynamisch={isDynamic} schriften={fontFamilies} />
		{/if}

		<!-- Farbfläche: Füllfarbe und Eckenradius. Der Farbwähler trägt Label und Höhe von
		     Feld.svelte, damit er neben ZahlenFeld fluchtet. -->
		{#if isBoxType && el.style}
			<div class="space-y-3 pt-2 border-t border-outline-variant">
				<span class="text-xs font-medium text-on-surface-variant block">Fläche</span>
				<div class="grid grid-cols-2 gap-2">
					<div class="row-span-3 grid grid-rows-subgrid gap-y-1.5">
						<span class="text-sm font-medium text-on-surface-variant">Farbe</span>
						<input
							type="color"
							bind:value={el.style.color}
							class="w-full h-9 rounded-xl border border-outline-variant cursor-pointer bg-surface-container-lowest px-1"
						/>
					</div>
					<ZahlenFeld
						etikett="Ecken"
						value={el.style.radius ?? 0}
						min={0}
						max={10}
						step={0.5}
						onInput={(v) => (el.style.radius = v)}
					/>
				</div>
			</div>
		{/if}

		{#if isImageType}
			<div class="space-y-3 pt-2 border-t border-outline-variant">
				<span class="text-xs font-medium text-on-surface-variant block">Bild</span>
				<input
					type="file"
					accept="image/*"
					aria-label="Bild"
					onchange={ladeBildHoch}
					class="w-full text-xs text-on-surface-variant file:mr-2 file:py-1 file:px-2 file:rounded-md file:border-0 file:text-label-small file:bg-surface-container file:text-on-surface hover:file:bg-surface-container-highest cursor-pointer"
				/>
			</div>
		{/if}
	{/if}
</div>
