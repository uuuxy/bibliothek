<!-- @component JahresstatistikKnopf — druckt die Jahresstatistik eines Kalenderjahrs neben der des
     Jahres davor. Das Menü nennt die fünf Jahre, die auch die Bestellberichte anbieten. -->
<script>
	import { snackbars } from '../../stores/snackbars.svelte.js';
	import { PDF_BLOCKIERT, zeigePdfAdresse } from '../../utils/pdfImFenster.js';
	import Button from '../ui/Button.svelte';
	import Icon from '../ui/Icon.svelte';
	import Menue from '../ui/Menue.svelte';

	const laufendes = new Date().getFullYear();
	const jahre = Array.from({ length: 5 }, (_, i) => String(laufendes - i)).map((jahr) => ({
		id: jahr,
		text: jahr
	}));

	/** @param {string} jahr */
	function drucke(jahr) {
		if (!zeigePdfAdresse(`/api/print/jahresstatistik?jahr=${jahr}`))
			snackbars.addToast(PDF_BLOCKIERT, 'warning');
	}
</script>

<Menue etikett="Jahr wählen" eintraege={jahre} onwahl={drucke}>
	{#snippet ausloeser({ offen, umschalten })}
		<Button
			variant="secondary"
			type="button"
			onclick={umschalten}
			aria-haspopup="menu"
			aria-expanded={offen}
		>
			<Icon name="print" />
			Jahresstatistik drucken
			<Icon name="expand_more" class="transition-transform {offen ? 'rotate-180' : ''}" />
		</Button>
	{/snippet}
</Menue>
