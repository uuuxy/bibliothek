<!-- @component SchuelerZusammenfuehrenDialog — zwei Datensätze, ein Mensch (Umbenennung
     ohne Schüler-ID, Dublette). Der Admin sucht den anderen Datensatz (auch Abgänger und
     Gesperrte) und legt fest, welcher bleibt; Regeln in internal/repository/leser_zusammenfuehren.go,
     Konzept in docs/LUSD.md §5. Kopfzeile und Schließen-Knopf stellt Dialog.svelte. Unter
     „Vielleicht doppelt“ steht der andere fest (vorgeschlagen): ohne Suche, ohne Abwählen. -->
<script>
	import Icon from '../ui/Icon.svelte';
	import { apiClient, leseApiFehler } from '../../apiFetch.js';
	import { snackbars } from '../../stores/snackbars.svelte.js';
	import Button from '../ui/Button.svelte';
	import Suchfeld from '../ui/Suchfeld.svelte';
	import Radio from '../ui/Radio.svelte';
	import ZusammenfuehrenKandidat from './ZusammenfuehrenKandidat.svelte';
	import { erzeugeKandidatenSuche } from './zusammenfuehrenSuche.svelte.js';
	import Dialog from '../ui/Dialog.svelte';
	import { erzeugeDialogAnfrage } from '../ui/dialogAnfrage.svelte.js';
	import { anzahlText } from '../../utils/format.js';

	/** @type {{ open: boolean, leser: any, vorgeschlagen?: any, onMerged: (zielId: string, vonId: string) => void }} */
	let { open = $bindable(false), leser, vorgeschlagen = null, onMerged } = $props();

	/** @type {any | null} */
	let anderer = $state(null);
	/** @type {'dieser' | 'anderer'} */
	let bleibt = $state('dieser');
	let laeuft = $state(false);
	let fehler = $state('');
	// Entprellung, Antwort-Reihenfolge und Fehlerzustand der Suche: zusammenfuehrenSuche.svelte.js.
	const s = erzeugeKandidatenSuche(() => leser.id);

	// Der Dialog bleibt gemountet; ohne Reset blitzte beim nächsten Öffnen der vorige
	// Kandidat auf — für einen anderen Schüler. Zurückgesetzt wird beim ÖFFNEN wie beim
	// SCHLIESSEN (Aufräumfunktion): Nur der Schließ-Reset ließ Timer und laufende Antwort
	// leben, und die schrieb nach dem Reset noch in die Liste.
	$effect(() => {
		if (open) leeren();
		return leeren;
	});

	function leeren() {
		s.zuruecksetzen();
		anderer = vorgeschlagen;
		bleibt = 'dieser';
		fehler = '';
	}

	const anfrage = erzeugeDialogAnfrage(() => open);
	const zeigeFehler = (/** @type {string} */ text) => (fehler = text);

	async function bestaetigen() {
		if (!anderer || laeuft) return;
		laeuft = true;
		fehler = '';
		const von = leser.id;
		const ziel = bleibt === 'dieser' ? leser.id : anderer.id;
		const quelle = bleibt === 'dieser' ? anderer.id : leser.id;
		const lauf = anfrage.beginne();
		try {
			// apiClient.post liefert die Response (apiPost packt sie aus und verschluckt res.ok).
			const res = await apiClient.post(`/api/schueler/${ziel}/zusammenfuehren`, {
				quelle_id: quelle
			});
			if (!res.ok) {
				lauf.fehler(await leseApiFehler(res), zeigeFehler);
				return;
			}
			const erg = await res.json();
			snackbars.addToast(
				`Zusammengeführt: ${erg.vorname} ${erg.nachname}${erg.klasse ? ` aus der ${erg.klasse}` : ''}, ${anzahlText(erg.ausleihen, 'Ausleihe', 'Ausleihen')}, ${anzahlText(erg.schaeden, 'Gebühr', 'Gebühren')}, ${anzahlText(erg.vormerkungen, 'Vormerkung', 'Vormerkungen')} übernommen`,
				'success'
			);
			if (lauf.nochOffen()) open = false;
			onMerged(erg.ziel_id, von);
		} catch {
			lauf.fehler('Netzwerkfehler beim Zusammenführen', zeigeFehler);
		} finally {
			laeuft = false;
		}
	}
