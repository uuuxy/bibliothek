<!-- @component SignaturFeld — die Signatur steht auf dem Rückenetikett des Buchs und ist bei
     der Neuanlage eines Bibliotheksbuchs Pflicht; Lernmittel tragen kein Etikett. Vorgeschlagen
     werden die Signaturen, die im Bestand vorkommen: Ein erfundenes Wort stünde in keinem Regal.
     Die Pflicht zeigt der Stern an der Beschriftung; den Fehlerzustand bekommt das leere Feld
     wie der Titel erst, wenn ein Klick auf „Speichern" es vermisst hat (BuchFormular). -->
<script>
	import VorschlagFeld from '../../../../lib/components/ui/VorschlagFeld.svelte';
	import SignaturCoverVorschau from '../../../../lib/components/signaturen/SignaturCoverVorschau.svelte';
	import { ladeSignaturen, signaturMitKuerzel } from '../../../../lib/utils/signaturen.js';
	import { signaturFehlt, signaturPflicht } from './buchFormularRegeln.js';

	/** @type {{ formular: any, verlangt?: boolean }} */
	let { formular = $bindable(), verlangt = false } = $props();

	/** @type {{ signatur: string, titel: number }[]} */
	let vorhandene = $state([]);
	$effect(() => {
		let abgebrochen = false;
		ladeSignaturen().then((liste) => {
			if (!abgebrochen) vorhandene = liste;
		});
		return () => {
			abgebrochen = true;
		};
	});
	// Platzhalter aus dem Bestand: die drei größten Regale. Ohne Bestand steht kein Beispiel da.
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

<VorschlagFeld
	id="buch-signatur"
	etikett="Signatur"
	aria-required={pflicht || undefined}
	bind:value={formular.signatur}
	vorschlaege={vorhandene.map((s) => ({ wert: s.signatur, zusatz: `${s.titel} Titel` }))}
	onwaehlen={(wert) => (formular.signatur = signaturMitKuerzel(wert, formular.author, formular.title))}
	placeholder={beispiele ? `z. B. ${beispiele}` : 'Signatur des Regals'}
	required={pflicht}
	ungueltig={fehlt}
	hint={fehlt
		? 'Ohne Signatur kein Etikett, bitte Systematik-Kürzel eintragen. Gespeichert wird erst mit ihr.'
		: formular.istLernmittel
			? 'Lernmittel tragen kein Rückenetikett, die Signatur ist hier nur eine Notiz'
			: 'Wird 1:1 auf das Rücken-Etikett gedruckt, am besten eine vorhandene Regaladresse'}
>
	{#snippet vorschau(/** @type {string} */ wert)}
		<SignaturCoverVorschau signatur={wert} />
	{/snippet}
</VorschlagFeld>
