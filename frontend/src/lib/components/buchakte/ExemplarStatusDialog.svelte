<!-- @component ExemplarStatusDialog — Status eines Exemplars (Verfügbar, Gesperrt, Verloren), dazu sein
     Hinweis und sein Wertverlust. Die Form kommt aus ui/EingabeDialog wie bei Signatur und Standort.
     Steht nur da, solange es offen ist, und gehört deshalb zu einem Exemplar. -->
<script>
	import { melde } from '../../../inventur/lib/store.svelte.js';
	import { apiClient, leseApiFehler } from '../../apiFetch.js';
	import EingabeDialog from '../ui/EingabeDialog.svelte';
	import Select from '../ui/Select.svelte';
	import Feld from '../ui/Feld.svelte';
	import { erzeugeDialogAnfrage } from '../ui/dialogAnfrage.svelte.js';
	import { aufgedruckteNummer } from '../../utils/altsoftwareEtikett.js';
	import { formatEuro, verbindeSaetze } from '../../utils/format.js';
	import { istProzent, PROZENT_FEHLT } from '../../utils/prozent.js';
	import { ersatzwertBekannt } from './exemplarErsatzwert.js';
	import { gespeichertSatz, statusRumpf, uebernimmStatus } from './exemplarStatusFormular.js';

	const STATUS = [
		{ value: 'Verfügbar', label: 'Verfügbar' },
		{ value: 'Gesperrt', label: 'Gesperrt', zusatz: 'defekt oder nicht für die Ausleihe' },
		{ value: 'Verloren', label: 'Verloren' }
	];

	/**
	 * `onGespeichert` kommt auch nach „Abbrechen“, mit dem Wartenden, dem der Server das Exemplar
	 * zugeteilt hat.
	 * @type {{ ex: any, onclose: () => void, onGespeichert?: (abholfachFuer?: string) => void }}
	 */
	let { ex, onclose, onGespeichert } = $props();

	// Arbeitskopien vom Öffnen: Als $derived überschriebe jede Änderung an ex die Eingabe.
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
	let verlangt = $state(false);
	// Ein leeres Feld heißt „kein Schaden erfasst“ wie die 0 (statusRumpf).
	const abwertungGeht = $derived(istProzent(Number(eingabe.abwertung)));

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
				if (lauf.nochOffen()) onclose();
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
			lauf.scheitert('Netzwerkfehler beim Speichern', 'Nicht gespeichert', speichereStatus);
		} finally {
			speichert = false;
		}
	}
</script>

<EingabeDialog
	open={true}
	titel="Status ändern"
	aktion={speichert ? 'Wird gespeichert …' : 'Speichern'}
	gueltig={abwertungGeht}
	gesperrt={speichert}
	bind:verlangt
	{onclose}
	onbestaetigen={speichereStatus}
>
	<p class="text-sm text-on-surface-variant">Exemplar {aufgedruckteNummer(ex.barcode_id)}</p>
	<Select
		bind:value={eingabe.status}
		options={STATUS}
		aria-label="Status des Exemplars"
		class="w-full"
	/>
	{#if eingabe.status !== 'Verfügbar'}
		<Feld bind:value={eingabe.notiz} etikett="Notiz zum Status" data-nimmt-scan="text" />
	{/if}
	<Feld bind:value={eingabe.hinweis} etikett="Hinweis beim Scannen" data-nimmt-scan="text" />
	<!-- Immer sichtbar, auch bei „Verfügbar": Der Abschlag ist eine Eigenschaft des Buchs, kein
	     Status. 0 heißt „kein Schaden erfasst". -->
	<Feld
		bind:value={eingabe.abwertung}
		etikett="Wertverlust"
		nachlaufend={prozent}
		type="number"
		min="0"
		max="100"
		step="5"
		feld="w-24"
		ungueltig={verlangt && !abwertungGeht}
		hint={verlangt && !abwertungGeht ? PROZENT_FEHLT : ''}
	/>
	{#if ersatzwertBekannt(ex)}
		<!-- Die Herleitung steht hier und nicht auf der Karte: Nachgerechnet wird der Betrag dort, wo
		     man ihn beeinflusst. Gerechnet wird nie in der Oberfläche, den neuen Wert trägt die Antwort
		     des Servers. -->
		<p class="text-xs text-on-surface-variant">
			<span class="text-on-surface">Ersatzwert heute: {formatEuro(ex.ersatzwert ?? 0)}</span>
			<span class="block">{ex.ersatzwert_herleitung}</span>
		</p>
	{/if}
	{#if fehler}
		<p role="alert" class="text-sm text-error">{fehler}</p>
	{/if}
</EingabeDialog>

{#snippet prozent()}%{/snippet}
