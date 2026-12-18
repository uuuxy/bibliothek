<!-- @component StatistikDetail — die beliebtesten Titel, mit eigener Adresse (/statistiken/renner).
     Alle Ladenhüter stehen in der Titel-Verwaltung, nach „Zuletzt geliehen“ geordnet.
     Lädt die volle Liste selbst (limit=100) mit Zeitraum und Bestand der Übersicht; die
     Filter der Seite laufen rein clientseitig. Mit appState.fachSeite.fach zeigt die Seite
     stattdessen die Titel dieses Fachs, wie Googles Search Console eine Zeile zum Filter macht. -->
<script>
	import Ladekreis from '../ui/Ladekreis.svelte';
	import LadeFehler from '../ui/LadeFehler.svelte';
	import { statistikAbruf, statistikParameter, statistikSatz } from './statistikAbruf.svelte.js';
	import { appState } from '../../../inventur/lib/store.svelte.js';
	import { uiStore } from '../../stores/uiStore.svelte.js';
	import { snackbars } from '../../stores/snackbars.svelte.js';
	import { druckeDokument, FENSTER_BLOCKIERT } from '../../utils/listenDruck.js';
	import { baueFachTitelDruckHtml, fachName, fachSatz } from '../../utils/statistikDruck.js';
	import StatistikTitelZeilen from './StatistikTitelZeilen.svelte';
	import Select from '../ui/Select.svelte';
	import Suchfeld from '../ui/Suchfeld.svelte';
	import Seitenrahmen from '../layout/Seitenrahmen.svelte';
	import Icon from '../ui/Icon.svelte';
	import Button from '../ui/Button.svelte';
	import { anzahlText } from '../../utils/format.js';
	import { passtZurSuche } from '../../utils/suchnorm.js';

	/** @param {string} alle @param {string[]} werte */
	const mitAlle = (alle, werte) => [
		{ value: 'alle', label: alle },
		...werte.map((w) => ({ value: w, label: w }))
	];

	/** @typedef {{ id: string, titel: string, autor: string, isbn?: string, cover_url?: string, fachbereich?: string, systematik?: string, erscheinungsjahr?: number, exemplare?: number, count?: number }} StatRow */

	// Zeitraum und Bestand der Übersicht: „Alle anzeigen" zeigt dieselbe Auswahl wie die Karte.
	const filter = $derived(appState.statistikAuswahl);
	// null: die Renner; sonst die Titel dieses Fachs ("" = ohne Fach).
	const fach = $derived(appState.fachSeite.fach);

	// Refresh-fest: die Seite lädt ihre Daten selbst (kein Übergabe-Prop vom Dashboard).
	// Reihenfolge-Schutz und Fehlerzustand: statistikAbruf.
	const abruf = statistikAbruf();
	/** @type {StatRow[]} */
	const items = $derived(abruf.daten?.[fach === null ? 'popular_titles' : 'fach_titel'] ?? []);
	const fetchListe = () => abruf.laden(statistikParameter(filter, fach));
	// Eine leere Liste, die der Server nicht lesen konnte, ist kein leerer Bestand.
	const nichtGeladen = $derived(
		abruf.fehler || abruf.fehlt(fach === null ? 'renner' : 'fach_titel')
	);

	$effect(() => {
		fetchListe();
	});

	// Filter über die geladene Liste, ohne Abruf; in appState, weil die Buchakte die Seite abbaut.
	const auswahl = $derived(appState.rennerFilter);

	// Deutsch und Zahlen nach Wert wie jede Liste (Intl.Collator('de', { numeric: true })).
	/** @param {unknown} a @param {unknown} b */
	const ordnung = (a, b) => String(a).localeCompare(String(b), 'de', { numeric: true });
	const fachOptionen = $derived(
		[...new Set(items.map((i) => i.fachbereich).filter((v) => v !== undefined))].sort(ordnung)
	);
	const systematikOptionen = $derived(
		[...new Set(items.map((i) => i.systematik).filter((v) => v !== undefined))].sort(ordnung)
	);

	// Einen gemerkten Wert, den die neue Liste nicht mehr hat, zeigte das Feld als „Bitte wählen“, und
	// gefiltert würde trotzdem danach.
	$effect(() => {
		if (abruf.loading || nichtGeladen) return;
		if (!fachOptionen.includes(auswahl.fach)) auswahl.fach = 'alle';
		if (!systematikOptionen.includes(auswahl.systematik)) auswahl.systematik = 'alle';
	});

	const gefiltert = $derived(
		items.filter((i) => {
			if (auswahl.fach !== 'alle' && i.fachbereich !== auswahl.fach) return false;
			if (auswahl.systematik !== 'alle' && i.systematik !== auswahl.systematik) return false;
			// Die Suchregel der übrigen Listen: Umlaute, Akzente und die Folge der Wörter zählen nicht.
			return passtZurSuche(auswahl.suche, i.titel, i.autor);
		})
	);

	// Die Titel eines Fachs kommen vollständig, für den Druck; der Bildschirm zeigt zuerst 50, wie
	// das Mahnwesen. In appState, weil die Buchakte die Seite abbaut.
	const sichtbar = $derived(
		fach === null ? gefiltert : gefiltert.slice(0, appState.fachSeite.gezeigt)
	);

	function drucke() {
		const html = baueFachTitelDruckHtml(fach ?? '', gefiltert, filter);
		if (!druckeDokument(html)) snackbars.addToast(FENSTER_BLOCKIERT, 'warning');
	}
