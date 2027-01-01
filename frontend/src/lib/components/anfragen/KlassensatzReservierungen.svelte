<!-- @component KlassensatzReservierungen — Admin-Arbeitsliste für Klassensatz-Reservierungen.
     Lehrkräfte legen die Anfrage über KollegiumPortal an; hier wird sie geprüft und über
     PUT /api/reservierungen/klassensatz/{id}/erledigen bereitgestellt. Reservieren sperrt
     keinen Bestand (Warteschlangen-Modell): Die Liste ist die Reihenfolge, und der Chip
     zieht wie das Portal die Reservierungen desselben Titels davor ab
     (utils/klassensatzSchlange.js). Flaches Edge-to-Edge-Listen-Design.

     „Bereitstellen“ fragt im Fenster nach einer Notiz für die Bereit-Mail, wie „Abhaken“ in
     AnliegenListe (NotizDialog). -->
<script>
	import { onMount } from 'svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import { apiFetch, FRIST_MAILVERSAND_MS, leseApiFehler } from '../../apiFetch.js';
	import { erzeugeKlassensatzListe } from './klassensatzListe.svelte.js';
	import LadeFehler from '../ui/LadeFehler.svelte';
	import { snackbars } from '../../stores/snackbars.svelte.js';
	import Button from '../ui/Button.svelte';
	import BuchZeile from '../ui/BuchZeile.svelte';
	import KlassensatzErledigte from './KlassensatzErledigte.svelte';
	import NotizDialog from './NotizDialog.svelte';
	import { uiStore } from '../../stores/uiStore.svelte.js';
	import Icon from '../ui/Icon.svelte';
	import { anzahlText, verbindeAngaben } from '../../utils/format.js';
	import { hatRecht } from '../../menue.js';
	import { authStore } from '../../stores/authStore.svelte.js';
	import { KLASSENSATZ_DRUCK } from '../../utils/klassensatzDruck.js';
	import { verfuegbarChip, vorgaengerJeReservierung } from '../../utils/klassensatzSchlange.js';
	import { erzeugeDruckAuswahl } from './druckAuswahl.svelte.js';
	import ZettelLeiste from './ZettelLeiste.svelte';
	import { mehrfachauswahl } from '../../actions/mehrfachauswahl.js';

	// Die Tür verlangt handle_requests; ohne das Recht scheiterte der Klick mit 403. Wie in
	// BestellDetail steht der Knopf dann nicht da.
	const darfErledigen = $derived(hatRecht(authStore.currentUser, 'handle_requests'));

	/** @typedef {{ id: string, titel_id: string, titel_name: string, isbn?: string, cover_url?: string, klasse: string, anzahl: number, verfuegbar: number, notiz?: string, angefordert_von?: string, erledigt: boolean, erledigt_notiz?: string, erledigt_am?: string, erstellt_am: string }} KlassensatzReservierung */

	// Laden, Ladezustand und Ladefehler liegen in klassensatzListe.svelte.js (Größen-Ratsche).
	const reservierungen = erzeugeKlassensatzListe();
	const vorgaenger = $derived(vorgaengerJeReservierung(reservierungen.offene));
	// Auf das Blatt kommt, was die Liste zeigt, in ihrer Reihenfolge; abgehakt wird mit dem Stift.
	const druck = erzeugeDruckAuswahl(() => reservierungen.offene, KLASSENSATZ_DRUCK);
	/** Die Reservierung im Fenster hinter „Bereitstellen“; null = zu. @type {KlassensatzReservierung | null} */
	let bereitstellen = $state(null);

	onMount(reservierungen.laden);

	/** Das Fenster verdeckt die Zeile, auf die es antwortet. @param {KlassensatzReservierung} r */
	const inWorten = (r) =>
		[
			verbindeAngaben(r.titel_name, `Klasse ${r.klasse}`, r.angefordert_von),
			verbindeAngaben(
				anzahlText(r.anzahl, 'Exemplar', 'Exemplare'),
				verfuegbarChip(r, vorgaenger.get(r.id) ?? [])?.text,
				r.notiz && `„${r.notiz}“`
			)
		].join('\n');

	/** Liefert den Grund, wenn der Server ablehnt. @param {KlassensatzReservierung} r @param {string} notiz */
	async function stelleBereit({ id }, notiz) {
		const res = await apiFetch(`/api/reservierungen/klassensatz/${id}/erledigen`, {
			method: 'PUT',
			// Der Server verschickt dabei die Mail an die Lehrkraft.
			timeoutMs: FRIST_MAILVERSAND_MS,
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ notiz })
		});
		if (res.status === 404) {
			// Bereits anderweitig erledigt (z. B. zweiter Admin) — lokal genauso entfernen
			reservierungen.entferne(id);
			uiStore.fetchPendingReservierungen();
			snackbars.addToast('Der Klassensatz war schon bereitgestellt', 'success');
			return '';
		}
		if (!res.ok) return leseApiFehler(res, 'Klassensatz konnte nicht bereitgestellt werden');
		// Kein Reload: Die Zeile wandert lokal samt Notiz in „Zuletzt bereitgestellt“, sonst wäre
		// die Zusage bis zum nächsten Laden unauffindbar.
		const heute = new Date().toLocaleDateString('de-DE', { dateStyle: 'medium' });
		reservierungen.stelleBereit(id, {
			erledigt: true,
			erledigt_notiz: notiz.trim(),
			erledigt_am: heute
		});
		// Der Server meldet, ob die Bereit-Mail wirklich raus ist; ohne sie wartete die Lehrkraft
		// vergeblich.
		const mail = (await res.json().catch(() => null))?.mail;
		if (mail === 'fehlgeschlagen') {
			snackbars.addToast(
				'Bereitgestellt, aber die Bereit-Mail konnte nicht versendet werden. Bitte die Lehrkraft selbst benachrichtigen.',
				'warning'
			);
		} else if (mail === 'keine_adresse') {
			snackbars.addToast(
				'Bereitgestellt. Zum Konto ist keine Mail-Adresse hinterlegt, bitte die Lehrkraft selbst benachrichtigen.',
				'warning'
			);
		} else {
			snackbars.addToast('Klassensatz bereitgestellt', 'success');
		}
		uiStore.fetchPendingReservierungen();
		return '';
	}
