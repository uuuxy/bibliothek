<!-- @component ExemplarSignaturDialog — die Signatur markierter Exemplare ändern, das Geschwister
     von ExemplarStandortDialog: ein Feld, ein Kästchen, zwei Aktionen (ui/EingabeDialog).

     Das Feld ist das Feld „Signatur“ der Titelmaske (signaturen/SignaturWahl): dieselben
     Vorschläge, und gewählt kommt das Kürzel des Buchs dazu. Es ist nicht vorbelegt, weil die
     markierten Exemplare verschiedene Signaturen tragen können. Das Kästchen gibt ihnen die des
     Titels zurück; danach folgen sie ihr, auch wenn die Titelmaske sie ändert. -->
<script>
	import EingabeDialog from '../ui/EingabeDialog.svelte';
	import Kaestchen from '../ui/Kaestchen.svelte';
	import SignaturWahl from '../signaturen/SignaturWahl.svelte';
	import { apiClient, leseApiFehler } from '../../apiFetch.js';
	import { snackbars } from '../../stores/snackbars.svelte.js';
	import { erzeugeDialogAnfrage } from '../ui/dialogAnfrage.svelte.js';
	import { anzahlText } from '../../utils/format.js';

	/**
	 * titel: der Titel der Akte (signatur, author, title).
	 * @type {{ open: boolean, exemplarIds: string[], titel: any, onclose: () => void, onGeaendert: () => Promise<void> | void }}
	 */
	let { open, exemplarIds, titel, onclose, onGeaendert } = $props();

	let signatur = $state('');
	let wieTitel = $state(false);
	let sendet = $state(false);
	let verlangt = $state(false);

	$effect(() => {
		if (!open) return;
		signatur = '';
		wieTitel = false;
	});

	const anzahl = $derived(exemplarIds.length);
	const neu = $derived((signatur ?? '').trim());
	const desTitels = $derived((titel?.signatur ?? '').trim());
	const gueltig = $derived(wieTitel || neu !== '');
	const fehlt = $derived(verlangt && !gueltig);

	/** @param {number} n */
	const exemplare = (n) => anzahlText(n, 'Exemplar', 'Exemplare');

	const anfrage = erzeugeDialogAnfrage(() => open);
	async function speichern() {
		if (sendet || !gueltig) return;
		sendet = true;
		const lauf = anfrage.beginne();
		try {
			const res = await apiClient.put('/api/exemplare/signatur', {
				exemplar_ids: exemplarIds,
				signatur: wieTitel ? '' : neu
			});
			if (!res.ok) {
				const text = await leseApiFehler(res, 'Fehler beim Ändern der Signatur');
				lauf.scheitert(text, 'Nicht geändert', speichern);
				return;
			}
			const n = (await res.json())?.geaendert ?? 0;
			snackbars.addToast(
				n === 0 ? 'Die Signatur war schon so eingetragen' : `Signatur geändert: ${exemplare(n)}`,
				'success'
			);
			await onGeaendert();
			if (lauf.nochOffen()) onclose();
		} catch {
			lauf.scheitert('Netzwerkfehler beim Ändern der Signatur', 'Nicht geändert', speichern);
		} finally {
			sendet = false;
		}
	}
</script>

<EingabeDialog
	{open}
	titel="Signatur ändern"
	aktion={sendet ? 'Wird gespeichert …' : 'Signatur ändern'}
	{gueltig}
	gesperrt={sendet}
	bind:verlangt
	{onclose}
	onbestaetigen={speichern}
>
	<p class="text-sm text-on-surface-variant">Gilt für {exemplare(anzahl)}</p>
	<SignaturWahl
		etikett="Signatur"
		bind:value={signatur}
		autor={titel?.author ?? ''}
		titel={titel?.title ?? ''}
		disabled={wieTitel}
		ungueltig={fehlt}
		hint={fehlt ? 'Bitte eine Signatur eintragen oder die des Titels nehmen' : ''}
	/>
	<Kaestchen
		bind:checked={wieTitel}
		etikett={desTitels ? `Signatur des Titels nehmen: ${desTitels}` : 'Signatur des Titels nehmen'}
	/>
</EingabeDialog>
