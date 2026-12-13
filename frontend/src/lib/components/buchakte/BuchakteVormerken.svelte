<!-- @component BuchakteVormerken — „+ Schüler vormerken" im Reiter Vormerkungen: Schüler suchen,
     Notiz, Auswählen. Die Liste darunter führt BuchakteVormerkungen. -->
<script>
	import { apiFetch, apiClient, leseApiFehler } from '../../apiFetch.js';
	import { melde } from '../../../inventur/lib/store.svelte.js';
	import { authStore } from '../../stores/authStore.svelte.js';
	import { schuelerRechte } from '../leser/schuelerRechte.js';
	import { sucheSchuelerFuerVormerkung } from './vormerkungSchuelersuche.js';
	import { fehlertext } from '../../utils/fehlertext.js';
	import Button from '../ui/Button.svelte';
	import Feld from '../ui/Feld.svelte';
	import Suchfeld from '../ui/Suchfeld.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import Icon from '../ui/Icon.svelte';
	import { erzeugeDialogAnfrage } from '../ui/dialogAnfrage.svelte.js';

	/** @type {{ vormerkungen: any[], titel: any }} */
	let { vormerkungen = $bindable(), titel } = $props();

	let isAdding = $state(false);
	let suche = $state('');
	let treffer = $state.raw(/** @type {any[]} */ ([]));
	let isSearching = $state(false);
	let suchFehler = $state('');
	// Wozu die letzte Suche geantwortet hat. Steht im Feld etwas anderes, ist danach noch nicht
	// gesucht, und „Keine Schüler gefunden“ wäre geraten.
	let gesucht = $state('');
	let notiz = $state('');
	// Die Schülersuche läuft über die Schülerdatei (GET /api/schueler?q=), also gilt deren
	// Recht — dasselbe, das der Server an der Route verlangt (schuelerRechte.js).
	const rechte = $derived(schuelerRechte(authStore.currentUser));
	// Der Schüler, dessen Vormerkung gerade angelegt wird. Ein zweiter Klick vor der Antwort
	// schickte eine zweite Anfrage, und nach „Erfolgreich vorgemerkt" stand „bereits vorgemerkt".
	/** @type {string | null} */
	let legtAn = $state(null);

	// Enter im Feld sucht auch, während eine Suche läuft: Nur die jüngste schreibt.
	let suchNr = 0;
	async function sucheLeser() {
		const nr = ++suchNr;
		treffer = [];
		suchFehler = '';
		gesucht = '';
		const text = suche;
		isSearching = !!text.trim();
		if (!isSearching) return;
		try {
			const gefunden = await sucheSchuelerFuerVormerkung(text);
			if (nr !== suchNr) return;
			treffer = gefunden;
			gesucht = text;
		} catch (e) {
			if (nr === suchNr) suchFehler = fehlertext(e);
		} finally {
			if (nr === suchNr) isSearching = false;
		}
	}

	// Ohne Suchtext leert sucheLeser die Treffer, und eine Antwort, die noch unterwegs ist, gilt nicht mehr.
	function leereBeiLeeremFeld() {
		if (!suche.trim()) sucheLeser();
	}

	/** Nach dem Anlegen und mit „Abbrechen“: Das nächste Öffnen beginnt ohne Suche und Notiz. */
	function schliesse() {
		isAdding = false;
		suche = '';
		notiz = '';
		sucheLeser();
	}

	const anfrage = erzeugeDialogAnfrage(() => true);
	const NACHLADEN_GESCHEITERT = 'Vormerkung angelegt, die Liste konnte nicht neu geladen werden';
	/** @param {string} studentId */
	async function legeVormerkungAn(studentId) {
		if (legtAn) return;
		legtAn = studentId;
		const { nochOffen } = anfrage.beginne();
		try {
			const res = await apiClient.post('/api/vormerkungen', {
				titel_id: titel.id,
				schueler_id: studentId,
				notiz
			});
			if (res.ok) {
				melde('Erfolgreich vorgemerkt', 'success');
				schliesse();
				const listenAntwort = await apiFetch(`/api/vormerkungen?titel_id=${titel.id}`);
				// Angelegt ist angelegt — schweigt die Liste, legt jemand sie ein zweites Mal an.
				if (!listenAntwort.ok) {
					melde(`${NACHLADEN_GESCHEITERT}: ${await leseApiFehler(listenAntwort)}`, 'error');
					return;
				}
				const liste = await listenAntwort.json();
				// Steht inzwischen ein anderer Titel da, gehört diese Liste nicht in seine Akte.
				if (nochOffen()) vormerkungen = liste;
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
		{isAdding ? 'Abbrechen' : 'Schüler vormerken'}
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
			<!-- Flex statt Raster: Die Suche trägt neben sich einen Knopf, die Notiz nicht. -->
			<div class="flex flex-col sm:flex-row items-end gap-4">
				<!-- Ein Formular wie im Dialog „Neue Auflage“: Enter und der Knopf suchen, auch während eine
				     Suche läuft (der Knopf bleibt dafür frei; sonst schickte Enter nichts ab). -->
				<form
					class="flex flex-1 w-full items-end gap-2"
					onsubmit={(e) => {
						e.preventDefault();
						sucheLeser();
					}}
				>
					<Suchfeld
						id="student-search-input"
						etikett="Schüler suchen"
						bind:wert={suche}
						oninput={leereBeiLeeremFeld}
						platzhalter="Name oder Ausweisnummer"
						klasse="flex-1"
					/>
					<Button type="submit" variant="secondary">
						{isSearching ? 'Wird gesucht …' : 'Suchen'}
					</Button>
				</form>
				<Feld
					id="notiz-input"
					etikett="Interne Notiz"
					bind:value={notiz}
					placeholder="z. B. Braucht es dringend für Referat"
					class="flex-1 w-full"
				/>
			</div>

			{#if treffer.length > 0}
				<div
					class="mt-4 border border-outline-variant rounded-xl overflow-hidden bg-surface-container-lowest"
				>
					{#each treffer as r, _i (_i)}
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
			{:else if suchFehler}
				<p role="alert" class="text-sm text-error mt-2">{suchFehler}</p>
			{:else if gesucht && gesucht === suche}
				<p class="text-sm text-on-surface-variant mt-2">Keine Schüler gefunden</p>
			{/if}
		{/if}
	</div>
{/if}
