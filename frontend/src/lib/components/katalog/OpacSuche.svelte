<script>
	import { onMount } from 'svelte';
	import Icon from '../ui/Icon.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import LadeFehler from '../ui/LadeFehler.svelte';
	import LogoRelief from '../ui/LogoRelief.svelte';
	import Suchpille from '../ui/Suchpille.svelte';
	import SuchZustand from '../ui/SuchZustand.svelte';
	import BuchCover from '../ui/BuchCover.svelte';
	import StatusChip from '../ui/StatusChip.svelte';
	import NeueFassung from '../layout/NeueFassung.svelte';
	import { apiFetch, leseApiFehler } from '../../apiFetch.js';
	import { schule } from '../../stores/schule.svelte.js';
	import { fehlertext } from '../../utils/fehlertext.js';
	import { anzahlText } from '../../utils/format.js';

	onMount(() => void schule.lade());

	let suche = $state('');
	/** @type {any[]} */
	let ergebnisse = $state.raw([]);
	let laedt = $state(false);
	let searched = $state(false);
	// Der Grund, wenn die Suche scheiterte: „Keine Titel gefunden" hieße, der Katalog habe das Buch
	// nicht.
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
		searched = true;
		try {
			// Ohne Anmeldung und Live-Leitung erfährt der Katalog ein Update nur aus dieser Antwort;
			// apiFetch merkt sich den Stand des Servers.
			const res = await apiFetch(`/api/public/opac/suche?q=${encodeURIComponent(q)}`);
			if (!res.ok) throw new Error(await leseApiFehler(res));
			const liste = await res.json();
			if (meine !== lauf) return;
			ergebnisse = liste;
			gesamt = Number(res.headers.get('X-Treffer-Gesamt')) || liste.length;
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
		if (ergebnisse.length === 0) laedt = searched;
		debounce = setTimeout(starteSuche, 400);
	}
</script>

<main class="min-h-screen bg-surface flex flex-col relative overflow-x-hidden">
	<LogoRelief />

	<!-- Header -->
	<header
		class="bg-surface-container-lowest border-b border-outline-variant px-6 py-4 flex items-center justify-between relative z-10"
	>
		<div class="flex items-center gap-3">
			<Icon name="menu_book" />
			<div>
				<!-- Bis die Antwort da ist, hält das geschützte Leerzeichen die Zeile. -->
				<h1 class="text-lg text-on-surface leading-tight">{schule.name || '\u00a0'}</h1>
				<p class="text-sm text-on-surface-variant">Öffentlicher Medienkatalog</p>
			</div>
		</div>
		<StatusChip icon="verified_user" text="DSGVO-konform · Keine Ausleihdaten sichtbar" />
	</header>

	<!-- Search bar: mittig wie die ganze Seite; die Pille selbst ist höchstens 720 px breit. -->
	<div class="w-full max-w-4xl mx-auto px-6 pt-10 pb-6 flex flex-col items-center relative z-10">
		<!-- Der OPAC steht als Katalog-Terminal im Raum, und dieses Feld ist der einzige
		     Zweck der Seite — deshalb Fokus beim Betreten. Ohne ihn tippt der erste
		     Anschlag ins Leere, und beim Barcode-Scanner geht der Scan verloren, ohne dass
		     jemand einen Fehler sieht. -->
		<!-- Der Hinweis nach einem Update steht über dem Inhalt wie in der Anwendung; zwischen
		     Suchfeld und Treffern trennte er die beiden. -->
		<NeueFassung />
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

	<!-- Results / empty states -->
	<div class="flex-1 w-full max-w-4xl mx-auto px-6 pb-10 relative z-10">
		{#if ladefehler}
			<LadeFehler titel="Katalog nicht geladen" text={ladefehler} onerneut={starteSuche} />
		{:else if ergebnisse.length > 0}
			<!-- Ist die Antwort gekappt, nennt die Zeile beide Zahlen: Sonst stünde die Kappung
			     des Servers da wie die Zahl der Bücher. Derselbe Satz wie in „Mein Portal". -->
			<p class="text-sm text-on-surface-variant mb-4">
				{#if gesamt > ergebnisse.length}
					{ergebnisse.length} von {anzahlText(gesamt, 'Treffer', 'Treffern')}. Ein Suchwort grenzt
					ein.
				{:else}
					{ergebnisse.length} Treffer
				{/if}
			</p>
			<!-- Dieselbe Kachel wie im internen Katalog: Das Cover ist die Kachel, 2:3 wie ein
			     Buch, keine Karte, kein Rahmen; so wird es nicht beschnitten. -->
			<div class="grid grid-cols-[repeat(auto-fill,minmax(12rem,1fr))] gap-x-3 gap-y-4">
				{#each ergebnisse as book (book.id)}
					<div class="flex flex-col gap-3 p-3">
						<div class="relative">
							<BuchCover
								coverUrl={book.cover_url}
								isbn={book.isbn}
								titel={book.titel}
								groesse="kachel"
								nurGespeichert
								dekorativ
							/>
							<!-- Nichts im Regal ist grau, nicht rot, wie im Katalog und im Portal (BestandChip). -->
							<div class="absolute top-2 right-2">
								<StatusChip
									text={book.verfuegbar > 0 ? 'Verfügbar' : 'Ausgeliehen'}
									punkt={book.verfuegbar > 0 ? 'erfolg' : 'aus'}
								/>
							</div>
						</div>
						<div class="flex flex-col gap-1 text-sm text-on-surface-variant">
							<h3
								class="line-clamp-2 text-title-medium leading-snug wrap-break-word text-on-surface"
								data-tip={book.titel}
							>
								{book.titel}
							</h3>
							{#if book.autor}
								<p class="line-clamp-1">{book.autor}</p>
							{/if}
							<p>{book.verfuegbar} von {book.gesamt} verfügbar</p>
						</div>
					</div>
				{/each}
			</div>
		{:else if searched && !laedt}
			<SuchZustand
				symbol="search"
				titel="Keine Titel gefunden"
				hinweis="Versuche es mit einem anderen Titel oder Autor"
			/>
		{:else if !searched}
			<SuchZustand
				symbol="menu_book"
				titel="Suche nach einem Buch"
				hinweis="Titel, Autor oder ISBN eingeben"
			/>
		{/if}
	</div>
</main>

<!-- Der Ladepunkt sitzt IN der Pille — dieselbe Stelle wie im Kollegiums-Portal. -->
{#snippet nachlaufend()}
	{#if laedt}
		<Ladekreis etikett="Suche läuft" size="sm" />
	{/if}
{/snippet}
