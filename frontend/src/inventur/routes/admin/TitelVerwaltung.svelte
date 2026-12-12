<!-- Titel-Verwaltung: lädt die Titelliste, öffnet die Maske und steuert die Unterkomponenten. -->
<script>
	import { onMount, untrack } from 'svelte';
	import { bestaetigen, verwerfenBestaetigen } from '../../../lib/stores/bestaetigung.svelte.js';
	import { schuetzeUngespeichertes } from '../../../lib/stores/verlassenSchutz.svelte.js';
	import Ladekreis from '../../../lib/components/ui/Ladekreis.svelte';
	import LadeFehler from '../../../lib/components/ui/LadeFehler.svelte';
	import { appState, melde } from '$lib/store.svelte.js';
	import { fehlertext } from '../../../lib/utils/fehlertext.js';
	import { beginntOben } from '../../../lib/actions/beginntOben.js';
	import Bestandstabelle from '$lib/components/admin/Bestandstabelle.svelte';
	import BuchFormular from '$lib/components/admin/BuchFormular.svelte';
	import AdminBuchAktionen from '$lib/components/admin/AdminBuchAktionen.svelte';
	import KlassensatzZuweisenDialog from '$lib/components/admin/KlassensatzZuweisenDialog.svelte';
	import { leeresBuchFormular } from '$lib/components/admin/buchFormularRegeln.js';
	import { holeExterneCover, retryExterneCover } from '$lib/admin_api.js';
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

	// Die Liste liest, wer den Katalog sehen darf (view_books). Was der Server nur mit einem weiteren
	// Recht annimmt, steht nur mit diesem Recht da.
	const darfBearbeiten = $derived(hatRecht(authStore.currentUser, 'edit_books'));
	const darfLoeschen = $derived(hatRecht(authStore.currentUser, 'delete_books'));

	// Laden und Ändern der Liste und wann sie lädt: titelListe.svelte.js.
	const liste = erstelleTitelListe();
	const aktualisiereBuecher = liste.lade;
	// Dieselbe Suche wie in „Suche & Filter": Beide Reiter finden zu einer Eingabe dasselbe.
	const treffer = $derived(buecherSuchen(liste.buecher, appState.searchQuery));
	let istBearbeitenModus = $state(false);
	let buchAktionen = $state();
	/** @type {string[]|null} Bücher-IDs, die gerade einer Klasse zugewiesen werden (Picker offen). */
	let klassenZuweisenIds = $state(null);

	let formular = $state(leeresBuchFormular());

	ladeNachWechsel(aktualisiereBuecher);
	onMount(aktualisiereBuecher);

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

	// Schließen-Symbol, Wechsel der Seite und Neuladen fragen, bevor sie Ungespeichertes der Maske
	// verwerfen (M3, Dialogs, „Dismissing"). „Speichern" schließt die Maske selbst
	// (AdminBuchAktionen) und kommt hier nicht vorbei.
	const ungespeichert = () =>
		istBearbeitenModus && hatUngespeichertes(formular, leeresBuchFormular());
	schuetzeUngespeichertes(ungespeichert);
	async function schliesseMaske() {
		if (ungespeichert() && !(await verwerfenBestaetigen())) return;
		istBearbeitenModus = false;
	}

	/** @param {any} buch */
	async function oeffneDetails(buch) {
		const meine = ++oeffnung;
		let geholt;
		try {
			geholt = await titelFuerMaske(buch);
		} catch {
			if (meine !== oeffnung) return;
			melde('Buch konnte nicht vollständig geladen werden, Bearbeiten abgebrochen', 'error');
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
		await aktualisiereBuecher();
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
			const ergebnis = await loescheTitelMitRueckfrage(ids);
			if (!ergebnis) return;
			liste.buecher = liste.buecher.filter((b) => !ergebnis.geloescht.includes(b.id));
			melde(meldungZumErgebnis(ergebnis), 'success');
		} catch (fehler) {
			melde(fehlertext(fehler), 'error');
		}
	}

	async function aktionExterneCoverRetry() {
		try {
			const externe = await holeExterneCover();
			if (!externe.length) {
				melde('Keine externen Cover mehr vorhanden', 'info');
				return;
			}
			if (
				!(await bestaetigen({
					titel: `${externe.length} Cover aus dem Netz herunterladen?`,
					aktion: 'Herunterladen'
				}))
			)
				return;

			const ids = externe.map((/** @type {any} */ b) => b.id);
			const ergebnis = await retryExterneCover(ids);
			await aktualisiereBuecher();
			melde(
				`Cover heruntergeladen: ${ergebnis.updated} gespeichert, ${ergebnis.skipped} übersprungen, ${ergebnis.failed} Fehler`,
				'info'
			);
		} catch (fehler) {
			melde(fehlertext(fehler), 'error');
		}
	}
</script>

<div use:beginntOben={istBearbeitenModus} class="relative min-h-[calc(100vh-8rem)]">
	{#if istBearbeitenModus}
		<BuchFormular
			bind:formular
			onClose={schliesseMaske}
			onSave={() => buchAktionen.speichereAenderungen()}
			onCoverUpload={(/** @type {any} */ ereignis) => buchAktionen.ladeCoverHoch(ereignis)}
			onCoverNeuHolen={() => buchAktionen.holeCoverNeu()}
			onAssignClass={() => (klassenZuweisenIds = formular.id ? [formular.id] : [])}
			onDelete={darfLoeschen ? () => buchAktionen.titelLoeschen() : undefined}
			onZusammengefuehrt={darfLoeschen ? nachZusammenfuehren : undefined}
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
			onOpenDetail={darfBearbeiten ? oeffneDetails : zurAkte}
			onCreateNew={darfBearbeiten ? neuesBuchErstellen : undefined}
			onDelete={darfLoeschen ? aktionBuecherLoeschen : undefined}
			onAssignClass={darfBearbeiten ? (ids) => (klassenZuweisenIds = ids) : undefined}
			onRetryCovers={darfBearbeiten ? aktionExterneCoverRetry : undefined}
		/>
	{/if}

	<AdminBuchAktionen
		bind:this={buchAktionen}
		bind:titelListe={liste.buecher}
		bind:istBearbeitung={istBearbeitenModus}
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
