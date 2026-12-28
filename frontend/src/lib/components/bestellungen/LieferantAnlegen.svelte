<!-- @component „Lieferant anlegen“: das Formular über der Lieferantentabelle (Lieferanten.svelte).

     Eigene Datei, seit die Maske den Nachlass je Topf trägt (Migration 212): Lieferanten mit
     Formular und Tabelle lag über der 200-Zeilen-Marke. -->
<script>
	import Button from '../ui/Button.svelte';
	import Switch from '../ui/Switch.svelte';
	import Feld from '../ui/Feld.svelte';
	import Pflichthinweis from '../ui/Pflichthinweis.svelte';
	import { scanSchutz } from '../../utils/scanErkennung.js';
	import { meldeFormular } from '../../stores/verlassenSchutz.svelte.js';

	/**
	 * @type {{ onAddSupplier: (lieferant: Omit<import('../../stores/bestellStore.svelte.js').Supplier, 'id'>) => Promise<any> }}
	 */
	let { onAddSupplier } = $props();

	// Die Vorgaben der Spalten lieferanten.nachlass_land und nachlass_schultraeger (Migration 212):
	// Das Formular zeigt sie, damit jeder Satz vor dem Speichern zu sehen ist.
	const VORGABE_LAND = 12;
	const VORGABE_SCHULTRAEGER = 10;

	let newName = $state('');
	let newEmail = $state('');
	let newCustNum = $state('');
	let newCustNumSchultraeger = $state('');
	let newIstHaupt = $state(false);
	let nachlassLand = $state(VORGABE_LAND);
	let nachlassSchultraeger = $state(VORGABE_SCHULTRAEGER);
	meldeFormular(
		() =>
			[newName, newEmail, newCustNum, newCustNumSchultraeger].some((f) => f !== '') ||
			nachlassLand !== VORGABE_LAND ||
			nachlassSchultraeger !== VORGABE_SCHULTRAEGER
	);

	let legtAn = $state(false);

	// Geleert wird erst nach dem Anlegen: Weist der Server ab, bleibt die Eingabe zum Berichtigen
	// stehen (die Meldung zeigt apiFetch). Ein zweiter Klick in der Zeit legte denselben
	// Lieferanten noch einmal an.
	/** @param {SubmitEvent} e */
	async function speichere(e) {
		e.preventDefault();
		if (legtAn) return;
		legtAn = true;
		try {
			await onAddSupplier({
				name: newName,
				email: newEmail,
				customerNumber: newCustNum,
				ist_hauptlieferant: newIstHaupt,
				kundennummer_schultraeger: newCustNumSchultraeger,
				nachlass_land: nachlassLand,
				nachlass_schultraeger: nachlassSchultraeger
			});
		} catch {
			return;
		} finally {
			legtAn = false;
		}
		newName = '';
		newEmail = '';
		newCustNum = '';
		newCustNumSchultraeger = '';
		newIstHaupt = false;
		nachlassLand = VORGABE_LAND;
		nachlassSchultraeger = VORGABE_SCHULTRAEGER;
	}
</script>

{#snippet prozent()}%{/snippet}

<div class="space-y-4 max-w-md">
	<h2 class="text-title-medium text-on-surface border-b border-outline-variant pb-3">
		Lieferant anlegen
	</h2>
	<!-- Mit gefüllten Pflichtfeldern legte das Enter eines Scans den Lieferanten an. -->
	<form onsubmit={speichere} {@attach scanSchutz()} class="space-y-4 text-sm">
		<Pflichthinweis />
		<Feld id="n" etikett="Name" bind:value={newName} required />
		<Feld id="e" etikett="E-Mail" type="email" bind:value={newEmail} required />
		<Feld id="c" etikett="Kundennummer" bind:value={newCustNum} required />
		<!-- Händler führen Lernmittel und Bibliothek oft als getrennte Kundenkonten; Bestellungen
		     der Schülerbücherei tragen dann diese Nummer, leer heißt dieselbe (Migration 109). -->
		<Feld
			id="cs"
			etikett="Kundennummer Schülerbücherei"
			hint="Leer lassen, wenn es dieselbe ist"
			bind:value={newCustNumSchultraeger}
		/>
		<!-- Der Händler gewährt je Topf einen eigenen Nachlass; die Bestellung rechnet ihn vom
		     Ladenpreis ab. Eine Spende rechnet wie die Schülerbücherei. -->
		<Feld
			id="nl"
			etikett="Nachlass Lernmittel"
			hint="Bestellungen aus dem Topf Lernmittelfreiheit"
			type="number"
			min={0}
			max={100}
			required
			nachlaufend={prozent}
			bind:value={nachlassLand}
		/>
		<Feld
			id="ns"
			etikett="Nachlass Schülerbücherei"
			hint="Gilt auch für Spenden"
			type="number"
			min={0}
			max={100}
			required
			nachlaufend={prozent}
			bind:value={nachlassSchultraeger}
		/>
		<!-- Ein Schalter für eine Tatsache: Der Hauptlieferant beklebt, ist vorausgewählt und bekommt
		     den Bestelllink. Drei Haken erlaubten den Bestelllink ohne Bekleben (Migration 066). -->
		<div class="flex items-start justify-between gap-4 border-t border-outline-variant pt-4">
			<label for="ist-hauptlieferant" class="cursor-pointer text-sm">
				<span class="block text-on-surface text-body-medium-emphasized">
					Hauptlieferant der Schule
				</span>
				<span class="mt-0.5 block text-xs text-on-surface-variant">
					Beim Bestellen vorausgewählt. Bekommt statt der reinen Bestellmail einen Link: wählt
					darüber große oder kleine Etiketten, beklebt die Bücher selbst und bestätigt damit die
					Bestellung. Die Bestätigung erscheint automatisch in der Bestellhistorie. Seine Bücher
					stehen deshalb nicht auf der Nachdruck-Liste. Es kann immer nur einer sein; der bisherige
					wird zum normalen Händler.
				</span>
			</label>
			<Switch
				id="ist-hauptlieferant"
				bind:checked={newIstHaupt}
				etikett="Hauptlieferant der Schule"
			/>
		</div>
		<p class="text-xs text-on-surface-variant">
			Alle anderen Lieferanten bekommen einfach nur die Bestellmail
		</p>
		<Button type="submit" size="lg" class="w-full sm:w-auto" disabled={legtAn}>
			{legtAn ? 'Wird gespeichert …' : 'Lieferanten speichern'}
		</Button>
	</form>
</div>
