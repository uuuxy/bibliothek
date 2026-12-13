<script>
	import Logbuch from './Logbuch.svelte';
	import VerwaltungsProtokoll from './VerwaltungsProtokoll.svelte';
	import ThekenAuskunft from './ThekenAuskunft.svelte';
	import { authStore } from '../../stores/authStore.svelte.js';
	import Seitenrahmen from '../layout/Seitenrahmen.svelte';
	import Reiter from '../ui/Reiter.svelte';
	import { hatRecht } from '../../menue.js';
	import { SYSTEM_LOGS_REITER } from './systemLogsReiter.js';

	let wahl = $state('system');
	const reiter = $derived(
		SYSTEM_LOGS_REITER.filter((r) => hatRecht(authStore.currentUser, r.recht))
	);
	// Ein Reiter, der nicht dasteht, zeigt auch nichts: Das Recht kann beim Entsperren fehlen.
	const aktiverReiter = $derived(reiter.some((r) => r.id === wahl) ? wahl : (reiter[0]?.id ?? ''));
</script>

<Seitenrahmen>
	<Reiter etikett="System-Logs" {reiter} aktiv={aktiverReiter} onwahl={(id) => (wahl = id)} />

	<div class="flex-1 overflow-y-auto">
		{#if aktiverReiter === 'system'}
			<div class="animate-fade-in h-full">
				<Logbuch />
			</div>
		{:else if aktiverReiter === 'admin'}
			<div class="animate-fade-in h-full">
				<VerwaltungsProtokoll />
			</div>
		{:else if aktiverReiter === 'thekenauskunft'}
			<div class="animate-fade-in h-full">
				<ThekenAuskunft />
			</div>
		{/if}
	</div>
</Seitenrahmen>
