<script>
	import Ladekreis from '../ui/Ladekreis.svelte';
	import Button from '../ui/Button.svelte';
	import Seitenrahmen from '../layout/Seitenrahmen.svelte';
	import Suchpille from '../ui/Suchpille.svelte';
	import SuchZustand from '../ui/SuchZustand.svelte';
	import PortalMeldungen from './PortalMeldungen.svelte';
	import PortalProblemOhneBuch from './PortalProblemOhneBuch.svelte';
	import { erzeugeEigeneAnliegen } from './eigeneAnliegen.svelte.js';
	import PortalTrefferkarte from './PortalTrefferkarte.svelte';
	import PortalUeberblick from './PortalUeberblick.svelte';
	import PortalLernmittel from './PortalLernmittel.svelte';
	import PortalSchulbuecher from './PortalSchulbuecher.svelte';
	import PortalLmfPlan from './PortalLmfPlan.svelte';
	import Reiter from '../ui/Reiter.svelte';
	import FilterChips from '../ui/FilterChips.svelte';
	import { erzeugePortalSuche } from './portalSuche.svelte.js';
	import {
		erzeugeKlassensatzReservierung,
		erzeugeReservierungsListen
	} from './klassensatzReservierung.svelte.js';
	import { erzeugeProblemMeldung, OHNE_BUCH } from './problemMeldung.svelte.js';
	import { anzahlText } from '../../utils/format.js';
	/** @type {{ konto: any }} */
	let { konto } = $props();

	let reiter = $state('buecher');

	// Die eigenen Anliegen: Die Liste steht unter der Suche, und eine Meldung am Treffer
	// liest sie neu.
	const eigeneAnliegen = erzeugeEigeneAnliegen();

	// Suchtext, Filter nach Schlagwort und Treffer — ausgelagert, Begründung in der Fabrik.
	const suche = erzeugePortalSuche();

	// Warteschlange (alle) + eigene Reservierungen samt Bibliotheks-Notiz —
	// ausgelagert (Größen-Ratsche), Begründung und Zuschnitt in der Fabrik.
	const listen = erzeugeReservierungsListen();

	$effect(() => {
		listen.lade();
		eigeneAnliegen.lade();
		suche.ladeFilter();
	});

	// Formular-Zustand und Absenden je Titel — ausgelagert, Begründung dort.
	const reservierung = erzeugeKlassensatzReservierung(
		() => konto,
		listen.warteschlangeFuer,
		listen.lade
	);

	// „Problem melden" je Treffer und einmal ohne Buch; nach dem Absenden liest das Portal
	// die eigenen Anliegen neu.
	const meldung = erzeugeProblemMeldung(() => eigeneAnliegen.lade());

	// Ohne Buch steht das Getippte schon unter „Worum geht es?": Wer ein Problem ins Suchfeld
	// schreibt und nichts findet, schickt es von dort ab.
	function meldeOhneBuch() {
		if (meldung.form(OHNE_BUCH).open) return meldung.schliesse(OHNE_BUCH);
		meldung.oeffne(OHNE_BUCH, suche.text.trim());
	}

	// Je Karte ist höchstens ein Formular offen: Das eine schließt das andere.
	/** @param {string} titelId */
	function reserviereAmTreffer(titelId) {
		meldung.schliesse(titelId);
		reservierung.toggle(titelId);
	}
	/** @param {string} titelId */
	function meldeAmTreffer(titelId) {
		if (meldung.form(titelId).open) return meldung.schliesse(titelId);
		if (reservierung.form(titelId).open) reservierung.toggle(titelId);
		meldung.oeffne(titelId);
	}
</script>

