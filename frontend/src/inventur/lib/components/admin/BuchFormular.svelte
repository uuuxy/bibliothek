<script>
	import { fade } from 'svelte/transition';
	import { emphasizedDecelerate } from '../../../../lib/utils/bewegung.js';
	import BuchCoverUpload from './BuchCoverUpload.svelte';
	import BuchEingabefelder from './BuchEingabefelder.svelte';
	import BuchExemplareListe from './BuchExemplareListe.svelte';
	import TitelZusammenfuehren from './TitelZusammenfuehren.svelte';
	import TitelZusammenfuehrenDialog from './TitelZusammenfuehrenDialog.svelte';
	import { leeresPflichtfeld, setzeArt } from './buchFormularRegeln.js';
	import Button from '../../../../lib/components/ui/Button.svelte';
	import { erzeugeDialogAnfrage } from '../../../../lib/components/ui/dialogAnfrage.svelte.js';
	import { erzeugeDnbSchlagwortVorschlag } from '../../../../lib/utils/dnbSchlagwortVorschlag.svelte.js';
	import { erzeugeIsbnAbfrage } from './isbnAbfrage.svelte.js';
	import { enterSpeichert } from '../../../../lib/utils/scanErkennung.js';
	import { scanSchutz } from '../../../../lib/utils/scanSchutz.js';
	import { escapeIstBelegt } from '../../../../lib/components/ui/escapeSchliesst.js';
	import { etikettenStore } from '../../../../lib/stores/etiketten.svelte.js';
	import { uiStore } from '../../../../lib/stores/uiStore.svelte.js';
	import { darfVerwerfen } from '../../../../lib/stores/verlassenSchutz.svelte.js';
	import { authStore } from '../../../../lib/stores/authStore.svelte.js';
	import { hatRecht } from '../../../../lib/menue.js';
	import { rechteDesReiters } from '../../../../lib/components/etiketten/druckCenterReiter.js';
	import Icon from '../../../../lib/components/ui/Icon.svelte';
	import TitelLoeschen from '../../../../lib/components/buchakte/TitelLoeschen.svelte';

	/** onAssignClass, onDelete und onZusammengefuehrt kommen nur mit dem Recht ihrer Tür
	 * (TitelVerwaltung) — ohne Recht gibt es die Knöpfe nicht. */
	let {
		formular = $bindable(),
		onClose,
		onSave,
		onCoverUpload,
		onCoverNeuHolen,
		onAssignClass = undefined,
		onDelete = undefined,
		onZusammengefuehrt = undefined
	} = $props();

	/** Die Kamera der Maske; das Kamerasymbol im ISBN-Feld schaltet sie ein. */
	let wirdGescannt = $state(false);
	const scanHaeltAn = () => !escapeIstBelegt() && document.activeElement?.id !== 'buch-isbn';

	// Der Schlagwort-Vorschlag der DNB: Die ISBN-Abfrage holt ihn nach einem Treffer dazu; bei
	// einem Titel ohne Schlagworte kommt er von selbst, sonst holt ihn der Knopf darunter.
	const dnbVorschlag = erzeugeDnbSchlagwortVorschlag();
	// Jedes Öffnen baut die Maske neu auf: nochOffen() ist falsch, sobald diese hier zu ist.
	const { nochOffen } = erzeugeDialogAnfrage(() => true).beginne();
	const abfrage = erzeugeIsbnAbfrage(
		() => (nochOffen() ? formular : null),
		() => dnbVorschlag
	);

	// Die Etiketten des Titels entstehen im Druck-Center wie die eines Exemplars in der Buchakte.
	// Wer den Reiter „Buch-Etiketten" nicht öffnen darf, landete auf einem anderen.
	const darfEtiketten = $derived(
		rechteDesReiters('labels').every((recht) => hatRecht(authStore.currentUser, recht))
	);

	/** Öffnet das Druck-Center mit diesem Titel; seine Exemplare sind dort angehakt. Erst fragt der
	 * Verlassen-Schutz nach Ungespeichertem: Wer bleibt, findet das Druck-Center, wie es war. */
	async function etikettenDrucken() {
		if (!(await darfVerwerfen())) return;
		etikettenStore.leereDruckauftrag();
		etikettenStore.waehleTitel({ id: formular.id, titel: formular.title, autor: formular.author });
		uiStore.requestedDruckCenterTab = 'labels';
		uiStore.activeTab = 'druck-center';
	}

	let zusammenfuehrenOffen = $state(false);

	// Ein Pflichtfeld zeigt seinen Fehler erst, wenn ein Klick auf „Speichern" es leer vorgefunden
	// hat. Der Knopf bleibt bedienbar: Der Klick führt zum Feld, das den Grund nennt.
	let verlangt = $state(false);

	/** Die Mitte des Fensters, weil der Kopf der Maske oben stehen bleibt. @param {string} id */
	function fuehreZu(id) {
		const feld = document.getElementById(id);
		feld?.scrollIntoView({ block: 'center', inline: 'nearest' });
		feld?.focus({ preventScroll: true });
	}

	// Ein Klick auf „Speichern" verlässt das ISBN-Feld und stößt dessen Abfrage an. Gespeichert wird
	// erst mit ihren Angaben: Der Server trägt nichts nach. Die Art gilt, wie sie beim Klick dasteht;
	// „Lernmittel", danach vorgewählt, bleibt in der Maske, solange nicht gespeichert ist. Fragt die
	// Abfrage nach einem vorhandenen Titel oder schließt jemand die Maske, gilt der Klick nicht mehr.
	async function speichern() {
		const vorher = abfrage.artVorgewaehlt;
		if ((await abfrage.ruht()) || !nochOffen()) return;
		const zuSpaet = abfrage.artVorgewaehlt && !vorher;
		verlangt = true;
		const leer = leeresPflichtfeld(zuSpaet ? { ...formular, istLernmittel: false } : formular);
		if (leer) return fuehreZu(leer);
		const maske = formular;
		if (zuSpaet) setzeArt(maske, false);
		await onSave();
		if (zuSpaet && nochOffen()) setzeArt(maske, true);
	}