</script>

{#snippet reservierungRow(r)}
	<BuchZeile
		titel={r.titel_name}
		coverUrl={r.cover_url}
		isbn={r.isbn}
		klasse={r.klasse}
		neben={[r.angefordert_von, r.erstellt_am].filter(Boolean).join(' · ')}
		anzahl={r.anzahl}
		notiz={r.notiz ?? ''}
		auswahl={druck.zeile(r.id, `${r.titel_name} für Klasse ${r.klasse}`)}
		chip={verfuegbarChip(r, vorgaenger.get(r.id) ?? [])}
	>
		{#snippet aktion()}
			{#if darfErledigen}
				<Button variant="tonal" onclick={() => (bereitstellen = r)}>
					<Icon name="check" />
					Bereitstellen
				</Button>
			{/if}
		{/snippet}
	</BuchZeile>
{/snippet}

<div class="space-y-6">
	<div class="flex flex-wrap items-start justify-between gap-3">
		<!-- Der Reiter nennt die Seite schon, wie in Meldungen; was der Knopf „Bereitstellen“ tut, sagt
		     das Fenster, das er öffnet. -->
		<h2 class="sr-only">Klassensätze</h2>
		<p class="min-w-0 flex-1 text-sm text-on-surface-variant">
			Von Lehrkräften angefragte Klassensätze, die älteste zuerst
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

	{#if reservierungen.laedt}
		<div class="flex justify-center py-16">
			<Ladekreis etikett="Reservierungen laden" size="lg" />
		</div>
	{:else if reservierungen.ladefehler}
		<LadeFehler
			onerneut={reservierungen.laden}
			titel="Reservierungen nicht geladen"
			text={reservierungen.ladefehler}
		/>
	{:else if reservierungen.offene.length === 0}
		<div class="py-16 text-center text-on-surface-variant text-base">
			Keine offenen Klassensatz-Reservierungen
		</div>
	{:else}
		<ul class="divide-y divide-outline-variant" {@attach mehrfachauswahl}>
			{#each reservierungen.offene as r (r.id)}
				{@render reservierungRow(r)}
			{/each}
		</ul>
	{/if}

	<KlassensatzErledigte erledigte={reservierungen.liste.filter((r) => r.erledigt)} />
	<ZettelLeiste {druck} beschriftung="Aktionen für die ausgewählten Reservierungen" />
	<NotizDialog
		zeile={bereitstellen}
		titel="Klassensatz bereitstellen"
		wozu={bereitstellen ? inWorten(bereitstellen) : ''}
		etikett="Notiz für die Bereit-Mail an die Lehrkraft"
		aktion="Bereitstellen & Mail senden"
		gescheitert="Nicht bereitgestellt"
		onsenden={stelleBereit}
		onclose={() => (bereitstellen = null)}
	/>
</div>
