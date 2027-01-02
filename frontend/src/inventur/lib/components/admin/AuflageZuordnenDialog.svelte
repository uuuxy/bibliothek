<!-- @component AuflageZuordnenDialog — eine andere Auflage desselben Buchs zuordnen.
     Aufbau wie SchuelerZusammenfuehrenDialog: suchen, wählen,
     bestätigen. Material 3, Dialogs: „Dialogs should contain a maximum of two actions" — eine
     bestätigende und eine abbrechende; „Disable confirming actions until a choice is made.
     Dismissive actions are never disabled." Die Regeln stehen im Server
     (internal/repository/auflagen.go); der Dialog bietet nur an, was dort durchgeht. -->
<script>
	import { apiClient, apiFetch, leseApiFehler } from '../../../../lib/apiFetch.js';
	import { melde } from '$lib/store.svelte.js';
	import { fehlertext } from '../../../../lib/utils/fehlertext.js';
	import Dialog from '../../../../lib/components/ui/Dialog.svelte';
	import Button from '../../../../lib/components/ui/Button.svelte';
	import Suchfeld from '../../../../lib/components/ui/Suchfeld.svelte';
	import AuflagenZeile from './AuflagenZeile.svelte';
	import { erzeugeAuflagenSuche } from './auflagenSuche.svelte.js';
	import { erzeugeDialogAnfrage } from '../../../../lib/components/ui/dialogAnfrage.svelte.js';
	import { auflagenBeschriftung } from '../../../../lib/utils/auflagenText.js';

	/** @type {{ open: boolean, titelId: string, bekannte: string[], onZugeordnet: (auflagen: any[]) => void }} */
	let { open = $bindable(false), titelId, bekannte, onZugeordnet } = $props();

	/** @type {any | null} */
	let gewaehlt = $state(null);
	// Wie viele Auflagen das Buch des gewählten Titels schon hat: Hat er selbst welche,
	// kommen sie alle mit — das soll vor dem Klick dastehen, nicht danach. -1 heißt: Die
	// Nachfrage ist gescheitert; dann sagt der Dialog das, statt „keine" zu behaupten.
	let mitgebracht = $state(0);
	let laeuft = $state(false);
	const s = erzeugeAuflagenSuche(() => bekannte);
	// Scheitert das Zuordnen, sagt es ein eigener Dialog, M3 Dialogs: „General errors such as network
	// issues preventing saving or submitting should appear in a basic dialog when the confirming
	// action fails.“
	const anfrage = erzeugeDialogAnfrage(() => open);

	// Zurückgesetzt wird beim Öffnen wie beim Schließen — sonst stünde beim nächsten Titel
	// der vorige Treffer da (dieselbe Regel wie im Zusammenführen-Dialog).
	$effect(() => {
		if (open) leeren();
		return leeren;
	});

	function leeren() {
		s.zuruecksetzen();
		gewaehlt = null;
		mitgebracht = 0;
	}

	/** @param {any} t */
	async function waehle(t) {
		gewaehlt = t;
		mitgebracht = 0;
		try {
			const res = await apiFetch(`/api/buecher/titel/${t.id}/auflagen`);
			const anzahl = res.ok ? ((await res.json()).auflagen ?? []).length : -1;
			if (gewaehlt === t) mitgebracht = anzahl;
		} catch {
			if (gewaehlt === t) mitgebracht = -1;
		}
	}

	async function zuordnen() {
		if (!gewaehlt || laeuft) return;
		laeuft = true;
		// „Abbrechen“ leert die Wahl, während die Anfrage läuft; ihre Antwort gilt dieser.
		const wahl = gewaehlt;
		const lauf = anfrage.beginne();
		try {
			const res = await apiClient.post(`/api/buecher/titel/${titelId}/auflagen`, {
				titel_id: wahl.id
			});
			if (!res.ok) return lauf.scheitert(await leseApiFehler(res), 'Nicht zugeordnet', zuordnen);
			const antwort = await res.json();
			onZugeordnet(antwort.auflagen ?? []);
			melde(`Zugeordnet: ${auflagenBeschriftung(wahl)}`, 'success');
			if (lauf.nochOffen()) open = false;
		} catch (err) {
			// Ob die Zuordnung ankam, sagt ein Netzfehler nicht. Ein zweiter Klick ordnet nichts
			// doppelt zu (repository.verbindeWerke).
			lauf.scheitert(fehlertext(err), 'Nicht zugeordnet', zuordnen);
		} finally {
			laeuft = false;
		}
	}
