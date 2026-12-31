<script>
	/**
	 * @component DatenschutzKategorie
	 * Fünf Löschfristen, eine Anzeigefrist und zwei Sitzungsfristen.
	 *
	 * Zwei Lesehistorie-Fristen, weil es zwei Verarbeitungstätigkeiten sind:
	 * Schülerbücherei kurz (HBDI-Muster: löschen, sobald nicht mehr notwendig),
	 * Lernmittel lang (die Bestandskartei muss Ausleihe und Rücklauf nachweisen,
	 * Schadensersatz läuft über die Schulaufsicht).
	 *
	 * Die 0 ist hier ein echter Wert und heißt „aus". Ein leer geräumtes Feld ist dagegen
	 * keine Angabe und wird gemeldet, statt still als 0 durchzugehen und die Befristung
	 * abzuschalten.
	 */
	import Feld from '../../ui/Feld.svelte';
	import KategorieRahmen from '../KategorieRahmen.svelte';
	import DatenschutzErklaerung from './DatenschutzErklaerung.svelte';
	import { untrack } from 'svelte';

	/** @type {{ daten: Record<string, any>, onSaved?: () => void | Promise<void> }} */
	let { daten, onSaved } = $props();

	// Der Anfangswert ist eine MOMENTAUFNAHME: Das Formular gehört ab hier dem
	// Benutzer, nicht dem Server. Frische Werte kommen nach dem Speichern über den
	// {#key}-Block in KategorieDetail.svelte, der die Kategorie neu aufbaut — ohne
	// untrack würde Svelte hier eine Ableitung erwarten und beim Neuladen die
	// halb getippte Eingabe überschreiben.
	const start = untrack(() => daten);

	// Der Stand beim Öffnen unter den Namen der Anfrage, mit der Vorgabe für eine nie gesetzte
	// Einstellung. Gespeichert wird nur, was davon abweicht (einstellungenSpeichern.js).
	const geladen = {
		lesehistorie_tage: start.lesehistorie_tage ?? 1,
		lesehistorie_lernmittel_tage: start.lesehistorie_lernmittel_tage ?? 730,
		anliegen_anzeige_tage: start.anliegen_anzeige_tage ?? 30,
		anliegen_tage: start.anliegen_tage ?? 365,
		audit_aufbewahrung_monate: start.audit_aufbewahrung_monate ?? 24,
		theke_leeren_minuten: start.theke_leeren_minuten ?? 5,
		sperre_minuten: start.sperre_minuten ?? 15,
		abgaenger_karenz_tage: start.abgaenger_karenz_tage ?? 90
	};
	let lesehistorie = $state(geladen.lesehistorie_tage);
	let lesehistorieLmf = $state(geladen.lesehistorie_lernmittel_tage);
	let anliegenAnzeige = $state(geladen.anliegen_anzeige_tage);
	let anliegen = $state(geladen.anliegen_tage);
	let protokollMonate = $state(geladen.audit_aufbewahrung_monate);
	let thekeLeeren = $state(geladen.theke_leeren_minuten);
	let sperre = $state(geladen.sperre_minuten);
	let abgaengerKarenz = $state(geladen.abgaenger_karenz_tage);

	const eingabe = () => ({
		geladen,
		zahlen: [
			{
				schluessel: 'lesehistorie_tage',
				label: 'Lesehistorie Schülerbücherei',
				wert: lesehistorie,
				min: 0
			},
			{
				schluessel: 'lesehistorie_lernmittel_tage',
				label: 'Lesehistorie Lernmittel',
				wert: lesehistorieLmf,
				min: 0
			},
			{
				schluessel: 'anliegen_anzeige_tage',
				label: 'Erledigte Anliegen anzeigen',
				wert: anliegenAnzeige,
				min: 0
			},
			{
				schluessel: 'anliegen_tage',
				label: 'Erledigte Anliegen aufbewahren',
				wert: anliegen,
				min: 0
			},
			{
				// Untergrenze 6, nicht 0: Ein abgeschaltetes Prüfprotokoll nimmt dem
				// System die Revisionsfähigkeit. Die Meldung kommt aus
				// einstellungenSpeichern.js, bevor etwas rausgeht.
				schluessel: 'audit_aufbewahrung_monate',
				label: 'Prüfprotokoll aufbewahren',
				wert: protokollMonate,
				min: 6
			},
			{
				schluessel: 'theke_leeren_minuten',
				label: 'Theke leeren nach',
				wert: thekeLeeren,
				min: 0
			},
			{ schluessel: 'sperre_minuten', label: 'Sperrbildschirm nach', wert: sperre, min: 0 },
			{
				// 0 = sofort anonymisieren: ein echter Wert.
				schluessel: 'abgaenger_karenz_tage',
				label: 'Karenzzeit für Ehemalige',
				wert: abgaengerKarenz,
				min: 0
			}
		]
	});
</script>

<KategorieRahmen
	titel="Datenschutz & Sitzung"
	kurz="Wann eine Ausleihe ihren Namen verliert und wann der Arbeitsplatz sich selbst schließt"
	{eingabe}
	{onSaved}
>
	{#snippet mehr()}
		<DatenschutzErklaerung />
	{/snippet}

	<div class="grid grid-cols-2 gap-x-8 gap-y-6 md:grid-cols-4">
		<Feld
			type="number"
			bind:value={lesehistorie}
			etikett="Lesehistorie Schülerbücherei"
			nachlaufend={tage}
			min={0}
			max={3650}
			hint="Vorgabe 1, also einen Tag nach der Rückgabe"
		/>
		<Feld
			type="number"
			bind:value={lesehistorieLmf}
			etikett="Lesehistorie Lernmittel"
			nachlaufend={tage}
			min={0}
			max={3650}
			hint="Vorgabe 730, also zwei Schuljahre"
		/>
		<Feld
			type="number"
			bind:value={anliegenAnzeige}
			etikett="Erledigte Anliegen anzeigen"
			nachlaufend={tage}
			min={0}
			max={3650}
			hint="Vorgabe 30, so lange stehen sie noch in „Mein Portal“"
		/>
		<Feld
			type="number"
			bind:value={anliegen}
			etikett="Erledigte Anliegen aufbewahren"
			nachlaufend={tage}
			min={0}
			max={3650}
			hint="Vorgabe 365, danach löscht sie das Programm"
		/>
		<Feld
			type="number"
			bind:value={protokollMonate}
			etikett="Prüfprotokoll aufbewahren"
			nachlaufend={monate}
			min={6}
			max={120}
			hint="Vorgabe 24. Mindestens 6, darunter ist nicht mehr nachvollziehbar, wer eine Gebühr storniert oder einen Bestand geändert hat."
		/>
		<Feld
			type="number"
			bind:value={thekeLeeren}
			etikett="Theke leeren nach"
			nachlaufend={minuten}
			min={0}
			max={1440}
			hint="Vorgabe 5"
		/>
		<Feld
			type="number"
			bind:value={sperre}
			etikett="Sperrbildschirm nach"
			nachlaufend={minuten}
			min={0}
			max={1440}
			hint="Vorgabe 15"
		/>
		<Feld
			type="number"
			bind:value={abgaengerKarenz}
			etikett="Karenzzeit für Ehemalige"
			nachlaufend={tage}
			min={0}
			max={3650}
			hint="Vorgabe 90. 0 = sofort anonymisieren"
		/>
	</div>
</KategorieRahmen>

{#snippet tage()}Tage{/snippet}
{#snippet monate()}Monate{/snippet}
{#snippet minuten()}Minuten{/snippet}
