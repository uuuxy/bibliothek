<script>
	import { melde } from '../../../inventur/lib/store.svelte.js';
	import {
		frageGrundFuerExemplare,
		loescheExemplareMitGrund,
		loescheExemplarMitGrund
	} from './exemplareLoeschen.js';
	import { exemplarZahlen } from './exemplarStatus.js';
	import { erzeugeAbholfachHinweis } from '../../stores/abholfach.svelte.js';
	import { authStore } from '../../stores/authStore.svelte.js';
	import { hatRecht } from '../../menue.js';
	import { rechteDesReiters } from '../etiketten/druckCenterReiter.js';
	import { druckWarteschlange } from '../../stores/druckWarteschlange.svelte.js';
	import { untrack } from 'svelte';
	import { SvelteSet } from 'svelte/reactivity';
	import { fehlertext } from '../../utils/fehlertext.js';
	import ExemplarKarte from './ExemplarKarte.svelte';
	import { mehrfachauswahl } from '../../actions/mehrfachauswahl.js';
	import { lehneScanAb, scanSchutz } from '../../utils/scanSchutz.js';
	import { escapeIstBelegt } from '../ui/escapeSchliesst.js';
	import ExemplarAuswahlLeiste from './ExemplarAuswahlLeiste.svelte';
	import SuchZustand from '../ui/SuchZustand.svelte';

	/** @type {{ exemplare: any[], titel: any, ladeAlles: (id: string) => void }} */
	let { exemplare = $bindable([]), titel: angabe, ladeAlles } = $props();
	// Der Reiter gehört zu einem Titel: Was hier noch läuft, meint nie den, der inzwischen dasteht.
	const titel = untrack(() => angabe);

	const gewaehlteExemplare = new SvelteSet();
	// Was nicht mehr dasteht, hier oder an einem anderen Platz gelöscht, ist nicht mehr markiert.
	const markiert = $derived(exemplare.map((e) => e.id).filter((id) => gewaehlteExemplare.has(id)));
	// Exemplare, deren Löschen läuft. Ein zweiter Auftrag vor der Antwort schickte ein zweites
	// DELETE, und nach dem Erfolg des ersten stand „Exemplar nicht gefunden oder schon ausgebucht".
	const loescht = new SvelteSet();
	const markierteLoeschen = $derived(markiert.every((id) => loescht.has(id)));
	// Barcode, Status, Signatur, Standort, Eigentum: edit_copies. Auswählen darf auch, wer nur löschen darf.
	const darfBearbeiten = $derived(hatRecht(authStore.currentUser, 'edit_copies'));
	// Löschen hängt am Server an delete_copies (routen_katalog.go).
	const darfLoeschen = $derived(hatRecht(authStore.currentUser, 'delete_copies'));
	// Das Etikett entsteht im Druck-Center, im Reiter „Buch-Etiketten". Wer ihn
	// nicht öffnen darf, bekäme statt des Bogens einen anderen Reiter.
	const darfEtikett = $derived(
		rechteDesReiters('labels').every((recht) => hatRecht(authStore.currentUser, recht))
	);

	/** Dieselbe Übergabe wie Wareneingang und Nachdruck — das Druck-Center öffnet sich selbst. */
	function etikettDrucken(/** @type {any} */ ex) {
		druckWarteschlange.copies = [
			{ barcode_id: ex.barcode_id, titel: titel.title, autor: titel.author }
		];
	}

	function toggleSelect(/** @type {string} */ id) {
		if (gewaehlteExemplare.has(id)) gewaehlteExemplare.delete(id);
		else gewaehlteExemplare.add(id);
	}

	/** Wie die bisherige Bibliothekssoftware „Exemplare: Alle" — ein Klassensatz hat 30 Bände und mehr. */
	function alleAuswaehlen() {
		for (const ex of exemplare) gewaehlteExemplare.add(ex.id);
	}

	// Eins im Regal heißt „Reserviert“ erst, wenn für andere keins übrig ist (exemplarStatus).
	const alleVorgemerkt = $derived(exemplarZahlen(exemplare).verfuegbar === 0);

	const nenneAbholfach = erzeugeAbholfachHinweis();

	/** Der Status hat eine Vormerkung berührt: Die Akte lädt neu, einen Wartenden nennt das Fenster. */
	function insAbholfachLegen(/** @type {any} */ ex, /** @type {string} */ fuer) {
		if (fuer)
			void nenneAbholfach([{ barcode_id: ex.barcode_id, titel: titel.title, abholfach: fuer }]);
		if (titel?.id) ladeAlles(titel.id);
	}

	/** Nach dem Ändern von Signatur, Standort oder Eigentum: neu laden (die Werte kommen vom Server) und Markierung weg. */
	async function nachAenderung() {
		gewaehlteExemplare.clear();
		if (titel?.id) await ladeAlles(titel.id);
	}

	/** Lag es im Abholfach oder war es im Regal vorgemerkt, gilt die Vormerkung jetzt einem anderen: Dann lädt
	    die Akte neu. @param {any} ex */
	async function loescheExemplar(ex) {
		if (loescht.has(ex.id)) return;
		const grund = await frageGrundFuerExemplare([ex.barcode_id], exemplarZahlen([ex]).bestellt);
		if (!grund) return;
		loescht.add(ex.id);
		try {
			await loescheExemplarMitGrund(ex.id, grund);
			exemplare = exemplare.filter((e) => e.id !== ex.id);
			if ((ex.im_abholfach || ex.ist_vorgemerkt) && titel?.id) ladeAlles(titel.id);
			melde('Exemplar erfolgreich gelöscht', 'success');
		} catch (e) {
			melde(fehlertext(e), 'error');
		} finally {
			loescht.delete(ex.id);
		}
	}

	async function loescheGewaehlte() {
		const ids = markiert.filter((id) => !loescht.has(id));
		if (ids.length === 0) return;
		const barcodes = ids.map((id) => exemplare.find((e) => e.id === id)?.barcode_id ?? id);
		const { bestellt } = exemplarZahlen(exemplare.filter((e) => ids.includes(e.id)));
		const grund = await frageGrundFuerExemplare(barcodes, bestellt);
		if (!grund) return;
		for (const id of ids) loescht.add(id);
		const geloescht = await loescheExemplareMitGrund(ids, grund);
		for (const id of ids) loescht.delete(id);

		// Was nicht gelöscht ist, bleibt markiert; die Meldung nennt den Grund des Servers.
		exemplare = exemplare.filter((e) => !geloescht.includes(e.id));
		for (const id of geloescht) gewaehlteExemplare.delete(id);
		if (geloescht.length > 0 && titel?.id) ladeAlles(titel.id);
	}