</script>

<Dialog {open} onclose={() => (open = false)} size="2xl" beschriftetDurch="zf-titel">
	{#snippet header()}
		<h3 id="zf-titel" class="dialog-titel flex items-center gap-2">
			<Icon name="merge" class="text-primary" />
			Datensatz zusammenführen
		</h3>
	{/snippet}
	<div class="px-6 py-6 space-y-5 text-on-surface">
		<p class="text-sm text-on-surface-variant leading-relaxed">
			Zwei Datensätze für dieselbe Person, etwa nach einer Namensänderung in der LUSD, die der
			Export ohne Schüler-ID nicht wiedererkannt hat. Der bleibende Datensatz behält Kennung und
			Ausweisnummer; Ausleihen, Gebühren, Vormerkungen und Foto des anderen wandern hinüber.
			Stammdaten kommen von dem Datensatz, den die LUSD zuletzt bestätigt hat.
			<strong class="text-body-medium-emphasized">
				Der andere Datensatz wird endgültig gelöscht
			</strong>. Das lässt sich nicht rückgängig machen; Stammdaten und gewanderte Vorgänge stehen
			danach nur noch im Protokoll.
		</p>

		<ZusammenfuehrenKandidat kandidat={leser} etikett="Dieser Datensatz" />

		{#if !vorgeschlagen}
			<div class="space-y-2">
				<Suchfeld
					bind:wert={s.suche}
					platzhalter="Anderen Datensatz nach Name, Klasse oder Ausweisnummer suchen …"
					etikett="Anderen Datensatz suchen"
					oninput={s.tippen}
				/>
				{#if s.fehler}
					<p role="alert" class="text-body-small-emphasized text-error">{s.fehler}</p>
				{:else if s.treffer.length > 0 && !anderer}
					<ul
						class="max-h-56 overflow-y-auto divide-y divide-outline-variant rounded-xl border border-outline-variant"
					>
						{#each s.treffer as k (k.id)}
							<li>
								<button
									type="button"
									class="w-full text-left px-3 py-2 cursor-pointer"
									onclick={() => (anderer = k)}
								>
									<ZusammenfuehrenKandidat kandidat={k} kompakt />
								</button>
							</li>
						{/each}
					</ul>
				{:else if s.ohneTreffer && !anderer}
					<p class="text-xs text-on-surface-variant">Kein anderer Datensatz gefunden</p>
				{/if}
			</div>
		{/if}

		{#if anderer}
			<ZusammenfuehrenKandidat
				kandidat={anderer}
				etikett="Anderer Datensatz"
				onAbwaehlen={vorgeschlagen ? undefined : () => (anderer = null)}
			/>

			<fieldset class="space-y-2">
				<legend class="text-label-medium text-on-surface">Welcher Datensatz bleibt?</legend>
				{#each [{ wert: 'dieser', text: `${leser.vorname} ${leser.nachname}, Ausweis ${leser.barcode_id}` }, { wert: 'anderer', text: `${anderer.vorname} ${anderer.nachname}, Ausweis ${anderer.barcode_id}` }] as w (w.wert)}
					<label class="flex items-center gap-2 text-sm cursor-pointer">
						<Radio name="bleibt" value={w.wert} bind:group={bleibt} />
						<span>{w.text}</span>
					</label>
				{/each}
				<p class="text-xs text-on-surface-variant">
					Faustregel: Es bleibt der Datensatz, dessen Ausweis das Kind in der Hand hat
				</p>
			</fieldset>
		{/if}

		{#if fehler}
			<div
				role="alert"
				class="p-3 bg-error-container text-on-error-container rounded-xl flex gap-2 items-start"
			>
				<Icon name="error" class="mt-0.5" />
				<p class="text-body-small-emphasized leading-tight">{fehler}</p>
			</div>
		{/if}
	</div>

	<div class="px-6 pb-6 flex justify-end gap-2">
		<Button variant="secondary" onclick={() => (open = false)}>Abbrechen</Button>
		<Button variant="danger-solid" onclick={bestaetigen} disabled={!anderer || laeuft}>
			{laeuft ? 'Wird zusammengeführt …' : 'Zusammenführen'}
		</Button>
	</div>
</Dialog>
