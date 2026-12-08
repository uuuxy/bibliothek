<!-- @component NotizZeile — die Zeile unter einer Reservierung oder Meldung, in der die Bibliothek
     vor dem Abschließen eine Notiz schreibt. Sie landet in der Mail an die Lehrkraft: „24 von 30,
     Rest bei der 8a" oder „bestellt, kommt Anfang September" erspart die Rückfrage im Flur. -->
<script>
	import Button from '../ui/Button.svelte';
	import { UNTER_WAEHLBARER_ZEILE } from '../ui/BuchZeile.svelte';
	import Feld from '../ui/Feld.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';

	/** laeuft: Diese Zeile wird gerade abgeschlossen; gesperrt: irgendeine.
	 *  @type {{ notiz: string, etikett: string, knopf: string, laeuft: boolean, gesperrt: boolean, onsenden: () => void, onabbrechen: () => void }} */
	let { notiz = $bindable(), etikett, knopf, laeuft, gesperrt, onsenden, onabbrechen } = $props();
</script>

<!-- Reicht die Breite nicht für beides, stehen die Knöpfe unter dem Feld. -->
<li class="flex flex-wrap items-center gap-2 pb-3 {UNTER_WAEHLBARER_ZEILE}">
	<Feld
		bind:value={notiz}
		maxlength={500}
		placeholder={etikett}
		aria-label={etikett}
		feld="grow basis-64"
	/>
	<div class="ml-auto flex flex-wrap items-center justify-end gap-2">
		<Button variant="secondary" size="sm" onclick={onabbrechen}>Abbrechen</Button>
		<Button variant="primary" size="sm" onclick={onsenden} disabled={gesperrt}>
			{#if laeuft}
				<Ladekreis size="sm" farbe="aktuell" />
			{:else}
				{knopf}
			{/if}
		</Button>
	</div>
</li>
