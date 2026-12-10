<script>
	import { melde } from '../../../inventur/lib/store.svelte.js';
	import { frageGrundFuerExemplare, loescheExemplarMitGrund } from './exemplareLoeschen.js';
	import { authStore } from '../../stores/authStore.svelte.js';
	import { hatRecht } from '../../menue.js';
	import { rechteDesReiters } from '../etiketten/druckCenterReiter.js';
	import { druckWarteschlange } from '../../stores/druckWarteschlange.svelte.js';
	import { SvelteSet } from 'svelte/reactivity';
	import { fehlertext } from '../../utils/fehlertext.js';
	import ExemplarKarte from './ExemplarKarte.svelte';
	import { mehrfachauswahl } from '../../actions/mehrfachauswahl.js';
	import ExemplarEigentumDialog from './ExemplarEigentumDialog.svelte';
	import ExemplarStandortDialog from './ExemplarStandortDialog.svelte';
	import AuswahlLeiste from '../ui/AuswahlLeiste.svelte';
	import AbholfachDialog from '../ui/AbholfachDialog.svelte';
	import Button from '../ui/Button.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import SuchZustand from '../ui/SuchZustand.svelte';
	import Icon from '../ui/Icon.svelte';
	import { anzahlText } from '../../utils/format.js';

	/** @type {{ exemplare: any[], titel: any, ladeAlles: (id: string) => void }} */
	let { exemplare = $bindable([]), titel, ladeAlles } = $props();

	const gewaehlteExemplare = new SvelteSet();
	// Was nicht mehr dasteht, hier oder an einem anderen Platz gelöscht, ist nicht mehr markiert.
	const markiert = $derived(exemplare.map((e) => e.id).filter((id) => gewaehlteExemplare.has(id)));
	// Exemplare, deren Löschen läuft. Ein zweiter Auftrag vor der Antwort schickte ein zweites
	// DELETE, und nach dem Erfolg des ersten stand „Exemplar nicht gefunden oder schon ausgebucht".
	const loescht = new SvelteSet();
	const markierteLoeschen = $derived(markiert.every((id) => loescht.has(id)));
	// Barcode, Status, Standort, Eigentum: edit_books. Auswählen darf auch, wer nur löschen darf.
	const darfBearbeiten = $derived(hatRecht(authStore.currentUser, 'edit_books'));
	// Löschen hängt am Server an delete_books (routen_katalog.go) — die Leiste zeigt den Knopf
	// nur, wer ihn auch benutzen darf (UI entscheidet nach Recht).
	const darfLoeschen = $derived(hatRecht(authStore.currentUser, 'delete_books'));
	// Eigentum markierter Exemplare (4.24, Stufe 3): Dialog wie „Topf der Bestellung ändern".
	let eigentumOffen = $state(false);
	// Standort markierter Exemplare (5.53): derselbe Weg, eigener Dialog.
	let standortOffen = $state(false);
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

	/** @param {string} id */
	function toggleSelect(id) {
		if (gewaehlteExemplare.has(id)) gewaehlteExemplare.delete(id);
		else gewaehlteExemplare.add(id);
	}

	/** Wie Altsoftware „Exemplare: Alle" — ein Klassensatz hat 30 Bände und mehr. */
	function alleAuswaehlen() {
		for (const ex of exemplare) gewaehlteExemplare.add(ex.id);
	}

	let insAbholfach = $state(/** @type {any[]} */ ([]));

	/** Der Status hat das Abholfach berührt: Die Akte lädt neu, einen Wartenden nennt das Fenster. */
	function insAbholfachLegen(/** @type {any} */ ex, /** @type {string} */ fuer) {
		if (fuer) insAbholfach = [{ barcode_id: ex.barcode_id, titel: titel.title, abholfach: fuer }];
		if (titel?.id) ladeAlles(titel.id);
	}

	/** Nach dem Ändern von Eigentum oder Standort: neu laden (die Werte kommen vom Server) und Markierung weg. */
	async function nachAenderung() {
		gewaehlteExemplare.clear();
		if (titel?.id) await ladeAlles(titel.id);
	}

	/** Lag es im Abholfach, wartet die Vormerkung wieder: Dann lädt die Akte neu. @param {any} ex */
	async function loescheExemplar(ex) {
		if (loescht.has(ex.id)) return;
		const grund = await frageGrundFuerExemplare([ex.barcode_id]);
		if (!grund) return;
		loescht.add(ex.id);
		try {
			await loescheExemplarMitGrund(ex.id, grund);
			exemplare = exemplare.filter((e) => e.id !== ex.id);
			if (ex.im_abholfach && titel?.id) ladeAlles(titel.id);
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
		const grund = await frageGrundFuerExemplare(barcodes);
		if (!grund) return;
		for (const id of ids) loescht.add(id);

		const ergebnisse = await Promise.allSettled(
			ids.map(async (id) => {
				await loescheExemplarMitGrund(id, grund);
				return id;
			})
		);
		for (const id of ids) loescht.delete(id);

		// Was nicht gelöscht ist, bleibt markiert; die Meldung nennt den Grund des Servers.
		const gruende = [];
		for (const ergebnis of ergebnisse) {
			if (ergebnis.status === 'rejected') gruende.push(fehlertext(ergebnis.reason));
			else {
				exemplare = exemplare.filter((e) => e.id !== ergebnis.value);
				gewaehlteExemplare.delete(ergebnis.value);
			}
		}
		const geloescht = ergebnisse.length - gruende.length;
		if (geloescht > 0) {
			melde(`${anzahlText(geloescht, 'Exemplar', 'Exemplare')} erfolgreich gelöscht`, 'success');
			if (titel && titel.id) ladeAlles(titel.id);
		}
		if (gruende.length > 0) {
			const anzahl = `${gruende.length} von ${anzahlText(ergebnisse.length, 'Exemplar', 'Exemplaren')}`;
			melde(`${anzahl} nicht gelöscht: ${gruende[0]}`, 'error');
		}
	}
</script>

{#if exemplare.length === 0}
	<SuchZustand
		symbol="menu_book"
		titel="Keine Exemplare"
		hinweis="„Titel bearbeiten“ trägt den Bestand ein"
	/>
{:else}
	<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4" use:mehrfachauswahl>
		{#each exemplare as ex (ex.id)}
			<ExemplarKarte
				{darfBearbeiten}
				{darfLoeschen}
				{ex}
				gewaehlt={gewaehlteExemplare.has(ex.id)}
				onToggleSelect={() => toggleSelect(ex.id)}
				loescht={loescht.has(ex.id)}
				onDelete={() => loescheExemplar(ex)}
				onEtikett={darfEtikett ? () => etikettDrucken(ex) : undefined}
				onAbholfach={(fuer) => insAbholfachLegen(ex, fuer)}
			/>
		{/each}
	</div>
	<!-- M3 Selection/Toolbars: die gemeinsame schwebende Leiste unter der Liste, wie auf der
	     Pflegeseite der Schlagworte. -->
	{#if markiert.length > 0 && (darfBearbeiten || darfLoeschen)}
		<AuswahlLeiste
			satz="{markiert.length} ausgewählt"
			beschriftung="Aktionen für die ausgewählten Exemplare"
			onleeren={() => gewaehlteExemplare.clear()}
		>
			{#if markiert.length < exemplare.length}
				<Button variant="ghost" onclick={alleAuswaehlen}>Alle auswählen</Button>
			{/if}
			<!-- M3 Toolbars: „Avoid emphasizing more than one action at a time" — Gewicht trägt
			     „Löschen“ auf der roten Fläche; beide Änderungen öffnen erst einen Dialog und stehen
			     umrandet wie in der Auswahl der Bestandstabelle. Beide Türen verlangen edit_books. -->
			{#if darfBearbeiten}
				<Button variant="secondary" onclick={() => (standortOffen = true)}>Standort ändern</Button>
				<Button variant="secondary" onclick={() => (eigentumOffen = true)}>Eigentum ändern</Button>
			{/if}
			{#if darfLoeschen}
				<Button variant="danger" onclick={loescheGewaehlte} disabled={markierteLoeschen}>
					{#if markierteLoeschen}
						<Ladekreis size="sm" farbe="aktuell" />
					{:else}
						<Icon name="delete" />
					{/if}
					Löschen
				</Button>
			{/if}
		</AuswahlLeiste>
	{/if}
{/if}

<ExemplarEigentumDialog
	open={eigentumOffen}
	exemplarIds={markiert}
	onclose={() => (eigentumOffen = false)}
	onGeaendert={nachAenderung}
/>
<ExemplarStandortDialog
	open={standortOffen}
	exemplarIds={markiert}
	onclose={() => (standortOffen = false)}
	onGeaendert={nachAenderung}
/>
<AbholfachDialog exemplare={insAbholfach} onverstanden={() => (insAbholfach = [])} />
