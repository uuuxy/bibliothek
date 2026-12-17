<!-- @component BescheideKopf — der Kopf der Bescheide im Mahnwesen und die Ordnung ihrer Zeilen.

     Eine eigene Datei, damit BescheideTabelle unter 200 Zeilen bleibt. Sortiert wird im Browser:
     Der Server liefert mit Absicht die dringenden und neuesten 500 Bescheide, und eine Spalte soll
     diese Auswahl ordnen, nicht ändern. Die Forderungen ohne Bescheid bleiben vorn. -->
<script module>
	import { ORDNUNG } from '../../utils/listenDruck.js';
	import { ordne } from '../ui/TabelleSortierKopf.svelte';
	import { bescheidStatus } from './bescheidStatus.js';

	/** Wie in der Leserdatei: nach dem Nachnamen. @param {any} a @param {any} b */
	const nachName = (a, b) =>
		ORDNUNG.compare(a.nachname ?? '', b.nachname ?? '') ||
		ORDNUNG.compare(a.schueler_name ?? '', b.schueler_name ?? '');
	/** @param {string} iso */
	const zeit = (iso) => Date.parse(iso) || 0;
	const ohneDatum = () => '';

	/** @type {Record<string, (a: any, b: any) => number>} */
	const BESCHEID = {
		referenz: (a, b) => ORDNUNG.compare(a.referenznummer, b.referenznummer),
		name: nachName,
		betrag: (a, b) => a.gesamtbetrag - b.gesamtbetrag,
		frist: (a, b) => zeit(a.frist_bis) - zeit(b.frist_bis),
		stand: (a, b) => bescheidStatus(a, ohneDatum).rang - bescheidStatus(b, ohneDatum).rang
	};
	// Eine Forderung ohne Bescheid hat weder Nummer noch Frist. Im Stand steht vorn, was noch
	// einen Bescheid des Landes braucht.
	/** @type {Record<string, (a: any, b: any) => number>} */
	const FORDERUNG = {
		name: nachName,
		betrag: (a, b) => a.summe - b.summe,
		stand: (a, b) => Number(b.land) - Number(a.land)
	};

	/**
	 * @param {any[]} ausstehend Forderungen ohne Bescheid
	 * @param {any[]} zeilen Bescheide
	 * @param {{ spalte: string, absteigend: boolean }} sortierung
	 */
	export function ordneBescheide(ausstehend, zeilen, sortierung) {
		return {
			ausstehend: ordne(ausstehend, sortierung, FORDERUNG, nachName),
			zeilen: ordne(zeilen, sortierung, BESCHEID, nachName)
		};
	}
</script>

<script>
	import TabelleSortierKopf from '../ui/TabelleSortierKopf.svelte';

	/** @type {{ sortierung: { spalte: string, absteigend: boolean }, onsortiere: (spalte: string) => void }} */
	let { sortierung, onsortiere } = $props();
</script>

<thead class="font-medium">
	<tr>
		<TabelleSortierKopf {sortierung} {onsortiere} spalte="referenz" text="Referenz-Nr." />
		<TabelleSortierKopf {sortierung} {onsortiere} spalte="name" text="Schüler" />
		<TabelleSortierKopf
			{sortierung}
			{onsortiere}
			spalte="betrag"
			text="Betrag"
			class="text-right"
		/>
		<TabelleSortierKopf {sortierung} {onsortiere} spalte="frist" text="Frist" />
		<TabelleSortierKopf {sortierung} {onsortiere} spalte="stand" text="Stand" />
		<th class="text-right">Nächster Schritt</th>
	</tr>
</thead>
