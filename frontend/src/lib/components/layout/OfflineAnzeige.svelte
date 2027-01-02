<!-- @component OfflineAnzeige — ein Band, kein Vollbild: An der Theke darf der
     Verbindungsverlust das Scannen nicht anhalten, und ein großer Block ließe nichts mehr
     buchen.

     Drei Lautstärken statt einer, weil die drei Lagen nicht gleich schlimm sind:
       1. Warteschlange nicht lesbar: Offline-Scans gehen verloren. Laut (Fehlerrolle).
       2. Vorgänge liegen auf diesem Rechner: sichtbar, mit Sicherung. Mittel.
       3. Nur keine Verbindung, nichts offen: eine Zeile, leise, ohne Bitte um eine
          Sicherung, denn es gibt nichts zu sichern.

     Farben aus den M3-Rollen statt aus der Palette (Farb-Ratsche zählt die Summe). -->
<script>
	import { offlineSync } from '../../stores/offlineSync.svelte.js';
	import { nachbuchMeldungen } from '../../stores/nachbuchMeldungen.svelte.js';
	import Icon from '../ui/Icon.svelte';
	import { snackbars } from '../../stores/snackbars.svelte.js';
	import { hatRecht } from '../../menue.js';
	import { authStore } from '../../stores/authStore.svelte.js';
	import { leerlaufSperre } from '../../stores/leerlaufSperre.svelte.js';
	import Button from '../ui/Button.svelte';
	import NachbuchMeldungen from './NachbuchMeldungen.svelte';
	import { fehlertext } from '../../utils/fehlertext.js';
	import { anzahlText, verbindeSaetze } from '../../utils/format.js';

	// Der Herzschlag kommt von außen (App.svelte), und sein Ausfall steht in derselben Zeile
	// wie jeder andere Verbindungsverlust: dieselbe Lage, eine Anzeige.
	/** @type {{ verbindungVerloren?: boolean }} */
	let { verbindungVerloren = false } = $props();

	let ohneNetz = $derived(offlineSync.ohneNetz || verbindungVerloren);
	// Hinter der Sperre erreicht kein Klick das Band (sperrSchild.js), und nach einem Start in die Sperre
	// sind die Rechte des Kontos noch nicht bekannt.
	let gesperrt = $derived(leerlaufSperre.gesperrt);
	// Die Liste der Meldungen darf `view_students` sehen; die Zahl gehört jeder Theken-Rolle:
	// Ein Helfer sieht so, dass etwas offen ist, und holt jemanden.
	let darfMeldungenSehen = $derived(hatRecht(authStore.currentUser, 'view_students'));
	// Eingespieltes bucht der Abgleich unter dem nächsten Konto mit Buchungsrecht. Einspielen darf daher
	// nur, wer selbst an der Theke buchen darf, nicht die Anmeldemaske und kein Konto ohne das Recht.
	let darfEinspielen = $derived(hatRecht(authStore.currentUser, 'perform_actions'));
	// Ein Konto ohne das Recht schickt die Warteschlange nicht ab, also lehnt auch kein Server ab.
	let falscheAnmeldung = $derived(
		[401, 403].includes(offlineSync.abgelehnt?.status ?? 0) ||
			(offlineSync.wartendeAnzahl > 0 && authStore.isLoggedIn && !gesperrt && !darfEinspielen)
	);
	let sichtbar = $derived(
		offlineSync.wartendeAnzahl > 0 ||
			ohneNetz ||
			offlineSync.warteschlangeFehler ||
			offlineSync.abgelehnt !== null ||
			nachbuchMeldungen.offen > 0
	);
	// Rot wie der Warteschlangen-Fehler: Beide heißen „hier muss jemand etwas tun",
	// während der Zähler allein nur „es läuft noch" heißt.
	let haengt = $derived(offlineSync.warteschlangeFehler || offlineSync.abgelehnt !== null);

	async function sichere() {
		try {
			await offlineSync.exportiereWarteschlange();
		} catch (err) {
			console.error('Sicherung nicht möglich:', err);
			snackbars.addToast(
				'Sicherung nicht möglich: Die Warteschlange auf diesem Rechner ist nicht lesbar',
				'error'
			);
		}
	}

	/** @type {HTMLInputElement | null} */
	let fileInput = $state(null);

	// Mehrere Dateien auf einmal: Bei zehn Kiosk-Rechnern liegen im Sicherungsordner
	// zehn Dateien. Sie einzeln auszuwählen lädt dazu ein, eine zu übersehen.
	async function waehleDatei(e) {
		const input = /** @type {HTMLInputElement} */ (e.target);
		const files = [...(input.files ?? [])];
		if (files.length === 0) return;

		let gesamt = 0;
		const fehler = [];
		for (const file of files) {
			try {
				gesamt += await offlineSync.importiereWarteschlange(file);
			} catch (err) {
				fehler.push(`${file.name}: ${fehlertext(err)}`);
			}
		}

		// Eine Meldung, weil die zweite die erste ersetzte.
		const uebernommen =
			gesamt > 0 &&
			`${anzahlText(gesamt, 'Vorgang', 'Vorgänge')} aus ${anzahlText(files.length - fehler.length, 'Datei', 'Dateien')} übernommen. Die Übertragung läuft.`;
		const satz = verbindeSaetze(uebernommen, fehler.join(' · '));
		if (satz) snackbars.addToast(satz, fehler.length > 0 ? 'error' : 'success');
		input.value = ''; // reset
	}