</script>

<Dialog {open} onclose={() => (open = false)} size="2xl" beschriftetDurch="auflage-zuordnen-titel">
	{#snippet header()}
		<h3 id="auflage-zuordnen-titel" class="dialog-titel">Andere Auflage zuordnen</h3>
	{/snippet}
	<div class="space-y-5 px-6 py-6 text-on-surface">
		<p class="text-sm text-on-surface-variant">
			Gesucht wird unter den Lernmitteln, auch unter Titeln ohne Exemplar. Jede Auflage bleibt ein
			eigener Titel mit ihrer ISBN und ihren Exemplaren.
		</p>

		{#if !gewaehlt}
			<div class="space-y-2">
				<Suchfeld
					bind:wert={s.suche}
					platzhalter="Titel, ISBN oder Verlag …"
					etikett="Andere Auflage suchen"
					oninput={s.tippen}
					autofokus
				/>
				{#if s.fehler}
					<p role="alert" class="text-body-small-emphasized text-error">{s.fehler}</p>
				{:else if s.treffer.length > 0}
					<ul
						class="max-h-72 divide-y divide-outline-variant overflow-y-auto rounded-xl border border-outline-variant"
					>
						{#each s.treffer as t (t.id)}
							<li>
								<button
									type="button"
									class="w-full cursor-pointer px-3 py-2 text-left"
									onclick={() => waehle(t)}
								>
									<AuflagenZeile
										auflage={t.auflage}
										erscheinungsjahr={t.erscheinungsjahr}
										titel={t.title}
										isbn={t.isbn}
										verlag={t.verlag}
										gesamt={t.gesamt}
										verfuegbar={t.verfuegbar}
										imZulauf={t.imZulauf}
									/>
								</button>
							</li>
						{/each}
					</ul>
				{:else if s.ohneTreffer}
					<p class="text-xs text-on-surface-variant">Kein Lernmittel gefunden</p>
				{/if}
			</div>
		{:else}
			<div class="flex items-center gap-3 rounded-lg border border-outline-variant p-3">
				<AuflagenZeile
					auflage={gewaehlt.auflage}
					erscheinungsjahr={gewaehlt.erscheinungsjahr}
					titel={gewaehlt.title}
					isbn={gewaehlt.isbn}
					verlag={gewaehlt.verlag}
					gesamt={gewaehlt.gesamt}
					verfuegbar={gewaehlt.verfuegbar}
					imZulauf={gewaehlt.imZulauf}
				/>
				<Button variant="ghost" size="sm" onclick={() => (gewaehlt = null)}>Andere wählen</Button>
			</div>
			{#if mitgebracht > 1}
				<p class="text-sm text-on-surface-variant">
					Dieser Titel ist schon mit {mitgebracht - 1}
					{mitgebracht === 2 ? 'anderen Auflage' : 'anderen Auflagen'} zusammengefasst; alle kommen mit
				</p>
			{:else if mitgebracht < 0}
				<p class="text-sm text-on-surface-variant">
					Ob dieser Titel schon mit anderen Auflagen zusammengefasst ist, ließ sich nicht prüfen.
					Hat er welche, kommen sie mit und stehen danach in der Liste.
				</p>
			{/if}
		{/if}
	</div>

	<div class="flex flex-wrap-reverse justify-end gap-2 px-6 pb-6">
		<Button variant="ghost" onclick={() => (open = false)}>Abbrechen</Button>
		<Button onclick={zuordnen} disabled={!gewaehlt || laeuft}>
			{laeuft ? 'Wird zugeordnet …' : 'Zuordnen'}
		</Button>
	</div>
</Dialog>
