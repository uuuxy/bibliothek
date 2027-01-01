<!-- @component Eine Zeile der Lieferantentabelle; bearbeitet wird im Fenster (LieferantDialog).

     Drei Spalten mit je zwei Zeilen (M3-Listenzeile: Headline + Supporting) statt fünf
     einzeiligen: In den Einstellungen hat die Tabelle bei 1280 px nur 592 px, fünf Spalten
     brauchten gemessen 924. Name/E-Mail werden gekürzt
     (Block in der Zelle — max-width auf <td> ignoriert das Auto-Layout), der volle Text
     steht im title. -->
<script>
	import Icon from '../ui/Icon.svelte';
	import Button from '../ui/Button.svelte';

	/**
	 * @type {{
	 *   s: import('../../stores/bestellStore.svelte.js').Supplier,
	 *   loescht?: boolean,
	 *   onEdit: (s: any) => void,
	 *   onRemove: (s: { id: string, name: string }) => void
	 * }}
	 */
	let { s, loescht = false, onEdit, onRemove } = $props();
</script>

<tr>
	<td>
		<span
			class="block max-w-52 truncate text-on-surface text-body-medium-emphasized"
			data-tip={s.name}
		>
			{s.name}
		</span>
		<!-- Nur die Abweichung wird benannt: „Bestellmail" in jeder Zeile wäre
		     Rauschen. Auffallen soll die eine Zeile, die anders ist. -->
		{#if s.ist_hauptlieferant}
			<span
				class="block text-body-small-emphasized text-on-surface"
				data-tip="Vorausgewählt beim Bestellen, bekommt den Bestelllink, wählt dort die Etikettengröße, bestätigt und beklebt die Bücher selbst"
			>
				Hauptlieferant
			</span>
		{:else}
			<span class="block text-xs text-on-surface-variant">nur Bestellmail</span>
		{/if}
	</td>
	<td>
		<span class="block max-w-60 truncate" data-tip={s.email}>{s.email}</span>
		<span class="block text-xs text-on-surface-variant whitespace-nowrap">
			Kd.-Nr. {s.customerNumber || '–'}
			<!-- Die zweite Nummer nur, wenn es sie gibt — sonst gilt dieselbe. -->
			{#if s.kundennummer_schultraeger}
				· Schülerbücherei {s.kundennummer_schultraeger}
			{/if}
		</span>
	</td>
	<!-- Symbolknöpfe mit Sprechblase wie in den Zeilen von Gmail und Drive; 16 px Abstand,
	     damit sich die Trefferflächen nicht berühren. -->
	<td class="text-right whitespace-nowrap">
		<div class="inline-flex items-center gap-4">
			<Button
				variant="symbol"
				size="sm"
				onclick={() => onEdit(s)}
				data-tip="Bearbeiten"
				aria-label="Lieferant {s.name} bearbeiten"
			>
				<Icon name="edit" />
			</Button>
			<Button
				variant="symbol"
				size="sm"
				loeschen
				onclick={() => onRemove(s)}
				disabled={loescht}
				data-tip="Löschen"
				aria-label="Lieferant {s.name} löschen"
			>
				<Icon name="delete" />
			</Button>
		</div>
	</td>
</tr>
