<!-- @component SignaturRegal — die Bücher einer Signatur, wie sie im Regal stehen oder nach einer Spalte. -->
<script>
	import { untrack } from 'svelte';
	import { apiGet } from '../../apiFetch.js';
	import Button from '../ui/Button.svelte';
	import Icon from '../ui/Icon.svelte';
	import { naechsteSortierung } from '../ui/TabelleSortierKopf.svelte';
	import SignaturRegalTabelle from './SignaturRegalTabelle.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import LadeFehler from '../ui/LadeFehler.svelte';
	import { resthoehe } from '../../actions/resthoehe.js';
	import { anzahlText } from '../../utils/format.js';
	import { fehlertext } from '../../utils/fehlertext.js';
	import { signaturMitName } from '../../utils/signaturen.js';
	import { appState } from '../../../inventur/lib/store.svelte.js';

	/**
	 * gruppe: die gewählte Signatur, keine heißt noch keine Wahl. Ohne onbenennen und onloeschen
	 * fehlt der Knopf; gesperrt sind sie, solange gelöscht wird.
	 * @type {{
	 *   gruppe?: import('../../utils/signaturen.js').Signatur,
	 *   gesperrt?: boolean,
	 *   onbenennen?: () => void,
	 *   onloeschen?: () => void
	 * }}
	 */
	let { gruppe, gesperrt = false, onbenennen, onloeschen } = $props();

	let buecher = $state(/** @type {any[]} */ ([]));
	let gekappt = $state(false);
	let laedt = $state(false);
	// Kommen die Bücher nicht, steht der Grund da: „Unter … steht kein Buch" hieße, es gebe keins.
	let ladefehler = $state('');
	// Zählt „Erneut versuchen": Der Abruf hängt am Effekt, und der läuft so noch einmal.
	let versuch = $state(0);
	// Ein neuer Name ist dieselbe Signatur: Er lädt die Bücher nicht neu.
	const signatur = $derived(gruppe?.signatur ?? '');

	// Die Signatur, deren Bücher gerade dastehen.
	let gezeigt = '';

	// Neu laden, sobald eine andere Signatur gewählt wird. Ohne das Zurücksetzen von
	// buecher/gekappt blieben beim Wechsel kurz die Bücher der vorigen stehen. Nach einer neuen
	// Ordnung bleibt die Liste stehen, bis die Antwort da ist: Wiche sie dem Ladekreis, fiele mit
	// der Tastatur der Fokus vom Kopf.
	$effect(() => {
		const gewaehlt = signatur;
		void versuch;
		const { spalte, absteigend } = appState.systematikSortierung;
		if (gezeigt !== gewaehlt) {
			buecher = [];
			gekappt = false;
			gezeigt = '';
		}
		if (!gewaehlt) return;
		let abgebrochen = false;
		laedt = !gezeigt;
		ladefehler = '';
		const ordnung = `&sortierung=${spalte}&richtung=${absteigend ? 'ab' : 'auf'}`;
		apiGet(`/api/signaturen/buecher?signatur=${encodeURIComponent(gewaehlt)}${ordnung}`)
			.then((daten) => {
				if (abgebrochen) return;
				buecher = daten?.buecher ?? [];
				gekappt = daten?.gekappt ?? false;
				gezeigt = gewaehlt;
			})
			.catch((e) => {
				if (abgebrochen) return;
				ladefehler = fehlertext(e);
				gezeigt = '';
			})
			.finally(() => {
				if (!abgebrochen) laedt = false;
			});
		return () => {
			abgebrochen = true;
		};
	});

	let bereich = $state(/** @type {HTMLElement | undefined} */ (undefined));

	// Geordnet wird am Server, die Liste ist gekappt. Die Ordnung steht in appState wie der Rollstand,
	// damit die Liste aus der Buchakte zurück so dasteht; eine neue Ordnung beginnt oben.
	/** @param {string} spalte */
	function onsortiere(spalte) {
		appState.systematikSortierung = naechsteSortierung(appState.systematikSortierung, spalte);
		if (bereich) bereich.scrollTop = 0;
	}

	/** Aus der Buchakte zurück stehen die Bücher, wo sie standen; die einer anderen Signatur beginnen
	 *  oben. untrack: Jedes Rollen schreibt die Stelle und liefe sonst hierher zurück.
	 *  @param {HTMLElement} node */
	function zurStelle(node) {
		const { signatur: von, stand } = untrack(() => appState.systematikStelle);
		if (von === untrack(() => signatur)) node.scrollTop = stand;
	}
</script>

<!-- Der Kopf bleibt stehen, die Bücher darunter rollen. -->
<section class="min-h-48 min-w-0 py-4 lg:pl-6" aria-label="Bücher der Signatur">
	{#if !gruppe}
		<p class="p-6 text-center text-sm text-on-surface-variant">
			Wähle links eine Signatur, um ihre Bücher zu sehen
		</p>
	{:else}
		<div class="flex items-center gap-4 pb-3">
			<h2 class="min-w-0 text-title-medium wrap-anywhere text-on-surface">
				{signaturMitName(gruppe)}
				<span class="text-sm font-normal text-on-surface-variant">
					· {anzahlText(gruppe.titel, 'Titel', 'Titel')}
				</span>
			</h2>
			{#if onbenennen}
				{const tat = $derived(gruppe.name ? 'Umbenennen' : 'Benennen')}
				<Button
					variant="symbol"
					size="sm"
					onclick={onbenennen}
					data-tip={tat}
					aria-label="„{signatur}“ {tat.toLowerCase()}"
				>
					<Icon name="edit" />
				</Button>
			{/if}
			{#if onloeschen}
				<Button
					variant="symbol"
					size="sm"
					loeschen
					onclick={onloeschen}
					disabled={gesperrt}
					data-tip="Löschen"
					aria-label="„{signatur}“ löschen"
				>
					<Icon name="delete" />
				</Button>
			{/if}
		</div>

		{#if laedt}
			<div class="flex justify-center p-6"><Ladekreis etikett="Bücher laden" /></div>
		{:else if ladefehler}
			<LadeFehler titel="Bücher nicht geladen" text={ladefehler} onerneut={() => (versuch += 1)} />
		{:else if buecher.length === 0}
			<p class="text-sm text-on-surface-variant">Noch kein Buch trägt diese Signatur</p>
		{:else}
			{#if gekappt}
				<p class="pb-3 text-sm text-on-surface-variant">
					Die ersten {buecher.length} Titel. Die übrigen findet die Suche unter „Suche & Filter“.
				</p>
			{/if}
			<div
				bind:this={bereich}
				{@attach resthoehe()}
				{@attach zurStelle}
				onscroll={(e) => {
					appState.systematikStelle = { signatur, stand: e.currentTarget.scrollTop };
				}}
				class="overflow-x-auto lg:max-h-(--resthoehe) lg:overflow-y-auto"
			>
				<SignaturRegalTabelle {buecher} sortierung={appState.systematikSortierung} {onsortiere} />
			</div>
		{/if}
	{/if}
</section>
