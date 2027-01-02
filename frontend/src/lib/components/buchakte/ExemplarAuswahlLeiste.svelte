<!-- @component ExemplarAuswahlLeiste — die Leiste der Buchakte und des Bücherstapels, sobald
     Exemplare markiert sind, mit den Dialogen, die sie öffnet: Signatur, Standort und Eigentum ändern,
     dazu Löschen. Die Leiste ist ui/AuswahlLeiste; die Dialoge stehen neben ihr, nicht in ihr, damit ihr
     Schleier über der ganzen Seite liegt. -->
<script>
	import ExemplarEigentumDialog from './ExemplarEigentumDialog.svelte';
	import ExemplarStandortDialog from './ExemplarStandortDialog.svelte';
	import ExemplarSignaturDialog from './ExemplarSignaturDialog.svelte';
	import AuswahlLeiste from '../ui/AuswahlLeiste.svelte';
	import Button from '../ui/Button.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import Icon from '../ui/Icon.svelte';

	/**
	 * markiert: die Kennungen der markierten Exemplare; alleMarkiert blendet „Alle auswählen“ aus;
	 * titel und kuerzel gehen an den Dialog der Signatur; loeschtAlle: Das Löschen aller markierten
	 * läuft. onGeaendert bekommt die geänderten Kennungen, nach Signatur und Standort dazu die neuen Werte
	 * der Exemplare. offen: welcher Dialog gerade offen ist.
	 * @type {{
	 *   markiert: string[], alleMarkiert: boolean, titel: any, kuerzel?: Record<string, string>,
	 *   darfBearbeiten: boolean, darfLoeschen: boolean, loeschtAlle: boolean,
	 *   onalle: () => void, onleeren: () => void, onloeschen: () => void,
	 *   onGeaendert: (ids: string[], stellen?: any[]) => Promise<void> | void,
	 *   offen?: 'signatur' | 'standort' | 'eigentum' | null
	 * }}
	 */
	let {
		markiert,
		alleMarkiert,
		titel,
		kuerzel,
		darfBearbeiten,
		darfLoeschen,
		loeschtAlle,
		onalle,
		onleeren,
		onloeschen,
		onGeaendert,
		offen = $bindable(null)
	} = $props();

	const schliesse = () => (offen = null);
</script>

<!-- M3 Selection/Toolbars: die gemeinsame schwebende Leiste unter der Liste, wie auf der
     Pflegeseite der Schlagworte. -->
{#if markiert.length > 0 && (darfBearbeiten || darfLoeschen)}
	<AuswahlLeiste
		satz="{markiert.length} ausgewählt"
		beschriftung="Aktionen für die ausgewählten Exemplare"
		{onleeren}
	>
		{#if !alleMarkiert}
			<Button variant="ghost" onclick={onalle}>Alle auswählen</Button>
		{/if}
		<!-- M3 Toolbars: „Avoid emphasizing more than one action at a time" — Gewicht trägt
		     „Löschen“ auf der roten Fläche; die drei Änderungen öffnen erst einen Dialog und stehen
		     umrandet wie in der Auswahl der Bestandstabelle. Ihre Türen verlangen edit_copies. -->
		{#if darfBearbeiten}
			<Button variant="secondary" onclick={() => (offen = 'signatur')}>
				<span>Signatur <span class="@max-md:sr-only">ändern</span></span>
			</Button>
			<Button variant="secondary" onclick={() => (offen = 'standort')}>
				<span>Standort <span class="@max-md:sr-only">ändern</span></span>
			</Button>
			<Button variant="secondary" onclick={() => (offen = 'eigentum')}>
				<span>Eigentum <span class="@max-md:sr-only">ändern</span></span>
			</Button>
		{/if}
		{#if darfLoeschen}
			<Button variant="danger" onclick={onloeschen} disabled={loeschtAlle}>
				{#if loeschtAlle}
					<Ladekreis size="sm" farbe="aktuell" />
				{:else}
					<Icon name="delete" />
				{/if}
				Löschen
			</Button>
		{/if}
	</AuswahlLeiste>
{/if}

<ExemplarSignaturDialog
	open={offen === 'signatur'}
	exemplarIds={markiert}
	{titel}
	{kuerzel}
	onclose={schliesse}
	{onGeaendert}
/>
<ExemplarStandortDialog
	open={offen === 'standort'}
	exemplarIds={markiert}
	onclose={schliesse}
	{onGeaendert}
/>
<ExemplarEigentumDialog
	open={offen === 'eigentum'}
	exemplarIds={markiert}
	onclose={schliesse}
	{onGeaendert}
/>
