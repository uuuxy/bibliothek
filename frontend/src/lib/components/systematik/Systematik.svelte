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

	// Der Menüpunkt verlangt edit_systematik, womit alle drei gepflegt werden. Die Fächer und die
	// Bücher einer Signatur liest der Server aber nur mit view_books; ein Reiter dafür wäre ohne das
	// Recht eine Tür ins Leere. „Schlagworte“ bleibt immer, es liest mit edit_systematik.
	const REITER = [
		{ id: 'signaturen', label: 'Signaturen', rechte: ['view_books'] },
		{ id: 'faecher', label: 'Fächer', rechte: ['view_books'] },
		{ id: 'schlagworte', label: 'Schlagworte', rechte: [] }
	];
	const reiter = $derived(
		REITER.filter((r) => r.rechte.every((recht) => hatRecht(authStore.currentUser, recht)))
	);
	// Ein Reiter, der nicht dasteht, zeigt auch nichts; die Wahl davor bleibt gemerkt.
	const aktiv = $derived(
		reiter.some((r) => r.id === appState.systematikReiter)
			? appState.systematikReiter
			: (reiter[0]?.id ?? '')
	);
</script>

<Seitenrahmen>
	<Reiter
		etikett="Systematik & Schlagworte"
		{aktiv}
		onwahl={(id) => (appState.systematikReiter = id)}
		{reiter}
	/>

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
