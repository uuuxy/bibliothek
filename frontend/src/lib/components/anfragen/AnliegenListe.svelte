<!-- @component AnliegenListe — Arbeitsliste der Bibliothek für Meldungen der Lehrkräfte aus dem Portal
     und gesuchte Bücher, ohne Ticketsystem: „Abhaken" fragt im Fenster nach einer Notiz und mailt sie der
     Lehrkraft (NotizDialog), an einem gesuchten Buch nach dem Ausgang der Suche (GesuchtAbhaken).
     Wünsche legt das Portal nicht mehr an. -->
<script>
	import Ladekreis from '../ui/Ladekreis.svelte';
	import LadeFehler from '../ui/LadeFehler.svelte';
	import { apiFetch, leseApiFehler, FRIST_MAILVERSAND_MS } from '../../apiFetch.js';
	import { snackbars } from '../../stores/snackbars.svelte.js';
	import { uiStore } from '../../stores/uiStore.svelte.js';
	import Button from '../ui/Button.svelte';
	import BuchZeile from '../ui/BuchZeile.svelte';
	import NotizDialog from './NotizDialog.svelte';
	import GesuchtAbhaken from './GesuchtAbhaken.svelte';
	import Icon from '../ui/Icon.svelte';
	import SuchZustand from '../ui/SuchZustand.svelte';
	import { formatDatum, verbindeAngaben } from '../../utils/format.js';
	import { hatRecht } from '../../menue.js';
	import { authStore } from '../../stores/authStore.svelte.js';
	import { MELDUNGEN_DRUCK, gesuchtNeben } from '../../utils/meldungenDruck.js';
	import { erzeugeAnliegenListe } from './anliegenListe.svelte.js';
	import { erzeugeDruckAuswahl } from './druckAuswahl.svelte.js';
	import ZettelLeiste from './ZettelLeiste.svelte';
	import { mehrfachauswahl } from '../../actions/mehrfachauswahl.js';

	// Die Tür verlangt handle_reports; ohne das Recht scheiterte der Klick mit 403. Wie in
	// BestellDetail steht der Knopf dann nicht da.
	const darfErledigen = $derived(hatRecht(authStore.currentUser, 'handle_reports'));

	/** @typedef {{ id: string, art: string, titel_text: string, titel_id?: string, isbn?: string, cover_url?: string, klasse: string, kommentar?: string, von?: string, erstellt_am: string, leser_id?: string, leser_name?: string, leser_art?: string, barcode_id?: string, exemplar_id?: string }} Anliegen */

	// Laden, Ladezustand und Ladefehler liegen in anliegenListe.svelte.js (Größen-Ratsche).
	const anliegen = erzeugeAnliegenListe();
	/** Die Meldung im Fenster hinter „Abhaken“; null = zu. @type {Anliegen | null} */
	let abhaken = $state(null);

	// Auf das Blatt kommt, was die Liste zeigt, in ihrer Reihenfolge; abgehakt wird mit dem Stift.
	// Der Server liefert nach Alter gemischt, der Bildschirm die Meldungen vor den Wünschen.
	const druck = erzeugeDruckAuswahl(
		() => anliegen.abschnitte.flatMap((g) => g.liste),
		MELDUNGEN_DRUCK
	);

	/** Das Fenster verdeckt die Zeile, auf die es antwortet. @param {Anliegen} a */
	const inWorten = (a) =>
		[
			verbindeAngaben(a.titel_text, a.klasse && `Klasse ${a.klasse}`, a.von),
			a.kommentar && `„${a.kommentar}“`
		]
			.filter(Boolean)
			.join('\n');

	/** Liefert den Grund, wenn der Server ablehnt. @param {Anliegen} a @param {string} notiz */
	async function erledigen({ id }, notiz) {
		const res = await apiFetch(`/api/anliegen/${id}/erledigen`, {
			method: 'PUT',
			timeoutMs: FRIST_MAILVERSAND_MS,
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ notiz })
		});
		// 404: Ein anderer Arbeitsplatz hat sie schon abgehakt, und eine zweite Mail geht nicht hinaus.
		const schonErledigt = res.status === 404;
		if (!res.ok && !schonErledigt)
			return leseApiFehler(res, 'Meldung konnte nicht abgehakt werden');
		anliegen.entferne(id);
		uiStore.fetchOffeneAnliegen();
		if (schonErledigt) {
			snackbars.addToast('Meldung war bereits erledigt', 'success');
			return '';
		}
		// Der Server meldet, ob die Mail wirklich raus ist; sonst stünde hier „bekommt eine Mail“,
		// und niemand gäbe selbst Bescheid.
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
		return '';
	}
</script>

{#snippet anliegenRow(a)}
	{const gesucht = $derived(a.art === 'gesucht')}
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
			{#if gesucht || darfErledigen}
				<Button variant="tonal" onclick={() => (abhaken = a)}>
					<Icon name="check" />
					Abhaken
				</Button>
			{/if}
		{/snippet}
	</BuchZeile>
{/snippet}

<div class="space-y-6" {@attach mehrfachauswahl}>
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
			onerneut={anliegen.erneut}
			titel="Meldungen nicht geladen"
			text={anliegen.ladefehler}
		/>
	{:else if anliegen.liste.length === 0}
		<SuchZustand symbol="inbox" titel="Keine offenen Meldungen" />
	{:else}
		<!-- M3 Lists: Ein Abstand trennt die Gruppen, die Linien nur die Zeilen einer Gruppe. -->
		{#each anliegen.abschnitte as g (g.titel)}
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
	<NotizDialog
		zeile={abhaken?.art === 'gesucht' ? null : abhaken}
		titel={abhaken?.art === 'wunsch' ? 'Wunsch abhaken' : 'Meldung abhaken'}
		wozu={abhaken ? inWorten(abhaken) : ''}
		etikett="Notiz für die Mail an die Lehrkraft"
		aktion="Erledigt & Mail senden"
		gescheitert="Nicht abgehakt"
		onsenden={erledigen}
		onclose={() => (abhaken = null)}
	/>
	<GesuchtAbhaken
		zeile={abhaken?.art === 'gesucht' ? abhaken : null}
		istNochOffen={anliegen.istNochOffen}
		onerledigt={anliegen.entferne}
		onclose={() => (abhaken = null)}
	/>
</div>
