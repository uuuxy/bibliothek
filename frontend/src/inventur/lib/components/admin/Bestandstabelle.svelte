<script>
	import { erzeugeAuswahl } from './bestandstabelleAuswahl.svelte.js';
	import { appState } from '$lib/store.svelte.js';
	import { sortiereTitelliste } from '$lib/titelSortierung.js';
	import Tabelle from '../../../../lib/components/ui/Tabelle.svelte';
	import TabelleSortierKopf, {
		naechsteSortierung
	} from '../../../../lib/components/ui/TabelleSortierKopf.svelte';
	import AuswahlLeiste from '../../../../lib/components/ui/AuswahlLeiste.svelte';
	import BestandstabelleLeiste from '$lib/components/admin/BestandstabelleLeiste.svelte';
	import BestandstabelleZeile from '$lib/components/admin/BestandstabelleZeile.svelte';
	import Button from '../../../../lib/components/ui/Button.svelte';
	import Icon from '../../../../lib/components/ui/Icon.svelte';
	import Kaestchen from '../../../../lib/components/ui/Kaestchen.svelte';
	import Ladekreis from '../../../../lib/components/ui/Ladekreis.svelte';
	import { mehrfachauswahl } from '../../../../lib/actions/mehrfachauswahl.js';
	import { formatZahl } from '../../../../lib/utils/format.js';

	/**
	 * Eine Aktion, zu der das Recht fehlt, kommt nicht mit (TitelVerwaltung) und steht nicht da.
	 * @type {{
	 *   titelListe: any[],
	 *   laedt: boolean,
	 *   sichtLaedt?: boolean,
	 *   onOpenDetail: (book: any) => void,
	 *   onCreateNew?: () => void,
	 *   onDelete?: (ids: string[]) => Promise<void> | void,
	 *   onAssignClass?: (ids: string[]) => void,
	 *   onRetryCovers?: () => void
	 * }}
	 */
	let {
		titelListe,
		laedt,
		sichtLaedt = false,
		onOpenDetail,
		onCreateNew,
		onDelete,
		onAssignClass,
		onRetryCovers
	} = $props();

	// Auswahl für die Massenaktionen: bestandstabelleAuswahl.svelte.js. Der Effekt hält sie auf
	// dem, was in der Liste steht — sonst trifft „Löschen" nach dem Filtern Unsichtbares. Solange
	// die gewählte Sicht lädt, steht keine Liste da.
	const auswahl = erzeugeAuswahl();
	$effect(() => auswahl.angleichen(sichtLaedt ? [] : titelListe));

	/** Eine andere Suche oder Sicht beginnt mit den ersten fünfzig, und markiert ist nichts. */
	function beginneVorn() {
		auswahl.leeren();
		appState.titelGezeigt = 50;
	}

	// Ein Kästchen wählt, womit danach etwas geschieht (M3, Lists: „Selection lets users choose
	// specific items to act on“). Ohne Aktion für markierte Titel gibt es keins.
	const waehlbar = $derived(Boolean(onDelete || onAssignClass));

	// Geordnet wird die ganze Liste und erst danach auf appState.titelGezeigt gekürzt, sonst stünden
	// tausende Zeilen im Dokument: Oben steht, was in ihr vorn liegt.
	const geordnet = $derived(sortiereTitelliste(titelListe, appState.titelSortierung));
	/** @param {string} spalte */
	const sortiere = (spalte) => {
		appState.titelSortierung = naechsteSortierung(appState.titelSortierung, spalte);
	};

	// Die Markierung bleibt: Was gelöscht ist, verlässt die Liste und mit ihr die Auswahl
	// (angleichen); nach einer Ablehnung oder „Abbrechen" steht sie noch da. Solange das Löschen
	// läuft, geht kein zweiter Auftrag hinaus.
	let loescht = $state(false);
	async function loesche() {
		if (loescht || !onDelete) return;
		loescht = true;
		try {
			await onDelete(auswahl.ids);
		} finally {
			loescht = false;
		}
	}

	function ordneKlasseZu() {
		// Die Markierung bleibt auch nach dem Zuordnen: Der Dialog nimmt eine Klasse, und dieselben
		// Titel gehen oft an mehrere Klassen eines Jahrgangs.
		onAssignClass?.(auswahl.ids);
	}
