<script>
	import Suchfeld from '../ui/Suchfeld.svelte';
	import { nimmScansAn } from '../omnibox/scanOhneFokus.js';
	import { lehneScanAb } from '../../utils/scanSchutz.js';
	import { scanUebernehmen } from './scanTreffer.js';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import { apiPost } from '../../apiFetch.js';
	import { snackbars } from '../../stores/snackbars.svelte.js';
	import { bestellStore } from '../../stores/bestellStore.svelte.js';
	import TrefferPruefung from './TrefferPruefung.svelte';
	import BuchCover from '../ui/BuchCover.svelte';
	import { fensterAusAntwort } from './ausIsbn.js';

	/** @type {any} */
	let gewaehlterTitel = $state(null);
	let resolvingDnb = $state(false);

	let katalogTreffer = $derived(bestellStore.searchResults.filter((r) => r.source === 'local'));
	let dnbTreffer = $derived(bestellStore.searchResults.filter((r) => r.source === 'dnb'));

	// Das Anlegen fragt die DNB und dauert Sekunden. Es öffnet sich das Fenster der letzten Wahl, und
	// eine Suche, die inzwischen im Feld steht, bleibt.
	let wahlNr = 0;

	/** @param {any} book */
	async function waehleTitel(book) {
		const meine = ++wahlNr;
		const suche = bestellStore.searchQuery;
		resolvingDnb = book.source === 'dnb';
		if (!resolvingDnb) return stelleTitelBereit(book, suche);
		try {
			// Die Tür nimmt den Titel aus dem Katalog oder legt ihn aus der DNB an (ausIsbn.js).
			const katalogTitel = await apiPost('/api/buecher/aus-isbn', { isbn: book.isbn });
			if (katalogTitel && katalogTitel.titel_id) {
				if (meine === wahlNr) stelleTitelBereit(fensterAusAntwort(katalogTitel, book), suche);
			} else {
				snackbars.addToast('Fehler beim Anlegen des DNB-Buchs', 'error');
			}
		} catch {
			/* apiPost meldet jeden Fehler selbst, mit dem Grund */
		} finally {
			if (meine === wahlNr) resolvingDnb = false;
		}
	}

	/** @param {any} book @param {string} suche aus der die Wahl kam */
	function stelleTitelBereit(book, suche) {
		gewaehlterTitel = book;
		if (bestellStore.searchQuery === suche) bestellStore.resetSearch();
	}

	// Hier scannt man Buch um Buch: Die Nummer gilt der Suche, auch wenn der Fokus noch auf „+“ im
	// Warenkorb steht oder der Cursor in der Menge. Solange die Karte offen ist, zählt kein weiterer
	// Scan: Ihr Buch wäre fort, und im Warenkorb stünde es nicht.
	/** @param {string} nummer */
	function nimmScan(nummer) {
		if (gewaehlterTitel || resolvingDnb) {
			// Die Kamera schreibt ihre Nummer ins Feld, bevor sie fragt.
			if (bestellStore.searchQuery === nummer) bestellStore.resetSearch();
			lehneScanAb('Der Scan zählt nicht: Erst „In den Warenkorb“ oder „Abbrechen“ wählen');
			return;
		}
		document.getElementById('book')?.focus(); // holt das Feld ins Bild
		void scanUebernehmen(nummer, bestellStore, waehleTitel);
	}
	$effect(() => nimmScansAn(nimmScan));
</script>

