<script>
	import { anzahlText, formatEuro as euro, formatZahl as num } from '../../utils/format.js';
	import { appState } from '../../../inventur/lib/store.svelte.js';
	import JahresstatistikKnopf from './JahresstatistikKnopf.svelte';
	import StatistikAnalysen from './StatistikAnalysen.svelte';
	import UeberfaelligQuote from './UeberfaelligQuote.svelte';
	import StatistikVerlauf from './StatistikVerlauf.svelte';
	import Segmente from '../ui/Segmente.svelte';
	import LadeFehler from '../ui/LadeFehler.svelte';
	import { statistikAbruf, statistikParameter } from './statistikAbruf.svelte.js';
	import Icon from '../ui/Icon.svelte';

	// Flächen: weiß mit Umriss, keine Erhebung, kein Grau.
	const FLAECHE = 'bg-surface rounded-xl border border-outline-variant';

	// State Runes (Svelte 5). Abruf, Reihenfolge-Schutz und Fehlerzustand: statistikAbruf.
	const abruf = statistikAbruf();
	const kennzahlen = $derived(abruf.daten);
	// Zeitraum und Bestand; gemerkt für den Weg zurück von der Buchakte und der Detailseite.
	const auswahl = $derived(appState.statistikAuswahl);

	const BESTAND_TYPES = [
		{ wert: '', text: 'Gesamt' },
		{ wert: 'freihand', text: 'Bibliothek' },
		{ wert: 'lmf', text: 'Lernmittel' }
	];

	// Verluste werden erst rot, wenn es etwas zu melden gibt, bei 0 bleiben sie grün: So behält
	// Rot seine Signalwirkung. Das Warn-Dreieck trägt die Aussage ohne Farbe mit (WCAG 1.4.1).
	const hatVerluste = $derived((kennzahlen?.loss_stats?.verlorene_exemplare ?? 0) > 0);
	// Ist zu keinem der verlorenen Exemplare ein Preis bekannt, wären 0,00 € ein falscher Wert.
	const ersatzwert = $derived(
		hatVerluste && !kennzahlen.wiederbeschaffungswert_defekt
			? ''
			: ` · ${euro(kennzahlen?.wiederbeschaffungswert_defekt)} Wiederbeschaffungswert`
	);

	// Dieselbe Anfrage stellt die Detailseite für „Alle anzeigen" (statistikParameter).
	const ladeKennzahlen = () => abruf.laden(statistikParameter(auswahl));

	// Für welchen Bestand die Zahlen auf dem Bildschirm gelten, nennt der Server. Wechselt nur der
	// Zeitraum, bleibt die Seite stehen: Er gilt allein für Renner und Fächer.
	const neuerBestand = $derived(kennzahlen?.filter_type !== (auswahl.medientyp || 'alle'));

	// Lädt neu, sobald Zeitraum oder Bestand wechseln: ladeKennzahlen liest beide.
	$effect(() => {
		ladeKennzahlen();
	});
</script>

