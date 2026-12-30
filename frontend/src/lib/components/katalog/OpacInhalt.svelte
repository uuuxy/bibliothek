<script>
	/**
	 * @component OpacInhalt — was der Katalog zeigt: die Suche mit den neu eingetroffenen Büchern und,
	 * für ein angemeldetes Kind, „Deine Ausleihen“. Mit dem Abmelden verschwindet das Bauteil samt
	 * Suchwort und Treffern; der Nächste am Rechner beginnt von vorn.
	 */
	import { onDestroy } from 'svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import LadeFehler from '../ui/LadeFehler.svelte';
	import Suchpille from '../ui/Suchpille.svelte';
	import SuchZustand from '../ui/SuchZustand.svelte';
	import NeueFassung from '../layout/NeueFassung.svelte';
	import Reiter from '../ui/Reiter.svelte';
	import OpacAusleihen from './OpacAusleihen.svelte';
	import OpacNeu from './OpacNeu.svelte';
	import OpacTreffer from './OpacTreffer.svelte';
	import { apiFetch, leseApiFehler } from '../../apiFetch.js';
	import { fehlertext } from '../../utils/fehlertext.js';

	/** @type {{ eigenes: ReturnType<typeof import('./eigenesKonto.svelte.js').erzeugeEigenesKonto> }} */
	let { eigenes } = $props();
	const angemeldet = $derived(eigenes.konto !== null);
	const onvormerken = $derived(angemeldet ? eigenes.merkeVor : undefined);

	let suche = $state('');
	/** @type {any[]} */
	let ergebnisse = $state.raw([]);
	let laedt = $state(false);
	/** Ob der Server auf eine Suche geantwortet hat; bis dahin bleiben die neuen Bücher stehen. */
	let searched = $state(false);
	/** @type {any[] | null} */
	let neue = $state.raw(null);
	// Der Grund, wenn die Suche scheiterte: „Keine Titel gefunden" wäre eine falsche Auskunft.
	let ladefehler = $state('');
	/** Alle Treffer der Suche — der Katalog zeigt höchstens 50 (Kopf X-Treffer-Gesamt, internal/api/portal/opac.go). */
	let gesamt = $state(0);
	/** @type {ReturnType<typeof setTimeout> | undefined} */
	let debounce;
	onDestroy(() => clearTimeout(debounce));

	// Jede Suche zählt lauf hoch; eine Antwort, die nach einer neueren eintrifft, verwirft sich.
	// Sonst überschriebe die langsame Suche nach „Ma" die Treffer für „Mathematik 7".
	let lauf = 0;

	async function starteSuche() {
		const meine = ++lauf;
		const q = suche.trim();
		ladefehler = '';
		if (!q) {
			ergebnisse = [];
			searched = false;
			laedt = false;
			return;
		}
		laedt = true;
		try {
			// Ohne Anmeldung und Live-Leitung erfährt der Katalog ein Update nur aus dieser Antwort;
			// apiFetch merkt sich den Stand des Servers.
			const res = await apiFetch(`/api/public/opac/suche?q=${encodeURIComponent(q)}`);
			if (!res.ok) throw new Error(await leseApiFehler(res));
			const liste = await res.json();
			if (meine !== lauf) return;
			ergebnisse = liste;
			gesamt = Number(res.headers.get('X-Treffer-Gesamt')) || liste.length;
			searched = true;
		} catch (e) {
			if (meine !== lauf) return;
			ergebnisse = [];
			ladefehler = fehlertext(e);
		} finally {
			if (meine === lauf) laedt = false;
		}
	}

	function onInput() {
		clearTimeout(debounce);
		// Ein geleertes Feld wartet nicht: Die Treffer gehen gleich, auch die noch unterwegs sind.
		if (!suche.trim()) {
			starteSuche();
			return;
		}
		// „Keine Titel gefunden“ gilt der Suche davor, nach der neuen Eingabe ist noch nicht gefragt.
		if (ergebnisse.length === 0) laedt ||= searched;
		debounce = setTimeout(starteSuche, 400);
	}
</script>

{#if angemeldet}
	<div class="w-full max-w-4xl mx-auto px-6 pt-6 relative z-10">
		<NeueFassung />
		<Reiter
			etikett="Katalog-Bereiche"
			reiter={[
				{ id: 'suche', label: 'Bücher suchen', steuert: 'panel-suche' },
				{ id: 'ausleihen', label: 'Deine Ausleihen', steuert: 'panel-ausleihen' }
			]}
			aktiv={eigenes.offen ? 'ausleihen' : 'suche'}
			onwahl={(id) => eigenes.zeige(id === 'ausleihen')}
		/>
	</div>
{/if}

{#if eigenes.offen}
	<div
		id="panel-ausleihen"
		role="tabpanel"
		aria-labelledby="tab-ausleihen"
		class="w-full max-w-4xl mx-auto px-6 pt-6 pb-10 relative z-10"
	>
		<OpacAusleihen {eigenes} />
	</div>
{:else}
	<div
		id="panel-suche"
		role={angemeldet ? 'tabpanel' : undefined}
		aria-labelledby={angemeldet ? 'tab-suche' : undefined}
		class="flex flex-1 flex-col"
	>
		<!-- Search bar: mittig wie die ganze Seite; die Pille selbst ist höchstens 720 px breit. -->
		<div class="w-full max-w-4xl mx-auto px-6 pt-10 pb-6 flex flex-col items-center relative z-10">
			<!-- Der Hinweis nach einem Update steht über dem Inhalt wie in der Anwendung; zwischen
			     Suchfeld und Treffern trennte er die beiden. -->
			{#if !angemeldet}<NeueFassung />{/if}
			<!-- Der Katalog steht als Terminal im Raum: Ohne Fokus beim Betreten tippt der erste
			     Anschlag ins Leere, und ein Scan geht verloren, ohne dass es jemand sieht. -->
			<Suchpille
				id="opac-suchfeld"
				bind:wert={suche}
				oninput={onInput}
				platzhalter="Titel, Autor oder ISBN eingeben …"
				etikett="Im Medienkatalog suchen"
				autofokus
				{nachlaufend}
			/>
		</div>

		<div class="flex-1 w-full max-w-4xl mx-auto px-6 pb-10 relative z-10">
			{#if ladefehler}
				<LadeFehler titel="Katalog nicht geladen" text={ladefehler} onerneut={starteSuche} />
			{:else if ergebnisse.length > 0}
				<OpacTreffer {ergebnisse} {gesamt} {eigenes} {onvormerken} />
			{:else if searched && !laedt}
				<SuchZustand
					symbol="search"
					titel="Keine Titel gefunden"
					hinweis="Versuche es mit einem anderen Titel oder Autor"
				/>
			{:else if !searched}
				<OpacNeu bind:neue {eigenes} {onvormerken} />
			{/if}
		</div>
	</div>
{/if}

<!-- Der Ladepunkt sitzt IN der Pille — dieselbe Stelle wie im Kollegiums-Portal. -->
{#snippet nachlaufend()}
	{#if laedt}
		<Ladekreis etikett="Suche läuft" size="sm" />
	{/if}
{/snippet}
