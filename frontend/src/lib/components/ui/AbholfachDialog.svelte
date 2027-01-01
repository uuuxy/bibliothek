<!-- @component AbholfachDialog — nennt die Exemplare, die ins Abholfach gehören, weil jemand auf sie
     wartet: nach dem Wareneingang, nach „Verfügbar“ in der Buchakte, nach „Gefunden“ im
     Fehlbestandsbericht, an einem gesuchten Buch unter „Meldungen“, nach „Im Regal“ an einem nicht
     abgeholten und nach einem Scan auf der Seite „Anfragen“. Die Theke hat ihr eigenes Fenster.

     Ein Dialog und keine Meldung am Rand: Eine Meldung verschwindet von selbst und wird von der
     nächsten ersetzt, und das Buch stünde im Regal, während jemand darauf wartet. M3, Snackbar:
     „messages that are minimally interruptive and don’t require user action“; Dialogs: „critical
     information that requires a specific user task, decision, or acknowledgement“ und „A single
     action may be provided only if it’s an acknowledgement“.

     Er hängt einmal in App.svelte und liest stores/abholfach. Steht eine Rückfrage, auch eine der
     Theke, wartet er: „full-screen dialogs are the only dialogs over which other dialogs can appear“,
     und Escape gehörte sonst dem verdeckten der beiden. -->
<script>
	import Dialog from './Dialog.svelte';
	import Button from './Button.svelte';
	import { abholfachStore } from '../../stores/abholfach.svelte.js';
	import { bestaetigungStore } from '../../stores/bestaetigung.svelte.js';
	import { omniboxStore } from '../../stores/omnibox.svelte.js';
	import { uiStore } from '../../stores/uiStore.svelte.js';
	import { anzahlText } from '../../utils/format.js';
	import { aufgedruckteNummer } from '../../utils/altsoftwareEtikett.js';
	import { erzeugeScanSchutz } from '../../utils/scanErkennung.js';

	const exemplare = $derived(abholfachStore.exemplare);
	// Ihre Rückfrage zeigt die Theke nur selbst: Endet ein Scan erst nach dem Wechsel der Ansicht mit
	// einer Sperre, wartete der Hinweis sonst auf ein Fenster, das niemand sieht.
	const thekeFragt = $derived(uiStore.activeTab === 'kiosk' && omniboxStore.rueckfrageOffen());
	const steht = $derived(abholfachStore.offen && !bestaetigungStore.anfrage && !thekeFragt);

	// Er kann über jeder Ansicht aufgehen, in der gescannt wird: Das Enter des nächsten Scans drückte
	// „Verstanden“, ungelesen. Gemeldet wird der Scan wie bei einer Rückfrage der Theke.
	$effect(() => {
		const beiTaste = erzeugeScanSchutz(() => steht, omniboxStore.scanBeiRueckfrage);
		window.addEventListener('keydown', beiTaste, true);
		return () => window.removeEventListener('keydown', beiTaste, true);
	});
</script>

{#if steht}
	<Dialog
		open={true}
		onclose={abholfachStore.verstanden}
		size="lg"
		ebene="oberst"
		beschriftetDurch="abholfach-titel"
	>
		<div class="space-y-4 p-6">
			<h2 id="abholfach-titel" class="dialog-titel">Ins Abholfach legen</h2>
			<p class="text-sm text-on-surface-variant">
				{anzahlText(exemplare.length, 'Exemplar ist', 'Exemplare sind')} reserviert und
				{exemplare.length === 1 ? 'gehört' : 'gehören'} nicht ins Regal
			</p>
			<!-- M3, Dialogs: Titel und Knopf bleiben stehen, nur die Liste scrollt. -->
			<ul class="max-h-[50vh] overflow-y-auto">
				{#each exemplare as e, i (i)}
					<li class="py-2">
						<p class="text-base text-on-surface">{e.titel}</p>
						<p class="text-sm text-on-surface-variant">
							{aufgedruckteNummer(e.barcode_id)} · für {e.abholfach}
						</p>
					</li>
				{/each}
			</ul>
			<div class="flex justify-end">
				<Button onclick={abholfachStore.verstanden}>Verstanden</Button>
			</div>
		</div>
	</Dialog>
{/if}
