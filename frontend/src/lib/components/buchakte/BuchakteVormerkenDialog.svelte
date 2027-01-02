<!-- @component BuchakteVormerkenDialog — „Für Schüler reservieren“ an einem Titel: Schüler suchen, Notiz, Auswählen.
     Gewählt wird in der Zeile wie in AuflageZuordnenDialog; „Auswählen“ reserviert gleich, deshalb steht
     unten nur „Abbrechen“. Steht nur da, solange es offen ist: Jedes Öffnen beginnt leer. -->
<script>
	import { onDestroy } from 'svelte';
	import { apiClient, leseApiFehler } from '../../apiFetch.js';
	import { melde } from '../../../inventur/lib/store.svelte.js';
	import { authStore } from '../../stores/authStore.svelte.js';
	import { schuelerRechte } from '../leser/schuelerRechte.js';
	import { erzeugeSchuelersuche, MAX_TREFFER } from './vormerkungSchuelersuche.js';
	import { formatZahl } from '../../utils/format.js';
	import { erzeugeDialogAnfrage } from '../ui/dialogAnfrage.svelte.js';
	import Dialog from '../ui/Dialog.svelte';
	import Button from '../ui/Button.svelte';
	import Feld from '../ui/Feld.svelte';
	import Suchfeld from '../ui/Suchfeld.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';

	/** ladeNeu liest die Akte dahinter. @type {{ titel: any, onclose: () => void, ladeNeu: () => void }} */
	let { titel, onclose, ladeNeu } = $props();

	const s = erzeugeSchuelersuche();
	onDestroy(s.zuruecksetzen);
	let notiz = $state('');
	// Die Schülersuche läuft über die Schülerdatei (GET /api/schueler?q=), also gilt deren
	// Recht — dasselbe, das der Server an der Route verlangt (schuelerRechte.js).
	const rechte = $derived(schuelerRechte(authStore.currentUser));
	// Der Schüler, dessen Vormerkung gerade angelegt wird. Ein zweiter Klick vor der Antwort
	// schickte eine zweite Anfrage, und nach „Erfolgreich reserviert" stand „bereits reserviert".
	/** @type {string | null} */
	let legtAn = $state(null);
	// Warum der Server dieses Kind abgelehnt hat; mit der nächsten Suche oder Wahl ist es überholt.
	let abgelehnt = $state('');
	// „Bereits reserviert“ kann meinen, was der erste Versuch angelegt hat, wenn nur seine Antwort
	// verloren ging: Nach einer Ablehnung liest die Akte beim Schließen neu.
	let warAbgelehnt = false;
	function schliesse() {
		onclose();
		if (warAbgelehnt) ladeNeu();
	}

	const anfrage = erzeugeDialogAnfrage(() => true);
	/** @param {string} studentId */
	async function legeVormerkungAn(studentId) {
		if (legtAn) return;
		legtAn = studentId;
		abgelehnt = '';
		const lauf = anfrage.beginne();
		try {
			const res = await apiClient.post('/api/vormerkungen', {
				titel_id: titel.id,
				schueler_id: studentId,
				notiz
			});
			if (res.ok) {
				melde('Erfolgreich reserviert', 'success');
				if (lauf.nochOffen()) onclose();
				ladeNeu();
			} else {
				warAbgelehnt = true;
				lauf.fehler(await leseApiFehler(res, 'Fehler beim Hinzufügen'), (x) => (abgelehnt = x));
			}
		} catch {
			lauf.scheitert('Netzwerkfehler beim Reservieren', 'Nicht reserviert', () =>
				legeVormerkungAn(studentId)
			);
		} finally {
			legtAn = null;
		}
	}
</script>

<Dialog open={true} onclose={schliesse}>
	{#snippet header()}
		<h3 class="dialog-titel">Für Schüler reservieren</h3>
	{/snippet}
	<div class="space-y-4 px-6 py-6">
		<p class="text-sm text-on-surface-variant">{titel.title}</p>
		{#if !rechte.einsehen}
			<!-- Sichtbar statt still: Ein fehlendes Suchfeld sähe wie ein Fehler aus. -->
			<p class="text-sm text-on-surface-variant">
				Die Suche nach Schülern braucht das Recht „Leserdatei anzeigen“
			</p>
		{:else}
			<Suchfeld
				id="student-search-input"
				etikett="Schüler suchen"
				bind:wert={s.suche}
				oninput={() => {
					abgelehnt = '';
					s.tippen();
				}}
				platzhalter="Name oder Ausweisnummer"
			/>
			<Feld
				id="notiz-input"
				etikett="Interne Notiz"
				bind:value={notiz}
				data-nimmt-scan="text"
				placeholder="z. B. Braucht es dringend für Referat"
			/>

			{#if s.treffer.length > 0}
				<!-- Eine lange Liste rollt für sich, „Abbrechen“ bleibt zu sehen. -->
				<div class="max-h-72 overflow-y-auto rounded-xl border border-outline-variant">
					{#if s.treffer.length > MAX_TREFFER}
						<p class="px-3 pt-3 pb-1 text-title-small text-on-surface-variant">
							Schüler · {MAX_TREFFER} von {formatZahl(s.treffer.length)}
						</p>
					{/if}
					<!-- Nach der Kennung: Tauscht die Liste zwischen Drücken und Loslassen, zählt der Klick nicht
					     für das Kind, das an dieselbe Stelle rückt. -->
					{#each s.treffer.slice(0, MAX_TREFFER) as r (r.id)}
						<div
							class="flex items-center justify-between gap-4 border-b border-outline-variant p-3 last:border-0"
						>
							<div>
								<p class="text-on-surface text-body-medium-emphasized">{r.title}</p>
								<p class="text-xs text-on-surface-variant">{r.subtitle}</p>
							</div>
							<!-- Gesperrt, solange eine Vormerkung angelegt wird; der Ladekreis steht nur im
							     gewählten Knopf (M3, Progress indicators). -->
							<Button
								variant="tonal"
								size="sm"
								onclick={() => legeVormerkungAn(r.id)}
								disabled={legtAn !== null}
							>
								{#if legtAn === r.id}
									<Ladekreis size="sm" farbe="aktuell" />
								{/if}
								Auswählen
							</Button>
						</div>
					{/each}
				</div>
			{:else if s.fehler}
				<p role="alert" class="text-sm text-error">{s.fehler}</p>
			{:else if s.ohneTreffer}
				<p class="text-sm text-on-surface-variant">Keine Schüler gefunden</p>
			{/if}
			{#if abgelehnt}
				<p role="alert" class="text-sm text-error">{abgelehnt}</p>
			{/if}
		{/if}
	</div>

	<div class="flex justify-end px-6 pb-6">
		<Button variant="ghost" onclick={schliesse}>Abbrechen</Button>
	</div>
</Dialog>
