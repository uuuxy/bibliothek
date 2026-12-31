<!-- @component LeserakteReiter — die Reiter der Leserakte, rechts daneben die Zahl der Ausleihen.

     Die Zahl ist Text und kein Zähler am Reiter: Der steht für Meldungen und verschwindet, sobald
     man sie gesehen hat (M3 Tabs, Badges). Sie steht nur im Reiter der Ausleihen. -->
<script>
	import Reiter from '../ui/Reiter.svelte';
	import { anzahlText } from '../../utils/format.js';

	/** @type {{ aktiv: string, onwahl: (id: string) => void, ausleihen: number, gebuehren: number }} */
	let { aktiv, onwahl, ausleihen, gebuehren } = $props();
</script>

<div class="flex items-end">
	<Reiter
		etikett="Leserakte"
		reiter={[
			{ id: 'ausleihen', label: 'Ausleihen & Reservierungen' },
			{ id: 'gebuehren', label: 'Gebühren & Schäden', anzahl: gebuehren },
			{ id: 'stammdaten', label: 'Stammdaten & Adresse' }
		]}
		{aktiv}
		{onwahl}
		klasse="min-w-0 flex-1"
	/>
	{#if aktiv === 'ausleihen'}
		<!-- Die Liste trägt auch verliehene Geräte, darum zählt die Zeile Ausleihen und keine Bücher.
		     Der Strich setzt den der Reiter fort. -->
		<p class="shrink-0 border-b border-outline-variant pb-3 pl-6 text-sm text-on-surface-variant">
			{anzahlText(ausleihen, 'Ausleihe', 'Ausleihen')}
		</p>
	{/if}
</div>
