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

	const STATUS = [
		{ value: 'Verfügbar', label: 'Verfügbar' },
		{ value: 'Gesperrt', label: 'Gesperrt', zusatz: 'defekt oder reserviert' },
		{ value: 'Verloren', label: 'Verloren' }
	];

	/**
	 * Status-Editor eines Exemplars (Verfügbar / Gesperrt / Verloren).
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
	// svelte-ignore state_referenced_locally
	let neuerStatus = $state(
		ex.ist_ausleihbar ? 'Verfügbar' : ex.ist_ausgesondert ? 'Verloren' : 'Gesperrt'
	);
	// svelte-ignore state_referenced_locally
	let neueNotiz = $state(ex.zustand_notiz || '');
	// Der Beschädigungsgrad (Migration 127): Was das Buch durch seinen Zustand an Wert
	// verloren hat. Er steht in DIESEM Dialog, weil er zum Zustand gehört — und er
	// überlebt „Verfügbar", anders als die Notiz: Ein Band mit Wasserrand darf
	// ausleihbar sein und trägt seinen Abschlag weiter in jeden künftigen Ersatzbetrag.
	// svelte-ignore state_referenced_locally
	let abwertung = $state(ex.zustand_abwertung_prozent ?? 0);
	// Der Status beim Öffnen reist mit: Hat ein anderer Platz das Exemplar inzwischen ausgesondert
	// oder freigegeben, lehnt der Server ab, statt dessen Status mit dem alten zu überschreiben.
	// svelte-ignore state_referenced_locally
	const bisher = {
		ist_ausleihbar: ex.ist_ausleihbar === true,
		ist_ausgesondert: ex.ist_ausgesondert === true
	};
	let fehler = $state('');
	let speichert = $state(false);

	// Kommt ein verlorenes Buch zurück, endet seine Forderung wie an der Theke; der Satz nennt sie.
	/** @param {{ stornierte_forderungen?: number, stornierter_betrag?: number }} antwort */
	function gespeichertSatz(antwort) {
		const n = Number(antwort.stornierte_forderungen) || 0;
		const betrag = formatEuro(antwort.stornierter_betrag);
		if (n === 0) return 'Status erfolgreich gespeichert';
		if (n === 1) return `Status gespeichert, die Forderung über ${betrag} ist storniert`;
		return `Status gespeichert, ${n} Forderungen über zusammen ${betrag} sind storniert`;
	}

	const anfrage = erzeugeDialogAnfrage(() => true);
	async function speichereStatus() {
		// Ein zweiter Auftrag trüge den Status vom Öffnen, und der Server wiese ihn als überholt ab.
		if (speichert) return;
		speichert = true;
		fehler = '';
		const lauf = anfrage.beginne();
		const zeigeFehler = (/** @type {string} */ text) => (fehler = text);
		try {
			const isAusleihbar = neuerStatus === 'Verfügbar';
			const isAusgesondert = neuerStatus === 'Verloren' ? true : false;
			// „Verfügbar" leert die Notiz, den Grund der Sperre. War das Exemplar schon verfügbar, ist
			// sie ein Hinweis („1 CD"), den der Dialog nicht zeigt, und sie bleibt wie am Server.
			const hinweis = bisher.ist_ausleihbar ? ex.zustand_notiz || '' : '';
			const notiz = isAusleihbar ? hinweis : neueNotiz.trim();
			/** @type {Record<string, any>} */
			const koerper = {
				ist_ausleihbar: isAusleihbar,
				ist_ausgesondert: isAusgesondert,
				zustand_notiz: notiz,
				bisher
			};
			// Der Grad reist nur mit, wenn wir wissen, was drinstand, oder wenn hier
			// etwas eingetragen ist. Hätte eine alte Antwort das Feld nicht geliefert,
			// wäre die 0 aus dem Startwert sonst eine stille Löschung eines erfassten
			// Schadens — der Server lässt ein FEHLENDES Feld ausdrücklich unangetastet.
			const grad = Number(abwertung);
			const bekannt = typeof ex.zustand_abwertung_prozent === 'number';
			if (Number.isFinite(grad) && (bekannt || grad !== 0)) {
				koerper.zustand_abwertung_prozent = grad;
			}
			const res = await apiClient.put(`/api/buecher/exemplare/${ex.id}/status`, koerper);
			if (res.ok) {
				ex.ist_ausleihbar = isAusleihbar;
				ex.ist_ausgesondert = isAusgesondert;
				ex.zustand_notiz = notiz;
				if ('zustand_abwertung_prozent' in koerper) {
					ex.zustand_abwertung_prozent = grad;
				}
				// Der neue Ersatzwert kommt aus der Antwort, nicht aus einer Rechnung
				// hier: Sonst stünde an der Karte eine zweite Zahl für dasselbe Buch —
				// und ohne ihn zeigte sie nach dem Speichern den alten Wert.
				const antwort = await res.json().catch(() => ({}));
				// Ob das Exemplar jetzt zum Bestand zählt, sagt ebenfalls der Server: Freigeben
				// und Aussondern holen ein bestelltes Exemplar aus dem Zulauf.
				if (typeof antwort.im_bestand === 'boolean') ex.im_bestand = antwort.im_bestand;
				if (typeof antwort.ersatzwert === 'number') {
					ex.ersatzwert = antwort.ersatzwert;
					ex.ersatzwert_herleitung = antwort.ersatzwert_herleitung ?? '';
					// Die Auskunft „liegt ein Preis zugrunde?" muss MITgehen. Bliebe der alte
					// Wert stehen, zeigte die Karte nach dem Speichern eine Zeile, die zur neuen
					// Zahl nicht mehr passt — oder ließe sie weg, obwohl es jetzt eine gibt.
					ex.ersatzwert_bekannt = antwort.ersatzwert_bekannt === true;
				}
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
</script>

<!-- Enter speichert in beiden Feldern, das eines Scans nicht: Er hinge an der Notiz oder machte aus
     dem Wertverlust eine andere Zahl. -->
<div {@attach scanSchutz()} class="mt-2 rounded-xl border border-outline-variant p-3">
	<div class="flex items-center gap-2 mb-2">
		<Select bind:value={neuerStatus} options={STATUS} aria-label="Status des Exemplars" />
	</div>
	{#if neuerStatus !== 'Verfügbar'}
		<Feld
			bind:value={neueNotiz}
			placeholder="Notiz"
			aria-label="Notiz zum Status"
			feld="mb-2"
			onkeydown={(e) => {
				if (e.key === 'Enter') speichereStatus();
				if (e.key === 'Escape') onDone();
			}}
		/>
	{/if}
	<!-- Immer sichtbar, auch bei „Verfügbar": Der Abschlag ist eine Eigenschaft des
	     Buchs, kein Status. 0 heißt „kein Schaden erfasst".

	     SICHTBARE Beschriftung statt nachlaufendem Text im Feld: Der Zusatz stand am
	     rechten Rand des Feldkastens und damit weit weg von der Zahl — „20" links,
	     „% Wertverlust" 15 cm daneben. Eine Beschriftung über dem Feld ist die Bauform
	     des Hauses (Feld.svelte) und benennt das Feld auch für den Screenreader. -->
	<div class="mb-2 max-w-40">
		<Feld
			bind:value={abwertung}
			etikett="Wertverlust"
			nachlaufend={prozent}
			type="number"
			min="0"
			max="100"
			step="5"
			feld="w-24"
			onkeydown={(e) => {
				if (e.key === 'Enter') speichereStatus();
				if (e.key === 'Escape') onDone();
			}}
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
