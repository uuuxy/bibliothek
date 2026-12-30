<script>
	/**
	 * @component OpacAnmelden — die Anmeldung am Schülerkonto des Katalogs, mit dem Benutzernamen und
	 * dem Passwort des Schulportals.
	 */
	import { onMount } from 'svelte';
	import Button from '../ui/Button.svelte';
	import Feld from '../ui/Feld.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import { DEMO_ZUGANG } from './beispielkonto.js';
	import { schule } from '../../stores/schule.svelte.js';
	import { scanSchutz } from '../../utils/scanErkennung.js';

	/** @type {{ eigenes: ReturnType<typeof import('./eigenesKonto.svelte.js').erzeugeEigenesKonto> }} */
	let { eigenes } = $props();

	let benutzername = $state('');
	let passwort = $state('');
	let verlangt = $state(false);
	let gescannt = $state(false);
	const nameFehlt = $derived(verlangt && !benutzername.trim());
	const passwortFehlt = $derived(verlangt && !passwort);
	const meldung = $derived(
		gescannt ? 'Scan erkannt: Bitte Benutzername und Passwort eintippen' : eigenes.fehler
	);

	/** @param {string} id */
	const fokussiere = (id) => document.getElementById(id)?.focus();
	// Wie bei Google („Anmeldung – Weiter zu Gmail“) sagt die Zeile, was die Anmeldung auslöst: Am
	// Rechner für alle hat das Buch vielleicht jemand anders gewählt.
	const wozu = $derived(eigenes.vorhaben ? `, um „${eigenes.vorhaben.titel}“ vorzumerken` : '');
	// Wer „Vormerken“ getippt hat, steht auf einem Knopf, den es nicht mehr gibt.
	onMount(() => fokussiere('konto-benutzername'));

	/** @param {SubmitEvent} e */
	async function absenden(e) {
		e.preventDefault();
		gescannt = false;
		verlangt = true;
		if (nameFehlt) return fokussiere('konto-benutzername');
		if (passwortFehlt) return fokussiere('konto-passwort');
		verlangt = false;
		await eigenes.anmelden(benutzername.trim(), passwort);
		passwort = '';
	}
</script>

<form
	onsubmit={absenden}
	{@attach scanSchutz(() => (gescannt = true))}
	class="mx-auto flex w-full max-w-md flex-col items-center space-y-6 rounded-3xl bg-surface-container-lowest p-8 shadow-level1"
>
	<div class="w-full space-y-1.5 text-center wrap-break-word">
		<h2 class="text-title-medium text-on-surface">Anmelden</h2>
		<p class="text-sm text-on-surface-variant">Mit deinen Zugangsdaten vom Schulportal{wozu}</p>
	</div>
	<div class="w-full space-y-4">
		<Feld
			id="konto-benutzername"
			etikett="Benutzername"
			autocomplete="username"
			autocapitalize="none"
			spellcheck="false"
			bind:value={benutzername}
			ungueltig={nameFehlt}
			hint={nameFehlt ? 'Bitte deinen Benutzernamen eintragen' : ''}
		/>
		<Feld
			id="konto-passwort"
			etikett="Passwort"
			type="password"
			autocomplete="current-password"
			bind:value={passwort}
			ungueltig={passwortFehlt}
			hint={passwortFehlt ? 'Bitte dein Passwort eintragen' : ''}
		/>
	</div>
	<Button type="submit" size="lg" disabled={eigenes.laeuft} class="w-full sm:w-auto">
		{#if eigenes.laeuft}
			<Ladekreis size="sm" farbe="aktuell" />
			Anmelden …
		{:else}
			Anmelden
		{/if}
	</Button>
	{#if meldung}
		<p role="alert" class="text-center text-body-small-emphasized text-error">{meldung}</p>
	{/if}
	{#if schule.schueleransicht}
		<div class="space-y-1.5 text-center text-sm">
			<p class="text-on-surface">Benutzername {DEMO_ZUGANG}, Passwort {DEMO_ZUGANG}</p>
			<p class="text-on-surface-variant">Nur zur Demo, im normalen Programm nicht zu sehen</p>
		</div>
	{/if}
</form>
