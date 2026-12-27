<!--
	KatalogSuche.svelte (Medienkatalog → Suche & Filter)

	Suchfeld und Cover-Raster der Buch-Suche. Nach der Jahrgangsspanne gruppiert sie nicht:
	Fast jeder Titel trägt die Vorgabe des Imports (5–10), alle lägen in einer Gruppe. Welche
	Klasse welche Bücher hat, steht unter Bibliothek → Klassensätze.

	Angekreuzte Bücher druckt die Leiste unten als Liste und gibt ihnen ein Schlagwort
	(BuecherlisteLeiste).
-->
<script>
	import { onMount } from 'svelte';
	import { appState, oeffneMaske } from '$lib/store.svelte.js';
	import BuchRasterStartseite from '$lib/components/BuchRasterStartseite.svelte';
	import BuecherlisteLeiste from '$lib/components/BuecherlisteLeiste.svelte';
	import StartseitenFilter from '$lib/components/StartseitenFilter.svelte';
	import SuchZustand from '../../lib/components/ui/SuchZustand.svelte';
	import LadeFehler from '../../lib/components/ui/LadeFehler.svelte';
	import Button from '../../lib/components/ui/Button.svelte';
	import { hatRecht } from '../../lib/menue.js';
	import { authStore } from '../../lib/stores/authStore.svelte.js';
	import { buecherJeBuch } from '$lib/startseiten_api.js';
	import { erstelleTitelListe } from '$lib/titelListe.svelte.js';
	import { buecherSuchen } from '$lib/titelsuche.js';
	import { formatZahl } from '../../lib/utils/format.js';
	import { gewaehlteBuecher, schalteAuswahlUm, waehleAlle } from '$lib/buecherAuswahl.svelte.js';
	import {
		erzeugeExemplarFrage,
		hinweisOhneTreffer,
		mitTitelDesExemplars,
		satzZumExemplar
	} from '$lib/exemplarImKatalog.svelte.js';

	// Suchwort und Zahl der Kacheln stehen in appState: Die Buchakte baut die Seite ab, und zurück steht
	// sie, wie sie war.
	const suche = $derived(appState.katalogSuche);
	/** Eine neue Suche zeigt wieder die ersten fünfzig. @param {string} wort */
	function sucheNach(wort) {
		appState.katalogSuche = wort;
		appState.katalogGezeigt = 50;
	}

	// Der Stift auf der Kachel gehört nur denen, die bearbeiten dürfen. Vorher sah ihn
	// jeder — und ohne Recht tat er dasselbe wie der Klick auf die Kachel. Er öffnet die Maske der
	// Titel-Verwaltung; geht sie zu, steht wieder die Suche da (oeffneMaske).
	const darfBearbeiten = $derived(hatRecht(authStore.currentUser, 'edit_books'));

	/** Navigate to the full-page book detail view */
	/** @param {any} book */
	function navigateToDetail(book) {
		appState.activeBookId = book.id;
		appState.selectedBook = book;
		window.history.pushState(null, '', `/medienkatalog/buch/${book.id}`);
		// Signal App.svelte to switch to book_detail tab via popstate trick
		window.dispatchEvent(new PopStateEvent('popstate'));
	}

	// Dieselbe Liste wie in der Titel-Verwaltung: Nach einem Reiterwechsel steht sie sofort da
	// (titelListe.svelte.js). Ohne sie wüsste keine Suche, ob es das Buch gibt.
	const liste = erstelleTitelListe(() => 'mit');
	const buecher = $derived(liste.buecher);
	const geladen = $derived(!liste.sichtLaedt);

	// Eine Exemplarnummer, gescannt oder getippt, steht in keiner Angabe eines Titels. Der Server
	// erkennt sie wie die Theke, auch über das Etikett von der bisherigen Bibliothekssoftware; ihr Titel steht dann vorn.
	const exemplarFrage = erzeugeExemplarFrage();
	$effect(() => {
		exemplarFrage.frage(suche);
		return exemplarFrage.stoppe;
	});
	const exemplar = $derived(exemplarFrage.fuer(suche));
	const titelDesExemplars = $derived(
		exemplar.titelId ? (buecher.find((b) => b.id === exemplar.titelId) ?? null) : null
	);
	// Solange die Liste den Titel des Exemplars holt, sagt die Seite noch nicht, er fehle ihr.
	const titelKommtNoch = $derived(
		Boolean(exemplar.titelId) && !exemplar.ausgesondert && !titelDesExemplars && liste.wirdGeladen
	);
	// Kam der Titel nach dem Laden der Liste dazu, fehlt er ihr: Sie holt sich je Titel einmal neu,
	// statt die Person nach einem Knopf suchen zu lassen.
	let nachgeladenFuer = '';
	$effect(() => {
		const id = exemplar.titelId;
		if (!id || exemplar.ausgesondert || !geladen || titelDesExemplars) return;
		if (id === nachgeladenFuer) return;
		nachgeladenFuer = id;
		liste.lade();
	});

	// Ein Buch in mehreren Auflagen ist eine Kachel.
	let gefilterteTitel = $derived(
		buecherJeBuch(buecher, mitTitelDesExemplars(titelDesExemplars, buecherSuchen(buecher, suche)))
	);

	let sichtbareTitel = $derived(gefilterteTitel.slice(0, appState.katalogGezeigt));

	const gewaehlt = $derived(gewaehlteBuecher(buecher));
	// Ein gescanntes Exemplar ist kein Suchwort für die Überschrift der Liste.
	const suchwort = $derived(exemplar.titelId ? '' : suche.trim());

	/** Solange etwas angekreuzt ist, kreuzt ein Klick an, statt die Akte zu öffnen. M3, Selection:
	 *  „To select additional items, tap each of them.“ @param {any} book */
	function beiKlick(book) {
		if (gewaehlt.length > 0) schalteAuswahlUm(book, suchwort);
		else navigateToDetail(book);
	}

	onMount(liste.lade);
