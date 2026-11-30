<script>
	// Die Zielklassen des Klassensatz-Dialogs als Chips. Auswählen statt tippen: Ein Tippfehler
	// legte sonst eine Klasse an, die es an der Schule nicht gibt. Zur Wahl stehen die Klassen
	// der Schüler und die Klassen, die schon eine Buchliste haben (wie in
	// KlassensatzZuweisenDialog).
	import { onMount } from 'svelte';
	import Icon from '../../../../lib/components/ui/Icon.svelte';
	import Select from '../../../../lib/components/ui/Select.svelte';
	import {
		erzeugeKlassenVorschlaege,
		klassenPlatzhalter,
		klassenLadefehler
	} from '../../../../lib/components/leser/klassenVorschlaege.svelte.js';

	/** @type {{ gewaehlteKlassen: string[], vorhandeneGruppen?: { className: string }[] }} */
	let { gewaehlteKlassen = $bindable([]), vorhandeneGruppen = [] } = $props();

	const klassenListe = erzeugeKlassenVorschlaege();
	onMount(klassenListe.lade);

	const optionen = $derived(
		[...new Set([...klassenListe.liste, ...vorhandeneGruppen.map((g) => g.className)])]
			.filter((k) => !gewaehlteKlassen.includes(k))
			.sort((a, b) => a.localeCompare(b, 'de', { numeric: true }))
			.map((k) => ({ value: k, label: k }))
	);

	/** Das Auswahlfeld fügt hinzu und steht danach wieder leer. */
	let auswahl = $state('');

	/** @param {string} name */
	function hinzufuegen(name) {
		if (name && !gewaehlteKlassen.includes(name)) gewaehlteKlassen = [...gewaehlteKlassen, name];
		auswahl = '';
	}

	/** @param {string} name */
	function entferneKlasse(name) {
		gewaehlteKlassen = gewaehlteKlassen.filter((c) => c !== name);
	}
</script>

<div class="mb-4 grid gap-y-1.5 sm:mb-6">
	<label for="class-input" class="text-sm font-medium text-on-surface-variant">Zielklassen</label>
	<div class="flex flex-wrap items-center gap-2">
		{#each gewaehlteKlassen as selectedClass (selectedClass)}
			<span
				class="inline-flex items-center gap-1.5 px-4 py-1.5 bg-secondary-container text-on-secondary-container rounded-full text-label-large"
			>
				{selectedClass}
				<button
					onclick={() => entferneKlasse(selectedClass)}
					class="icon-btn -my-1.5 -mr-3"
					aria-label="Klasse {selectedClass} entfernen"
					data-tip="Klasse entfernen"
				>
					<Icon name="close" />
				</button>
			</span>
		{/each}
		<Select
			id="class-input"
			bind:value={auswahl}
			options={optionen}
			placeholder={klassenPlatzhalter(
				optionen.length,
				klassenListe.ladefehler,
				'Keine weiteren Klassen'
			)}
			onchange={hinzufuegen}
			class="w-48"
		/>
	</div>
	{#if klassenListe.ladefehler}
		<span role="alert" class="text-xs text-error">
			{klassenLadefehler(klassenListe.ladefehler)}
		</span>
	{/if}
</div>
