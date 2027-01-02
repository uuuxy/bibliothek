<!-- @component NotizDialog — das Fenster hinter „Abhaken“ an einer Meldung und „Bereitstellen“ an einem
     Klassensatz. Die Notiz steht in der Mail an die Lehrkraft: „24 von 30, Rest bei der 8a“ oder
     „bestellt, kommt Anfang September“ erspart die Rückfrage im Flur. Das Fenster verdeckt die Zeile,
     deshalb nennt es sie noch einmal. Einen Scan nimmt die Notiz nicht an: Unter „Anfragen“ gilt er
     einem Buch. -->
<script>
	import EingabeDialog from '../ui/EingabeDialog.svelte';
	import Feld from '../ui/Feld.svelte';
	import { erzeugeZeilenAbschluss } from './zeilenAbschluss.svelte.js';

	/**
	 * zeile — wozu das Fenster offen ist; null = zu.
	 * wozu — die Zeile in Worten; ein Zeilenumbruch bleibt einer.
	 * gescheitert — was nicht geschah, als Titel („Nicht abgehakt“).
	 * onsenden — schließt die Zeile ab; liefert den Grund, wenn der Server ablehnt, sonst ''.
	 * @type {{ zeile: { id: string } | null, titel: string, wozu: string, etikett: string, aktion: string, gescheitert: string, onsenden: (zeile: any, notiz: string) => Promise<string>, onclose: () => void }}
	 */
	let { zeile, titel, wozu, etikett, aktion, gescheitert, onsenden, onclose } = $props();

	let notiz = $state('');

	$effect(() => {
		if (zeile) notiz = '';
	});

	const abschluss = erzeugeZeilenAbschluss(
		() => zeile,
		() => onclose()
	);
</script>

<EingabeDialog
	open={zeile !== null}
	{titel}
	aktion={abschluss.laeuft ? 'Wird gesendet …' : aktion}
	gueltig
	gesperrt={abschluss.gesperrt}
	{onclose}
	onbestaetigen={() => abschluss.schliesseAb((z) => onsenden(z, notiz), gescheitert)}
>
	<p class="text-sm wrap-break-word whitespace-pre-line text-on-surface-variant">{wozu}</p>
	<Feld id="notiz-an-lehrkraft" {etikett} bind:value={notiz} maxlength={500} />
</EingabeDialog>
