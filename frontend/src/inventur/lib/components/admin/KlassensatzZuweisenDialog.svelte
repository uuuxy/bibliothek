<script>
	// Kleiner, wiederverwendbarer Dialog: weist die übergebenen Bücher (bookIds) einer
	// Schulklasse zu. Genutzt an zwei Stellen — Mehrfachauswahl in der Bücher-Liste und
	// „Klasse zuweisen" in der Buch-Bearbeitungsmaske. Additiv über
	// POST /api/admin/class-books/add (klassenname wird serverseitig normalisiert).
	import { apiFetch, apiClient, leseApiFehler } from '../../../../lib/apiFetch.js';
	import { onMount, tick } from 'svelte';
	import Dialog from '../../../../lib/components/ui/Dialog.svelte';
	import Button from '../../../../lib/components/ui/Button.svelte';
	import Select from '../../../../lib/components/ui/Select.svelte';
	import {
		erzeugeKlassenVorschlaege,
		klassenPlatzhalter,
		klassenLadefehler
	} from '../../../../lib/components/leser/klassenVorschlaege.svelte.js';
	import { fehlertext } from '../../../../lib/utils/fehlertext.js';
	import { anzahlText } from '../../../../lib/utils/format.js';
	import { erzeugeDialogAnfrage } from '../../../../lib/components/ui/dialogAnfrage.svelte.js';

	/** @type {{ titelIds: string[], onClose: () => void, onAssigned: () => void }} */
	let { titelIds, onClose, onAssigned } = $props();

	let klassenName = $state('');
	/** @type {string[]} */
	let existing = $state([]);
	let speichert = $state(false);
	// Eine fehlende Klasse steht am Auswahlfeld, ein Scheitern beim Zuweisen in einem eigenen
	// Dialog (M3 Dialogs: „Errors about the dialog fields should always appear inline where they
	// occur“, „General errors … should appear in a basic dialog when the confirming action fails“).
	let verlangt = $state(false);
	const klasseFehlt = $derived(verlangt && !klassenName.trim());
	const anfrage = erzeugeDialogAnfrage(() => true);

	// Auswählen statt tippen: Ein Tippfehler legte sonst eine Klasse an, die es an der Schule
	// nicht gibt. Zur Wahl stehen die Klassen der Schüler und die Klassen, die schon eine
	// Buchliste haben — die 05F1 bleibt so auch im Sommer wählbar, bevor der LUSD-Abgleich die
	// neuen Fünftklässler bringt.
	const klassenListe = erzeugeKlassenVorschlaege();
	const optionen = $derived(
		[...new Set([...klassenListe.liste, ...existing])]
			.sort((a, b) => a.localeCompare(b, 'de', { numeric: true }))
			.map((k) => ({ value: k, label: k }))
	);

	// Scheitert eine der beiden Quellen, fehlt womöglich genau die gesuchte Klasse; der Dialog
	// sagt es dann unter dem Auswahlfeld, mit dem Grund.
	let buchlistenFehler = $state('');
	const ladefehler = $derived(klassenListe.ladefehler || buchlistenFehler);

	onMount(async () => {
		klassenListe.lade();
		try {
			const res = await apiFetch('/api/admin/class-books', { credentials: 'include' });
			if (!res.ok) throw new Error(await leseApiFehler(res));
			const gruppen = await res.json();
			existing = gruppen.map((/** @type {any} */ g) => g.className);
		} catch (err) {
			buchlistenFehler = fehlertext(err);
		}
	});

	async function weiseZu() {
		const name = klassenName.trim();
		verlangt = true;
		if (!name) return tick().then(() => document.getElementById('klasse-name')?.focus());
		speichert = true;
		const lauf = anfrage.beginne();
		const buecher = anzahlText(titelIds.length, 'Buch', 'Bücher');
		try {
			const res = await apiClient.post('/api/admin/class-books/add', {
				classNames: [name],
				bookIds: titelIds
			});
			if (!res.ok) {
				const meldung = await leseApiFehler(res, 'Zuweisung fehlgeschlagen');
				return lauf.scheitert(meldung, 'Nicht zugewiesen', weiseZu);
			}
			lauf.erfolg(`${buecher} der Klasse ${name} zugewiesen`);
			// Schloss der Dialog vor der Antwort, ist ein offener ein anderer (dialogAnfrage).
			if (lauf.nochOffen()) onAssigned();
		} catch (err) {
			lauf.scheitert(fehlertext(err), 'Nicht zugewiesen', weiseZu);
		} finally {
			speichert = false;
		}
	}
</script>

<!-- Hintergrund, Fokusfalle und Escape stellt Dialog.svelte; der Name des Dialogs kommt als
     `beschriftung`. -->
<Dialog open={true} onclose={onClose} beschriftung="Zum Klassensatz hinzufügen">
	<div class="p-6 space-y-5">
		<h3 class="dialog-titel">Zum Klassensatz hinzufügen</h3>
		<p class="text-sm text-on-surface-variant">
			{anzahlText(titelIds.length, 'Buch', 'Bücher')} einer Schulklasse zuweisen
		</p>

		<div class="grid gap-y-1.5">
			<label for="klasse-name" class="text-sm font-medium text-on-surface-variant">Klasse</label>
			<Select
				id="klasse-name"
				bind:value={klassenName}
				options={optionen}
				placeholder={klassenPlatzhalter(optionen.length, ladefehler)}
				aria-invalid={klasseFehlt || undefined}
			/>
			{#if klasseFehlt}
				<span role="alert" class="text-xs text-error">Bitte eine Klasse wählen</span>
			{:else if ladefehler}
				<span role="alert" class="text-xs text-error">{klassenLadefehler(ladefehler)}</span>
			{/if}
		</div>

		<div class="flex flex-wrap-reverse justify-end gap-2">
			<Button variant="ghost" onclick={onClose}>Abbrechen</Button>
			<Button onclick={weiseZu} disabled={speichert}>
				{speichert ? 'Wird gespeichert …' : 'Zuweisen'}
			</Button>
		</div>
	</div>
</Dialog>
