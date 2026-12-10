<script>
	import { appState } from '$lib/store.svelte.js';
	import Button from '../../../../lib/components/ui/Button.svelte';
	import Suchpille from '../../../../lib/components/ui/Suchpille.svelte';
	import Segmente from '../../../../lib/components/ui/Segmente.svelte';
	import Ladekreis from '../../../../lib/components/ui/Ladekreis.svelte';
	import { anzahlText, formatZahl } from '../../../../lib/utils/format.js';
	import Icon from '../../../../lib/components/ui/Icon.svelte';

	/**
	 * @type {{
	 *   titelAnzahl: number,
	 *   sichtLaedt?: boolean,
	 *   anzahlGewaehlt?: number,
	 *   loescht?: boolean,
	 *   onleeren?: () => void,
	 *   onsuche?: () => void,
	 *   onDelete?: () => void,
	 *   onAssignClass?: () => void,
	 *   onCreateNew?: () => void,
	 *   onRetryCovers?: () => void
	 * }}
	 */
	let {
		titelAnzahl,
		sichtLaedt = false,
		anzahlGewaehlt = 0,
		loescht = false,
		onleeren,
		onsuche,
		onDelete,
		onAssignClass,
		onCreateNew,
		onRetryCovers
	} = $props();
</script>

<div class="flex flex-col gap-4 border-b border-outline-variant py-4">
	<Suchpille
		kamera
		autofokus
		id="titelverwaltung-suchfeld"
		bind:wert={appState.searchQuery}
		oninput={onsuche}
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
		<!-- Mit dem ersten Kästchen tauscht die Zeile wie im Mahnwesen (docs/sweeps.md, Toolbars):
		     Anlegen und Cover wirken nicht auf die Auswahl und machen den Aktionen für sie Platz. -->
		{#if anzahlGewaehlt > 0}
			<Button
				variant="secondary"
				onclick={onleeren}
				aria-label="Auswahl aufheben"
				data-tip="Auswahl aufheben"
				class="icon-btn px-2 text-on-surface-variant"
			>
				<Icon name="close" />
			</Button>
			<span class="text-body-medium-emphasized text-on-surface">
				{formatZahl(anzahlGewaehlt)} ausgewählt
			</span>
			{#if onAssignClass}
				<!-- Umrandet: Mit „Löschen“ auf der roten Fläche daneben trügen sonst zwei Aktionen der
				     Werkzeugzeile Gewicht (M3 Toolbars: „Avoid emphasizing more than one action at a time“). -->
				<Button variant="secondary" onclick={onAssignClass}>
					<Icon name="menu_book" />
					Zum Klassensatz hinzufügen
				</Button>
			{/if}
			{#if onDelete}
				<Button variant="danger" onclick={onDelete} disabled={loescht}>
					{#if loescht}
						<Ladekreis size="sm" farbe="aktuell" />
					{:else}
						<Icon name="delete" />
					{/if}
					Löschen
				</Button>
			{/if}
		{:else}
			<!-- Anlegen steht vorn bei der Liste wie in Leserdatei, Klassensätzen und Benutzern (M3,
			     Spacing: „buttons should be close to the content they're affecting“). -->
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
		{/if}
	</div>
</div>
