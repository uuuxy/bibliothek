<!-- @component Schlagworte — der Reiter „Schlagworte“ unter „Systematik & Schlagworte“. Eine freie
     Liste bleibt wie in der bisherigen Bibliothekssoftware durch Pflege brauchbar: Jede Zeile ist ein Wort mit seiner Titelzahl
     (SchlagwortTabelle); Umbenennen, Zusammenführen und Verweis anlegen öffnen einen Dialog
     (SchlagwortPflegeDialog), Löschen fragt mit der Zahl der Titel nach, der Schalter setzt die
     Filter-Markierung für das Portal. Markierte Zeilen löscht die AuswahlLeiste auf einmal, über
     dieselbe Tür wie das Löschen aus dem Menü. Die Regeln (kein Verweis als Filter, keine Kette …)
     stehen im Server; die Seite bietet nur an, was dort erlaubt ist. -->
<script>
	import { onMount } from 'svelte';
	import { SvelteSet } from 'svelte/reactivity';
	import { apiPut, apiPost } from '../../apiFetch.js';
	import { snackbars } from '../../stores/snackbars.svelte.js';
	import { loeschenBestaetigen } from '../../stores/bestaetigung.svelte.js';
	import { anzahlText, formatZahl } from '../../utils/format.js';
	import AuswahlLeiste from '../ui/AuswahlLeiste.svelte';
	import Button from '../ui/Button.svelte';
	import Icon from '../ui/Icon.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import LadeFehler from '../ui/LadeFehler.svelte';
	import Suchpille from '../ui/Suchpille.svelte';
	import SchlagwortPflegeDialog from './SchlagwortPflegeDialog.svelte';
	import SchlagwortTabelle from './SchlagwortTabelle.svelte';
	import { loeschFrage, loeschErgebnis, zaehlSatz } from './schlagwortPflege.js';
	import { erzeugeSchlagwortPflegeListe } from './schlagwortPflegeListe.svelte.js';

	/** @typedef {import('./schlagwortPflege.js').SchlagwortZeile} Zeile */

	// Gesucht wird am Server über alle Wörter (schlagwortPflegeListe.svelte.js); die
	// Antwort bringt höchstens 200 Zeilen und sagt, wie viele zur Suche passen.
	const pflege = erzeugeSchlagwortPflegeListe();
	const liste = $derived(pflege.liste);
	let auftrag = $state(
		/** @type {{ art: 'umbenennen' | 'zusammenfuehren' | 'verweis', zeile: Zeile } | null} */ (null)
	);

	const sichtbar = $derived(liste?.zeilen ?? []);

	// Markiert zählt nur, was zu sehen ist (wie leserAuswahl.svelte.js); eine neue Suche leert die
	// Markierung (docs/sweeps.md, „Unsichtbar markiert“).
	const auswahl = new SvelteSet();
	const markiert = $derived(sichtbar.filter((z) => auswahl.has(z.id)));
	/** @param {string} id */
	function umschalten(id) {
		if (!auswahl.delete(id)) auswahl.add(id);
	}
	function alleUmschalten() {
		const alle = markiert.length === sichtbar.length;
		auswahl.clear();
		if (!alle) for (const z of sichtbar) auswahl.add(z.id);
	}

	onMount(pflege.lade);

	/** @param {Zeile} z @param {string} id */
	function waehle(z, id) {
		if (id === 'loeschen') loeschen([z]);
		else auftrag = { art: /** @type {any} */ (id), zeile: z };
	}

	/** @param {Zeile[]} gewaehlt - eins aus dem Menü oder die markierten */
	async function loeschen(gewaehlt) {
		const frage = loeschFrage(gewaehlt);
		if (!(await loeschenBestaetigen(frage.titel, frage.text))) return;
		try {
			const ids = gewaehlt.map((z) => z.id);
			const antwort = await apiPost('/api/schlagworte/loeschen', { ids });
			snackbars.addToast(loeschErgebnis(gewaehlt, antwort), 'success');
			for (const id of ids) auswahl.delete(id);
		} catch {
			// Meldung kam bereits aus apiPost; gelöscht ist nichts (alle oder keins). Neu laden
			// zeigt, was ein anderer inzwischen geändert hat.
		}
		await pflege.lade();
	}

	/** @param {Zeile} z @param {boolean} an */
	async function setzeFilter(z, an) {
		// Die Zeile zieht mit dem Schalter mit (die Zählung stimmt sofort) und springt bei einem
		// Fehler zurück; das Neuladen danach bringt den gespeicherten Stand.
		z.ist_filter = an;
		try {
			await apiPut(`/api/schlagworte/${z.id}/filter`, { ist_filter: an });
		} catch {
			z.ist_filter = !an; // Meldung kam bereits aus apiPut.
		}
		await pflege.lade();
	}
