<!-- @component SignaturFeld — die Signatur steht auf dem Rückenetikett des Buchs und ist bei
     der Neuanlage eines Bibliotheksbuchs Pflicht; Lernmittel tragen kein Etikett (SignaturWahl).
     Die Pflicht zeigt der Stern an der Beschriftung; den Fehlerzustand bekommt das leere Feld
     wie der Titel erst, wenn ein Klick auf „Speichern" es vermisst hat (BuchFormular). -->
<script>
	import SignaturWahl from '../../../../lib/components/signaturen/SignaturWahl.svelte';
	import { signaturFehlt, signaturPflicht } from './buchFormularRegeln.js';

	/** @type {{ formular: any, verlangt?: boolean }} */
	let { formular = $bindable(), verlangt = false } = $props();

	/** @type {import('../../../../lib/utils/signaturen.js').Signatur[]} */
	let vorhandene = $state([]);
	// Platzhalter aus dem Bestand: die drei größten Signaturen. Ohne Bestand steht kein Beispiel da.
	const beispiele = $derived(
		[...vorhandene]
			.sort((a, b) => b.titel - a.titel)
			.slice(0, 3)
			.map((s) => s.signatur)
			.join(', ')
	);
	const pflicht = $derived(signaturPflicht(formular));
	const fehlt = $derived(verlangt && signaturFehlt(formular));
</script>

<SignaturWahl
	id="buch-signatur"
	etikett="Signatur"
	aria-required={pflicht || undefined}
	bind:value={formular.signatur}
	bind:vorhandene
	autor={formular.author}
	titel={formular.title}
	placeholder={beispiele ? `z. B. ${beispiele}` : 'Signatur suchen'}
	required={pflicht}
	ungueltig={fehlt}
	hint={fehlt
		? 'Ohne Signatur kein Etikett, bitte eine Signatur eintragen. Gespeichert wird erst mit ihr.'
		: formular.istLernmittel
			? 'Lernmittel tragen kein Rückenetikett, die Signatur ist hier nur eine Notiz'
			: 'Wird 1:1 auf das Rücken-Etikett gedruckt, am besten eine vorhandene Signatur'}
/>
