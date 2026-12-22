<!-- @component Das Staging-Fenster der Bestellsuche: Ein Treffer wird geprüft, bevor er in
     den Warenkorb kommt; Signatur, Schlagworte, Art des Buchs und Menge.

     Warum die Art hier steht: Ein über die DNB neu angelegter Titel trägt von sich aus kein
     Lernmittel-Kennzeichen, und ein neues Schulbuch wäre damit ein Bücherei-Titel: falsche
     Frist, falscher Katalog, unsichtbar im Bestellbedarf, und im falschen Topf der
     Bestellung. Führt die DNB ein Buch als Schulbuch, das noch nie bestellt war, ist
     „Lernmittel“ vorgewählt (lernmittel_vorschlag vom Server); am Titel steht es erst mit
     „In den Warenkorb“.

     Eigene Datei, seit BestellSuche mit dem Fenster über der 200-Zeilen-Marke lag. -->
<script>
	import { apiPut } from '../../apiFetch.js';
	import TrefferPruefungSchlagworte from './TrefferPruefungSchlagworte.svelte';
	import { snackbars } from '../../stores/snackbars.svelte.js';
	import { fehlertext } from '../../utils/fehlertext.js';
	import { bestellStore } from '../../stores/bestellStore.svelte.js';
	import Button from '../ui/Button.svelte';
	import Feld from '../ui/Feld.svelte';
	import Segmente from '../ui/Segmente.svelte';
	import SignaturWahl from '../signaturen/SignaturWahl.svelte';
	import BuchCover from '../ui/BuchCover.svelte';
	import { untrack } from 'svelte';
	import { authStore } from '../../stores/authStore.svelte.js';
	import { hatRecht } from '../../menue.js';
	import { BUCH_ARTEN } from '../../utils/buchArt.js';
	import { erzeugeDialogAnfrage } from '../ui/dialogAnfrage.svelte.js';

	/**
	 * treffer — lokal oder eben über /aus-isbn angelegt; onDone schließt das Fenster, ob
	 * übernommen oder abgebrochen.
	 * @type {{ treffer: any, onDone: () => void }}
	 */
	let { treffer: gewaehlt, onDone } = $props();

	// Bewusst der Anfangswert: Das Fenster ist ein Formular über einem Treffer, BestellSuche hängt
	// es je Treffer neu ein ({#key}). Folgte es dem Prop weiter, überschriebe ein Nachladen die
	// Eingabe, und was nach dem Klick noch speichert, träfe den nächsten gewählten Titel.
	const treffer = untrack(() => gewaehlt);
	let menge = $state(1);
	let signatur = $state(treffer.signatur ?? '');
	let istLernmittel = $state(Boolean(treffer.ist_lernmittel || treffer.lernmittel_vorschlag));
	// Was am Titel steht: Gespeichert wird nur, was davon abweicht, und das tut auch ein
	// übernommener Vorschlag „Lernmittel“.
	const signaturBeiStart = treffer.signatur ?? '';

	/** @type {{ speichereWennGeaendert: () => Promise<void> } | undefined} */
	let schlagwortTeil = $state();
	// Die Schlagworte des Titels liest nur, wer den Medienkatalog sehen darf (beide GET hinter
	// view_books); ohne das Recht stünde das Feld mit zweimal 403 gesperrt da.
	const darfSchlagworte = $derived(hatRecht(authStore.currentUser, 'view_books'));
	const lernmittelBeiStart = Boolean(treffer.ist_lernmittel);
	let laeuft = $state(false);
	let abgebrochen = false;
	const anfrage = erzeugeDialogAnfrage(() => true);

	function brichAb() {
		abgebrochen = true;
		onDone();
	}

	// Gesperrt, bis der Titel im Warenkorb liegt: Ein zweiter Klick, während Signatur oder
	// Kennzeichen noch gespeichert wurden, legte ihn ein zweites Mal hinein.
	async function uebernehmen() {
		if (laeuft) return;
		laeuft = true;
		const { nochOffen } = anfrage.beginne();
		const neueSignatur = signatur.trim();
		// Vor dem ersten Warten: Wählt jemand den nächsten Titel, ist das Feld danach abgebaut.
		const schlagworteGespeichert = schlagwortTeil?.speichereWennGeaendert();
		if (neueSignatur !== signaturBeiStart) {
			try {
				await apiPut(`/api/buecher/titel/${treffer.id}/signatur`, { signatur: neueSignatur });
			} catch (e) {
				// Die Meldung von apiPut nennt den Grund; diese ersetzt sie und sagt dazu, was folgt.
				snackbars.addToast(
					`Signatur nicht gespeichert: ${fehlertext(e).replace(/\.$/, '')}. Der Titel wird trotzdem bestellt.`,
					'error'
				);
			}
		}
		await schlagworteGespeichert;
		if (istLernmittel !== lernmittelBeiStart) {
			try {
				await apiPut(`/api/buecher/titel/${treffer.id}/lernmittel`, {
					ist_lernmittel: istLernmittel
				});
			} catch (e) {
				snackbars.addToast(
					`Lernmittel-Kennzeichen nicht gespeichert: ${fehlertext(e).replace(/\.$/, '')}. Der Titel wird trotzdem bestellt.`,
					'error'
				);
			}
		}
		if (abgebrochen) return;
		// Der Warenkorb bekommt den GEPRÜFTEN Stand, nicht den Treffer: Daraus wird der
		// Vorschlag für den Topf der Bestellung.
		bestellStore.addToCart(
			{ ...treffer, signatur: neueSignatur, ist_lernmittel: istLernmittel },
			menge
		);
		if (nochOffen()) onDone();
	}
