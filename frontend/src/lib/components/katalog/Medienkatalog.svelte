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

	// Ein anderer Reiter baut die Titel-Verwaltung ab. Ungespeichertes ihrer Maske fragt vorher,
	// über denselben Wächter wie der Wechsel der Seite (uiStore.verlassenSperre).
	/** @param {string} id */
	async function waehleReiter(id) {
		if (id === appState.katalogReiter || !(await darfVerwerfen())) return;
		appState.katalogReiter = id;
	}
</script>

<Seitenrahmen>
	<Reiter
		etikett="Medienkatalog Navigation"
		aktiv={appState.katalogReiter}
		onwahl={waehleReiter}
		{reiter}
	/>

	<!-- Content -->
	<div class="w-full">
		{#if appState.katalogReiter === 'catalog'}
			<KatalogSuche />
		{:else if appState.katalogReiter === 'admin'}
			<TitelVerwaltung />
		{:else if appState.katalogReiter === 'signaturen'}
			<Signaturen />
		{:else if appState.katalogReiter === 'faecher'}
			<Faecher />
		{:else if appState.katalogReiter === 'geraete'}
			<GeraeteVerwaltung />
		{/if}
	</div>
</Seitenrahmen>
