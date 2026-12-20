<!-- @component „Gesucht“ an einer Ausleihe: Das Buch ist laut Leser zurückgegeben, aber weder
     zurückgebucht noch im Regal. Leserakte und Buchakte setzen denselben Chip. -->
<script>
	import StatusChip from '../ui/StatusChip.svelte';
	import { formatDatum } from '../../utils/format.js';

	/** @type {{ seit: string }} */
	let { seit } = $props();
</script>

<StatusChip
	text="Gesucht"
	ton="warten"
	tip="Seit {formatDatum(seit)} unter „Meldungen“, wird nicht gemahnt"
/>
