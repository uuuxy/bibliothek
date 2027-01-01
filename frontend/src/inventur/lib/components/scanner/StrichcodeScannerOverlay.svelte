<script>
	import KameraScanner from '$lib/components/scanner/KameraScanner.svelte';
	import Dialog from '../../../../lib/components/ui/Dialog.svelte';

	let { isScanning = $bindable(), onScan } = $props();
	let scanStatus = $state('');

	/**
	 * @param {string} code
	 */
	function beiScan(code) {
		onScan(code);
		isScanning = false;
	}
</script>

<Dialog open={isScanning} onclose={() => (isScanning = false)} kreuz>
	{#snippet header()}
		<h3 class="dialog-titel">ISBN scannen</h3>
	{/snippet}
	<div class="p-6">
		<KameraScanner
			onDecode={beiScan}
			onStatusChange={(/** @type {string} */ s) => (scanStatus = s)}
		/>
		<p class="text-center text-sm text-on-surface-variant mt-2">{scanStatus}</p>
	</div>
</Dialog>
