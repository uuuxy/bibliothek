<!-- @component BescheidDialog — der eine Schritt, in dem ein Mensch entscheidet.

     Alles am Bescheid ist Vorgabe oder Einstellung: Nummer, Frist, Konto, Anschrift,
     Texte. Nur zwei Dinge entscheidet die Schule, und genau die zeigt dieser Dialog:
     welche Bücher auf den Brief kommen und mit welchem Betrag. Die Staffel schlägt vor
     und nennt ihre Herleitung; wer sie überschreibt, tut es im Ermessen der Schule.

     Auch die überfälligen Bücher ohne Forderung stehen in der Liste: Mit dem Brief bucht
     der Server ihren Verlust (Ausleihe endet, Exemplar gilt
     als verloren). Es braucht keine Verlustmeldung je Buch mehr, und der Betrag wird
     nur einmal gefragt. Kommt ein Buch zurück, storniert der Theke-Scan die Forderung.

     Bauform nach M3: ein Basis-Dialog (kein Vollbild — das ist die Form für kleine
     Bildschirme), Bestätigung mit konkretem Verb („Bescheid erstellen"), keine Schritte.
     Die Referenznummer entsteht erst beim Erstellen und wird nie zweimal vergeben; der
     Dialog sagt das, damit niemand den Knopf zum Ausprobieren drückt. Der Zustand lebt
     in bescheidFormular.svelte.js. -->
<script>
	import { tick } from 'svelte';
	import Dialog from '../ui/Dialog.svelte';
	import Button from '../ui/Button.svelte';
	import Datumsfeld from '../ui/Datumsfeld.svelte';
	import Pflichthinweis from '../ui/Pflichthinweis.svelte';
	import BescheidPositionen from './BescheidPositionen.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import LadeFehler from '../ui/LadeFehler.svelte';
	import { BescheidFormular } from './bescheidFormular.svelte.js';
	import { snackbars } from '../../stores/snackbars.svelte.js';
	import { erzeugeDialogAnfrage } from '../ui/dialogAnfrage.svelte.js';
	import { formatEuro } from '../../utils/format.js';
	import { zeigePdfAdresse, PDF_BLOCKIERT } from '../../utils/pdfImFenster.js';
	import { authStore } from '../../stores/authStore.svelte.js';
	import { hatRecht } from '../../menue.js';

	/**
	 * @type {{
	 *   schuelerId: string,
	 *   onclose: () => void,
	 *   onErstellt: () => Promise<void> | void,
	 *   ebene?: 'basis' | 'darueber'
	 * }}
	 */
	// ebene „darueber": aus der Schülerakte heraus, die selbst ein Overlay ist.
	let { schuelerId, onclose, onErstellt, ebene = 'basis' } = $props();

	// Je Schüler ein frisches Formular; der Vorschlag wird einmal geholt. Der Anfangswert
	// der ID genügt: Der Aufrufer baut den Dialog je Schüler neu ({#key} im Mahnwesen,
	// {#if} in der Akte).
	// svelte-ignore state_referenced_locally
	const formular = new BescheidFormular(schuelerId);
	formular.laden();

	/** @type {HTMLDivElement | undefined} */
	let inhalt = $state();
	// Die Angaben stehen in der Kategorie „Schadensersatz“; ohne ihr Recht nennt der Satz das Recht.
	const darfEintragen = $derived(hatRecht(authStore.currentUser, 'manage_school_settings'));

	// Der Knopf bleibt bedienbar: Fehlt ein Betrag oder die Frist, führt der Klick zum Feld,
	// das den Grund nennt (ARCHITEKTUR, „Felder und Eingabe“).
	// Offen, solange er eingehängt ist: Der Aufrufer nimmt ihn beim Schließen heraus.
	const anfrage = erzeugeDialogAnfrage(() => true);
	async function erstellen() {
		if (formular.gesperrt) return;
		formular.verlangt = true;
		if (!formular.bereit) {
			await tick();
			/** @type {HTMLElement | null | undefined} */ (
				inhalt?.querySelector('[aria-invalid="true"]')
			)?.focus();
			return;
		}
		const lauf = anfrage.beginne();
		const bescheid = await formular.erstellen();
		if (!bescheid) {
			lauf.scheitert(formular.fehlschlag, 'Nicht erstellt', erstellen);
			return;
		}
		snackbars.addToast(`Bescheid ${bescheid.referenznummer ?? ''} erstellt`, 'success', {
			label: 'Brief öffnen',
			onClick: () => {
				if (!zeigePdfAdresse(`/api/bescheide/${bescheid.id}/pdf`))
					snackbars.addToast(PDF_BLOCKIERT, 'warning');
			}
		});
		await onErstellt();
		if (lauf.nochOffen()) onclose();
	}
</script>

<Dialog open={true} {onclose} size="2xl" {ebene} beschriftetDurch="bescheid-titel">
	<div bind:this={inhalt} class="space-y-5 p-6">
		<div>
			<h2 id="bescheid-titel" class="dialog-titel">
				Schadensersatz-Bescheid{formular.vorschlag?.schueler_name
					? ` für ${formular.vorschlag.schueler_name}`
					: ''}
			</h2>
			<p class="mt-1 text-sm text-on-surface-variant">
				Die Beträge sind Vorschläge nach der Staffel der Schule und im Ermessen änderbar. Die
				Referenznummer wird beim Erstellen vergeben und nie zweimal. Überfällige Bücher werden mit
				dem Brief als Verlust gebucht; kommt eines zurück, storniert die Theke die Forderung.
			</p>
		</div>

		{#if formular.laedt}
			<div class="flex items-center gap-2 py-8 text-sm text-on-surface-variant">
				<Ladekreis etikett="Bücher und Forderungen laden" size="sm" /> Überfällige Bücher und offene Forderungen
				werden geladen …
			</div>
		{:else if formular.ladefehler}
			<!-- Nicht „weder ein überfälliges Buch noch eine Forderung": Der Vorschlag kam nicht. -->
			<LadeFehler
				titel="Bücher und Forderungen nicht geladen"
				text={formular.ladefehler}
				onerneut={() => formular.laden()}
			/>
		{:else if formular.fehlt.length > 0}
			<!-- Kein stumm gesperrter Knopf: Der Dialog sagt, WAS fehlt und wo es steht. -->
			<div
				class="rounded-xl border border-error bg-error-container p-4 text-sm text-on-error-container"
			>
				<p class="text-body-medium-emphasized">Es fehlen Angaben für den Bescheid</p>
				<ul class="mt-1 list-inside list-disc">
					{#each formular.fehlt as f (f)}<li>{f}</li>{/each}
				</ul>
				<p class="mt-2">
					{darfEintragen
						? 'Einzutragen in den Einstellungen unter „Schadensersatz“'
						: 'Eintragen braucht das Recht „Schule und Ausleihregeln einstellen“'}
				</p>
			</div>
		{:else if formular.positionen.length === 0}
			<p class="py-8 text-sm text-on-surface-variant">
				Für dieses Kind gibt es weder ein überfälliges Buch noch eine offene Forderung, die noch auf
				keinem Bescheid steht
			</p>
		{:else}
			<Pflichthinweis />
			<BescheidPositionen
				positionen={formular.positionen}
				bind:gewaehlt={formular.gewaehlt}
				bind:betraege={formular.betraege}
			/>

			<div
				class="flex flex-wrap items-start justify-between gap-4 border-t border-outline-variant pt-4"
			>
				<Datumsfeld
					id="bescheid-frist"
					etikett="Zahlungsfrist"
					aria-required="true"
					ungueltig={formular.fristFehlt}
					hint={formular.fristFehlt
						? 'Bitte die Zahlungsfrist eintragen'
						: 'Steht als Datum im Brief'}
					bind:value={formular.frist}
					feld="w-44"
				/>
				<div class="text-right">
					<div class="text-body-small-emphasized text-on-surface-variant">Gesamtbetrag</div>
					<div class="text-2xl font-bold text-on-surface tabular-nums">
						{formatEuro(formular.summe)}
					</div>
				</div>
			</div>
		{/if}

		<div class="flex flex-wrap-reverse justify-end gap-2 pt-2">
			<Button variant="ghost" onclick={onclose}>Abbrechen</Button>
			<Button onclick={erstellen} disabled={formular.gesperrt}>
				{#if formular.sendet}<Ladekreis size="sm" farbe="aktuell" />{/if}
				Bescheid erstellen
			</Button>
		</div>
	</div>
</Dialog>
