<!-- @component LusdImport — Vorschau, dann Import des LUSD-Schuljahreswechsels. Der Server hält
     keine Vorschau, deshalb geht dieselbe Datei beim Finalisieren samt bestätigten Umbenennungen
     erneut an /api/lusd/import. Die Zuordnung (LUSD-ID → Name + Geburtsdatum → nur Name) wählt
     die Datei (internal/lusd/datei.go); was sich ändert, zeigt LusdVorschau. -->
<script>
	import Icon from '../ui/Icon.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import { apiFetch, leseApiFehler } from '../../apiFetch.js';
	import { snackbars } from '../../stores/snackbars.svelte.js';
	import { fehlertext } from '../../utils/fehlertext.js';
	import { nimmDatei } from '../../utils/dateiwahl.js';
	import { SvelteSet } from 'svelte/reactivity';
	import Button from '../ui/Button.svelte';
	import { erzeugeDialogAnfrage } from '../ui/dialogAnfrage.svelte.js';
	import LusdVorschau from './LusdVorschau.svelte';
	import { dateiZahlen } from './lusdVorschauRubriken.js';
	import {
		mitGewaehltenPaaren,
		umbenennungenFormwert,
		vorausgewaehlteZeilen
	} from './lusdPaare.js';
	import { anzahlText, formatDateigroesse as groesse, formatZahl } from '../../utils/format.js';

	/** @typedef {import('./lusdVorschauRubriken.js').LusdPreviewResult} LusdPreviewResult */

	/** @type {{ onImported?: (result: LusdPreviewResult) => void, darfKarenz?: boolean, darfZuordnen?: boolean }} */
	let { onImported = () => {}, darfKarenz = false, darfZuordnen = false } = $props();

	let gewaehlteDatei = $state(/** @type {File | null} */ (null));
	let stage = $state(/** @type {'upload' | 'preview' | 'done'} */ ('upload'));
	let probeLaeuft = $state(false);
	let importLaeuft = $state(false);
	let probeErgebnis = $state(/** @type {LusdPreviewResult | null} */ (null));
	let importErgebnis = $state(/** @type {LusdPreviewResult | null} */ (null));
	let fehler = $state(/** @type {string | null} */ (null));
	/** Bestätigte Umbenennungs-Paare (Zeilennummern der Datei); SvelteSet ist selbst reaktiv. */
	const gewaehltePaare = new SvelteSet();

	const vorschau = $derived(probeErgebnis && mitGewaehltenPaaren(probeErgebnis, gewaehltePaare));

	// Gemessen am aktiven Bestand, nicht an der Datei: Sonst rutschte ein Teilexport durch. Die zweite
	// Bestätigung verlangt der Server nach eigener Schwelle (lusd/lauf.go); der Hinweis verspricht sie nicht.
	const vieleAbgaenger = $derived(
		!!vorschau &&
			vorschau.active_db_students > 0 &&
			vorschau.graduates.length / vorschau.active_db_students >= 0.3
	);
	const wahl = $derived(umbenennungenFormwert(probeErgebnis?.umbenennungen ?? [], gewaehltePaare));
	/** Die Auswahl, die der Server gebremst hat (409): Nur für sie gilt die zweite Bestätigung, denn
	 *  jedes Paar ändert die Zahl der Ehemaligen. */
	let gebremst = $state(/** @type {string | null} */ (null));

	function beiDateiwahl(/** @type {Event} */ e) {
		const datei = nimmDatei(e);
		if (!datei) return;
		// Neue Datei = neuer Durchgang, auch für die Massenabgang-Bestätigung.
		resetFlow();
		gewaehlteDatei = datei;
	}

	function resetFlow() {
		gewaehlteDatei = null;
		probeErgebnis = null;
		importErgebnis = null;
		fehler = null;
		gebremst = null;
		gewaehltePaare.clear();
		stage = 'upload';
	}

	/** Sendet die aktuell gewählte Datei an einen der beiden LUSD-Endpoints. @param {string} url */
	async function submitLusdFile(url, confirmGraduates = false) {
		const formulardaten = new FormData();
		formulardaten.append('csvFile', /** @type {File} */ (gewaehlteDatei));
		if (confirmGraduates) formulardaten.append('confirm_graduates', 'true');
		if (wahl) formulardaten.append('umbenennungen', wahl);

		const res = await apiFetch(url, { method: 'POST', body: formulardaten });
		if (!res.ok) {
			const meldung = await leseApiFehler(res, 'Fehler bei der Verarbeitung der LUSD-Datei');
			throw Object.assign(new Error(meldung), { status: res.status });
		}
		return res.json();
	}

	async function starteProbe() {
		if (!gewaehlteDatei || probeLaeuft) return;
		probeLaeuft = true;
		fehler = null;
		try {
			probeErgebnis = await submitLusdFile('/api/lusd/preview');
			gewaehltePaare.clear();
			for (const z of vorausgewaehlteZeilen(probeErgebnis?.umbenennungen ?? []))
				gewaehltePaare.add(z);
			stage = 'preview';
		} catch (err) {
			fehler = fehlertext(err);
		} finally {
			probeLaeuft = false;
		}
	}

	const anfrage = erzeugeDialogAnfrage(() => true);
	async function finalizeImport(confirmGraduates = false) {
		if (!gewaehlteDatei || importLaeuft) return;
		importLaeuft = true;
		fehler = null;
		const gesendet = wahl;
		const lauf = anfrage.beginne();
		try {
			importErgebnis = await submitLusdFile('/api/lusd/import', confirmGraduates);
			stage = 'done';
			snackbars.addToast('LUSD-Import erfolgreich übernommen', 'success');
			onImported(/** @type {LusdPreviewResult} */ (importErgebnis));
		} catch (err) {
			gebremst = /** @type {any} */ (err).status === 409 ? gesendet : null;
			lauf.fehler(`LUSD-Import: ${fehlertext(err)}`, () => (fehler = fehlertext(err)));
		} finally {
			importLaeuft = false;
		}
	}
