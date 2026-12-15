<!-- @component AnliegenListe — Arbeitsliste der Bibliothek für Meldungen der Lehrkräfte aus dem Portal
     und gesuchte Bücher, ohne Ticketsystem: „Abhaken" mailt der Lehrkraft die Notiz, ein gesuchtes Buch
     geht mit Rückgabe oder Verlust. Wünsche legt das Portal nicht mehr an; alte stehen hier mit. -->
<script>
	import { onMount } from 'svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import LadeFehler from '../ui/LadeFehler.svelte';
	import { apiFetch, leseApiFehler, FRIST_MAILVERSAND_MS } from '../../apiFetch.js';
	import { snackbars } from '../../stores/snackbars.svelte.js';
	import { fehlertext } from '../../utils/fehlertext.js';
	import { uiStore } from '../../stores/uiStore.svelte.js';
	import Button from '../ui/Button.svelte';
	import BuchZeile from '../ui/BuchZeile.svelte';
	import NotizZeile from './NotizZeile.svelte';
	import Icon from '../ui/Icon.svelte';
	import SuchZustand from '../ui/SuchZustand.svelte';
	import { formatDatum } from '../../utils/format.js';
	import { hatRecht } from '../../menue.js';
	import { authStore } from '../../stores/authStore.svelte.js';
	import { MELDUNGEN_DRUCK, gesuchtNeben } from '../../utils/meldungenDruck.js';
	import { erzeugeAnliegenListe } from './anliegenListe.svelte.js';
	import { erzeugeDruckAuswahl } from './druckAuswahl.svelte.js';
	import ZettelLeiste from './ZettelLeiste.svelte';

	// Die Tür verlangt handle_reports; ohne das Recht scheiterte der Klick mit 403. Wie in
	// BestellDetail steht der Knopf dann nicht da.
	const darfErledigen = $derived(hatRecht(authStore.currentUser, 'handle_reports'));

	/** @typedef {{ id: string, art: string, titel_text: string, titel_id?: string, isbn?: string, cover_url?: string, klasse: string, kommentar?: string, von?: string, erstellt_am: string, leser_id?: string, leser_name?: string, leser_art?: string, barcode_id?: string }} Anliegen */

	// Laden, Ladezustand und Ladefehler liegen in anliegenListe.svelte.js (Größen-Ratsche).
	const anliegen = erzeugeAnliegenListe();
	/** @type {string | null} */
	let confirmingId = $state(null);
	/** @type {string | null} */
	let completingId = $state(null);
	let notiz = $state('');

	// Ein Problem soll am selben Tag erledigt werden, ein Wunsch wartet auf die Bestellung.
	// Die Meldungen tragen keine Zwischenüberschrift: Sie stünde direkt unter der der Seite.
	const abschnitte = $derived(
		[
			{ titel: '', liste: anliegen.liste.filter((a) => a.art !== 'wunsch') },
			{ titel: 'Wünsche', liste: anliegen.liste.filter((a) => a.art === 'wunsch') }
		].filter((g) => g.liste.length > 0)
	);
	// Auf das Blatt kommt, was die Liste zeigt, in ihrer Reihenfolge; abgehakt wird mit dem Stift.
	// Der Server liefert nach Alter gemischt, der Bildschirm die Meldungen vor den Wünschen.
	const druck = erzeugeDruckAuswahl(() => abschnitte.flatMap((g) => g.liste), MELDUNGEN_DRUCK);

	onMount(anliegen.laden);

	/** @param {string} id */
	function requestConfirm(id) {
		confirmingId = id;
		notiz = '';
	}

	/** @param {string} id */
	async function erledigen(id) {
		if (completingId) return;
		completingId = id;
		try {
			const res = await apiFetch(`/api/anliegen/${id}/erledigen`, {
				method: 'PUT',
				timeoutMs: FRIST_MAILVERSAND_MS,
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ notiz })
			});
			if (res.status === 404) {
				// Bereits von einem anderen Arbeitsplatz abgehakt — keine zweite Mail.
				anliegen.entferne(id);
				if (confirmingId === id) confirmingId = null;
				uiStore.fetchOffeneAnliegen();
				snackbars.addToast('Meldung war bereits erledigt', 'success');
				return;
			}
			if (!res.ok)
				throw new Error(await leseApiFehler(res, 'Meldung konnte nicht abgehakt werden'));
			anliegen.entferne(id);
			if (confirmingId === id) confirmingId = null;
			uiStore.fetchOffeneAnliegen();
			// Der Server meldet, ob die Benachrichtigung wirklich raus ist — ein
			// Mail-Ausfall war vorher nur eine Server-Logzeile, und hier stand
			// trotzdem „bekommt eine Mail".
			const mail = (await res.json().catch(() => null))?.mail;
			if (mail === 'fehlgeschlagen') {
				snackbars.addToast(
					'Erledigt, aber die Mail an die Lehrkraft konnte nicht versendet werden. Bitte selbst Bescheid geben.',
					'warning'
				);
			} else if (mail === 'keine_adresse') {
				snackbars.addToast('Erledigt, zum Konto ist keine Mail-Adresse hinterlegt', 'warning');
			} else {
				snackbars.addToast('Erledigt, die Lehrkraft bekommt eine Mail', 'success');
			}
		} catch (err) {
			snackbars.addToast(fehlertext(err), 'error');
		} finally {
			completingId = null;
		}
	}
