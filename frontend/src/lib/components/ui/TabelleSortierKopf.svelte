<!-- @component TabelleSortierKopf — eine sortierbare Kopfzelle für ui/Tabelle.

     Ein eigenes Bauteil, weil die Frage bei jeder Liste wiederkommt und jede eigene Fassung
     ein eigenes Rezept wäre.

     Die Zelle selbst trägt nur Layout (Breite, Ausrichtung); das Aussehen kommt aus dem
     <style> von Tabelle.svelte, die Ratsche frontend-hygiene-tabellen prüft das. Bedient
     wird über einen echten <button> in der Zelle: Ein klickbares <th> ohne Knopf erreicht
     die Tastatur nicht.

     `aria-sort` sitzt an der Zelle, nicht am Knopf — so verlangt es ARIA, und nur so
     liest ein Screenreader „aufsteigend sortiert" beim Betreten der Spalte.

     Ohne `onsortiere` ist das Bauteil ein gewöhnlicher Kopf: Ein Pfeil, der nichts tut,
     wäre schlimmer als keiner. -->
<script module>
	import { ORDNUNG } from '../../utils/listenDruck.js';

	/**
	 * Die Ordnung nach einem Klick auf einen Spaltenkopf: fremde Spalte → aufsteigend, dieselbe →
	 * Richtung umdrehen. Kein dritter Zustand „unsortiert“: Eine Liste ist immer irgendwie sortiert,
	 * und ein Klick, der die Ordnung wegnimmt, verwirrt mehr als er hilft.
	 * @param {{ spalte: string, absteigend: boolean }} jetzt
	 * @param {string} spalte
	 */
	export const naechsteSortierung = (jetzt, spalte) => ({
		spalte,
		absteigend: jetzt.spalte === spalte && !jetzt.absteigend
	});

	/**
	 * Ordnet eine Liste, die ganz im Browser liegt, nach der gewählten Spalte. Die Richtung gilt
	 * nur für die Spalte; gleiche Werte ordnet `danach` immer aufsteigend, wie die Leserdatei am
	 * Server. Ohne bekannte Spalte bleibt die Liste, wie sie ist.
	 * @template T
	 * @param {T[]} liste
	 * @param {{ spalte: string, absteigend: boolean }} sortierung
	 * @param {Record<string, (a: NoInfer<T>, b: NoInfer<T>) => number>} spalten
	 * @param {(a: NoInfer<T>, b: NoInfer<T>) => number} [danach]
	 * @returns {T[]}
	 */
	export function ordne(liste, sortierung, spalten, danach = () => 0) {
		const vergleiche = spalten[sortierung.spalte];
		if (!vergleiche) return liste;
		const richtung = sortierung.absteigend ? -1 : 1;
		return [...liste].sort((a, b) => richtung * vergleiche(a, b) || danach(a, b));
	}

	/**
	 * Der Vergleich für die Spalte, nach der der Server die Liste schon geordnet hat: Die Vorgabe
	 * bleibt genau seine Reihenfolge, auch bei leeren und gleichen Werten, umgedreht ihr Spiegel.
	 * `absteigend`: Der Server hat absteigend geordnet; seine Reihenfolge steht dann beim Pfeil
	 * nach unten.
	 * @template T
	 * @param {T[]} liste
	 * @param {boolean} [absteigend]
	 * @returns {(a: T, b: T) => number}
	 */
	export function wieGeliefert(liste, absteigend = false) {
		const stelle = new Map(liste.map((zeile, i) => [zeile, i]));
		const richtung = absteigend ? -1 : 1;
		return (a, b) => richtung * ((stelle.get(a) ?? 0) - (stelle.get(b) ?? 0));
	}

	/**
	 * Ordnet Leser wie die Leserdatei am Server: nach dem Nachnamen, dann dem Vornamen.
	 * @param {{ nachname?: string, vorname?: string }} a
	 * @param {{ nachname?: string, vorname?: string }} b
	 */
	export const nachNamen = (a, b) =>
		ORDNUNG.compare(a.nachname ?? '', b.nachname ?? '') ||
		ORDNUNG.compare(a.vorname ?? '', b.vorname ?? '');
</script>

<script>
	import Icon from './Icon.svelte';

	/**
	 * @type {{
	 *   spalte: string,
	 *   text: string,
	 *   sortierung?: { spalte: string, absteigend: boolean },
	 *   onsortiere?: (spalte: string) => void,
	 *   class?: string
	 * }}
	 */
	let {
		spalte,
		text,
		sortierung = { spalte: '', absteigend: false },
		onsortiere,
		class: klasse = ''
	} = $props();

	const aktiv = $derived(sortierung.spalte === spalte);
	const ariaSortierung = $derived(
		!aktiv ? 'none' : sortierung.absteigend ? 'descending' : 'ascending'
	);
	// Was der nächste Klick TUT, steht im Titel — nicht, was gerade gilt. „Nach Name
	// sortieren" an einer schon sortierten Spalte wäre eine Lüge über den Knopf.
	const titel = $derived(
		!aktiv
			? `Nach ${text} sortieren`
			: sortierung.absteigend
				? `Nach ${text} aufsteigend sortieren`
				: `Nach ${text} absteigend sortieren`
	);
</script>

{#if !onsortiere}
	<th class={klasse}>{text}</th>
{:else}
	<th class={klasse} aria-sort={ariaSortierung}>
		<button
			type="button"
			onclick={() => onsortiere(spalte)}
			data-tip={titel}
			aria-label={titel}
			class="inline-flex cursor-pointer items-center gap-1 rounded-sm"
		>
			{text}
			{#if !aktiv}
				<!-- Der Doppelpfeil sagt „hier kann man sortieren", ohne eine Richtung zu
				     behaupten. Ohne Symbol sähe die Spalte aus wie eine gewöhnliche. -->
				<Icon name="unfold_more" groesse={18} class="opacity-50" />
			{:else if sortierung.absteigend}
				<Icon name="arrow_downward" groesse={18} class="text-primary" />
			{:else}
				<Icon name="arrow_upward" groesse={18} class="text-primary" />
			{/if}
		</button>
	</th>
{/if}
