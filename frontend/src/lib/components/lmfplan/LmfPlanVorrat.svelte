<!-- @component LmfPlanVorrat — „Noch nicht im Plan": die Klassen ohne Zeile, als Chip-Zeile
     über der Tabelle statt als eigener Abschnitt darunter. Ein Klick auf den Assist-Chip plant die
     Klasse an ihren Platz — hinter die letzte Klasse desselben Jahrgangs und Zweigs
     (lmfplanZeilen.einordnen), nicht ans Ende; ziehen auf eine Zeile setzt sie davor.
     Zwei Gruppen: Offen sichtbar ist nur, was ohne Regel fehlt — eine Klasse, die gerade
     aus dem Plan genommen wurde; die neue Klasse nach dem LUSD-Import setzt der Planer
     schon beim Öffnen ein (lmfplanEinplanen.js). Was die Regel der Art (Server:
     ausgelassen_regel) oder der gespeicherte Plan bewusst auslässt (die Oberstufe, die
     sich an dieser Schule selbst organisiert; bei der Ausgabe alles außer den
     Eingangsjahrgängen), steht
     eingeklappt hinter „11 Klassen bleiben draußen" — sonst böte die Seite jedes Jahr
     elf Chips an, die niemand will. „Andere Klasse eintragen" öffnet das kleine Dialogfenster für eine
     Klasse, die das Vokabular noch nicht kennt („07G1" vor dem August-Import). Was hier
     liegt, wird beim Speichern als ausgelassen gemerkt; der nächste Plan übernimmt das.
     „Oberstufe einplanen" holt beim Büchertausch alle Klassen der Oberstufe mit einem Klick,
     für Schulen, an denen sie dazugehört. -->
<script>
	import Icon from '../ui/Icon.svelte';
	import Feld from '../ui/Feld.svelte';
	import LmfKlasseChip from './LmfKlasseChip.svelte';
	import EingabeDialog from '../ui/EingabeDialog.svelte';
	import Pflichthinweis from '../ui/Pflichthinweis.svelte';

	/** @type {{ klassen: string[], draussen: (klasse: string) => boolean, marker: ReturnType<typeof import('./lmfplanDienst.js').klassenMarker>, onhinein: (klasse: string) => void, oberstufe: boolean, onoberstufe: () => void }} */
	let { klassen, draussen, marker, onhinein, oberstufe, onoberstufe } = $props();

	const offene = $derived(klassen.filter((k) => !draussen(k)));
	const bewusst = $derived(klassen.filter((k) => draussen(k)));
	let zeigeBewusst = $state(false);
	let dialogOffen = $state(false);
	let neue = $state('');
	let verlangt = $state(false);

	function eintragen() {
		const k = neue.trim();
		if (!k) return;
		onhinein(k);
		neue = '';
		dialogOffen = false;
	}
</script>

<!-- Eine Zeile: fehlende Klassen, „Oberstufe einplanen", „Andere Klasse eintragen",
     „… bleiben draußen"; zwei Zeilen übereinander kosteten oben Platz. -->
<div class="mt-4 flex flex-wrap items-center gap-2" data-testid="lmf-vorrat">
	{#if offene.length > 0}
		<span class="text-sm text-on-surface-variant">Noch nicht im Plan:</span>
		{#each offene as k (k)}
			<LmfKlasseChip
				name={k}
				hinweis={marker.ohneSchueler(k) ? 'ohne Schüler' : ''}
				ziehbar
				onklick={() => onhinein(k)}
			/>
		{/each}
	{/if}
	{#if oberstufe}
		<LmfKlasseChip name="Oberstufe" onklick={onoberstufe} />
	{/if}
	<LmfKlasseChip
		name="Andere Klasse"
		verb="eintragen"
		onklick={() => {
			neue = '';
			dialogOffen = true;
		}}
	/>
	{#if bewusst.length > 0}
		<button
			type="button"
			class="inline-flex h-9 cursor-pointer items-center gap-1 rounded-full px-3 text-sm font-medium text-on-surface-variant"
			aria-expanded={zeigeBewusst}
			aria-controls="lmf-vorrat-draussen"
			onclick={() => (zeigeBewusst = !zeigeBewusst)}
		>
			{#if zeigeBewusst}
				<Icon name="expand_more" />
			{:else}
				<Icon name="chevron_right" />
			{/if}
			{bewusst.length === 1 ? 'Eine Klasse bleibt' : `${bewusst.length} Klassen bleiben`} draußen
		</button>
	{/if}
</div>
{#if bewusst.length > 0 && zeigeBewusst}
	<div id="lmf-vorrat-draussen" class="mt-2 flex flex-wrap gap-2" data-testid="lmf-vorrat-draussen">
		{#each bewusst as k (k)}
			<LmfKlasseChip
				name={k}
				hinweis={marker.ohneSchueler(k) ? 'ohne Schüler' : ''}
				ziehbar
				onklick={() => onhinein(k)}
			/>
		{/each}
	</div>
{/if}

<EingabeDialog
	open={dialogOffen}
	titel="Andere Klasse eintragen"
	aktion="In den Plan"
	gueltig={neue.trim() !== ''}
	bind:verlangt
	onclose={() => (dialogOffen = false)}
	onbestaetigen={eintragen}
>
	<Pflichthinweis />
	<Feld
		id="lmf-plan-weitere-klasse"
		etikett="Klasse"
		aria-required="true"
		bind:value={neue}
		placeholder="z. B. 07G1"
		ungueltig={verlangt && neue.trim() === ''}
		hint={verlangt && neue.trim() === ''
			? 'Bitte die Klasse eintragen'
			: 'Eine Klasse, die es im Programm noch nicht gibt, sie kommt mit dem LUSD-Import'}
	/>
</EingabeDialog>
