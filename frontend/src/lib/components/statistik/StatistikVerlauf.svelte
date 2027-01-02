<!-- @component StatistikVerlauf — Ausleihen und Rückgaben der letzten 12 Monate als Inline-SVG
     auf einer gemeinsamen Y-Achse (eine Einheit), die Ausleihen desselben Monats ein Jahr davor
     als gestrichelte Linie, mit Legende, Tooltip je Monat und einer versteckten Tabelle für
     Screenreader. Keine Personendaten. -->
<script>
	import LadeFehler from '../ui/LadeFehler.svelte';
	import VerlaufFlaeche from './VerlaufFlaeche.svelte';
	import { formatZahl } from '../../utils/format.js';
	import { M, einblendungLinks, jahr, monatKurz, verlaufGeometrie } from './verlaufGeometrie.js';

	/** @typedef {import('./verlaufGeometrie.js').TrendPunkt} TrendPunkt */
	/** nichtGelesen: Der Server konnte den Verlauf nicht lesen; `daten` ist dann leer, aber kein
	 *  Jahr ohne Ausleihen. @type {{ daten?: TrendPunkt[], nichtGelesen?: boolean }} */
	let { daten = [], nichtGelesen = false } = $props();

	// Zwei feste Reihenfarben, auf Unterscheidbarkeit bei Farbfehlsichtigkeit geprüft; die
	// Rollen der Oberfläche führen kein solches Paar.
	const FARBE_AUSLEIHEN = '#2a78d6';
	const FARBE_RUECKGABEN = '#eb6834';

	// Die viewBox ist die gemessene Containergröße, 1 Einheit = 1 CSS-Pixel: Der Chart füllt die
	// feste Höhe seiner Card unverzerrt, und die Achsen bleiben lesbar. Mit fester viewBox von 1440
	// schrumpfte 11-px-Schrift in einem 690 px breiten Container auf rund 5 px.
	let boxW = $state(0);
	let boxH = $state(0);
	// Fallback bis zur ersten Messung — verhindert Division durch 0 (NaN-Pfade).
	const VBW = $derived(boxW || 640);
	const VBH = $derived(boxH || 220);

	const geo = $derived(verlaufGeometrie(daten, VBW, VBH));
	const hatDaten = $derived(
		daten.some((d) => d.ausleihen > 0 || d.rueckgaben > 0 || d.ausleihen_vorjahr > 0)
	);
	const differenz = new Intl.NumberFormat('de-DE', { signDisplay: 'exceptZero' });

	let hoverIdx = $state(-1);
	const hovered = $derived(hoverIdx >= 0 ? geo.groups[hoverIdx] : null);
	let einblendungBreite = $state(0);

	// Ein einziger Handler am SVG (statt Treffer-Rechtecke je Monat): rechnet aus der
	// Zeigerposition den Monatsindex. Die volle Datenlage liegt zusätzlich in der
	// sr-only-Tabelle unten — der Hover ist reine Maus-Ergänzung.
	function onMove(/** @type {MouseEvent} */ e) {
		const el = /** @type {SVGSVGElement} */ (e.currentTarget);
		const rect = el.getBoundingClientRect();
		const vbX = ((e.clientX - rect.left) / rect.width) * VBW;
		const n = daten.length || 1;
		const idx = Math.floor((vbX - M.left) / (geo.plotW / n));
		hoverIdx = idx >= 0 && idx < n ? idx : -1;
	}
</script>

