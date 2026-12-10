<!-- @component EigenschaftenBild — Bild und Logo des ausgewählten Ausweis-Elements.

     Getrennt von Eigenschaften wie EigenschaftenText: Datei und Seitenverhältnis betreffen nur
     Bilder. Mit dem Haken „Proportionale Skalierung“ liegt der Rahmen eng um das Bild, ohne ihn
     sind Breite und Höhe frei, und das Bild füllt den Rahmen, auch verzerrt (wie „Lock aspect
     ratio“ in Google Präsentationen). -->
<script>
	import Kaestchen from '../components/ui/Kaestchen.svelte';
	import { nimmDatei } from '../utils/dateiwahl.js';
	import { leseKartenBild, passeRahmenAnsBild } from './kartenBild.js';
	import { snackbars } from '../stores/snackbars.svelte.js';
	import { fehlertext } from '../utils/fehlertext.js';

	/** @type {{ el: any }} */
	const { el } = $props();

	/** @param {Event} e */
	async function ladeBildHoch(e) {
		const file = nimmDatei(e);
		// Das Element von jetzt: Bis die Datei gelesen ist, kann schon ein anderes gewählt sein.
		const element = el;
		if (!file || !element) return;
		try {
			element.content = await leseKartenBild(file);
			passeRahmenAnsBild(element);
		} catch (err) {
			snackbars.addToast(fehlertext(err), 'error');
		}
	}

	// Nur das Abhaken setzt stretch: Ältere Bilder ohne Haken bleiben unverzerrt im Rahmen.
	/** @param {Event & { currentTarget: HTMLInputElement }} e */
	function setzeProportional(e) {
		el.proportional = e.currentTarget.checked;
		if (!el.proportional) {
			el.stretch = true;
			return;
		}
		delete el.stretch;
		passeRahmenAnsBild(el);
	}
</script>

<div class="space-y-3 pt-2 border-t border-outline-variant">
	<span class="text-xs font-medium text-on-surface-variant block">Bild</span>
	<input
		type="file"
		accept="image/*"
		aria-label="Bild"
		onchange={ladeBildHoch}
		class="w-full text-xs text-on-surface-variant file:mr-2 file:py-1 file:px-2 file:rounded-md file:border-0 file:text-label-small file:bg-surface-container file:text-on-surface hover:file:bg-surface-container-highest cursor-pointer"
	/>
	<Kaestchen
		checked={!!el.proportional}
		etikett="Proportionale Skalierung"
		onchange={setzeProportional}
	/>
</div>
