<!-- @component EhemaligeTabelle — die Zeilen des Reiters „Ehemalige“. Mit `auswahl` steht vorn ein
     Kästchen je Zeile und im Kopf eins für alle angezeigten, wie bei „Aktive Leser“; ohne bleibt
     die Tabelle schmal (wer nicht löschen darf, hat für eine Auswahl keine Aktion).

     Die Maus öffnet das Profil überall in der Zeile, die Tastatur über den Namen: role="button"
     um das Kästchen wäre ein Bedienelement im Bedienelement (axe: nested-interactive). Kästchen
     und Name halten ihren Klick, wie in AktiveLeserListe. -->
<script>
	import Tabelle from '../ui/Tabelle.svelte';
	import TabelleSortierKopf from '../ui/TabelleSortierKopf.svelte';
	import Kaestchen from '../ui/Kaestchen.svelte';
	import { ausleiheGesperrt } from './sperrStatus.js';
	import { leserArtText } from './leserArt.js';
	import { mehrfachauswahl } from '../../actions/mehrfachauswahl.js';

	/** @type {{
	 *   zeilen: any[],
	 *   onSelect: (s: any) => void,
	 *   auswahl?: ReturnType<typeof import('./leserAuswahl.svelte.js').erzeugeLeserAuswahl>,
	 *   sortierung?: { spalte: string, absteigend: boolean },
	 *   onsortiere?: (spalte: string) => void
	 * }} */
	let { zeilen, onSelect, auswahl = undefined, sortierung, onsortiere } = $props();

	const markiert = $derived(auswahl ? auswahl.markierte.length : 0);
	const alleGewaehlt = $derived(zeilen.length > 0 && markiert === zeilen.length);
</script>

<div class="overflow-x-auto" {@attach mehrfachauswahl}>
	<Tabelle beschriftung="Ehemalige">
		<thead>
			<tr>
				{#if auswahl}
					<th class="w-10">
						<Kaestchen
							checked={alleGewaehlt}
							indeterminate={markiert > 0 && !alleGewaehlt}
							onchange={auswahl.alleUmschalten}
							data-auswahl-alle
							aria-label="Alle angezeigten Ehemaligen auswählen"
						/>
					</th>
				{/if}
				<TabelleSortierKopf {sortierung} {onsortiere} spalte="abgang" text="Abgang" />
				<TabelleSortierKopf {sortierung} {onsortiere} spalte="name" text="Name" />
				<th class="w-28">Art</th>
				<th>Ausweisnummer</th>
				<TabelleSortierKopf
					{sortierung}
					{onsortiere}
					spalte="ausgeliehen"
					text="Offene Ausleihen"
				/>
				<TabelleSortierKopf {sortierung} {onsortiere} spalte="sperre" text="Sperr-Status" />
			</tr>
		</thead>
		<tbody>
			{#each zeilen as s (s.id)}
				<tr onclick={() => onSelect(s)} class="cursor-pointer animate-slide-up">
					{#if auswahl}
						<td onclick={(event) => event.stopPropagation()}>
							<Kaestchen
								checked={auswahl.auswahl.has(s.id)}
								onchange={() => auswahl.umschalten(s.id)}
								aria-label="{s.vorname} {s.nachname} auswählen"
							/>
						</td>
					{/if}
					<td>{s.abgaenger_jahr || '–'}</td>
					<td>
						<button
							type="button"
							onclick={(event) => {
								event.stopPropagation();
								onSelect(s);
							}}
							aria-label="Profil von {s.vorname} {s.nachname} anzeigen"
							class="text-left text-on-surface hover:underline cursor-pointer rounded text-body-medium-emphasized"
						>
							{s.vorname}
							{s.nachname}
						</button>
					</td>
					<td>{leserArtText(s.art)}</td>
					<td class="font-mono">{s.barcode_id}</td>
					<td>
						{#if s.ausgeliehen_count > 0}
							{s.ausgeliehen_count}
							{s.ausgeliehen_count === 1 ? 'Ausleihe' : 'Ausleihen'}
							{#if s.ueberfaellig_count > 0}
								<span class="font-medium text-error">· {s.ueberfaellig_count} überfällig</span>
							{/if}
						{:else}
							<span class="text-on-surface-variant">–</span>
						{/if}
					</td>
					<td>
						{#if ausleiheGesperrt(s)}
							<span class="text-sm font-medium text-error">Sperre aktiv</span>
						{/if}
					</td>
				</tr>
			{/each}
		</tbody>
	</Tabelle>
</div>