<!-- Die gestrichelte Linie als Zeichen in Legende und Tooltip: Striche von 3 px mit 2 px Abstand. -->
{#snippet strich(/** @type {string} */ breite)}
	<span
		aria-hidden="true"
		class="{breite} h-0.5 shrink-0"
		style="background: repeating-linear-gradient(90deg, {FARBE_AUSLEIHEN} 0 3px, transparent 3px 5px)"
	></span>
{/snippet}

<!-- h-full + flex: Der Chart füllt die feste Höhe seiner Card, statt sie zu bestimmen. -->
<div class="w-full h-full flex flex-col">
	<!-- Kopf: Titel + Legende (Legende immer vorhanden → Identität nie farb-only) -->
	<div class="flex flex-wrap items-baseline justify-between gap-2 mb-1">
		<h3 class="text-title-medium text-on-surface-variant">Aktivität pro Monat</h3>
		<div class="flex flex-wrap items-center gap-x-4 gap-y-1 text-body-small-emphasized">
			<span class="flex items-center gap-1.5 text-on-surface-variant">
				<span class="w-2.5 h-2.5 rounded-sm" style="background:{FARBE_AUSLEIHEN}"></span>Ausleihen
			</span>
			<span class="flex items-center gap-1.5 text-on-surface-variant">
				<span class="w-2.5 h-2.5 rounded-sm" style="background:{FARBE_RUECKGABEN}"></span>Rückgaben
			</span>
			<span class="flex items-center gap-1.5 text-on-surface-variant">
				{@render strich('w-4')}Ausleihen im Vorjahr
			</span>
		</div>
	</div>
	<p class="text-xs text-on-surface-variant">Letzte 12 Monate · nach Ausleih- bzw. Rückgabedatum</p>

	{#if nichtGelesen}
		<div class="mt-2 flex-1 flex items-center justify-center">
			<LadeFehler knapp titel="Aktivität nicht geladen" />
		</div>
	{:else if !hatDaten}
		<div
			class="mt-2 flex-1 flex flex-col items-center justify-center text-center text-xs text-on-surface-variant font-medium"
		>
			Noch keine Ausleih-Aktivität im letzten Jahr
		</div>
	{:else}
		<div class="relative mt-2 flex-1 min-h-0" bind:clientWidth={boxW} bind:clientHeight={boxH}>
			<VerlaufFlaeche
				{geo}
				breite={VBW}
				hoehe={VBH}
				{hoverIdx}
				farben={{ ausleihen: FARBE_AUSLEIHEN, rueckgaben: FARBE_RUECKGABEN }}
				onmousemove={onMove}
				onmouseleave={() => (hoverIdx = -1)}
			/>

			{#if hovered}
				<div
					class="pointer-events-none absolute z-10 -top-1 rounded-lg bg-inverse-surface text-inverse-on-surface px-3 py-2 text-xs whitespace-nowrap"
					style="left:{einblendungLinks(hovered.cx, einblendungBreite, VBW)}px"
					bind:offsetWidth={einblendungBreite}
				>
					<div class="mb-1 text-body-small-emphasized">
						{monatKurz(hovered.monat)}
						{jahr(hovered.monat)}
					</div>
					<div class="flex items-center gap-1.5">
						<span class="w-2 h-2 rounded-sm" style="background:{FARBE_AUSLEIHEN}"></span>
						Ausleihen:
						<span class="tabular-nums text-body-small-emphasized">
							{formatZahl(hovered.ausleihen)}
						</span>
					</div>
					<div class="flex items-center gap-1.5">
						<span class="w-2 h-2 rounded-sm" style="background:{FARBE_RUECKGABEN}"></span>
						Rückgaben:
						<span class="tabular-nums text-body-small-emphasized">
							{formatZahl(hovered.rueckgaben)}
						</span>
					</div>
					<div class="flex items-center gap-1.5">
						{@render strich('w-2')}
						Ausleihen im Vorjahr:
						<span class="tabular-nums text-body-small-emphasized">
							{formatZahl(hovered.ausleihen_vorjahr)}
						</span>
					</div>
				</div>
			{/if}
		</div>

		<!-- Barrierefreier Table-View (visuell versteckt): identisch zu den Balken. Im eigenen Kasten:
		     Eine Tabelle wird nie schmaler als ihr Text, auch versteckt machte sie die Seite zu breit. -->
		<div class="sr-only">
			<table>
				<caption>
					Ausleihen und Rückgaben je Monat, letzte 12 Monate, mit den Ausleihen des Vorjahrs
				</caption>
				<thead>
					<tr>
						<th>Monat</th>
						<th>Ausleihen</th>
						<th>Rückgaben</th>
						<th>Ausleihen im Vorjahr</th>
						<th>Differenz</th>
					</tr>
				</thead>
				<tbody>
					{#each daten as d, _i (_i)}
						<tr>
							<td>{monatKurz(d.monat)} {jahr(d.monat)}</td>
							<td>{formatZahl(d.ausleihen)}</td>
							<td>{formatZahl(d.rueckgaben)}</td>
							<td>{formatZahl(d.ausleihen_vorjahr)}</td>
							<td>{differenz.format(d.ausleihen - d.ausleihen_vorjahr)}</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	{/if}
</div>