</script>

{#if exemplare.length === 0}
	<SuchZustand
		symbol="menu_book"
		titel="Keine Exemplare"
		hinweis="„Titel bearbeiten“ trägt den Bestand ein"
	/>
{:else}
	<!-- scanSchutz: Schließt der Scan das Fenster einer Karte, steht der Fokus wieder auf ihrem Stift.
	     Das Enter des nächsten Scans öffnete es noch einmal, und der übernächste gäbe dem Exemplar die
	     Nummer eines anderen Buchs. Was ein Scan im Fenster tut, regelt das Fenster (ui/Dialog). -->
	<div
		class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4"
		{@attach mehrfachauswahl}
		{@attach scanSchutz(
			() => lehneScanAb('Der Scan zählt nicht: Erst am Exemplar den Barcode wählen, dann scannen'),
			() => !escapeIstBelegt()
		)}
	>
		{#each exemplare as ex (ex.id)}
			<ExemplarKarte
				{darfBearbeiten}
				{darfLoeschen}
				{ex}
				{alleVorgemerkt}
				gewaehlt={gewaehlteExemplare.has(ex.id)}
				onToggleSelect={() => toggleSelect(ex.id)}
				loescht={loescht.has(ex.id)}
				onDelete={() => loescheExemplar(ex)}
				onEtikett={darfEtikett ? () => etikettDrucken(ex) : undefined}
				onAbholfach={(fuer) => insAbholfachLegen(ex, fuer)}
			/>
		{/each}
	</div>
{/if}

<ExemplarAuswahlLeiste
	{markiert}
	alleMarkiert={markiert.length === exemplare.length}
	{titel}
	{darfBearbeiten}
	{darfLoeschen}
	loeschtAlle={markierteLoeschen}
	onalle={alleAuswaehlen}
	onleeren={() => gewaehlteExemplare.clear()}
	onloeschen={loescheGewaehlte}
	onGeaendert={nachAenderung}
/>
