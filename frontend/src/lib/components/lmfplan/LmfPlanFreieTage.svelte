<!-- @component LmfPlanFreieTage — die freien Tage des Plans, das, was nur die Schule
     weiß (Brückentag, pädagogischer Tag): ein Chip-Set — Input-Chips je Tag (M3: das
     Entfernen-Symbol „is required and must be used to remove the chip") und dahinter
     der Assist-Chip „Tag freihalten", der das kleine Dialogfenster mit Datum und Grund
     öffnet (ui/EingabeDialog), kein Dauerformular für eine Eingabe, die ein- bis zweimal
     im Jahr vorkommt. Darunter die Zeile „Übersprungen", die jeden ausgefallenen Werktag
     des Plan-Zeitraums mit Grund nennt, Feiertage eingeschlossen, damit ein fehlender
     Donnerstag in der Tabelle erklärt ist. Kein eigener Abschnitt: Das Bauteil ist
     die vierte Spalte des Zeitraum-Rasters in LmfPlanRahmen (Subgrid-Zeilen wie
     Feld.svelte), „Übersprungen" liegt darunter über die volle Breite. -->
<script>
	import Feld from '../ui/Feld.svelte';
	import Datumsfeld from '../ui/Datumsfeld.svelte';
	import LmfKlasseChip from './LmfKlasseChip.svelte';
	import EingabeDialog from '../ui/EingabeDialog.svelte';
	import Pflichthinweis from '../ui/Pflichthinweis.svelte';
	import { datumKurz, wochentag } from './lmfplanDienst.js';

	/** @type {{ tage: import('./lmfplanDienst.js').FreierTag[], ausfaelle: import('./lmfplanDienst.js').Ausfall[] }} */
	let { tage = $bindable(), ausfaelle } = $props();

	let offen = $state(false);
	let datum = $state('');
	let verlangt = $state(false);
	let grund = $state('');

	function oeffnen() {
		datum = '';
		grund = '';
		offen = true;
	}

	function hinzufuegen() {
		if (!datum) return;
		tage = [...tage.filter((t) => t.datum !== datum), { datum, grund: grund.trim() }].sort((a, b) =>
			a.datum.localeCompare(b.datum, 'de', { numeric: true })
		);
		offen = false;
	}

	/** @param {import('./lmfplanDienst.js').FreierTag} t */
	function text(t) {
		return t.grund ? `${datumKurz(t.datum)} ${t.grund}` : datumKurz(t.datum);
	}
</script>

<!-- Die vierte Spalte des Zeitraum-Rasters: Beschriftung in der Beschriftungszeile,
     Chips in der Feldzeile (Chip 32 px in der 36-px-Zeile mittig). -->
<div class="row-span-3 grid grid-rows-subgrid gap-y-1.5">
	<span class="text-sm font-medium text-on-surface-variant">Freie Tage</span>
	<div class="flex min-h-9 flex-wrap items-center gap-2">
		{#if tage.length > 0}
			<span class="contents" data-testid="lmf-freie-tage">
				{#each tage as t (t.datum)}
					<LmfKlasseChip
						name={text(t)}
						onentfernen={() => (tage = tage.filter((x) => x.datum !== t.datum))}
					/>
				{/each}
			</span>
		{/if}
		<LmfKlasseChip name="Tag" verb="freihalten" onklick={oeffnen} />
	</div>
</div>
{#if ausfaelle.length > 0}
	<p class="col-span-full text-sm text-on-surface-variant" data-testid="lmf-ausfaelle">
		Übersprungen:
		{#each ausfaelle as a, i (a.datum)}{i > 0 ? ' · ' : ''}{wochentag(a.datum)}
			{datumKurz(a.datum)}
			{a.grund}{/each}
	</p>
{/if}

<EingabeDialog
	open={offen}
	titel="Tag freihalten"
	aktion="Freihalten"
	gueltig={Boolean(datum)}
	bind:verlangt
	onclose={() => (offen = false)}
	onbestaetigen={hinzufuegen}
>
	<Pflichthinweis />
	<Datumsfeld
		id="lmf-freier-tag-datum"
		etikett="Freier Tag"
		aria-required="true"
		bind:value={datum}
		ungueltig={verlangt && !datum}
		hint={verlangt && !datum ? 'Bitte den freien Tag eintragen' : ''}
	/>
	<Feld
		id="lmf-freier-tag-grund"
		etikett="Grund"
		data-nimmt-scan="text"
		bind:value={grund}
		placeholder="z. B. Pädagogischer Tag"
	/>
</EingabeDialog>
