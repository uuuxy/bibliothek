<!-- @component Schuljahreswechsel — der Notweg ins neue Schuljahr, wenn die LUSD-Datei noch die alten
     Klassen trägt: zählt alle Klassen hoch. Sonst erledigt den Wechsel der LUSD-Import (docs/LUSD.md 6).
     Dreistufig: Dry-Run-Vorschau (Server rechnet identisches SQL und rollt zurück)
     → Ausführen-Knopf → rote Bestätigung. Kein window.confirm/Modal. -->
<script>
	import Icon from '../ui/Icon.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import { apiFetch, leseApiFehler } from '../../apiFetch.js';
	import { fehlertext } from '../../utils/fehlertext.js';
	import Button from '../ui/Button.svelte';
	import { erzeugeDialogAnfrage } from '../ui/dialogAnfrage.svelte.js';
	import { zeilen } from './schuljahreswechselZeilen.js';

	/** @typedef {import('./schuljahreswechselZeilen.js').PromoteStudentsResponse} PromoteStudentsResponse */

	let awaitingConfirmation = $state(false);
	let laedt = $state(false);
	/** @type {PromoteStudentsResponse | null} */
	let probe = $state(null);
	/** @type {PromoteStudentsResponse | null} */
	let ergebnis = $state(null);
	/** @type {string | null} */
	let fehler = $state(null);

	function reset() {
		probe = null;
		ergebnis = null;
		awaitingConfirmation = false;
		fehler = null;
	}

	/** @param {{ dry_run?: boolean, confirm?: boolean }} body */
	async function sendeWechsel(body) {
		const res = await apiFetch('/api/students/promote', {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify(body)
		});
		if (!res.ok) throw new Error(await leseApiFehler(res, 'Klassen nicht hochgezählt'));
		return res.json();
	}

	async function starteProbe() {
		if (laedt) return;
		laedt = true;
		fehler = null;
		try {
			probe = await sendeWechsel({ dry_run: true });
		} catch (err) {
			fehler = fehlertext(err);
		} finally {
			laedt = false;
		}
	}

	// Rückmeldung läuft NUR über die Banner in dieser Ansicht — kein zusätzlicher Toast.
	// Beides zusammen zeigte dieselbe Meldung doppelt (im Erfolgs- wie im Fehlerfall).
	// Die Ansicht ist kurz, die Banner stehen direkt beim Vorgang, und der Ergebnisblock
	// bleibt bis „Fertig" stehen — ein Toast, der nach Sekunden verschwindet, kann für
	// einen irreversiblen Massenvorgang ohnehin nicht der tragende Kanal sein. Nur wer die
	// Ansicht verlässt, solange der Wechsel läuft, bekommt den Ausgang als Toast.
	//
	// Die Bestätigung erscheint an der Stelle von „Klassen hochzählen“, der zweite Klick eines
	// Doppelklicks träfe sie: detail zählt die Klicks in Folge, die Tastatur liefert 0.
	const anfrage = erzeugeDialogAnfrage(() => true);
	/** @param {MouseEvent} e */
	async function executePromotion(e) {
		if (laedt || e.detail > 1) return;
		laedt = true;
		fehler = null;
		const lauf = anfrage.beginne();
		try {
			ergebnis = await sendeWechsel({ confirm: true });
			lauf.erfolg('Klassen hochgezählt');
		} catch (err) {
			const grund = await frageNach(err);
			lauf.fehler(`Klassen hochzählen: ${grund}`, () => (fehler = grund));
		} finally {
			awaitingConfirmation = false;
			laedt = false;
		}
	}

	// Nach einem Fehler ist offen, ob der Wechsel lief: Eine Antwort geht auch verloren, nachdem
	// der Server festgeschrieben hat. Eine neue Vorschau fragt nach; nach einem Lauf lehnt der
	// Server sie ab und nennt ihn, sonst steht sie mit dem Grund von eben wieder da.
	/** @param {unknown} err */
	async function frageNach(err) {
		probe = null;
		try {
			probe = await sendeWechsel({ dry_run: true });
			return fehlertext(err);
		} catch (nachfrage) {
			return fehlertext(nachfrage);
		}
	}
