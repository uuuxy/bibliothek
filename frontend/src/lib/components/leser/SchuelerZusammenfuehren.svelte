<!-- @component SchuelerZusammenfuehren — der Abschnitt „Doppelter Datensatz?" am Ende des
     Reiters „Stammdaten & Adresse", über der Gefahrenzone: sichtbar nur mit dem Recht
     merge_students (schuelerRechte.zusammenfuehren, ein eigenes Recht). Trägt den Dialog
     gleich mit, damit Leserakte.svelte (an der 200-Zeilen-Ratsche) nichts davon halten
     muss. -->
<script>
	import { istKollegium } from './leserArt.js';
	import { schuelerRechte } from './schuelerRechte.js';
	import { authStore } from '../../stores/authStore.svelte.js';
	import Icon from '../ui/Icon.svelte';
	import Button from '../ui/Button.svelte';
	import SchuelerZusammenfuehrenDialog from './SchuelerZusammenfuehrenDialog.svelte';

	/** @type {{ leser: any, onMerged: (zielId: string, vonId: string) => void }} */
	let { leser, onMerged } = $props();

	let offen = $state(false);
	// Wie die Gefahrenzone daneben: abgeschaltet mit Grund statt einer Ablehnung nach dem Klick.
	const gesperrt = $derived(
		!!leser?.hat_zugang && !schuelerRechte(authStore.currentUser).zusammenfuehrenMitZugang
	);
</script>

<section
	class="mt-8 rounded-xl border border-outline-variant p-6 flex flex-col md:flex-row gap-6 items-start md:items-center justify-between"
>
	<div>
		<h3 class="text-on-surface text-title-medium flex items-center gap-2">
			<Icon name="merge" class="text-primary" />
			Doppelter Datensatz?
		</h3>
		<!-- Der Grund ist bei beiden ein anderer, und das gehört gesagt: Bei einem Schüler
		     entsteht das Doppel im LUSD-Export, bei einem Kollegen an der Selbstanmeldung.
		     Wer den falschen Satz liest, sucht den Fehler an der falschen Stelle. -->
		<p class="text-on-surface-variant text-sm mt-1 max-w-xl">
			{#if gesperrt}
				Diese Person hat einen Zugang zu „Mein Portal“; zusammenführen kann sie nur, wer „Benutzer
				&amp; Rechte verwalten“ darf
			{:else if istKollegium(leser)}
				Steht dieselbe Person zweimal in der Leserdatei, etwa weil sie von Hand eingetragen wurde
				und sich später über „Mein Portal“ selbst angemeldet hat, lassen sich beide Datensätze zu
				einem zusammenführen
			{:else}
				Steht dieselbe Person zweimal in der Kartei, etwa nach einer Namensänderung in der LUSD, die
				der Export ohne Schüler-ID nicht wiedererkannt hat, lassen sich beide Datensätze zu einem
				zusammenführen
			{/if}
		</p>
	</div>
	<Button
		variant="secondary"
		size="lg"
		onclick={() => (offen = true)}
		disabled={gesperrt}
		class="shrink-0 px-6"
	>
		Mit anderem Datensatz zusammenführen
	</Button>
</section>

<SchuelerZusammenfuehrenDialog bind:open={offen} {leser} {onMerged} />