</script>

<!-- Eine umrandete Karte auf der Fläche der Seite (M3 Cards, Specs, Outlined card: „Surface"
     mit „Outline variant"). Ohne Flächenton: Den trägt in M3 die gefüllte Karte, und die hat
     keinen Rahmen. -->
<div class="mt-3 p-4 rounded-xl border border-outline-variant space-y-3.5 animate-fade-in">
	<div class="flex items-center gap-3 min-w-0">
		<BuchCover
			coverUrl={treffer.cover_url}
			isbn={treffer.isbn}
			titel={treffer.titel}
			klasse="shrink-0"
			dekorativ
		/>
		<div class="min-w-0">
			<div class="text-on-surface text-body-medium-emphasized truncate">{treffer.titel}</div>
			<div class="text-xs text-on-surface-variant truncate">{treffer.autor}</div>
		</div>
	</div>

	<div class="space-y-1">
		<label for="stagedSignaturInput" class="text-sm font-medium text-on-surface-variant">
			Signatur
			{#if !signaturBeiStart}
				<!-- primary: M3 „High-emphasis … texts … against surface". Eine Warnfarbe gibt es
				     in den Rollen nicht. -->
				<span class="text-primary font-normal">bitte eintragen</span>
			{/if}
		</label>
		<SignaturWahl
			id="stagedSignaturInput"
			bind:value={signatur}
			autor={treffer.autor}
			titel={treffer.titel}
			placeholder="Signatur suchen"
			feld="font-medium"
		/>
	</div>

	{#if darfSchlagworte}
		<TrefferPruefungSchlagworte
			bind:this={schlagwortTeil}
			titelId={treffer.id}
			angebote={treffer.schlagwort_vorschlaege ?? []}
			angeboteNeu={treffer.schlagwort_vorschlaege_neu ?? []}
			isbn={treffer.isbn}
			mitDnbKnopf={!treffer.dnb_vorschlag_da}
		/>
	{/if}

	<!-- Eine Zeile, die auf schmalen Bildschirmen umbricht: Der Warenkorb darunter steht höher, und
	     die Knöpfe sind so breit wie ihr Text (M3 Buttons: „constrain button width or place
	     buttons beside other elements“). -->
	<div class="flex flex-wrap items-end gap-x-6 gap-y-3">
		<!-- Die Art entscheidet über den Topf: Lernmittel bestellt das Land (Lernmittel-
		     freiheit), alles andere die Schülerbücherei aus Mitteln des Schulträgers. -->
		<div class="space-y-1">
			<span class="block text-sm font-medium text-on-surface-variant">Art des Buchs</span>
			<Segmente
				etikett="Art des Buchs"
				optionen={BUCH_ARTEN}
				wert={istLernmittel ? 'lernmittel' : 'bibliothek'}
				onwahl={(art) => (istLernmittel = art === 'lernmittel')}
			/>
		</div>
		<div class="space-y-1">
			<label for="stagedMengeInput" class="block text-sm font-medium text-on-surface-variant">
				Menge
			</label>
			<Feld
				id="stagedMengeInput"
				type="number"
				min="1"
				bind:value={menge}
				feld="w-16 text-center"
			/>
		</div>
		<div class="ml-auto flex items-center gap-2">
			<Button variant="ghost" onclick={brichAb}>Abbrechen</Button>
			<Button onclick={uebernehmen} disabled={laeuft}>In den Warenkorb</Button>
		</div>
	</div>
</div>
