<script>
	import KatalogSuche from '../../../inventur/routes/KatalogSuche.svelte';
	import TitelVerwaltung from '../../../inventur/routes/admin/TitelVerwaltung.svelte';
	import { appState } from '../../../inventur/lib/store.svelte.js';
	import Seitenrahmen from '../layout/Seitenrahmen.svelte';
	import Buecherstapel from './Buecherstapel.svelte';
	import GeraeteVerwaltung from './GeraeteVerwaltung.svelte';
	import Reiter from '../ui/Reiter.svelte';
	import { rollstandBehalten } from '../ui/rollstandBehalten.svelte.js';
	import { hatRecht } from '../../menue.js';
	import { authStore } from '../../stores/authStore.svelte.js';
	import { darfVerwerfen } from '../../stores/verlassenSchutz.svelte.js';

	// Den Stapel füllt, wer damit etwas tun darf: Exemplare umstellen oder löschen.
	const darfStapeln = $derived(
		hatRecht(authStore.currentUser, 'edit_copies') ||
			hatRecht(authStore.currentUser, 'delete_copies')
	);
	const reiter = $derived([
		{ id: 'catalog', label: 'Suche & Filter' },
		{ id: 'admin', label: 'Titel-Verwaltung' },
		{ id: 'geraete', label: 'Geräte' },
		...(darfStapeln ? [{ id: 'stapel', label: 'Bücherstapel' }] : [])
	]);

	// Ein anderer Reiter baut die Titel-Verwaltung ab. Ungespeichertes ihrer Maske fragt vorher,
	// über denselben Wächter wie der Wechsel der Seite (uiStore.verlassenSperre).
	/** @param {string} id */
	async function waehleReiter(id) {
		if (id === appState.katalogReiter || !(await darfVerwerfen())) return;
		appState.katalogReiter = id;
	}

	// Geht die Maske zu, die der Stift in „Suche & Filter“ öffnete, stehen die Bücher wieder, wo
	// sie standen. Die Maske aus der Buchakte führt in die Akte; die Stelle hält der Hauptbereich.
	rollstandBehalten(
		() => appState.maskeAus && !appState.maskeAus.ausAkte,
		() => appState.katalogReiter
	);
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
		{:else if appState.katalogReiter === 'geraete'}
			<GeraeteVerwaltung />
		{:else if appState.katalogReiter === 'stapel' && darfStapeln}
			<Buecherstapel />
		{/if}
	</div>
</Seitenrahmen>
