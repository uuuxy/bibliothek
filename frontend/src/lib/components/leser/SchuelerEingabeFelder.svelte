<!-- @component SchuelerEingabeFelder — die Eingabefelder für einen neuen Schüler.

     Die Klasse wird aus den Klassen der Schule gewählt (GET /api/klassen), nicht getippt:
     Ein Tippfehler legte sonst eine Klasse an, die es an der Schule nicht gibt. Eine ganz
     neue Klasse kommt mit dem
     LUSD-Abgleich. Ließen sich die Klassen nicht laden, sagt das der Fehlertext statt des
     Hinweises auf den LUSD-Abgleich (klassenVorschlaege.svelte.js).

     Das Geburtsdatum ist Pflicht, nicht als Stammdatum, sondern als Schlüssel: Der
     LUSD-Export der Schule hat keine Schüler-ID; der Import erkennt einen von Hand
     angelegten Schüler nur über Name + Geburtsdatum wieder. Ohne Datum entstünde beim
     nächsten Import ein Duplikat. Das Backend lehnt es ebenfalls ab (zwei Türen). -->
<script>
	import Select from '../ui/Select.svelte';
	import Feld from '../ui/Feld.svelte';
	import Datumsfeld from '../ui/Datumsfeld.svelte';
	import { klassenLadefehler, klassenPlatzhalter } from './klassenVorschlaege.svelte.js';

	/**
	 * @type {{
	 *   vorname: string, nachname: string, geburtsdatum: string,
	 *   klasse: string, barcode: string,
	 *   klassen: string[], klassenFehler?: string,
	 *   fehler?: Record<string, string>
	 * }}
	 */
	let {
		vorname = $bindable(),
		nachname = $bindable(),
		geburtsdatum = $bindable(),
		klasse = $bindable(),
		barcode = $bindable(),
		klassen = [],
		klassenFehler = '',
		// Der Satz je Feld unter dem Schlüssel der Anfrage; er ersetzt den Hilfetext, M3 (Text
		// fields): „replace supporting text with error text“.
		fehler = {}
	} = $props();

	const klassenOptionen = $derived(klassen.map((k) => ({ value: k, label: k })));
</script>

<Feld
	etikett="Vorname"
	aria-required="true"
	bind:value={vorname}
	placeholder="z. B. Max"
	ungueltig={!!fehler.vorname}
	hint={fehler.vorname}
/>

<Feld
	etikett="Nachname"
	aria-required="true"
	bind:value={nachname}
	placeholder="z. B. Mustermann"
	ungueltig={!!fehler.nachname}
	hint={fehler.nachname}
/>

<Datumsfeld
	etikett="Geburtsdatum"
	required
	bind:value={geburtsdatum}
	ungueltig={!!fehler.geburtsdatum}
	hint={fehler.geburtsdatum ||
		'Pflicht: Der LUSD-Import erkennt den Schüler nur über Name + Geburtsdatum wieder. Ohne Datum würde er beim nächsten Import doppelt angelegt.'}
/>

<div class="grid gap-y-1.5">
	<label for="schueler-klasse" class="text-sm font-medium text-on-surface-variant">
		Klasse<span aria-hidden="true">*</span>
	</label>
	<Select
		id="schueler-klasse"
		bind:value={klasse}
		options={klassenOptionen}
		placeholder={klassenPlatzhalter(klassen.length, klassenFehler)}
		aria-invalid={!!fehler.klasse || undefined}
	/>
	{#if fehler.klasse}
		<span role="alert" class="text-xs text-error">{fehler.klasse}</span>
	{:else if klassenFehler}
		<span role="alert" class="text-xs text-error">{klassenLadefehler(klassenFehler)}</span>
	{:else if !klassen.length}
		<span class="text-xs text-on-surface-variant">Die Klassen kommen mit dem LUSD-Abgleich</span>
	{/if}
</div>

<Feld
	etikett="Ausweisnummer"
	bind:value={barcode}
	placeholder="Wird automatisch generiert, wenn leer"
	ungueltig={!!fehler.barcode_id}
	hint={fehler.barcode_id}
/>
