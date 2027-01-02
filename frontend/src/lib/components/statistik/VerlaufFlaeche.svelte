<!-- @component VerlaufFlaeche — die Zeichenfläche des Monatsverlaufs: Achse, Balkenpaare je Monat,
     die Ausleihen des Vorjahrs als gestrichelte Linie und die Markierung des Monats unter dem
     Zeiger. Rechnet nichts selbst; die Geometrie kommt aus verlaufGeometrie.js. -->
<script>
	import { formatZahl } from '../../utils/format.js';
	import { M, barPath, monatKurz } from './verlaufGeometrie.js';

	/** @type {{
	 *   geo: ReturnType<typeof import('./verlaufGeometrie.js').verlaufGeometrie>,
	 *   breite: number,
	 *   hoehe: number,
	 *   hoverIdx: number,
	 *   farben: { ausleihen: string, rueckgaben: string },
	 *   onmousemove: (e: MouseEvent) => void,
	 *   onmouseleave: () => void
	 * }} */
	let { geo, breite, hoehe, hoverIdx, farben, onmousemove, onmouseleave } = $props();
	const { plotH, baselineY, yTicks, groups } = $derived(geo);
	const vorjahrLinie = $derived(groups.map((g) => `${g.cx},${g.vorjahrY}`).join(' '));
</script>

<svg
	viewBox="0 0 {breite} {hoehe}"
	class="block w-full h-full"
	role="img"
	aria-label="Balkendiagramm: Ausleihen und Rückgaben je Monat über die letzten 12 Monate, die Ausleihen des Vorjahrs als gestrichelte Linie. Details in der folgenden Tabelle."
	{onmousemove}
	{onmouseleave}
>
	{#each yTicks as t, _i (_i)}
		<line
			x1={M.left}
			y1={t.y}
			x2={breite - M.right}
			y2={t.y}
			class="stroke-outline-variant/50"
			stroke-width="1"
		/>
		<text
			x={M.left - 6}
			y={t.y}
			text-anchor="end"
			dominant-baseline="middle"
			class="fill-on-surface-variant"
			style="font-size:11px; font-variant-numeric:tabular-nums"
		>
			{formatZahl(t.val)}
		</text>
	{/each}

	{#each groups as g, _i (_i)}
		{#if hoverIdx === g.i}
			<rect x={g.groupX} y={M.top} width={g.groupW} height={plotH} class="fill-on-surface/8" />
		{/if}
		<path d={barPath(g.barA)} fill={farben.ausleihen} />
		<path d={barPath(g.barR)} fill={farben.rueckgaben} />
		{#if g.mitName}
			<text
				x={g.cx}
				y={baselineY + 16}
				text-anchor="middle"
				class="fill-on-surface-variant"
				style="font-size:11px"
			>
				{monatKurz(g.monat)}
			</text>
		{/if}
	{/each}

	<!-- Das Vorjahr trägt die Farbe der Ausleihen: dieselbe Größe, ein Jahr früher. Die Striche
	     unterscheiden es (Material, Data visualization: „Line styles … such as using dashes"). -->
	<polyline
		points={vorjahrLinie}
		fill="none"
		stroke={farben.ausleihen}
		stroke-width="1.5"
		stroke-dasharray="4 3"
	/>
	{#each groups as g, _i (_i)}
		<circle
			cx={g.cx}
			cy={g.vorjahrY}
			r="2.5"
			class="fill-surface"
			stroke={farben.ausleihen}
			stroke-width="1.5"
		/>
	{/each}

	<line
		x1={M.left}
		y1={baselineY}
		x2={breite - M.right}
		y2={baselineY}
		class="stroke-outline-variant"
		stroke-width="1"
	/>
</svg>
