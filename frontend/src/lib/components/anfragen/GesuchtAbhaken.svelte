<!-- @component GesuchtAbhaken — das Fenster hinter „Abhaken“ an einem gesuchten Buch unter „Meldungen“. Das
     Buch ist noch verliehen; ein Haken allein ließe offen, wo es ist. Darum fragt es nach dem Ausgang:
     Gefunden bucht die Rückgabe über die Tür der Theke (gesuchtGefunden.js), nicht gefunden meldet den
     Verlust mit Grund und Betrag aus „Verlust oder Schaden melden“. Beides beendet die Ausleihe. -->
<script>
	import EingabeDialog from '../ui/EingabeDialog.svelte';
	import Pflichthinweis from '../ui/Pflichthinweis.svelte';
	import Radio from '../ui/Radio.svelte';
	import SchadenFelder from '../leserakte/SchadenFelder.svelte';
	import SchadenMeldenHinweis from '../leserakte/SchadenMeldenHinweis.svelte';
	import { erzeugeSchadenEingabe } from '../leserakte/schadenEingabe.svelte.js';
	import { sendeSchadenMeldung } from '../leserakte/schadenMeldung.js';
	import { schadenGebuchtSatz } from '../leserakte/schadenGebuchtSatz.js';
	import { istKollegium } from '../leser/leserArt.js';
	import { bucheGefunden } from './gesuchtGefunden.js';
	import { erzeugeZeilenAbschluss } from './zeilenAbschluss.svelte.js';
	import { erzeugeAbholfachHinweis } from '../../stores/abholfach.svelte.js';
	import { leseApiFehler } from '../../apiFetch.js';
	import { hatRecht } from '../../menue.js';
	import { authStore } from '../../stores/authStore.svelte.js';
	import { snackbars } from '../../stores/snackbars.svelte.js';
	import { uiStore } from '../../stores/uiStore.svelte.js';
	import { aufgedruckteNummer } from '../../utils/altsoftwareEtikett.js';
	import { verbindeAngaben } from '../../utils/format.js';

	/** @typedef {{ id: string, titel_text: string, barcode_id?: string, exemplar_id?: string, klasse?: string, leser_id?: string, leser_name?: string, leser_art?: string }} Gesucht */
	/** zeile: wozu das Fenster offen ist; null = zu. istNochOffen: fragt den Server nach ihr.
	 * onerledigt: Die Ausleihe ist beendet.
	 * @type {{ zeile: Gesucht | null, istNochOffen: (id: string) => Promise<boolean>, onerledigt: (id: string) => void, onclose: () => void }} */
	let { zeile, istNochOffen, onerledigt, onclose } = $props();

	const ART = 'nicht_zurueckgegeben';
	// Jeder Ausgang geht an eine Tür mit eigenem Recht; fehlt es, steht er gesperrt da.
	const darfZurueck = $derived(hatRecht(authStore.currentUser, 'perform_actions'));
	const darfVerlust = $derived(hatRecht(authStore.currentUser, 'report_damage'));
	// M3 Radio button: „Radio buttons should always have one option pre-selected“.
	let ausgang = $state('gefunden');
	$effect(() => {
		if (zeile) ausgang = darfVerlust && !darfZurueck ? 'verloren' : 'gefunden';
	});
	const verloren = $derived(ausgang === 'verloren');

	/** Wie die Leserakte die Zeile dem Dialog gibt: `id` ist das Exemplar, für den Vorschlag des Betrags.
	 * @param {Gesucht} z */
	const alsAusleihe = (z) => ({
		id: z.exemplar_id ?? '',
		ausleihe_id: z.id,
		ohneForderung: istKollegium({ art: z.leser_art })
	});
	const eingabe = erzeugeSchadenEingabe(
		() => (zeile && darfVerlust ? alsAusleihe(zeile) : null),
		() => ART
	);
	let verlangt = $state(false);

	const nenneAbholfach = erzeugeAbholfachHinweis();
	const abschluss = erzeugeZeilenAbschluss(
		() => zeile,
		() => onclose()
	);

	/** @param {string} id @param {string} satz */
	function beendet(id, satz) {
		snackbars.addToast(satz, 'success');
		onerledigt(id);
		uiStore.fetchOffeneAnliegen();
	}

	/** @param {Gesucht} z */
	async function bucheZurueck(z) {
		const erg = await bucheGefunden(z);
		if ('fehler' in erg) return erg.fehler;
		void nenneAbholfach(erg.abholfach);
		beendet(z.id, erg.satz);
		return '';
	}

	/** @param {Gesucht} z @param {string} grund @param {number} betrag */
	async function meldeVerlust(z, grund, betrag) {
		const ausleihe = alsAusleihe(z);
		const res = await sendeSchadenMeldung(ausleihe, z.leser_id ?? '', grund, betrag, ART);
		if (!res.ok) return leseApiFehler(res, 'Fehler beim Melden');
		beendet(z.id, schadenGebuchtSatz(ausleihe, ART, betrag));
		return '';
	}

	/** Ein anderer Platz kann die Zeile erledigt haben, seit das Fenster offen steht. Darum erst die Frage:
	 * Die Tür der Theke nähme das Buch sonst dem ab, der es inzwischen hat. */
	function schliesseAb() {
		const { grund, gemeldeterBetrag } = eingabe;
		const buche = verloren
			? (/** @type {Gesucht} */ z) => meldeVerlust(z, grund, gemeldeterBetrag)
			: bucheZurueck;
		return abschluss.schliesseAb(
			async (/** @type {Gesucht} */ z) => {
				if (await istNochOffen(z.id)) return buche(z);
				beendet(z.id, `„${z.titel_text}“ war schon zurück oder als verloren gemeldet`);
				return '';
			},
			verloren ? 'Nicht gemeldet' : 'Nicht zurückgebucht'
		);
	}
	const aktion = $derived(
		verloren
			? { ruht: 'Verloren melden', laeuft: 'Wird gemeldet …', darf: darfVerlust && !eingabe.wartet }
			: { ruht: 'Zurückbuchen', laeuft: 'Wird zurückgebucht …', darf: darfZurueck }
	);
</script>

<EingabeDialog
	open={zeile !== null}
	titel="Gesuchtes Buch abhaken"
	aktion={abschluss.laeuft ? aktion.laeuft : aktion.ruht}
	gefaehrlich={verloren}
	gueltig={!verloren || !(eingabe.grundFehlt || eingabe.betragFehlt)}
	gesperrt={abschluss.gesperrt || !aktion.darf}
	bind:verlangt
	{onclose}
	onbestaetigen={schliesseAb}
>
	<p class="text-sm wrap-break-word text-on-surface-variant">
		{verbindeAngaben(
			zeile?.titel_text,
			`Exemplar ${aufgedruckteNummer(zeile?.barcode_id)}`,
			zeile?.klasse && `Klasse ${zeile.klasse}`,
			zeile?.leser_name
		)}
	</p>
	<fieldset class="space-y-2">
		<legend class="text-title-small text-on-surface">Wie ist die Suche ausgegangen?</legend>
		<div class="flex flex-col gap-1">
			<Radio bind:group={ausgang} value="gefunden" etikett="Gefunden" disabled={!darfZurueck} />
			<Radio
				bind:group={ausgang}
				value="verloren"
				etikett="Nicht gefunden, verloren"
				disabled={!darfVerlust}
			/>
		</div>
	</fieldset>
	{#if verloren}
		<SchadenMeldenHinweis art={ART} {eingabe} />
		<Pflichthinweis />
		<SchadenFelder {eingabe} {verlangt} />
	{/if}
</EingabeDialog>
