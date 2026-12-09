<script>
	import { erzeugeAuswahl } from './bestandstabelleAuswahl.svelte.js';
	import Tabelle from '../../../../lib/components/ui/Tabelle.svelte';
	import BestandstabelleLeiste from '$lib/components/admin/BestandstabelleLeiste.svelte';
	import BestandstabelleZeile from '$lib/components/admin/BestandstabelleZeile.svelte';
	import Button from '../../../../lib/components/ui/Button.svelte';
	import Kaestchen from '../../../../lib/components/ui/Kaestchen.svelte';
	import Ladekreis from '../../../../lib/components/ui/Ladekreis.svelte';
	import AuswahlLeiste from '../../../../lib/components/ui/AuswahlLeiste.svelte';
	import Icon from '../../../../lib/components/ui/Icon.svelte';
	import { mehrfachauswahl } from '../../../../lib/actions/mehrfachauswahl.js';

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

	// Ein Kästchen wählt, womit danach etwas geschieht (M3, Lists: „Selection lets users choose
	// specific items to act on“). Ohne Aktion für markierte Titel gibt es keins.
	const waehlbar = $derived(Boolean(onDelete || onAssignClass));

	// Performance: Begrenzung der gerenderten DOM-Elemente
	let maxVisible = $state(50);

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
		// Auswahl bleibt bestehen, bis der Dialog abgeschlossen/abgebrochen ist —
		// der Picker hält die IDs bereits über seine Prop.
		onAssignClass?.(auswahl.ids);
	}
</script>

<div class="w-full">
	<BestandstabelleLeiste
		titelAnzahl={titelListe.length}
		{sichtLaedt}
		{onCreateNew}
		{onRetryCovers}
	/>

	{#if sichtLaedt}
		<div class="flex justify-center py-32"><Ladekreis size="lg" verzoegert /></div>
	{:else}
		<div class="overflow-x-auto" use:mehrfachauswahl>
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
									onclick={() => auswahl.alleUmschalten(titelListe)}
								/>
							</th>
						{/if}
						<th class="w-20">Cover</th>
						<th>Titel</th>
						<th>Fach</th>
						<th>Jahrgang</th>
						<th>Art</th>
						<th>Standort</th>
						<th class="text-right">Zuletzt geprüft</th>
						<th class="text-right">Bestand</th>
						<th class="w-10"></th>
					</tr>
				</thead>

				<tbody>
					<!-- Die Reihenfolge kommt vom Server: nach dem Titel (GET /api/books). -->
					{#each titelListe.slice(0, maxVisible) as book (book.id)}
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

			{#if titelListe.length > maxVisible}
				<div class="flex justify-center p-4">
					<Button variant="secondary" onclick={() => (maxVisible += 50)}>
						Weitere Bücher laden, noch {titelListe.length - maxVisible} übrig
					</Button>
				</div>
			{/if}
		</div>
	{/if}

	<!-- Wie in Leserdatei und Buchakte: Die Aktionen für markierte Titel schweben unter der Liste,
	     das X hebt die Auswahl auf. Anlegen und Cover wirken nicht auf die Auswahl und bleiben oben. -->
	{#if auswahl.anzahl > 0}
		<AuswahlLeiste
			satz="{auswahl.anzahl} ausgewählt"
			beschriftung="Aktionen für die ausgewählten Titel"
			onleeren={auswahl.leeren}
		>
			{#if onAssignClass}
				<Button variant="secondary" onclick={ordneKlasseZu}>
					<Icon name="menu_book" />
					Zum Klassensatz hinzufügen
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
