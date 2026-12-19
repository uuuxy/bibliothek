<!--
  @component
  AbgangsjahrFeld — das Abgangsjahr eines Lesers, an Ort und Stelle änderbar.

  Beim Schüler ist es das Jahr, in dem er die Schule verlässt, und „Neu berechnen“ leitet es aus
  seiner Klasse ab. Ein Kollege hat eines, wenn er als ehemalig markiert ist (EhemaligKnopf), und
  keine Klasse, aus der es sich berechnen ließe.
-->
<script>
	import Icon from '../ui/Icon.svelte';
	import { apiClient, leseApiFehler } from '../../apiFetch.js';
	import Button from '../ui/Button.svelte';
	import Feld from '../ui/Feld.svelte';
	import { erzeugeDialogAnfrage } from '../ui/dialogAnfrage.svelte.js';
	import { abgangsjahrAm } from './abgangsjahr.js';
	import { istKollegium } from './leserArt.js';

	/** @type {{ leser: any, darfBearbeiten?: boolean }} */
	let { leser = $bindable(), darfBearbeiten = false } = $props();

	let bearbeiten = $state(false);
	let eingabe = $state(0);
	let speichert = $state(false);
	let fehler = $state('');

	function starte() {
		eingabe = leser.abgaenger_jahr;
		fehler = '';
		bearbeiten = true;
	}

	// Die Antwort kommt womöglich erst, wenn das Feld zu ist oder die Akte einen anderen Leser zeigt.
	const anfrage = erzeugeDialogAnfrage(() => bearbeiten);
	async function speichere() {
		const jahr = parseInt(String(eingabe), 10);
		if (isNaN(jahr) || jahr < 2000 || jahr > 2100) {
			fehler = 'Bitte ein Jahr zwischen 2000 und 2100 eingeben';
			return;
		}
		speichert = true;
		fehler = '';
		const { id } = leser;
		const lauf = anfrage.beginne();
		const amFeld = (/** @type {string} */ text) => (fehler = text);
		try {
			const res = await apiClient.patch(`/api/schueler/${id}`, { abgaenger_jahr: jahr });
			if (res.ok) {
				if (leser?.id === id) leser.abgaenger_jahr = jahr;
				if (lauf.nochOffen()) bearbeiten = false;
			} else {
				lauf.fehler(await leseApiFehler(res, 'Fehler beim Speichern'), amFeld);
			}
		} catch {
			lauf.fehler('Netzwerkfehler', amFeld);
		} finally {
			speichert = false;
		}
	}
</script>

{#if darfBearbeiten && bearbeiten}
	<div class="flex items-center gap-2 flex-wrap">
		<Feld
			type="number"
			min="2000"
			max="2100"
			bind:value={eingabe}
			aria-label="Abgangsjahr"
			feld="w-24 text-center"
		/>
		{#if !istKollegium(leser)}
			<Button
				variant="secondary"
				size="sm"
				onclick={() => (eingabe = abgangsjahrAm(leser.klasse, new Date()))}
				data-tip="Automatisch aus Klasse berechnen"
			>
				<Icon name="restart_alt" groesse={18} /> Neu berechnen
			</Button>
		{/if}
		<Button size="sm" onclick={speichere} disabled={speichert}>
			{speichert ? '…' : 'Speichern'}
		</Button>
		<Button
			variant="symbol"
			size="sm"
			aria-label="Abbrechen"
			data-tip="Abbrechen"
			onclick={() => (bearbeiten = false)}
		>
			✕
		</Button>
	</div>
	{#if fehler}<p role="alert" class="text-xs text-error mt-1">{fehler}</p>{/if}
{:else if darfBearbeiten}
	<button
		onclick={starte}
		class="text-body-large-emphasized text-on-surface-variant hover:underline cursor-pointer"
		data-tip="Abgangsjahr bearbeiten"
	>
		Abgang {leser.abgaenger_jahr} ✎
	</button>
{:else}
	<p class="text-body-large-emphasized text-on-surface-variant">Abgang {leser.abgaenger_jahr}</p>
{/if}
