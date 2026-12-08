<!-- @component Konten — die Benutzerkonten: Liste, Anlegen, Bearbeiten, Löschen.

     Was eine Rolle darf, steht im Reiter daneben (BenutzerUndRechte), nicht hier. -->
<script>
	import Icon from '../ui/Icon.svelte';
	import { onMount } from 'svelte';
	import KontenTabelle from './KontenTabelle.svelte';
	import Zugangsanfragen from './Zugangsanfragen.svelte';
	import KontoBearbeitenDialog from './KontoBearbeitenDialog.svelte';
	import KontoLoeschenDialog from './KontoLoeschenDialog.svelte';
	import { apiFetch, leseApiFehler } from '../../apiFetch.js';
	import { leeresBenutzerFormular, benutzerFormularAus } from './benutzerFormular.js';
	import { sendeKonto, meldungNachSpeichern, meldungZumKonto } from './kontoSpeichern.js';
	import { meldungNachLoeschung } from './kontoLoeschung.js';
	import { snackbars } from '../../stores/snackbars.svelte.js';
	import { nichtGespeichert } from '../../stores/bestaetigung.svelte.js';
	import Button from '../ui/Button.svelte';
	import Suchpille from '../ui/Suchpille.svelte';
	import { fehlertext } from '../../utils/fehlertext.js';

	/** @type {any[]} */
	let konten = $state.raw([]);
	let laedt = $state(true);
	let suchtext = $state('');

	/** @type {string | null} */
	let fehler = $state(null);
	let ladefehler = $state('');

	let formularOffen = $state(false);
	// Aufbau, Übernahme und Nutzlast des Formulars: benutzerFormular.js. Ein Formular mit Kennung
	// zeigt ein bestehendes Konto.
	/** @type {any} */
	let formular = $state(leeresBenutzerFormular());
	const istAenderung = $derived(!!formular.id);
	let speichert = $state(false);
	/** @type {{ feld: string, meldung: string, wert: any } | null} */
	let feldFehler = $state(null);

	let loeschfrageOffen = $state(false);
	/** @type {any} */
	let zuLoeschen = $state(null);
	let loescht = $state(false);

	async function ladeKonten({ grund = /** @type {string | null} */ (null) } = {}) {
		laedt = true;
		fehler = grund;
		ladefehler = '';
		try {
			const res = await apiFetch('/api/benutzer');
			// Auch ein 403 mit der Meldung des Servers: Die Liste hängt am Recht „Benutzer & Rechte
			// verwalten", nicht an der Rolle Administrator.
			if (!res.ok) throw new Error(await leseApiFehler(res));
			konten = await res.json();
		} catch (err) {
			// Steht eine Liste von vorhin, bleibt sie, und der Grund steht im Band über ihr; sonst steht er
			// an der Stelle der Liste.
			if (konten.length) fehler = fehlertext(err);
			else ladefehler = fehlertext(err);
		} finally {
			laedt = false;
		}
	}

	// Die Antwort gehört zum Formular, aus dem gesendet wurde (aus). Ist es inzwischen zu oder zeigt
	// es ein anderes Konto, schließt sie nichts und setzt keinen Satz an dessen Felder: Eine
	// abgelehnte Angabe steht dann wie beim Löschen auf der Seite, sonst gilt „Nicht gespeichert“,
	// und „Erneut versuchen“ schickt, was gesendet war.
	/** @param {SubmitEvent} e @param {any} [aus] @param {any} [gesendet] */
	async function speichereKonto(e, aus = formular, gesendet = $state.snapshot(formular)) {
		e.preventDefault();
		speichert = true;
		feldFehler = null;
		const ergebnis = await sendeKonto(gesendet, !!gesendet.id);
		speichert = false;
		const offen = formularOffen && formular === aus;
		if (ergebnis.ok) {
			if (offen) formularOffen = false;
			snackbars.addToast(meldungNachSpeichern(gesendet), 'success');
			ladeKonten();
		} else if (offen && ergebnis.feld && document.getElementById(ergebnis.feld)) {
			const { feld, meldung } = ergebnis;
			feldFehler = { feld, meldung, wert: gesendet[feld] };
		} else if (!offen && ergebnis.feld && !formularOffen) {
			ladeKonten({ grund: meldungZumKonto(gesendet, ergebnis.meldung) });
		} else {
			// Ohne Antwort kann der Server schon gewirkt haben: Die Liste dahinter zeigt den Stand.
			// Zeigt das Formular das Feld nicht, steht auch dessen Meldung hier.
			ladeKonten();
			const satz = offen ? ergebnis.meldung : meldungZumKonto(gesendet, ergebnis.meldung);
			if (await nichtGespeichert(satz))
				speichereKonto(e, aus, offen ? $state.snapshot(aus) : gesendet);
		}
	}

	async function loescheKonto() {
		if (!zuLoeschen) return;
		loescht = true;
		fehler = null;
		try {
			const res = await apiFetch(`/api/benutzer/${zuLoeschen.id}`, { method: 'DELETE' });
			// Bei 409 (offene Handapparat-Ausleihen) trägt die Server-Meldung bereits den
			// Hinweis „Bitte zuerst zurückbuchen.“; leseApiFehler packt sie aus dem JSON aus.
			if (!res.ok) throw new Error(await leseApiFehler(res));
			loeschfrageOffen = false;
			zuLoeschen = null;
			snackbars.addToast(meldungNachLoeschung(await res.json()), 'success');
			ladeKonten();
		} catch (err) {
			// Der Dialog bleibt offen und nennt den Satz des Servers, der sagt, was zu tun ist. Neu geladen
			// wird wie nach gescheitertem Speichern: Ohne Antwort kann der Server schon gewirkt haben.
			ladeKonten({ grund: fehlertext(err) });
		} finally {
			loescht = false;
		}
	}

	/** @param {any} [user] ohne: ein neues Konto */
	function oeffneKonto(user) {
		formular = user ? benutzerFormularAus(user) : leeresBenutzerFormular();
		fehler = feldFehler = null;
		formularOffen = true;
	}

	/** @param {any} user */
	function frageLoeschen(user) {
		zuLoeschen = user;
		fehler = null;
		loeschfrageOffen = true;
	}

	onMount(ladeKonten);
