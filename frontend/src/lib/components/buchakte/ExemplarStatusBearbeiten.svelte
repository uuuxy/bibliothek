<script>
	import { melde } from '../../../inventur/lib/store.svelte.js';
	import { apiClient, leseApiFehler } from '../../apiFetch.js';
	import Select from '../ui/Select.svelte';
	import Feld from '../ui/Feld.svelte';
	import Button from '../ui/Button.svelte';
	import { erzeugeDialogAnfrage } from '../ui/dialogAnfrage.svelte.js';
	import { formatEuro, verbindeSaetze } from '../../utils/format.js';
	import { scanSchutz } from '../../utils/scanErkennung.js';
	import { ersatzwertBekannt } from './exemplarErsatzwert.js';
	import { gespeichertSatz, statusRumpf, uebernimmStatus } from './exemplarStatusFormular.js';

	const STATUS = [
		{ value: 'Verfügbar', label: 'Verfügbar' },
		{ value: 'Gesperrt', label: 'Gesperrt', zusatz: 'defekt oder nicht für die Ausleihe' },
		{ value: 'Verloren', label: 'Verloren' }
	];

	/**
	 * Status-Editor eines Exemplars (Verfügbar / Gesperrt / Verloren), dazu sein Hinweis und sein
	 * Wertverlust.
	 * Initialisiert sich aus ex; speichert in-place und schließt via onDone. `onGespeichert` kommt
	 * auch nach „Abbrechen“, mit dem Wartenden, dem der Server das Exemplar zugeteilt hat.
	 * @type {{ ex: any, onDone: () => void, onGespeichert?: (abholfachFuer?: string) => void }}
	 */
	let { ex, onDone, onGespeichert } = $props();

	// Der Compiler schlaegt hier $derived vor ("captures the initial value of ex").
	// BEWUSST NICHT: Das sind Arbeitskopien im Editor. Als $derived wuerde jede
	// Aenderung an ex die Eingabe des Benutzers ueberschreiben — genau das, was ein
	// Formular nicht tun darf. Einmal aus dem Prop befuellen ist hier richtig.
	// Der Status kommt aus den zwei Merkmalen des Exemplars, nicht aus dem Wortlaut der Notiz:
	// „CD verloren" an einem gesperrten Buch hieße sonst „Verloren", und das Speichern sonderte
	// es aus.
	// Hinweis und Beschädigungsgrad (Migration 127, was das Buch durch seinen Zustand an Wert verloren
	// hat) überleben „Verfügbar", anders als die Notiz: Ein Band mit Wasserrand darf ausleihbar sein und
	// trägt seinen Abschlag weiter in jeden künftigen Ersatzbetrag.
	// svelte-ignore state_referenced_locally
	const eingabe = $state({
		status: ex.ist_ausleihbar ? 'Verfügbar' : ex.ist_ausgesondert ? 'Verloren' : 'Gesperrt',
		notiz: ex.zustand_notiz || '',
		hinweis: ex.hinweis ?? '',
		abwertung: ex.zustand_abwertung_prozent ?? 0
	});
	// Der Status beim Öffnen reist mit: Hat ein anderer Platz das Exemplar inzwischen ausgesondert
	// oder freigegeben, lehnt der Server ab, statt dessen Status mit dem alten zu überschreiben.
	// svelte-ignore state_referenced_locally
	const vorher = {
		ist_ausleihbar: ex.ist_ausleihbar === true,
		ist_ausgesondert: ex.ist_ausgesondert === true,
		hinweis: ex.hinweis ?? ''
	};
	let fehler = $state('');
	let speichert = $state(false);

	const anfrage = erzeugeDialogAnfrage(() => true);
	async function speichereStatus() {
		// Ein zweiter Auftrag trüge den Status vom Öffnen, und der Server wiese ihn als überholt ab.
		if (speichert) return;
		speichert = true;
		fehler = '';
		const lauf = anfrage.beginne();
		const zeigeFehler = (/** @type {string} */ text) => (fehler = text);
		try {
			const rumpf = statusRumpf(ex, eingabe, vorher);
			const res = await apiClient.put(`/api/buecher/exemplare/${ex.id}/status`, rumpf);
			if (res.ok) {
				const antwort = await res.json().catch(() => ({}));
				uebernimmStatus(ex, rumpf, antwort);
				if (lauf.nochOffen()) onDone();
				onGespeichert?.(antwort.abholfach_fuer);
				// Liegt der Bescheid schon bei der Aufsicht, bleibt die Forderung offen; der Server
				// sagt, wen jemand anrufen muss. In einer Meldung: Eine zweite ersetzte die erste.
				melde(
					verbindeSaetze(gespeichertSatz(antwort), antwort.hinweis),
					antwort.hinweis ? 'warning' : 'success'
				);
			} else {
				lauf.fehler(await leseApiFehler(res, 'Fehler beim Speichern'), zeigeFehler);
			}
		} catch {
			lauf.fehler('Netzwerkfehler beim Speichern', zeigeFehler);
		} finally {
			speichert = false;
		}
	}

	/** @param {KeyboardEvent} e */
	function beiTaste(e) {
		if (e.key === 'Enter') speichereStatus();
		if (e.key === 'Escape') onDone();
	}
