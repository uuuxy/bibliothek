<!--
  @component
  AktiveLeserListe

  Diese Komponente rendert die Liste der aktiven Leser mit Filter- und Sortierfunktionen.
  Sie zeigt ein Profilbild, den Namen, die Art, die Klasse, die Anzahl der ausgeliehenen
  Bücher und den Status an.

  Die Spalte „Art": Das Kollegium steht in derselben Liste, und ein Kollege hat keine
  Klasse. Ohne die Art stünde er da wie ein Schüler, bei dem die Klasse fehlt.
-->
<script>
	import Icon from '../ui/Icon.svelte';
	import Tabelle from '../ui/Tabelle.svelte';
	import TabelleSortierKopf from '../ui/TabelleSortierKopf.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import Kaestchen from '../ui/Kaestchen.svelte';
	import { mehrfachauswahl } from '../../actions/mehrfachauswahl.js';
	import LadeFehler from '../ui/LadeFehler.svelte';
	import { ausleiheGesperrt } from './sperrStatus.js';
	import LeserAvatar from './LeserAvatar.svelte';
	import { leserArtText, istKollegium } from './leserArt.js';

	/**
	 * @typedef {Object} Props
	 * @property {any[]} leserListe
	 * @property {boolean} laedt
	 * @property {string} [ladefehler]  gescheiterter Abruf — dann steht hier kein leeres
	 *   Verzeichnis, sondern der Grund (die Suche der Leserdatei setzt ihn)
	 * @property {() => void} [onErneut]
	 * @property {(s: any) => void} onSelectStudent
	 * @property {Set<string>} [auswahl]    markierte Leser-IDs (Ausweis-Stapeldruck)
	 * @property {(id: string) => void} [onToggle]
	 * @property {() => void} [onToggleAlle]
	 * @property {{ spalte: string, absteigend: boolean }} [sortierung]  gewählte Spalte;
	 *   ohne onsortiere bleiben die Köpfe unsortierbar (Kiosk, Abgänger, Vormerkung)
	 * @property {(spalte: string) => void} [onsortiere]
	 */
	/** @type {Props} */
	let {
		leserListe = [],
		laedt = false,
		ladefehler = '',
		onErneut,
		onSelectStudent = () => {},
		auswahl = new Set(),
		onToggle,
		onToggleAlle,
		sortierung = { spalte: '', absteigend: false },
		onsortiere
	} = $props();

	// Die Auswahlspalte erscheint nur, wenn der Aufrufer sie auch verarbeitet. So bleibt
	// die Liste woanders (Kiosk, Abgänger) unverändert schmal.
	const auswaehlbar = $derived(typeof onToggle === 'function');
	// Das Kästchen zählt nur, was dasteht: Ein Leser, der beim Nachladen wegfiel, ist nicht markiert.
	const markiert = $derived(leserListe.filter((/** @type {any} */ s) => auswahl.has(s.id)).length);
	const alleGewaehlt = $derived(leserListe.length > 0 && markiert === leserListe.length);
	const teilweise = $derived(markiert > 0 && !alleGewaehlt);
</script>

