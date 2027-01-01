<!-- @component LieferantDialog — einen Lieferanten anlegen oder ändern, mit denselben Feldern. Die
     Form kommt von benutzer/KontoBearbeitenDialog: mehr Felder, als ui/EingabeDialog fasst. Steht
     nur da, solange es offen ist, und gehört deshalb zu einem Lieferanten. -->
<script>
	import { tick, untrack } from 'svelte';
	import { meldeFormular } from '../../stores/verlassenSchutz.svelte.js';
	import { fehlertext } from '../../utils/fehlertext.js';
	import { nurGeaendertes } from '../../utils/geaendert.js';
	import { scanSchutz } from '../../utils/scanErkennung.js';
	import { istProzent, PROZENT_FEHLT } from '../../utils/prozent.js';
	import { erzeugeDialogAnfrage } from '../ui/dialogAnfrage.svelte.js';
	import { leererLieferant, lieferantStand } from './lieferantFormular.js';
	import Dialog from '../ui/Dialog.svelte';
	import Button from '../ui/Button.svelte';
	import Feld from '../ui/Feld.svelte';
	import Switch from '../ui/Switch.svelte';
	import Pflichthinweis from '../ui/Pflichthinweis.svelte';

	/**
	 * lieferant: der vorhandene, null legt einen neuen an. Scheitern Anlegen und Ändern, werfen sie
	 * mit dem Grund.
	 * @type {{
	 *   lieferant: import('../../stores/bestellStore.svelte.js').Supplier | null,
	 *   onAddSupplier: (lieferant: any) => Promise<any>,
	 *   onEditSupplier: (id: string, aenderung: Record<string, any>) => Promise<any>,
	 *   onclose: () => void
	 * }}
	 */
	let { lieferant: angabe, onAddSupplier, onEditSupplier, onclose } = $props();
	const lieferant = untrack(() => angabe);

	// Die Liste kann älter sein als der Lieferant: Ginge das Merkmal Hauptlieferant ungeändert aus
	// ihr zurück, nähme das Speichern es einem Händler, der es inzwischen trägt (utils/geaendert.js).
	const geladen = lieferant ? lieferantStand(lieferant) : leererLieferant();
	let formular = $state({ ...geladen });
	meldeFormular(() => Object.keys(nurGeaendertes(geladen, formular)).length > 0);

	let speichert = $state(false);
	let verlangt = $state(false);
	/** @type {HTMLFormElement | undefined} */
	let maske = $state();
	/** @type {HTMLInputElement | undefined} */
	let feldMail = $state();

	/** Was an der Adresse fehlt; eine ungeänderte geht nicht zum Server und bleibt, wie sie ist. */
	const mailFehler = $derived.by(() => {
		if (!formular.email.trim()) return 'Bitte die E-Mail-Adresse eintragen';
		const falsch = formular.email !== geladen.email && feldMail?.validity.typeMismatch;
		return falsch ? 'Das ist keine E-Mail-Adresse' : '';
	});
	// Je Feld der Grund, erst nach dem Klick: Der Dialog nennt alles, was fehlt, auf einmal.
	const fehler = $derived({
		name: verlangt && !formular.name.trim() ? 'Bitte einen Namen eintragen' : '',
		email: verlangt ? mailFehler : '',
		nummer: verlangt && !formular.customerNumber.trim() ? 'Bitte die Kundennummer eintragen' : '',
		land: verlangt && !istProzent(formular.nachlass_land) ? PROZENT_FEHLT : '',
		schultraeger: verlangt && !istProzent(formular.nachlass_schultraeger) ? PROZENT_FEHLT : ''
	});

	const anfrage = erzeugeDialogAnfrage(() => true);

	/** @param {SubmitEvent} [e] */
	async function speichere(e) {
		e?.preventDefault();
		if (speichert) return;
		verlangt = true;
		if (Object.values(fehler).some(Boolean)) {
			await tick();
			/** @type {HTMLElement | null | undefined} */ (
				maske?.querySelector('[aria-invalid="true"]')
			)?.focus();
			return;
		}
		speichert = true;
		const lauf = anfrage.beginne();
		try {
			await (lieferant
				? onEditSupplier(lieferant.id, nurGeaendertes(geladen, formular))
				: onAddSupplier({ ...formular }));
			if (lauf.nochOffen()) onclose();
		} catch (err) {
			const nicht = lieferant ? 'Nicht gespeichert' : 'Nicht angelegt';
			lauf.scheitert(fehlertext(err), nicht, speichere);
		} finally {
			speichert = false;
		}
	}
