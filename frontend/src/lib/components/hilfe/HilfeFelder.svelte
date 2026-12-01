<!-- @component HilfeFelder — ein Formular mit nummerierten Feldern: Die Zahl an der Zeile und die Zahl
     im Bild gehören zusammen, wer auf eine zeigt, sieht die andere umrandet. -->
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

	let gezeigt = $state(0);
</script>

{#snippet zahl(/** @type {number} */ n)}
	<span
		class="flex size-6 shrink-0 items-center justify-center rounded-full bg-primary text-label-medium text-on-primary"
		aria-hidden="true"
	>
		{n + 1}
	</span>
{/snippet}

<div class="grid items-start gap-6 xl:grid-cols-[minmax(18rem,25rem)_minmax(0,1fr)]">
	<ul class="flex flex-col">
		{#each eintraege as e, n (e.name)}
			<li>
				<button
					type="button"
					class="flex w-full cursor-pointer items-start gap-3 rounded-2xl px-2 py-2 text-left {gezeigt ===
					n
						? 'bg-secondary-container text-on-secondary-container'
						: 'text-on-surface'}"
					onclick={() => (gezeigt = n)}
					onmouseenter={() => (gezeigt = n)}
					onfocus={() => (gezeigt = n)}
				>
					{@render zahl(n)}
					<span class="flex min-w-0 flex-col">
						<span class="text-body-medium-emphasized">{e.name}</span>
						<span class="text-sm">{e.text}</span>
					</span>
				</button>
			</li>
		{/each}
	</ul>

	<figure class="relative rounded-xl border border-outline-variant xl:sticky xl:top-0">
		<img
			src={bildAdresse(karte.bild.name)}
			alt="Das Formular mit seinen Feldern"
			width={karte.bild.b}
			height={karte.bild.h}
			class="block h-auto w-full rounded-xl"
		/>
		{#each eintraege as e, n (e.name)}
			{@const stelle = karte.stellen[e.name]}
			{#if stelle}
				<span
					class="absolute rounded-lg border-2 {gezeigt === n
						? 'border-primary'
						: 'border-transparent'}"
					style:left="{stelle.x}%"
					style:top="{stelle.y}%"
					style:width="{stelle.b}%"
					style:height="{stelle.h}%"
				>
					<span
						class="absolute {stelle.ecke === 'unten'
							? 'top-full left-1/2 -translate-x-1/2'
							: 'top-0 right-0 translate-x-1/2 -translate-y-1/2'}"
					>
						{@render zahl(n)}
					</span>
				</span>
			{/if}
		{/each}
	</figure>
</div>
