<!-- @component Anfragen — was Schüler und Lehrkräfte von der Bibliothek brauchen: reservierte Bücher,
     Klassensätze und Meldungen. Ein eigener Menüpunkt neben der Ausleihe, weil es Arbeit an der Theke
     ist; unter „Bestellungen“ steht, was beim Händler bestellt ist. -->
<script>
	import { appState } from '../../../inventur/lib/store.svelte.js';
	import { hatRecht } from '../../menue.js';
	import { authStore } from '../../stores/authStore.svelte.js';
	import { uiStore } from '../../stores/uiStore.svelte.js';
	import Seitenrahmen from '../layout/Seitenrahmen.svelte';
	import { nimmScansAn } from '../omnibox/scanOhneFokus.js';
	import Reiter from '../ui/Reiter.svelte';
	import AnliegenListe from './AnliegenListe.svelte';
	import { ANFRAGEN_REITER } from './anfragenReiter.js';
	import { erzeugeAnfragenScan } from './anfragenScan.js';
	import FuerSchuelerZuruecklegen from './FuerSchuelerZuruecklegen.svelte';
	import KlassensatzReservierungen from './KlassensatzReservierungen.svelte';
	import ZurueckInsRegal from './ZurueckInsRegal.svelte';

	// Was in jedem Reiter wartet; dieselben Zahlen zählt die Seitenleiste zusammen (wartendeArbeit).
	const anzahl = $derived(
		/** @type {Record<string, number>} */ ({
			vormerkungen: uiStore.zurueckzulegen + uiStore.zurueckzustellen,
			klassensaetze: uiStore.pendingReservierungen,
			meldungen: uiStore.offeneAnliegen
		})
	);
	// Nur die Reiter, deren Routen das Konto öffnen darf, wie unter „Berichte“.
	const reiter = $derived(
		ANFRAGEN_REITER.filter((r) => hatRecht(authStore.currentUser, r.recht)).map((r) => ({
			...r,
			anzahl: anzahl[r.id]
		}))
	);
	// In appState, weil Buchakte und Leserakte die Seite abbauen. Ein Reiter, der nicht dasteht, zeigt
	// auch nichts; dann gilt der erste.
	const aktiv = $derived(
		reiter.some((r) => r.id === appState.anfragenReiter)
			? appState.anfragenReiter
			: (reiter[0]?.id ?? '')
	);

	const scan = erzeugeAnfragenScan();
	$effect(() => nimmScansAn(scan.scanne, scan.scanInsFenster));
</script>

<Seitenrahmen>
	<Reiter etikett="Anfragen" {reiter} {aktiv} onwahl={(id) => (appState.anfragenReiter = id)} />

	{#if aktiv === 'vormerkungen'}
		<div class="space-y-8">
			<FuerSchuelerZuruecklegen />
			<ZurueckInsRegal />
		</div>
	{:else if aktiv === 'klassensaetze'}
		<KlassensatzReservierungen />
	{:else if aktiv === 'meldungen'}
		<AnliegenListe />
	{/if}
</Seitenrahmen>