</script>

{#snippet prozent()}%{/snippet}

<Dialog open={true} {onclose} size="lg" beschriftetDurch="lieferant-titel">
	{#snippet header()}
		<h3 id="lieferant-titel" class="dialog-titel">
			{lieferant ? 'Lieferant bearbeiten' : 'Lieferant anlegen'}
		</h3>
	{/snippet}
	<!-- novalidate: Was fehlt, steht an den Feldern statt in einer Blase des Browsers. Mit gefüllten
	     Pflichtfeldern legte das Enter eines Scans den Lieferanten an. -->
	<form
		bind:this={maske}
		onsubmit={speichere}
		novalidate
		{@attach scanSchutz()}
		class="space-y-4 p-6"
	>
		<Pflichthinweis />
		<Feld
			etikett="Name"
			aria-required="true"
			bind:value={formular.name}
			ungueltig={!!fehler.name}
			hint={fehler.name}
		/>
		<Feld
			etikett="E-Mail"
			type="email"
			aria-required="true"
			bind:value={formular.email}
			bind:element={feldMail}
			ungueltig={!!fehler.email}
			hint={fehler.email || 'An diese Adresse gehen die Bestellungen'}
		/>
		<!-- Händler führen Lernmittel und Bibliothek oft als getrennte Kundenkonten; Bestellungen
		     der Schülerbücherei tragen dann die zweite Nummer (Migration 109). Auch der Nachlass
		     gilt je Topf, eine Spende rechnet wie die Schülerbücherei. -->
		<div class="grid gap-4 sm:grid-cols-2">
			<Feld
				etikett="Kundennummer"
				aria-required="true"
				bind:value={formular.customerNumber}
				ungueltig={!!fehler.nummer}
				hint={fehler.nummer}
			/>
			<Feld
				etikett="Kundennummer Schülerbücherei"
				hint="Leer lassen, wenn es dieselbe ist"
				bind:value={formular.kundennummer_schultraeger}
			/>
			<Feld
				etikett="Nachlass Lernmittel"
				type="number"
				min={0}
				max={100}
				aria-required="true"
				nachlaufend={prozent}
				bind:value={formular.nachlass_land}
				ungueltig={!!fehler.land}
				hint={fehler.land || 'Bestellungen aus dem Topf Lernmittelfreiheit'}
			/>
			<Feld
				etikett="Nachlass Schülerbücherei"
				type="number"
				min={0}
				max={100}
				aria-required="true"
				nachlaufend={prozent}
				bind:value={formular.nachlass_schultraeger}
				ungueltig={!!fehler.schultraeger}
				hint={fehler.schultraeger || 'Gilt auch für Spenden'}
			/>
		</div>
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
				bind:checked={formular.ist_hauptlieferant}
				etikett="Hauptlieferant der Schule"
			/>
		</div>
		<p class="text-xs text-on-surface-variant">
			Alle anderen Lieferanten bekommen einfach nur die Bestellmail
		</p>
		<div class="flex justify-end gap-2 pt-2">
			<Button type="button" variant="ghost" onclick={onclose}>Abbrechen</Button>
			<Button type="submit" disabled={speichert}>
				{speichert ? 'Wird gespeichert …' : lieferant ? 'Speichern' : 'Anlegen'}
			</Button>
		</div>
	</form>
</Dialog>
