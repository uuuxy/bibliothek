<script>
	import { onMount } from 'svelte';
	import Icon from '../ui/Icon.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import LadeFehler from '../ui/LadeFehler.svelte';
	import LogoRelief from '../ui/LogoRelief.svelte';
	import Suchpille from '../ui/Suchpille.svelte';
	import SuchZustand from '../ui/SuchZustand.svelte';
	import StatusChip from '../ui/StatusChip.svelte';
	import NeueFassung from '../layout/NeueFassung.svelte';
	import Reiter from '../ui/Reiter.svelte';
	import OpacAusleihen from './OpacAusleihen.svelte';
	import OpacNeu from './OpacNeu.svelte';
	import OpacTreffer from './OpacTreffer.svelte';
	import { istSchueleransicht } from './beispielkonto.js';
	import { ABMELDEN_NACH_MS, erzeugeEigenesKonto } from './eigenesKonto.svelte.js';
	import { apiFetch, leseApiFehler } from '../../apiFetch.js';
	import { schule } from '../../stores/schule.svelte.js';
	import { fehlertext } from '../../utils/fehlertext.js';
	import { nachLeerlauf } from '../../utils/leerlauf.js';

	const eigenes = erzeugeEigenesKonto();
	// Zum Vorführen öffnet die Seite gleich „Deine Ausleihen“ des erfundenen Kindes.
	const ansicht = $derived(istSchueleransicht());
	onMount(async () => {
		await schule.lade();
		if (!ansicht) return;
		await eigenes.anmelden('', '');
		eigenes.zeige(true);
	});
	$effect(() => {
		// Beim Vorführen steht niemand angemeldet da, und die Seite bleibt, solange jemand erzählt.
		if (ansicht || !(eigenes.konto || eigenes.offen)) return;
		return nachLeerlauf(ABMELDEN_NACH_MS, eigenes.beende);
	});
	const mitKonto = $derived(ansicht || schule.schuelerkonto);
	const onvormerken = $derived(mitKonto ? eigenes.merkeVor : undefined);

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

<!-- Der Zurück-Knopf holt die verlassene Seite so wieder, wie sie war, samt dem angemeldeten Kind. -->
<svelte:window onpagehide={eigenes.beende} />

<main class="min-h-screen bg-surface flex flex-col relative overflow-x-hidden">
	<LogoRelief />

	<header
		class="bg-surface-container-lowest border-b border-outline-variant px-6 py-4 flex flex-wrap items-center justify-between gap-x-3 gap-y-2 relative z-10"
	>
		<div class="flex items-center gap-3">
			<Icon name="menu_book" />
			<div>
				<!-- Bis die Antwort da ist, hält das geschützte Leerzeichen die Zeile. -->
				<h1 class="text-lg text-on-surface leading-tight">{schule.name || '\u00a0'}</h1>
				<p class="text-sm text-on-surface-variant">Öffentlicher Medienkatalog</p>
			</div>
		</div>
		{#if ansicht}
			<StatusChip text="Beispiel mit erfundenen Daten" />
		{:else if schule.name && !mitKonto}
			<StatusChip icon="verified_user" text="DSGVO-konform · Keine Namen sichtbar" />
		{/if}
	</header>

	{#if mitKonto}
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
			role={mitKonto ? 'tabpanel' : undefined}
			aria-labelledby={mitKonto ? 'tab-suche' : undefined}
			class="flex flex-1 flex-col"
		>
			<!-- Search bar: mittig wie die ganze Seite; die Pille selbst ist höchstens 720 px breit. -->
			<div
				class="w-full max-w-4xl mx-auto px-6 pt-10 pb-6 flex flex-col items-center relative z-10"
			>
				<!-- Der Hinweis nach einem Update steht über dem Inhalt wie in der Anwendung; zwischen
				     Suchfeld und Treffern trennte er die beiden. -->
				{#if !mitKonto}<NeueFassung />{/if}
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
</main>

<!-- Der Ladepunkt sitzt IN der Pille — dieselbe Stelle wie im Kollegiums-Portal. -->
{#snippet nachlaufend()}
	{#if laedt}
		<Ladekreis etikett="Suche läuft" size="sm" />
	{/if}
{/snippet}
