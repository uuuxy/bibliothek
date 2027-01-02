<!-- @component AbgaengerKopfzeile — oben die Suche der Seite, darunter links der
     Klassenfilter und rechts die zwei Wege für dasselbe Dokument: ausdrucken (Papier
     bleibt der Notweg, wenn keine Lehrer-Adresse hinterlegt ist) oder an die
     Klassenleitungen mailen. Der Druck folgt Suche und Filter: Was auf dem Bildschirm
     steht, steht auf dem Papier. -->
<script>
	import Icon from '../ui/Icon.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import Button from '../ui/Button.svelte';
	import Select from '../ui/Select.svelte';
	import Suchpille from '../ui/Suchpille.svelte';
	import { hatRecht } from '../../menue.js';
	import { authStore } from '../../stores/authStore.svelte.js';

	/**
	 * @type {{
	 *   suche: string,
	 *   klasse: string,
	 *   klassen: string[],
	 *   gesamt: number,
	 *   gefiltert: number,
	 *   laedt: boolean,
	 *   druckLaeuft: boolean,
	 *   mailLaeuft?: boolean,
	 *   onDrucken: () => void,
	 *   onMailen: () => void
	 * }}
	 */
	let {
		suche = $bindable(''),
		klasse = $bindable(),
		klassen,
		gesamt,
		gefiltert,
		laedt,
		druckLaeuft,
		mailLaeuft = false,
		onDrucken,
		onMailen
	} = $props();

	// Die Seite selbst hängt an view_graduates, der Versand an send_dunning
	// (internal/api/routen_leser.go). Wer die Liste sehen darf, darf also nicht zwangsläufig
	// mailen — ohne diese Frage stand der Knopf für jeden da und quittierte nach dem
	// ganzen Versanddialog mit 403. Der Druck daneben bleibt: Er hängt am selben Recht
	// wie die Seite, und Papier ist hier der Notweg.
	const darfMailen = $derived(hatRecht(authStore.currentUser, 'send_dunning'));
</script>

<div class="flex flex-col gap-3 border-b border-outline-variant pb-5">
	<Suchpille
		id="abgaenger-suchfeld"
		bind:wert={suche}
		platzhalter="Name oder Klasse suchen …"
		etikett="Abgänger suchen"
	/>

	<div class="flex flex-wrap items-center justify-between gap-4">
		{#if !laedt && gesamt > 0}
			<div class="flex flex-wrap items-center gap-3 min-w-0">
				<label class="text-sm font-medium text-on-surface-variant shrink-0" for="grad-klasse">
					Klasse
				</label>
				<Select
					id="grad-klasse"
					bind:value={klasse}
					options={[
						{ value: '', label: 'Alle Klassen', zusatz: String(gesamt) },
						...klassen.map((/** @type {string} */ k) => ({ value: k, label: k }))
					]}
					class="w-48"
				/>
				<span class="text-xs text-on-surface-variant shrink-0">{gefiltert} Abgänger</span>
			</div>
		{/if}

		<div class="flex flex-wrap items-center gap-4 sm:ml-auto">
			<Button
				variant="secondary"
				onclick={onDrucken}
				disabled={druckLaeuft || gefiltert === 0}
				class="no-print"
			>
				{#if druckLaeuft}
					<Ladekreis size="sm" />
					Lade Daten …
				{:else}
					<Icon name="print" />
					{klasse ? `Kontoauszüge ${klasse}` : 'Kontoauszüge drucken'}
				{/if}
			</Button>
			{#if darfMailen}
				<!-- Solange ein Versand läuft, startet kein zweiter (sammelversand.svelte.js). -->
				<Button
					onclick={onMailen}
					disabled={mailLaeuft || gesamt === 0}
					class="no-print"
					data-tip="Je Klasse eine Mail an die Klassenleitung, darin ein Kontoauszug je Abgänger"
				>
					{#if mailLaeuft}
						<Ladekreis size="sm" farbe="aktuell" etikett="Versand läuft" />
					{:else}
						<Icon name="mail" />
					{/if}
					An Klassenleitungen mailen
				</Button>
			{/if}
		</div>
	</div>
</div>
