<!-- @component LeserAnlegenDialog — „Neuen Leser anlegen".

     Fragt zuerst nach der Art: An ihr hängt, welche Angaben Pflicht sind. Ein Schüler braucht
     Klasse und Geburtsdatum, denn der LUSD-Import erkennt ihn nur daran wieder; ein Kollege hat
     beides nicht und bekommt statt Stammdaten den Hinweis, dass hier kein Zugang entsteht.

     Die Regeln stehen doppelt: hier als verständliche Meldung vor dem Absenden, im
     Backend als Bedingung (pruefeLeserAngaben). Das Backend ist die Wahrheit; diese
     Seite erspart nur den Umweg über eine Fehlermeldung vom Server. -->
<script>
	import Dialog from '../ui/Dialog.svelte';
	import Pflichthinweis from '../ui/Pflichthinweis.svelte';
	import { tick } from 'svelte';
	import { apiClient, leseApiFehlerMitDaten } from '../../apiFetch.js';
	import Button from '../ui/Button.svelte';
	import SchuelerEingabeFelder from './SchuelerEingabeFelder.svelte';
	import LeserArtWahl from './LeserArtWahl.svelte';
	import KollegiumEingabeFelder from './KollegiumEingabeFelder.svelte';
	import { leserArtText, istKollegium, artMitKonto } from './leserArt.js';
	import { normalisiereScan } from '../../utils/scanEinordnen.js';
	import { erzeugeDialogAnfrage } from '../ui/dialogAnfrage.svelte.js';

	let { open = false, klassen = [], klassenFehler = '', onclose, onsuccess } = $props();

	let art = $state('schueler');
	let newVorname = $state('');
	let newNachname = $state('');
	let newKlasse = $state('');
	let newBarcode = $state('');
	let newGeburtsdatum = $state('');
	let newEmail = $state('');
	let speichert = $state(false);
	// Was fehlt, steht nach „Speichern“ an jedem Feld auf einmal, eine Ablehnung des Servers an
	// ihrem Feld, bis sich die Angabe ändert (M3 Dialogs: „Errors about the dialog fields should
	// always appear inline where they occur“, „Show all errors on the page at once“).
	let verlangt = $state(false);
	/** @type {{ feld: string, meldung: string, wert: string } | null} */
	let feldFehler = $state(null);
	/** @type {HTMLElement | undefined} */
	let felder = $state();

	const kollege = $derived(istKollegium({ art }));
	// Praktikum und Fachbereich bekommen keinen Zugang zu „Mein Portal" und deshalb keine
	// Schul-E-Mail, dieselbe Regel wie im Server (leserart.HatKonto).
	const mitKonto = $derived(artMitKonto(art));

	// Formular zurücksetzen, sobald der Dialog aufgeht — samt Art: Wer zuletzt eine
	// Lehrkraft angelegt hat, legt beim nächsten Mal nicht ungewollt die zweite an.
	$effect(() => {
		if (open) {
			art = 'schueler';
			newVorname = '';
			newNachname = '';
			newKlasse = '';
			newBarcode = '';
			newGeburtsdatum = '';
			newEmail = '';
			verlangt = false;
			feldFehler = null;
		}
	});

	// Die Felder, die man in diesem Dialog ausfüllen kann, unter den Schlüsseln der Anfrage; nur an
	// ihnen steht ein Satz des Servers, jeder andere kommt als eigener Dialog.
	/** @type {Record<string, string>} */
	const werte = $derived({
		vorname: newVorname,
		nachname: newNachname,
		...(kollege ? {} : { geburtsdatum: newGeburtsdatum, klasse: newKlasse }),
		...(mitKonto ? { email: newEmail } : {}),
		barcode_id: newBarcode
	});
	const meldungen = $derived.by(() => {
		const m = verlangt ? fehlendeAngaben() : /** @type {Record<string, string>} */ ({});
		const f = feldFehler;
		if (f && werte[f.feld] === f.wert) m[f.feld] ??= f.meldung;
		return m;
	});

	/** Die fehlenden Pflichtangaben je Feld, an die Art gepaart wie im Backend. @returns {Record<string, string>} */
	function fehlendeAngaben() {
		/** @type {Record<string, string>} */
		const fehlt = {};
		if (!newVorname.trim()) fehlt.vorname = 'Bitte einen Vornamen eintragen';
		if (!newNachname.trim()) fehlt.nachname = 'Bitte einen Nachnamen eintragen';
		if (kollege) {
			// Die Schuladresse ist bei einer Lehrkraft Pflicht, und zwar nicht als
			// Kontaktangabe: Aus ihr entsteht das Anmeldekonto, und weil sie eindeutig ist,
			// findet die spätere Selbstanmeldung über „Mein Portal" diesen Eintrag wieder
			// — statt einen zweiten anzulegen.
			if (mitKonto && !newEmail.trim())
				fehlt.email =
					'Die Schul-E-Mail-Adresse fehlt. Ohne sie steht die Person doppelt in der Leserdatei, sobald sie sich über „Mein Portal“ selbst anmeldet.';
			return fehlt;
		}
		if (!newGeburtsdatum.trim())
			fehlt.geburtsdatum =
				'Geburtsdatum fehlt. Ohne Geburtsdatum kann der LUSD-Import diesen Schüler später nicht wiedererkennen, er würde doppelt angelegt.';
		if (!newKlasse.trim()) fehlt.klasse = 'Bitte eine Klasse wählen';
		return fehlt;
	}

	async function fokusAufErstenFehler() {
		await tick();
		const erstes = felder?.querySelector('[aria-invalid="true"]');
		if (erstes instanceof HTMLElement) erstes.focus();
	}

	const anfrage = erzeugeDialogAnfrage(() => open);

	async function legeAn() {
		verlangt = true;
		feldFehler = null;
		if (Object.keys(fehlendeAngaben()).length) return fokusAufErstenFehler();

		const name = `${newVorname.trim()} ${newNachname.trim()}`;
		const artText = leserArtText(art);
		speichert = true;
		const gesendet = { ...werte };
		const lauf = anfrage.beginne();
		try {
			const res = await apiClient.post('/api/schueler', {
				art,
				vorname: newVorname.trim(),
				nachname: newNachname.trim(),
				klasse: kollege ? '' : newKlasse.trim(),
				barcode_id: normalisiereScan(newBarcode),
				geburtsdatum: kollege ? null : newGeburtsdatum.trim(),
				// Nur wo ein Zugang dazugehört: Ein Schüler, ein Praktikum und ein Fachbereich
				// bekommen kein Konto, und der Server weist eine Adresse dort ausdrücklich ab.
				email: mitKonto ? newEmail.trim() : ''
			});
			if (res.ok) {
				lauf.erfolg(`${name} ist angelegt`);
				onsuccess?.();
				// Nach „Abbrechen“ kann der Dialog schon für den nächsten Leser offen stehen.
				if (lauf.nochOffen()) onclose?.();
				return;
			}
			// Der Server erklärt den Doppeleintrag, seine Meldung nennt den Fall (Namensgleichheit beim
			// Kollegium, Name + Geburtsdatum beim Schüler): Ein fester Satz träfe nur eine der Arten.
			const { meldung, daten } = await leseApiFehlerMitDaten(
				res,
				res.status === 409 ? 'Diese Person gibt es bereits' : `Fehler beim Anlegen: ${artText}`
			);
			const feld = typeof daten?.feld === 'string' && daten.feld in gesendet ? daten.feld : '';
			if (!feld) return lauf.scheitert(meldung, 'Nicht angelegt', legeAn);
			lauf.fehler(meldung, () => {
				feldFehler = { feld, meldung, wert: gesendet[feld] };
				fokusAufErstenFehler();
			});
		} catch (err) {
			lauf.scheitert('Netzwerkfehler beim Anlegen', 'Nicht angelegt', legeAn);
			console.error(err);
		} finally {
			speichert = false;
		}
	}
