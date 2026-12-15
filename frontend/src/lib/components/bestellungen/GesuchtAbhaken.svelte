<!-- @component GesuchtAbhaken — „Abhaken“ an einem gesuchten Buch unter „Meldungen“. Das Buch ist
     noch verliehen; ein Haken allein ließe offen, wo es ist. Darum fragt ein Menü nach dem Ausgang:
     Gefunden bucht die Rückgabe über die Tür der Theke (gesuchtGefunden.js), nicht gefunden öffnet
     „Verlust oder Schaden melden“ mit „Verloren“. Beides beendet die Ausleihe, und die Zeile geht.
     M3 Dialogs: „A less disruptive alternative is to use a dropdown menu, which provides options
     without interrupting a user’s experience.“ Der Dialog bleibt, wo es um Geld geht. -->
<script>
	import Button from '../ui/Button.svelte';
	import Icon from '../ui/Icon.svelte';
	import Menue from '../ui/Menue.svelte';
	import SchadenMeldenDialog from '../leserakte/SchadenMeldenDialog.svelte';
	import { sendeSchadenMeldung } from '../leserakte/schadenMeldung.js';
	import { schadenGebuchtSatz } from '../leserakte/schadenGebuchtSatz.js';
	import { istKollegium } from '../leser/leserArt.js';
	import { bucheGefunden } from './gesuchtGefunden.js';
	import { erzeugeAbholfachHinweis } from '../../stores/abholfach.svelte.js';
	import { leseApiFehler } from '../../apiFetch.js';
	import { hatRecht } from '../../menue.js';
	import { authStore } from '../../stores/authStore.svelte.js';
	import { snackbars } from '../../stores/snackbars.svelte.js';
	import { uiStore } from '../../stores/uiStore.svelte.js';
	import { fehlertext } from '../../utils/fehlertext.js';

	/** @type {{ meldung: { id: string, titel_text: string, barcode_id?: string, exemplar_id?: string, leser_id?: string, leser_art?: string }, onerledigt: () => void }} */
	let { meldung, onerledigt } = $props();

	// Jede Wahl geht an eine Tür mit eigenem Recht; fehlt es, steht sie gesperrt da (M3 Menus:
	// „it should appear disabled rather than be removed“).
	const darfZurueck = $derived(hatRecht(authStore.currentUser, 'perform_actions'));
	const darfVerlust = $derived(hatRecht(authStore.currentUser, 'report_damage'));
	const eintraege = $derived([
		{ id: 'gefunden', text: 'Gefunden, zurückbuchen', icon: 'undo', disabled: !darfZurueck },
		{ id: 'verloren', text: 'Nicht gefunden, verloren …', icon: 'warning', disabled: !darfVerlust }
	]);
	// Wie die Leserakte die Zeile dem Dialog gibt: `id` ist das Exemplar, für den Vorschlag des Betrags.
	const ausleihe = $derived({
		id: meldung.exemplar_id ?? '',
		ausleihe_id: meldung.id,
		titel: meldung.titel_text,
		barcode_id: meldung.barcode_id ?? '',
		ohneForderung: istKollegium({ art: meldung.leser_art })
	});
	const nenneAbholfach = erzeugeAbholfachHinweis();
	let laeuft = $state(false);
	let verlustOffen = $state(false);

	/** @param {string} satz */
	function fertig(satz) {
		snackbars.addToast(satz, 'success');
		onerledigt();
		uiStore.fetchOffeneAnliegen();
	}

	async function gefunden() {
		if (laeuft) return;
		laeuft = true;
		try {
			const erg = await bucheGefunden(meldung);
			if ('fehler' in erg) return snackbars.addToast(erg.fehler, 'error');
			void nenneAbholfach(erg.abholfach);
			fertig(erg.satz);
		} catch (e) {
			snackbars.addToast(fehlertext(e), 'error');
		} finally {
			laeuft = false;
		}
	}

	/** Liefert den Grund, wenn die Meldung scheiterte; der Dialog nennt ihn.
	 * @param {string} grund @param {number} betrag @param {string} art */
	async function verloren(grund, betrag, art) {
		laeuft = true;
		try {
			const res = await sendeSchadenMeldung(ausleihe, meldung.leser_id ?? '', grund, betrag, art);
			if (!res.ok) return await leseApiFehler(res, 'Fehler beim Melden');
			verlustOffen = false;
			fertig(schadenGebuchtSatz(ausleihe, art, betrag));
			return '';
		} catch {
			return 'Netzwerkfehler beim Melden';
		} finally {
			laeuft = false;
		}
	}
</script>

<Menue
	etikett="Wie ist die Suche ausgegangen?"
	{eintraege}
	onwahl={(id) => (id === 'gefunden' ? gefunden() : (verlustOffen = true))}
>
	{#snippet ausloeser({ offen, umschalten })}
		<Button
			variant="tonal"
			onclick={umschalten}
			aria-haspopup="menu"
			aria-expanded={offen}
			disabled={laeuft}
		>
			<Icon name="check" />
			Abhaken
			<Icon name="expand_more" class="transition-transform {offen ? 'rotate-180' : ''}" />
		</Button>
	{/snippet}
</Menue>
{#if verlustOffen}
	<SchadenMeldenDialog
		{ausleihe}
		nurVerloren
		isSubmitting={laeuft}
		onCancel={() => (verlustOffen = false)}
		onSubmit={verloren}
	/>
{/if}
