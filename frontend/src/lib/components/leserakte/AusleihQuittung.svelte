<!-- @component AusleihQuittung — was auf dem Papier steht, wenn die offene Leserakte über den
     Browser gedruckt wird (styles/druck-ausweise.css): die offenen Ausleihen, gesetzt und
     beschriftet wie der Kontoauszug vom Server (internal/pdf/kontoauszug.go). Ränder, Schriftgrößen
     und Farben stehen in internal/pdf/blatt.go und blatt_tabelle.go.

     Ohne div: Den nimmt styles/druck-grundlagen.css im Druck jeden Abstand. -->
<script>
	import { onMount } from 'svelte';
	import { schule } from '../../stores/schule.svelte.js';
	import { aufgedruckteNummer } from '../../utils/altsoftwareEtikett.js';
	import { istUeberfaellig } from '../../utils/ueberfaellig.js';
	import { formatDatum } from '../../utils/format.js';

	/** @type {{ leser: any }} */
	let { leser } = $props();

	/** @param {string} wert */
	const tag = (wert) => formatDatum(wert) || 'Keine Angabe';

	/** Die Frist einer Ausleihe. Eine Dauerleihe hat keine; ein gesuchtes Buch heißt nicht überfällig,
	 *  weil der Leser es nach eigener Angabe zurückgegeben hat. @param {any} buch */
	function rueckgabe(buch) {
		const frist = buch.ist_dauerleihe ? 'ohne Frist' : tag(buch.rueckgabe_frist);
		if (buch.gesucht_seit)
			return { text: `${frist}, gesucht seit ${tag(buch.gesucht_seit)}`, ueberfaellig: false };
		return istUeberfaellig(buch)
			? { text: `${frist} überfällig`, ueberfaellig: true }
			: { text: frist, ueberfaellig: false };
	}

	onMount(() => void schule.lade());
</script>

<section class="print-receipt-section" style="display:none">
	<p class="kopf">
		<strong>{schule.name}</strong>
		<span>{schule.ortUndTag(new Date())}</span>
	</p>
	<p class="anschrift">{schule.anschrift}</p>

	<h1>Ausleih-Quittung</h1>
	<p class="kacheln">
		<span><small>Name</small><strong>{leser.vorname} {leser.nachname}</strong></span>
		{#if leser.klasse}<span><small>Klasse</small><strong>{leser.klasse}</strong></span>{/if}
	</p>

	{#if leser.entliehene_buecher?.length > 0}
		<table>
			<thead>
				<tr>
					<th>Titel</th>
					<th>Barcode</th>
					<th>Ausgeliehen</th>
					<th>Rückgabe</th>
				</tr>
			</thead>
			<tbody>
				{#each leser.entliehene_buecher as buch, _i (_i)}
					{const frist = $derived(rueckgabe(buch))}
					<tr>
						<td class="titel">
							{buch.titel}
							{#if buch.autor}<small>{buch.autor}</small>{/if}
						</td>
						<td>{aufgedruckteNummer(buch.barcode_id) || '–'}</td>
						<td>{tag(buch.ausgeliehen_am)}</td>
						<td class={frist.ueberfaellig ? 'faellig text-error' : ''}>{frist.text}</td>
					</tr>
				{/each}
			</tbody>
		</table>
	{:else}
		<p>Keine offenen Ausleihen</p>
	{/if}
</section>

<style>
	/* Der Browser lässt selbst rund 10 mm Rand; mit diesen steht der Text wie auf den Blättern
	   25 mm von links und 20 mm von rechts. Arial hat die Maße ihrer Schrift Arimo. */
	section {
		padding: 0 10mm 0 15mm;
		font:
			8.5pt/1.35 Arial,
			'Liberation Sans',
			sans-serif;
		color: var(--color-on-surface);
		print-color-adjust: exact;
	}
	small,
	.kopf span,
	.anschrift {
		color: var(--color-on-surface-variant);
	}
	small {
		display: block;
		font-size: 8.5pt;
	}
	.kopf {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: 4mm;
		font-size: 9pt;
	}
	.kopf strong {
		font-size: 11pt;
	}
	.anschrift {
		min-height: 4mm;
		font-size: 8pt;
		padding-bottom: 3mm;
		border-bottom: 0.2mm solid var(--color-outline-variant);
	}
	h1 {
		margin: 12mm 0 7mm;
		font-size: 19pt;
		font-weight: 700;
	}
	h1::before {
		content: '';
		display: block;
		width: 12mm;
		height: 1.3mm;
		margin-bottom: 2.5mm;
		border-radius: 9999px;
		background: var(--color-primary);
	}
	.kacheln {
		display: flex;
		gap: 4mm;
		margin-bottom: 6mm;
	}
	.kacheln span {
		flex: 1;
		padding: 2.5mm 4mm;
		border-radius: var(--radius-md);
		background: var(--color-surface-container-low);
	}
	.kacheln strong {
		font-size: 12pt;
	}
	table {
		width: 100%;
		border-collapse: collapse;
	}
	th {
		padding: 1mm 6mm 1mm 0;
		border-bottom: 0.25mm solid var(--color-outline);
		font-size: 7.5pt;
		text-align: left;
		white-space: nowrap;
		color: var(--color-on-surface-variant);
	}
	td {
		padding: 1.5mm 6mm 1.5mm 0;
		border-bottom: 0.15mm solid var(--color-outline-variant);
		vertical-align: top;
		white-space: nowrap;
	}
	tr > :last-child {
		padding-right: 0;
	}
	tr {
		break-inside: avoid;
	}
	.titel {
		width: 100%;
		white-space: normal;
	}
	.faellig {
		font-weight: 700;
	}
</style>