</script>

<Dialog {open} onclose={() => onclose?.()} size="md">
	{#snippet header()}
		<h3 class="dialog-titel">Leser anlegen</h3>
	{/snippet}
	<div class="p-6 space-y-4">
		<Pflichthinweis />
		<LeserArtWahl bind:art disabled={speichert} />

		<div bind:this={felder} class="space-y-4">
			{#if kollege}
				<KollegiumEingabeFelder
					{art}
					bind:vorname={newVorname}
					bind:nachname={newNachname}
					bind:barcode={newBarcode}
					bind:email={newEmail}
					fehler={meldungen}
				/>
			{:else}
				<SchuelerEingabeFelder
					bind:vorname={newVorname}
					bind:nachname={newNachname}
					bind:geburtsdatum={newGeburtsdatum}
					bind:klasse={newKlasse}
					bind:barcode={newBarcode}
					{klassen}
					{klassenFehler}
					fehler={meldungen}
				/>
			{/if}
		</div>

		<div class="flex justify-end gap-2 pt-2">
			<Button variant="ghost" onclick={() => onclose?.()}>Abbrechen</Button>
			<Button onclick={legeAn} disabled={speichert}>
				{speichert ? 'Wird gespeichert …' : 'Speichern'}
			</Button>
		</div>
	</div>
</Dialog>