</script>

<Seitenrahmen>
	<div class="flex h-16 items-center">
		<Button
			variant="symbol"
			class="-ml-1.5"
			aria-label="Zurück zur Statistik"
			data-tip="Zurück zur Statistik"
			onclick={() => {
				appState.berichteReiter = 'statistiken';
				uiStore.activeTab = 'berichte';
			}}
		>
			<Icon name="arrow_back" />
		</Button>
	</div>

	<header class="space-y-4">
		<div>
			<h1 class="text-xl text-on-surface">
				{fach === null ? 'Beliebteste Titel' : fachName(fach)}
			</h1>
			<p class="mt-1 text-sm text-on-surface-variant">
				{fach === null ? statistikSatz(filter) : fachSatz(fach, filter)}
			</p>
		</div>

		<!-- Lokale Filterzeile -->
		<div class="flex flex-wrap items-center gap-3">
			<Suchfeld
				bind:wert={appState.rennerFilter.suche}
				platzhalter="Titel oder Autor …"
				etikett="Titel oder Autor suchen"
				klasse="flex-1 min-w-40"
			/>
			{#if fach === null}
				<Select
					bind:value={appState.rennerFilter.fach}
					options={mitAlle('Fachbereich: alle', fachOptionen)}
					class="w-56"
					aria-label="Nach Fachbereich filtern"
				/>
				<Select
					bind:value={appState.rennerFilter.systematik}
					options={mitAlle('Systematik: alle', systematikOptionen)}
					class="w-56"
					aria-label="Nach Systematik filtern"
				/>
			{:else}
				<!-- Über einer Liste mit Text, wie an den übrigen Listen (BuchakteAusleiher). -->
				<Button
					variant="secondary"
					onclick={drucke}
					disabled={abruf.loading || gefiltert.length === 0}
				>
					<Icon name="print" />
					Liste drucken
				</Button>
			{/if}
		</div>
		{#if !abruf.loading && !nichtGeladen}
			<p class="text-label-small text-on-surface-variant">
				{gefiltert.length} von {anzahlText(items.length, 'Eintrag', 'Einträgen')}
			</p>
		{/if}
	</header>

	{#if abruf.loading}
		<div class="py-20 flex justify-center">
			<Ladekreis etikett="Statistik lädt" size="lg" />
		</div>
	{:else if nichtGeladen}
		<LadeFehler
			onerneut={fetchListe}
			titel="Statistik nicht geladen"
			text="Die Liste konnte nicht abgerufen werden"
		/>
	{:else if gefiltert.length === 0}
		<div class="py-20 text-center text-on-surface-variant text-sm">
			{items.length === 0 ? 'Noch keine Daten vorhanden' : 'Keine Einträge für diese Filter'}
		</div>
	{:else}
		<StatistikTitelZeilen zeilen={sichtbar} alleZeitraeume={filter.zeitraum === 'all'} />
		{#if sichtbar.length < gefiltert.length}
			<div class="flex justify-center pt-2">
				<Button variant="secondary" onclick={() => (appState.fachSeite.gezeigt += 50)}>
					Mehr laden, noch {anzahlText(gefiltert.length - sichtbar.length, 'Zeile', 'Zeilen')} übrig
				</Button>
			</div>
		{/if}
	{/if}
</Seitenrahmen>
