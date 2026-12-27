<!-- @component EtikettenNachdruck — findet Exemplare, deren Barcode-Etikett nie gedruckt
     wurde, und übergibt sie an den Etikettendruck.

     Der Anlass: Eine Lieferung kann im System freigegeben sein, ohne dass die Etiketten
     je aus dem Drucker kamen — der Hinweis nach dem Wareneingang wird weggeklickt, und
     danach führte kein Weg mehr zu genau diesen Exemplaren zurück. Man hätte jeden Titel
     einzeln suchen müssen, ohne zu wissen, welche es überhaupt sind.

     Kein zweiter Druckweg: Die Auswahl geht in dieselbe druckWarteschlange, die auch der
     Wareneingang benutzt, und wird vom Etikettendruck nebenan gesetzt.

     Eine Aktionszeile unter der Suche, in der der gefüllte Knopf immer die Aktion der
     gewählten Stufe trägt: ein Ort für Aktionen, in jeder Stufe erreichbar. -->
<script>
	import { onMount } from 'svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import { apiGet, apiPost } from '../../apiFetch.js';
	import { druckWarteschlange } from '../../stores/druckWarteschlange.svelte.js';
	import { snackbars } from '../../stores/snackbars.svelte.js';
	import { uiStore } from '../../stores/uiStore.svelte.js';
	import Icon from '../ui/Icon.svelte';
	import Button from '../ui/Button.svelte';
	import Segmente from '../ui/Segmente.svelte';
	import AuswahlLeiste from '../ui/AuswahlLeiste.svelte';
	import Suchpille from '../ui/Suchpille.svelte';
	import LadeFehler from '../ui/LadeFehler.svelte';
	import { fehlertext } from '../../utils/fehlertext.js';
	import { normalisiereScan } from '../../utils/scanEinordnen.js';
	import EtikettenListe, { ordneEtiketten } from './EtikettenListe.svelte';
	import { anzahlText, formatZahl } from '../../utils/format.js';

	// Ohne onUebergeben fehlt der Reiter „Buch-Etiketten“ (DruckCenter.svelte): Dann gibt es keinen
	// Weg in den Druck, und die Knöpfe dorthin fehlen, statt Erfolg zu melden.
	/** @type {{ onUebergeben?: () => void }} */
	let { onUebergeben } = $props();

	/** @type {{ barcode_id: string, titel: string, autor: string, zugang_am: string, etikett_gedruckt: boolean }[]} */
	let offen = $state.raw([]);
	let laedt = $state(true);
	let ladefehler = $state(''); // Grund, wenn die Liste nicht kam
	let suche = $state('');
	let arbeitet = $state(false);
	let ordnung = $state.raw({ spalte: 'zugang', absteigend: true }); // gilt auch für den Bogen

	// Wie viele Exemplare der Filter insgesamt trifft: Die Liste ist bei 300 gedeckelt
	// (etikettenOffenLimit), und ohne die Gesamtzahl verbände nichts die Zahl am Reiter mit
	// den 300 Zeilen darunter.
	let gesamt = $state(0);

	// Welche Exemplare die Liste zeigt: 'offen' (Vorgabe), 'erledigt' oder 'alle'. Erledigte zu
	// zeigen ist der Weg zurück: Blieb der Bogen im Drucker stecken, gelten Exemplare als erledigt,
	// ohne dass ein Etikett existiert.
	let status = $state(/** @type {'offen' | 'erledigt' | 'alle'} */ ('offen'));
	/** @type {ReturnType<typeof setTimeout> | undefined} */
	let sucheTimer;

	/** Barcodes der angehakten Zeilen. */
	let gewaehlt = $state(/** @type {string[]} */ ([]));

	// Laufende Nummer der Abfrage: Die langsamere Antwort überschriebe sonst die schnellere.
	let lauf = 0;

	async function laden({ still = false } = {}) {
		const meiner = ++lauf;
		if (!still) laedt = true;
		ladefehler = '';
		try {
			const q = normalisiereScan(suche);
			// Von Hand statt URLSearchParams: Die Lint-Regel verlangte sonst die reaktive Variante.
			const teile = [];
			if (q) teile.push(`q=${encodeURIComponent(q)}`);
			if (status !== 'offen') teile.push(`status=${status}`);
			const anhang = teile.length > 0 ? `?${teile.join('&')}` : '';

			// Beide Wege tragen dieselben Filter — sonst nennt die Fußzeile eine Zahl aus
			// einer anderen Menge als die Zeilen darüber. Der Zähler darf scheitern, ohne
			// die Liste mitzureißen: Er ist die Beschriftung, nicht der Inhalt.
			const zaehlerP = apiGet(`/api/exemplare/etiketten-offen/anzahl${anhang}`).catch(() => null);
			const liste = (await apiGet(`/api/exemplare/etiketten-offen${anhang}`)) || [];
			const zaehler = await zaehlerP;
			if (meiner !== lauf) return;

			offen = liste;
			gesamt = zaehler?.anzahl ?? liste.length;
			// Nachgeladen zählt nur, was noch in der Liste steht (docs/sweeps.md, „Unsichtbar markiert“).
			const sichtbar = new Set(offen.map((e) => e.barcode_id));
			gewaehlt = gewaehlt.filter((b) => sichtbar.has(b));
		} catch (err) {
			if (meiner !== lauf) return;
			console.error('Offene Etiketten konnten nicht geladen werden', err);
			ladefehler = fehlertext(err);
		} finally {
			if (meiner === lauf) laedt = false;
		}
	}

	onMount(() => {
		// Ein Verweis aus der Bestellhistorie bringt den Titel mit. Sofort zurücksetzen,
		// sonst klebt der Filter am nächsten Aufruf der Liste, und der Benutzer sucht den
		// Grund für eine halbleere Ansicht.
		if (uiStore.requestedEtikettenFilter) {
			suche = uiStore.requestedEtikettenFilter;
			uiStore.requestedEtikettenFilter = null;
		}
		laden();
	});

	function sucheAngestossen() {
		gewaehlt = []; // eine neue Suche leert die Markierung wie der Wechsel der Stufe
		if (offen.length === 0) laedt = true; // nach der neuen Eingabe ist noch nicht gefragt
		clearTimeout(sucheTimer);
		sucheTimer = setTimeout(laden, 300);
	}

	/** @param {'offen'|'erledigt'|'alle'} neu */
	function stufeWechseln(neu) {
		status = neu;
		gewaehlt = [];
		laden();
	}

	/** @param {string} barcode */
	function umschalten(barcode) {
		gewaehlt = gewaehlt.includes(barcode)
			? gewaehlt.filter((b) => b !== barcode)
			: [...gewaehlt, barcode];
	}

	function alleUmschalten() {
		gewaehlt = gewaehlt.length === offen.length ? [] : offen.map((e) => e.barcode_id);
	}

	/** Die angehakten Zeilen, getrennt nach dem, was mit ihnen möglich ist. */
	let gewaehltOffen = $derived(
		offen.filter((e) => gewaehlt.includes(e.barcode_id) && !e.etikett_gedruckt)
	);
	let gewaehltErledigt = $derived(
		offen.filter((e) => gewaehlt.includes(e.barcode_id) && e.etikett_gedruckt)
	);

	function uebergeben() {
		const auswahl = ordneEtiketten(offen, ordnung).filter((e) => gewaehlt.includes(e.barcode_id));
		if (auswahl.length === 0) return;
		druckWarteschlange.copies = auswahl.map((e) => ({
			barcode_id: e.barcode_id,
			titel: e.titel,
			autor: e.autor
		}));
		snackbars.addToast(
			`${anzahlText(auswahl.length, 'Etikett', 'Etiketten')} im Druck übernommen`,
			'success'
		);
		onUebergeben?.();
	}

	/**
	 * Von Hand als gedruckt vermerken — OHNE zu drucken.
	 *
	 * Für den Fall, dass die Etiketten anderswo entstanden sind: aus dem Altsystem, von
	 * Hand geschrieben, oder weil der Lieferant beklebt geliefert hat und die Einstellung
	 * beim Bestellen noch nicht gesetzt war.
	 */
	async function alsGedrucktMarkieren() {
		await vermerken(
			'/api/exemplare/etiketten-gedruckt',
			gewaehltOffen.map((e) => e.barcode_id),
			(n) => `${formatZahl(n)} als erledigt vermerkt`
		);
	}

	/**
	 * Den Vermerk zurücknehmen — der eigentliche Notfallweg.
	 *
	 * Der Druck wird gegengebucht, sobald das PDF erzeugt ist; ob das Etikett wirklich aus
	 * dem Gerät kam, weiss das Programm nicht. Nach einem Papierstau stehen die Exemplare
	 * also als erledigt da, ohne Etikett am Buch.
	 */
	async function wiederOeffnen() {
		await vermerken(
			'/api/exemplare/etiketten-zuruecksetzen',
			gewaehltErledigt.map((e) => e.barcode_id),
			(n) => `${formatZahl(n)} wieder als offen vermerkt`
		);
	}

	/**
	 * @param {string} pfad
	 * @param {string[]} barcodes
	 * @param {(anzahl: number) => string} meldung
	 */
	async function vermerken(pfad, barcodes, meldung) {
		if (barcodes.length === 0 || arbeitet) return;
		arbeitet = true;
		try {
			const daten = await apiPost(pfad, { barcode_ids: barcodes });
			snackbars.addToast(meldung(daten?.markiert ?? daten?.zurueckgesetzt ?? 0), 'success');
			await Promise.all([laden({ still: true }), uiStore.fetchOffeneEtiketten()]);
		} catch {
			/* apiPost meldet jeden Fehler selbst, mit dem Grund */
		} finally {
			arbeitet = false;
		}
	}

	/**
	 * Die eine Aktion, die der gefüllte Knopf trägt. Sie folgt der Stufe: In „Erledigt"
	 * gibt es nichts zu drucken, dort ist das Zurückholen der Hauptweg.
	 */
	let hauptaktion = $derived(
		status === 'erledigt'
			? {
					anzahl: gewaehltErledigt.length,
					text: 'wieder als offen vermerken',
					leer: 'Wieder als offen vermerken',
					tun: wiederOeffnen
				}
			: {
					anzahl: gewaehlt.length,
					text: 'an den Druck übergeben',
					leer: 'An den Druck übergeben',
					tun: uebergeben
				}
	);