</script>

<!-- Enter speichert wie „Speichern", außer im ISBN-Feld und im Feld der Schlagworte (enterSpeichert).
     Einen Scan nehmen ISBN und Hinweis an, ein Fenster darüber regelt seine selbst (scanSchutz). Die Maske
     geht ohne Ausblenden: Solange es liefe, stünde sie über der Liste, und die läge um ihre Höhe daneben. -->
<div
	class="flex flex-col w-full my-4"
	in:fade={{ duration: 400, easing: emphasizedDecelerate }}
	{@attach enterSpeichert(speichern)}
	{@attach scanSchutz(undefined, scanHaeltAn)}
>
	<!-- Der Kopf ist das einzige stehende Band der Maske: Schließen, Überschrift und die eine Aktion
	     für die ganze Seite. Alles Weitere steht rechts, damit die Höhe den Feldern bleibt.
	     „Speichern" steht am rechten Rand (Material 3, Dialogs: „Buttons are aligned to the trailing
	     edge of the dialog"), die Meldungen unten. Im schmalen Fenster steht die Überschrift darunter. -->
	<div
		class="h-14 px-4 border-b border-outline-variant flex items-center gap-2 bg-surface-container-lowest sticky top-0 z-10 max-sm:h-auto max-sm:flex-wrap max-sm:py-2"
	>
		<!-- M3 Icon button, Standard: Symbol in on-surface-variant, die Rückmeldung beim
		     Zeigen kommt aus dem State-Layer aller Knöpfe (komponenten.css). -->
		<button
			onclick={onClose}
			class="icon-btn p-2 text-on-surface-variant"
			aria-label="Schließen"
			data-tip="Schließen"
		>
			<Icon name="close" groesse={24} />
		</button>
		<h2 class="min-w-0 truncate text-xl text-on-surface max-sm:order-last max-sm:basis-full">
			{formular.id ? 'Titel bearbeiten' : 'Titel anlegen'}
		</h2>
		<Button onclick={speichern} class="ml-auto shrink-0 px-5">Speichern</Button>
	</div>

	<!-- Zwei Spalten wie eine Play-Store-Detailseite: Felder und Exemplare links, Cover und die
	     Aktionen zum Titel rechts und beim Scrollen stehend. Die Spalte steht im Quelltext vor
	     den Exemplaren: In einem schmalen Fenster folgt sie so auf die Felder und nicht erst
	     auf das letzte Exemplar. -->
	<!-- Ein anderer Titel in derselben Maske (nach dem Zusammenführen) baut den Inhalt neu auf:
	     Felder, Auflagen und Exemplare laden beim Aufbau. -->
	{#key formular}
		<div class="flex-1 p-6 max-sm:px-4 lg:grid lg:grid-cols-[minmax(0,1fr)_16rem] lg:gap-x-6">
			<!-- Die Felder enden an der Breite der Masken (max-w-maske): In einem breiten Fenster
		     laufen Textfelder sonst über die ganze Spalte. Die Exemplare darunter nutzen die Breite. -->
			<div class="max-w-maske space-y-8 lg:col-start-1">
				<BuchEingabefelder bind:formular bind:wirdGescannt {dnbVorschlag} {abfrage} {verlangt} />
			</div>
			<aside
				class="mx-auto mt-8 w-full max-w-64 lg:col-start-2 lg:row-span-2 lg:row-start-1 lg:mt-0 lg:sticky lg:top-20 lg:self-start"
			>
				<BuchCoverUpload bind:formular {onCoverUpload} {onCoverNeuHolen} />
				{#if formular.id}
					<div class="mt-4 flex flex-col gap-2 border-t border-outline-variant pt-4">
						{#if darfEtiketten}
							<Button
								variant="secondary"
								onclick={etikettenDrucken}
								class="w-full sm:w-auto"
								data-tip="Etiketten dieses Titels im Druck-Center drucken"
							>
								<Icon name="print" />
								Etiketten drucken
							</Button>
						{/if}
						{#if onAssignClass}
							<Button
								variant="secondary"
								onclick={() => onAssignClass([formular.id])}
								class="w-full sm:w-auto"
								data-tip="Diesen Titel dem Klassensatz einer Schulklasse hinzufügen"
							>
								<Icon name="menu_book" />
								Zum Klassensatz hinzufügen
							</Button>
						{/if}
						{#if onZusammengefuehrt}
							<TitelZusammenfuehren bind:offen={zusammenfuehrenOffen} />
						{/if}
						{#if onDelete}
							<!-- Der Server verweigert das Löschen bei verliehenen Exemplaren. -->
							<TitelLoeschen
								{onDelete}
								class="w-full"
								tip="Diesen Titel mit allen Exemplaren löschen"
							/>
						{/if}
					</div>
				{/if}
			</aside>
			<!-- Auch am neuen Titel: Unter „Exemplare" steht die Zahl, mit der er angelegt wird. -->
			<div class="lg:col-start-1">
				<BuchExemplareListe bind:formular />
			</div>
		</div>
	{/key}
	{#if onZusammengefuehrt}
		<TitelZusammenfuehrenDialog
			bind:open={zusammenfuehrenOffen}
			titel={formular}
			{onZusammengefuehrt}
		/>
	{/if}
</div>
