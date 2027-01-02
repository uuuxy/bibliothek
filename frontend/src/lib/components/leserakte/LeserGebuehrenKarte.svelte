<script>
	import { tick } from 'svelte';
	import { apiClient, leseApiFehler } from '../../apiFetch.js';
	import { snackbars } from '../../stores/snackbars.svelte.js';
	import { erzeugeDialogAnfrage } from '../ui/dialogAnfrage.svelte.js';
	import Icon from '../ui/Icon.svelte';
	import Button from '../ui/Button.svelte';
	import Feld from '../ui/Feld.svelte';
	import Dialog from '../ui/Dialog.svelte';
	import Pflichthinweis from '../ui/Pflichthinweis.svelte';
	import StatusChip from '../ui/StatusChip.svelte';
	import { anzahlText, formatDatum, formatEuro as euro } from '../../utils/format.js';
	import BescheidDialog from '../mahnwesen/BescheidDialog.svelte';

	/**
	 * Gebühren/Schäden eines Schülers mit den beiden Erledigungs-Wegen:
	 * "Bezahlt" (Barzahlung an der Theke) und "Stornieren" (Erlass, mit Pflicht-Grund).
	 * Beide nur mit dem Recht „Forderungen verwalten“ — das Backend erzwingt manage_claims
	 * unabhängig davon. Den Bescheid erstellt, wer issue_notices hat.
	 *
	 * „Bescheid erstellen" steht hier, weil die Forderung hier entsteht: „Verlust oder Schaden
	 * melden" beendet die Ausleihe, und das Kind fällt damit aus der Mahnliste. Derselbe
	 * Dialog wie im Mahnwesen; er entscheidet selbst, welche Forderung auf den Brief des
	 * Landes darf.
	 * @type {{ schuelerId?: string, gebuehren: any[], rechte?: { forderungen?: boolean, bescheidErstellen?: boolean }, onChanged: () => void }}
	 */
	let { schuelerId = '', gebuehren = [], rechte = {}, onChanged } = $props();

	let stornoFall = $state(/** @type {any} */ (null));
	let stornoGrund = $state('');
	// Der Knopf bleibt bedienbar; fehlt der Grund, nennt der Klick das Feld (ARCHITEKTUR,
	// „Felder und Eingabe“).
	let stornoVerlangt = $state(false);
	const grundFehlt = $derived(stornoVerlangt && stornoGrund.trim() === '');
	let laeuft = $state(false);
	let bescheidOffen = $state(false);

	// Ein Brief braucht eine offene Forderung, die noch auf keinem Brief steht.
	const bescheidMoeglich = $derived(
		rechte.bescheidErstellen &&
			schuelerId !== '' &&
			gebuehren.some((f) => !f.ist_bezahlt && !f.storniert_am && !f.bescheid_id)
	);

	function schliesseStorno() {
		// Zustand vollständig zurücksetzen — ein stehen gebliebener Grund würde
		// beim nächsten Fall als vorausgefüllte Begründung durchrutschen.
		stornoFall = null;
		stornoGrund = '';
		stornoVerlangt = false;
	}

	const anfrage = erzeugeDialogAnfrage(() => stornoFall !== null);
	async function storniere() {
		stornoVerlangt = true;
		if (stornoGrund.trim() === '') {
			await tick();
			document.getElementById('storno-grund')?.focus();
			return;
		}
		const lauf = anfrage.beginne();
		const url = `/api/schadensfaelle/${stornoFall.id}/storno`;
		const scheitert = (/** @type {string} */ text) =>
			lauf.scheitert(text, 'Nicht storniert', storniere);
		if ((await erledige(url, 'Gebühr storniert', scheitert)) && lauf.nochOffen()) schliesseStorno();
	}

	/** Bezahlt meldet ein Scheitern mit der Snackbar, der Storno-Dialog in einem eigenen Dialog. */
	async function erledige(
		url,
		erfolgsMeldung,
		scheitert = (/** @type {string} */ text) => snackbars.addToast(text, 'error')
	) {
		laeuft = true;
		try {
			const res = await apiClient.post(url, stornoFall ? { grund: stornoGrund.trim() } : {});
			// Auch nach einem Fehler-STATUS neu laden (nur bei Netzwerkfehler nicht):
			// 409 heisst am Mehrplatz-System "eine Kollegin war schneller" — die Akte
			// muss danach den echten Zustand zeigen, nicht den veralteten Knopf.
			onChanged?.();
			if (res.ok) snackbars.addToast(erfolgsMeldung, 'success');
			else scheitert(await leseApiFehler(res, 'Aktion fehlgeschlagen'));
			return res.ok;
		} catch {
			scheitert('Netzwerkfehler');
			return false;
		} finally {
			laeuft = false;
		}
	}
