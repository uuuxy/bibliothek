<!-- @component InventurLaufAktionen — der Abschluss am Ende einer laufenden Inventur. Der Weg
     zurück zur Übersicht ist der Pfeil oben in Inventur.svelte. -->
<script>
	import Button from '../ui/Button.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';

	/** @type {{ ablauf: any, darfVerwalten: boolean, focusInput: () => void }} */
	let { ablauf, darfVerwalten, focusInput } = $props();
</script>

<div class="pt-8 border-t border-outline-variant flex justify-end gap-2">
	{#if darfVerwalten}
		<!-- M3 Progress indicators: „A circular indicator can be placed in a button to show that the
		     button’s action is currently in progress.“ -->
		<Button
			variant="danger"
			size="lg"
			onclick={() => ablauf.abschliessenNachRueckfrage(focusInput)}
			disabled={ablauf.schliesstAb}
			class="px-6"
		>
			{#if ablauf.schliesstAb}
				<Ladekreis size="sm" farbe="aktuell" />
				Wird abgeschlossen …
			{:else}
				Inventur abschließen
			{/if}
		</Button>
	{/if}
</div>
