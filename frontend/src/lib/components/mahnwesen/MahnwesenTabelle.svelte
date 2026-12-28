<script>
	import { mahnwesenStore } from '../../stores/mahnwesen.svelte.js';
	import { appState } from '../../../inventur/lib/store.svelte.js';
	import Tabelle from '../ui/Tabelle.svelte';
	import TabelleSortierKopf, { naechsteSortierung, ordne } from '../ui/TabelleSortierKopf.svelte';
	import { ORDNUNG } from '../../utils/listenDruck.js';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import LadeFehler from '../ui/LadeFehler.svelte';
	import NameZurAkte from './NameZurAkte.svelte';
	import Kaestchen from '../ui/Kaestchen.svelte';
	import Button from '../ui/Button.svelte';
	import { mehrfachauswahl } from '../../actions/mehrfachauswahl.js';
	import { gemahntSatz } from './mahnungen.js';
	import { anzahlText } from '../../utils/format.js';

	// Zuerst 50 Zeilen, „Mehr laden" die nächsten, wie im Bestandsbuch: Hunderte Zeilen auf einmal
	// halten einen langsamen Rechner spürbar an. Auswahl, Liste und Druck umfassen alle Treffer.
	// In appState, weil die Leserakte die Seite abbaut.
	const SCHRITT = 50;
	const grenze = $derived(appState.mahnlisteGezeigt);

	// Sortiert wird die ganze Liste vor den ersten 50, der Server kappt sie nicht. Wie in der
	// Leserdatei: Name nach dem Nachnamen, gleiche Werte nach dem Namen, Status nach Dringlichkeit.
	/** @param {any} a @param {any} b */
	const nachName = (a, b) =>
		ORDNUNG.compare(a.nachname ?? '', b.nachname ?? '') || ORDNUNG.compare(a.name, b.name);
	/** @type {Record<string, (a: any, b: any) => number>} */
	const SPALTE = {
		name: nachName,
		klasse: (a, b) => ORDNUNG.compare(a.klasse, b.klasse),
		ausleihen: (a, b) => a.medien.length - b.medien.length,
		status: (a, b) => b.maxTage - a.maxTage
	};
	let sortierung = $state.raw({ spalte: '', absteigend: false });
	const zeilen = $derived(ordne(mahnwesenStore.gefilterteSchueler, sortierung, SPALTE, nachName));
	/** @param {string} spalte */
	const onsortiere = (spalte) => (sortierung = naechsteSortierung(sortierung, spalte));

	// Derived state for 'Select All' checkbox
	let alleGewaehlt = $derived(
		mahnwesenStore.gefilterteSchueler.length > 0 &&
			mahnwesenStore.gewaehlteKennungen.size === mahnwesenStore.gefilterteSchueler.length
	);

	let indeterminate = $derived(
		mahnwesenStore.gewaehlteKennungen.size > 0 &&
			mahnwesenStore.gewaehlteKennungen.size < mahnwesenStore.gefilterteSchueler.length
	);

	// Toggle all
	function toggleAll() {
		if (alleGewaehlt) mahnwesenStore.waehleKeine();
		else mahnwesenStore.waehleAlle();
	}
</script>

