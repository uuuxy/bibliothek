<!-- @component Systematik — „Systematik & Schlagworte“ unter System: die drei Listen, aus denen sich
     ein Buch bedient.

     Nicht im Medienkatalog: Gepflegt werden sie ein paar Mal im Jahr. Eine neue Signatur entsteht am
     Buch und bei der Bestellung, ein Schlagwort beim Eintragen, und die Bücher einer Signatur findet
     auch „Suche & Filter“. -->
<script>
	import { appState } from '../../../inventur/lib/store.svelte.js';
	import { authStore } from '../../stores/authStore.svelte.js';
	import { hatRecht } from '../../menue.js';
	import Seitenrahmen from '../layout/Seitenrahmen.svelte';
	import Signaturen from '../signaturen/Signaturen.svelte';
	import Reiter from '../ui/Reiter.svelte';
	import Faecher from './Faecher.svelte';
	import Schlagworte from './Schlagworte.svelte';
	import { SYSTEMATIK_REITER } from './systematikReiter.js';

	const reiter = $derived(
		SYSTEMATIK_REITER.filter((r) =>
			r.rechte.every((recht) => hatRecht(authStore.currentUser, recht))
		)
	);
	// Ein Reiter, der nicht dasteht, zeigt auch nichts; die Wahl davor bleibt gemerkt.
	const aktiv = $derived(
		reiter.some((r) => r.id === appState.systematikReiter)
			? appState.systematikReiter
			: (reiter[0]?.id ?? '')
	);
</script>

<Seitenrahmen>
	{#if aktiv}
		<Reiter
			etikett="Systematik & Schlagworte"
			{aktiv}
			onwahl={(id) => (appState.systematikReiter = id)}
			{reiter}
		/>
	{:else}
		<p class="text-sm text-on-surface-variant">
			Signaturen und Fächer brauchen zusätzlich das Recht „Medienkatalog anzeigen“
		</p>
	{/if}

	<div class="w-full">
		{#if aktiv === 'signaturen'}
			<Signaturen />
		{:else if aktiv === 'faecher'}
			<Faecher />
		{:else if aktiv === 'schlagworte'}
			<Schlagworte />
		{/if}
	</div>
</Seitenrahmen>
