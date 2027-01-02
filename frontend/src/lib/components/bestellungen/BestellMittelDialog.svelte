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
	import Kaestchen from '../ui/Kaestchen.svelte';
	import { apiClient, leseApiFehler, FRIST_MAILVERSAND_MS } from '../../apiFetch.js';
	import { snackbars } from '../../stores/snackbars.svelte.js';
	import { erzeugeDialogAnfrage } from '../ui/dialogAnfrage.svelte.js';
	import { MITTEL, MITTEL_REIHENFOLGE, mittelBeschriftung } from './mittel.js';

	/**
	 * @type {{
	 *   open: boolean,
	 *   bestellungId: string,
	 *   aktuell: string,
	 *   nachlassJeTopf?: Record<string, number>,
	 *   perMailHinaus?: boolean,
	 *   onclose: () => void,
	 *   onAktualisieren: () => Promise<unknown> | void
	 * }}
	 * aktuell — der heutige Topf ('' = ohne Zuordnung); nachlassJeTopf — der Satz, den die
	 * Bestellung je Topf bekäme, fehlt bei einer Bestellung von vor dem Nachlass oder ohne
	 * Lieferanten; perMailHinaus — die Bestellmail ging hinaus, nur dann lässt sich der Händler
	 * informieren; onAktualisieren lädt die Bestellung neu.
	 */
	let {
		open,
		bestellungId,
		aktuell,
		nachlassJeTopf = undefined,
		perMailHinaus = false,
		onclose,
		onAktualisieren
	} = $props();

	/** @type {string} */
	let gewaehlt = $state('');
	let grund = $state('');
	let informieren = $state(false);
	let sendet = $state(false);
	let verlangt = $state(false);

	// Beim Öffnen auf den Stand der Bestellung setzen — nicht beim Einhängen: Der Dialog
	// bleibt eingehängt und wird nur ein- und ausgeblendet. Nur beim Öffnen: Die Bestellung lädt
	// auch neu, während der Dialog offen ist; ein neuer Topf nähme sonst den getippten Grund mit.
	$effect(() => {
		if (open) {
			gewaehlt = untrack(() => aktuell);
			grund = '';
			informieren = false;
			verlangt = false;
		}
	});

	const unveraendert = $derived(gewaehlt === aktuell);
	const gesperrt = $derived(unveraendert || sendet);
	const grundFehlt = $derived(verlangt && grund.trim() === '');
	/** Der Satz, den die Bestellung in diesem Topf bekäme, als Zusatz; leer ohne Satz. @param {string} m */
	const satzZusatz = (m) =>
		nachlassJeTopf?.[m] === undefined ? '' : ` · ${nachlassJeTopf[m]} % Nachlass`;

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
				{
					mittel: gewaehlt,
					grund: grund.trim(),
					haendler_informieren: perMailHinaus && informieren
				},
				{ timeoutMs: FRIST_MAILVERSAND_MS }
			);
			if (!res.ok) {
				const text = await leseApiFehler(res, 'Fehler beim Ändern des Topfs');
				lauf.scheitert(text, 'Nicht geändert', speichern);
				return;
			}
			// Der Topf ist geändert, auch wenn die Mail nicht hinausging; das sagt die Meldung.
			const antwort = await res.json().catch(() => ({}));
			if (perMailHinaus && informieren && !antwort.haendler_informiert) {
				snackbars.addToast(
					`Topf geändert: ${mittelBeschriftung(gewaehlt)}. Die Mail an den Händler ging nicht hinaus.`,
					'warning'
				);
			} else {
				snackbars.addToast(`Topf geändert: ${mittelBeschriftung(gewaehlt)}`, 'success');
			}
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
		<!-- M3 Style guide: „Explain consequences“. Ohne Satz je Topf (Bestellung von vor dem
		     Nachlass, Lieferant gelöscht) bleiben die Beträge; das sagt der zweite Text. -->
		<p class="text-sm leading-relaxed text-on-surface-variant">
			{#if nachlassJeTopf}
				Nachlass, Summe und Kundennummer der Bestellung ändern sich mit. Die Änderung wird mit Grund
				protokolliert.
			{:else}
				Summe und Nachlass der Bestellung bleiben, wie sie sind. Die Änderung wird mit Grund
				protokolliert.
			{/if}
		</p>
		<Pflichthinweis />

		<fieldset class="space-y-2">
			<legend class="text-xs font-medium text-on-surface-variant">Bezahlt aus</legend>
			{#each MITTEL_REIHENFOLGE as m (m)}
				<label class="flex items-center gap-3 text-sm text-on-surface">
					<Radio bind:group={gewaehlt} value={m} aria-label={mittelBeschriftung(m)} />
					<span>
						{MITTEL[m].label}
						<span class="text-on-surface-variant">· {MITTEL[m].traeger}{satzZusatz(m)}</span>
					</span>
				</label>
			{/each}
		</fieldset>

		<Feld
			id="mittel-grund"
			etikett="Grund der Korrektur"
			bind:value={grund}
			data-nimmt-scan="text"
			placeholder="z. B. Titel war falsch als Lernmittel gekennzeichnet"
			aria-required="true"
			ungueltig={grundFehlt}
			hint={grundFehlt ? 'Bitte den Grund der Korrektur eintragen' : ''}
		/>
		<!-- Nur wenn die Bestellmail hinausging: Sonst kennt der Händler die Bestellung nicht aus
		     einer Mail, und die Tür lehnt den Haken ab. Vorbelegt aus, eine Mail geht nur auf Wunsch. -->
		{#if perMailHinaus}
			<Kaestchen
				bind:checked={informieren}
				etikett="Händler per Mail informieren"
				hint={nachlassJeTopf
					? 'Er bekommt eine kurze Mail mit neuem Topf, Nachlass und Kundennummer'
					: 'Er bekommt eine kurze Mail mit neuem Topf und Kundennummer'}
			/>
		{/if}

		<div class="flex flex-wrap-reverse justify-end gap-2 pt-2">
			<Button variant="ghost" onclick={onclose}>Abbrechen</Button>
			<Button onclick={speichern} disabled={gesperrt}>
				{sendet ? 'Wird gespeichert …' : 'Topf ändern'}
			</Button>
		</div>
	</div>
</Dialog>