</script>

<!-- Enter speichert in jedem Feld, das eines Scans nicht: Er hinge an Notiz oder Hinweis oder machte
     aus dem Wertverlust eine andere Zahl. -->
<div {@attach scanSchutz()} class="mt-2 rounded-xl border border-outline-variant p-3">
	<div class="flex items-center gap-2 mb-2">
		<Select bind:value={eingabe.status} options={STATUS} aria-label="Status des Exemplars" />
	</div>
	{#if eingabe.status !== 'Verfügbar'}
		<Feld
			bind:value={eingabe.notiz}
			placeholder="Notiz"
			aria-label="Notiz zum Status"
			feld="mb-2"
			onkeydown={beiTaste}
		/>
	{/if}
	<div class="mb-2">
		<Feld bind:value={eingabe.hinweis} etikett="Hinweis beim Scannen" onkeydown={beiTaste} />
	</div>
	<!-- Immer sichtbar, auch bei „Verfügbar": Der Abschlag ist eine Eigenschaft des
	     Buchs, kein Status. 0 heißt „kein Schaden erfasst".

	     SICHTBARE Beschriftung statt nachlaufendem Text im Feld: Der Zusatz stand am
	     rechten Rand des Feldkastens und damit weit weg von der Zahl — „20" links,
	     „% Wertverlust" 15 cm daneben. Eine Beschriftung über dem Feld ist die Bauform
	     des Hauses (Feld.svelte) und benennt das Feld auch für den Screenreader. -->
	<div class="mb-2 max-w-40">
		<Feld
			bind:value={eingabe.abwertung}
			etikett="Wertverlust"
			nachlaufend={prozent}
			type="number"
			min="0"
			max="100"
			step="5"
			feld="w-24"
			onkeydown={beiTaste}
		/>
	</div>
	{#if ersatzwertBekannt(ex)}
		<!-- Die Herleitung steht HIER und nicht auf der Karte: Nachgerechnet wird der
		     Betrag dort, wo man ihn beeinflusst. Nach dem Speichern trägt die Antwort des
		     Servers den neuen Wert — gerechnet wird nie in der Oberfläche. -->
		<p class="text-label-small mb-2 text-on-surface-variant">
			<span class="text-on-surface">Ersatzwert heute: {formatEuro(ex.ersatzwert ?? 0)}</span>
			<span class="block">{ex.ersatzwert_herleitung}</span>
		</p>
	{/if}
	<div class="flex items-center justify-between gap-2">
		<Button variant="ghost" size="sm" onclick={() => onDone()}>Abbrechen</Button>
		<Button size="sm" onclick={speichereStatus} disabled={speichert}>Speichern</Button>
	</div>
	{#if fehler}
		<p role="alert" class="text-label-small text-error mt-1">{fehler}</p>
	{/if}
</div>

{#snippet prozent()}%{/snippet}
