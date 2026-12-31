<script>
	import { bestandSatz } from '../../utils/format.js';
	import { signaturenDesBuchs } from '../../utils/exemplarSignaturen.js';

	// `nummer` ist gesetzt, wenn die Zeile ein einzelnes Buch meint und nicht den Titel.
	let { treffer, index, gewaehlt, onSelect, nummer = '' } = $props();

	// Vierte Spalte: der Bestand, bei einem einzelnen Buch seine Nummer. Ein Titel ohne Exemplar steht in
	// keiner Trefferliste (sqlTitelHatExemplar), hier steht also „1 von 2 verfügbar“ oder „2 bestellt“.
	//
	// Fehlt die Zahl, bleibt die Spalte leer: `bestand` ist ein Zeiger und nur die
	// Suchabfragen füllen ihn (internal/repository/titel.go). „Keine Exemplare" über einen
	// Titel zu schreiben, den niemand gezählt hat, wäre eine Behauptung.
	const bestand = $derived(bestandSatz(treffer.bestand, treffer.verfuegbar, treffer.im_zulauf));

	// Alle Signaturen, unter denen Exemplare stehen, wie auf der Kachel im Medienkatalog. Passen sie
	// nicht in die Spalte, nennt die Sprechblase sie ganz (blaseUeberfluessig.js).
	const signaturen = $derived(
		signaturenDesBuchs([{ ...treffer, gesamt: treffer.bestand }]).join(' · ')
	);

	const beschriftung = $derived(
		[
			`${nummer ? 'Exemplar' : 'Buch'}: ${treffer.titel} von ${treffer.autor}`,
			`Signatur ${signaturen || 'keine'}`,
			nummer ? `Barcode ${nummer}` : bestand
		]
			.filter(Boolean)
			.join(', ')
	);
</script>

<!-- Gleiches Spaltenraster wie LeserTreffer, damit beide Gruppen im selben
     Dropdown auf einer Kante stehen. Die markierte Zeile trägt in beiden Gruppen
     dieselbe Schicht wie in den Menüs des Hauses (ui/SelectListe).
     Die Signatur steht vor dem Autor, weil sie beim Suchen im Regal die Frage
     beantwortet; das Cover ist raus, es hielt die Zeile auf und trug nichts bei. -->
<div
	id="dropdown-item-{index}"
	role="option"
	aria-selected={gewaehlt}
	aria-label={beschriftung}
	tabindex="-1"
	class="m3-state grid grid-cols-[minmax(0,1fr)_5rem_11rem_10rem] items-center gap-4 px-4 h-12 cursor-pointer text-on-surface {gewaehlt
		? 'bg-on-surface/8'
		: ''}"
	onclick={() => onSelect(index)}
	onkeydown={(e) => {
		if (e.key === 'Enter' || e.key === ' ') {
			e.preventDefault();
			onSelect(index);
		}
	}}
>
	<span class="truncate font-medium">{treffer.titel}</span>
	<span class="text-sm truncate text-on-surface-variant" data-tip={signaturen}>{signaturen}</span>
	<span class="text-sm truncate text-on-surface-variant">{treffer.autor}</span>
	<span class="text-sm truncate text-on-surface-variant">{nummer || bestand}</span>
</div>
