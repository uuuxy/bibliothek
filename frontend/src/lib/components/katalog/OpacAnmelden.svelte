<script>
	/**
	 * @component OpacAnmelden — mit dem Schülerkonto beginnt der Katalog hier: die Anmeldung mit dem
	 * Benutzernamen und dem Passwort des Schulportals.
	 */
	import { onMount } from 'svelte';
	import AnmeldeKarte from '../auth/AnmeldeKarte.svelte';
	import NeueFassung from '../layout/NeueFassung.svelte';
	import { DEMO_ZUGANG } from './beispielkonto.js';
	import { ABMELDEN_NACH_MS } from './eigenesKonto.svelte.js';
	import { schule } from '../../stores/schule.svelte.js';
	import { nachLeerlauf } from '../../utils/leerlauf.js';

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
	const untertitel = $derived(
		eigenes.vorhaben
			? `Mit deinen Zugangsdaten vom Schulportal, um „${eigenes.vorhaben.titel}“ vorzumerken`
			: 'Zum Katalog mit deinen Zugangsdaten vom Schulportal'
	);
	onMount(() => fokussiere('konto-benutzername'));

	// Was jemand stehen lässt, gilt dem Nächsten am Rechner nicht.
	$effect(() => {
		if (benutzername || passwort || eigenes.fehler || eigenes.vorhaben) {
			return nachLeerlauf(ABMELDEN_NACH_MS, () => {
				benutzername = passwort = '';
				verlangt = false;
				eigenes.beende();
			});
		}
	});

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

<AnmeldeKarte
	{untertitel}
	bind:name={benutzername}
	bind:passwort
	namensfeld={{
		id: 'konto-benutzername',
		etikett: 'Benutzername',
		autocomplete: 'username',
		ungueltig: nameFehlt,
		hint: nameFehlt ? 'Bitte deinen Benutzernamen eintragen' : ''
	}}
	passwortId="konto-passwort"
	{passwortFehlt}
	laeuft={eigenes.laeuft}
	fehler={meldung}
	onsubmit={absenden}
	onscan={() => (gescannt = true)}
>
	{#snippet davor()}<NeueFassung />{/snippet}
	{#if schule.schueleransicht}
		<div class="space-y-1.5 text-center text-sm">
			<p class="text-on-surface">Benutzername {DEMO_ZUGANG}, Passwort {DEMO_ZUGANG}</p>
			<p class="text-on-surface-variant">Nur zur Demo, im normalen Programm nicht zu sehen</p>
		</div>
	{/if}
</AnmeldeKarte>
