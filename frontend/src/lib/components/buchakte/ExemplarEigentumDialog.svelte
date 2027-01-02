<!-- @component ExemplarEigentumDialog — das Eigentum markierter Exemplare ändern. Wie in
     der bisherigen Bibliothekssoftware „Exemplardaten anpassen": markieren, einen Wert für alle setzen.

     Bauform wie „Topf der Bestellung ändern" (bestellungen/BestellMittelDialog): Modal,
     Radio-Gruppe, Pflicht-Grund, die Aktion erst mit einer Auswahl frei. M3 Dialogs:
     „Disable confirming actions until a choice is made", höchstens zwei Aktionen. Ein fehlender
     Grund sperrt nicht: Der Klick nennt ihn am Feld (ARCHITEKTUR, „Felder und Eingabe“). M3 Radio
     button: „a single selection from a list of options"; im Dialog wirkt sie erst beim
     Bestätigen. Keine Auswahl vorbelegt: Die markierten Exemplare können verschiedene Werte
     tragen, und eine Vorbelegung wäre eine Entscheidung, die niemand getroffen hat. -->
<script>
	import { tick } from 'svelte';
	import Dialog from '../ui/Dialog.svelte';
	import Button from '../ui/Button.svelte';
	import Feld from '../ui/Feld.svelte';
	import Pflichthinweis from '../ui/Pflichthinweis.svelte';
	import Radio from '../ui/Radio.svelte';
	import { apiClient, leseApiFehler } from '../../apiFetch.js';
	import { snackbars } from '../../stores/snackbars.svelte.js';
	import { erzeugeDialogAnfrage } from '../ui/dialogAnfrage.svelte.js';
	import { anzahlText } from '../../utils/format.js';
	import { MITTEL, MITTEL_REIHENFOLGE } from '../bestellungen/mittel.js';

	/**
	 * onGeaendert bekommt die Kennungen, die der Dialog geschickt hat.
	 * @type {{ open: boolean, exemplarIds: string[], onclose: () => void, onGeaendert: (ids: string[]) => Promise<void> | void }}
	 */
	let { open, exemplarIds, onclose, onGeaendert } = $props();

	/** Nichts gewählt: ''. „Vorgabe" ist ein eigener Wert, damit „nichts gewählt" frei bleibt. */
	const VORGABE = 'vorgabe';
	let gewaehlt = $state('');
	let grund = $state('');
	let sendet = $state(false);
	let verlangt = $state(false);

	$effect(() => {
		if (open) {
			gewaehlt = '';
			grund = '';
			verlangt = false;
		}
	});

	const anzahl = $derived(exemplarIds.length);
	const gesperrt = $derived(gewaehlt === '' || sendet);
	const grundFehlt = $derived(verlangt && grund.trim() === '');

	const anfrage = erzeugeDialogAnfrage(() => open);
	async function speichern() {
		if (gesperrt) return;
		verlangt = true;
		if (grund.trim() === '') {
			await tick();
			document.getElementById('eigentum-grund')?.focus();
			return;
		}
		sendet = true;
		const ids = exemplarIds;
		const lauf = anfrage.beginne();
		try {
			const res = await apiClient.put('/api/exemplare/eigentum', {
				exemplar_ids: ids,
				eigentum: gewaehlt === VORGABE ? '' : gewaehlt,
				grund: grund.trim()
			});
			if (!res.ok) {
				const text = await leseApiFehler(res, 'Fehler beim Ändern des Eigentums');
				lauf.scheitert(text, 'Nicht geändert', speichern);
				return;
			}
			const n = (await res.json())?.geaendert ?? 0;
			snackbars.addToast(
				n === 0
					? 'Eigentum war schon so eingetragen'
					: `Eigentum geändert: ${anzahlText(n, 'Exemplar', 'Exemplare')}`,
				'success'
			);
			await onGeaendert(ids);
			if (lauf.nochOffen()) onclose();
		} catch {
			lauf.scheitert('Netzwerkfehler beim Ändern des Eigentums', 'Nicht geändert', speichern);
		} finally {
			sendet = false;
		}
	}
</script>

<Dialog {open} {onclose} size="sm" beschriftetDurch="eigentum-dialog-titel">
	<div class="space-y-4 p-6">
		<h2 id="eigentum-dialog-titel" class="dialog-titel">Eigentum ändern</h2>
		<p class="text-sm leading-relaxed text-on-surface-variant">
			Gilt für {anzahl}
			{anzahl === 1 ? 'Exemplar' : 'Exemplare'}. Wirkt auf Etikett, Zugangsbuch, Abgangsbuch und
			Schadensersatz. Die Änderung wird mit Grund protokolliert.
		</p>
		<Pflichthinweis />

		<fieldset class="space-y-2">
			<legend class="text-xs font-medium text-on-surface-variant">Eigentum</legend>
			{#each MITTEL_REIHENFOLGE as m (m)}
				<label class="flex items-center gap-3 text-sm text-on-surface">
					<Radio bind:group={gewaehlt} value={m} aria-label={MITTEL[m].traeger} />
					<span>
						{MITTEL[m].traeger}
						<span class="text-on-surface-variant">· {MITTEL[m].label}</span>
					</span>
				</label>
			{/each}
			<label class="flex items-center gap-3 text-sm text-on-surface">
				<Radio bind:group={gewaehlt} value={VORGABE} aria-label="Vorgabe" />
				<span>Vorgabe <span class="text-on-surface-variant">aus Bestellung oder Titel</span></span>
			</label>
		</fieldset>

		<Feld
			id="eigentum-grund"
			etikett="Grund der Änderung"
			bind:value={grund}
			data-nimmt-scan="text"
			placeholder="z. B. Klassensatz aus LMF-Mitteln gekauft"
			aria-required="true"
			ungueltig={grundFehlt}
			hint={grundFehlt ? 'Bitte den Grund der Änderung eintragen' : ''}
		/>

		<div class="flex flex-wrap-reverse justify-end gap-2 pt-2">
			<Button variant="ghost" onclick={onclose}>Abbrechen</Button>
			<Button onclick={speichern} disabled={gesperrt}>
				{sendet ? 'Wird gespeichert …' : 'Eigentum ändern'}
			</Button>
		</div>
	</div>
</Dialog>
