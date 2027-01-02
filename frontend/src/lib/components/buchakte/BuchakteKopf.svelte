<!-- @component BuchakteKopf — der Kopf der Buchakte wie eine Play-Store-Detailseite: Titel
     groß links, darunter in ruhigem Grau die Einordnung (Fach · Jahrgang · Zweig ·
     Medienart), dann ISBN, Signatur und Standorte als Textzeilen, eine Zahlenreihe
     (verfügbar, Ausleiher, reserviert, bestellt) und die Aktionen als Knopfreihe. Das Cover
     steht rechts mit Luft.

     Der Standort steht am Exemplar: Die Zeile nennt die Standorte der Exemplare im Bestand,
     gezählt aus den Karten des Reiters „Exemplare", wie die Zahlenreihe. -->
<script>
	import Icon from '../ui/Icon.svelte';
	import Button from '../ui/Button.svelte';
	import NummerKopieren from '../ui/NummerKopieren.svelte';
	import TitelLoeschen from './TitelLoeschen.svelte';
	import BuchCover from '../ui/BuchCover.svelte';
	import { standorteAusExemplaren, standortZeile } from '../../utils/standorte.js';
	import { signaturenDerExemplare } from '../../utils/exemplarSignaturen.js';
	import { exemplarZahlen } from './exemplarStatus.js';
	import { anzahlText, jahrgangSpanne } from '../../utils/format.js';

	/**
	 * @typedef {Object} Props
	 * @property {any} titel
	 * @property {any[]} [ausleiher] fehlt, wenn das Konto Ausleiher nicht sehen darf; „0" wäre dann
	 *   eine Aussage über den Bestand, die niemand geprüft hat
	 * @property {any[]} [exemplare] fehlt, wenn die Liste nicht kam; dann gelten die Zahlen des Titels
	 * @property {(() => void) | undefined} [onEdit] nur mit edit_books
	 * @property {(() => Promise<unknown> | void) | undefined} [onDelete] nur mit delete_books
	 */

	/** @type {Props} */
	let {
		titel,
		ausleiher = undefined,
		exemplare = undefined,
		onEdit = undefined,
		onDelete = undefined
	} = $props();

	const jahrgang = $derived(jahrgangSpanne(titel.jahrgangVon, titel.jahrgangBis));

	/** Einordnung in einer Zeile, wie „Sept. 2026 · Buch 3 · Verlag" im Play Store. */
	const einordnung = $derived(
		[
			titel.subject,
			jahrgang ? `Jahrgang ${jahrgang}` : '',
			titel.istLernmittel ? 'Lernmittel' : '',
			titel.auflage || '',
			titel.medientyp && titel.medientyp !== 'Buch' ? titel.medientyp : ''
		]
			.filter(Boolean)
			.join(' · ')
	);

	const nummerArt = $derived(
		titel.medientyp === 'CD' || titel.medientyp === 'DVD' ? 'EAN' : 'ISBN'
	);
	// Wo die Exemplare im Bestand stehen: Stehen sie unter mehreren Signaturen, nennt der Kopf jede mit
	// ihrer Zahl, wie die Standorte; unter einer nur sie, ohne Exemplar die des Titels.
	const signaturen = $derived(signaturenDerExemplare(exemplare ?? [], titel.signatur || ''));
	const signatur = $derived(
		signaturen.length === 1 ? signaturen[0].signatur : titel.signatur || ''
	);
	// Den Bestand nennt „1 von 2 verfügbar"; daneben steht nur, was diese Zahl nicht sagt. Gezählt wird
	// an den Karten, sonst bliebe die Zahl stehen, wenn sich an einer etwas ändert.
	const zahlen = $derived(
		exemplare
			? exemplarZahlen(exemplare)
			: {
					bestand: titel.gesamt ?? 0,
					verfuegbar: titel.verfuegbar ?? 0,
					vorgemerkt: 0,
					bestellt: 0
				}
	);
	const standort = $derived(standortZeile(standorteAusExemplaren(exemplare ?? []), zahlen.bestand));
</script>

