<!-- @component StatistikAnalysen — die Card „Bestands-Analysen“ der Statistik: Renner oder
     Ladenhüter, je die ersten acht, oder die Fächer. „Alle anzeigen“ führt zur ganzen Liste der
     Renner oder Ladenhüter; die Fächer stehen schon alle da, an ihrer Stelle druckt ein Symbol. -->
<script>
	import { appState } from '../../../inventur/lib/store.svelte.js';
	import { authStore } from '../../stores/authStore.svelte.js';
	import { uiStore } from '../../stores/uiStore.svelte.js';
	import { erlaubteBildschirme } from '../../menue.js';
	import { formatZahl as num } from '../../utils/format.js';
	import BuchCover from '../ui/BuchCover.svelte';
	import Button from '../ui/Button.svelte';
	import Icon from '../ui/Icon.svelte';
	import LadeFehler from '../ui/LadeFehler.svelte';
	import Segmente from '../ui/Segmente.svelte';
	import Tabelle from '../ui/Tabelle.svelte';
	import StatistikFaecher from './StatistikFaecher.svelte';
	import StatistikZeitraum from './StatistikZeitraum.svelte';
	import TitelZurAkte from './TitelZurAkte.svelte';

	/** nichtGeladen: Der Server konnte diese Liste nicht lesen; sie ist leer, aber kein leerer Bestand.
	 *  laedt: Die Zahlen für den neuen Zeitraum sind unterwegs.
	 *  @type {{ renner?: any[], ladenhueter?: any[], faecher?: any[], nichtGeladen: (abschnitt: 'renner' | 'ladenhueter' | 'faecher') => boolean, laedt?: boolean }} */
	let { renner = [], ladenhueter = [], faecher = [], nichtGeladen, laedt = false } = $props();

	const ANALYSEN = [
		{ wert: 'renner', text: 'Renner' },
		{ wert: 'ladenhueter', text: 'Ladenhüter' },
		{ wert: 'faecher', text: 'Fächer' }
	];

	const auswahl = $derived(appState.statistikAuswahl);
	const analyseName = $derived(ANALYSEN.find((a) => a.wert === auswahl.analyse)?.text);
	// Eine Tabelle statt zwei gibt jeder Zeile mehr Platz.
	const liste = $derived((auswahl.analyse === 'renner' ? renner : ladenhueter).slice(0, 8));
	const leer = $derived(auswahl.analyse === 'faecher' ? faecher.length === 0 : liste.length === 0);
	let faecherTabelle = $state();

	// Alle Renner zeigt die Detailseite, alle Ladenhüter die Titel-Verwaltung, nach „Zuletzt geliehen“
	// geordnet: Dort lassen sie sich ansehen und löschen. Sie verlangt view_books.
	const darfKatalog = $derived(erlaubteBildschirme(authStore.currentUser).has('media_catalog'));
	function alleAnzeigen() {
		if (auswahl.analyse === 'renner') {
			uiStore.activeTab = 'stats_detail';
			return;
		}
		Object.assign(appState, {
			katalogReiter: 'admin',
			bestandsAnsicht: 'mit',
			// Die Suche dort kennt das Wort „Lernmittel“; für die Bibliothek gibt es keins.
			searchQuery: auswahl.medientyp === 'lmf' ? 'Lernmittel' : '',
			titelSortierung: { spalte: 'geliehen', absteigend: false }
		});
		uiStore.activeTab = 'media_catalog';
	}
</script>