</script>

{#snippet anliegenRow(a)}
	{@const gesucht = a.art === 'gesucht'}
	<BuchZeile
		titel={a.titel_text}
		titelId={gesucht ? a.titel_id : ''}
		leser={gesucht && a.leser_id ? { id: a.leser_id, name: a.leser_name ?? '' } : undefined}
		coverUrl={a.cover_url}
		isbn={a.isbn}
		ohneBuch={!a.titel_id}
		klasse={a.klasse}
		neben={gesucht
			? gesuchtNeben(a)
			: [a.von, formatDatum(a.erstellt_am)].filter(Boolean).join(' · ')}
		notiz={a.kommentar ?? ''}
		auswahl={druck.zeile(
			a.id,
			gesucht
				? `${a.titel_text}, gesucht bei ${a.leser_name}`
				: a.klasse
					? `${a.titel_text} für Klasse ${a.klasse}`
					: a.titel_text
		)}
		art={gesucht
			? { text: 'Gesucht', ton: 'warten' }
			: a.art === 'wunsch'
				? { text: 'Wunsch', ton: 'neutral' }
				: { text: 'Meldung', ton: 'fehler' }}
	>
		{#snippet aktion()}
			{#if confirmingId !== a.id && !gesucht && darfErledigen}
				<Button variant="tonal" onclick={() => requestConfirm(a.id)}>
					<Icon name="check" />
					Abhaken
				</Button>
			{/if}
		{/snippet}
	</BuchZeile>
	{#if confirmingId === a.id}
		<NotizZeile
			bind:notiz
			etikett="Notiz für die Mail an die Lehrkraft"
			knopf="Erledigt & Mail senden"
			laeuft={completingId === a.id}
			gesperrt={completingId !== null}
			onsenden={() => erledigen(a.id)}
			onabbrechen={() => (confirmingId = null)}
		/>
	{/if}
{/snippet}

<div class="space-y-6">
	<div class="flex flex-wrap items-start justify-between gap-3">
		<h2 class="sr-only">Meldungen</h2>
		<p class="min-w-0 flex-1 text-sm text-on-surface-variant">
			Meldungen der Lehrkräfte aus „Mein Portal“ und gesuchte Bücher, die ältesten zuerst
		</p>
		<!-- Mit einer Auswahl druckt nur die Leiste unten, wie in Gmail und im Mahnwesen; unsichtbar
		     statt weg, damit die Liste beim ersten Haken nicht springt. -->
		<Button
			variant="secondary"
			onclick={druck.druckeListe}
			disabled={druck.leer}
			class={druck.markierte.length > 0 ? 'invisible' : ''}
		>
			<Icon name="print" />
			Liste drucken
		</Button>
	</div>

	{#if anliegen.laedt}
		<div class="flex justify-center py-16"><Ladekreis etikett="Meldungen laden" size="lg" /></div>
	{:else if anliegen.ladefehler}
		<LadeFehler
			onerneut={anliegen.laden}
			titel="Meldungen nicht geladen"
			text={anliegen.ladefehler}
		/>
	{:else if anliegen.liste.length === 0}
		<SuchZustand symbol="inbox" titel="Keine offenen Meldungen" />
	{:else}
		<!-- M3 Lists: Ein Abstand trennt die Gruppen, die Linien nur die Zeilen einer Gruppe. -->
		{#each abschnitte as g (g.titel)}
			<section class="space-y-1">
				{#if g.titel}
					<h3 class="text-title-medium text-on-surface">{g.titel}</h3>
				{/if}
				<ul class="divide-y divide-outline-variant">
					{#each g.liste as a (a.id)}
						{@render anliegenRow(a)}
					{/each}
				</ul>
			</section>
		{/each}
	{/if}
	<ZettelLeiste {druck} beschriftung="Aktionen für die ausgewählten Meldungen" />
</div>
