<script>
	import { omniboxStore } from '../../stores/omnibox.svelte.js';
	import { authStore } from '../../stores/authStore.svelte.js';
	import { schuelerRechte } from '../leser/schuelerRechte.js';
	import { apiClient, leseApiFehler } from '../../apiFetch.js';
	import Button from '../ui/Button.svelte';
	import Icon from '../ui/Icon.svelte';
	import { erzeugeDialogAnfrage } from '../ui/dialogAnfrage.svelte.js';
	import { escapeSchliesst } from '../ui/escapeSchliesst.js';
	import { fokusFalle } from '../ui/fokusFalle.js';

	/** @type {{ onReload: () => void }} */
	let { onReload } = $props();

	// Jeder Knopf folgt dem Recht seiner Tür: PATCH …/lock verlangt lock_students, und
	// override_block wirkt am Server nur mit override_warnings (internal/api/theke/eingabe.go). Ohne
	// das Recht verwürfe der Server den Klick, und der Dialog käme wieder. Sichtbarkeit = Recht,
	// nicht Rolle (frontend-hygiene-rechte.test.js).
	const rechte = $derived(schuelerRechte(authStore.currentUser));

	// Das Merkmal des Servers entscheidet, was der Dialog anbietet:
	// Eine Sperre am Leser — von Hand oder die der Ehemaligen — lässt sich nicht übergehen,
	// nur aufheben; ein Hinweis (offene Forderung, überfällige Medien) einmalig übergehen.
	// Wie die bisherige Bibliothekssoftware: Einen gesperrten Leser hebt man in den Leserdaten auf, Hinweise wie das
	// Gebührenlimit übersteuert man im Verleih. Höchstens zwei Aktionen, die bestätigende
	// oben (M3, Dialogs: „Dialogs should contain a maximum of two actions").
	const amLeser = $derived(omniboxStore.sperrHinweis?.art === 'leser');
	const darf = $derived(amLeser ? rechte.sperren : rechte.hinweisUebergehen);
	let fehler = $state('');

	// Der erste Fokus steht auf „Abbrechen", wie im BestaetigungsDialog bei einer gefährlichen
	// Frage: Ein Handscanner tippt blind und schickt nach jedem Scan ein Enter. Stünde der
	// Fokus auf der Aktion, höbe ein Scan bei offenem Dialog die Sperre auf oder überginge den
	// Hinweis. M3 lässt den Fokus auf das erste Element fallen; im Standard-Aufbau steht dort
	// die abbrechende Aktion, im gestapelten hier die bestätigende.
	/** @type {HTMLButtonElement | undefined} */
	let abbruchKnopf = $state();
	$effect(() => {
		if (!omniboxStore.sperrHinweis) return;
		// Der Dialog rendert im selben Tick; der Fokus braucht das fertige DOM.
		queueMicrotask(() => abbruchKnopf?.focus());
	});

	function schliessen() {
		omniboxStore.sperrHinweis = null;
		fehler = '';
	}

	/** Den Scan wiederholen; mit uebergehen als override_block. @param {boolean} uebergehen */
	function nochmal(uebergehen) {
		const q = omniboxStore.sperrHinweis?.query;
		schliessen();
		if (!q) return;
		omniboxStore.eingabe = q;
		omniboxStore.fuehreAktionAus(null, onReload, uebergehen);
	}

	// Aufheben über dieselbe Tür wie der Knopf in der Akte (PATCH …/lock, mit Protokoll).
	// Danach geht der Scan ohne Übergehen durch. Scheitert es, steht der Grund im Dialog
	// (M3: Fehler der bestätigenden Aktion erscheinen im Dialog). Nach „Abbrechen“ meldet die
	// Snackbar das Ergebnis: Der Dialog zeigt dann womöglich schon den Hinweis zum nächsten Leser.
	const anfrage = erzeugeDialogAnfrage(() => Boolean(omniboxStore.sperrHinweis));
	async function hebeSperreAuf() {
		const leser = omniboxStore.aktiverLeser;
		if (!leser?.id) return;
		fehler = '';
		const lauf = anfrage.beginne();
		const imDialog = (/** @type {string} */ text) => (fehler = text);
		try {
			const res = await apiClient.patch(`/api/admin/students/${leser.id}/lock`, {
				is_locked: false
			});
			if (!res.ok) {
				const grund = await leseApiFehler(res, 'Die Sperre ließ sich nicht aufheben');
				return lauf.fehler(grund, imDialog);
			}
			const neu = await res.json();
			leser.is_manually_blocked = neu.is_manually_blocked;
			leser.ist_gesperrt = neu.ist_gesperrt;
			lauf.erfolg(`Sperre für ${leser.vorname} ${leser.nachname} aufgehoben`);
			if (lauf.nochOffen()) nochmal(false);
		} catch (e) {
			console.error(e);
			lauf.fehler('Netzwerkfehler', imDialog);
		}
	}
</script>

{#if omniboxStore.sperrHinweis}
	<!-- Der rote Schleier gehört zum Alarm: der dunkelste Ton der Fehlerfarbe statt des
	     schwarzen scrim. -->
	<div
		class="fixed inset-0 bg-scrim-alarm/80 backdrop-blur-sm z-100 flex items-center justify-center p-4"
	>
		<!-- alertdialog + Fokusfalle: Der Alarm unterbricht die Theke — der
		     Screenreader liest ihn sofort, Tab bleibt drin, Escape gibt den Fokus ans
		     Scanfeld zurück. -->
		<div
			role="alertdialog"
			aria-modal="true"
			aria-labelledby="omnibox-block-titel"
			class="bg-surface-container-lowest rounded-3xl p-8 max-w-md w-full max-h-full overflow-y-auto text-center shadow-level3 border-4 border-error"
			{@attach fokusFalle}
			{@attach escapeSchliesst(schliessen)}
		>
			<Icon name="block" groesse={48} class="text-error mx-auto mb-4 block" />
			<h2 id="omnibox-block-titel" class="text-2xl text-error mb-2">Ausleihe blockiert</h2>
			<p class="text-on-surface-variant font-medium mb-6">{omniboxStore.sperrHinweis.message}</p>

			<div class="space-y-3">
				{#if fehler}
					<p role="alert" class="text-sm text-error">{fehler}</p>
				{/if}
				{#if !darf}
					<p class="text-sm text-on-surface-variant">
						{amLeser
							? 'Aufheben braucht das Recht „Ausleihsperre setzen und aufheben“'
							: 'Übergehen braucht das Recht „Hinweise an der Theke übergehen“'}
					</p>
				{/if}
				<!-- Nebeneinander steht „Abbrechen“ links wie in jeder Rückfrage, untereinander die Aktion oben (M3
				     Dialogs: „Don’t place dismissive actions to the right of confirming actions“). -->
				<div class="flex flex-wrap-reverse justify-center gap-2 pt-2">
					<Button variant="ghost" size="lg" bind:element={abbruchKnopf} onclick={schliessen}>
						Abbrechen
					</Button>
					{#if darf && amLeser}
						<Button variant="success" size="lg" onclick={hebeSperreAuf}>Sperre aufheben</Button>
					{:else if darf}
						<Button variant="danger-solid" size="lg" onclick={() => nochmal(true)}>
							Einmalig ignorieren
						</Button>
					{/if}
				</div>
			</div>
		</div>
	</div>
{/if}
