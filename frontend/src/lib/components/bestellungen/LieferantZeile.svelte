<!-- @component Eine Zeile der Lieferantentabelle — lesend oder im Bearbeiten-Zustand.

     Eigene Datei, seit die Maske eine zweite Kundennummer trägt (Schulträger, Migration
     109): Lieferanten mit beiden Zeilenformen lag über der 200-Zeilen-Marke.

     Drei Spalten mit je zwei Zeilen (M3-Listenzeile: Headline + Supporting) statt fünf
     einzeiligen: In den Einstellungen hat die Tabelle bei 1280 px nur 592 px, fünf Spalten
     brauchten gemessen 924. Name/E-Mail werden gekürzt
     (Block in der Zelle — max-width auf <td> ignoriert das Auto-Layout), der volle Text
     steht im title. -->
<script>
	import Icon from '../ui/Icon.svelte';
	import Button from '../ui/Button.svelte';
	import Switch from '../ui/Switch.svelte';
	import Feld from '../ui/Feld.svelte';
	import { untrack } from 'svelte';
	import { lieferantStand } from './lieferantFormular.js';
	import { nurGeaendertes } from '../../utils/geaendert.js';
	import { meldeFormular } from '../../stores/verlassenSchutz.svelte.js';

	/**
	 * @type {{
	 *   s: import('../../stores/bestellStore.svelte.js').Supplier,
	 *   bearbeiten: boolean,
	 *   loescht?: boolean,
	 *   onEdit: (s: any) => void,
	 *   onRemove: (s: { id: string, name: string }) => void,
	 *   onSave: (aenderung: Record<string, any>) => Promise<void>,
	 *   onCancel: () => void
	 * }}
	 */
	let { s, bearbeiten, loescht = false, onEdit, onRemove, onSave, onCancel } = $props();

	// Beim Bearbeiten IMMER den aktuellen Stand vorbelegen. Ohne den Hauptlieferanten-
	// Haken stünde beim Bearbeiten „aus" im Feld, und wer nur die E-Mail korrigiert,
	// degradierte den Hauptlieferanten still zum normalen Händler; dasselbe gilt für die
	// zweite Kundennummer. Bewusst der Anfangswert (untrack): Lieferanten hängt die
	// Zeile beim Wechsel in den Bearbeiten-Zustand neu ein ({#key}); ein Formular, das
	// dem Prop weiter folgt, verlöre die Eingabe beim nächsten Nachladen der Liste.
	//
	// Gespeichert wird nur, was sich seit diesem Stand geändert hat (utils/geaendert.js): Die
	// Liste kann älter sein als der Lieferant, und das Merkmal Hauptlieferant ginge sonst aus
	// ihr zurück, auch wenn es inzwischen ein anderer Händler trägt.
	const geladen = untrack(() => lieferantStand(s));
	let neuerName = $state(geladen.name);
	let neueEmail = $state(geladen.email);
	let neueKundennummer = $state(geladen.customerNumber);
	let neueKundennummerSchultraeger = $state(geladen.kundennummer_schultraeger);
	let istHauptlieferant = $state(geladen.ist_hauptlieferant);
	let nachlassLand = $state(geladen.nachlass_land);
	let nachlassSchultraeger = $state(geladen.nachlass_schultraeger);
	const aenderung = () =>
		nurGeaendertes(geladen, {
			name: neuerName,
			email: neueEmail,
			customerNumber: neueKundennummer,
			ist_hauptlieferant: istHauptlieferant,
			kundennummer_schultraeger: neueKundennummerSchultraeger,
			nachlass_land: nachlassLand,
			nachlass_schultraeger: nachlassSchultraeger
		});
	meldeFormular(() => bearbeiten && Object.keys(aenderung()).length > 0);
	// Die Zeile ist kein Formular, der Browser prüft min, max und required hier nicht: Ein leeres
	// Feld hieße „nicht genannt“ und bliebe still beim alten Satz, 12,5 wiese der Server ab.
	let verlangt = $state(false);
	/** @param {number | null} satz */
	const ganzerSatz = (satz) => satz !== null && Number.isInteger(satz) && satz >= 0 && satz <= 100;
	const landFalsch = $derived(verlangt && !ganzerSatz(nachlassLand));
	const schultraegerFalsch = $derived(verlangt && !ganzerSatz(nachlassSchultraeger));
	let feldLand = $state(/** @type {HTMLInputElement | undefined} */ (undefined));
	let feldSchultraeger = $state(/** @type {HTMLInputElement | undefined} */ (undefined));
	function speichere() {
		verlangt = true;
		if (!ganzerSatz(nachlassLand)) return feldLand?.focus();
		if (!ganzerSatz(nachlassSchultraeger)) return feldSchultraeger?.focus();
		onSave(aenderung());
	}
	const SATZ_FEHLT = 'Bitte eine ganze Zahl von 0 bis 100 eintragen';
</script>

{#snippet prozent()}%{/snippet}

{#if bearbeiten}
	<tr aria-selected="true" class="align-top">
		<td class="space-y-2">
			<Feld aria-label="Name" bind:value={neuerName} />
			<Switch bind:checked={istHauptlieferant} etikett="Hauptlieferant der Schule" />
		</td>
		<td class="space-y-2">
			<Feld aria-label="E-Mail" type="email" bind:value={neueEmail} />
			<Feld aria-label="Kundennummer" bind:value={neueKundennummer} />
			<Feld
				aria-label="Kundennummer Schülerbücherei"
				placeholder="Nur falls abweichend"
				bind:value={neueKundennummerSchultraeger}
			/>
			<!-- Dieselben zwei Felder wie beim Anlegen (LieferantAnlegen.svelte); sichtbar beschriftet,
			     weil zwei Prozentzahlen nebeneinander sonst nicht zu unterscheiden sind. -->
			<Feld
				etikett="Nachlass Lernmittel"
				hint={landFalsch ? SATZ_FEHLT : 'Bestellungen aus dem Topf Lernmittelfreiheit'}
				ungueltig={landFalsch}
				type="number"
				min={0}
				max={100}
				required
				nachlaufend={prozent}
				bind:element={feldLand}
				bind:value={nachlassLand}
			/>
			<Feld
				etikett="Nachlass Schülerbücherei"
				hint={schultraegerFalsch ? SATZ_FEHLT : 'Gilt auch für Spenden'}
				ungueltig={schultraegerFalsch}
				type="number"
				min={0}
				max={100}
				required
				nachlaufend={prozent}
				bind:element={feldSchultraeger}
				bind:value={nachlassSchultraeger}
			/>
		</td>
		<td class="text-right whitespace-nowrap">
			<button
				onclick={speichere}
				aria-label="Änderungen für Lieferant {s.name} speichern"
				class="text-primary cursor-pointer text-label-large mr-3"
			>
				Speichern
			</button>
			<button
				onclick={onCancel}
				aria-label="Änderungen für Lieferant {s.name} abbrechen"
				class="text-on-surface-variant cursor-pointer text-sm"
			>
				Abbrechen
			</button>
		</td>
	</tr>
{:else}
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
{/if}
