<!-- Titel-Verwaltung: lädt die Titelliste, öffnet die Maske und steuert die Unterkomponenten. -->
<script>
	import { onDestroy, onMount, untrack } from 'svelte';
	import { verwerfenBestaetigen } from '../../../lib/stores/bestaetigung.svelte.js';
	import { schuetzeUngespeichertes } from '../../../lib/stores/verlassenSchutz.svelte.js';
	import Ladekreis from '../../../lib/components/ui/Ladekreis.svelte';
	import LadeFehler from '../../../lib/components/ui/LadeFehler.svelte';
	import { appState, kehreZurueckAusMaske, melde } from '$lib/store.svelte.js';
	import { fehlertext } from '../../../lib/utils/fehlertext.js';
	import { rollstandBehalten } from '../../../lib/components/ui/rollstandBehalten.svelte.js';
	import Bestandstabelle from '$lib/components/admin/Bestandstabelle.svelte';
	import BuchFormular from '$lib/components/admin/BuchFormular.svelte';
	import AdminBuchAktionen from '$lib/components/admin/AdminBuchAktionen.svelte';
	import KlassensatzZuweisenDialog from '$lib/components/admin/KlassensatzZuweisenDialog.svelte';
	import { leeresBuchFormular } from '$lib/components/admin/buchFormularRegeln.js';
	import { ladeCoverHerunter } from '$lib/coverHerunterladen.js';
	import {
		loescheTitelMitRueckfrage,
		meldungZumErgebnis
	} from '../../../lib/components/buchakte/titelLoeschen.js';
	import { hatUngespeichertes, titelFuerMaske } from '$lib/buch_speichern.js';
	import { erstelleTitelListe, ladeNachWechsel } from '$lib/titelListe.svelte.js';
	import { buecherSuchen } from '$lib/titelsuche.js';
	import { hatRecht } from '../../../lib/menue.js';
	import { authStore } from '../../../lib/stores/authStore.svelte.js';
	import { uiStore } from '../../../lib/stores/uiStore.svelte.js';

	// Die Liste liest view_books; eine Aktion steht nur mit dem Recht da, das ihre Tür verlangt.
	/** @param {string} recht */
	const darf = (recht) => hatRecht(authStore.currentUser, recht);
	/** @param {string[]} ids */
	const zuweisen = (ids) => (klassenZuweisenIds = ids);

	// Laden und Ändern der Liste und wann sie lädt: titelListe.svelte.js.
	const liste = erstelleTitelListe();
	// Dieselbe Suche wie in „Suche & Filter": Beide Reiter finden zu einer Eingabe dasselbe.
	const treffer = $derived(buecherSuchen(liste.buecher, appState.searchQuery));
	let istBearbeitenModus = $state(false);
	let buchAktionen = $state();
	/** @type {string[]|null} Bücher-IDs, die gerade einer Klasse zugewiesen werden (Picker offen). */
	let klassenZuweisenIds = $state(null);
	let formular = $state(leeresBuchFormular());
	rollstandBehalten(() => istBearbeitenModus);

	ladeNachWechsel(liste.lade);
	onMount(liste.lade);

	// Ein Titel, mit dem jemand zum Bearbeiten kommt, wird sofort geholt: Die Maske braucht
	// nur ihn, nicht die Liste. Solange er unterwegs ist, steht die Tabelle nicht da.
	let titelKommt = $state(false);
	$effect(() => {
		const ziel = appState.bookToEdit;
		if (!ziel) return;
		appState.bookToEdit = null;
		untrack(async () => {
			titelKommt = true;
			await oeffneDetails(ziel);
			titelKommt = false;
		});
	});

	// Nur die jüngste Öffnung gilt: Die Antwort zu einem früher angeklickten Titel legte sich
	// sonst über die Maske des späteren, samt dem dort Getippten.
	let oeffnung = 0;

	function neuesBuchErstellen() {
		oeffnung++;
		formular = leeresBuchFormular();
		istBearbeitenModus = true;
	}

	// Schließen-Symbol, Wechsel der Seite und Neuladen fragen, bevor sie Ungespeichertes verwerfen
	// (M3, Dialogs, „Dismissing"). „Speichern" schließt die Maske selbst (AdminBuchAktionen).
	const ungespeichert = () =>
		istBearbeitenModus && hatUngespeichertes(formular, leeresBuchFormular());
	schuetzeUngespeichertes(ungespeichert);
	async function schliesseMaske() {
		if (ungespeichert() && !(await verwerfenBestaetigen())) return;
		setzeOffen(false);
	}

	// Geht die Maske zu, auch nach Speichern und Löschen, steht wieder da, woher sie aufging
	// (appState.maskeAus). Wer die Seite anders verlässt, über Menü, Reiter oder „Zurück“ des
	// Browsers, nimmt den Weg nicht mit.
	/** @param {boolean} offen */
	function setzeOffen(offen) {
		istBearbeitenModus = offen;
		if (!offen) kehreZurueckAusMaske();
	}
	onDestroy(() => (appState.maskeAus = null));

	/** @param {any} buch */
	async function oeffneDetails(buch) {
		const meine = ++oeffnung;
		let geholt;
		try {
			geholt = await titelFuerMaske(buch);
		} catch {
			if (meine !== oeffnung) return;
			melde('Buch konnte nicht vollständig geladen werden, Bearbeiten abgebrochen', 'error');
			if (!istBearbeitenModus) kehreZurueckAusMaske();
			return;
		}
		if (meine !== oeffnung) return;
		formular = geholt;
		istBearbeitenModus = true;
	}

	/**
	 * Nach dem Zusammenführen zeigt die Maske den Titel, der bleibt. Wer sie inzwischen geschlossen
	 * oder einen anderen geöffnet hat, bleibt dort (`von`: der Titel, aus dessen Maske es kam).
	 * @param {string} id @param {string} von
	 */
	async function nachZusammenfuehren(id, von) {
		if (istBearbeitenModus && formular.id === von) await oeffneDetails({ id });
		await liste.lade();
	}

	// Wer nicht ändern darf, bekommt den Titel zum Ansehen: die Akte, wie von „Suche & Filter“ aus.
	/** @param {any} buch */
	function zurAkte(buch) {
		appState.activeBookId = buch.id;
		uiStore.activeTab = 'book_detail';
	}

	/** @param {any} ids */
	async function aktionBuecherLoeschen(ids) {
		if (!ids.length) return;
		try {
			const name = liste.buecher.find((b) => b.id === ids[0])?.title;
			const ergebnis = await loescheTitelMitRueckfrage(ids, name);
			if (!ergebnis) return;
			liste.buecher = liste.buecher.filter((b) => !ergebnis.geloescht.includes(b.id));
			melde(meldungZumErgebnis(ergebnis), 'success');
		} catch (fehler) {
			melde(fehlertext(fehler), 'error');
		}
	}
