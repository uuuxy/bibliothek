<!-- @component EhemaligeListe — der Reiter „Ehemalige" der Schülerdatei: wer die
     Schule verlassen hat, Schüler laut LUSD-Import oder Versetzung bis zur Anonymisierung,
     Kollegen von Hand markiert (EhemaligKnopf). Die Abgängerliste meint die Abschlussklassen
     (noch an der Schule, Mai bis Juli); die Weggegangenen haben diese eigene Liste: dieselbe
     Serversuche wie „Aktive Leser", mit status=ehemalige. Wer Leser löschen darf, kreuzt an und
     löscht über die Leiste darunter (ehemaligeLoeschen.js). -->
<script>
	import { onMount } from 'svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import Icon from '../ui/Icon.svelte';
	import Button from '../ui/Button.svelte';
	import AuswahlLeiste from '../ui/AuswahlLeiste.svelte';
	import EhemaligeTabelle from './EhemaligeTabelle.svelte';
	import { naechsteSortierung } from '../ui/TabelleSortierKopf.svelte';
	import { erzeugeLeserAuswahl } from './leserAuswahl.svelte.js';
	import {
		loescheEhemaligeMitRueckfrage,
		meldungZumErgebnis,
		typZumErgebnis
	} from './ehemaligeLoeschen.js';
	import { snackbars } from '../../stores/snackbars.svelte.js';
	import { apiFetch, leseApiFehler } from '../../apiFetch.js';
	import { normalisiereScan } from '../../utils/scanEinordnen.js';
	import { grenzeAus, istGekappt } from '../../utils/listenGrenze.js';
	import { fehlertext } from '../../utils/fehlertext.js';
	import Suchpille from '../ui/Suchpille.svelte';
	import LadeFehler from '../ui/LadeFehler.svelte';

	/** @type {{ onSelect: (student: any) => void, rechte?: ReturnType<typeof import('./schuelerRechte.js').schuelerRechte>, suche?: string }} */
	let { onSelect, rechte = undefined, suche = $bindable('') } = $props();
	// Ankreuzen nur, wer löschen darf; Ehemalige mit Ausleihen nur mit „Leser endgültig löschen“.
	const darfLoeschen = $derived(!!rechte?.loeschen);
	const darfVerlust = $derived(!!rechte?.mitBuechernLoeschen);

	/** @type {any[]} */
	let zeilen = $state.raw([]);
	/** Die Grenze, die der Server für die geladene Liste nennt; 0, wenn keine gilt. */
	let grenze = $state(0);
	let laedt = $state(true);
	/** Leer heißt leer — ein Ladefehler heißt Ladefehler (wie im Papierkorb). */
	let ladefehler = $state('');
	// Geordnet wird am Server wie in der Leserdatei: Die Liste ist ohne Suchwort gekappt.
	let sortierung = $state.raw({ spalte: '', absteigend: false });
	// Ohne Spalte und Suchwort ordnet der Server nach „Abgang“ absteigend (leser_sortierung.go), das
	// sagt der Pfeil wie im Papierkorb; mit Suchwort stehen die besten Treffer oben.
	const angezeigt = $derived(
		sortierung.spalte || suche.trim() ? sortierung : { spalte: 'abgang', absteigend: true }
	);
	/** @type {ReturnType<typeof setTimeout> | undefined} */
	let timer;
	// Nur die jüngste Anfrage schreibt die Liste — sonst entschiede die Antwortreihenfolge.
	let ladeNr = 0;
	// Dieselbe Markierung wie bei „Aktive Leser“; sie gilt nur, was gerade dasteht.
	const gewaehlt = erzeugeLeserAuswahl(() => zeilen);
	let loescht = $state(false);

	async function loescheGewaehlte() {
		const markierte = gewaehlt.markierte;
		loescht = true;
		try {
			const ergebnis = await loescheEhemaligeMitRueckfrage(markierte, darfVerlust);
			if (!ergebnis) return;
			snackbars.addToast(meldungZumErgebnis(ergebnis, markierte), typZumErgebnis(ergebnis));
			gewaehlt.leeren();
			await lade({ still: true });
		} catch (err) {
			snackbars.addToast(fehlertext(err), 'error');
			await lade({ still: true });
		} finally {
			loescht = false;
		}
	}

	/** still: Nach dem Löschen und beim Sortieren bleibt die Liste stehen, sonst spränge die Seite nach
	 *  oben, und der Fokus fiele vom Kopf.
	 *  @param {{ still?: boolean }} [art] */
	async function lade({ still = false } = {}) {
		const nr = ++ladeNr;
		if (!still) laedt = true;
		try {
			const q = normalisiereScan(suche);
			const text = q ? `&q=${encodeURIComponent(q)}` : '';
			const { spalte, absteigend } = sortierung;
			const so = spalte ? `&sortierung=${spalte}&richtung=${absteigend ? 'ab' : 'auf'}` : '';
			const res = await apiFetch(`/api/schueler?status=ehemalige${text}${so}`);
			// Nur die jüngste Anfrage schreibt, aber sie schreibt in jedem Fall: Sonst blieben
			// nach einem gescheiterten Lauf die Treffer der vorigen Suche unter dem neuen
			// Suchtext stehen.
			// Erst gelesen, dann verglichen: Auch das Lesen des Rumpfs dauert.
			let liste = [];
			let fehler = '';
			let neueGrenze = 0;
			if (res.ok) {
				neueGrenze = grenzeAus(res);
				liste = (await res.json()) || [];
			} else fehler = await leseApiFehler(res);
			if (nr !== ladeNr) return;
			zeilen = liste;
			grenze = neueGrenze;
			ladefehler = fehler;
		} catch (err) {
			if (nr === ladeNr) {
				zeilen = [];
				grenze = 0;
				ladefehler = 'Die Ehemaligen konnten nicht geladen werden: Server nicht erreichbar';
			}
			console.error('Fehler beim Laden der Ehemaligen:', err);
		} finally {
			if (nr === ladeNr) laedt = false;
		}
	}

	/** @param {string} spalte */
	function sortiere(spalte) {
		sortierung = naechsteSortierung(angezeigt, spalte);
		lade({ still: true });
	}

	function sucheAngestossen() {
		// Eine neue Suche leert die Markierung, sonst stünde sie unsichtbar weiter da (docs/sweeps.md).
		gewaehlt.leeren();
		// Der Leerzustand gilt der Suche davor, nach der neuen Eingabe ist noch nicht gefragt.
		if (zeilen.length === 0) laedt = true;
		clearTimeout(timer);
		timer = setTimeout(lade, 250);
	}

	onMount(() => {
		lade();
		return () => clearTimeout(timer);
	});