<!-- Leerzustand als eigene Fläche statt als Tabellenzeile: nur so lässt er sich in der
     fixen Boxhöhe zentrieren (eine <td> würde oben kleben). -->
{#snippet leerFlaeche(inhalt)}
	<div
		class="h-full flex flex-col items-center justify-center text-center text-xs text-on-surface-variant font-medium"
	>
		{@render inhalt()}
	</div>
{/snippet}

{#snippet spaltenKopf(spalten)}
	<thead>
		<tr>
			{#each spalten as s (s.label)}
				<th class={s.right ? 'text-right' : 'text-left'}>{s.label}</th>
			{/each}
		</tr>
	</thead>
{/snippet}

{#snippet keineAusleihen()}
	<Icon name="bar_chart" groesse={24} class="mx-auto mb-2" />
	Noch keine Ausleihen registriert
{/snippet}

{#snippet keinBestand()}
	<Icon name="bar_chart" groesse={24} class="mx-auto mb-2" />
	Noch keine Bücher im Bestand
{/snippet}

{#snippet keineLadenhueter()}
	<!-- „Keine Ladenhüter" ist ein GUTER Zustand (kein toter Bestand): ruhiges Grün. -->
	<Icon name="check_circle" groesse={24} class="mx-auto mb-2 text-success" />
	Keine Ladenhüter, der Bestand ist in Bewegung
{/snippet}

<!-- Renner und Ladenhüter sind Zeilen derselben Art: Cover, Titel, Autor; nur die letzte Spalte
     nennt etwas anderes. -->
{#snippet titelTabelle(name, letzte, wert)}
	<Tabelle beschriftung={name} sticky>
		{@render spaltenKopf([{ label: 'Titel' }, { label: 'Autor' }, { label: letzte, right: true }])}
		<tbody>
			{#each liste as book (book.id)}
				<tr>
					<td>
						<div class="flex items-center gap-3 min-w-0">
							<BuchCover
								coverUrl={book.cover_url}
								isbn={book.isbn}
								titel={book.titel}
								nurGespeichert
								dekorativ
							/>
							<TitelZurAkte id={book.id} titel={book.titel} />
						</div>
					</td>
					<td class="truncate max-w-48" data-tip={book.autor}>{book.autor}</td>
					{@render wert(book)}
				</tr>
			{/each}
		</tbody>
	</Tabelle>
{/snippet}

{#snippet ausleihZahl(book)}
	<td class="tabular-nums text-right text-body-medium-emphasized">{num(book.count)}×</td>
{/snippet}

{#snippet zuletztGeliehen(book)}
	<td class="text-warning tabular-nums text-right text-body-medium-emphasized">
		{book.letzte_aus}
	</td>
{/snippet}

<div class="shrink-0 flex flex-wrap items-center justify-between gap-3 mb-3">
	<h3 class="text-title-medium text-on-surface-variant">Bestands-Analysen</h3>
	<div class="flex flex-wrap items-center gap-2">
		<!-- Ladenhüter zählen immer zwei Jahre zurück. -->
		{#if auswahl.analyse !== 'ladenhueter'}<StatistikZeitraum />{/if}
		<Segmente
			etikett="Analyse umschalten"
			optionen={ANALYSEN}
			wert={auswahl.analyse}
			onwahl={(v) => (auswahl.analyse = v === 'ladenhueter' || v === 'faecher' ? v : 'renner')}
		/>
		<!-- Im Kopf einer Karte, neben den Segmenten, ein Symbolknopf (M3 Icon buttons: „commonly used
		     in … cards"); sein Name steht im Tooltip. Über einer Liste steht „Liste drucken“ mit Text. -->
		{#if auswahl.analyse === 'faecher'}
			<Button
				variant="symbol"
				aria-label="Liste drucken"
				data-tip="Liste drucken"
				disabled={leer || nichtGeladen('faecher')}
				onclick={() => faecherTabelle?.drucke()}
			>
				<Icon name="print" />
			</Button>
		{:else if auswahl.analyse === 'renner' || (auswahl.analyse === 'ladenhueter' && darfKatalog)}
			<Button
				variant="secondary"
				size="sm"
				type="button"
				onclick={alleAnzeigen}
				class="shrink-0 gap-1"
			>
				Alle anzeigen
				<Icon name="chevron_right" groesse={18} />
			</Button>
		{/if}
	</div>
</div>

<!-- Feste Resthöhe statt max-h: Die Liste scrollt in der Box, und beim Umschalten
     Renner ↔ Ladenhüter springt nichts; erst unter min-h-48 scrollt die Seite. -->
<div
	class="flex-1 min-h-48 overflow-y-auto overflow-x-auto transition-opacity {laedt
		? 'opacity-60'
		: ''}"
	aria-busy={laedt}
>
	{#if nichtGeladen(auswahl.analyse)}
		<div class="h-full flex items-center justify-center">
			<LadeFehler knapp titel="{analyseName} nicht geladen" />
		</div>
	{:else if leer}
		{@render leerFlaeche(
			{ renner: keineAusleihen, ladenhueter: keineLadenhueter, faecher: keinBestand }[
				auswahl.analyse
			]
		)}
	{:else if auswahl.analyse === 'faecher'}
		<StatistikFaecher bind:this={faecherTabelle} {faecher} />
	{:else if auswahl.analyse === 'renner'}
		{@render titelTabelle('Renner: meistausgeliehene Titel', 'Ausleihen', ausleihZahl)}
	{:else}
		{@render titelTabelle(
			'Ladenhüter: seit über zwei Jahren nicht ausgeliehen',
			'Zuletzt geliehen',
			zuletztGeliehen
		)}
	{/if}
</div>
