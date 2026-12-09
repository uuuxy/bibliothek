<!-- @component EtikettenListe — die Tabelle der Exemplare im Etiketten-Nachdruck.

     Sie steht ohne Karte auf der Fläche wie Leserdatei, Abgänger, Medienkatalog und
     Inventur: Getrennt wird über die Kopfzeile, nicht über eine Umrandung. -->
<script>
	import Kaestchen from '../ui/Kaestchen.svelte';
	import { mehrfachauswahl } from '../../actions/mehrfachauswahl.js';
	import Tabelle from '../ui/Tabelle.svelte';
	import { formatDatum } from '../../utils/format.js';
	/** @type {{
	 *   zeilen: { barcode_id: string, titel: string, autor: string, zugang_am: string, etikett_gedruckt: boolean }[],
	 *   gewaehlt: string[],
	 *   status: 'offen' | 'erledigt' | 'alle',
	 *   onumschalten: (barcode: string) => void,
	 *   onalleUmschalten: () => void
	 * }} */
	let { zeilen, gewaehlt, status, onumschalten, onalleUmschalten } = $props();

	let alleGewaehlt = $derived(zeilen.length > 0 && gewaehlt.length === zeilen.length);

	/** @param {string} iso */
	function datum(iso) {
		return formatDatum(iso) || '–';
	}
</script>

<!-- border-separate statt collapse: Bei `collapse` gehören die Rahmen der Tabelle, nicht
     der Zelle — an einem klebenden Kopf verschwindet die Trennlinie dann beim Scrollen. -->
<!-- Ohne eigenen Überlauf: Ein Behälter mit overflow-x hält den klebenden Kopf fest, rollt aber
     nicht selbst. Schmal passt die Tabelle, weil der Titel kürzt und „Zugang“ unter 384 px fehlt. -->
<div class="@container w-full" use:mehrfachauswahl>
	<Tabelle beschriftung="Exemplare ohne Etikett" sticky>
		<thead>
			<tr>
				{#snippet kopf(/** @type {string} */ inhalt, /** @type {string} */ klasse)}
					<th class={klasse}>
						{inhalt}
					</th>
				{/snippet}
				<th class="w-12">
					<Kaestchen
						data-auswahl-alle
						aria-label="Alle auswählen"
						checked={alleGewaehlt}
						indeterminate={gewaehlt.length > 0 && !alleGewaehlt}
						onchange={onalleUmschalten}
					/>
				</th>
				{@render kopf('Titel', 'w-full text-left')}
				{@render kopf('Barcode', 'text-left whitespace-nowrap')}
				{@render kopf('Zugang', 'hidden text-right whitespace-nowrap @sm:table-cell')}
			</tr>
		</thead>
		<tbody>
			{#each zeilen as e (e.barcode_id)}
				{@const markiert = gewaehlt.includes(e.barcode_id)}
				<!-- Gewählt = secondary-container, wie überall in dieser Anwendung
				     (styles/rollen.css). -->
				<tr aria-selected={markiert}>
					<td>
						<Kaestchen
							aria-label="{e.barcode_id} von „{e.titel}“ auswählen"
							checked={markiert}
							onchange={() => onumschalten(e.barcode_id)}
						/>
					</td>
					<td class="max-w-0">
						<!-- Titel und Autor kürzen sich; die Sprechblase nennt beide ganz, wie in der
						     Ausleihliste der Leserakte. -->
						<span
							class="block truncate font-medium text-on-surface"
							data-tip={[e.titel, e.autor].filter(Boolean).join(' · ')}
						>
							{e.titel}
							<!-- Nur in den gemischten Ansichten: In „Offen" wäre der Vermerk an
							     jeder Zeile derselbe und damit ohne Aussage. -->
							{#if e.etikett_gedruckt && status !== 'erledigt'}
								<span class="ml-1.5 text-sm font-normal text-on-surface-variant">· erledigt</span>
							{/if}
						</span>
						{#if e.autor}
							<span class="block truncate text-sm text-on-surface-variant">{e.autor}</span>
						{/if}
					</td>
					<td class="font-mono whitespace-nowrap">
						{e.barcode_id}
					</td>
					<td class="hidden text-right whitespace-nowrap tabular-nums @sm:table-cell">
						{datum(e.zugang_am)}
					</td>
				</tr>
			{/each}
		</tbody>
	</Tabelle>
</div>
