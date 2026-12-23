<script>
	/**
	 * @component PortalSchulbuecher
	 * Schulbücher für die Fachsprecher: alle Fachbereiche, mit Suche und Filtern, und jedes
	 * Fach sieht seine Bücher. Dieselbe Bauform wie unter Bibliothek → Klassensätze: oben
	 * Suche und Filter, darunter eine aufklappbare Karte je Fach mit den Cover-Kacheln
	 * (FachKarte). Eine Kachelwand je Fach oder eine Chip-Leiste zeigte dem Fachsprecher
	 * immer die ganze Schule.
	 *
	 * Gefiltert wird serverseitig (Jahrgang, Schulzweig, Suchtext): Sonst zeigten die
	 * Zahlen am Fach und die PDF-Datei etwas anderes als die Liste darunter.
	 * Grundlage ist die Angabe „Lernmittel" am Titel; ein Buch, das weder da noch bestellt ist,
	 * fehlt wie im Katalog. Daten über die Portal-Tür
	 * /api/portal/lernmittel (Anmeldung genügt, kein view_books).
	 */
	import { onDestroy, onMount } from 'svelte';
	import { SvelteSet } from 'svelte/reactivity';
	import { apiFetch, leseApiFehler } from '../../apiFetch.js';
	import Suchpille from '../ui/Suchpille.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import LadeFehler from '../ui/LadeFehler.svelte';
	import Select from '../ui/Select.svelte';
	import FachKarte from './FachKarte.svelte';
	import SchulbuchBlatt from './SchulbuchBlatt.svelte';
	import { SEITENBLATT_PLATZ } from '../ui/Seitenblatt.svelte';

	/** @type {{ fach: string, titel: number, gesamt: number, verliehen: number, verfuegbar: number, imZulauf: number }[]} */
	let faecher = $state.raw([]);
	/** @type {any[]} */
	let titel = $state.raw([]);
	let suche = $state('');
	let jahrgang = $state(0);
	let zweig = $state('');
	/** aufgeklappte Fächer ('' = ohne Fach) */
	const offen = new SvelteSet();
	let laedt = $state(true);
	let fehler = $state('');
	/** @type {ReturnType<typeof setTimeout> | undefined} */
	let timer;
	// Vier Türen rufen lade(): der Aufbau, das entprellte Tippen und die beiden Auswahlfelder
	// (die sofort feuern). Ohne Lauf-Nummer gewinnt die zuletzt eintreffende Antwort, nicht
	// die neueste Anfrage — die Filterzeile sagte dann „Jahrgang 6", die Liste zeigte
	// Jahrgang 5, und der PDF-Knopf trüge schon den neuen Filter. Dieselbe Sicherung wie in
	// stores/globalSuche.svelte.js und stores/omnibox.svelte.js.
	let lauf = 0;

	const JAHRGAENGE = [
		{ value: 0, label: 'Alle Jahrgänge' },
		...[5, 6, 7, 8, 9, 10, 11, 12, 13].map((j) => ({ value: j, label: `Jahrgang ${j}` }))
	];
	// „-" ist der Filterwert für „kein Zweig gesetzt" (inventur.ZweigOhne) — die meisten
	// Altbestände tragen keinen, weil die bisherige Bibliothekssoftware den Zweig nie erfasst hat.
	const ZWEIGE = [
		{ value: '', label: 'Alle Schulzweige' },
		...['Gymnasium', 'Realschule', 'Hauptschule', 'Förderstufe', 'Oberstufe'].map((z) => ({
			value: z,
			label: z
		})),
		{ value: '-', label: 'Ohne Schulzweig' }
	];

	const parameter = $derived(
		new URLSearchParams(
			/** @type {Record<string,string>} */ (
				Object.fromEntries(
					[
						['q', suche.trim()],
						['jahrgang', jahrgang ? String(jahrgang) : ''],
						['zweig', zweig]
					].filter(([, v]) => v)
				)
			)
		).toString()
	);
	// Der Export ist ein PDF mit Coverbildern, keine Tabelle zum Rechnen, und trägt dieselbe
	// Filterung wie die Ansicht.
	/** @param {string} fach */
	const exportUrl = (fach) =>
		`/api/portal/lernmittel/export?fach=${encodeURIComponent(fach)}${parameter ? `&${parameter}` : ''}`;

	async function lade() {
		const seq = ++lauf;
		laedt = true;
		fehler = '';
		try {
			const res = await apiFetch(`/api/portal/lernmittel${parameter ? `?${parameter}` : ''}`);
			if (seq !== lauf) return;
			if (!res.ok) {
				const grund = await leseApiFehler(res, 'Schulbücher konnten nicht geladen werden');
				if (seq === lauf) fehler = grund;
				return;
			}
			const daten = await res.json();
			if (seq !== lauf) return;
			faecher = daten.faecher ?? [];
			titel = daten.titel ?? [];
		} catch {
			if (seq === lauf) fehler = 'Schulbücher konnten nicht geladen werden';
		} finally {
			// Auch der Ladekreis gehört dem neuesten Lauf: Ein überholter Lauf darf die Anzeige
			// nicht auf „fertig" stellen, während der aktuelle noch unterwegs ist.
			if (seq === lauf) laedt = false;
		}
	}

	onMount(lade);
	onDestroy(() => clearTimeout(timer));

	// Tippen entprellt, Auswahl sofort — wie in den übrigen Listen des Hauses.
	function tippen() {
		clearTimeout(timer);
		timer = setTimeout(lade, 250);
	}

	/** @param {string} fach */
	function klappe(fach) {
		if (!offen.delete(fach)) offen.add(fach);
	}

	/** @param {string} fach */
	const buecherDesFachs = (fach) => titel.filter((b) => (b.subject ?? '') === fach);

	// Das Seitenblatt zeigt das Buch aus der aktuellen Liste: Lädt sie neu, stimmen die Zahlen,
	// und fällt das Buch heraus, schließt das Blatt. Ein zweiter Klick auf die Kachel schließt.
	let gewaehltId = $state(/** @type {string | null} */ (null));
	const gewaehlt = $derived(titel.find((b) => b.id === gewaehltId) ?? null);
	/** @param {any} b */
	const waehle = (b) => (gewaehltId = gewaehltId === b.id ? null : b.id);
