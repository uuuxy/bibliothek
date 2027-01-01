<script>
	import Tabelle from '../ui/Tabelle.svelte';
	import TabelleSortierKopf, { naechsteSortierung, ordne } from '../ui/TabelleSortierKopf.svelte';
	import { ORDNUNG } from '../../utils/listenDruck.js';
	import LieferantDialog from './LieferantDialog.svelte';
	import LieferantZeile from './LieferantZeile.svelte';
	import Button from '../ui/Button.svelte';
	import Icon from '../ui/Icon.svelte';
	import LadeFehler from '../ui/LadeFehler.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import SuchZustand from '../ui/SuchZustand.svelte';
	import { loeschenBestaetigen } from '../../stores/bestaetigung.svelte.js';

	// laedt: Die erste Antwort steht noch aus. ladefehler: der Grund, wenn die Lieferanten nicht kamen.
	// „Keine Lieferanten angelegt" hieße sonst beide Male, es gebe keine, und lüde zum doppelten
	// Anlegen ein. Eine Liste von vorhin bleibt stehen.
	// Ohne onErneut zeigt LadeFehler keinen Knopf.
	/**
	 * @type {{
	 *   suppliers: import('../../stores/bestellStore.svelte.js').Supplier[],
	 *   laedt?: boolean,
	 *   ladefehler?: string,
	 *   onErneut?: () => void,
	 *   onAddSupplier: (lieferant: any) => Promise<any>,
	 *   onEditSupplier: (id: string, aenderung: Record<string, any>) => Promise<any>,
	 *   onRemoveSupplier: (id: string) => Promise<any>
	 * }}
	 */
	let {
		suppliers,
		laedt = false,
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

	// Das offene Fenster und sein Lieferant; ohne Lieferant legt es einen an.
	let fenster = $state.raw(
		/** @type {{ lieferant: typeof suppliers[number] | null } | null} */ (null)
	);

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
</script>

<!-- min-w-0 + eigener Scrollbereich: Ohne beides schiebt ein langer Lieferantenname die
     Tabelle über ihre Rasterzelle hinaus (Raster-Kinder haben min-width:auto und
     schrumpfen nicht unter ihren Inhalt). Bei 1700 px Fensterbreite stand die Tabelle mit
     1072 px in einer 909-px-Zelle, und "Bearbeiten" lag außerhalb des Fensters. -->
<div class="min-w-0 space-y-4">
	{#if ladefehler && !suppliers.length}
		<!-- Ohne die Liste kein „Lieferant anlegen“: Der Händler steht womöglich schon darin. -->
		<LadeFehler titel="Lieferanten nicht geladen" text={ladefehler} onerneut={onErneut} />
	{:else if laedt && !suppliers.length}
		<div class="flex justify-center py-16">
			<Ladekreis etikett="Lieferanten laden" size="lg" />
		</div>
	{:else}
		<Button onclick={() => (fenster = { lieferant: null })}>
			<Icon name="add" />
			Lieferant anlegen
		</Button>
		{#if !suppliers.length}
			<SuchZustand symbol="local_shipping" titel="Keine Lieferanten angelegt" />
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
							<LieferantZeile
								{s}
								loescht={loeschtKennung === s.id}
								onEdit={(lieferant) => (fenster = { lieferant })}
								onRemove={loesche}
							/>
						{/each}
					</tbody>
				</Tabelle>
			</div>
		{/if}
	{/if}
</div>

{#if fenster}
	<LieferantDialog
		lieferant={fenster.lieferant}
		{onAddSupplier}
		{onEditSupplier}
		onclose={() => (fenster = null)}
	/>
{/if}
