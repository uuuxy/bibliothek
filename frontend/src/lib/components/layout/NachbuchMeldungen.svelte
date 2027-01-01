<!-- @component NachbuchMeldungen — was beim Nachbuchen anders lief als beim Scan. Der
     Server hält jede Abweichung fest (Migration 117).

     Eine Meldung ist kein Fehler des Systems, sondern eine Arbeit für einen Menschen: Das
     Buch lag bei jemand anderem, die Rückgabe kam nach einer neueren Ausleihe, der Ausweis
     ließ sich nicht auflösen. Deshalb steht bei jeder Zeile, was der Server getan hat und
     warum, und der Knopf heißt „Erledigt", nicht „Löschen": Quittiert wird, was jemand
     angesehen hat.

     Liegt über dem Band (Ebene „darueber"), weil die Liste aus ihm heraus öffnet. -->
<script>
	import Dialog from '../ui/Dialog.svelte';
	import Button from '../ui/Button.svelte';
	import Tabelle from '../ui/Tabelle.svelte';
	import Kaestchen from '../ui/Kaestchen.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import LadeFehler from '../ui/LadeFehler.svelte';
	import { fokusAuffangen } from '../ui/fokusAuffangen.svelte.js';
	import { nachbuchMeldungen as m } from '../../stores/nachbuchMeldungen.svelte.js';
	import { aufgedruckteNummer, gescannteNummer } from '../../utils/altsoftwareEtikett.js';
	import { formatZeitpunkt as zeit } from '../../utils/format.js';

	/** @type {HTMLElement | undefined} */
	let inhalt = $state();
	// Erledigt ein anderer Platz die Meldung, fällt ihr Knopf weg. Der Fokus bleibt dann im Dialog, sonst
	// ginge die nächste Tab-Taste auf die Seite dahinter.
	fokusAuffangen(
		() => m.liste,
		() => inhalt,
		() => inhalt
	);

	/** Die Ergebniswörter der Tür in der Sprache der Theke. */
	const WORT = {
		ausgeliehen: 'ausgeliehen',
		umgebucht: 'lag bei jemand anderem, dort zurückgenommen und neu ausgeliehen',
		nur_reaktiviert: 'Buch war abgeschrieben und ist wieder im Umlauf',
		nicht_gebucht: 'nicht gebucht',
		veraltet: 'nicht gebucht, weil es schon eine neuere Buchung gab',
		bereits_ausgeliehen: 'war schon ausgeliehen',
		zurueckgegeben: 'zurückgegeben',
		bereits_gebucht: 'war schon gebucht'
	};

	/** @param {any} z */
	const person = (z) =>
		[z.ausleiher, z.ausleiher_klasse].filter(Boolean).join(', ') || z.ausweis_text || '';
</script>

<Dialog
	open={m.geoeffnet}
	onclose={() => m.schliesse()}
	size="3xl"
	ebene="darueber"
	beschriftetDurch="nachbuch-titel"
	kreuz
>
	{#snippet header()}
		<h3 id="nachbuch-titel" class="dialog-titel">Meldungen aus dem Nachbuchen</h3>
	{/snippet}
	<div bind:this={inhalt} tabindex="-1" class="p-4 outline-none">
		<p class="mb-3 text-sm text-on-surface-variant">
			Hier steht, was beim Nachbuchen der ohne Netz gescannten Vorgänge anders lief als beim Scan
			oder noch zu tun ist. „Erledigt“ heißt: angesehen und in Ordnung gebracht.
		</p>

		<div class="mb-3">
			<Kaestchen
				bind:checked={m.auchQuittierte}
				etikett="Auch erledigte zeigen"
				onchange={() => m.lade()}
			/>
		</div>

		{#if m.fehler}
			<p class="mb-3 text-body-medium-emphasized text-error">{m.fehler}</p>
		{/if}

		<!-- Kam die Liste nicht, steht an ihrer Stelle der Grund: „Nichts offen" hieße, es sei
		     alles erledigt, während das Band noch offene zählt. -->
		{#if m.ladefehler}
			<LadeFehler titel="Meldungen nicht geladen" text={m.ladefehler} onerneut={() => m.lade()} />
		{:else if m.laeuft && m.liste.length === 0}
			<Ladekreis etikett="Meldungen laden" />
		{:else if m.liste.length === 0}
			<p class="py-6 text-center text-sm text-on-surface-variant">
				{m.auchQuittierte ? 'Keine Meldungen' : 'Nichts offen'}
			</p>
		{:else}
			<Tabelle beschriftung="Meldungen aus dem Nachbuchen">
				<thead>
					<tr>
						<th>Gescannt</th>
						<th>Buch</th>
						<th>Person</th>
						<th>Was geschah</th>
						<th></th>
					</tr>
				</thead>
				<tbody>
					{#each m.liste as z (z.id)}
						<!-- Ohne Titel ist das Buch unbekannt, der Scan kann eine ISBN vom Verlag sein. -->
						{const nummer = $derived((z.titel ? aufgedruckteNummer : gescannteNummer)(z.barcode))}
						<tr>
							<td class="whitespace-nowrap tabular-nums">{zeit(z.gescannt_am)}</td>
							<td>
								<span class="font-mono">{nummer}</span>
								{#if z.titel}<span class="block text-on-surface-variant">{z.titel}</span>{/if}
							</td>
							<td>
								{person(z)}
								{#if z.vorbesitzer}
									<span class="block text-on-surface-variant">vorher: {z.vorbesitzer}</span>
								{/if}
							</td>
							<td>
								{WORT[z.ergebnis] ?? z.ergebnis}
								{#if z.grund}<span class="block text-on-surface-variant">{z.grund}</span>{/if}
							</td>
							<td class="text-right">
								{#if z.quittiert_am}
									<span class="text-on-surface-variant">erledigt {zeit(z.quittiert_am)}</span>
								{:else}
									<Button variant="tonal" size="sm" onclick={() => m.quittiere(z.id)}>
										Erledigt
									</Button>
								{/if}
							</td>
						</tr>
					{/each}
				</tbody>
			</Tabelle>
		{/if}
	</div>
</Dialog>
