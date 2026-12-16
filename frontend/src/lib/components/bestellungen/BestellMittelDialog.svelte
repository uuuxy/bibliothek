<!-- @component Der Rückweg für den Topf einer Bestellung — Dialog mit Auswahl und
     Pflicht-Grund.

     Ohne ihn stünde eine Bestellung im falschen Topf für die Berichte, die nach Topf
     rechnen, dauerhaft im falschen Block, und Alt-Bestellungen „ohne Zuordnung" blieben es
     für immer. Der Dialog ändert nur die
     eigene Zuordnung: Das Anschreiben, das der Händler bekommen hat, bleibt, wie es
     rausging. Deshalb ist der Grund Pflicht, und der Eingriff steht im Verwaltungsprotokoll.

     Bauform wie der Storno-Dialog der Gebühren (LeserGebuehrenKarte): Modal, Radio-Gruppe,
     ein Feld für den Grund. Gesperrt nur, solange der Topf unverändert ist (noch keine Wahl);
     ein fehlender Grund nennt sich beim Klick am Feld (ARCHITEKTUR, „Felder und Eingabe“). -->
<script>
	import { tick, untrack } from 'svelte';
	import Dialog from '../ui/Dialog.svelte';
	import Button from '../ui/Button.svelte';
	import Feld from '../ui/Feld.svelte';
	import Pflichthinweis from '../ui/Pflichthinweis.svelte';
	import Radio from '../ui/Radio.svelte';
	import { apiClient, leseApiFehler, FRIST_MAILVERSAND_MS } from '../../apiFetch.js';
	import { snackbars } from '../../stores/snackbars.svelte.js';
	import { erzeugeDialogAnfrage } from '../ui/dialogAnfrage.svelte.js';
	import { MITTEL, MITTEL_REIHENFOLGE, mittelBeschriftung } from './mittel.js';

	/**
	 * @type {{
	 *   open: boolean,
	 *   bestellungId: string,
	 *   aktuell: string,
	 *   onclose: () => void,
	 *   onAktualisieren: () => Promise<unknown> | void
	 * }}
	 * aktuell — der heutige Topf ('' = ohne Zuordnung); onAktualisieren lädt die Bestellung neu.
	 */
	let { open, bestellungId, aktuell, onclose, onAktualisieren } = $props();

	/** @type {string} */
	let gewaehlt = $state('');
	let grund = $state('');
	let sendet = $state(false);
	let verlangt = $state(false);

	// Beim Öffnen auf den Stand der Bestellung setzen — nicht beim Einhängen: Der Dialog
	// bleibt eingehängt und wird nur ein- und ausgeblendet. Nur beim Öffnen: Die Bestellung lädt
	// auch neu, während der Dialog offen ist; ein neuer Topf nähme sonst den getippten Grund mit.
	$effect(() => {
		if (open) {
			gewaehlt = untrack(() => aktuell);
			grund = '';
			verlangt = false;
		}
	});

	const unveraendert = $derived(gewaehlt === aktuell);
	const gesperrt = $derived(unveraendert || sendet);
	const grundFehlt = $derived(verlangt && grund.trim() === '');

	const anfrage = erzeugeDialogAnfrage(() => open);
	async function speichern() {
		if (gesperrt) return;
		verlangt = true;
		if (grund.trim() === '') {
			await tick();
			document.getElementById('mittel-grund')?.focus();
			return;
		}
		sendet = true;
		const lauf = anfrage.beginne();
		try {
			const res = await apiClient.put(
				`/api/bestellungen/${bestellungId}/mittel`,
				{ mittel: gewaehlt, grund: grund.trim() },
				{ timeoutMs: FRIST_MAILVERSAND_MS }
			);
			if (!res.ok) {
				const text = await leseApiFehler(res, 'Fehler beim Ändern des Topfs');
				lauf.scheitert(text, 'Nicht geändert', speichern);
				return;
			}
			snackbars.addToast(`Topf geändert: ${mittelBeschriftung(gewaehlt)}`, 'success');
			await onAktualisieren();
			if (lauf.nochOffen()) onclose();
		} catch {
			lauf.scheitert('Netzwerkfehler beim Ändern des Topfs', 'Nicht geändert', speichern);
		} finally {
			sendet = false;
		}
	}
</script>

<Dialog {open} {onclose} size="sm" beschriftetDurch="mittel-dialog-titel">
	<div class="space-y-4 p-6">
		<h2 id="mittel-dialog-titel" class="dialog-titel">Topf der Bestellung ändern</h2>
		<p class="text-sm leading-relaxed text-on-surface-variant">
			Ändert nur die Zuordnung in dieser Anwendung. Das Anschreiben, das der Händler bekommen hat,
			bleibt unverändert. Die Änderung wird mit Grund protokolliert.
		</p>
		<Pflichthinweis />

		<fieldset class="space-y-2">
			<legend class="text-xs font-medium text-on-surface-variant">Bezahlt aus</legend>
			{#each MITTEL_REIHENFOLGE as m (m)}
				<label class="flex items-center gap-3 text-sm text-on-surface">
					<Radio bind:group={gewaehlt} value={m} aria-label={mittelBeschriftung(m)} />
					<span>
						{MITTEL[m].label}
						<span class="text-on-surface-variant">· {MITTEL[m].traeger}</span>
					</span>
				</label>
			{/each}
		</fieldset>

		<Feld
			id="mittel-grund"
			etikett="Grund der Korrektur"
			bind:value={grund}
			placeholder="z. B. Titel war falsch als Lernmittel gekennzeichnet"
			aria-required="true"
			ungueltig={grundFehlt}
			hint={grundFehlt ? 'Bitte den Grund der Korrektur eintragen' : ''}
		/>

		<div class="flex justify-end gap-2 pt-2">
			<Button variant="ghost" onclick={onclose}>Abbrechen</Button>
			<Button onclick={speichern} disabled={gesperrt}>
				{sendet ? 'Wird gespeichert …' : 'Topf ändern'}
			</Button>
		</div>
	</div>
</Dialog>