</script>

<div class="no-print animate-fade-in w-full">
	<div class="flex flex-col gap-4 border-b border-outline-variant pb-4">
		<Suchpille
			id="etiketten-suchfeld"
			bind:wert={suche}
			oninput={sucheAngestossen}
			platzhalter="Titel oder Barcode eingeben …"
			etikett="Exemplare filtern"
		/>

		<div class="flex flex-wrap items-center gap-3">
			<!-- Vorgabe „Offen": Die Ansicht heisst „Fehlende Etiketten" und soll ohne Zutun
			     genau das zeigen; die anderen Stufen sind Notfall-Werkzeug. -->
			<Segmente
				etikett="Welche Exemplare"
				wert={status}
				onwahl={(w) => stufeWechseln(/** @type {'offen'|'erledigt'|'alle'} */ (w))}
				optionen={[
					{ wert: 'offen', text: 'Offen' },
					{ wert: 'erledigt', text: 'Erledigt' },
					{ wert: 'alle', text: 'Alle' }
				]}
			/>
		</div>
	</div>
	{#if laedt}
		<div class="flex justify-center py-16"><Ladekreis etikett="Exemplare laden" size="lg" /></div>
	{:else if ladefehler}
		<!-- Nicht „Für alle Exemplare wurden Etiketten gedruckt": Die Liste kam nicht. -->
		<LadeFehler titel="Exemplare nicht geladen" text={ladefehler} onerneut={laden} />
	{:else if offen.length === 0}
		<div class="py-16 text-center text-on-surface-variant">
			{#if suche.trim() && status === 'erledigt'}
				Kein erledigtes Exemplar passt zu „{suche.trim()}“
			{:else if suche.trim() && status === 'alle'}
				Kein Exemplar passt zu „{suche.trim()}“
			{:else if suche.trim()}
				Kein Exemplar ohne Etikett passt zu „{suche.trim()}“
			{:else if status === 'erledigt'}
				Noch kein Exemplar als erledigt vermerkt
			{:else if status === 'alle'}
				Keine Exemplare im Bestand
			{:else}
				Für alle Exemplare wurden Etiketten gedruckt
			{/if}
		</div>
	{:else}
		<!-- ÜBER der Liste, nicht darunter: Die Zeile sagt, dass hier nur ein Ausschnitt
		     steht, und unter 300 Zeilen liest sie niemand. -->
		<p class="py-3 text-sm text-on-surface-variant">
			{#if gesamt > offen.length}
				Die neuesten {formatZahl(offen.length)} von {anzahlText(gesamt, 'Exemplar', 'Exemplaren')}.
				Suche nach Titel oder Barcode, um die übrigen zu finden.
			{:else}
				{anzahlText(offen.length, 'Exemplar', 'Exemplare')}
			{/if}
		</p>
		<EtikettenListe
			zeilen={offen}
			{gewaehlt}
			{status}
			bind:sortierung={ordnung}
			onumschalten={umschalten}
			onalleUmschalten={alleUmschalten}
		/>
		{#if gewaehlt.length > 0}
			<!-- Unten wie in Buchakte und Wareneingang (docs/sweeps.md, Toolbars): Wer markiert,
			     scrollt durch die Liste, ein Knopf oben wäre dann aus dem Bild. -->
			<AuswahlLeiste
				satz="{formatZahl(gewaehlt.length)} ausgewählt"
				beschriftung="Aktionen für die ausgewählten Exemplare"
				onleeren={() => (gewaehlt = [])}
			>
				{#if status === 'erledigt' || onUebergeben}
					<Button onclick={hauptaktion.tun} disabled={hauptaktion.anzahl === 0 || arbeitet}>
						<Icon name={status === 'erledigt' ? 'undo' : 'print'} />
						{hauptaktion.anzahl === 0
							? hauptaktion.leer
							: `${formatZahl(hauptaktion.anzahl)} ${hauptaktion.text}`}
					</Button>
				{/if}
				<!-- Die Nebenwege als Text-Button neben dem gefüllten (M3 Buttons: „The text button style
				     should be used for the lowest priority actions“). -->
				{#if status !== 'erledigt' && gewaehltOffen.length > 0}
					<Button
						variant="ghost"
						disabled={arbeitet}
						onclick={alsGedrucktMarkieren}
						data-tip="Etikett ist schon am Buch, z. B. vom Lieferanten oder aus dem Altsystem"
					>
						<Icon name="ink_eraser" />
						{formatZahl(gewaehltOffen.length)} als erledigt vermerken
					</Button>
				{/if}
				{#if status !== 'erledigt' && gewaehltErledigt.length > 0}
					<Button
						variant="ghost"
						disabled={arbeitet}
						onclick={wiederOeffnen}
						data-tip="Etikett fehlt doch, z. B. nach einem Papierstau"
					>
						<Icon name="undo" />
						{formatZahl(gewaehltErledigt.length)} wieder als offen vermerken
					</Button>
				{/if}
				{#if status === 'erledigt' && gewaehltErledigt.length > 0 && onUebergeben}
					<Button variant="ghost" disabled={arbeitet} onclick={uebergeben}>
						<Icon name="print" />
						{formatZahl(gewaehltErledigt.length)} noch einmal drucken
					</Button>
				{/if}
			</AuswahlLeiste>
		{/if}
	{/if}
</div>
