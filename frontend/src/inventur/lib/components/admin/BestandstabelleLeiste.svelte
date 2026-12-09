<script>
	import { appState } from '$lib/store.svelte.js';
	import Button from '../../../../lib/components/ui/Button.svelte';
	import Suchpille from '../../../../lib/components/ui/Suchpille.svelte';
	import Segmente from '../../../../lib/components/ui/Segmente.svelte';
	import { anzahlText } from '../../../../lib/utils/format.js';
	import Icon from '../../../../lib/components/ui/Icon.svelte';

	/**
	 * @type {{
	 *   titelAnzahl: number,
	 *   sichtLaedt?: boolean,
	 *   onCreateNew?: () => void,
	 *   onRetryCovers?: () => void
	 * }}
	 */
	let { titelAnzahl, sichtLaedt = false, onCreateNew, onRetryCovers } = $props();
</script>

<div class="flex flex-col gap-4 border-b border-outline-variant px-4 py-4 md:px-6">
	<Suchpille
		kamera
		autofokus
		id="titelverwaltung-suchfeld"
		bind:wert={appState.searchQuery}
		platzhalter="Titel, Autor oder ISBN eingeben …"
		etikett="Titel durchsuchen"
	/>

	<div class="flex flex-wrap items-center gap-2 sm:gap-3">
		<!-- Solange die gewählte Sicht zum ersten Mal lädt, gibt es noch nichts zu zählen. Die
		     Zahl bleibt unsichtbar stehen, damit die Segmente daneben nicht springen. -->
		<h2 class="shrink-0 text-lg text-on-surface {sichtLaedt ? 'invisible' : ''}">
			{anzahlText(titelAnzahl, 'Titel', 'Titel')}
		</h2>
		<!-- Zwei Sichten derselben Liste (M3: „Segmented buttons help people select options,
		     switch views, or sort elements"): der Katalog und die Aufräumsicht mit den Titeln,
		     die er nicht zeigt. -->
		<Segmente
			etikett="Sicht der Titelliste"
			optionen={[
				{ wert: 'mit', text: 'Mit Exemplaren' },
				{ wert: 'ohne', text: 'Ohne Exemplare' }
			]}
			wert={appState.bestandsAnsicht}
			onwahl={(wert) => (appState.bestandsAnsicht = wert === 'ohne' ? 'ohne' : 'mit')}
		/>
		<!-- Anlegen steht vorn bei der Liste wie in Leserdatei, Klassensätzen und Benutzern (M3,
		     Spacing: „buttons should be close to the content they're affecting“). Die Aktionen für
		     markierte Titel stehen in der Auswahlleiste unter der Liste (Bestandstabelle). -->
		{#if onCreateNew}
			<Button onclick={onCreateNew} class="mt-2 w-full sm:mt-0 sm:w-auto">
				<Icon name="add" />
				Titel anlegen
			</Button>
		{/if}
		<!-- Kein eigener Knopf für die Kamera: Die Suchpille sucht damit, die Maske „Titel anlegen"
		     scannt die ISBN im Feld (M3, Buttons: „Don't clutter your UI with too many buttons"). -->
		{#if onRetryCovers}
			<Button variant="secondary" onclick={onRetryCovers} class="flex-1 sm:flex-none">
				<Icon name="refresh" />
				Cover herunterladen
			</Button>
		{/if}
	</div>
</div>
