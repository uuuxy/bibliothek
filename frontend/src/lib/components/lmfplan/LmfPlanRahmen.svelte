<!-- @component LmfPlanRahmen — Abschnitt „Zeitraum": der Anker des Plans und die freien
     Tage der Schule (LmfPlanFreieTage). Der Anker hängt an der Art: Der Büchertausch vor
     den Sommerferien endet (letzter Tag, Ende am letzten Tag), die Reihenfolge fließt
     rückwärts davor, und der Server sagt, wo sie beginnt; die Bücherausgabe nach den
     Ferien beginnt (erster Tag, Beginn am ersten Tag). Beide Tage
     sind aus den Sommerferien Hessen vorbelegt; fehlt das Jahr in der Tabelle, steht es
     hier und der Tag wird von Hand eingetragen. Alles Weitere — Wochentage, Feiertage,
     Folgetage — rechnet der Server; hier steht nichts, was er auch weiß.

     M3-Aufbau eines Abschnitts (Typografie-Rollen): Title-Medium, darunter ein Satz
     Supporting Text in On-Surface-Variant nur, wenn die Sommerferien fehlen,
     dann der Inhalt auf einem Raster mit vier Spalten: drei Felder und die freien Tage
     als Chip-Spalte, in einer Zeile.

     Das Auswahlfeld hat keine eigene Beschriftung; damit es neben dem Datumsfeld auf
     derselben Zeile steht, bekommt es dieselben drei Subgrid-Zeilen wie Feld.svelte
     (Beschriftung, Feld, Hinweis), sonst rutscht das Datumsfeld eine Zeile tiefer. -->
<script>
	import Datumsfeld from '../ui/Datumsfeld.svelte';
	import Select from '../ui/Select.svelte';
	import Pflichthinweis from '../ui/Pflichthinweis.svelte';
	import LmfPlanFreieTage from './LmfPlanFreieTage.svelte';
	import { STUNDEN } from './lmfplanDienst.js';
	import { anzahlText } from '../../utils/format.js';
	import { hatRecht } from '../../menue.js';
	import { authStore } from '../../stores/authStore.svelte.js';

	/** @type {{ art: string, entwurf: import('./lmfplanDienst.js').PlanEntwurf, ausfaelle: import('./lmfplanDienst.js').Ausfall[], sommerferien: import('./lmfplanDienst.js').Sommerferien | null, ankerFehlt?: boolean }} */
	let { art, entwurf = $bindable(), ausfaelle, sommerferien, ankerFehlt = false } = $props();

	const ende = $derived(art === 'rueckgabe');
	// Die Felder des Ankers — je Art ein anderes Paar im Entwurf.
	const tagFeld = $derived(ende ? 'letzter_tag' : 'erster_tag');
	const stundeFeld = $derived(ende ? 'letzte_stunde' : 'startstunde');

	// Die Ankerstunde kann nicht hinter dem Tagesende liegen — die Auswahl endet dort.
	const stunden = $derived(STUNDEN.filter((s) => s <= entwurf.stunden_je_tag));
	$effect(() => {
		if (entwurf[stundeFeld] > entwurf.stunden_je_tag) entwurf[stundeFeld] = entwurf.stunden_je_tag;
	});

	// Zeigt auf die Einstellung, nicht auf ein Programm-Update; die Selbstprüfung sagt dasselbe.
	// Ohne das Recht hat das Konto das Feld nicht; der Satz nennt dann das Recht.
	const darfFerien = $derived(hatRecht(authStore.currentUser, 'manage_school_settings'));
	const ferienText = $derived(
		sommerferien && !sommerferien.bekannt
			? darfFerien
				? `Die Sommerferien ${sommerferien.jahr} sind noch nicht hinterlegt. Unter Einstellungen → LUSD & Versetzung → Sommerferien eintragen, oder den ${ende ? 'letzten' : 'ersten'} Tag hier von Hand setzen.`
				: `Die Sommerferien ${sommerferien.jahr} sind noch nicht hinterlegt. Den ${ende ? 'letzten' : 'ersten'} Tag hier von Hand setzen; die Sommerferien einzutragen braucht das Recht „Schule und Ausleihregeln einstellen“.`
			: ''
	);
</script>

<section aria-labelledby="lmf-zeitraum-titel">
	<h2 id="lmf-zeitraum-titel" class="text-title-medium text-on-surface">Zeitraum</h2>
	<!-- Ein Satz unter dem Titel nur, wenn die Sommerferien fehlen. Den Beginn zeigt die erste
	     Zeile der Reihenfolge, die Regel („Donnerstag vor den Sommerferien") der Hinweis unter
	     dem Datumsfeld: Jede Angabe steht einmal. -->
	{#if ferienText}
		<p class="mt-1 max-w-3xl text-sm text-on-surface-variant" data-testid="lmf-zeitraum-hinweis">
			{ferienText}
		</p>
	{/if}
	<Pflichthinweis klasse="mt-4" />
	<div class="mt-4 grid grid-cols-1 gap-x-6 gap-y-4 sm:grid-cols-2 xl:grid-cols-4">
		<Datumsfeld
			id="lmf-plan-anker-tag"
			etikett={ende ? 'Letzter Tag' : 'Erster Tag'}
			bind:value={entwurf[tagFeld]}
			aria-required="true"
			ungueltig={ankerFehlt}
			hint={ankerFehlt
				? `Bitte den ${ende ? 'letzten' : 'ersten'} Tag eintragen`
				: ende
					? 'Donnerstag vor den Sommerferien'
					: 'Erster Schultag nach den Sommerferien'}
		/>
		<div class="row-span-3 grid grid-rows-subgrid gap-y-1.5">
			<label for="lmf-plan-anker-stunde" class="text-sm font-medium text-on-surface-variant">
				{ende ? 'Ende am letzten Tag' : 'Beginn am ersten Tag'}
			</label>
			<Select
				id="lmf-plan-anker-stunde"
				bind:value={entwurf[stundeFeld]}
				options={stunden.map((s) => ({ value: s, label: `${s}. Stunde` }))}
			/>
		</div>
		<div class="row-span-3 grid grid-rows-subgrid gap-y-1.5">
			<label for="lmf-plan-stunden" class="text-sm font-medium text-on-surface-variant">
				Stunden je Tag
			</label>
			<Select
				id="lmf-plan-stunden"
				bind:value={entwurf.stunden_je_tag}
				options={STUNDEN.map((s) => ({ value: s, label: anzahlText(s, 'Stunde', 'Stunden') }))}
			/>
		</div>
		<LmfPlanFreieTage bind:tage={entwurf.freie_tage} {ausfaelle} />
	</div>
</section>
