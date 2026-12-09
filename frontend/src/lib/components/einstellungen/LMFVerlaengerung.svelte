<script>
	import { apiClient, leseApiFehler } from '../../apiFetch.js';
	import { bestaetigen } from '../../stores/bestaetigung.svelte.js';
	import { snackbars } from '../../stores/snackbars.svelte.js';
	import { onMount, tick } from 'svelte';
	import Button from '../ui/Button.svelte';
	import Datumsfeld from '../ui/Datumsfeld.svelte';
	import Pflichthinweis from '../ui/Pflichthinweis.svelte';
	import Select from '../ui/Select.svelte';
	import {
		erzeugeKlassenVorschlaege,
		klassenPlatzhalter,
		klassenLadefehler
	} from '../leser/klassenVorschlaege.svelte.js';
	import { formatDatum, anzahlText } from '../../utils/format.js';

	/** @type {string} */
	let klasse = $state('');
	/** @type {string} */
	let neuesDatum = $state('');
	/** @type {boolean} */
	let isExtending = $state(false);
	// Auswählen statt tippen, aus den Klassen, in denen Schüler sind: Ein Tippfehler
	// verlängerte sonst still nichts.
	const klassenListe = erzeugeKlassenVorschlaege();
	const klassen = $derived(klassenListe.liste);
	onMount(klassenListe.lade);
	// Die Klasse ist eine Auswahl: Ohne sie bleibt der Knopf gesperrt. Ein fehlendes Datum nennt
	// der Klick am Feld (ARCHITEKTUR, „Felder und Eingabe“).
	let verlangt = $state(false);
	const datumFehlt = $derived(verlangt && !neuesDatum);

	async function verlaengereAlle() {
		if (!klasse.trim()) return;
		verlangt = true;
		if (!neuesDatum) {
			await tick();
			document.getElementById('extendDatum')?.focus();
			return;
		}

		const confirmed = await bestaetigen({
			titel: `Alle LMF-Ausleihen der Klasse ${klasse} verlängern?`,
			text: `Neues Rückgabedatum ${formatDatum(neuesDatum)}. Das verändert möglicherweise hunderte Datensätze gleichzeitig.`,
			aktion: 'Verlängern',
			gefaehrlich: true
		});
		if (!confirmed) return;

		isExtending = true;
		try {
			const res = await apiClient.post('/api/ausleihen/global-extend-lmf', {
				klasse: klasse.trim(),
				neues_rueckgabe_datum: neuesDatum
			});

			if (res.ok) {
				const daten = await res.json();
				snackbars.addToast(
					`${anzahlText(daten.updated_count, 'Ausleihe wurde', 'Ausleihen wurden')} verlängert`,
					'success'
				);
				klasse = '';
				neuesDatum = '';
				verlangt = false;
			} else {
				snackbars.addToast(await leseApiFehler(res), 'error');
			}
		} catch (e) {
			console.error(e);
			snackbars.addToast('Netzwerkfehler beim Senden der Anfrage', 'error');
		} finally {
			isExtending = false;
		}
	}
</script>

<!-- Ohne Seitenrahmen: Das ist keine eigene Route, sondern Inhalt der Einstellungs-Kategorie
     „LMF-Aktionen" — das Seitengerüst stellt Einstellungen. -->
<div class="space-y-5">
	<div>
		<h3 class="text-title-medium text-on-surface">LMF-Verlängerung für eine Klasse</h3>
		<p class="text-sm text-on-surface-variant mt-1 leading-relaxed max-w-lg">
			Verlängert alle aktiven Schulbuch-Ausleihen einer Klasse auf ein neues, festes Rückgabedatum
		</p>
	</div>

	<Pflichthinweis />
	<div class="flex items-start gap-4 flex-wrap">
		<div class="grid gap-y-1.5">
			<label for="extendKlasse" class="text-sm font-medium text-on-surface-variant">Klasse</label>
			<Select
				id="extendKlasse"
				bind:value={klasse}
				options={klassen.map((k) => ({ value: k, label: k }))}
				placeholder={klassenPlatzhalter(klassen.length, klassenListe.ladefehler)}
				class="w-36"
			/>
		</div>

		<Datumsfeld
			id="extendDatum"
			etikett="Neues Rückgabedatum"
			bind:value={neuesDatum}
			class="w-48"
			aria-required="true"
			ungueltig={datumFehlt}
			hint={datumFehlt ? 'Bitte das neue Rückgabedatum eintragen' : ''}
		/>

		<Button onclick={verlaengereAlle} disabled={isExtending || !klasse.trim()} class="mt-6.5 px-6">
			{isExtending ? 'Wird verarbeitet …' : 'Ausleihen der Klasse verlängern'}
		</Button>
	</div>
	<!-- Unter der Zeile, nicht unter der Auswahl: Auswahl, Feld und Knopf stehen bündig unten. -->
	{#if klassenListe.ladefehler}
		<p role="alert" class="text-xs text-error">{klassenLadefehler(klassenListe.ladefehler)}</p>
	{/if}
</div>