<Seitenrahmen>
	<!-- Vier Reiter. Der erste nimmt alles auf, was eine Lehrkraft an die Bibliothek schickt —
	     suchen, reservieren, ein Problem melden — und zeigt, was daraus geworden ist; die
	     drei anderen sind Seiten zum Nachschlagen. M3 rät von mehr als vier Reitern ab. -->
	<Reiter
		etikett="Portal-Bereiche"
		reiter={[
			{ id: 'buecher', label: 'Reservieren & Melden' },
			{ id: 'klassensaetze', label: 'Klassensätze' },
			// Schulbücher je Fach für die Fachsprecher.
			{ id: 'schulbuecher', label: 'Schulbücher' },
			// Derselbe LMF-Plan für alle.
			{ id: 'lmfplan', label: 'LMF-Plan' }
		]}
		aktiv={reiter}
		onwahl={(id) => (reiter = id)}
	/>

	{#if reiter === 'buecher'}
		<!-- `mt-4`: Der Abstand Reiter→Pille ist im Haus 24 px (Hülle) + 16 px. Darunter die
		     Filter nach Schlagwort. -->
		<div class="mt-4 flex flex-col gap-3">
			<Suchpille
				id="portal-suchfeld"
				bind:wert={suche.text}
				platzhalter="Titel suchen für Reservierung oder Meldung …"
				etikett="Titel für einen Klassensatz suchen"
				autofokus
				{nachlaufend}
			/>
			{#if suche.filter.length > 0}
				<FilterChips
					optionen={suche.filter.map((f) => ({ wert: f.id, text: f.wort }))}
					wert={suche.schlagwort}
					onwahl={(w) => (suche.schlagwort = w)}
					etikett="Nach Schlagwort filtern"
				/>
			{/if}
		</div>

		{#if suche.fehler}
			<p class="text-body-medium-emphasized text-error" role="alert">
				Die Suche ist fehlgeschlagen. Es werden keine Treffer angezeigt, damit hier nichts Falsches
				steht.
				<Button variant="ghost" size="sm" onclick={suche.erneut}>Erneut versuchen</Button>
			</p>
		{/if}

		{#if suche.treffer.length > 0}
			{#if suche.gesamt > suche.treffer.length}
				<p class="text-sm text-on-surface-variant">
					{suche.treffer.length} von {anzahlText(suche.gesamt, 'Treffer', 'Treffern')}. Ein Suchwort
					grenzt ein.
				</p>
			{/if}
			<div class="space-y-4">
				{#each suche.treffer as book (book.id ?? book.titel_id)}
					{@const titelId = book.id ?? book.titel_id}
					<PortalTrefferkarte
						treffer={book}
						formular={reservierung.form(titelId)}
						meldung={meldung.form(titelId)}
						warteschlange={listen.warteschlangeFuer(titelId)}
						ontoggle={() => reserviereAmTreffer(titelId)}
						onsenden={() => reservierung.senden(titelId, book.verfuegbar)}
						onmelden={() => meldeAmTreffer(titelId)}
						onmeldungsenden={() => meldung.senden(titelId, book.titel ?? book.title ?? '')}
						onmeldungabbrechen={() => meldung.schliesse(titelId)}
					/>
				{/each}
			</div>
		{:else if suche.aktiv && !suche.laedt && !suche.fehler}
			<!-- Nicht bei einem Fehler: Dann ist nichts gefunden, weil nicht gesucht wurde. -->
			<SuchZustand
				symbol="search"
				titel="Keine Titel gefunden"
				hinweis={suche.schlagwort
					? 'Versuche es mit einem anderen Suchwort oder nimm den Filter zurück'
					: 'Versuche es mit einem anderen Titel oder Autor'}
				aktion={problemOhneBuch}
			/>
		{:else if suche.leer}
			<!-- Solange nichts gesucht wird: was die Lehrkraft geschickt hat und was daraus
			     geworden ist. -->
			<PortalUeberblick
				reservierungen={listen.eigene}
				ladefehler={listen.eigeneFehler}
				onerneut={listen.lade}
			/>
			<PortalMeldungen
				anliegen={eigeneAnliegen.liste}
				onaktualisiert={eigeneAnliegen.lade}
				ladefehler={eigeneAnliegen.fehler}
			/>
		{/if}
	{:else if reiter === 'klassensaetze'}
		<PortalLernmittel />
	{:else if reiter === 'schulbuecher'}
		<PortalSchulbuecher />
	{:else}
		<PortalLmfPlan />
	{/if}
</Seitenrahmen>

<!-- Der Ladepunkt sitzt in der Pille: Absolut darüber gelegt, liefe ein langer Suchbegriff
     unter ihn. -->
{#snippet nachlaufend()}
	{#if suche.laedt}
		<Ladekreis etikett="Suche läuft" size="sm" />
	{/if}
{/snippet}

<!-- Ohne Buch nur, wenn die Suche nichts findet: Zu einem gefundenen Buch steht „Problem
     melden" am Treffer. -->
{#snippet problemOhneBuch()}
	<PortalProblemOhneBuch
		formular={meldung.form(OHNE_BUCH)}
		onumschalten={meldeOhneBuch}
		onsenden={() => meldung.senden(OHNE_BUCH)}
		onabbrechen={() => meldung.schliesse(OHNE_BUCH)}
	/>
{/snippet}
