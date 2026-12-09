<!-- @component Seitenblatt — Angaben zu dem, was man in einem Raster angetippt hat, in einem Blatt
     am rechten Rand (Material 3, Side sheets: „Standard side sheets display content that
     complements the screen's primary content. They remain visible while people interact with
     primary content."). Ab lg steht es neben dem Inhalt, der dafür mit SEITENBLATT_PLATZ
     einrückt; schmaler füllt es die Breite. Maße nach den Specs: 24 px Rand, 12 px zwischen den
     Elementen oben, Fläche „Surface", Überschrift und Kreuz in „On surface variant". Es schließen
     das Kreuz, Escape (escapeSchliesst, wie bei den Dialogen) und beim Aufrufer ein zweiter
     Klick auf dieselbe Kachel. Den Fokus nimmt es beim Öffnen und gibt ihn zurück (nimmFokus). -->
<script module>
	/** Rand, um den der Inhalt einrückt, solange das Blatt offen ist: so breit wie das Blatt. */
	export const SEITENBLATT_PLATZ = 'lg:pr-90';
</script>

<script>
	import Icon from './Icon.svelte';
	import { escapeSchliesst } from './escapeSchliesst.js';
	import { gibFokusZurueck } from './fokusFalle.js';

	/** @type {{ titel: string, onschliessen: () => void, children: import('svelte').Snippet }} */
	let { titel, onschliessen, children } = $props();

	// Beim Öffnen bekommt das Kreuz den Fokus, das erste Bedienbare, wie in einem Dialog mit Kopf;
	// schmal deckt das Blatt alles ab, der Fokus bliebe sonst unsichtbar dahinter. Gehalten wird er
	// nicht, daneben bleibt der Inhalt bedienbar (M3, Side sheets, Accessibility: „Actions within a
	// side sheet can be focused by tab order using a keyboard or switch control“). Beim Schließen
	// bekommt ihn zurück, was ihn zuletzt vor dem Blatt hatte, meist die angetippte Kachel.
	/** @param {HTMLElement} node */
	function nimmFokus(node) {
		let ausloeser = document.activeElement;
		/** @param {FocusEvent} e */
		const beiFokus = (e) => {
			const vorher = e.relatedTarget;
			if (vorher instanceof HTMLElement && !node.contains(vorher)) ausloeser = vorher;
		};
		node.addEventListener('focusin', beiFokus);
		queueMicrotask(() => node.querySelector('button')?.focus({ preventScroll: true }));
		return {
			destroy() {
				node.removeEventListener('focusin', beiFokus);
				gibFokusZurueck(ausloeser, node);
			}
		};
	}
</script>

<aside
	aria-label={titel}
	use:nimmFokus
	use:escapeSchliesst={onschliessen}
	class="fixed inset-0 z-40 overflow-y-auto bg-surface lg:left-auto lg:w-90 lg:border-l lg:border-outline-variant"
	data-seitenblatt
>
	<div class="flex min-h-16 items-center gap-3 pt-3 pr-3 pl-6">
		<h2 class="min-w-0 flex-1 text-lg text-on-surface-variant">{titel}</h2>
		<button
			class="icon-btn shrink-0 text-on-surface-variant"
			onclick={onschliessen}
			aria-label="Schließen"
			data-tip="Schließen"
		>
			<Icon name="close" />
		</button>
	</div>
	<div class="flex flex-col gap-5 px-6 pt-3 pb-6">
		{@render children()}
	</div>
</aside>
