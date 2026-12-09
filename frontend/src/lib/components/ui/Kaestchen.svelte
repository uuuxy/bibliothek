<!-- @component Kaestchen — das Kontrollkästchen der Anwendung (Material 3).

     Ein natives Kästchen lässt sich nicht nach M3 einkleiden: Farb- und Rundungsklassen
     bewirken an ihm nichts, der Browser zeichnet sein eigenes. Dieses Bauteil zeichnet
     deshalb selbst (appearance-none):
       - Kasten 18 px, Rahmen 2 px in `on-surface-variant`, Ecken 2 px (rounded-xs).
       - Ausgewählt: Fläche `primary`, Häkchen in `on-primary` (Icon check aus ui/Icon, nicht
         handgezeichnet — Ratsche frontend-hygiene-icons.test.js).
       - Unbestimmt (`indeterminate`): dieselbe Fläche, ein Strich statt Häkchen.
       - State-Layer 40 px rund für Hover 8 % und Fokus 10 % — das ist das Eingabeelement
         selbst. Es ist zugleich der Berührbereich, größer als der Kasten. Nach außen
         beansprucht das Bauteil aber nur 18 px (negativer Rand), damit es in eine
         36-px-Tabellenzeile passt; der Kreis ragt beim Hover über die Zeile hinaus,
         genau wie in M3-Listen.
       - Senkrecht mittig (align-middle, M3 Lists: „Leading element alignment … Center“): Auf
         der Grundlinie stand der Kasten in einer Tabellenzelle 8 px zu hoch, weil die Grundlinie
         der Hülle die Unterkante des 40-px-Eingabeelements ist.
       - Fehler (`ungueltig`): Rahmen und Fläche in `error`.
       - Deaktiviert: 38 % `on-surface`, wie M3 es vorschreibt.

     Bedeutung (M3): Ein Kästchen wählt aus einer Liste aus oder schaltet eine Option
     eines Formulars. Ein Zustand („Konto aktiv") ist ein Switch.svelte.

     Beschriftung: Mit `label` ist das Bauteil ein <label> mit sichtbarem Text. Ohne
     `label` (Tabellenzelle) ist `aria-label` Pflicht — sonst liest der Screenreader
     nur „Kontrollkästchen". Alles Unbenannte (name, value, aria-*, title, onclick …)
     landet unverändert auf dem Eingabeelement.

     Hinweis (`hint`, nur mit Beschriftung): ein Satz darunter, eingerückt bis zu ihrem Text
     (Kasten 18 px, Lücke 12 px) und wie im Feld über aria-describedby verbunden. -->
<script>
	import Icon from './Icon.svelte';

	/** @type {{
	 *   checked?: boolean,
	 *   indeterminate?: boolean,
	 *   etikett?: string,
	 *   hint?: string,
	 *   disabled?: boolean,
	 *   ungueltig?: boolean,
	 *   class?: string,
	 *   onchange?: (event: Event & { currentTarget: HTMLInputElement }) => void,
	 *   [rest: string]: any
	 * }} */
	let {
		checked = $bindable(false),
		indeterminate = false,
		etikett = '',
		hint = '',
		disabled = false,
		ungueltig = false,
		class: klasse = '',
		onchange,
		...rest
	} = $props();

	// Oft rechnet die Seite den Haken aus ihrer Auswahl und schaltet ihn schon im Klick um. Steht ihr
	// Wert beim Ändern schon da, schreibt das Kästchen nichts zurück: Sonst hielte es den Haken fest,
	// und eine spätere Änderung der Seite („Auswahl aufheben“) käme nicht mehr an.
	/** @param {Event & { currentTarget: HTMLInputElement }} e */
	function aendern(e) {
		if (checked !== e.currentTarget.checked) checked = e.currentTarget.checked;
		onchange?.(e);
	}

	// Eigene Kennung je Kästchen: Ziel für aria-describedby, zwei Kästchen teilen sich keine ID.
	const eigen = $props.id();
	const hinweisId = `${eigen}-hinweis`;
	const mitHinweis = $derived(!!(etikett && hint));

	const kastenFarbe = $derived(
		ungueltig
			? 'border-error peer-checked:bg-error peer-indeterminate:bg-error'
			: 'border-on-surface-variant peer-checked:border-primary peer-checked:bg-primary peer-indeterminate:border-primary peer-indeterminate:bg-primary'
	);
	const schichtFarbe = $derived(
		ungueltig
			? 'hover:bg-error/8 focus-visible:bg-error/10'
			: 'hover:bg-on-surface/8 focus-visible:bg-on-surface/10 checked:hover:bg-primary/8 checked:focus-visible:bg-primary/10'
	);
	// Die Welle beim Drücken zeigt die Farbe des kommenden Zustands (md.comp.checkbox:
	// unselected-pressed-state-layer-color primary, selected-pressed-… on-surface).
	const welle = $derived(
		ungueltig ? 'var(--color-error)' : checked ? 'var(--color-on-surface)' : 'var(--color-primary)'
	);
</script>

{#snippet kasten(zusatz)}
	<span
		class="relative -m-2.75 inline-grid h-10 w-10 shrink-0 place-items-center rounded-full align-middle {zusatz}"
		data-welle
		style:--welle-farbe={welle}
	>
		<input
			type="checkbox"
			{checked}
			onchange={aendern}
			{indeterminate}
			{disabled}
			class="peer col-start-1 row-start-1 h-10 w-10 cursor-pointer appearance-none rounded-full transition-colors disabled:cursor-default {schichtFarbe}"
			aria-describedby={mitHinweis ? hinweisId : undefined}
			{...rest}
		/>
		<span
			aria-hidden="true"
			class="pointer-events-none col-start-1 row-start-1 grid h-4.5 w-4.5 place-items-center rounded-xs border-2 text-on-primary transition-colors peer-disabled:border-on-surface/38 peer-disabled:peer-checked:border-transparent peer-disabled:peer-checked:bg-on-surface/38 peer-disabled:peer-indeterminate:border-transparent peer-disabled:peer-indeterminate:bg-on-surface/38 {kastenFarbe}"
		>
			{#if indeterminate}
				<Icon name="remove" groesse={18} />
			{:else if checked}
				<Icon name="check" groesse={18} />
			{/if}
		</span>
	</span>
{/snippet}

{#snippet beschriftet(zusatz)}
	<label
		class="inline-flex items-center gap-3 text-sm text-on-surface select-none {disabled
			? 'cursor-default opacity-60'
			: 'cursor-pointer'} {zusatz}"
	>
		{@render kasten('')}
		<span>{etikett}</span>
	</label>
{/snippet}

{#if mitHinweis}
	<!-- Als Spalte: In einer Textzeile höbe die Trefferfläche (40 px) die Zeile an, der Hinweis rückte ab. -->
	<div class="flex flex-col items-start {klasse}">
		{@render beschriftet('')}
		<p id={hinweisId} class="mt-1.5 pl-7.5 text-xs text-on-surface-variant">{hint}</p>
	</div>
{:else if etikett}
	{@render beschriftet(klasse)}
{:else}
	{@render kasten(klasse)}
{/if}