</script>

{#if sichtbar}
	<div
		class="no-print relative z-9999 shrink-0 border-b {haengt
			? 'bg-error text-on-error border-error'
			: offlineSync.wartendeAnzahl > 0
				? 'bg-error-container text-on-error-container border-outline-variant'
				: 'bg-surface-container-low text-on-surface-variant border-outline-variant'}"
		role="status"
		aria-live="polite"
	>
		<!-- Der Satz steht ganz da, er sagt, was zu tun ist; im schmalen Fenster über den Knöpfen. -->
		<div
			class="mx-auto flex max-w-7xl flex-wrap items-center justify-end gap-x-3 gap-y-1.5 px-4 py-1.5"
		>
			{#if haengt}
				<Icon name="warning" />
			{:else}
				<Icon name="cloud_off" />
			{/if}

			<p class="min-w-0 flex-1 basis-60 text-body-medium-emphasized">
				{#if offlineSync.warteschlangeFehler}
					Warteschlange nicht lesbar: Offline-Scans werden auf diesem Rechner NICHT gespeichert.
					Bitte an einem anderen Rechner weiterarbeiten.
				{:else if falscheAnmeldung}
					<!-- Warten hilft hier nicht: Die Vorgänge sind gespeichert, aber diese Anmeldung
					     darf sie nicht buchen. Ohne diesen Satz lief der Versuch jede Minute ins
					     Leere, und das Band zeigte weiter nur „noch nicht im System". -->
					{offlineSync.wartendeAnzahl}
					{offlineSync.wartendeAnzahl === 1 ? 'Vorgang wartet' : 'Vorgänge warten'}, diese Anmeldung
					darf an der Theke nicht buchen. Bitte mit dem Bibliotheks-Konto anmelden; gespeichert
					bleibt alles.
				{:else if offlineSync.abgelehnt !== null}
					<!-- Der Grund des Servers steht da: Wer die Bibliothek verständigt, kann ihn nennen. -->
					{offlineSync.wartendeAnzahl}
					{offlineSync.wartendeAnzahl === 1 ? 'Vorgang lässt' : 'Vorgänge lassen'} sich nicht buchen:
					{offlineSync.abgelehnt.grund.replace(/\.$/, '')}. Gespeichert bleibt alles; bitte die
					Bibliothek verständigen.
				{:else if offlineSync.wartendeAnzahl > 0}
					<!-- Die Mehrzahl ausgeschrieben: Ein angehängtes „e" ergäbe „Vorgange". -->
					{verbindeSaetze(
						`${offlineSync.wartendeAnzahl} ${offlineSync.wartendeAnzahl === 1 ? 'Vorgang' : 'Vorgänge'} nur auf diesem Rechner, noch nicht im System`,
						offlineSync.gleichtAb
							? 'Wird übertragen …'
							: ohneNetz && 'Sobald die Verbindung zurück ist, geschieht das von selbst',
						!offlineSync.gleichtAb && ohneNetz && !gesperrt && 'Vorher bitte sichern'
					)}
				{:else if nachbuchMeldungen.offen > 0}
					{verbindeSaetze(
						`${nachbuchMeldungen.offen} ${nachbuchMeldungen.offen === 1 ? 'Buchung' : 'Buchungen'} aus dem Nachbuchen ${nachbuchMeldungen.offen === 1 ? 'braucht' : 'brauchen'} einen Blick`,
						!darfMeldungenSehen && 'Bitte die Bibliothek ansprechen'
					)}
				{:else}
					Keine Verbindung. Scannen geht weiter, die Buchungen folgen von selbst.
				{/if}
			</p>

			{#if nachbuchMeldungen.offen > 0 && darfMeldungenSehen && !gesperrt}
				<Button
					variant="secondary"
					size="sm"
					onclick={() => nachbuchMeldungen.oeffne()}
					class="shrink-0"
				>
					<Icon name="checklist" />
					{anzahlText(nachbuchMeldungen.offen, 'Meldung', 'Meldungen')}
				</Button>
			{/if}

			{#if offlineSync.wartendeAnzahl > 0 && !gesperrt}
				<Button variant="secondary" size="sm" onclick={sichere} class="shrink-0">
					<Icon name="download" />
					Sicherung speichern
				</Button>
			{/if}

			{#if darfEinspielen && !gesperrt}
				<!-- Verstecktes File Input für Import -->
				<input
					type="file"
					accept=".json"
					multiple
					bind:this={fileInput}
					onchange={waehleDatei}
					class="hidden"
				/>

				<Button
					variant="ghost"
					size="sm"
					onclick={() => fileInput?.click()}
					class="shrink-0"
					data-tip="Sicherung eines anderen Rechners übernehmen"
				>
					<Icon name="upload" />
					Sicherung einspielen
				</Button>
			{/if}
		</div>
	</div>
{/if}

<NachbuchMeldungen />