</script>

<div class="mt-4 w-full animate-fade-in flex flex-col gap-3 border-b border-outline-variant pb-5">
	<Suchpille
		id="ehemalige-suchfeld"
		bind:wert={suche}
		platzhalter="Name oder Ausweisnummer suchen …"
		etikett="Ehemalige suchen"
		oninput={sucheAngestossen}
	/>
	<p class="text-sm text-on-surface-variant">
		Schüler stehen hier bis zum Ende der Karenzzeit und werden danach von selbst anonymisiert;
		Kollegen bleiben, bis jemand sie löscht
	</p>
	<!-- Ohne Suchwort kappt der Server die Liste (Kopf X-Grenze); dann sagt es ein Satz über der
	     Liste, mit dem Weg zum Rest, wie in der Leserdatei. -->
	{#if !laedt && !ladefehler && istGekappt(zeilen.length, grenze)}
		<p class="text-sm text-on-surface-variant">
			Die ersten {zeilen.length} Ehemaligen. Suche nach Name oder Ausweisnummer, um die übrigen zu finden.
		</p>
	{/if}
</div>

{#if laedt}
	<div class="py-12 flex justify-center items-center">
		<Ladekreis etikett="Ehemalige laden" size="lg" />
	</div>
{:else if ladefehler}
	<LadeFehler onerneut={lade} titel="Ehemalige nicht geladen" text={ladefehler} />
{:else if zeilen.length === 0}
	<div class="py-12 text-center space-y-3 animate-fade-in">
		<div
			class="w-16 h-16 rounded-full bg-surface-container-low border border-outline-variant flex items-center justify-center text-on-surface-variant mx-auto"
		>
			<Icon name="archive" groesse={40} />
		</div>
		<h3 class="text-on-surface text-title-medium">
			{suche.trim() ? 'Keine Ehemaligen gefunden' : 'Keine Ehemaligen im Archiv'}
		</h3>
	</div>
{:else}
	<div class="flex flex-col">
		<EhemaligeTabelle
			{zeilen}
			{onSelect}
			auswahl={darfLoeschen ? gewaehlt : undefined}
			sortierung={angezeigt}
			onsortiere={sortiere}
		/>
		<!-- Letztes Kind der Spalte: Die Leiste klebt unten unter ihrer Liste (AuswahlLeiste). -->
		{#if darfLoeschen && gewaehlt.markierte.length > 0}
			<AuswahlLeiste
				satz="{gewaehlt.markierte.length} ausgewählt"
				beschriftung="Aktionen für die ausgewählten Ehemaligen"
				onleeren={gewaehlt.leeren}
			>
				<Button variant="danger" onclick={loescheGewaehlte} disabled={loescht}>
					{#if loescht}
						<Ladekreis size="sm" farbe="aktuell" />
					{:else}
						<Icon name="delete" />
					{/if}
					Löschen
				</Button>
			</AuswahlLeiste>
		{/if}
	</div>
{/if}
