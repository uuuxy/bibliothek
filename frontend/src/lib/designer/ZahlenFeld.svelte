<!-- @component ZahlenFeld — beschriftetes Zahlenfeld des Ausweis-Designers, die Einheit rechts im Feld
     (M3, Text fields: „suffix text such as unit of measurement"); Vorgabe mm, die Schriftgröße nennt pt.
     War ein Snippet in Eigenschaften; als eigene Datei kann auch der
     Text-Bereich es benutzen, ohne dass beide dasselbe zweimal beschreiben.

     Rundet auf eine Nachkommastelle: Der Designer rechnet in mm mit
     Fließkommazahlen, ungerundet stünden im Feld sonst Werte wie 12.300000000001.
     Nach der Eingabe steht im Feld der Wert, der gilt: Ein Maß über die Karte hinaus nimmt der
     Designer nicht an, und das Feld zeigte sonst weiter die getippte Zahl. -->
<script>
	import Feld from '../components/ui/Feld.svelte';

	/**
	 * @type {{
	 *   etikett: string, value: number, min: number, max?: number, step: number, einheit?: string,
	 *   onInput: (v: number) => void
	 * }}
	 */
	let { etikett, value, min, max, step, einheit = 'mm', onInput } = $props();
</script>

<Feld
	type="number"
	{etikett}
	{min}
	{max}
	{step}
	value={Math.round(value * 10) / 10}
	oninput={(e) => onInput(parseFloat(/** @type {HTMLInputElement} */ (e.currentTarget).value) || 0)}
	onchange={(e) => {
		/** @type {HTMLInputElement} */ (e.currentTarget).value = String(Math.round(value * 10) / 10);
	}}
>
	{#snippet nachlaufend()}{einheit}{/snippet}
</Feld>
