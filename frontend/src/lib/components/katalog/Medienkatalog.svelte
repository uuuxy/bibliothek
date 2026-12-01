<script>
	import KatalogSuche from '../../../inventur/routes/KatalogSuche.svelte';
	import TitelVerwaltung from '../../../inventur/routes/admin/TitelVerwaltung.svelte';
	import { appState } from '../../../inventur/lib/store.svelte.js';
	import Seitenrahmen from '../layout/Seitenrahmen.svelte';
	import GeraeteVerwaltung from './GeraeteVerwaltung.svelte';
	import Signaturen from '../signaturen/Signaturen.svelte';
	import Faecher from './Faecher.svelte';
	import Reiter from '../ui/Reiter.svelte';
	import { darfVerwerfen } from '../../stores/verlassenSchutz.svelte.js';
	import { authStore } from '../../stores/authStore.svelte.js';
	import { hatRecht } from '../../menue.js';

	// Die Fächer sind nur zum Pflegen da; gewählt werden sie am Buch.
	const darfPflegen = $derived(hatRecht(authStore.currentUser, 'edit_books'));
	const reiter = $derived([
		{ id: 'catalog', label: 'Suche & Filter' },
		{ id: 'admin', label: 'Titel-Verwaltung' },
		{ id: 'signaturen', label: 'Signaturen' },
		...(darfPflegen ? [{ id: 'faecher', label: 'Fächer' }] : []),
		{ id: 'geraete', label: 'Geräte' }
	]);

	// Ein Reiter, der nicht dasteht, zeigt auch nichts: Die Fächer gehen mit dem Recht.
	const aktiv = $derived(
		reiter.some((r) => r.id === appState.katalogReiter) ? appState.katalogReiter : 'catalog'
	);

	// Ein anderer Reiter baut die Titel-Verwaltung ab. Ungespeichertes ihrer Maske fragt vorher,
	// über denselben Wächter wie der Wechsel der Seite (uiStore.verlassenSperre).
	/** @param {string} id */
	async function waehleReiter(id) {
		if (id === aktiv || !(await darfVerwerfen())) return;
		appState.katalogReiter = id;
	}
</script>

<Seitenrahmen>
	<Reiter etikett="Medienkatalog Navigation" {aktiv} onwahl={waehleReiter} {reiter} />

	<!-- Content -->
	<div class="w-full">
		{#if aktiv === 'catalog'}
			<KatalogSuche />
		{:else if aktiv === 'admin'}
			<TitelVerwaltung />
		{:else if aktiv === 'signaturen'}
			<Signaturen />
		{:else if aktiv === 'faecher'}
			<Faecher />
		{:else if aktiv === 'geraete'}
			<GeraeteVerwaltung />
		{/if}
	</div>
</Seitenrahmen>
