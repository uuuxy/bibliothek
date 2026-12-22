<script>
	import { onMount } from 'svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import { apiGet } from '../../apiFetch.js';
	import { abonniereNeuladen } from '../../liveEvents.js';
	import BestellDetail from './BestellDetail.svelte';
	import BestellHistorieTabelle from './BestellHistorieTabelle.svelte';
	import BestellHistorieKopf from './BestellHistorieKopf.svelte';
	import LadeFehler from '../ui/LadeFehler.svelte';
	import SuchZustand from '../ui/SuchZustand.svelte';
	import { rollstandBehalten } from '../ui/rollstandBehalten.svelte.js';
	import { appState } from '../../../inventur/lib/store.svelte.js';
	import { MITTEL, MITTEL_REIHENFOLGE, mittelBeschriftung } from './mittel.js';
	import { formatEuro, anzahlText } from '../../utils/format.js';

	/** @type {any[]} */
	let bestellungen = $state([]);
	let laedt = $state(true);
	/** Leer heißt leer, ein Ladefehler heißt Ladefehler. */
	let ladefehler = $state('');
	// Nur die jüngste Anfrage schreibt die Liste: Nach zwei Filterwechseln entschiede sonst die
	// Reihenfolge der Antworten, welcher Topf unter dem Filter steht.
	let ladeNr = 0;
	/** @type {string|null} Der Topf der zuletzt geladenen Liste. */
	let geladenerTopf = null;
	// Die offene Bestellung (null = Liste). Sie, der Topf und die Stelle der Liste stehen in appState,
	// weil die Buchakte, die aus der Bestellung aufgeht, diese Seite abbaut.
	const geoeffneteId = $derived(appState.bestellhistorie.geoeffnet);
	rollstandBehalten(() => geoeffneteId, undefined, appState.bestellhistorie);

	/** @type {{gesamt: number, jahr: number, betrag_im_jahr: number, exemplare_im_jahr: number, offene_bestaetigungen: number, mails_gescheitert: number, nach_mittel: any[]}} */
	let uebersicht = $state({
		gesamt: 0,
		jahr: 0,
		betrag_im_jahr: 0,
		exemplare_im_jahr: 0,
		offene_bestaetigungen: 0,
		mails_gescheitert: 0,
		nach_mittel: []
	});
	// Erst mit der ersten Antwort ist bekannt, ob etwas wartet.
	let standBekannt = $state(false);

	// Den Topf filtert der Server: Die Liste ist auf die neuesten 200 Bestellungen gedeckelt, ein Filter
	// im Browser zeigte nur, was davon übrig bleibt.
	const mittel = $derived(appState.bestellhistorie.topf);
	const mittelFilter = [
		{ value: '', label: 'Alle Töpfe' },
		...MITTEL_REIHENFOLGE.map((m) => ({
			value: m,
			label: mittelBeschriftung(m)
		}))
	];

	async function ladeBestellungen() {
		// Zwei Anfragen mit Absicht: Die Liste ist auf die neuesten Bestellungen gedeckelt
		// (sonst 2,45 MB und rund vier Sekunden auf einer gewachsenen Datenbank), die
		// Kennzahlen im Kopf rechnet der Server: die Ausgaben des Jahres und die Zahl aller
		// Bestellungen. Aus den geladenen Zeilen gerechnet, stünde dort nach dem Deckeln eine
		// zu kleine Zahl.
		const nr = ++ladeNr;
		const topf = mittel;
		try {
			const [liste, summen] = await Promise.all([
				apiGet('/api/bestellhistorie' + (topf ? `?mittel=${topf}` : '')),
				apiGet('/api/bestellhistorie/uebersicht')
			]);
			if (nr !== ladeNr) return true;
			bestellungen = liste || [];
			geladenerTopf = topf;
			if (summen) {
				uebersicht = summen;
				standBekannt = true;
			}
			ladefehler = '';
			return true;
		} catch (e) {
			// Scheitert nur das Auffrischen, bleibt die Liste stehen (die Meldung zeigt apiGet). Unter
			// einem anderen Filter stünde sonst die Liste des vorigen Topfes.
			if (nr === ladeNr && geladenerTopf !== topf) {
				bestellungen = [];
				ladefehler =
					/** @type {any} */ (e)?.message || 'Die Bestellhistorie konnte nicht geladen werden';
			}
			return false;
		} finally {
			if (nr === ladeNr) laedt = false;
		}
	}

	// Hinter einer geöffneten Bestellung bleibt die Liste, wie sie ist: Der Rückweg lädt sie neu, und
	// die Bestellung holt sich ihren Stand selbst.
	onMount(() => {
		void ladeBestellungen();
		return abonniereNeuladen('bestellstand', () => (geoeffneteId ? true : ladeBestellungen()));
	});

	// Gekappt heißt „die Liste zeigt nicht alles" — und das ist beim gefilterten Blick
	// die Zahl DIESES Topfes, nicht die aller Bestellungen. Sonst stünde unter einer
	// vollständigen Liste „Neueste 2 von 137".
	let gesamtImBlick = $derived(
		mittel === ''
			? uebersicht.gesamt
			: (uebersicht.nach_mittel?.find((/** @type {any} */ t) => t.mittel === mittel)?.gesamt ??
					bestellungen.length)
	);
	let gekappt = $derived(gesamtImBlick > bestellungen.length);
	// Die Aufteilung im Kopf: Was steckt in den Zahlen des Jahres je Topf? Nur Töpfe mit
	// Bestellungen in diesem Jahr — „ohne Zuordnung: 0,00 €" sagt nichts, was die Zeile darüber
	// nicht schon sagt.
	let aufteilung = $derived(
		(uebersicht.nach_mittel ?? []).filter((/** @type {any} */ t) => t.anzahl_im_jahr > 0)
	);
	/** @param {string} wert */
	const topfName = (wert) =>
		wert && wert in MITTEL ? `${MITTEL[/** @type {any} */ (wert)].label}` : 'ohne Zuordnung';

	/** @param {string} iso */
	function datum(iso) {
		return new Date(iso).toLocaleDateString('de-DE', {
			day: '2-digit',
			month: '2-digit',
			year: 'numeric'
		});
	}

	/**
	 * Zurück aus dem Detail lädt die Liste neu: Dort lässt sich die Bestellung bestätigen und ein
	 * neuer Bestätigungs-Link erzeugen (BestellStatusBlock), und hier stünde sonst der alte Stand.
	 */
	function zurueck() {
		appState.bestellhistorie.geoeffnet = null;
		ladeBestellungen();
	}
