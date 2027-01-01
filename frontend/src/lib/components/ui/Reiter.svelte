<script>
	/**
	 * @component Reiter — die Reiterleiste der Anwendung (Material 3, Primary Tabs), der eine
	 * Ort für Reiter: Von Hand gebaute Leisten laufen auseinander
	 * (`frontend-hygiene-reiter.test.js`).
	 *
	 * M3 kennt Reiter für drei bis fünf gleichrangige Bereiche. Mehr Bereiche oder
	 * ungleichgewichtige gehören in eine Liste (siehe KategorieListe der Einstellungen).
	 *
	 * `anzahl` ist der Zähler am Reiter: Er sagt vor dem Klick, ob dort etwas wartet. Er wird
	 * von ui/Zaehlerpille gezeichnet, derselben Pille wie in der Seitenleiste, damit dieselbe
	 * Zahl nicht zwei Aussagen macht.
	 *
	 * Zwei M3-Maße, im Browser gemessen und nicht aus dem Klassennamen gelesen:
	 *
	 *   Label: M3 gibt dem Reiter `title-small` (14/20 px, Gewicht 500, Laufweite 0,1 px);
	 *   die Klasse `text-title-small` aus theme-mass.css trägt alle vier Werte.
	 *
	 *   Indikator: primary-navigation-tab hat 3 px und `shape (3px 3px 0 0)`.
	 *
	 * @prop {{ id: string, label: string, anzahl?: number, beschreibung?: string, steuert?: string }[]} reiter
	 *   `steuert` = aria-controls (ids der Inhaltsflächen); der Reiter selbst heißt tab-<id>.
	 * @prop {string} aktiv
	 * @prop {(id: string) => void} onwahl
	 * @prop {string} etikett - Name der Leiste für Screenreader.
	 * @prop {string} [klasse] - zusätzliche Klassen der Leiste (z. B. justify-center).
	 */
	import Zaehlerpille from './Zaehlerpille.svelte';

	/** @type {{ reiter: { id: string, label: string, anzahl?: number, beschreibung?: string, steuert?: string }[], aktiv: string, onwahl: (id: string) => void, etikett: string, klasse?: string }} */
	let { reiter, aktiv, onwahl, etikett, klasse = '' } = $props();
</script>

<!-- no-print: Eine Reiterleiste ist Bedienung. Auf einer Ausweiskarte schöbe sie die Karte
     von der Seite (e2e/ausweis-druckseite.spec.js). -->
<div
	role="tablist"
	aria-label={etikett}
	class="no-print flex gap-6 border-b border-outline-variant overflow-x-auto {klasse}"
>
	{#each reiter as r (r.id)}
		{const gewaehlt = $derived(r.id === aktiv)}
		<button
			type="button"
			role="tab"
			id="tab-{r.id}"
			aria-selected={gewaehlt}
			aria-controls={r.steuert}
			onclick={() => onwahl(r.id)}
			class="relative shrink-0 cursor-pointer pb-3 text-title-small whitespace-nowrap transition-colors {gewaehlt
				? 'text-primary'
				: 'text-on-surface-variant hover:text-on-surface'}"
		>
			{r.label}
			{#if r.anzahl}
				<Zaehlerpille anzahl={r.anzahl} beschreibung={r.beschreibung} klasse="ml-2" />
			{/if}
			{#if gewaehlt}
				<span class="absolute inset-x-0 bottom-0 h-0.75 rounded-t-[3px] bg-primary"></span>
			{/if}
		</button>
	{/each}
</div>
