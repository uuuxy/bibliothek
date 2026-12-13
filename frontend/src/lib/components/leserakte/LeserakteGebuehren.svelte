<!-- @component LeserakteGebuehren — der Reiter „Gebühren & Schäden" der Akte: die
     Forderungen und die Bescheide dazu.

     Eigener Reiter, damit beides nicht unter einer langen Ausleihliste aus dem Fenster
     rutscht; die Zahl am Reiter und die Zeile im Konto-Status sagen vorher, ob etwas offen ist. -->
<script>
	import LeserGebuehrenKarte from './LeserGebuehrenKarte.svelte';
	import LeserBescheideKarte from './LeserBescheideKarte.svelte';
	import ListenNichtGeladen from '../leser/ListenNichtGeladen.svelte';
	import SuchZustand from '../ui/SuchZustand.svelte';

	/**
	 * @type {{
	 *   schuelerId?: string,
	 *   gebuehren: any[],
	 *   bescheide: any[],
	 *   fehlendeListen?: { name: string, grund: string }[],
	 *   rechte?: { forderungen?: boolean, bescheidErstellen?: boolean },
	 *   onChanged: () => void
	 * }}
	 */
	let {
		schuelerId = '',
		gebuehren = [],
		bescheide = [],
		fehlendeListen = [],
		rechte = {},
		onChanged
	} = $props();
</script>

<div class="relative flex flex-col gap-6 h-full min-h-100 animate-fade-in mt-4">
	<ListenNichtGeladen listen={fehlendeListen} onErneut={onChanged} />

	{#if fehlendeListen.length === 0 && gebuehren.length === 0 && bescheide.length === 0}
		<SuchZustand symbol="receipt_long" titel="Keine Gebühren oder Schäden" />
	{/if}

	<LeserGebuehrenKarte {schuelerId} {gebuehren} {rechte} {onChanged} />

	<LeserBescheideKarte {bescheide} />
</div>
