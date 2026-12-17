<!-- @component SignaturRegal — die Bücher einer Signatur, in der Reihenfolge, in der sie stehen. -->
<script>
	import { apiGet } from '../../apiFetch.js';
	import Button from '../ui/Button.svelte';
	import Icon from '../ui/Icon.svelte';
	import Tabelle from '../ui/Tabelle.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import LadeFehler from '../ui/LadeFehler.svelte';
	import { resthoehe } from '../../actions/resthoehe.js';
	import { anzahlText } from '../../utils/format.js';
	import { fehlertext } from '../../utils/fehlertext.js';
	import { signaturMitName } from '../../utils/signaturen.js';
	import { uiStore } from '../../stores/uiStore.svelte.js';
	import { appState } from '../../../inventur/lib/store.svelte.js';

	/**
	 * gruppe: die gewählte Signatur, keine heißt noch keine Wahl. Ohne onbenennen und onloeschen
	 * fehlt der Knopf; gesperrt sind sie, solange gelöscht wird.
	 * @type {{
	 *   gruppe?: import('../../utils/signaturen.js').Signatur,
	 *   gesperrt?: boolean,
	 *   onbenennen?: () => void,
	 *   onloeschen?: () => void
	 * }}
	 */
	let { gruppe, gesperrt = false, onbenennen, onloeschen } = $props();

	let buecher = $state(/** @type {any[]} */ ([]));
	let gekappt = $state(false);
	let laedt = $state(false);
	// Kommen die Bücher nicht, steht der Grund da: „Unter … steht kein Buch" hieße, es gebe keins.
	let ladefehler = $state('');
	// Zählt „Erneut versuchen": Der Abruf hängt am Effekt, und der läuft so noch einmal.
	let versuch = $state(0);
	// Ein neuer Name ist dieselbe Signatur: Er lädt die Bücher nicht neu.
	const signatur = $derived(gruppe?.signatur ?? '');

	// Neu laden, sobald eine andere Signatur gewählt wird. Ohne das Zurücksetzen von
	// buecher/gekappt blieben beim Wechsel kurz die Bücher der vorigen stehen.
	$effect(() => {
		const gewaehlt = signatur;
		void versuch;
		if (!gewaehlt) {
			buecher = [];
			gekappt = false;
			return;
		}
		let abgebrochen = false;
		laedt = true;
		ladefehler = '';
		buecher = [];
		gekappt = false;
		apiGet(`/api/signaturen/buecher?signatur=${encodeURIComponent(gewaehlt)}`)
			.then((daten) => {
				if (abgebrochen) return;
				buecher = daten?.buecher ?? [];
				gekappt = daten?.gekappt ?? false;
			})
			.catch((e) => {
				if (!abgebrochen) ladefehler = fehlertext(e);
			})
			.finally(() => {
				if (!abgebrochen) laedt = false;
			});
		return () => {
			abgebrochen = true;
		};
	});

	// Gleicher Weg wie im Medienkatalog: über appState.activeBookId, damit der
	// Deep-Link /medienkatalog/buch/{id} und der Zurück-Knopf funktionieren.
	/** @param {string} titelId */
	function oeffneBuch(titelId) {
		appState.activeBookId = titelId;
		uiStore.activeTab = 'book_detail';
	}

	/** Aus der Buchakte zurück stehen die Bücher, wo sie standen; die einer anderen Signatur beginnen
	 *  oben. @param {HTMLElement} node */
	function zurStelle(node) {
		const { signatur: von, stand } = appState.systematikStelle;
		if (von === signatur) node.scrollTop = stand;
	}
</script>

<!-- Der Kopf bleibt stehen, die Bücher darunter rollen. -->
<section class="min-h-48 min-w-0 py-4 lg:pl-6" aria-label="Bücher der Signatur">
	{#if !gruppe}
		<p class="p-6 text-center text-sm text-on-surface-variant">
			Wähle links eine Signatur, um ihre Bücher zu sehen
		</p>
	{:else}
		<div class="flex items-center gap-4 pb-3">
			<h2 class="min-w-0 text-title-medium wrap-anywhere text-on-surface">
				{signaturMitName(gruppe)}
				<span class="text-sm font-normal text-on-surface-variant">
					· {anzahlText(gruppe.titel, 'Titel', 'Titel')}
				</span>
			</h2>
			{#if onbenennen}
				{@const tat = gruppe.name ? 'Umbenennen' : 'Benennen'}
				<Button
					variant="symbol"
					size="sm"
					onclick={onbenennen}
					data-tip={tat}
					aria-label="„{signatur}“ {tat.toLowerCase()}"
				>
					<Icon name="edit" />
				</Button>
			{/if}
			{#if onloeschen}
				<Button
					variant="symbol"
					size="sm"
					loeschen
					onclick={onloeschen}
					disabled={gesperrt}
					data-tip="Löschen"
					aria-label="„{signatur}“ löschen"
				>
					<Icon name="delete" />
				</Button>
			{/if}
		</div>

		{#if laedt}
			<div class="flex justify-center p-6"><Ladekreis etikett="Bücher laden" /></div>
		{:else if ladefehler}
			<LadeFehler titel="Bücher nicht geladen" text={ladefehler} onerneut={() => (versuch += 1)} />
		{:else if buecher.length === 0}
			<p class="text-sm text-on-surface-variant">Noch kein Buch trägt diese Signatur</p>
		{:else}
			{#if gekappt}
				<p class="pb-3 text-sm text-on-surface-variant">
					Die ersten {buecher.length} Titel. Die übrigen findet die Suche unter „Suche & Filter“.
				</p>
			{/if}
			<div
				use:resthoehe
				use:zurStelle
				onscroll={(e) => {
					appState.systematikStelle = { signatur, stand: e.currentTarget.scrollTop };
				}}
				class="overflow-x-auto lg:max-h-(--resthoehe) lg:overflow-y-auto"
			>
				<Tabelle beschriftung="Bücher der Signatur">
					<thead>
						<tr>
							<th>Signatur</th>
							<th>Titel</th>
							<th>Autor</th>
							<th class="text-right">Exemplare</th>
							<th class="text-right">Verliehen</th>
						</tr>
					</thead>
					<tbody>
						<!-- Ein Titel kann zweimal kommen: unter seiner Signatur und unter der eigenen
						     von Exemplaren, wenn beide zur Adresse gehören. -->
						{#each buecher as buch (`${buch.titel_id} ${buch.signatur}`)}
							<!-- Der Titel öffnet die Akte, nicht die Zeile: Eine Zeile mit onclick ist nur
							     mit der Maus erreichbar. -->
							<tr>
								<td class="font-mono whitespace-nowrap">{buch.signatur}</td>
								<!-- Titel und Autor brechen in Silben um, eine Zeichenfolge ohne Trennstelle
								     notfalls im Wort: So passt die Tabelle neben die Liste, ohne dass eine
								     Spalte aus dem Bild rutscht. -->
								<td class="wrap-anywhere hyphens-auto">
									<button
										type="button"
										onclick={() => oeffneBuch(buch.titel_id)}
										class="cursor-pointer text-left hover:underline"
									>
										{buch.titel}
									</button>
								</td>
								<td class="wrap-anywhere hyphens-auto">{buch.autor || '–'}</td>
								<td class="text-right">{buch.exemplare}</td>
								<td class="text-right">{buch.verliehen}</td>
							</tr>
						{/each}
					</tbody>
				</Tabelle>
			</div>
		{/if}
	{/if}
</section>