</script>

<div class="flex flex-col gap-4 pt-2 {gewaehlt ? SEITENBLATT_PLATZ : ''}">
	<!-- Die eine Suche des Reiters ist die Pille wie in den anderen Reitern, die Filter stehen
	     darunter wie im Mahnwesen; `mt-2` setzt sie auf dieselbe Linie unter den Reitern. -->
	<div class="mt-2">
		<Suchpille
			id="schulbuecher-suche"
			bind:wert={suche}
			oninput={tippen}
			platzhalter="Titel, ISBN, Autor oder Fach"
			etikett="Schulbücher durchsuchen"
		/>
	</div>
	<div class="flex flex-wrap items-center gap-3">
		<Select
			bind:value={jahrgang}
			options={JAHRGAENGE}
			onchange={lade}
			class="w-44"
			aria-label="Nach Jahrgang filtern"
		/>
		<Select
			bind:value={zweig}
			options={ZWEIGE}
			onchange={lade}
			class="w-48"
			aria-label="Nach Schulzweig filtern"
		/>
	</div>

	{#if fehler}
		<LadeFehler titel="Schulbücher nicht geladen" text={fehler} onerneut={lade} />
	{:else if laedt && faecher.length === 0}
		<div class="flex justify-center py-16"><Ladekreis etikett="Schulbücher laden" size="lg" /></div>
	{:else if faecher.length === 0}
		<p class="py-4 text-sm text-on-surface-variant">
			{suche.trim() || jahrgang || zweig
				? 'Keine Schulbücher passen zu dieser Auswahl'
				: 'Noch keine Schulbücher im Bestand, die Angabe „Lernmittel“ am Titel entscheidet'}
		</p>
	{:else}
		<div data-testid="schulbuecher-faecher">
			{#each faecher as f (f.fach)}
				<FachKarte
					fach={f}
					buecher={buecherDesFachs(f.fach)}
					offen={offen.has(f.fach)}
					exportUrl={exportUrl(f.fach)}
					onToggle={() => klappe(f.fach)}
					onwahl={waehle}
					{gewaehltId}
				/>
			{/each}
		</div>
	{/if}

	{#if gewaehlt}
		<SchulbuchBlatt buch={gewaehlt} onschliessen={() => (gewaehltId = null)} />
	{/if}
</div>
