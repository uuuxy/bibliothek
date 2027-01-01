<script>
	import LeserAvatar from '../leser/LeserAvatar.svelte';
	import { leserArtText, istKollegium } from '../leser/leserArt.js';

	let { leser, index, gewaehlt, onSelect } = $props();

	// Die mittlere Spalte sagt, WER da steht: bei einem Schüler die Klasse, bei einem
	// Kollegen seine Art. Ohne das stünde ein Kollege — er hat keine Klasse — in der
	// Liste wie ein Schüler mit fehlender Angabe.
	const kollege = $derived(istKollegium(leser));
	const mitte = $derived(kollege ? leserArtText(leser.art) : leser.klasse);

	// Ein Kollege aus der Selbstanmeldung hat noch keine Ausweisnummer. Das gehört
	// hingeschrieben: Eine leere Spalte sähe nach einem Anzeigefehler aus.
	const ausweis = $derived(leser.barcode_id || 'ohne Ausweis');
</script>

<!-- Ausgerichtete Spalten statt Fließtext: Bei namensgleichen Lesern (Hoffmann/Hofmann) ist das
     Untereinander von Klasse und Ausweisnummer die Entscheidungshilfe. In einer schmalen Liste
     rutschen beide unter den Namen, sonst bliebe ihm kein Platz. Der Kreis sagt „Mensch“, wo
     darunter Bücher stehen (TitelTreffer). Zeilenhöhe 48 px wie die Scanleiste. -->
<div
	id="dropdown-item-{index}"
	role="option"
	aria-selected={gewaehlt}
	aria-label="{leserArtText(leser.art)}: {leser.vorname} {leser.nachname}{kollege
		? ''
		: `, Klasse ${leser.klasse}`}, Ausweis {ausweis}"
	tabindex="-1"
	class="m3-state grid grid-cols-[2rem_minmax(0,1fr)] @xl:grid-cols-[2rem_minmax(0,13rem)_6rem_minmax(0,1fr)] items-center gap-x-4 px-4 py-2 min-h-12 cursor-pointer text-on-surface {gewaehlt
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
	<LeserAvatar {leser} farbig />
	<span class="truncate font-medium">{leser.vorname} {leser.nachname}</span>
	<div class="col-start-2 flex gap-x-4 @xl:contents text-sm text-on-surface-variant">
		<span class="truncate">{mitte}</span>
		<span class="truncate {leser.barcode_id ? '' : 'italic'}">{ausweis}</span>
	</div>
</div>
