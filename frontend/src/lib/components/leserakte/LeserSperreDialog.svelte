<!-- @component LeserSperreDialog — Ausleihe eines Schülers sperren oder freigeben.
     Kopfzeile und Schließen-Knopf stellt Dialog.svelte. -->
<script>
	import { tick } from 'svelte';
	import { apiClient, leseApiFehler } from '../../apiFetch.js';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import Icon from '../ui/Icon.svelte';
	import Dialog from '../ui/Dialog.svelte';
	import Button from '../ui/Button.svelte';
	import Feld from '../ui/Feld.svelte';
	import Pflichthinweis from '../ui/Pflichthinweis.svelte';
	import { ausleiheGesperrt } from '../leser/sperrStatus.js';
	import { erzeugeDialogAnfrage } from '../ui/dialogAnfrage.svelte.js';

	/** @type {{ open: boolean, leser: any, onsuccess: (updatedProfile: any) => void }} */
	let { open = $bindable(false), leser, onsuccess } = $props();

	let laeuft = $state(false);
	let reason = $state('');

	// Aufheben, sobald eine Sperre am Leser besteht — von Hand oder die der Ehemaligen; die Tür
	// nimmt beide weg (internal/api/leser/leser_sperre.go). Dasselbe Prädikat wie der
	// Knopf, der dieses Fenster öffnet (LeserKontoStatus).
	let gesperrt = $derived(ausleiheGesperrt(leser));
	// Beim Sperren (nicht beim Entsperren) ist ein Grund Pflicht — deckt sich mit dem
	// Backend-Check und dem DB-Constraint chk_schueler_block_reason.
	let wirdGesperrt = $derived(leser && !gesperrt);
	// Ein fehlender Grund steht am Feld (M3 Dialogs: „Errors about the dialog fields should always
	// appear inline where they occur"), eine Ablehnung des Servers in einem Dialog darüber.
	let verlangt = $state(false);
	const grundFehlt = $derived(verlangt && wirdGesperrt && reason.trim() === '');

	// Das Modal bleibt (via bind:open) dauerhaft gemountet, der State überlebt also das
	// Schließen. Ohne diesen Reset blitzte beim nächsten Öffnen — ggf. für einen anderen
	// Schüler — die alte Fehlermeldung und der alte Grund kurz auf.
	$effect(() => {
		if (!open) {
			reason = '';
			verlangt = false;
		}
	});

	const anfrage = erzeugeDialogAnfrage(() => open);
	async function bestaetige() {
		if (!leser) return;
		if (wirdGesperrt && reason.trim() === '') {
			verlangt = true;
			await tick();
			document.getElementById('sperre-grund')?.focus();
			return;
		}
		const name = `${leser.vorname} ${leser.nachname}`;
		const sperren = !gesperrt;
		const titel = sperren ? 'Nicht gesperrt' : 'Sperre nicht aufgehoben';
		laeuft = true;
		const lauf = anfrage.beginne();
		try {
			const res = await apiClient.patch(`/api/admin/students/${leser.id}/lock`, {
				is_locked: sperren,
				reason: reason.trim()
			});

			if (res.ok) {
				const updated = await res.json();
				lauf.erfolg(sperren ? `Ausleihe für ${name} gesperrt` : `Sperre für ${name} aufgehoben`);
				onsuccess(updated);
				if (lauf.nochOffen()) open = false;
			} else {
				lauf.scheitert(
					await leseApiFehler(res, 'Fehler beim Aktualisieren der Sperre'),
					titel,
					bestaetige
				);
			}
		} catch {
			lauf.scheitert('Netzwerkfehler beim Aktualisieren der Sperre', titel, bestaetige);
		} finally {
			laeuft = false;
		}
	}
</script>

<Dialog {open} onclose={() => (open = false)} beschriftetDurch="sperre-titel">
	{#snippet header()}
		<h3 id="sperre-titel" class="dialog-titel flex items-center gap-2">
			{#if gesperrt}
				<Icon name="lock_open" class="text-success" />
				Sperre aufheben
			{:else}
				<Icon name="lock" class="text-error" />
				Ausleihe sperren
			{/if}
		</h3>
	{/snippet}

	<div class="px-6 py-6 text-on-surface-variant space-y-4">
		<p class="text-sm font-medium leading-relaxed">
			<span class="text-on-surface text-body-medium-emphasized">
				{leser?.vorname}
				{leser?.nachname}
			</span>
			{gesperrt
				? 'kann danach wieder ausleihen.'
				: 'kann danach nichts ausleihen, bis die Sperre aufgehoben ist.'}
		</p>

		{#if wirdGesperrt}
			<Pflichthinweis />
			<Feld
				id="sperre-grund"
				bind:value={reason}
				etikett="Grund der Sperre"
				data-nimmt-scan="text"
				aria-required="true"
				ungueltig={grundFehlt}
				hint={grundFehlt ? 'Bitte den Grund der Sperre eintragen' : ''}
				mehrzeilig
				zeilen={2}
				disabled={laeuft}
				placeholder="z. B. wiederholt Bücher nicht zurückgegeben"
			/>
		{/if}
	</div>

	<div class="px-6 pb-6 flex flex-wrap-reverse justify-end gap-2">
		<Button variant="ghost" onclick={() => (open = false)}>Abbrechen</Button>
		<Button variant={gesperrt ? 'success' : 'danger-solid'} onclick={bestaetige} disabled={laeuft}>
			{#if laeuft}
				<Ladekreis size="sm" farbe="aktuell" />
				Wird verarbeitet …
			{:else}
				Bestätigen
			{/if}
		</Button>
	</div>
</Dialog>
