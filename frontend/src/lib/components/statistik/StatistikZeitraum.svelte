<!-- @component StatistikZeitraum — der Zeitraum für Renner und Fächer. Er steht an ihrer Karte, nicht über
     den Kennzahlen: Dort läse sich „Verluste & Schäden“ unter „Monat“ wie die Zahl des Monats (M3
     Layout, Spacing: „buttons should be close to the content they’re affecting“). -->
<script>
	import { appState } from '../../../inventur/lib/store.svelte.js';
	import Segmente from '../ui/Segmente.svelte';

	const ZEITRAEUME = [
		{ wert: 'all', text: 'Alle' },
		{ wert: 'schuljahr', text: 'Schuljahr' },
		{ wert: 'monat', text: 'Monat' }
	];
	const auswahl = $derived(appState.statistikAuswahl);
</script>

<div class="flex flex-wrap items-center gap-2 max-sm:w-full sm:me-4">
	<span class="text-sm font-medium text-on-surface-variant">Zeitraum</span>
	<Segmente
		etikett="Zeitraum filtern"
		optionen={ZEITRAEUME}
		wert={auswahl.zeitraum}
		onwahl={(v) => (auswahl.zeitraum = v)}
	/>
</div>
