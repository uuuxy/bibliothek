<!-- @component ExemplarStandortDialog — den Standort markierter Exemplare ändern,
     das Geschwister von ExemplarEigentumDialog. Die Form kommt aus
     ui/EingabeDialog wie in der Schlagwort-Pflege: ein Feld, ein Kästchen, zwei Aktionen.

     Das Feld ist nicht vorbelegt, weil die markierten Exemplare verschiedene Standorte tragen
     können. Vorgeschlagen werden die Standorte aus dem Bestand: Wer einen wählt, schreibt
     keinen zweiten Namen für dasselbe Regal. -->
<script>
	import EingabeDialog from '../ui/EingabeDialog.svelte';
	import VorschlagFeld from '../ui/VorschlagFeld.svelte';
	import Kaestchen from '../ui/Kaestchen.svelte';
	import { apiClient, leseApiFehler } from '../../apiFetch.js';
	import { snackbars } from '../../stores/snackbars.svelte.js';
	import { erzeugeDialogAnfrage } from '../ui/dialogAnfrage.svelte.js';
	import { ladeStandorte } from '../../utils/standorte.js';
	import { anzahlText } from '../../utils/format.js';

	/**
	 * onGeaendert bekommt die Kennungen, die der Dialog geschickt hat, und die Exemplare mit den neuen Werten.
	 * @type {{ open: boolean, exemplarIds: string[], onclose: () => void, onGeaendert: (ids: string[], stellen?: any[]) => Promise<void> | void }}
	 */
	let { open, exemplarIds, onclose, onGeaendert } = $props();

	let standort = $state('');
	let entfernen = $state(false);
	let sendet = $state(false);
	let verlangt = $state(false);
	/** @type {import('../../utils/standorte.js').StandortZahl[]} */
	let vorhandene = $state([]);

	$effect(() => {
		if (!open) return;
		standort = '';
		entfernen = false;
		let abgebrochen = false;
		ladeStandorte().then((liste) => {
			if (!abgebrochen) vorhandene = liste;
		});
		return () => {
			abgebrochen = true;
		};
	});

	const anzahl = $derived(exemplarIds.length);
	const neu = $derived(standort.trim());
	const gueltig = $derived(entfernen || neu !== '');
	const fehlt = $derived(verlangt && !gueltig);

	/** @param {number} n */
	const exemplare = (n) => anzahlText(n, 'Exemplar', 'Exemplare');

	const anfrage = erzeugeDialogAnfrage(() => open);
	async function speichern() {
		if (sendet || !gueltig) return;
		const weg = entfernen;
		sendet = true;
		const ids = exemplarIds;
		const lauf = anfrage.beginne();
		try {
			const res = await apiClient.put('/api/exemplare/standort', {
				exemplar_ids: ids,
				standort: weg ? '' : neu
			});
			if (!res.ok) {
				const text = await leseApiFehler(res, 'Fehler beim Ändern des Standorts');
				lauf.scheitert(text, 'Nicht geändert', speichern);
				return;
			}
			const { geaendert: n = 0, exemplare: stellen } = (await res.json()) ?? {};
			snackbars.addToast(
				n === 0
					? 'Der Standort war schon so eingetragen'
					: `Standort ${weg ? 'entfernt' : 'geändert'}: ${exemplare(n)}`,
				'success'
			);
			await onGeaendert(ids, stellen);
			if (lauf.nochOffen()) onclose();
		} catch {
			lauf.scheitert('Netzwerkfehler beim Ändern des Standorts', 'Nicht geändert', speichern);
		} finally {
			sendet = false;
		}
	}
</script>

<EingabeDialog
	{open}
	titel="Standort ändern"
	aktion={sendet ? 'Wird gespeichert …' : 'Standort ändern'}
	{gueltig}
	gesperrt={sendet}
	bind:verlangt
	{onclose}
	onbestaetigen={speichern}
>
	<p class="text-sm text-on-surface-variant">Gilt für {exemplare(anzahl)}</p>
	<VorschlagFeld
		etikett="Standort"
		bind:value={standort}
		vorschlaege={vorhandene.map((s) => ({ wert: s.standort, zusatz: exemplare(s.anzahl) }))}
		disabled={entfernen}
		ungueltig={fehlt}
		hint={fehlt ? 'Bitte einen Standort eintragen oder „Standort entfernen“ wählen' : ''}
	/>
	<Kaestchen bind:checked={entfernen} etikett="Standort entfernen" />
</EingabeDialog>