</script>

{#snippet summaryRows(r)}
	<ul class="divide-y divide-outline-variant">
		{#each zeilen(r) as row (row.key)}
			<li class="flex items-center justify-between py-3">
				<div class="min-w-0">
					<p class="text-body-medium-emphasized text-on-surface">{row.label}</p>
					<p class="text-xs text-on-surface-variant mt-0.5">{row.hint}</p>
				</div>
				<span class="text-lg font-black tabular-nums shrink-0 ml-4 {row.valueClass}">
					{row.value}
				</span>
			</li>
		{/each}
	</ul>
{/snippet}

<div class="w-full max-w-2xl space-y-8">
	<div>
		<h3 class="text-title-medium text-on-surface">Klassen von Hand hochzählen</h3>
		<p class="mt-1 max-w-xl text-sm text-on-surface-variant">
			Notweg, nur wenn die LUSD-Datei noch die alten Klassen trägt: Alle Schüler rücken eine Stufe
			auf, aus 5a wird 6a, und die Abschlussklassen werden Ehemalige
		</p>
	</div>

	{#if fehler}
		<div
			role="alert"
			class="flex items-center gap-2 rounded-xl bg-error-container px-4 py-3 text-sm text-on-error-container"
		>
			<Icon name="warning" /><span>{fehler}</span>
		</div>
	{/if}

	{#if ergebnis}
		<div
			class="flex items-center gap-2 rounded-xl bg-success-container px-4 py-3 text-sm text-on-success-container"
		>
			<Icon name="check_circle" />
			<span>Klassen hochgezählt</span>
		</div>
		{@render summaryRows(ergebnis)}
		<Button onclick={reset}>Fertig</Button>
	{:else if !probe}
		<!-- Stufe 1: erst die unverbindliche Vorschau — der Server rechnet das
         identische SQL in einer Transaktion und rollt zurück. -->
		<div class="flex justify-end">
			<Button variant="secondary" onclick={starteProbe} disabled={laedt}>
				{#if laedt}
					<Ladekreis size="sm" farbe="aktuell" /> Vorschau wird berechnet …
				{:else}
					Vorschau berechnen
				{/if}
			</Button>
		</div>
	{:else}
		<div
			class="flex items-center gap-2 rounded-xl bg-primary-container px-4 py-3 text-sm text-on-primary-container"
		>
			<Icon name="info" />
			<span>Unverbindliche Vorschau, es wurde noch nichts geändert</span>
		</div>
		{@render summaryRows(probe)}

		<div
			class="flex items-start gap-2 rounded-xl bg-warning-container px-4 py-3 text-sm text-on-warning-container"
		>
			<Icon name="warning" />
			<span>
				Dieser Vorgang ist <strong>irreversibel</strong> und betrifft alle aktiven Schüler gleichzeitig.
				Es gibt keinen automatischen Rückweg, nur ein erneuter LUSD-Import kann einzelne Datensätze danach
				noch korrigieren.
			</span>
		</div>

		{#if !awaitingConfirmation}
			<div class="flex flex-wrap-reverse justify-end gap-3">
				<Button variant="secondary" onclick={reset}>Abbrechen</Button>
				<Button onclick={() => (awaitingConfirmation = true)} disabled={laedt}>
					Klassen hochzählen
				</Button>
			</div>
		{:else}
			<div class="flex flex-wrap-reverse justify-end gap-3">
				<Button variant="secondary" onclick={() => (awaitingConfirmation = false)}>
					Abbrechen
				</Button>
				<Button variant="danger-solid" onclick={executePromotion} disabled={laedt}>
					{#if laedt}
						<Ladekreis size="sm" farbe="aktuell" /> Wird ausgeführt …
					{:else}
						Ja, unwiderruflich ausführen
					{/if}
				</Button>
			</div>
		{/if}
	{/if}
</div>
