<!-- @component EtikettFachBereich — die Wahl eines ganzen Fachs oder eines Bereichs von
     Exemplarnummern im ersten Schritt der Buch-Etiketten. Beide legen die Exemplare in den
     Druckauftrag (druckWarteschlange) wie der Wareneingang, und von dort druckt der Bogen wie
     sonst. Gesucht wird am Server (GET /api/exemplare/etiketten-auswahl): nur Exemplare im
     Bestand, ein Fach in der Reihenfolge des Regals, ein Bereich nach der Zahl der Nummer. -->
<script>
	import { onMount } from 'svelte';
	import { apiGet } from '../../apiFetch.js';
	import { druckWarteschlange } from '../../stores/druckWarteschlange.svelte.js';
	import Button from '../ui/Button.svelte';
	import Feld from '../ui/Feld.svelte';
	import Select from '../ui/Select.svelte';
	import { normalisiereScan } from '../../utils/scanEinordnen.js';
	import { scanErsetzt } from '../../utils/scanSchutz.js';

	/** @type {{ id: string, bezeichnung: string }[]} */
	let faecher = $state([]);
	let fach = $state('');
	let von = $state('');
	let bis = $state('');
	let laedt = $state(false);
	// Was die letzte Wahl ergab, wenn sie nichts traf. Eine Ablehnung zeigt apiGet als Meldung.
	let hinweis = $state('');
	/** @type {HTMLInputElement | undefined} */
	let bisFeld = $state();

	const bereichVollstaendig = $derived(von.trim() !== '' && bis.trim() !== '');

	onMount(async () => {
		try {
			faecher = (await apiGet('/api/systematics')) || [];
		} catch {
			// apiGet hat die Meldung gezeigt; der Nummernbereich geht auch ohne Fächer.
		}
	});

	/**
	 * Lädt die Exemplare und legt sie in den Druckauftrag.
	 * @param {Record<string, string>} werte
	 * @param {string} keine Hinweis, wenn kein Exemplar zutrifft
	 */
	async function uebernimm(werte, keine) {
		// Von Hand statt URLSearchParams: Die Lint-Regel verlangte sonst die reaktive Variante.
		const abfrage = Object.entries(werte)
			.map(([name, wert]) => `${name}=${encodeURIComponent(wert.trim())}`)
			.join('&');
		laedt = true;
		hinweis = '';
		try {
			const liste = (await apiGet(`/api/exemplare/etiketten-auswahl?${abfrage}`)) || [];
			if (liste.length === 0) hinweis = keine;
			else druckWarteschlange.copies = liste;
		} catch {
			// apiGet hat die Meldung des Servers gezeigt, etwa zu einer Nummer, die keine ist.
		} finally {
			laedt = false;
		}
	}

	function uebernimmBereich() {
		if (!bereichVollstaendig || laedt) return;
		// Wie jedes Scanfeld: Ein Scanner mit US-Tastenbelegung schreibt „Bß00100“ für B-00100.
		uebernimm(
			{ von: normalisiereScan(von), bis: normalisiereScan(bis) },
			'Keine Exemplare mit Nummern in diesem Bereich'
		);
	}
</script>

<div class="grid grid-cols-2 gap-3">
	<div class="space-y-1.5">
		<span class="block text-xs font-medium text-on-surface-variant">Ganzes Fach</span>
		<Select
			bind:value={fach}
			disabled={laedt}
			options={faecher.map((f) => ({ value: f.bezeichnung, label: f.bezeichnung }))}
			onchange={(/** @type {string} */ name) =>
				uebernimm({ fach: name }, `Keine Exemplare im Fach „${name}“`)}
			placeholder="Fach wählen"
			aria-label="Ganzes Fach"
		/>
	</div>
</div>

<!-- Ein Scanner schließt mit Enter ab: Die erste Nummer springt ins zweite Feld, die zweite
     übernimmt. So lässt sich der Bereich auch vom ersten und letzten Buch abscannen. -->
<div class="space-y-1.5">
	<span class="block text-xs font-medium text-on-surface-variant">Nummernbereich</span>
	<div class="flex flex-wrap items-center gap-3">
		<Feld
			bind:value={von}
			aria-label="Erste Nummer"
			feld="w-36"
			{@attach scanErsetzt}
			onkeydown={(/** @type {KeyboardEvent} */ e) => {
				if (e.key === 'Enter') bisFeld?.focus();
			}}
		/>
		<span class="text-sm text-on-surface-variant">bis</span>
		<Feld
			bind:value={bis}
			bind:element={bisFeld}
			aria-label="Letzte Nummer"
			feld="w-36"
			{@attach scanErsetzt}
			onkeydown={(/** @type {KeyboardEvent} */ e) => {
				if (e.key === 'Enter') uebernimmBereich();
			}}
		/>
		<Button variant="tonal" disabled={!bereichVollstaendig || laedt} onclick={uebernimmBereich}>
			Übernehmen
		</Button>
	</div>
</div>

{#if hinweis}
	<p role="status" class="text-sm text-on-surface-variant">{hinweis}</p>
{/if}