<!-- KPI-Kachel: Zahl groß und dünn, Label fett (M3-Typografie); Fläche = „filled card" (Gate: e2e/m3-bauform.spec.js). -->
{#snippet kpi(label, value, hint, valueClass, status = /** @type {'warn' | null} */ (null))}
	<div class="{FLAECHE} p-4 sm:p-5 flex flex-col justify-between gap-3 text-left">
		<span class="text-sm font-medium text-on-surface-variant">{label}</span>
		<span
			class="text-4xl font-light tracking-tight tabular-nums leading-none flex items-center gap-2 {valueClass}"
		>
			<!-- shrink-0: Die gekürzte Zahl daneben drückt das Dreieck sonst zusammen. -->
			{#if status === 'warn'}<Icon name="warning" groesse={24} />{/if}
			<span class="truncate">{value}</span>
		</span>
		<span class="text-sm text-on-surface-variant leading-snug">{hint}</span>
	</div>
{/snippet}

<!-- Skeleton in der Geometrie des fertigen Layouts: beim Filterwechsel springt nichts. -->
{#snippet skeleton()}
	<div class="flex-1 min-h-0 flex flex-col gap-4 animate-pulse" aria-hidden="true">
		<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
			{#each [0, 1, 2, 3] as i (i)}<div class="h-40 {FLAECHE}"></div>{/each}
		</div>
		<div class="grid grid-cols-1 lg:grid-cols-3 gap-4">
			<div class="lg:col-span-2 h-72 {FLAECHE}"></div>
			<div class="h-72 {FLAECHE}"></div>
		</div>
		<div class="flex-1 min-h-48 {FLAECHE}"></div>
	</div>
{/snippet}

<!-- Den Seitenrahmen gibt „Berichte“, unter dessen Reiter die Statistik steht. Die Card unten ist
     so hoch wie ihr Inhalt, und es rollt der Hauptbereich der Anwendung. -->
<div class="flex-1 min-h-0 flex flex-col gap-4">
	<!-- Filterleiste: kompakt in EINER Zeile, direkt auf der grauen Fläche. -->
	<div class="shrink-0 flex flex-wrap items-center gap-x-6 gap-y-3 sm:justify-end">
		<div class="flex flex-wrap items-center gap-2 max-sm:w-full">
			<span class="text-sm font-medium text-on-surface-variant">Bestand</span>
			<Segmente
				etikett="Bestand filtern"
				optionen={BESTAND_TYPES}
				wert={auswahl.medientyp}
				onwahl={(v) => (auswahl.medientyp = v)}
			/>
		</div>
		<JahresstatistikKnopf />
	</div>

	{#if abruf.loading && neuerBestand}
		{@render skeleton()}
	{:else if abruf.fehler}
		<LadeFehler
			onerneut={ladeKennzahlen}
			titel="Statistik nicht geladen"
			text="Die Kennzahlen konnten nicht abgerufen werden"
		/>
	{:else if kennzahlen}
		<!-- 1) KPI-Reihe: vier gleichwertige Kacheln in EINEM durchgehenden 4er-Grid, im schmalen Fenster
		     untereinander: Zu zweit wäre „21,74 %“ abgeschnitten. -->
		{#if abruf.fehlt('kennzahlen')}
			<div class="shrink-0 h-40 {FLAECHE} flex items-center justify-center">
				<LadeFehler knapp titel="Kennzahlen nicht geladen" />
			</div>
		{:else}
			<div class="shrink-0 grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
				{@render kpi(
					'Gesamtbestand',
					num(kennzahlen.loss_stats.gesamt_bestand),
					'Exemplare im System',
					'text-on-surface'
				)}
				{@render kpi(
					'Aktuell verliehen',
					num(kennzahlen.zirkulation?.aktuell_verliehen ?? 0),
					`von ${anzahlText(kennzahlen.zirkulation?.aktiver_bestand ?? 0, 'aktiven Exemplar', 'aktiven Exemplaren')}`,
					'text-primary'
				)}
				<!-- Momentaufnahme, keine echte Zeitraum-Quote: neutral gefärbt statt grün, damit
					     kein „gut/schlecht" suggeriert wird (5 % ist für eine Bibliothek nicht per se gut). -->
				{@render kpi(
					'Zirkulationsquote',
					`${num(kennzahlen.zirkulationsquote ?? 0)}\u00a0%`,
					'verliehen ÷ aktiver Bestand',
					'text-on-surface'
				)}
				{@render kpi(
					'Verluste & Schäden',
					num(kennzahlen.loss_stats.verlorene_exemplare),
					`seit Beginn · ${num(kennzahlen.loss_stats.verlust_quote ?? 0)}\u00a0% Quote${ersatzwert}`,
					hatVerluste ? 'text-error' : 'text-success',
					hatVerluste ? 'warn' : null
				)}
			</div>
		{/if}

		<!-- 2) Asymmetrische Reihe: Chart (2 Spalten) + Mahnungs-Widget (1 Spalte).
			     Beide Cards teilen sich exakt dieselbe feste Höhe → die Reihe kippt nie. -->
		<div class="shrink-0 grid grid-cols-1 lg:grid-cols-3 gap-4">
			<div class="lg:col-span-2 {FLAECHE} p-4 sm:p-5 h-72 flex flex-col">
				<StatistikVerlauf
					daten={kennzahlen.monats_trend ?? []}
					nichtGelesen={abruf.fehlt('monats_trend')}
				/>
			</div>
			<!-- Überfälligkeit NEUTRAL (kein Rot-Alarm): Analyse-Kontext, kein Einsatzleitstand. -->
			<div class="{FLAECHE} p-4 sm:p-5 h-72 flex flex-col">
				<UeberfaelligQuote medientyp={auswahl.medientyp} />
			</div>
		</div>

		<!-- 3) Bestands-Analysen: EINE Card, Segmented Control schaltet Renner ↔ Ladenhüter.
			     flex-1: füllt die Resthöhe bis zum Viewport-Rand aus. -->
		<div class="flex-1 min-h-0 {FLAECHE} p-4 sm:p-5 flex flex-col">
			<StatistikAnalysen
				renner={kennzahlen.popular_titles ?? []}
				ladenhueter={kennzahlen.shelf_warmers ?? []}
				faecher={kennzahlen.faecher ?? []}
				nichtGeladen={abruf.fehlt}
				laedt={abruf.loading}
			/>
		</div>
	{/if}
</div>
