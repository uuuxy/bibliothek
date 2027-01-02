<!-- @component SchadenFelder — „Grund“ und „Ersatzbetrag“ zu einem Verlust oder Schaden, in „Verlust oder
     Schaden melden“ und in „Gesuchtes Buch abhaken“. Werte und Vorschlag hält schadenEingabe.svelte.js. -->
<script>
	import Feld from '../ui/Feld.svelte';

	/** verlangt: Die Aktion ist gedrückt; fehlt etwas, nennt es jetzt das Feld.
	 * @type {{ eingabe: ReturnType<typeof import('./schadenEingabe.svelte.js').erzeugeSchadenEingabe>, verlangt: boolean }} */
	let { eingabe, verlangt } = $props();
	const grundFehlt = $derived(verlangt && eingabe.grundFehlt);
	const betragFehlt = $derived(verlangt && eingabe.betragFehlt);
</script>

<Feld
	id="damage-reason"
	etikett="Grund"
	aria-required="true"
	bind:value={eingabe.grund}
	data-nimmt-scan="text"
	placeholder="z. B. Wasserschaden, Verloren …"
	ungueltig={grundFehlt}
	hint={grundFehlt ? 'Bitte den Grund eintragen' : ''}
/>
{#if eingabe.mitBetrag}
	<Feld
		id="damage-amount"
		etikett="Ersatzbetrag"
		type="number"
		step="0.01"
		min="0"
		aria-required="true"
		ungueltig={betragFehlt}
		hint={betragFehlt ? 'Bitte den Ersatzbetrag eintragen' : eingabe.herleitung}
		bind:value={eingabe.betrag}
	>
		{#snippet nachlaufend()}€{/snippet}
	</Feld>
{/if}