</script>

<div class="w-full text-on-surface font-sans">
	<StartseitenFilter bind:suche={() => suche, sucheNach} />

	<div class="relative">
		<!-- „Nichts gefunden" muss zu sehen sein: Eine leere Fläche sieht aus wie eine Suche,
		     die gar nicht stattgefunden hat, beim Scannen also „die Kamera hat nichts gelesen"
		     statt „dieses Buch haben wir nicht". Der Hinweis wiederholt den Suchtext, bei einem
		     Scan den gelesenen Code. Form und Wortlaut wie im OPAC und im Kollegiums-Portal
		     (ui/SuchZustand); die M3-Seite zur Suche trifft dazu keine Aussage. -->
		<!-- Solange die Frage nach dem Exemplar läuft, steht noch kein „nichts gefunden". -->
		<!-- Ohne Liste sagte jede Suche „Keine Titel gefunden"; den Grund nennt titelListe.svelte.js. -->
		{#if liste.ladefehler}
			<LadeFehler titel="Katalog nicht geladen" text={liste.ladefehler} onerneut={liste.lade} />
		{:else if geladen && suche.trim() !== '' && gefilterteTitel.length === 0 && exemplar.stand !== 'laeuft' && !titelKommtNoch}
			<SuchZustand
				symbol="search"
				titel="Keine Titel gefunden"
				hinweis={hinweisOhneTreffer(suche.trim(), exemplar)}
			/>
		{/if}
		{#if titelDesExemplars}
			<p class="pb-4 text-sm text-on-surface-variant">
				{satzZumExemplar(exemplar, titelDesExemplars)}
			</p>
		{/if}
		<BuchRasterStartseite
			titelListe={sichtbareTitel}
			onBookClick={beiKlick}
			onwaehlen={(book) => schalteAuswahlUm(book, suchwort)}
			auswahlLaeuft={gewaehlt.length > 0}
			onEditClick={darfBearbeiten ? (book) => oeffneMaske(book) : undefined}
		/>
		{#if appState.katalogGezeigt < gefilterteTitel.length}
			<div class="mt-8 flex justify-center">
				<Button variant="secondary" onclick={() => (appState.katalogGezeigt += 50)} class="px-6">
					Mehr laden, noch {formatZahl(gefilterteTitel.length - appState.katalogGezeigt)} übrig
				</Button>
			</div>
		{/if}
		<!-- Letztes Kind der Spalte: Die Leiste klebt unten unter den Kacheln. „Alle“ gibt es nur zu
		     einer Suche, ohne sie wäre es der ganze Katalog. -->
		{#if gewaehlt.length > 0}
			<BuecherlisteLeiste
				buecher={gewaehlt}
				treffer={suche.trim() ? gefilterteTitel : []}
				{darfBearbeiten}
				onalle={() => waehleAlle(gefilterteTitel, suchwort)}
				onGeaendert={liste.lade}
			/>
		{/if}
	</div>
</div>