</script>

<div class="flex flex-col gap-4 pt-4">
	<Suchpille
		id="schlagworte-suchfeld"
		bind:wert={pflege.suche}
		oninput={() => {
			auswahl.clear();
			pflege.angestossen();
		}}
		etikett="Schlagwort suchen"
		platzhalter="Schlagwort suchen …"
	/>

	{#if pflege.ladeFehler}
		<LadeFehler
			titel="Schlagworte nicht geladen"
			text="Die Liste der Schlagworte konnte nicht abgerufen werden"
			onerneut={pflege.lade}
		/>
	{:else if !liste}
		<div class="flex justify-center py-8"><Ladekreis etikett="Schlagworte laden" size="lg" /></div>
	{:else if liste.gesamt === 0}
		<p class="text-sm text-on-surface-variant">
			Noch keine Schlagworte. Sie entstehen am Titel, im Buchformular und beim Bestellen.
		</p>
	{:else}
		<!-- Die Leiste der Markierung gehört mittig unter die Tabelle: beide in derselben Spalte. -->
		<div class="flex w-full max-w-4xl flex-col gap-4">
			<div class="flex flex-col gap-1">
				<!-- So hoch wie die Zeile mit dem Knopf im Reiter „Signaturen“. -->
				<h2 class="flex min-h-9 items-center text-lg text-on-surface">
					{anzahlText(liste.gesamt - liste.verweise, 'Schlagwort', 'Schlagworte')}
				</h2>
				<p class="text-sm text-on-surface-variant">{zaehlSatz(liste)}</p>
				<details class="group text-sm">
					<summary
						class="w-fit cursor-pointer list-none text-label-large text-primary hover:underline"
					>
						<span class="group-open:hidden">Mehr zu Verweisen und Filtern</span>
						<span class="hidden group-open:inline">Weniger</span>
					</summary>
					<div class="mt-2 flex flex-col gap-2 text-on-surface-variant">
						<p>
							Ein Verweis leitet eine Schreibweise auf ein Wort: Wer am Titel „Tierfantasy“
							einträgt, bekommt „Fantasy“. Umbenennen und Zusammenführen lassen die alte
							Schreibweise als Verweis stehen; wer das nicht will, wählt es im Dialog ab.
						</p>
						<p>
							Die als Filter markierten Wörter stehen in „Mein Portal“ unter „Reservieren & Melden“
							als Filter, sobald ein Titel mit dem Wort im öffentlichen Katalog steht. Lernmittel
							stehen dort nicht. Gesucht wird über alle Wörter und Verweise, markiert oder nicht.
						</p>
					</div>
				</details>
			</div>

			<!-- Die Kappung steht über der ersten Zeile wie in Leserdatei und Bestellhistorie: Unter
			     200 Zeilen sähe sie nur, wer bis ans Ende scrollt. -->
			{#if liste.treffer > sichtbar.length}
				<p class="text-sm text-on-surface-variant">
					{sichtbar.length} von {formatZahl(liste.treffer)} angezeigt, die Suche grenzt ein
				</p>
			{/if}
			<SchlagwortTabelle
				zeilen={sichtbar}
				{auswahl}
				onumschalten={umschalten}
				onalle={alleUmschalten}
				onfilter={setzeFilter}
				onwahl={waehle}
				sortierung={pflege.sortierung}
				onsortiere={pflege.sortiere}
			/>

			<!-- Nach der neuen Eingabe ist noch nicht gefragt: Der Satz gälte der Suche davor. -->
			{#if !pflege.sucht && liste.treffer === 0}
				<p class="text-sm text-on-surface-variant">Kein Schlagwort passt zur Suche</p>
			{/if}
			{#if markiert.length > 0}
				<AuswahlLeiste
					satz="{markiert.length} ausgewählt"
					beschriftung="Aktionen für die ausgewählten Schlagworte"
					onleeren={() => auswahl.clear()}
				>
					<Button variant="danger" onclick={() => loeschen(markiert)}>
						<Icon name="delete" />
						Löschen
					</Button>
				</AuswahlLeiste>
			{/if}
		</div>
	{/if}
</div>

<SchlagwortPflegeDialog {auftrag} onclose={() => (auftrag = null)} onfertig={pflege.lade} />
