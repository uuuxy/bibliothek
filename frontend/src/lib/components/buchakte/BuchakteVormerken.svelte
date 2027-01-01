<!-- @component BuchakteVormerken — „+ Für Schüler reservieren" im Reiter Reservierungen: Schüler suchen,
     Notiz, Auswählen. Die Liste darunter führt BuchakteVormerkungen; nach dem Anlegen lädt sie über
     `onangelegt` neu. -->
<script>
	import { onDestroy } from 'svelte';
	import { apiClient, leseApiFehler } from '../../apiFetch.js';
	import { melde } from '../../../inventur/lib/store.svelte.js';
	import { authStore } from '../../stores/authStore.svelte.js';
	import { schuelerRechte } from '../leser/schuelerRechte.js';
	import { erzeugeSchuelersuche, MAX_TREFFER } from './vormerkungSchuelersuche.js';
	import { formatZahl } from '../../utils/format.js';
	import Button from '../ui/Button.svelte';
	import Feld from '../ui/Feld.svelte';
	import Suchfeld from '../ui/Suchfeld.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import Icon from '../ui/Icon.svelte';

	/** @type {{ titel: any, onangelegt: () => void }} */
	let { titel, onangelegt } = $props();

	let isAdding = $state(false);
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

	/** Nach dem Anlegen und mit „Abbrechen“: Das nächste Öffnen beginnt ohne Suche und Notiz. */
	function schliesse() {
		isAdding = false;
		notiz = '';
		s.zuruecksetzen();
	}

	/** @param {string} studentId */
	async function legeVormerkungAn(studentId) {
		if (legtAn) return;
		legtAn = studentId;
		try {
			const res = await apiClient.post('/api/vormerkungen', {
				titel_id: titel.id,
				schueler_id: studentId,
				notiz
			});
			if (res.ok) {
				melde('Erfolgreich reserviert', 'success');
				schliesse();
				onangelegt();
			} else {
				melde(await leseApiFehler(res, 'Fehler beim Hinzufügen'), 'error');
			}
		} catch {
			melde('Netzwerkfehler', 'error');
		} finally {
			legtAn = null;
		}
	}
</script>

<!-- Vorn bei der Liste wie „<Sache> anlegen“ (ARCHITEKTUR 5.3), das Plus als Symbol. -->
<div class="flex">
	<Button onclick={() => (isAdding ? schliesse() : (isAdding = true))}>
		{#if !isAdding}<Icon name="add" />{/if}
		{isAdding ? 'Abbrechen' : 'Für Schüler reservieren'}
	</Button>
</div>

{#if isAdding}
	<div class="p-5 bg-surface border border-outline-variant rounded-xl space-y-4 animate-fade-in">
		{#if !rechte.einsehen}
			<!-- Sichtbar statt still: Ein fehlendes Suchfeld sähe wie ein Fehler aus. -->
			<p class="text-sm text-on-surface-variant">
				Die Suche nach Schülern braucht das Recht „Leserdatei anzeigen“
			</p>
		{:else}
			<!-- Unten bündig: Nur die Notiz trägt ihr Etikett über dem Feld. -->
			<div class="flex flex-col sm:flex-row items-end gap-4">
				<Suchfeld
					id="student-search-input"
					etikett="Schüler suchen"
					bind:wert={s.suche}
					oninput={s.tippen}
					platzhalter="Name oder Ausweisnummer"
					klasse="flex-1 w-full"
				/>
				<Feld
					id="notiz-input"
					etikett="Interne Notiz"
					bind:value={notiz}
					placeholder="z. B. Braucht es dringend für Referat"
					class="flex-1 w-full"
				/>
			</div>

			{#if s.treffer.length > 0}
				<div
					class="mt-4 border border-outline-variant rounded-xl overflow-hidden bg-surface-container-lowest"
				>
					{#if s.treffer.length > MAX_TREFFER}
						<p class="px-3 pt-3 pb-1 text-title-small text-on-surface-variant">
							Schüler · {MAX_TREFFER} von {formatZahl(s.treffer.length)}
						</p>
					{/if}
					<!-- Nach der Kennung: Tauscht die Liste zwischen Drücken und Loslassen, zählt der Klick nicht
					     für das Kind, das an dieselbe Stelle rückt. -->
					{#each s.treffer.slice(0, MAX_TREFFER) as r (r.id)}
						<div
							class="flex items-center justify-between p-3 border-b border-outline-variant last:border-0"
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
				<p role="alert" class="text-sm text-error mt-2">{s.fehler}</p>
			{:else if s.ohneTreffer}
				<p class="text-sm text-on-surface-variant mt-2">Keine Schüler gefunden</p>
			{/if}
		{/if}
	</div>
{/if}