</script>

<!-- Liste oder Detail, nicht beides. Die Bestellung hat keine eigene Adresse, sie ist ein Zustand
     dieses Reiters. -->
{#if geoeffneteId}
	<BestellDetail bestellungId={geoeffneteId} onBack={zurueck} />
{:else}
	<div class="space-y-6">
		<!-- Beide Zahlen vom Server: Eine Bestellung hinter dem Listen-Limit bliebe sonst unsichtbar. -->
		<BestellHistorieKopf
			mailsGescheitert={uebersicht.mails_gescheitert}
			offeneBestaetigungen={uebersicht.offene_bestaetigungen}
			{standBekannt}
			jahr={uebersicht.jahr}
			betragImJahr={uebersicht.betrag_im_jahr}
			exemplareImJahr={uebersicht.exemplare_im_jahr}
			{aufteilung}
			euro={formatEuro}
			{topfName}
			{mittelFilter}
			zeigeKennzahlen={bestellungen.length > 0}
			bind:mittel={appState.bestellhistorie.topf}
			onFilterWechsel={ladeBestellungen}
		/>

		{#if laedt}
			<div class="flex justify-center py-16">
				<Ladekreis etikett="Bestellhistorie lädt" size="lg" />
			</div>
		{:else if ladefehler}
			<LadeFehler
				onerneut={ladeBestellungen}
				titel="Bestellhistorie nicht geladen"
				text={ladefehler}
			/>
		{:else if bestellungen.length === 0}
			<SuchZustand
				symbol="shopping_bag"
				titel={mittel ? 'Keine Bestellungen in diesem Topf' : 'Noch keine Bestellungen aufgegeben'}
				hinweis={mittel
					? 'Den Filter aufheben, um alle zu sehen'
					: 'Bestellungen werden hier automatisch gespeichert'}
			/>
		{:else}
			<!-- Ehrlich sagen, dass die Liste nicht alles zeigt. Ohne den Satz sucht jemand eine
		     ältere Bestellung, findet sie nicht und hält sie für gelöscht. -->
			{#if gekappt}
				<p class="text-sm text-on-surface-variant">
					Die neuesten {bestellungen.length} von {anzahlText(
						gesamtImBlick,
						'Bestellung',
						'Bestellungen'
					)}. Ältere stehen unter Berichte → Bestellberichte.
				</p>
			{/if}
			<BestellHistorieTabelle
				{bestellungen}
				euro={formatEuro}
				{datum}
				onOeffnen={(id) => (appState.bestellhistorie.geoeffnet = id)}
			/>
		{/if}
	</div>
{/if}
