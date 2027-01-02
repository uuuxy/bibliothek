<!-- @component KontoLoeschenDialog — Rückfrage vor dem Löschen eines Kontos.

     Aufbau wie die Rückfrage des Hauses (ui/BestaetigungsDialog): Überschrift, Text, Aktionen
     rechts, die Aktion am Rand. Ein eigener Dialog bleibt es, weil er offen bleibt, solange
     gelöscht wird; scheitert das Löschen, sagt es „Nicht gelöscht“ darüber (Konten.loescheKonto). -->
<script>
	import Ladekreis from '../ui/Ladekreis.svelte';
	import Dialog from '../ui/Dialog.svelte';
	import Button from '../ui/Button.svelte';

	/**
	 * @typedef {Object} Props
	 * @property {boolean} open
	 * @property {() => void} onclose
	 * @property {any} zuLoeschen
	 * @property {boolean} loescht
	 * @property {() => void} loescheKonto
	 */
	/** @type {Props} */
	let { open, onclose, zuLoeschen, loescht, loescheKonto } = $props();
</script>

<Dialog {open} {onclose} size="sm" beschriftetDurch="benutzer-loeschen-titel">
	<div class="space-y-4 p-6">
		<h2 id="benutzer-loeschen-titel" class="dialog-titel">Benutzer unwiderruflich löschen?</h2>
		<!-- Der Text sagt, was gelöscht wird und was bleibt (M3, Dialogs: die Überschrift stellt die
		     Frage, kein „Sind Sie sicher?"). Ohne den zweiten Satz gälte eine Lehrkraft, die die
		     Schule verlassen hat, als gelöscht, während Name und Ausweis in der Leserdatei stehen. -->
		<p class="text-sm leading-relaxed text-on-surface-variant">
			Gelöscht wird der Zugang von <strong>{zuLoeschen?.vorname} {zuLoeschen?.nachname}</strong> zum Programm.
			Trägt die Person einen Ausweis, bleibt ihr Eintrag in der Leserdatei stehen; dort lässt er sich
			löschen. Der Vorgang wird im Logbuch vermerkt.
		</p>
		<!-- „Abbrechen" bleibt bedienbar, auch solange gelöscht wird: Es schließt den Dialog wie
		     Escape. Die Anfrage läuft zu Ende, ihr Ergebnis steht dann auf der Seite. -->
		<div class="flex flex-wrap-reverse justify-end gap-2 pt-2">
			<Button variant="ghost" onclick={onclose}>Abbrechen</Button>
			<Button variant="danger-solid" onclick={loescheKonto} disabled={loescht}>
				{#if loescht}<Ladekreis size="sm" farbe="aktuell" />{/if}
				Löschen
			</Button>
		</div>
	</div>
</Dialog>