</script>

<!-- `mt-4`: Abstand Reiterband→Pille ist im Haus 24 px + 16 px; er fehlte hier. -->
<div class="mt-4 mb-4 flex flex-col gap-3">
	<Suchpille
		id="benutzer-suchfeld"
		bind:wert={suchtext}
		platzhalter="Name oder E-Mail eingeben …"
		etikett="Benutzer suchen"
	/>
	<div class="flex">
		<Button onclick={() => oeffneKonto()} class="w-full sm:w-auto">
			<Icon name="add" />
			Benutzer anlegen
		</Button>
	</div>
</div>

{#if fehler && !formularOffen && !loeschfrageOffen}
	<div
		role="alert"
		class="mb-4 flex animate-slide-up items-center gap-2 rounded-xl bg-error-container px-4 py-3 text-sm text-on-error-container"
	>
		<Icon name="warning" />
		<span class="grow">{fehler}</span>
		<button
			class="icon-btn"
			aria-label="Meldung schließen"
			data-tip="Meldung schließen"
			onclick={() => (fehler = null)}
		>
			<Icon name="close" />
		</button>
	</div>
{/if}

<Zugangsanfragen {konten} onZugeordnet={ladeKonten} />

<KontenTabelle
	{laedt}
	{konten}
	{suchtext}
	{ladefehler}
	{ladeKonten}
	{oeffneKonto}
	{frageLoeschen}
/>

<KontoBearbeitenDialog
	open={formularOffen}
	onclose={() => (formularOffen = false)}
	{istAenderung}
	bind:formular
	{speichert}
	{feldFehler}
	{speichereKonto}
/>

<KontoLoeschenDialog
	open={loeschfrageOffen && !!zuLoeschen}
	onclose={() => {
		loeschfrageOffen = false;
		fehler = null;
	}}
	{zuLoeschen}
	{loescht}
	{fehler}
	{loescheKonto}
/>