</script>

<div class="relative min-h-[calc(100vh-8rem)]">
	{#if istBearbeitenModus}
		<BuchFormular
			bind:formular
			onClose={schliesseMaske}
			onSave={() => buchAktionen.speichereAenderungen()}
			onCoverUpload={(/** @type {any} */ ereignis) => buchAktionen.ladeCoverHoch(ereignis)}
			onCoverNeuHolen={() => buchAktionen.holeCoverNeu()}
			onAssignClass={darf('edit_class_sets') ? zuweisen : undefined}
			onDelete={darf('delete_books') ? () => buchAktionen.titelLoeschen() : undefined}
			onZusammengefuehrt={darf('merge_books') ? nachZusammenfuehren : undefined}
		/>
	{:else if titelKommt}
		<div class="flex justify-center py-32"><Ladekreis etikett="Titel lädt" size="lg" /></div>
	{:else if liste.ladefehler}
		<LadeFehler titel="Titel nicht geladen" text={liste.ladefehler} onerneut={liste.lade} />
	{:else}
		<Bestandstabelle
			titelListe={treffer}
			laedt={liste.wirdGeladen}
			sichtLaedt={liste.sichtLaedt}
			onOpenDetail={darf('edit_books') ? oeffneDetails : zurAkte}
			onCreateNew={darf('edit_books') ? neuesBuchErstellen : undefined}
			onDelete={darf('delete_books') ? aktionBuecherLoeschen : undefined}
			onAssignClass={darf('edit_class_sets') ? zuweisen : undefined}
			onRetryCovers={darf('edit_books') ? () => ladeCoverHerunter(liste.lade) : undefined}
		/>
	{/if}

	<AdminBuchAktionen
		bind:this={buchAktionen}
		bind:titelListe={liste.buecher}
		bind:istBearbeitung={() => istBearbeitenModus, setzeOffen}
		bind:formular
	/>

	{#if klassenZuweisenIds && klassenZuweisenIds.length > 0}
		<KlassensatzZuweisenDialog
			titelIds={klassenZuweisenIds}
			onClose={() => (klassenZuweisenIds = null)}
			onAssigned={() => (klassenZuweisenIds = null)}
		/>
	{/if}
</div>
