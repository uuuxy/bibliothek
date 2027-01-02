<script>
	import Icon from '../ui/Icon.svelte';
	import Suchpille from '../ui/Suchpille.svelte';
	import Button from '../ui/Button.svelte';
	import Select from '../ui/Select.svelte';
	import { formatZahl } from '../../utils/format.js';

	/**
	 * jahrgang: '' = alle; eine Auswahl nach Jahrgängen, nicht nach Klassen.
	 *
	 * Gefiltert wird auf dem Server, wie gesucht: Die ungefilterte Liste ist bei 500 Zeilen
	 * gekappt, und ein Filter im Browser säße hinter dieser Kappung — er zeigte dann einen
	 * Teil des Jahrgangs und sähe dabei vollständig aus.
	 *
	 * @type {{ suche?: string, jahrgang?: string, jahrgaenge?: number[], jahrgaengeFehler?: string, darfAnlegen?: boolean, trefferzahl?: number, suchend?: boolean, gekuerzt?: boolean, onsearch?: () => void, oncreate?: () => void }}
	 */
	let {
		suche = $bindable(''),
		jahrgang = $bindable(''),
		jahrgaenge = [],
		jahrgaengeFehler = '',
		darfAnlegen = false,
		trefferzahl = 0,
		suchend = false,
		gekuerzt = false,
		onsearch,
		oncreate
	} = $props();

	// Bei einem Ladefehler benennt das Feld seinen Zustand SELBST, statt „Alle Jahrgänge"
	// zu zeigen: Ein Platzhalter hilft hier nicht, weil bei value='' die gewählte Option
	// angezeigt wird — und die läse sich wie eine heile Liste ohne Inhalt.
	const jahrgangsOptionen = $derived(
		jahrgaengeFehler
			? [{ value: '', label: 'Jahrgänge nicht geladen' }]
			: [
					{ value: '', label: 'Alle Jahrgänge' },
					...jahrgaenge.map((j) => ({ value: String(j), label: `Jahrgang ${j}` }))
				]
	);
</script>

<!-- Flach und edge-to-edge: kein Kachel-Container, nur dezenter Abstand zu den Tabs. -->
<div class="mt-4 flex flex-col gap-3">
	<Suchpille
		kamera
		autofokus
		id="schuelerdatei-suchfeld"
		bind:wert={suche}
		oninput={onsearch}
		platzhalter="Name, Klasse oder Ausweisnummer eingeben …"
		etikett="Leser suchen"
	/>

	<div class="flex flex-wrap items-center gap-x-4 gap-y-3">
		<!-- 36 px wie jedes Bedienelement; die Breite steht hier, weil `class` in Select die
		     Standardbreite w-full ersetzt (sonst zöge das Feld die ganze Zeile). -->
		<Select
			id="leserdatei-jahrgang"
			bind:value={jahrgang}
			options={jahrgangsOptionen}
			onchange={onsearch}
			disabled={!!jahrgaengeFehler}
			class="w-44"
			aria-label="Nach Jahrgang filtern"
		/>

		{#if darfAnlegen}
			<Button variant="primary" onclick={oncreate}>
				<Icon name="add" />
				Leser anlegen
			</Button>
		{/if}

		<!-- Sagt, was tatsächlich zu sehen ist: „500 / 500" bei einer Schule mit 875 Schülern
		     bestätigte eine Vollständigkeit, die es nicht gibt, und machte das Fehlen einzelner
		     Namen unerklärlich. Die Kappung steht zuerst, vor `suchend`, denn auch eine
		     Jahrgangsliste kann bei 500 abgeschnitten sein. Was gekappt ist, muss es sagen,
		     egal warum die Liste eingegrenzt wurde. -->
		<div class="ml-auto shrink-0 text-body-small-emphasized text-on-surface-variant">
			{#if gekuerzt}
				<!-- Der Satz unter der Zeile sagt es. -->
			{:else if suchend}
				Treffer: {formatZahl(trefferzahl)}
			{:else}
				Einträge: {formatZahl(trefferzahl)}
			{/if}
		</div>
	</div>
	<!-- Eine gekürzte Liste sagt es über der Liste, in einem Satz mit dem Weg zum Rest; dieselbe
	     Form in Etiketten, Bestellhistorie, Signaturen, Klassensätzen, Katalog und Portal. -->
	{#if gekuerzt}
		<p class="text-sm text-on-surface-variant">
			Die ersten {trefferzahl} Leser. Suche nach Name, Klasse oder Ausweisnummer, um die übrigen zu finden.
		</p>
	{/if}
	<!-- Der Grund, warum der Filter gesperrt ist, unter der Zeile wie an den Klassenwahlen
	     (klassenVorschlaege.svelte.js; M3 Text fields, „Error text"). -->
	{#if jahrgaengeFehler}
		<p role="alert" class="text-xs text-error">
			Die Jahrgänge ließen sich nicht laden: {jahrgaengeFehler.replace(/\.$/, '')}. Bitte neu
			öffnen.
		</p>
	{/if}
</div>
