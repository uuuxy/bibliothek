<!-- @component SignaturRegalTabelle — die Tabelle der Bücher einer Signatur mit sortierbaren Köpfen.
     Die Tabelle aus SignaturRegal in eigener Datei, damit beide unter 200 Zeilen bleiben; laden,
     ordnen und rollen bleibt dort. -->
<script>
	import Tabelle from '../ui/Tabelle.svelte';
	import TabelleSortierKopf from '../ui/TabelleSortierKopf.svelte';
	import { uiStore } from '../../stores/uiStore.svelte.js';
	import { appState } from '../../../inventur/lib/store.svelte.js';

	/**
	 * @type {{
	 *   buecher: any[],
	 *   sortierung: { spalte: string, absteigend: boolean },
	 *   onsortiere: (spalte: string) => void
	 * }}
	 */
	let { buecher, sortierung, onsortiere } = $props();
	const kopf = $derived({ sortierung, onsortiere });

	// Gleicher Weg wie im Medienkatalog: über appState.activeBookId, damit der
	// Deep-Link /medienkatalog/buch/{id} und der Zurück-Knopf funktionieren.
	/** @param {string} titelId */
	function oeffneBuch(titelId) {
		appState.activeBookId = titelId;
		uiStore.activeTab = 'book_detail';
	}
</script>

<Tabelle beschriftung="Bücher der Signatur">
	<thead>
		<tr>
			<TabelleSortierKopf {...kopf} spalte="signatur" text="Signatur" />
			<TabelleSortierKopf {...kopf} spalte="titel" text="Titel" />
			<TabelleSortierKopf {...kopf} spalte="autor" text="Autor" />
			<TabelleSortierKopf {...kopf} spalte="exemplare" text="Exemplare" class="text-right" />
			<TabelleSortierKopf {...kopf} spalte="verliehen" text="Verliehen" class="text-right" />
		</tr>
	</thead>
	<tbody>
		<!-- Ein Titel kann zweimal kommen: unter seiner Signatur und unter der eigenen
		     von Exemplaren, wenn beide zur Adresse gehören. -->
		{#each buecher as buch (`${buch.titel_id} ${buch.signatur}`)}
			<!-- Der Titel öffnet die Akte, nicht die Zeile: Eine Zeile mit onclick ist nur
			     mit der Maus erreichbar. -->
			<tr>
				<td class="font-mono whitespace-nowrap">{buch.signatur}</td>
				<!-- Titel und Autor brechen in Silben um, eine Zeichenfolge ohne Trennstelle
				     notfalls im Wort: So passt die Tabelle neben die Liste, ohne dass eine
				     Spalte aus dem Bild rutscht. -->
				<td class="wrap-anywhere hyphens-auto">
					<button
						type="button"
						onclick={() => oeffneBuch(buch.titel_id)}
						class="cursor-pointer text-left hover:underline"
					>
						{buch.titel}
					</button>
				</td>
				<td class="wrap-anywhere hyphens-auto">{buch.autor || '–'}</td>
				<td class="text-right">{buch.exemplare}</td>
				<td class="text-right">{buch.verliehen}</td>
			</tr>
		{/each}
	</tbody>
</Tabelle>
