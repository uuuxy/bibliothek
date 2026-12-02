<script>
	/**
	 * @component AusleiheKategorie
	 * Wie lange ausgeliehen wird und wie viel gleichzeitig — dazu der Ferien-Leseclub,
	 * der genau diese Fristen für die Ferien pauschal ersetzt. Er steht deshalb hier
	 * und nicht in einer eigenen Kategorie: Er ist eine Ausnahme von den Fristen
	 * darüber, keine Sache für sich.
	 */
	import Feld from '../../ui/Feld.svelte';
	import Datumsfeld from '../../ui/Datumsfeld.svelte';
	import KategorieRahmen from '../KategorieRahmen.svelte';
	import Switch from '../../ui/Switch.svelte';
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
		frist_buch_tage: start.frist_buch_tage ?? 21,
		frist_medien_tage: start.frist_medien_tage ?? 7,
		frist_geraete_tage: start.frist_geraete_tage ?? 14,
		max_ausleihen_schueler: start.max_ausleihen_schueler ?? 5,
		lmf_eingangsjahrgaenge: start.lmf_eingangsjahrgaenge ?? '5, 7',
		ferien_leseclub_aktiv: start.ferien_leseclub_aktiv ?? false,
		ferien_leseclub_zieldatum: start.ferien_leseclub_zieldatum ?? ''
	};
	let fristBuch = $state(geladen.frist_buch_tage);
	let fristMedien = $state(geladen.frist_medien_tage);
	let fristGeraete = $state(geladen.frist_geraete_tage);
	let maxAusleihen = $state(geladen.max_ausleihen_schueler);
	let lmfEingang = $state(geladen.lmf_eingangsjahrgaenge);
	let leseclubAktiv = $state(geladen.ferien_leseclub_aktiv);
	let leseclubZieldatum = $state(geladen.ferien_leseclub_zieldatum);

	const eingabe = () => ({
		geladen,
		felder: {
			lmf_eingangsjahrgaenge: lmfEingang,
			ferien_leseclub_aktiv: leseclubAktiv,
			ferien_leseclub_zieldatum: leseclubZieldatum
		},
		zahlen: [
			{ schluessel: 'frist_buch_tage', label: 'Leihfrist Bücher', wert: fristBuch, min: 1 },
			{ schluessel: 'frist_medien_tage', label: 'Leihfrist Medien', wert: fristMedien, min: 1 },
			{ schluessel: 'frist_geraete_tage', label: 'Leihfrist Geräte', wert: fristGeraete, min: 1 },
			{
				schluessel: 'max_ausleihen_schueler',
				label: 'Max. Ausleihen',
				wert: maxAusleihen,
				min: 1
			}
		]
	});
</script>

<KategorieRahmen
	titel="Ausleihe & Fristen"
	kurz="Rückgabefristen, Ausleih-Obergrenze und Eingangsjahrgänge der Lernmittelfreiheit"
	{eingabe}
	{onSaved}
>
	{#snippet mehr()}
		<p>
			Bücher, Medien und Geräte haben getrennte Fristen; eine DVD kommt schneller zurück als ein
			Lesebuch. Geräte an Lehrkräfte sind Dauerleihen ohne Frist. Lernmittel (LMF) laufen nicht auf
			Tage, sondern bis zum Donnerstag vor den Sommerferien, in der Oberstufe bis zum 31. Juli.
		</p>
		<p>
			Die Eingangsjahrgänge sind die Klassen, die zum neuen Schuljahr neu gebildet werden, an dieser
			Schule die 5er und die 7er nach der Förderstufe. Sie bekommen ihre Schulbücher erst nach den
			Sommerferien; der Jahrgang davor gibt beim Büchertausch nur zurück. Der LMF-Plan liest das
			hier.
		</p>
		<p>
			Der Ferien-Leseclub überschreibt diese Fristen: Solange er aktiv ist, bekommt jede neue
			Ausleihe das eingetragene Ferienende als Rückgabetermin, außer Schulbüchern und allem, was
			Abgänger leihen. Das ist spätestens am letzten Schultag vor den Sommerferien fällig.
		</p>
	{/snippet}

	<div class="grid grid-cols-2 gap-x-8 gap-y-6 md:grid-cols-4">
		<Feld
			type="number"
			bind:value={fristBuch}
			etikett="Leihfrist Bücher"
			min={1}
			max={365}
			nachlaufend={tage}
		/>
		<Feld
			type="number"
			bind:value={fristMedien}
			etikett="Leihfrist Medien"
			min={1}
			max={365}
			nachlaufend={tage}
		/>
		<Feld
			type="number"
			bind:value={fristGeraete}
			etikett="Leihfrist Geräte"
			min={1}
			max={365}
			nachlaufend={tage}
		/>
		<Feld type="number" bind:value={maxAusleihen} etikett="Max. Ausleihen" min={1} max={100} />
		<Feld
			bind:value={lmfEingang}
			etikett="Eingangsjahrgänge"
			type="text"
			placeholder="5, 7"
			hint="Jahrgänge, die nach den Ferien Bücher bekommen"
			maxlength={20}
		/>
	</div>

	<div class="flex flex-col gap-4 border-t border-outline-variant pt-6">
		<div class="flex items-start justify-between gap-4">
			<div class="flex flex-col gap-1">
				<span class="text-sm font-medium text-on-surface">Ferien-Leseclub</span>
				<span class="text-sm text-on-surface-variant">
					Neue Ausleihen, außer Schulbüchern und allem, was Abgänger leihen, laufen bis zum
					Ferienende statt bis zur Regelfrist
				</span>
			</div>
			<Switch bind:checked={leseclubAktiv} etikett="Ferien-Leseclub umschalten" />
		</div>
		{#if leseclubAktiv}
			<div class="max-w-xs">
				<Datumsfeld bind:value={leseclubZieldatum} etikett="Ferienende" />
			</div>
		{/if}
	</div>
</KategorieRahmen>

{#snippet tage()}Tage{/snippet}
