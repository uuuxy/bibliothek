<!-- @component HilfeFelder — eine Seite oder ein Formular mit nummerierten Stellen: Die Zahl an der
     Zeile und die Zahl im Bild gehören zusammen, wer auf eine zeigt, sieht die andere umrandet. Ein
     Eintrag ohne Stelle im Bild trägt keine Zahl. -->
<script>
	import { bildAdresse } from './hilfeBilder.js';

	/**
	 * @type {{
	 *   karte: {
	 *     bild: { name: string, b: number, h: number },
	 *     stellen: Record<string, { x: number, y: number, b: number, h: number, ecke: string }>
	 *   },
	 *   eintraege: import('./hilfeInhalt.js').Eintrag[]
	 * }}
	 */
	let { karte, eintraege } = $props();

	// Neben der Liste bleiben rund 470 px. Ein breiteres Bild steht über ihr, sonst wäre seine
	// Schrift nicht zu lesen.
	const breit = $derived(karte.bild.b > 640);
	const imBild = $derived(eintraege.filter((e) => karte.stellen[e.name]));

	// Der Rahmen steht 4 px um die Stelle, am Bildrand endet er: Auf dem Maß der Stelle selbst
	// schnitte er in die Schrift eines Reiters oder einer Überschrift.
	/** @param {number} prozent - Abstand der Stelle vom Bildrand */
	const kante = (prozent) => `max(0%, calc(${+prozent.toFixed(2)}% - 4px))`;

	// Wo die Zahl steht: auf der oberen rechten Ecke, mittig darunter oder rechts daneben. An bloßem
	// Text (Reiter, Überschrift) läge sie auf der Ecke über dem letzten Buchstaben.
	/** @type {Record<string, string>} */
	const PLATZ = {
		rechts: 'top-0 right-0 translate-x-1/2 -translate-y-1/2',
		unten: 'top-full left-1/2 -translate-x-1/2',
		daneben: 'top-1/2 left-full ml-1 -translate-y-1/2'
	};

	let gewaehlt = $state('');
	const gezeigt = $derived(gewaehlt || imBild[0]?.name);
</script>

{#snippet zahl(/** @type {number} */ n)}
	<span
		class="flex size-6 shrink-0 items-center justify-center rounded-full bg-primary text-label-medium text-on-primary"
		aria-hidden="true"
	>
		{n + 1}
	</span>
{/snippet}

{#snippet text(/** @type {import('./hilfeInhalt.js').Eintrag} */ e)}
	<span class="flex min-w-0 flex-col">
		<span class="text-body-medium-emphasized">{e.name}</span>
		<span class="text-sm">{e.text}</span>
	</span>
{/snippet}

<div
	class="grid items-start gap-6 {breit ? '' : 'xl:grid-cols-[minmax(18rem,25rem)_minmax(0,1fr)]'}"
>
	<ul class="flex flex-col">
		{#each eintraege as e (e.name)}
			<li>
				{#if imBild.includes(e)}
					<button
						type="button"
						class="flex w-full cursor-pointer items-start gap-3 rounded-2xl px-2 py-2 text-left {gezeigt ===
						e.name
							? 'bg-secondary-container text-on-secondary-container'
							: 'text-on-surface'}"
						onclick={() => (gewaehlt = e.name)}
						onmouseenter={() => (gewaehlt = e.name)}
						onfocus={() => (gewaehlt = e.name)}
					>
						{@render zahl(imBild.indexOf(e))}
						{@render text(e)}
					</button>
				{:else}
					<div class="flex items-start gap-3 px-2 py-2 text-on-surface">
						<span class="size-6 shrink-0"></span>
						{@render text(e)}
					</div>
				{/if}
			</li>
		{/each}
	</ul>

	<figure
		class="relative rounded-xl border border-outline-variant {breit
			? 'order-first'
			: 'xl:sticky xl:top-0'}"
		style:max-width="{karte.bild.b}px"
	>
		<img
			src={bildAdresse(karte.bild.name)}
			alt="So sieht es im Programm aus"
			width={karte.bild.b}
			height={karte.bild.h}
			class="block h-auto w-full rounded-xl"
		/>
		{#each imBild as e, n (e.name)}
			{const stelle = $derived(karte.stellen[e.name])}
			<span
				class="absolute rounded-lg border-2 {gezeigt === e.name
					? 'border-primary'
					: 'border-transparent'}"
				style:left={kante(stelle.x)}
				style:top={kante(stelle.y)}
				style:right={kante(100 - stelle.x - stelle.b)}
				style:bottom={kante(100 - stelle.y - stelle.h)}
			>
				<span class="absolute {PLATZ[stelle.ecke] ?? PLATZ.rechts}">
					{@render zahl(n)}
				</span>
			</span>
		{/each}
	</figure>
</div>
