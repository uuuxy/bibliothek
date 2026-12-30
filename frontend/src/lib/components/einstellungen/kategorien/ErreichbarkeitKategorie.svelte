<script>
	/**
	 * @component ErreichbarkeitKategorie
	 * Zwei Adressen, die nach außen zeigen, und die beide dieselbe Regel tragen: leer heißt
	 * aus.
	 *
	 * Sie stehen deshalb zusammen und nicht bei den Schul-Stammdaten, wo genau diese Regel
	 * der Nachbarschaft widerspräche (dort heißt leer schlicht leer): eine Kategorie, eine
	 * Leer-Regel.
	 *
	 * Die öffentliche Adresse ist keine Kosmetik: Aus ihr entsteht der Bestätigungs-Link in
	 * der Bestellmail. Der Server kann sie nicht erraten; hinter dem Reverse-Proxy sieht er
	 * nur seinen internen Namen, und ein Link auf „localhost" wäre beim Lieferanten wertlos.
	 */
	import Feld from '../../ui/Feld.svelte';
	import Switch from '../../ui/Switch.svelte';
	import Icon from '../../ui/Icon.svelte';
	import KategorieRahmen from '../KategorieRahmen.svelte';
	import { untrack } from 'svelte';
	import { kopiere } from '../../../utils/zwischenablage.js';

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
		oeffentliche_adresse: start.oeffentliche_adresse ?? '',
		alarm_empfaenger: start.alarm_empfaenger ?? '',
		alarm_warnungen: start.alarm_warnungen ?? false
	};
	let adresse = $state(geladen.oeffentliche_adresse);
	let alarmEmpfaenger = $state(geladen.alarm_empfaenger);
	let alarmWarnungen = $state(geladen.alarm_warnungen);

	// Die beiden öffentlichen Seiten (Katalog, Flur-Monitor) haben keinen Menüpunkt — wer
	// ihre Adresse nicht kennt, findet sie nicht. Hier stehen sie,
	// abgeleitet aus der öffentlichen Adresse, zum Kopieren.
	const basis = $derived(adresse.trim().replace(/\/+$/, ''));
	const oeffentlicheSeiten = $derived([
		{
			pfad: '/katalog',
			name: 'Katalog (OPAC)',
			wer: daten.schuelerkonto_aktiv
				? 'für Schüler, Eltern und Kollegium; unter „Deine Ausleihen“ melden sich Schüler an'
				: 'für Schüler, Eltern und Kollegium, ohne Anmeldung'
		},
		{
			pfad: '/monitor',
			name: 'Bibliotheks-Monitor',
			wer: 'Endlos-Slideshow für den Bildschirm im Flur'
		}
	]);
	let kopiert = $state('');
	/** @param {string} url */
	async function kopiereAdresse(url) {
		if (!(await kopiere(url, 'Adresse bitte von Hand markieren'))) return;
		kopiert = url;
		setTimeout(() => (kopiert = ''), 1800);
	}

	const eingabe = () => ({
		geladen,
		felder: {
			oeffentliche_adresse: adresse,
			alarm_empfaenger: alarmEmpfaenger,
			alarm_warnungen: alarmWarnungen
		}
	});
</script>

<KategorieRahmen
	titel="Erreichbarkeit & Alarme"
	kurz="Unter welcher Adresse Dritte das System erreichen und wer die Alarm-Mails bekommt"
	{eingabe}
	{onSaved}
>
	{#snippet mehr()}
		<p>
			Aus der öffentlichen Adresse baut das System den Bestätigungs-Link, den ein Lieferant mit der
			Bestellmail bekommt. Ohne sie geht die Bestellung ohne Link raus.
		</p>
		<p>
			Alarm-Empfänger bekommen täglich die Kritisch-Meldungen der Betriebsbereitschaft und die
			Fehler im Log; mehrere Adressen trennt ein Komma. Bleibt das Feld leer, gehen sie an alle
			aktiven Admin-Konten. Ein Alarm, der niemanden erreicht, ist keiner. Was in der
			Betriebsbereitschaft ignoriert ist, nennt die Mail nicht.
		</p>
		<p>
			Mit „Auch Warnungen mailen“ nennt die Mail zusätzlich die Warnungen: im Log, in der
			Betriebsbereitschaft, einen abgewiesenen LUSD-Abgleich und die Warnungen der Übernahme aus der
			bisherigen Bibliothekssoftware
		</p>
	{/snippet}

	<div class="grid grid-cols-1 gap-x-8 gap-y-5 md:grid-cols-2">
		<Feld
			bind:value={adresse}
			etikett="Öffentliche Adresse"
			type="text"
			maxlength={200}
			placeholder="https://bibliothek.schule.de"
			hint="Leer = keine Bestätigungs-Links verschicken"
		/>
		<Feld
			bind:value={alarmEmpfaenger}
			etikett="Alarm-Empfänger"
			type="text"
			maxlength={300}
			placeholder="it@schule.de, leitung@schule.de"
			hint="Leer = alle aktiven Admin-Konten"
		/>
	</div>

	<div class="mt-6 flex items-start justify-between gap-4 border-t border-outline-variant pt-6">
		<div class="flex flex-col gap-1">
			<span class="text-sm font-medium text-on-surface">Auch Warnungen mailen</span>
			<span class="text-sm text-on-surface-variant">
				Die tägliche Alarm-Mail nennt dann auch Warnungen, nicht nur Fehler
			</span>
		</div>
		<Switch bind:checked={alarmWarnungen} etikett="Warnungen mailen umschalten" />
	</div>

	<section class="mt-6" aria-labelledby="oeffentliche-seiten">
		<h3 id="oeffentliche-seiten" class="text-on-surface text-title-medium">Öffentliche Seiten</h3>
		<p class="text-on-surface-variant text-sm mt-1">
			Ohne Anmeldung erreichbar und ohne Menüpunkt: Diese Adressen weitergeben oder auf dem
			Flur-Bildschirm eintragen
		</p>
		<ul class="mt-3 space-y-2">
			{#each oeffentlicheSeiten as seite (seite.pfad)}
				{const url = $derived((basis || 'https://bibliothek.schule.de') + seite.pfad)}
				<li class="border-outline-variant flex items-center gap-3 rounded-lg border px-3 py-2">
					<div class="min-w-0 flex-1">
						<div class="text-on-surface text-sm font-medium">{seite.name}</div>
						<div class="text-on-surface-variant text-sm">{seite.wer}</div>
						<code class="text-on-surface text-sm block truncate">{url}</code>
					</div>
					<button
						type="button"
						class="icon-btn text-on-surface-variant"
						aria-label="Adresse von {seite.name} kopieren"
						data-tip={kopiert === url ? 'Kopiert' : 'Adresse kopieren'}
						onclick={() => kopiereAdresse(url)}
					>
						{#if kopiert === url}<Icon name="check" />{:else}<Icon name="content_copy" />{/if}
					</button>
				</li>
			{/each}
		</ul>
		{#if !basis}
			<p class="text-on-surface-variant text-sm mt-2">
				Sobald die öffentliche Adresse oben eingetragen ist, stehen hier die echten Adressen
			</p>
		{/if}
	</section>
</KategorieRahmen>
