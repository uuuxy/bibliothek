<!-- @component HilfeStrecke — eine Aufgabe zum Durchklicken: Bilder vom Programm, die markierte
     Stelle zeigt, wohin man klickt. Ein Klick auf sie oder auf „Weiter“ führt zum nächsten Bild.

     Bilder statt der echten Maske: Wer hier übt, bucht nichts. -->
<script>
	import Button from '../ui/Button.svelte';
	import Icon from '../ui/Icon.svelte';
	import { bildAdresse } from './hilfeBilder.js';
	import { berechneLage, RAND } from './streckenLage.js';

	/**
	 * @type {{
	 *   strecke: {
	 *     b: number, h: number, bilder: string[], ende: string,
	 *     stellen: Record<string, import('./streckenLage.js').Stelle>,
	 *     staende: any[][]
	 *   },
	 *   schritte: string[]
	 * }}
	 * Ein Stand: [Schritt oder -1 am Ende, Bild, Stelle, Zettel, Seite des Zettels].
	 */
	let { strecke, schritte } = $props();

	let nummer = $state(0);
	let rahmenBreite = $state(0);
	let rahmenHoehe = $state(0);
	let zettelBreite = $state(0);
	let zettelHoehe = $state(0);

	const stand = $derived(strecke.staende[nummer]);
	const amEnde = $derived(stand[0] < 0);
	const stelle = $derived(strecke.stellen[stand[2]]);
	const lage = $derived(
		berechneLage(
			{ breite: rahmenBreite, hoehe: rahmenHoehe },
			strecke,
			stelle,
			{ breite: zettelBreite, hoehe: zettelHoehe },
			stand[4] === 'oben' ? 'oben' : 'unten'
		)
	);

	/** @param {1 | -1} richtung */
	function geh(richtung) {
		nummer = (nummer + richtung + strecke.staende.length) % strecke.staende.length;
	}
</script>

<section class="flex flex-col gap-3" aria-label="Zum Durchklicken">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<p
			class="flex min-w-0 flex-1 basis-60 items-center gap-3 text-base text-on-surface"
			aria-live="polite"
		>
			<span
				class="flex size-8 shrink-0 items-center justify-center rounded-full bg-secondary-container text-label-large text-on-secondary-container"
			>
				{#if amEnde}<Icon name="check" />{:else}{stand[0] + 1}{/if}
			</span>
			<span>{amEnde ? strecke.ende : schritte[stand[0]]}</span>
		</p>
		<div class="flex items-center gap-2">
			<Button
				variant="symbol"
				aria-label="Voriger Schritt"
				data-tip="Voriger Schritt"
				disabled={nummer === 0}
				onclick={() => geh(-1)}
			>
				<Icon name="arrow_back" />
			</Button>
			<Button onclick={() => geh(1)}>{amEnde ? 'Von vorn' : 'Weiter'}</Button>
		</div>
	</div>

	<div
		class="relative overflow-hidden rounded-xl border border-outline-variant"
		style:aspect-ratio="{strecke.b} / {strecke.h}"
		bind:clientWidth={rahmenBreite}
		bind:clientHeight={rahmenHoehe}
	>
		<div
			class="absolute top-0 left-0 transition-[transform,width] duration-300 motion-reduce:transition-none"
			style:width="{lage.breite}px"
			style:aspect-ratio="{strecke.b} / {strecke.h}"
			style:transform="translate({lage.x}px, {lage.y}px)"
		>
			{#each strecke.bilder as name, n (name)}
				<img
					src={bildAdresse(name)}
					alt={n === stand[1] ? 'So sieht es im Programm aus' : ''}
					class="absolute inset-0 h-full w-full max-w-none {n === stand[1] ? '' : 'invisible'}"
				/>
			{/each}
			{#if stelle}
				<button
					type="button"
					class="stelle absolute cursor-pointer {stelle.rund > 28
						? 'rounded-full'
						: stelle.rund > 20
							? 'rounded-3xl'
							: 'rounded-xl'}"
					aria-label={stand[3]}
					style:left="{stelle.x}%"
					style:top="{stelle.y}%"
					style:width="{stelle.b}%"
					style:height="{stelle.h}%"
					onclick={() => geh(1)}
				></button>
			{/if}
		</div>
		{#if lage.zettel}
			<!-- Höchstens so breit wie das Bild, darin bricht er um: Ganz zu lesen geht vor einer Zeile
			     (M3 Tooltips: „Avoid wrapping text to multiple lines“). -->
			<span
				class="zettel pointer-events-none absolute top-0 left-0 rounded-lg bg-primary px-3 py-1.5 text-label-large text-on-primary"
				style:max-width={rahmenBreite > 0 ? `${rahmenBreite - 2 * RAND}px` : undefined}
				data-seite={lage.zettel.seite}
				style:transform="translate({lage.zettel.x}px, {lage.zettel.y}px)"
				style:--spitze="{lage.zettel.spitze}px"
				bind:offsetWidth={zettelBreite}
				bind:offsetHeight={zettelHoehe}
				aria-hidden="true"
			>
				{stand[3]}
			</span>
		{/if}
	</div>
	<p class="text-sm text-on-surface-variant">
		Bilder mit erfundenen Namen. Hier wird nichts gebucht.
	</p>
</section>

<style>
	/* Ring um die Stelle, Schleier über dem Rest (M3, Elevation: scrim 32 %). Beides auf ::before:
	   ::after ist an jedem Knopf die Zustandsschicht (komponenten.css) und in Ruhe unsichtbar. */
	.stelle::before {
		content: '';
		position: absolute;
		inset: -8px;
		border: 4px solid var(--color-primary);
		border-radius: inherit;
		outline: 4000px solid color-mix(in srgb, var(--color-scrim) 32%, transparent);
		pointer-events: none;
	}

	.zettel::before {
		content: '';
		position: absolute;
		left: var(--spitze);
		width: 14px;
		height: 14px;
		background: inherit;
		transform: translateX(-50%) rotate(45deg);
	}

	.zettel[data-seite='unten']::before {
		top: -6px;
	}

	.zettel[data-seite='oben']::before {
		bottom: -6px;
	}
</style>
