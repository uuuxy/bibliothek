<!-- @component NotizDialog — das Fenster hinter „Abhaken“ an einer Meldung und „Bereitstellen“ an einem
     Klassensatz. Die Notiz steht in der Mail an die Lehrkraft: „24 von 30, Rest bei der 8a“ oder
     „bestellt, kommt Anfang September“ erspart die Rückfrage im Flur. Das Fenster verdeckt die Zeile,
     deshalb nennt es sie noch einmal. -->
<script>
	import { tick } from 'svelte';
	import EingabeDialog from '../ui/EingabeDialog.svelte';
	import Feld from '../ui/Feld.svelte';
	import { erzeugeDialogAnfrage } from '../ui/dialogAnfrage.svelte.js';
	import { fehlertext } from '../../utils/fehlertext.js';

	/**
	 * zeile — wozu das Fenster offen ist; null = zu. Es hängt nicht an der Liste: Erledigt ein anderer
	 * Platz die Zeile, bleibt eine angefangene Notiz stehen, und das Absenden sagt es.
	 * wozu — die Zeile in Worten; ein Zeilenumbruch bleibt einer.
	 * gescheitert — was nicht geschah, als Titel („Nicht abgehakt“).
	 * onsenden — schließt die Zeile ab; liefert den Grund, wenn der Server ablehnt, sonst ''.
	 * @type {{ zeile: { id: string } | null, titel: string, wozu: string, etikett: string, aktion: string, gescheitert: string, onsenden: (zeile: any, notiz: string) => Promise<string>, onclose: () => void }}
	 */
	let { zeile, titel, wozu, etikett, aktion, gescheitert, onsenden, onclose } = $props();

	let notiz = $state('');
	// Die Zeile, deren Mail gerade hinausgeht; das Fenster kann inzwischen zu einer anderen offen sein.
	/** @type {string | null} */
	let unterwegs = $state(null);

	$effect(() => {
		if (zeile) notiz = '';
	});

	const anfrage = erzeugeDialogAnfrage(() => zeile !== null);
	async function senden() {
		if (!zeile) return;
		const gemeint = zeile;
		unterwegs = gemeint.id;
		const lauf = anfrage.beginne();
		try {
			const grund = await onsenden(gemeint, notiz);
			if (grund) return lauf.scheitert(grund, gescheitert, senden);
			if (zeile?.id === gemeint.id) onclose();
			// Mit der Zeile ist der Knopf weg, der den Fokus zurückbekäme (wie in Wareneingang).
			await tick();
			if (document.activeElement === document.body) document.getElementById('hauptinhalt')?.focus();
		} catch (err) {
			return lauf.scheitert(fehlertext(err), gescheitert, senden);
		} finally {
			unterwegs = null;
		}
	}
</script>

<EingabeDialog
	open={zeile !== null}
	{titel}
	aktion={zeile && unterwegs === zeile.id ? 'Wird gesendet …' : aktion}
	gueltig
	gesperrt={unterwegs !== null}
	{onclose}
	onbestaetigen={senden}
>
	<p class="text-sm wrap-break-word whitespace-pre-line text-on-surface-variant">{wozu}</p>
	<Feld id="notiz-an-lehrkraft" {etikett} bind:value={notiz} maxlength={500} />
</EingabeDialog>
