<script>
	import Tabelle from '../ui/Tabelle.svelte';
	import TabelleSortierKopf, { naechsteSortierung, ordne } from '../ui/TabelleSortierKopf.svelte';
	import { ORDNUNG } from '../../utils/listenDruck.js';
	import LieferantAnlegen from './LieferantAnlegen.svelte';
	import LieferantZeile from './LieferantZeile.svelte';
	import LadeFehler from '../ui/LadeFehler.svelte';
	import { loeschenBestaetigen } from '../../stores/bestaetigung.svelte.js';

	// ladefehler: der Grund, wenn die Lieferanten nicht kamen. „Keine Lieferanten angelegt" hieße
	// sonst, es gebe keine, und lüde zum doppelten Anlegen ein. Eine Liste von vorhin bleibt stehen.
	// Ohne onErneut zeigt LadeFehler keinen Knopf.
	/**
	 * @type {{
	 *   suppliers: import('../../stores/bestellStore.svelte.js').Supplier[],
	 *   ladefehler?: string,
	 *   onErneut?: () => void,
	 *   onAddSupplier: (lieferant: Omit<import('../../stores/bestellStore.svelte.js').Supplier, 'id'>) => Promise<any>,
	 *   onEditSupplier: (id: string, aenderung: Record<string, any>) => Promise<any>,
	 *   onRemoveSupplier: (id: string) => Promise<any>
	 * }}
	 */
	let {
		suppliers,
		ladefehler = '',
		onErneut,
		onAddSupplier,
		onEditSupplier,
		onRemoveSupplier
	} = $props();

	// Vorgabe ist die Folge des Servers, der Hauptlieferant zuerst; „Lieferant“ ordnet nach dem
	// Namen. Die Liste des Bestellformulars bleibt davon unberührt.
	let sortierung = $state.raw({ spalte: '', absteigend: false });
	const geordnet = $derived(
		ordne(suppliers, sortierung, { lieferant: (a, b) => ORDNUNG.compare(a.name, b.name) })
	);

	/** @type {string|null} */
	let bearbeiteteKennung = $state(null);

	/** @type {string|null} */
	let loeschtKennung = $state(null);

	// Fragt vorher, weil „Löschen" neben „Bearbeiten" steht und nichts es zurücknimmt. Gesperrt, bis
	// die Liste nachgeladen ist: Ein zweiter Klick schickte ein zweites DELETE.
	/** @param {{ id: string, name: string }} s */
	async function loesche(s) {
		if (loeschtKennung) return;
		const folge =
			'Frühere Bestellungen behalten ihre Angaben. Der Lieferant lässt sich nicht wiederherstellen.';
		if (!(await loeschenBestaetigen(`Lieferant „${s.name}“ löschen?`, folge))) return;
		loeschtKennung = s.id;
		try {
			await onRemoveSupplier(s.id);
		} finally {
			loeschtKennung = null;
		}
	}

	// Die Zeile schließt erst, wenn gespeichert ist; sonst gingen die Änderungen mit ihr. Eine
	// andere, die jemand bis zur Antwort geöffnet hat, bleibt offen.
	/** @param {string} id @param {Record<string, any>} aenderung die seit dem Öffnen geänderten Felder */
	async function speichereAenderung(id, aenderung) {
		try {
			await onEditSupplier(id, aenderung);
		} catch {
			return;
		}
		if (bearbeiteteKennung === id) bearbeiteteKennung = null;
	}
</script>

<!-- Formular und Tabelle untereinander: Die Maske steht in den Einstellungen in der
     Detail-Spalte neben der Kategorienliste, max-w-4xl. Drei Spalten nebeneinander
     quetschten dort die Tabelle: Spaltenköpfe stießen zusammen, „Hauptlieferant" wurde
     abgeschnitten, ein Scrollbalken erschien. -->
<div class="flex flex-col gap-10">
	<LieferantAnlegen {onAddSupplier} />

	<!-- min-w-0 + eigener Scrollbereich: Ohne beides schiebt ein langer Lieferantenname die
	     Tabelle über ihre Rasterzelle hinaus (Raster-Kinder haben min-width:auto und
	     schrumpfen nicht unter ihren Inhalt). Bei 1700 px Fensterbreite stand die Tabelle mit
	     1072 px in einer 909-px-Zelle, und "Bearbeiten" lag außerhalb des Fensters. -->
	<div class="space-y-4 min-w-0">
		<h2 class="text-title-medium text-on-surface border-b border-outline-variant pb-3">
			Aktive Lieferanten
		</h2>
		{#if ladefehler && !suppliers.length}
			<LadeFehler titel="Lieferanten nicht geladen" text={ladefehler} onerneut={onErneut} />
		{:else if !suppliers.length}
			<div class="py-12 text-center text-on-surface-variant text-base">
				Keine Lieferanten angelegt
			</div>
		{:else}
			<div class="overflow-x-auto">
				<Tabelle beschriftung="Lieferanten">
					<thead>
						<tr>
							<TabelleSortierKopf
								{sortierung}
								onsortiere={(s) => (sortierung = naechsteSortierung(sortierung, s))}
								spalte="lieferant"
								text="Lieferant"
							/>
							<th>Kontakt</th>
							<th class="text-right">Aktionen</th>
						</tr>
					</thead>
					<tbody>
						{#each geordnet as s (s.id)}
							<!-- {#key}: Der Bearbeiten-Zustand beginnt mit den Werten der Zeile —
							     nicht mit denen eines früheren Bearbeitens. -->
							{#key bearbeiteteKennung === s.id}
								<LieferantZeile
									{s}
									bearbeiten={bearbeiteteKennung === s.id}
									loescht={loeschtKennung === s.id}
									onEdit={(z) => (bearbeiteteKennung = z.id)}
									onRemove={loesche}
									onSave={(aenderung) => speichereAenderung(s.id, aenderung)}
									onCancel={() => (bearbeiteteKennung = null)}
								/>
							{/key}
						{/each}
					</tbody>
				</Tabelle>
			</div>
		{/if}
	</div>
</div>
