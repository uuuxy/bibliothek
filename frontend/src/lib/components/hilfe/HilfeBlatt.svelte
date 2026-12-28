<!-- @component HilfeBlatt — eine Aufgabe: wo sie steht, wie sie geht, was man tut, wenn etwas anders
     kommt. Die Reihenfolge ist in jedem Blatt dieselbe, damit man nicht sucht. -->
<script>
	import Button from '../ui/Button.svelte';
	import Icon from '../ui/Icon.svelte';
	import Abschnitt from '../ui/Abschnitt.svelte';
	import { rechteBeschreibungen } from '../benutzer/rechteKategorien.js';
	import { bildAdresse, zeilenbildMasse } from './hilfeBilder.js';
	import HilfeFelder from './HilfeFelder.svelte';
	import HilfeStrecke from './HilfeStrecke.svelte';
	import HilfeText from './HilfeText.svelte';
	import strecken from './strecken.json';
	import felder from './felder.json';

	/**
	 * @type {{
	 *   kapitel: import('./hilfeInhalt.js').Kapitel,
	 *   blatt: import('./hilfeInhalt.js').Blatt,
	 *   onzurueck: () => void
	 * }}
	 */
	let { kapitel, blatt, onzurueck } = $props();

	const strecke = $derived(/** @type {Record<string, any>} */ (strecken)[blatt.klick]);
	const karte = $derived(/** @type {Record<string, any>} */ (felder)[blatt.karte]);
	const tun = $derived(blatt.eintraege.filter((e) => e.art === 'tun'));
	const eintragen = $derived(blatt.eintraege.filter((e) => e.art === 'feld'));
	const fragen = $derived(blatt.hinweise.filter((h) => h.name));
	const gutZuWissen = $derived(blatt.hinweise.filter((h) => !h.name));

	const namen = new Map(rechteBeschreibungen.flatMap((g) => g.items.map((i) => [i.key, i.label])));
	const noetig = $derived(
		blatt.recht
			.split('+')
			.map((teil) =>
				teil
					.split('|')
					.map((r) => `„${namen.get(r)}“`)
					.join(' oder ')
			)
			.join(' und ')
	);
</script>

{#snippet zeile(/** @type {{ name?: string, text: string, bild?: string }} */ e)}
	<li class="flex flex-col gap-1 py-3">
		{#if e.name}<span class="text-body-medium-emphasized text-on-surface">{e.name}</span>{/if}
		<span class="text-sm text-on-surface"><HilfeText text={e.text} /></span>
		{#if e.bild}
			<img
				src={bildAdresse(e.bild)}
				alt="So sieht es aus"
				{...zeilenbildMasse(e.bild)}
				class="mt-1 h-auto max-w-full rounded-lg border border-outline-variant"
				loading="lazy"
			/>
		{/if}
	</li>
{/snippet}

{#snippet liste(/** @type {string} */ titel, /** @type {any[]} */ eintraege)}
	{#if eintraege.length > 0}
		<section>
			<Abschnitt {titel} class="mb-1!" />
			<ul class="divide-y divide-outline-variant">
				{#each eintraege as e (e.name ?? e.text)}{@render zeile(e)}{/each}
			</ul>
		</section>
	{/if}
{/snippet}

<article class="flex w-full max-w-4xl flex-col gap-8">
	<header class="flex flex-col gap-3">
		<div class="flex items-center gap-2">
			<Button
				variant="symbol"
				class="-ml-1.5"
				aria-label="Kapitel {kapitel.titel}"
				data-tip="Kapitel {kapitel.titel}"
				onclick={onzurueck}
			>
				<Icon name="arrow_back" />
			</Button>
			<h2 class="text-xl text-on-surface">{blatt.titel}</h2>
		</div>
		<dl class="grid grid-cols-[auto_minmax(0,1fr)] gap-x-4 gap-y-1 text-sm">
			<dt class="text-on-surface-variant">Wo?</dt>
			<dd class="flex flex-wrap items-center text-on-surface">
				{#each blatt.weg as ort, n (n)}
					{#if n > 0}<Icon name="chevron_right" />{/if}<span>{ort}</span>
				{/each}
			</dd>
			{#if blatt.recht !== '-'}
				<dt class="text-on-surface-variant">Wer darf das?</dt>
				<dd class="text-on-surface">Wer das Recht {noetig} hat</dd>
			{/if}
		</dl>
		{#if blatt.satz}<p class="text-sm text-on-surface">{blatt.satz}</p>{/if}
	</header>

	{#if strecke}
		<HilfeStrecke {strecke} schritte={strecke.schritte ?? blatt.schritte} />
	{/if}

	{#if blatt.schritte.length > 0}
		<section>
			<Abschnitt titel="Schritt für Schritt" class="mb-2!" />
			<ol class="flex list-decimal flex-col gap-2 pl-6 text-sm text-on-surface">
				{#each blatt.schritte as schritt, n (n)}<li>{schritt}</li>{/each}
			</ol>
		</section>
	{/if}

	{#if karte}
		<section>
			<Abschnitt
				titel={blatt.kopf ||
					(eintragen.length > 0 ? 'Was du hier einstellen kannst' : 'Was du hier tun kannst')}
			/>
			<HilfeFelder {karte} eintraege={[...eintragen, ...tun]} />
		</section>
	{:else}
		{@render liste(blatt.kopf || 'Was du hier tun kannst', tun)}
		{@render liste('Was du hier eintragen kannst', eintragen)}
	{/if}
	{@render liste('Was mache ich, wenn …', fragen)}
	{@render liste('Gut zu wissen', gutZuWissen)}
</article>
