<!-- @component SchadenMeldenHinweis — was die gewählte Meldung bucht, in „Verlust oder Schaden melden“
     und in „Gesuchtes Buch abhaken“; entschieden wird am Server, hier steht nur der Text. -->
<script>
	import { aufgedruckteNummer } from '../../utils/altsoftwareEtikett.js';

	/** ausleihe: Der erste Satz nennt ihr Buch; ohne sie steht es im Dialog schon darüber.
	 * @type {{ ausleihe?: { titel: string, barcode_id: string }, art: string, eingabe: ReturnType<typeof import('./schadenEingabe.svelte.js').erzeugeSchadenEingabe> }} */
	let { ausleihe, art, eingabe } = $props();
	const geraetZustand = $derived(art === 'beschaedigt' ? 'defekt' : 'verloren');
</script>

<p class="text-sm text-on-surface-variant mb-4">
	{#if ausleihe}
		Für <strong>{ausleihe.titel}</strong>, {eingabe.geraet ? 'Gerät' : 'Exemplar'}
		{aufgedruckteNummer(ausleihe.barcode_id)}.
	{/if}
	{#if art === 'gesucht'}
		Die Ausleihe bleibt bestehen. Unter „Meldungen“ steht das Buch als gesucht, bis es zurückgebucht
		oder als verloren gemeldet ist; solange wird es nicht gemahnt.
	{:else if eingabe.geraet && eingabe.ohneForderung}
		Die Ausleihe wird beendet, das Gerät steht danach als {geraetZustand} in der Geräteverwaltung und
		ist nicht ausleihbar. Eine Forderung entsteht nicht: Ersatz von einer Lehrkraft zu verlangen ist Sache
		der Schulleitung, nicht der Bücherei.
	{:else if eingabe.geraet && eingabe.ohneBetrag}
		Die Ausleihe wird beendet, das Gerät steht danach als {geraetZustand} in der Geräteverwaltung und
		ist nicht ausleihbar. Mit 0 € entsteht keine Forderung.
	{:else if eingabe.geraet}
		Die Ausleihe wird beendet, das Gerät steht danach als {geraetZustand} in der Geräteverwaltung und
		ist nicht ausleihbar. Die Forderung steht danach unter „Gebühren &amp; Schäden“ und wird dort bezahlt;
		einen Bescheid gibt es für Geräte nicht.
	{:else if eingabe.ohneForderung}
		Die Ausleihe wird beendet und das Exemplar ausgesondert. Eine Forderung entsteht nicht: Ersatz
		von einer Lehrkraft zu verlangen ist Sache der Schulleitung, nicht der Bücherei.
	{:else if eingabe.ohneBetrag}
		Die Ausleihe wird beendet und das Exemplar ausgesondert. Mit 0 € entsteht keine Forderung.
	{:else}
		Die Ausleihe wird beendet und eine Forderung angelegt; sie steht danach unter „Gebühren &amp;
		Schäden“ und im Mahnwesen unter „Schadensersatz“. Der Bescheid an die Eltern ist der nächste,
		eigene Schritt.
	{/if}
</p>
