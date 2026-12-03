<!-- @component Hilfe — die Bedienungsanleitung im Programm: links die Kapitel in der Reihenfolge der
     Seitenleiste, rechts die Blätter, oben die Suche.

     Sie öffnet gleich das Kapitel der Seite, von der man kommt. Material Design, Help & feedback:
     „Help content should be relevant to the user’s current location in an app“. Gezeigt wird nur,
     was dieser Benutzer darf. -->
<script>
	import { tick, untrack } from 'svelte';
	import { beginntOben } from '../../actions/beginntOben.js';
	import { scrollbereich } from '../../actions/resthoehe.js';
	import { authStore } from '../../stores/authStore.svelte.js';
	import { uiStore } from '../../stores/uiStore.svelte.js';
	import { unteransichtBrauchtBildschirm } from '../../routenTabelle.js';
	import Button from '../ui/Button.svelte';
	import Icon from '../ui/Icon.svelte';
	import SuchZustand from '../ui/SuchZustand.svelte';
	import Suchpille from '../ui/Suchpille.svelte';
	import KategorieListe from '../einstellungen/KategorieListe.svelte';
	import Seitenrahmen from '../layout/Seitenrahmen.svelte';
	import HilfeBlatt from './HilfeBlatt.svelte';
	import HilfeText from './HilfeText.svelte';
	import { kurzfassung, sichtbareKapitel } from './hilfeInhalt.js';
	import { sucheBlaetter } from './hilfeSuche.js';

	const kapitel = $derived(sichtbareKapitel(authStore.currentUser));
	const davor = uiStore.vorigerBildschirm;
	const seiteDavor = unteransichtBrauchtBildschirm[davor] ?? davor;

	let frage = $state('');
	let gewaehlt = $state(seiteDavor);
	let blattId = $state('');
	// Auf schmalen Bildschirmen zeigt die Seite entweder die Kapitel oder das Kapitel. Wer von einer
	// Seite kommt, die ein Kapitel hat, steht gleich darin.
	let detailOffen = $state(untrack(() => kapitel.some((k) => k.id === seiteDavor)));

	const offen = $derived(kapitel.find((k) => k.id === gewaehlt) ?? kapitel[0]);
	const blatt = $derived(offen?.blaetter.find((b) => b.id === blattId));
	const treffer = $derived(sucheBlaetter(kapitel, frage));

	/** @type {HTMLElement | undefined} */
	let ansicht = $state();
	// Wo die Liste des Kapitels stand, als das Blatt aufging; zurück steht sie wieder dort.
	let rollstand = 0;
	const bereich = () => (ansicht ? scrollbereich(ansicht) : null);

	/** @param {string} kapitelId @param {string} [id] */
	function zeige(kapitelId, id = '') {
		rollstand = id && !frage.trim() ? (bereich()?.scrollTop ?? 0) : 0;
		gewaehlt = kapitelId;
		blattId = id;
		frage = '';
		detailOffen = true;
	}

	async function zurueck() {
		blattId = '';
		await tick();
		const b = bereich();
		if (b) b.scrollTop = rollstand;
	}
</script>

{#snippet zeile(
	/** @type {import('./hilfeInhalt.js').Kapitel} */ k,
	/** @type {import('./hilfeInhalt.js').Blatt} */ b,
	/** @type {string} */ darunter
)}
	<li>
		<button
			type="button"
			class="flex w-full cursor-pointer flex-col py-2.5 text-left"
			onclick={() => zeige(k.id, b.id)}
		>
			<span class="text-body-medium-emphasized text-on-surface">{b.titel}</span>
			<span class="line-clamp-2 text-sm text-on-surface-variant">{darunter}</span>
		</button>
	</li>
{/snippet}

<Seitenrahmen>
	<Suchpille
		id="hilfe-suche"
		bind:wert={frage}
		platzhalter="In der Hilfe suchen"
		etikett="In der Hilfe suchen"
		autofokus
	/>

	<div class="flex w-full flex-col gap-8 lg:flex-row lg:gap-12">
		<div class={detailOffen || frage.trim() ? 'hidden lg:block' : 'block'}>
			<KategorieListe
				etikett="Kapitel der Hilfe"
				kategorien={kapitel.map(({ id, titel, icon }) => ({ id, titel, icon }))}
				aktiv={frage.trim() ? '' : (offen?.id ?? '')}
				onwahl={zeige}
			/>
		</div>

		<div
			bind:this={ansicht}
			use:beginntOben={`${gewaehlt} ${blattId}`}
			class="min-w-0 flex-1 {detailOffen || frage.trim() ? 'block' : 'hidden lg:block'}"
		>
			{#if frage.trim()}
				{#if treffer.length === 0}
					<SuchZustand
						symbol="search"
						titel="Nichts gefunden"
						hinweis="Versuch es mit einem anderen oder kürzeren Wort"
					/>
				{:else}
					<ul class="max-w-4xl divide-y divide-outline-variant" aria-label="Treffer">
						{#each treffer as t (t.blatt.id)}
							{@render zeile(t.kapitel, t.blatt, t.blatt.weg.join(' › '))}
						{/each}
					</ul>
				{/if}
			{:else if blatt && offen}
				{#key blatt.id}
					<HilfeBlatt kapitel={offen} {blatt} onzurueck={zurueck} />
				{/key}
			{:else if offen}
				<section class="flex w-full max-w-4xl flex-col gap-3">
					<div class="flex items-center lg:hidden">
						<Button
							variant="symbol"
							class="-ml-1.5"
							aria-label="Alle Kapitel"
							data-tip="Alle Kapitel"
							onclick={() => (detailOffen = false)}
						>
							<Icon name="arrow_back" />
						</Button>
					</div>
					<header class="flex flex-col gap-1">
						<h2 class="text-xl text-on-surface">{offen.titel}</h2>
						<p class="text-sm text-on-surface-variant">{offen.kurz}</p>
					</header>
					<!-- Google, Notices: „Caution: Tells the reader to proceed carefully“, auf Deutsch
					     „Achtung:“; in der Hinweisfläche, die das Programm für Warnungen schon hat. -->
					{#if offen.achtung}
						<div
							class="flex items-start gap-2.5 rounded-xl bg-warning-container px-4 py-3 text-sm text-on-warning-container"
						>
							<Icon name="warning" class="mt-0.5" />
							<p>
								<strong class="text-body-medium-emphasized">Achtung:</strong>
								<HilfeText text={offen.achtung} />
							</p>
						</div>
					{/if}
					<ul class="divide-y divide-outline-variant border-t border-outline-variant">
						{#each offen.blaetter as b (b.id)}{@render zeile(offen, b, kurzfassung(b))}{/each}
					</ul>
				</section>
			{/if}
		</div>
	</div>
</Seitenrahmen>
