<!-- @component Das Staging-Fenster der Bestellsuche: Ein Treffer wird geprüft, bevor er in
     den Warenkorb kommt; Signatur, Menge, Barcodes und die Frage „Lernmittel?".

     Warum die Frage hier steht: Ein über die DNB neu angelegter Titel trägt von sich aus kein
     Lernmittel-Kennzeichen, und ein neues Schulbuch wäre damit ein Bücherei-Titel: falsche
     Frist, falscher Katalog, unsichtbar im Bestellbedarf, und im falschen Topf der
     Bestellung. Das Fenster ist der Moment, in dem jemand den Titel ohnehin ansieht.

     Eigene Datei, seit BestellSuche mit dem Fenster über der 200-Zeilen-Marke lag. -->
<script>
	import { apiPut } from '../../apiFetch.js';
	import { ladeSignaturen, signaturMitKuerzel } from '../../utils/signaturen.js';
	import TrefferPruefungSchlagworte from './TrefferPruefungSchlagworte.svelte';
	import { snackbars } from '../../stores/snackbars.svelte.js';
	import { fehlertext } from '../../utils/fehlertext.js';
	import { bestellStore } from '../../stores/bestellStore.svelte.js';
	import Button from '../ui/Button.svelte';
	import Kaestchen from '../ui/Kaestchen.svelte';
	import Feld from '../ui/Feld.svelte';
	import VorschlagFeld from '../ui/VorschlagFeld.svelte';
	import SignaturCoverVorschau from '../signaturen/SignaturCoverVorschau.svelte';
	import BuchCover from '../ui/BuchCover.svelte';
	import { untrack } from 'svelte';

	/**
	 * @type {{ treffer: any, onDone: () => void }}
	 * book — der Treffer (lokal oder eben über /aus-isbn angelegt); onDone schließt das
	 * Fenster, ob übernommen oder abgebrochen.
	 */
	let { treffer, onDone } = $props();

	// Bewusst der ANFANGSWERT des Treffers (untrack): Das Fenster ist ein Formular über
	// einem Treffer, BestellSuche hängt es je Treffer neu ein ({#key}). Folgte es dem Prop
	// weiter, überschriebe ein Nachladen die Eingabe.
	let menge = $state(1);
	let generateBarcodes = $state(true);
	let signatur = $state(untrack(() => treffer.signatur ?? ''));
	let istLernmittel = $state(untrack(() => Boolean(treffer.ist_lernmittel)));
	// Vergleichswerte, um beim Bestätigen zu erkennen, ob tatsächlich bearbeitet wurde —
	// unverändert übernommen wird nie ein zusätzlicher Request ausgelöst (weder für einen
	// unangetasteten Vorschlag noch für eine bereits vorhandene Angabe).
	const signaturBeiStart = untrack(() => treffer.signatur ?? '');

	// Die Signaturen der Schülerbücherei sind die Altsoftware-Codes am Regal. Sie kommen aus
	// dem Bestand (GET /api/signaturen), nicht aus der DNB-Kategorie: Die schlüge „BIB
	// Jugendbuch" vor, ein Wort, das in keinem Regal steht.
	/** @type {{ signatur: string, titel: number }[]} */
	let vorhandene = $state([]);
	$effect(() => {
		let abgebrochen = false;
		ladeSignaturen().then((liste) => {
			if (!abgebrochen) vorhandene = liste;
		});
		return () => {
			abgebrochen = true;
		};
	});
	/** @type {{ speichereWennGeaendert: () => Promise<void> } | undefined} */
	let schlagwortTeil = $state();
	const lernmittelBeiStart = untrack(() => Boolean(treffer.ist_lernmittel));
	let laeuft = $state(false);

	// Gesperrt, bis der Titel im Warenkorb liegt: Ein zweiter Klick, während Signatur oder
	// Kennzeichen noch gespeichert wurden, legte ihn ein zweites Mal hinein.
	async function uebernehmen() {
		if (laeuft) return;
		laeuft = true;
		const neueSignatur = signatur.trim();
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
		await schlagwortTeil?.speichereWennGeaendert();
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
		// Der Warenkorb bekommt den GEPRÜFTEN Stand, nicht den Treffer: Daraus wird der
		// Vorschlag für den Topf der Bestellung.
		bestellStore.addToCart(
			{ ...treffer, signatur: neueSignatur, ist_lernmittel: istLernmittel },
			menge,
			generateBarcodes
		);
		onDone();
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
		<VorschlagFeld
			id="stagedSignaturInput"
			bind:value={signatur}
			vorschlaege={vorhandene.map((s) => ({ wert: s.signatur, zusatz: `${s.titel} Titel` }))}
			onwaehlen={(wert) => (signatur = signaturMitKuerzel(wert, treffer.autor, treffer.titel))}
			placeholder="Regaladresse wählen"
			feld="font-medium"
		>
			{#snippet vorschau(/** @type {string} */ wert)}
				<SignaturCoverVorschau signatur={wert} />
			{/snippet}
		</VorschlagFeld>
	</div>

	<TrefferPruefungSchlagworte
		bind:this={schlagwortTeil}
		titelId={treffer.id}
		angebote={treffer.schlagwort_vorschlaege ?? []}
		angeboteNeu={treffer.schlagwort_vorschlaege_neu ?? []}
		isbn={treffer.isbn}
		mitDnbKnopf={!treffer.dnb_vorschlag_da}
	/>

	<!-- Die Antwort entscheidet über den Topf: Lernmittel bestellt das Land (Lernmittel-
	     freiheit), alles andere die Schülerbücherei aus Mitteln des Schulträgers. -->
	<Kaestchen bind:checked={istLernmittel} etikett="Schulbuch der Lernmittelfreiheit" />

	<div class="flex items-center justify-between gap-3">
		<div class="flex items-center gap-2">
			<label for="stagedMengeInput" class="text-sm font-medium text-on-surface-variant">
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
		<Kaestchen bind:checked={generateBarcodes} etikett="Barcodes generieren" />
	</div>

	<div class="flex items-center gap-2">
		<Button variant="ghost" onclick={onDone}>Abbrechen</Button>
		<Button onclick={uebernehmen} disabled={laeuft} class="flex-1">In den Warenkorb</Button>
	</div>
</div>