</script>

{#snippet spinner(text)}
	<Ladekreis size="sm" farbe="aktuell" />
	{text}
{/snippet}

<div class="w-full max-w-2xl space-y-8">
	<div>
		<h3 class="text-title-medium text-on-surface">LUSD-Import</h3>
		<p class="mt-1 max-w-xl text-sm text-on-surface-variant">
			Lade die LUSD-Exportdatei hoch, auch zum neuen Schuljahr, und prüfe die Änderungen, bevor sie
			übernommen werden
		</p>
	</div>

	{#if fehler}
		<div
			role="alert"
			class="flex items-center gap-2 rounded-xl bg-error-container px-4 py-3 text-sm text-on-error-container"
		>
			<Icon name="warning" /><span>{fehler}</span>
		</div>
	{/if}

	{#if stage === 'done'}
		<div
			class="flex items-center gap-2 rounded-xl bg-success-container px-4 py-3 text-sm text-on-success-container"
		>
			<Icon name="check_circle" />
			<span>Import abgeschlossen, der Bestand ist aktuell</span>
		</div>
		{#if importErgebnis}
			<LusdVorschau
				ergebnis={importErgebnis}
				gewaehlt={gewaehltePaare}
				abgeschlossen
				{darfKarenz}
				{darfZuordnen}
			/>
		{/if}
		<Button onclick={resetFlow}>Weitere Datei importieren</Button>
	{:else}
		<label
			class="m3-state flex cursor-pointer flex-col items-center justify-center gap-3 rounded-xl border-2 border-dashed border-outline-variant p-8 text-center select-none"
		>
			<input
				type="file"
				accept=".csv,.xlsx"
				class="sr-only"
				onchange={beiDateiwahl}
				disabled={probeLaeuft || importLaeuft}
			/>
			<Icon name="folder_open" groesse={40} class="text-on-surface-variant" />
			{#if gewaehlteDatei}
				<div class="space-y-1">
					<p class="text-body-small-emphasized text-on-surface max-w-xs truncate">
						{gewaehlteDatei.name}
					</p>
					<p class="text-label-small text-on-surface-variant">{groesse(gewaehlteDatei.size)}</p>
				</div>
			{:else}
				<div class="space-y-1">
					<p class="text-body-small-emphasized text-on-surface">
						LUSD-CSV oder -Excel auswählen oder reinziehen
					</p>
					<p class="text-label-small text-on-surface-variant">
						CSV mit Komma oder Semikolon oder Excel · Pflichtspalten: Vorname, Nachname, Klasse ·
						Zuordnung über die LUSD-ID, sonst das empfohlene Geburtsdatum, sonst nur den Namen · die
						Spalte Eintritt mit dem Schuleintritt hilft bei Umbenennungen
					</p>
				</div>
			{/if}
		</label>

		{#if stage === 'upload'}
			<div class="flex justify-end">
				<Button onclick={starteProbe} disabled={!gewaehlteDatei || probeLaeuft}>
					{#if probeLaeuft}{@render spinner('Vorschau wird geladen …')}{:else}Vorschau laden{/if}
				</Button>
			</div>
		{/if}

		{#if stage === 'preview' && vorschau}
			<div class="space-y-4">
				<p class="text-xs text-on-surface-variant">
					{#each dateiZahlen(vorschau) as teil, i (teil.text)}
						{i ? ' · ' : ''}<span class={teil.ton}>{teil.text}</span>
					{/each}
				</p>
				{#if vieleAbgaenger}
					<div
						class="flex items-center gap-2 rounded-xl bg-warning-container px-4 py-3 text-sm text-on-warning-container"
					>
						<Icon name="warning" /><span>
							Auffällig viele Ehemalige: {formatZahl(vorschau.graduates.length)} von
							{anzahlText(vorschau.active_db_students, 'aktivem Schüler', 'aktiven Schülern')}.
							Datei vor dem Import genau prüfen.
						</span>
					</div>
				{/if}

				<LusdVorschau ergebnis={vorschau} gewaehlt={gewaehltePaare} {darfKarenz} {darfZuordnen} />

				<div class="flex justify-end gap-3 pt-2">
					<Button variant="secondary" onclick={resetFlow}>Andere Datei wählen</Button>
					{#if gebremst === wahl}
						<Button
							variant="danger-solid"
							onclick={() => finalizeImport(true)}
							disabled={importLaeuft}
						>
							{#if importLaeuft}{@render spinner('Import wird übernommen …')}{:else}Massenabgang
								bestätigen &amp; endgültig importieren{/if}
						</Button>
					{:else}
						<Button onclick={() => finalizeImport(false)} disabled={importLaeuft}>
							{#if importLaeuft}{@render spinner('Import wird übernommen …')}{:else}Import
								finalisieren{/if}
						</Button>
					{/if}
				</div>
			</div>
		{/if}
	{/if}
</div>
