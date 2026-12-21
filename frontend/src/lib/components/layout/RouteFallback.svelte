<script>
	import { uiStore } from '../../stores/uiStore.svelte.js';
	import Button from '../ui/Button.svelte';
	import Icon from '../ui/Icon.svelte';

	// Der Router rendert diese Komponente nur in seinem {:else}: wenn ein activeTab gesetzt
	// ist, den kein Zweig behandelt. Ohne sie stünde dort eine weiße Seite.
</script>

<div class="w-full flex flex-col items-center justify-center py-24 text-center animate-fade-in">
	<Icon name="error" groesse={40} class="text-on-surface-variant mx-auto mb-3 block" />
	<h2 class="text-lg text-on-surface">Ansicht nicht gefunden</h2>
	<p class="mt-1 text-sm text-on-surface-variant">
		Dieser Bereich ist unbekannt oder nicht verfügbar
	</p>
	<Button onclick={() => (uiStore.activeTab = 'kiosk')} class="mt-5">Zur Startseite</Button>
</div>
