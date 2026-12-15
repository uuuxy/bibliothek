<!-- @component SchadenMeldenHinweis — der Satz oben im Dialog „Verlust oder Schaden melden“: was
     die gewählte Meldung bucht. Eine eigene Datei, weil der Dialog mit der Wahl „gesucht“ über
     200 Zeilen wüchse; entschieden wird am Server, hier steht nur der Text. -->
<script>
	/** @type {{ ausleihe: { titel: string, barcode_id: string }, art: string, geraet: boolean, ohneForderung: boolean }} */
	let { ausleihe, art, geraet, ohneForderung } = $props();
	const geraetZustand = $derived(art === 'beschaedigt' ? 'defekt' : 'verloren');
</script>

<p class="text-sm text-on-surface-variant mb-4">
	Für <strong>{ausleihe.titel}</strong>, {geraet ? 'Gerät' : 'Exemplar'}
	{ausleihe.barcode_id}.
	{#if art === 'gesucht'}
		Die Ausleihe bleibt bestehen. Unter „Meldungen“ steht das Buch als gesucht, bis es zurückgebucht
		oder als verloren gemeldet ist; solange wird es nicht gemahnt.
	{:else if geraet && ohneForderung}
		Die Ausleihe wird beendet, das Gerät steht danach als {geraetZustand} in der Geräteverwaltung und
		ist nicht ausleihbar. Eine Forderung entsteht nicht: Ersatz von einer Lehrkraft zu verlangen ist Sache
		der Schulleitung, nicht der Bücherei.
	{:else if geraet}
		Die Ausleihe wird beendet, das Gerät steht danach als {geraetZustand} in der Geräteverwaltung und
		ist nicht ausleihbar. Die Forderung steht danach unter „Gebühren &amp; Schäden“ und wird dort bezahlt;
		einen Bescheid gibt es für Geräte nicht.
	{:else if ohneForderung}
		Die Ausleihe wird beendet und das Exemplar ausgesondert. Eine Forderung entsteht nicht: Ersatz
		von einer Lehrkraft zu verlangen ist Sache der Schulleitung, nicht der Bücherei.
	{:else}
		Die Ausleihe wird beendet und eine Forderung angelegt; sie steht danach unter „Gebühren &amp;
		Schäden“ und im Mahnwesen unter „Schadensersatz“. Der Bescheid an die Eltern ist der nächste,
		eigene Schritt.
	{/if}
</p>