<!-- Der Lieferant steht in der Zusammenfassung, neben dem Knopf, der an ihn bestellt. -->
<div class="max-w-maske">
	<div class="space-y-1.5 relative">
		<label for="book" class="block text-sm font-medium text-on-surface-variant">
			Titel suchen &amp; hinzufügen
		</label>
		<Suchfeld
			kamera
			onscan={nimmScan}
			autofokus
			id="book"
			bind:wert={bestellStore.searchQuery}
			oninput={() => bestellStore.handleSearchInput()}
			platzhalter="Titel, Autor oder ISBN …"
			etikett="Titel suchen & hinzufügen"
		/>
		{#if bestellStore.showDropdown}
			<!-- M3 Lists: Titel in on-surface, Autor und ISBN sowie die Angabe rechts („trailing
			     text") in on-surface-variant, keine Trennlinien zwischen den Zeilen. Das Cover
			     kommt aus ui/BuchCover — mit dessen Platzhalter, wenn keine Quelle ein Bild hat.
			     Die Rückmeldung beim Zeigen gibt der State-Layer der Knöpfe. -->
			<div
				class="absolute z-10 w-full mt-1 bg-surface-container rounded-sm shadow-level2 max-h-72 overflow-y-auto"
			>
				{#if bestellStore.dnbAusfall}
					<!-- Ohne die Zeile sähe ein Buch, das die DNB kennt, aus wie eines, das sie nicht
					     kennt. Sie steht oben: Unter vielen Treffern aus dem Bestand läse sie niemand.
					     Der Wortlaut ist der des Schlagwort-Vorschlags aus der DNB. -->
					<p class="px-3.5 py-2.5 text-sm text-error" role="alert">
						Die DNB ist nicht erreichbar. Bitte später erneut versuchen.
					</p>
				{:else if bestellStore.searchResults.length === 0}
					<!-- Wie die übrigen Titelsuchen (OpacSuche, KollegiumPortal): Sonst sähe eine Suche
					     ohne Treffer aus wie eine, die abbrach. -->
					<p class="px-3.5 py-2.5 text-sm text-on-surface-variant">Keine Titel gefunden</p>
				{/if}
				{#if katalogTreffer.length > 0}
					<div
						class="bg-surface-container px-3.5 py-2 text-title-small text-on-surface-variant sticky top-0 z-5"
					>
						Im lokalen Bestand
					</div>
					{#each katalogTreffer as b, _i (_i)}
						<button
							onclick={() => waehleTitel(b)}
							class="w-full text-left px-3.5 py-2.5 flex items-center gap-3 text-base"
						>
							<BuchCover coverUrl={b.cover_url} isbn={b.isbn} titel={b.titel} dekorativ />
							<div class="min-w-0 flex-1">
								<div class="text-on-surface truncate text-body-large-emphasized">{b.titel}</div>
								<div class="text-sm text-on-surface-variant truncate">
									{[b.autor, b.isbn].filter(Boolean).join(' · ')}
								</div>
							</div>
							<span class="shrink-0 text-label-small text-on-surface-variant">
								Bestand: {b.current_stock || 0}
							</span>
						</button>
					{/each}
				{/if}

				{#if dnbTreffer.length > 0}
					<div
						class="bg-surface-container px-3.5 py-2 text-title-small text-on-surface-variant sticky top-0 z-5"
					>
						Neu aus der DNB
					</div>
					{#each dnbTreffer as b, _i (_i)}
						{const isDuplicate = $derived(
							b.is_duplicate ||
								katalogTreffer.some(
									(l) => (l.isbn || '').replace(/-/g, '') === (b.isbn || '').replace(/-/g, '')
								)
						)}
						<button
							onclick={() => !isDuplicate && waehleTitel(b)}
							disabled={isDuplicate}
							class="w-full text-left px-3.5 py-2.5 flex items-center gap-3 text-base {isDuplicate
								? 'opacity-50 cursor-default'
								: ''}"
						>
							<BuchCover coverUrl={b.cover_url} isbn={b.isbn} titel={b.titel} dekorativ />
							<div class="min-w-0 flex-1">
								<div class="text-on-surface truncate text-body-large-emphasized">{b.titel}</div>
								<div class="text-sm text-on-surface-variant truncate">
									{[b.autor, b.isbn].filter(Boolean).join(' · ')}
								</div>
							</div>
							<span class="shrink-0 text-label-small text-on-surface-variant">
								{isDuplicate ? 'Vorhanden' : 'Neu'}
							</span>
						</button>
					{/each}
				{/if}
			</div>
		{/if}
		{#if bestellStore.searchLoading}
			<div
				class="absolute z-10 w-full mt-1 bg-surface-container rounded-sm shadow-level2 px-4 py-3 flex items-center gap-2 text-sm text-on-surface-variant"
			>
				<Ladekreis etikett="Suche läuft" size="sm" />
				Suche läuft …
			</div>
		{:else if resolvingDnb}
			<div
				class="absolute z-10 w-full mt-1 bg-surface-container rounded-sm shadow-level2 px-4 py-3 flex items-center gap-2 text-sm text-on-surface-variant"
			>
				<Ladekreis etikett="Titel wird angelegt" size="sm" />
				Titel wird im Katalog angelegt …
			</div>
		{/if}
	</div>
</div>

{#if gewaehlterTitel}
	<!-- {#key}: Ein neuer Treffer bekommt ein frisches Fenster mit frischen Feldern,
	     statt die Eingaben des vorigen zu erben. -->
	{#key gewaehlterTitel.id}
		<TrefferPruefung treffer={gewaehlterTitel} onDone={() => (gewaehlterTitel = null)} />
	{/key}
{/if}
