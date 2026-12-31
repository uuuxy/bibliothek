<script>
	/**
	 * @component OpacTreffer — Bücher im öffentlichen Katalog als Kacheln: die Treffer der Suche oder,
	 * unter einer Überschrift, die neu eingetroffenen.
	 *
	 * @prop {any[]} ergebnisse
	 * @prop {number} gesamt - alle Treffer; der Katalog zeigt höchstens 50
	 * @prop {ReturnType<typeof import('./eigenesKonto.svelte.js').erzeugeEigenesKonto>} eigenes
	 * @prop {(buch: any) => void} [onvormerken] - ein angemeldetes Kind lässt sich das Buch
	 *   zurücklegen; ist keins da, wartet es darauf
	 * @prop {string} [ueberschrift] - statt der Zahl der Treffer
	 */
	import BuchCover from '../ui/BuchCover.svelte';
	import Button from '../ui/Button.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import StatusChip from '../ui/StatusChip.svelte';
	import { anzahlText, formatDatum } from '../../utils/format.js';
	import { vormerkungStand } from '../../utils/vormerkungStand.js';

	/** @type {{ ergebnisse: any[], gesamt: number, eigenes: ReturnType<typeof import('./eigenesKonto.svelte.js').erzeugeEigenesKonto>, onvormerken?: (buch: any) => void, ueberschrift?: string }} */
	let { ergebnisse, gesamt, eigenes, onvormerken = undefined, ueberschrift = '' } = $props();

	/** Reserviert: Keins ist verliehen, was da ist, liegt für andere zurück. @param {any} book */
	function standText(book) {
		if (book.verfuegbar > 0) return 'Verfügbar';
		if (book.vorgemerkt) return 'Reserviert';
		// Sind alle Exemplare gesperrt, wartet man auf das Buch vergeblich.
		return book.vormerkbar ? 'Ausgeliehen' : 'Nicht ausleihbar';
	}

	/** @param {string} titelId */
	const vormerkungZu = (titelId) => eigenes.konto?.vormerkungen.find((v) => v.titel_id === titelId);
</script>

<!-- Ist die Antwort gekappt, nennt die Zeile beide Zahlen: Sonst stünde die Kappung
     des Servers da wie die Zahl der Bücher. Derselbe Satz wie in „Mein Portal". -->
{#if ueberschrift}
	<h2 class="mb-4 text-lg text-on-surface">{ueberschrift}</h2>
{:else}
	<p class="text-sm text-on-surface-variant mb-4">
		{#if gesamt > ergebnisse.length}
			{ergebnisse.length} von {anzahlText(gesamt, 'Treffer', 'Treffern')}. Ein Suchwort grenzt ein.
		{:else}
			{ergebnisse.length} Treffer
		{/if}
	</p>
{/if}
<!-- Dieselbe Kachel wie im internen Katalog: Das Cover ist die Kachel, 2:3 wie ein
     Buch, keine Karte, kein Rahmen; so wird es nicht beschnitten. Am Handy stehen zwei
     nebeneinander, und Titel und Autor laufen ganz durch: Gekürztes zeigte dort niemand, denn eine
     Sprechblase gibt es am Finger nicht (M3, Text truncation: „If there's an ellipsis, but no way to
     show the truncated text, it is not accessible“). -->
<div
	class="grid grid-cols-1 gap-x-3 gap-y-4 min-[360px]:grid-cols-2 sm:grid-cols-[repeat(auto-fill,minmax(12rem,1fr))]"
>
	{#each ergebnisse as book (book.id)}
		{const vorgemerkt = $derived(vormerkungZu(book.id))}
		<div class="flex flex-col gap-3 p-2 sm:p-3">
			<div class="relative" data-chip-oben>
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
					<StatusChip text={standText(book)} punkt={book.verfuegbar > 0 ? 'erfolg' : 'aus'} />
				</div>
			</div>
			<div class="flex grow flex-col gap-1 text-sm text-on-surface-variant">
				<h3
					class="text-title-medium leading-snug wrap-break-word text-on-surface sm:line-clamp-2"
					data-tip={book.titel}
				>
					{book.titel}
				</h3>
				{#if book.autor}
					<p class="sm:line-clamp-1">{book.autor}</p>
				{/if}
				{#if book.reihe}
					<p class="sm:line-clamp-1">Reihe: {book.reihe}</p>
				{/if}
				<!-- Der Server nennt die Sprache nur am Buch, das nicht rein deutsch ist. -->
				{#if book.sprache}
					<p class="sm:line-clamp-1">Sprache: {book.sprache}</p>
				{/if}
				<!-- Unten in der Kachel: So steht der Knopf in einer Reihe auf einer Höhe, auch wenn die
				     Angaben darüber verschieden viele Zeilen haben. -->
				<div class="mt-auto flex flex-col gap-1">
					<p>{book.verfuegbar} von {book.gesamt} verfügbar</p>
					<!-- Nur der Tag: Wer das Buch hat, steht nicht da. -->
					{#if book.zurueck_bis}
						<p>Zurück bis {formatDatum(book.zurueck_bis)}</p>
					{/if}
					{#if onvormerken}
						<!-- So hoch wie der Knopf, auch wenn der Chip oder nichts darin steht. -->
						<div class="mt-2 flex min-h-8 items-center">
							{#if vorgemerkt?.status === 'abholbereit'}
								<StatusChip ton="erfolg" text={vormerkungStand(vorgemerkt)} umbrechen />
							{:else if vorgemerkt}
								<StatusChip ton="warten" text="Reserviert" />
							{:else if book.vormerkbar}
								<Button
									variant="tonal"
									size="sm"
									disabled={eigenes.merktVor.has(book.id)}
									onclick={() => onvormerken(book)}
									aria-label="{book.titel} reservieren"
								>
									{#if eigenes.merktVor.has(book.id)}
										<Ladekreis size="sm" farbe="aktuell" />
									{/if}
									Reservieren
								</Button>
							{/if}
						</div>
					{/if}
				</div>
			</div>
		</div>
	{/each}
</div>
