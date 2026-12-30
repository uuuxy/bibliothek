<script>
	/**
	 * @component AusleiheKategorie
	 * Wie lange ausgeliehen wird und wie viel gleichzeitig — dazu der Ferien-Leseclub,
	 * der genau diese Fristen für die Ferien pauschal ersetzt. Er steht deshalb hier
	 * und nicht in einer eigenen Kategorie: Er ist eine Ausnahme von den Fristen
	 * darüber, keine Sache für sich. Das Schülerkonto zeigt den Schülern diese Fristen und lässt sie
	 * selbst verlängern, und die Obergrenze gilt auch für ihre Vormerkungen.
	 */
	import Feld from '../../ui/Feld.svelte';
	import Datumsfeld from '../../ui/Datumsfeld.svelte';
	import KategorieRahmen from '../KategorieRahmen.svelte';
	import SchuelerkontoEinstellungen from './SchuelerkontoEinstellungen.svelte';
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
		ferien_leseclub_zieldatum: start.ferien_leseclub_zieldatum ?? '',
		schuelerkonto_aktiv: start.schuelerkonto_aktiv ?? false,
		max_verlaengerungen_schueler: start.max_verlaengerungen_schueler ?? 2,
		frist_verlaengerung_tage: start.frist_verlaengerung_tage ?? 21
	};
	let fristBuch = $state(geladen.frist_buch_tage);
	let fristMedien = $state(geladen.frist_medien_tage);
	let fristGeraete = $state(geladen.frist_geraete_tage);
	let maxAusleihen = $state(geladen.max_ausleihen_schueler);
	let lmfEingang = $state(geladen.lmf_eingangsjahrgaenge);
	let leseclubAktiv = $state(geladen.ferien_leseclub_aktiv);
	let leseclubZieldatum = $state(geladen.ferien_leseclub_zieldatum);
	let schuelerkonto = $state(geladen.schuelerkonto_aktiv);
	let maxVerlaengerungen = $state(geladen.max_verlaengerungen_schueler);
	let fristVerlaengerung = $state(geladen.frist_verlaengerung_tage);

	const eingabe = () => ({
		geladen,
		felder: {
			lmf_eingangsjahrgaenge: lmfEingang,
			ferien_leseclub_aktiv: leseclubAktiv,
			ferien_leseclub_zieldatum: leseclubZieldatum,
			schuelerkonto_aktiv: schuelerkonto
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
			},
			// Nur solange die Felder zu sehen sind: Ein geleertes, ausgeblendetes hielte das Speichern auf.
			...(schuelerkonto
				? [
						{
							schluessel: 'max_verlaengerungen_schueler',
							label: 'Max. Verlängerungen',
							wert: maxVerlaengerungen,
							min: 0
						},
						{
							schluessel: 'frist_verlaengerung_tage',
							label: 'Verlängerung um',
							wert: fristVerlaengerung,
							min: 1
						}
					]
				: [])
		]
	});
</script>

<KategorieRahmen
	titel="Ausleihe & Fristen"
	kurz="Rückgabefristen, Ausleih-Obergrenze, Eingangsjahrgänge der Lernmittelfreiheit und Schülerkonto"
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
		<p>
			Mit dem Schülerkonto beginnt der Katalog mit der Anmeldung. Wer dort die Zugangsdaten vom
			Schulportal eingibt, sucht, sieht unter „Deine Ausleihen“ die eigenen Bücher mit dem Tag der
			Rückgabe und merkt Bücher vor, höchstens so viele, wie „Max. Ausleihen“ erlaubt. Steht das
			Buch im Regal, holt es die Bibliothek und legt es ins Abholfach; was zu holen ist, nennt unter
			„Bestellungen“ der Reiter „Reservierungen“. Ist es verliehen, wartet das Kind auf das nächste,
			das zurückkommt. Die Leserakte findet das Programm über Name und Klasse; passt keine
			eindeutig, bittet es in die Bibliothek. Lehrkräfte kommen dann nicht mehr in den Katalog, sie
			suchen in „Mein Portal“.
		</p>
		<p>
			Ihre Bücher verlängern Schüler dort selbst, so oft und um so viele Tage, wie hier eingetragen,
			gerechnet ab der bisherigen Frist. Das geht nicht, wenn ein anderes Kind das Buch vorgemerkt
			hat und keins im Regal steht oder wenn es schon überfällig ist, und nie bei Schulbüchern,
			Geräten und gesperrten Schülern. Jede Verlängerung zählt, auch eine an der Theke. Die Theke
			selbst verlängert ohne Obergrenze und um die Leihfrist.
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

	<SchuelerkontoEinstellungen
		bind:aktiv={schuelerkonto}
		bind:hoechstens={maxVerlaengerungen}
		bind:tage={fristVerlaengerung}
	/>
</KategorieRahmen>

{#snippet tage()}Tage{/snippet}
