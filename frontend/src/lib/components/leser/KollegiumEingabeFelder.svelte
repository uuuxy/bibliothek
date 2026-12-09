<!-- @component KollegiumEingabeFelder — die Eingabefelder für jede Art im Kollegium.

     Kurz mit Absicht. Was hier nicht steht, steht auch nicht zufällig woanders:

       - Keine Klasse und kein Abgangsjahr. Mit einer Klasse stünde die Lehrkraft in den
         Klassenlisten und im LUSD-Abgleich.
       - Kein Geburtsdatum. Es ist der Schlüssel des LUSD-Imports, und ein Kollege kommt
         nie aus der LUSD, es zu erheben, hätte keinen Zweck.
       - Keine Rolle. Eine Rolle vergibt der Administrator eigens; wer keine hat, ist
         Kollegium, der Grundzustand jeder Lehrkraft.

     Die Schul-E-Mail ist Pflicht. Sie ist keine Kontaktangabe, sondern der Schlüssel: Aus
     ihr entsteht das Anmeldekonto, und weil sie eindeutig ist, findet die spätere
     Selbstanmeldung über „Mein Portal" genau diesen Eintrag wieder. Ohne sie stünde die
     Person danach zweimal in der Leserdatei, Ausweis und Ausleihen am ersten Eintrag, die
     Anmeldung am zweiten. Geführt wird die Adresse an einer Stelle, am Konto.

     Praktikum und Fachbereich bekommen keinen Zugang (artMitKonto): Das Feld ist bei ihnen
     verschlossen, und es entsteht nur der Eintrag in der Leserdatei. -->
<script>
	import Feld from '../ui/Feld.svelte';
	import Icon from '../ui/Icon.svelte';
	import { artMitKonto } from './leserArt.js';

	/** @type {{ art?: string, vorname: string, nachname: string, barcode: string, email: string, fehler?: Record<string, string> }} */
	let {
		art = 'lehrkraft',
		vorname = $bindable(),
		nachname = $bindable(),
		barcode = $bindable(),
		email = $bindable(),
		// Der Satz je Feld unter dem Schlüssel der Anfrage; er ersetzt den Hilfetext, M3 (Text
		// fields): „replace supporting text with error text“.
		fehler = {}
	} = $props();

	const mitKonto = $derived(artMitKonto(art));
	// Ein Fachbereich ist keine Person: Die Beispiele zeigen, wie sein Name gemeint ist.
	const fachbereich = $derived(art === 'fachbereich');
</script>

<Feld
	etikett="Vorname"
	aria-required="true"
	bind:value={vorname}
	placeholder={fachbereich ? 'z. B. Fachbereich' : 'z. B. Katrin'}
	ungueltig={!!fehler.vorname}
	hint={fehler.vorname}
/>

<Feld
	etikett="Nachname"
	aria-required="true"
	bind:value={nachname}
	placeholder={fachbereich ? 'z. B. Erdkunde' : 'z. B. Wendland'}
	ungueltig={!!fehler.nachname}
	hint={fehler.nachname}
/>

<Feld
	etikett="Schul-E-Mail"
	aria-required={mitKonto || undefined}
	type="email"
	bind:value={email}
	placeholder={mitKonto ? 'vorname.nachname@schule.de' : ''}
	disabled={!mitKonto}
	ungueltig={!!fehler.email}
	hint={fehler.email ||
		(mitKonto
			? 'Damit entsteht der Zugang zu „Mein Portal“, und die Person steht später nicht doppelt da'
			: 'Praktikum und Fachbereich bekommen keinen Zugang zu „Mein Portal“')}
/>

<Feld
	etikett="Ausweisnummer"
	bind:value={barcode}
	placeholder="Wird automatisch vergeben, wenn leer"
	ungueltig={!!fehler.barcode_id}
	hint={fehler.barcode_id}
/>

<div
	class="flex items-start gap-3 rounded-xl border border-outline-variant px-4 py-3 text-sm text-on-surface-variant"
>
	<Icon name="info" class="text-outline" />
	{#if mitKonto}
		<p>
			Es entstehen ein Eintrag in der Leserdatei, über den an der Theke Bücher auf diese Person
			gehen, <span class="text-body-medium-emphasized">und ihr Zugang zu „Mein Portal“</span>.
			Anmelden wird sie sich mit ihrer Schuladresse und ihrem Mail-Passwort; ein Passwort speichern
			wir nicht. Eine
			<span class="text-body-medium-emphasized">Rolle</span> bekommt sie hier nicht, die vergibt der Administrator
			eigens in Benutzer &amp; Rechte.
		</p>
	{:else}
		<p>
			Es entsteht nur ein Eintrag in der Leserdatei, damit an der Theke Bücher darauf gebucht werden
			können. Einen Zugang zu „Mein Portal“ gibt es nicht.
		</p>
	{/if}
</div>