</script>

{#if gebuehren.length > 0}
	<div class="w-full pt-2">
		<div class="flex items-center justify-between pb-3 border-b border-outline-variant mb-6">
			<!-- „Gebühren & Schäden" heißt der Reiter; die Liste darunter nennt, was sie zählt. -->
			<h3 class="text-title-medium text-on-surface-variant">
				{anzahlText(gebuehren.length, 'Forderung', 'Forderungen')}
			</h3>
			{#if bescheidMoeglich}
				<Button variant="tonal" onclick={() => (bescheidOffen = true)}>
					<Icon name="description" />
					Bescheid erstellen
				</Button>
			{/if}
		</div>

		<div class="space-y-4">
			{#each gebuehren as f (f.id)}
				<div class="border-b border-outline-variant py-4 flex items-start justify-between gap-4">
					<div class="flex flex-col gap-1 min-w-0">
						<h4 class="text-on-surface truncate text-title-medium">
							{f.titel || f.beschreibung}
						</h4>
						<!-- Töne wie bei den Bescheiden darunter: erledigt grün, abgeschlossen neutral. -->
						<div class="flex flex-wrap items-center gap-2">
							<StatusChip text={euro(f.betrag)} />
							<StatusChip text={formatDatum(f.erstellt_am)} />
							{#if f.storniert_am}
								<StatusChip text="storniert" />
							{:else if f.ist_bezahlt}
								<StatusChip ton="erfolg" text="bezahlt" />
							{:else}
								<StatusChip ton="fehler" text="offen" />
							{/if}
						</div>
						{#if f.titel}
							<p class="text-sm text-on-surface-variant mt-1">{f.beschreibung}</p>
						{/if}
						{#if f.stornierungsgrund}
							<p class="text-sm text-on-surface-variant mt-1 italic">
								Grund: {f.stornierungsgrund}
							</p>
						{/if}
					</div>

					{#if rechte.forderungen && !f.ist_bezahlt}
						<div class="flex items-center gap-2 shrink-0">
							<Button
								variant="tonal"
								onclick={() => erledige(`/api/schadensfaelle/${f.id}/bezahlt`, 'Zahlung verbucht')}
								disabled={laeuft}
							>
								<Icon name="check_circle" />
								Bezahlt
							</Button>
							<Button variant="danger" onclick={() => (stornoFall = f)} disabled={laeuft}>
								<Icon name="block" />
								Stornieren
							</Button>
						</div>
					{/if}
				</div>
			{/each}
		</div>
	</div>
{/if}

{#if bescheidOffen}
	<BescheidDialog
		{schuelerId}
		ebene="darueber"
		onclose={() => (bescheidOffen = false)}
		onErstellt={() => onChanged?.()}
	/>
{/if}

{#if stornoFall}
	<!-- Ebene „darueber": aus der Schülerakte heraus, die selbst ein Overlay ist. -->
	<Dialog open={true} onclose={schliesseStorno} ebene="darueber" beschriftetDurch="storno-titel">
		<div class="p-6">
			<h3 id="storno-titel" class="dialog-titel mb-2">Gebühr wirklich stornieren?</h3>
			<p class="text-sm text-on-surface-variant mb-4">
				<strong>{euro(stornoFall.betrag)}</strong> für
				<strong>{stornoFall.titel || stornoFall.beschreibung}</strong> werden erlassen. Der Vorgang wird
				mit Begründung im Protokoll festgehalten.
			</p>

			<Pflichthinweis />
			<Feld
				id="storno-grund"
				etikett="Stornierungsgrund"
				bind:value={stornoGrund}
				data-nimmt-scan="text"
				placeholder="z. B. Buch wiedergefunden, Kulanzentscheidung …"
				aria-required="true"
				ungueltig={grundFehlt}
				hint={grundFehlt ? 'Bitte den Stornierungsgrund eintragen' : ''}
			/>

			<div class="flex justify-end gap-2 mt-6">
				<Button variant="ghost" onclick={schliesseStorno}>Abbrechen</Button>
				<Button variant="danger" onclick={storniere} disabled={laeuft}>
					<Icon name="receipt_long" />
					Stornieren
				</Button>
			</div>
		</div>
	</Dialog>
{/if}