{#if mahnwesenStore.laedt}
	<div class="flex justify-center py-20">
		<Ladekreis etikett="Mahnliste lädt" size="lg" />
	</div>
{:else if mahnwesenStore.fehler}
	<LadeFehler
		onerneut={mahnwesenStore.lade}
		titel="Mahnliste nicht geladen"
		text={mahnwesenStore.fehler}
	/>
{:else if !mahnwesenStore.daten || mahnwesenStore.klassen.length === 0}
	<div class="py-16 text-center text-base text-on-surface-variant">
		Keine überfälligen Ausleihen vorhanden
	</div>
{:else}
	<!-- Kein Kartenrahmen. Die Kontur kam mit fd863db dazu, weil der Arbeitsbereich
	     damals grau war und die Tabelle sich sonst nicht abgehoben hätte. 5a2b252 hat
	     die getönte Leinwand wieder zurückgenommen — damit ist der Grund entfallen, der
	     Rahmen aber stehen geblieben. Er war zuletzt die einzige Tabelle im Haus mit
	     Kasten: Schülerdatei, Abgänger, Medienkatalog und Inventur stehen alle
	     edge-to-edge. Getrennt wird über die Kopfzeile, nicht über eine Umrandung. -->
	<div class="w-full pb-6">
		<div class="overflow-x-auto w-full" {@attach mehrfachauswahl}>
			<Tabelle beschriftung="Überfällige Ausleihen nach Schüler" class="whitespace-nowrap">
				<thead class="font-medium">
					<tr>
						<th class="w-12 text-center">
							<Kaestchen
								data-auswahl-alle
								checked={alleGewaehlt}
								{indeterminate}
								disabled={mahnwesenStore.gefilterteSchueler.length === 0}
								onclick={toggleAll}
								aria-label="Alle überfälligen Schüler auswählen"
							/>
						</th>
						<TabelleSortierKopf {sortierung} {onsortiere} spalte="name" text="Schüler" />
						<TabelleSortierKopf {sortierung} {onsortiere} spalte="klasse" text="Klasse" />
						<TabelleSortierKopf {sortierung} {onsortiere} spalte="ausleihen" text="Ausleihen" />
						<TabelleSortierKopf {sortierung} {onsortiere} spalte="status" text="Status" />
					</tr>
				</thead>
				<tbody>
					{#each zeilen.slice(0, grenze) as schueler (schueler.schueler_id)}
						<tr aria-selected={mahnwesenStore.gewaehlteKennungen.has(schueler.schueler_id)}>
							<td class="w-12 text-center">
								<Kaestchen
									checked={mahnwesenStore.gewaehlteKennungen.has(schueler.schueler_id)}
									onclick={() => mahnwesenStore.schalteAuswahl(schueler.schueler_id)}
									aria-label="{schueler.name} auswählen"
								/>
							</td>
							<td>
								<NameZurAkte
									id={schueler.schueler_id}
									name={schueler.name}
									etikett="Profil von {schueler.name} anzeigen"
									rolle="text-body-medium-emphasized"
								/>
							</td>
							<td>
								<span class="text-sm text-on-surface-variant">
									{schueler.klasse}
								</span>
							</td>
							<td>
								<!-- Text statt Cover-Stapel: Ab drei, vier überfälligen Büchern wurde die
								     Reihe aus Miniaturen plus "+N"-Badge selbst zur Ratearbeit — welches
								     Cover zu welchem Titel gehört, war ohnehin nicht zu erkennen. Wie bei
								     Abgänger zählt hier nur, WIE VIELE es sind; die Titel stehen in der Sprechblase
								     und für den Bildschirmleser daneben. -->
								<span
									class="text-sm text-on-surface-variant"
									data-tip={schueler.medien.map((m) => m.titel).join(', ')}
								>
									{schueler.medien.length}
									{schueler.medien.length === 1 ? 'Ausleihe' : 'Ausleihen'}<span class="sr-only">
										: {schueler.medien.map((m) => m.titel).join(', ')}
									</span>
								</span>
							</td>
							<!-- Oben steht, was hinausging: wie oft und wann zuletzt ein Mahnbrief
							     gedruckt wurde. Darunter die Tage über der Frist; Farbe trägt nur die
							     Ausnahme, mehr als 14 Tage (Reiter „Eskaliert"). M3 Lists: „Use trailing
							     text for supplemental details, like a price, count, or date". -->
							<td>
								<div class="flex flex-col items-start">
									<span class="text-sm font-medium text-on-surface">
										{gemahntSatz(schueler.gemahnt, schueler.zuletztGemahnt)}
									</span>
									<span
										class="text-sm {schueler.mahnstufe === 'Mahnung'
											? 'text-error'
											: 'text-on-surface-variant'}"
									>
										{schueler.maxTage === 0
											? 'seit heute überfällig'
											: `${schueler.maxTage} ${schueler.maxTage === 1 ? 'Tag' : 'Tage'} überfällig`}
									</span>
								</div>
							</td>
						</tr>
					{/each}
					{#if mahnwesenStore.gefilterteSchueler.length === 0}
						<tr>
							<td colspan="5" class="text-center">
								Keine Treffer für den gewählten Reiter, die Klasse oder die Suche
							</td>
						</tr>
					{/if}
				</tbody>
			</Tabelle>
		</div>
		{#if grenze < mahnwesenStore.gefilterteSchueler.length}
			<div class="flex justify-center pt-2">
				<Button variant="secondary" onclick={() => (appState.mahnlisteGezeigt += SCHRITT)}>
					Mehr laden, noch {anzahlText(
						mahnwesenStore.gefilterteSchueler.length - grenze,
						'Zeile',
						'Zeilen'
					)} übrig
				</Button>
			</div>
		{/if}
	</div>
{/if}
