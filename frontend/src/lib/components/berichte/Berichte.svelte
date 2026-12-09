<!-- @component Berichte — Zugangsbuch, Abgangsbuch, Bestellberichte und Statistiken unter einem
     Menüpunkt.

     Das gemeinsame Thema der Reiter: Jeder zeigt eine Auswertung und ändert dabei nichts; die
     ersten drei erzeugen dazu ein Blatt für jemand anderen. Die Statistiken stehen hier und nicht
     als eigener Menüpunkt, weil man sie im täglichen Betrieb kaum braucht. Bei seinem Vorgang
     bleibt, was eine Folgeaktion hat: der Fehlbestandsbericht (Knöpfe „Gefunden“ und Löschen) in
     der Inventur, die Mahnungen im Mahnwesen.

     Zugangs- und Abgangsbuch stehen nicht im Medienkatalog: Fachlich ist es der Bestand, aber ein
     Nachweis, den jemand ein- bis zweimal im Jahr zum Stichtag (15.3./15.9.) ausdruckt und
     abheftet, lenkt im täglichen Weg nur ab. Die Bestellberichte stehen nicht im Bestellwesen,
     dessen Reiter alle Arbeit am Bestellen sind.

     Die Spaltenbeschreibungen stehen hier, weil sie zum Buch gehören und nicht zum Bauteil:
     Bestandsbuch.svelte zeichnet, was es bekommt. Eine Zeile fasst die Exemplare eines Titels von
     einem Tag zusammen, mit Anzahl und Barcodes; welche zusammengehören, entscheidet der Server
     (internal/bestandsbuch). -->
<script>
	import { authStore } from '../../stores/authStore.svelte.js';
	import { uiStore } from '../../stores/uiStore.svelte.js';
	import { hatRecht } from '../../menue.js';
	import Bestandsbuch from '../bestand/Bestandsbuch.svelte';
	import BestellBerichte from '../bestellungen/BestellBerichte.svelte';
	import Seitenrahmen from '../layout/Seitenrahmen.svelte';
	import Reiter from '../ui/Reiter.svelte';
	import Statistik from '../statistik/Statistik.svelte';
	import { BERICHTE_REITER } from './berichteReiter.js';

	// Nur die Reiter, deren Routen das Konto öffnen darf: Der Menüpunkt öffnet mit jedem ihrer
	// Rechte, und ein Reiter dahinter, der nur 403 erntet, wäre eine Tür ins Leere.
	const reiter = $derived(BERICHTE_REITER.filter((r) => hatRecht(authStore.currentUser, r.recht)));
	// Ohne das Recht nennt das Bestandsbuch zu den gelöschten Exemplaren das Recht statt des Menüpunkts.
	const darfLogs = $derived(hatRecht(authStore.currentUser, 'audit_logs'));

	// Zugang zuerst: Die Leserichtung der Arbeitshilfe ist „was kam, dann was ging“. Ein angeforderter
	// Reiter gilt schon beim Aufbau, sonst lädt davor das ganze Zugangsbuch.
	let gewaehlt = $state(uiStore.requestedBerichteReiter ?? 'zugangsbuch');
	const aktiv = $derived(reiter.some((r) => r.id === gewaehlt) ? gewaehlt : (reiter[0]?.id ?? ''));

	// Ein alter Link auf eines der Blätter bestimmt den Reiter. Sofort zurücksetzen, sonst klebt die
	// Wahl am nächsten Aufruf der Seite.
	$effect(() => {
		if (!uiStore.requestedBerichteReiter) return;
		gewaehlt = uiStore.requestedBerichteReiter;
		uiStore.requestedBerichteReiter = null;
	});
</script>

<Seitenrahmen>
	<Reiter etikett="Berichte" {reiter} {aktiv} onwahl={(id) => (gewaehlt = id)} />

	{#if aktiv === 'zugangsbuch'}
		<Bestandsbuch
			pfad="zugangsbuch"
			{darfLogs}
			buchname="Zugangsbuch"
			wortSingular="Zugang"
			spalten={[
				{ kopf: 'Zugang', feld: 'datum', klasse: 'whitespace-nowrap' },
				{ kopf: 'Titel', feld: 'titel' },
				{ kopf: 'Anzahl', feld: 'anzahl', klasse: 'whitespace-nowrap tabular-nums' },
				{ kopf: 'Barcodes', feld: 'barcodes', klasse: 'font-mono min-w-48' },
				{ kopf: 'Lieferant', feld: 'lieferant', klasse: 'whitespace-nowrap' }
			]}
		/>
	{:else if aktiv === 'abgangsbuch'}
		<Bestandsbuch
			pfad="abgangsbuch"
			{darfLogs}
			buchname="Abgangsbuch"
			wortSingular="Abgang"
			spalten={[
				{ kopf: 'Abgang', feld: 'datum', klasse: 'whitespace-nowrap' },
				{ kopf: 'Titel', feld: 'titel' },
				{ kopf: 'Signatur', feld: 'signatur', klasse: 'whitespace-nowrap' },
				{ kopf: 'Grund', feld: 'grund_text', klasse: 'whitespace-nowrap' },
				{ kopf: 'Anzahl', feld: 'anzahl', klasse: 'whitespace-nowrap tabular-nums' },
				{ kopf: 'Barcodes', feld: 'barcodes', klasse: 'font-mono min-w-48' }
			]}
		/>
	{:else if aktiv === 'bestellberichte'}
		<BestellBerichte />
	{:else if aktiv === 'statistiken'}
		<Statistik />
	{/if}
</Seitenrahmen>