</script>

<div class="w-full">
	<BestandstabelleLeiste
		titelAnzahl={titelListe.length}
		{sichtLaedt}
		onfilter={beginneVorn}
		{onCreateNew}
		{onRetryCovers}
	/>

	{#if sichtLaedt}
		<div class="flex justify-center py-32"><Ladekreis etikett="Titel laden" size="lg" /></div>
	{:else}
		<div class="overflow-x-auto" {@attach mehrfachauswahl}>
			<Tabelle beschriftung="Titel im Bestand">
				<thead class="font-medium">
					<tr>
						{#if waehlbar}
							<th class="w-10">
								<Kaestchen
									data-auswahl-alle
									aria-label="Alle Bücher auswählen"
									checked={auswahl.alleGewaehlt(titelListe)}
									indeterminate={auswahl.anzahl > 0 && !auswahl.alleGewaehlt(titelListe)}
									disabled={titelListe.length === 0}
									onclick={() => auswahl.alleUmschalten(titelListe)}
								/>
							</th>
						{/if}
						<th class="w-20">Cover</th>
						<TabelleSortierKopf
							sortierung={appState.titelSortierung}
							onsortiere={sortiere}
							spalte="titel"
							text="Titel"
						/>
						<th>Fach</th>
						<th>Jahrgang</th>
						<th>Art</th>
						<th>Standort</th>
						<TabelleSortierKopf
							sortierung={appState.titelSortierung}
							onsortiere={sortiere}
							spalte="geliehen"
							text="Zuletzt geliehen"
							class="text-right"
						/>
						<th class="text-right">Bestand</th>
						<th class="w-10"></th>
					</tr>
				</thead>

				<tbody>
					{#each geordnet.slice(0, appState.titelGezeigt) as book (book.id)}
						<BestandstabelleZeile
							titel={book}
							gewaehlt={auswahl.enthaelt(book.id)}
							{onOpenDetail}
							onToggleSelect={waehlbar ? (id) => auswahl.umschalten(id) : undefined}
						/>
					{/each}

					{#if titelListe.length === 0 && !laedt}
						<tr>
							<td colspan={waehlbar ? 10 : 9} class="text-center">Keine Titel gefunden</td>
						</tr>
					{/if}
				</tbody>
			</Tabelle>

			{#if titelListe.length > appState.titelGezeigt}
				<div class="flex justify-center p-4">
					<Button variant="secondary" onclick={() => (appState.titelGezeigt += 50)}>
						Weitere Bücher laden, noch {formatZahl(titelListe.length - appState.titelGezeigt)} übrig
					</Button>
				</div>
			{/if}
		</div>
	{/if}

	{#if auswahl.anzahl > 0}
		<AuswahlLeiste
			satz="{formatZahl(auswahl.anzahl)} ausgewählt"
			beschriftung="Aktionen für die ausgewählten Titel"
			onleeren={auswahl.leeren}
		>
			{#if onAssignClass}
				<!-- Umrandet: Mit „Löschen“ auf der roten Fläche daneben trügen sonst zwei Aktionen der
				     Leiste Gewicht (M3 Toolbars: „Avoid emphasizing more than one action at a time“). -->
				<Button variant="secondary" onclick={ordneKlasseZu}>
					<Icon name="menu_book" />
					<span>Zum Klassensatz <span class="@max-md:sr-only">hinzufügen</span></span>
				</Button>
			{/if}
			{#if onDelete}
				<Button variant="danger" onclick={loesche} disabled={loescht}>
					{#if loescht}
						<Ladekreis size="sm" farbe="aktuell" />
					{:else}
						<Icon name="delete" />
					{/if}
					Löschen
				</Button>
			{/if}
		</AuswahlLeiste>
	{/if}
</div>
