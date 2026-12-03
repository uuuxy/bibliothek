<!-- @component HilfeText — ein Text der Hilfe; „[Wortlaut](https://…)“ darin wird ein unterstrichener
     Link. Er öffnet in einem neuen Tab, weil man im selben Tab das Programm verließe; der Wortlaut
     sagt es, Google, Link text: „let the reader know that the link opens differently than expected“. -->
<script>
	import { textTeile } from './hilfeInhalt.js';

	/** @type {{ text: string }} */
	let { text } = $props();
</script>

{#each textTeile(text) as teil, n (n)}{#if teil.adresse}<a
			href={teil.adresse}
			target="_blank"
			rel="noopener noreferrer"
			class="underline"
		>
			{teil.text}
		</a>{:else}{teil.text}{/if}{/each}
