<script>
	import Icon from './Icon.svelte';

	// Ein Status-Chip nach Material 3.
	//
	// M3 kennt für „ein Zustand, den man nur liest" den Chip — nicht das Badge. Deshalb:
	// Radius 8 px (rounded-md, die Chip-Stufe der Shape-Skala; volle Pille wäre der
	// Button), Höhe 24 px, Icon 18 px wie im Chip (Filter chip: Icon 18 dp), getönte Fläche statt
	// Rahmen.
	//
	// Farben sind die Paare container / on-container aus styles/rollen.css; sie halten den
	// Kontrast auch bei kleinem Text.
	//
	// punkt: ein Statuspunkt vor dem Text, wo die Fläche neutral bleibt (BestandChip auf dem
	// Cover der Buchkacheln). vorlesen: der ganze Satz für Hilfstechnik, wenn der sichtbare Text eine
	// Kurzform ist. kuerzen: Der Text endet mit Auslassung, statt aus seinem Platz zu ragen; den
	// ganzen Text zeigt dann tip. In einer Kachel unter 12 rem weicht vorher das Symbol. umbrechen:
	// Der Text bricht um, wo keine Sprechblase den Rest zeigt.
	let {
		ton = 'neutral',
		text,
		detail = '',
		tip = '',
		icon = undefined,
		punkt = undefined,
		vorlesen = '',
		kuerzen = false,
		umbrechen = false
	} = $props();

	const toene = {
		erfolg: 'bg-success-container text-on-success-container',
		warten: 'bg-warning-container text-on-warning-container',
		neutral: 'bg-surface-container text-on-surface-variant',
		// Hebt eine Angabe ohne Zustand hervor (Zähler im Kopf einer Gruppe, Fach im Titelraster),
		// in der Farbe des tonalen Knopfs (M3 Buttons: „Tonal buttons use the secondary color mapping“).
		tonal: 'bg-secondary-container text-on-secondary-container',
		// Etwas stimmt nicht (Meldung, Bestand reicht nicht).
		fehler: 'bg-error-container text-on-error-container'
	};

	const punkte = {
		erfolg: 'bg-success',
		warten: 'bg-warning',
		aus: 'bg-outline'
	};
</script>

<!-- data-chip: Marker für das Typo-Gate — Chips dürfen 12 px (dense), Zellen-Text nicht. -->
<span
	class="inline-flex items-center gap-1 rounded-md px-2 text-label-medium {umbrechen
		? 'min-h-6 max-w-full py-1'
		: 'h-6 whitespace-nowrap'} {kuerzen ? 'min-w-0' : 'shrink-0'} {toene[ton]}"
	data-chip
	data-tip={tip}
>
	{#if punkt}
		<span class="size-2 shrink-0 rounded-full {punkte[punkt]}" aria-hidden="true"></span>
	{/if}
	{#if icon}
		<Icon name={icon} groesse={18} class={kuerzen ? '@max-[12rem]:hidden' : ''} />
	{/if}
	<!-- Ein zusammengesetzter String statt zweier Knoten: Zwischen {#if}-Blöcken frisst der
	     Formatierer die Leerzeichen, im Browser stand dann „Bestätigt  · 05.08." -->
	<span class={kuerzen ? 'truncate' : undefined} aria-hidden={vorlesen ? 'true' : undefined}>
		{detail ? `${text} · ${detail}` : text}
	</span>
	{#if vorlesen}
		<span class="sr-only">{vorlesen}</span>
	{/if}
</span>
