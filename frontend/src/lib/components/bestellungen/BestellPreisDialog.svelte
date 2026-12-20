<!-- @component Den Preis einer Bestellposition ändern, wie ihn die Rechnung des Händlers nennt.

     Der Ladenpreis beim Bestellen ist manchmal veraltet, und der Händler rechnet mit dem neuen ab.
     Die Rechnung kommt auf Papier; hier wird der Ladenpreis nachgetragen, auch lange nach der
     Bestellung. Das Programm zieht den Einkaufspreis der Exemplare aus dieser Bestellung (nach
     ihrem Nachlass), die Summe der Bestellung und den Listenpreis des Buchs mit, und die Änderung
     steht im Protokoll. In einer Bestellung aus der Übernahme ohne Nachlass ist der Preis, was die
     Schule je Exemplar zahlte; der Listenpreis bleibt dort. -->
<script>
	import { untrack } from 'svelte';
	import EingabeDialog from '../ui/EingabeDialog.svelte';
	import Feld from '../ui/Feld.svelte';
	import Pflichthinweis from '../ui/Pflichthinweis.svelte';
	import { apiClient, leseApiFehler } from '../../apiFetch.js';
	import { snackbars } from '../../stores/snackbars.svelte.js';
	import { erzeugeDialogAnfrage } from '../ui/dialogAnfrage.svelte.js';
	import { anzahlText, formatEuro } from '../../utils/format.js';
	import { nettoCent } from './nachlass.js';

	/**
	 * @type {{
	 *   bestellungId: string,
	 *   position: any,
	 *   nachlass?: number | null,
	 *   preiseWieBezahlt?: boolean,
	 *   onclose: () => void,
	 *   onAktualisieren: () => Promise<unknown> | void
	 * }}
	 * position — die Position aus der Bestellung (id, titel_name, menge, einzelpreis); null = zu.
	 * nachlass — der Satz der Bestellung; null bei einer Bestellung von vor dem Nachlass.
	 * preiseWieBezahlt — die Preise der Bestellung sind die nach Rabatt (Übernahme ohne Nachlass).
	 */
	let {
		bestellungId,
		position,
		nachlass = null,
		preiseWieBezahlt = false,
		onclose,
		onAktualisieren
	} = $props();

	let preis = $state(/** @type {string | number | null} */ (''));
	let sendet = $state(false);
	let verlangt = $state(false);

	// Beim Öffnen mit dem gespeicherten Preis füllen; ein Neuladen der Bestellung während der
	// Eingabe nähme sonst den getippten Preis mit.
	$effect(() => {
		if (position) preis = untrack(() => Number(position.einzelpreis));
	});

	const zahl = $derived(Number(preis));
	const gueltig = $derived(
		preis !== null &&
			String(preis).trim() !== '' &&
			Number.isFinite(zahl) &&
			zahl >= 0 &&
			zahl <= 99999.99
	);
	// Ein unveränderter Preis ist noch keine Wahl: Der Knopf bleibt gesperrt, wie M3 es bis zur
	// Wahl vorsieht; ein leerer oder falscher Preis nennt beim Klick am Feld den Grund.
	const unveraendert = $derived(gueltig && zahl === Number(position?.einzelpreis));
	const falsch = $derived(verlangt && !gueltig);
	// Was die Schule je Exemplar zahlt, gerechnet wie im Server (nachlass.js).
	const netto = $derived(
		gueltig && typeof nachlass === 'number' ? formatEuro(nettoCent(zahl, nachlass) / 100) : ''
	);

	const anfrage = erzeugeDialogAnfrage(() => position !== null);
	async function speichern() {
		if (sendet || !gueltig || !position) return;
		sendet = true;
		const lauf = anfrage.beginne();
		const adresse = `/api/bestellungen/${bestellungId}/positionen/${position.id}/einzelpreis`;
		try {
			const res = await apiClient.put(adresse, { einzelpreis: Math.round(zahl * 100) / 100 });
			if (!res.ok) {
				const text = await leseApiFehler(res, 'Fehler beim Ändern des Preises');
				lauf.scheitert(text, 'Nicht geändert', speichern);
				return;
			}
			snackbars.addToast('Preis geändert', 'success');
			await onAktualisieren();
			if (lauf.nochOffen()) onclose();
		} catch {
			lauf.scheitert('Netzwerkfehler beim Ändern des Preises', 'Nicht geändert', speichern);
		} finally {
			sendet = false;
		}
	}
</script>

<EingabeDialog
	open={position !== null}
	titel="Preis ändern"
	aktion="Preis ändern"
	{gueltig}
	gesperrt={sendet || unveraendert}
	bind:verlangt
	{onclose}
	onbestaetigen={speichern}
>
	<Pflichthinweis />
	<Feld
		id="bestellung-einzelpreis"
		etikett={preiseWieBezahlt ? 'Preis je Exemplar' : 'Ladenpreis'}
		type="number"
		step="0.01"
		min="0"
		aria-required="true"
		bind:value={preis}
		ungueltig={falsch}
		hint={falsch
			? 'Bitte einen Preis von 0 bis 99.999,99 € eintragen'
			: `Gilt für ${anzahlText(position?.menge, 'Exemplar', 'Exemplare')} von „${position?.titel_name ?? ''}“ aus dieser Bestellung${preiseWieBezahlt ? ', nach Nachlass; der Listenpreis des Buchs bleibt' : ' und wird der Listenpreis des Buchs'}`}
	>
		{#snippet nachlaufend()}€{/snippet}
	</Feld>
	{#if netto}
		<p class="text-sm text-on-surface">Nach {nachlass} % Nachlass: {netto} je Exemplar</p>
	{/if}
</EingabeDialog>