<div class="flex flex-col-reverse gap-8 sm:flex-row sm:items-start">
	<div class="min-w-0 flex-1">
		<h1 class="text-3xl leading-tight wrap-break-word text-on-surface">
			{titel.title}
		</h1>
		{#if titel.untertitel}
			<p class="mt-1 text-lg text-on-surface-variant">{titel.untertitel}</p>
		{/if}
		{#if einordnung}
			<p class="mt-2 text-sm text-on-surface-variant">{einordnung}</p>
		{/if}

		<div class="mt-4 flex flex-col gap-1 text-sm text-on-surface-variant">
			<NummerKopieren nummer={titel.isbn} art={nummerArt} />
			{#if signatur || signaturen.length > 1}
				<span class="flex items-center gap-1.5">
					<Icon name="location_on" groesse={18} />
					{#if signaturen.length > 1}
						<span>
							{#each signaturen as s, i (s.signatur)}{i ? ' · ' : ''}<span class="font-mono">
									{s.signatur}
								</span>: {anzahlText(s.anzahl, 'Exemplar', 'Exemplare')}{/each}
						</span>
					{:else}
						<span class="font-mono">{signatur}</span>
					{/if}
					{#if standort}<span>· {standort}</span>{/if}
				</span>
			{:else if standort}
				<span class="flex items-center gap-1.5">
					<Icon name="location_on" groesse={18} />
					<span>{standort}</span>
				</span>
			{/if}
		</div>

		<!-- Zahlenreihe wie „E-Book | 544 Seiten": Wert oben, Bedeutung darunter, Trennlinien. Im
		     schmalen Fenster passen nicht alle nebeneinander: Sie brechen um, ohne Linien. -->
		<dl
			class="mt-6 flex divide-x divide-outline-variant max-sm:flex-wrap max-sm:gap-x-6 max-sm:gap-y-3 max-sm:divide-x-0 max-sm:*:px-0"
		>
			<div class="pr-6">
				<dd class="text-lg font-semibold tabular-nums text-on-surface">
					{zahlen.verfuegbar} von {zahlen.bestand}
				</dd>
				<dt class="text-xs text-on-surface-variant">verfügbar</dt>
			</div>
			{#if ausleiher}
				<div class="px-6">
					<dd class="text-lg font-semibold tabular-nums text-on-surface">{ausleiher.length}</dd>
					<dt class="text-xs text-on-surface-variant">Ausleiher</dt>
				</div>
			{/if}
			{#if zahlen.vorgemerkt > 0}
				<div class="px-6">
					<dd class="text-lg font-semibold tabular-nums text-on-surface">{zahlen.vorgemerkt}</dd>
					<dt class="text-xs text-on-surface-variant">reserviert</dt>
				</div>
			{/if}
			{#if zahlen.bestellt > 0}
				<div class="pl-6">
					<dd class="text-lg font-semibold tabular-nums text-on-surface">{zahlen.bestellt}</dd>
					<dt class="text-xs text-on-surface-variant">bestellt</dt>
				</div>
			{/if}
		</dl>

		{#if onEdit || onDelete}
			<div class="mt-6 flex flex-wrap items-center gap-3">
				{#if onEdit}
					<Button onclick={onEdit}>
						<Icon name="edit_square" />
						Titel bearbeiten
					</Button>
				{/if}
				{#if onDelete}
					<TitelLoeschen {onDelete} />
				{/if}
			</div>
		{/if}
	</div>

	<div class="w-40 shrink-0 sm:w-48">
		<!-- Der Schatten hebt das Cover als Gegenstand von der weißen Fläche ab — wie auf der
		     Play-Store-Detailseite. Nur hier am großen Einzel-Cover; die
		     Kacheln im Raster bleiben flach, zwölf Schatten nebeneinander wären Rauschen. -->
		<BuchCover
			coverUrl={titel.coverUrl}
			isbn={titel.isbn}
			titel={titel.title}
			fach={titel.subject}
			groesse="kachel"
			klasse="shadow-level3"
			dekorativ
		/>
	</div>
</div>
