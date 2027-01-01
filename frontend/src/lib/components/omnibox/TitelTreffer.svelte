<script>
	import Icon from '../ui/Icon.svelte';
	import { bestandSatz } from '../../utils/format.js';
	import { signaturenDesBuchs } from '../../utils/exemplarSignaturen.js';

	// `nummer` ist gesetzt, wenn die Zeile ein einzelnes Buch meint und nicht den Titel.
	let { treffer, index, gewaehlt, onSelect, nummer = '' } = $props();

	// Rechts der Bestand, bei einem einzelnen Buch seine Nummer. Ein Titel ohne Exemplar steht in
	// keiner Trefferliste (sqlTitelHatExemplar), hier steht also „1 von 2 verfügbar“ oder „2 bestellt“.
	//
	// Fehlt die Zahl, bleibt die Stelle leer: `bestand` ist ein Zeiger und nur die
	// Suchabfragen füllen ihn (internal/repository/titel.go). „Keine Exemplare" über einen
	// Titel zu schreiben, den niemand gezählt hat, wäre eine Behauptung.
	const bestand = $derived(bestandSatz(treffer.bestand, treffer.verfuegbar, treffer.im_zulauf));

	// Alle Signaturen, unter denen Exemplare stehen, wie auf der Kachel im Medienkatalog.
	const signaturen = $derived(
		signaturenDesBuchs([{ ...treffer, gesamt: treffer.bestand }]).join(' · ')
	);

	// Unter dem Titel: wo das Buch steht und von wem es ist. Fehlt beides, bleibt es bei einer Zeile.
	const zweiteZeile = $derived([signaturen, treffer.autor].filter(Boolean).join(' · '));

	const beschriftung = $derived(
		[
			`${nummer ? 'Exemplar' : 'Buch'}: ${treffer.titel}${treffer.autor ? ` von ${treffer.autor}` : ''}`,
			`Signatur ${signaturen || 'keine'}`,
			nummer ? `Barcode ${nummer}` : bestand
		]
			.filter(Boolean)
			.join(', ')
	);
</script>

<!-- Aufbau wie ui/BuchZeile: oben der Titel über die ganze Breite, darunter Signatur und Autor. Die
     Signatur steht vorn, weil sie beim Suchen im Regal die Frage beantwortet. Statt des Covers steht
     in jeder Zeile dasselbe Symbol: Es lädt nichts nach und sagt „Buch“, wo darüber Leser stehen.
     Eine Zeile ist 48 px hoch wie bei einem Leser, zwei sind 64 px (M3 Lists: 56 und 72, hier beide
     um 8 px enger). Passen Signatur und Autor nicht, nennt die Sprechblase sie ganz
     (blaseUeberfluessig.js). In einer schmalen Liste rutscht der Bestand unter den Text, sonst bliebe
     dem Titel kein Platz. Die markierte Zeile trägt dieselbe Schicht wie in den Menüs des Hauses
     (ui/SelectListe). -->
<div
	id="dropdown-item-{index}"
	role="option"
	aria-selected={gewaehlt}
	aria-label={beschriftung}
	tabindex="-1"
	class="m3-state grid grid-cols-[2rem_minmax(0,1fr)] @xl:grid-cols-[2rem_minmax(0,1fr)_10rem] items-center gap-x-4 px-4 py-2 cursor-pointer text-on-surface {zweiteZeile
		? 'min-h-16'
		: 'min-h-12'} {gewaehlt ? 'bg-on-surface/8' : ''}"
	onclick={() => onSelect(index)}
	onkeydown={(e) => {
		if (e.key === 'Enter' || e.key === ' ') {
			e.preventDefault();
			onSelect(index);
		}
	}}
>
	<span class="flex justify-center text-on-surface-variant"><Icon name="menu_book" /></span>
	<div class="min-w-0">
		<p class="truncate font-medium">{treffer.titel}</p>
		{#if zweiteZeile}
			<p class="truncate text-sm text-on-surface-variant" data-tip={zweiteZeile}>{zweiteZeile}</p>
		{/if}
	</div>
	<span class="col-start-2 @xl:col-auto text-sm truncate text-on-surface-variant">
		{nummer || bestand}
	</span>
</div>
