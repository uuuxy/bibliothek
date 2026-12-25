<!-- @component SchlagwortDialog — gibt den angekreuzten Büchern ein Schlagwort dazu, an allen Auflagen.
     So entsteht eine Themenliste: Unter dem Wort sind die Bücher jederzeit wieder beisammen. Die Form ist
     die von ExemplarStandortDialog: ein Feld mit Vorschlägen aus dem Bestand, zwei Aktionen.

     Wie bei den Labels in Gmail bleiben die übrigen Schlagworte, und die Meldung bietet „Rückgängig“ an
     (M3, Snackbar: „To allow users to amend choices, display an "Undo" action“). Es nimmt das Wort nur
     den Titeln, die es hier bekommen haben. -->
<script>
	import EingabeDialog from '../../../lib/components/ui/EingabeDialog.svelte';
	import VorschlagFeld from '../../../lib/components/ui/VorschlagFeld.svelte';
	import { erzeugeDialogAnfrage } from '../../../lib/components/ui/dialogAnfrage.svelte.js';
	import { snackbars } from '../../../lib/stores/snackbars.svelte.js';
	import { fehlertext } from '../../../lib/utils/fehlertext.js';
	import { anzahlText } from '../../../lib/utils/format.js';
	import { setzeSchlagwortAnTiteln } from '../../../lib/utils/schlagworte.js';
	import { erzeugeSchlagwortVorschlaege } from '../../../lib/utils/schlagwortVorschlaege.svelte.js';

	/** @type {{
	 *   open: boolean,
	 *   buecher: any[][],
	 *   onclose: () => void,
	 *   onGeaendert: () => Promise<void> | void
	 * }} je angekreuztem Buch seine Auflagen */
	let { open, buecher, onclose, onGeaendert } = $props();

	let wort = $state('');
	let sendet = $state(false);
	let verlangt = $state(false);
	const vorschlaege = erzeugeSchlagwortVorschlaege();

	$effect(() => {
		if (!open) return;
		wort = '';
		vorschlaege.lade();
	});

	const gueltig = $derived(wort.trim() !== '');
	const fehlt = $derived(verlangt && !gueltig);

	const anfrage = erzeugeDialogAnfrage(() => open);
	async function hinzufuegen() {
		if (sendet || !gueltig) return;
		// Festgehalten vor dem Warten: „Abbrechen“ ist nie gesperrt, und danach darf sich die Auswahl ändern.
		const [auswahl, ladeNeu] = [buecher, onGeaendert];
		sendet = true;
		const lauf = anfrage.beginne();
		try {
			const ids = auswahl.flat().map((t) => t.id);
			const { wort: gespeichert, titel_ids: neu } = await setzeSchlagwortAnTiteln(wort.trim(), ids);
			meldeHinzugefuegt(gespeichert, neu, auswahl, ladeNeu);
			if (lauf.nochOffen()) onclose();
			await ladeNeu();
		} catch (e) {
			lauf.scheitert(fehlertext(e), 'Nicht hinzugefügt', hinzufuegen);
		} finally {
			sendet = false;
		}
	}

	/** @param {string} gespeichert @param {string[]} neu @param {any[][]} auswahl @param {typeof onGeaendert} ladeNeu */
	function meldeHinzugefuegt(gespeichert, neu, auswahl, ladeNeu) {
		if (neu.length === 0) {
			snackbars.addToast(`„${gespeichert}“ war schon eingetragen`, 'success');
			return;
		}
		const buch = auswahl.filter((auflagen) => auflagen.some((t) => neu.includes(t.id))).length;
		snackbars.addToast(
			`„${gespeichert}“ zu ${anzahlText(buch, 'Buch', 'Büchern')} hinzugefügt`,
			'success',
			{ label: 'Rückgängig', onClick: () => nimmZurueck(gespeichert, neu, ladeNeu) }
		);
	}

	/** @param {string} gespeichert @param {string[]} ids @param {typeof onGeaendert} ladeNeu */
	async function nimmZurueck(gespeichert, ids, ladeNeu) {
		try {
			await setzeSchlagwortAnTiteln(gespeichert, ids, true);
			snackbars.addToast(`„${gespeichert}“ wieder entfernt`, 'success');
			await ladeNeu();
		} catch (e) {
			snackbars.addToast(fehlertext(e), 'error');
		}
	}
</script>

<EingabeDialog
	{open}
	titel="Schlagwort hinzufügen"
	aktion={sendet ? 'Wird gespeichert …' : 'Hinzufügen'}
	{gueltig}
	gesperrt={sendet}
	bind:verlangt
	{onclose}
	onbestaetigen={hinzufuegen}
>
	<p class="text-sm text-on-surface-variant">
		Gilt für {anzahlText(buecher.length, 'Buch', 'Bücher')}
	</p>
	<VorschlagFeld
		etikett="Schlagwort"
		bind:value={wort}
		vorschlaege={vorschlaege.liste.map((v) => ({ wert: v.wert, zusatz: v.beschreibung }))}
		oninput={(e) => vorschlaege.getippt(e.currentTarget.value)}
		ungueltig={fehlt}
		hint={fehlt
			? 'Bitte ein Schlagwort eintragen'
			: 'Unter diesem Wort findet die Suche die Bücher wieder, auch in „Mein Portal“'}
	/>
</EingabeDialog>