{#snippet statusBadge(s)}
	<div class="inline-flex items-center justify-end gap-1.5 py-1">
		{#if s.ueberfaellig_count > 0}
			<span class="w-1.5 h-1.5 rounded-full bg-error animate-pulse" aria-hidden="true"></span>
			<span class="text-body-medium-emphasized text-error">Überfällig</span>
		{:else if ausleiheGesperrt(s)}
			<span class="w-1.5 h-1.5 rounded-full bg-warning" aria-hidden="true"></span>
			<span class="text-body-medium-emphasized text-warning">Gesperrt</span>
		{:else}
			<span class="w-1.5 h-1.5 rounded-full bg-success" aria-hidden="true"></span>
			<span class="text-body-medium-emphasized text-success">Alles ok</span>
		{/if}
	</div>
{/snippet}

<div class="w-full">
	{#if laedt}
		<div class="py-16 flex justify-center items-center">
			<Ladekreis etikett="Verzeichnis lädt" size="lg" />
		</div>
	{:else if ladefehler}
		<LadeFehler onerneut={onErneut} titel="Verzeichnis nicht geladen" text={ladefehler} />
	{:else if leserListe.length === 0}
		<div class="py-16 text-center text-base text-on-surface-variant">
			Keine Leser im Verzeichnis gefunden
		</div>
	{:else}
		<div class="overflow-x-auto w-full text-left" use:mehrfachauswahl>
			<Tabelle beschriftung="Leserinnen und Leser">
				<thead class="text-title-small">
					<tr>
						{#if auswaehlbar}
							<th class="w-10">
								<Kaestchen
									data-auswahl-alle
									checked={alleGewaehlt}
									indeterminate={teilweise}
									onchange={onToggleAlle}
									aria-label="Alle angezeigten Leser für den Ausweisdruck auswählen"
								/>
							</th>
						{/if}
						<th class="w-16">Foto</th>
						<TabelleSortierKopf {sortierung} {onsortiere} spalte="name" text="Name" />
						<th class="w-28">Art</th>
						<TabelleSortierKopf
							{sortierung}
							{onsortiere}
							spalte="klasse"
							text="Klasse"
							class="w-24"
						/>
						<TabelleSortierKopf
							{sortierung}
							{onsortiere}
							spalte="ausgeliehen"
							text="Geliehene Bücher"
							class="w-44 text-right"
						/>
						<th class="w-36 text-right">Status</th>
						<th class="w-10"></th>
					</tr>
				</thead>
				<tbody>
					{#each leserListe as s, _i (_i)}
						<!-- Die Maus öffnet das Profil überall in der Zeile (wie die Bestandstabelle), die
						     Tastatur über den Namen: role="button" um das Kästchen wäre ein Bedienelement im
						     Bedienelement (axe: nested-interactive). Kästchen und Name halten ihren Klick. -->
						<tr class="group cursor-pointer" onclick={() => onSelectStudent(s)}>
							{#if auswaehlbar}
								<td onclick={(event) => event.stopPropagation()}>
									<Kaestchen
										checked={auswahl.has(s.id)}
										onchange={() => onToggle?.(s.id)}
										aria-label="{s.vorname} {s.nachname} für den Ausweisdruck auswählen"
									/>
								</td>
							{/if}
							<td><LeserAvatar leser={s} /></td>
							<td class="text-body-medium-emphasized">
								<button
									type="button"
									onclick={(event) => {
										event.stopPropagation();
										onSelectStudent(s);
									}}
									aria-label="Profil von {s.vorname} {s.nachname} anzeigen, {istKollegium(s)
										? leserArtText(s.art)
										: `Klasse ${s.klasse || 'unbekannt'}`}"
									class="text-left text-on-surface hover:underline cursor-pointer rounded text-body-medium-emphasized"
								>
									{s.vorname}
									{s.nachname}
								</button>
								<!-- Ein Kollege aus der Selbstanmeldung hat noch keine Ausweisnummer. Das
								     gehört hingeschrieben: Eine leere Zeile sähe nach einem Anzeigefehler
								     aus, und ohne Nummer lässt sich kein Ausweis drucken. -->
								<div
									class="text-sm text-on-surface-variant font-normal mt-0.5 {s.barcode_id
										? 'font-mono'
										: 'italic'}"
								>
									{s.barcode_id || 'ohne Ausweis'}
								</div>
							</td>
							<td>{leserArtText(s.art)}</td>
							<td class="font-medium">
								{#if istKollegium(s)}
									<span class="text-on-surface-variant" aria-label="keine Klasse">–</span>
								{:else}
									{s.klasse ? `Kl. ${s.klasse}` : 'Klasse unbekannt'}
								{/if}
							</td>
							<td class="text-right">
								<span
									class="inline-flex items-center px-2 py-0.5 rounded-full text-label-medium {s.ausgeliehen_count >
									0
										? 'bg-primary-container text-on-primary-container'
										: 'bg-surface-container text-on-surface-variant'}"
								>
									{s.ausgeliehen_count || 0}
								</span>
							</td>
							<td class="text-right">
								{@render statusBadge(s)}
							</td>
							<td class="text-right">
								<Icon
									name="chevron_right"
									class="text-on-surface-variant opacity-0 group-hover:opacity-100 transition-opacity ml-auto"
								/>
							</td>
						</tr>
					{/each}
				</tbody>
			</Tabelle>
		</div>
	{/if}
</div>
