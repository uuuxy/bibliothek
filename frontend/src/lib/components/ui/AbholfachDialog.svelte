<!-- @component AbholfachDialog — nennt die Exemplare, die ins Abholfach gehören, weil jemand auf sie
     wartet: nach dem Wareneingang, nach „Verfügbar“ in der Buchakte und nach „Gefunden“ im
     Fehlbestandsbericht. Die Theke hat für die Rückgabe ihr eigenes Fenster.

     Ein Dialog und keine Meldung am Rand: Eine Meldung verschwindet von selbst und wird von der
     nächsten ersetzt, und das Buch stünde im Regal, während jemand darauf wartet. M3, Snackbar:
     „messages that are minimally interruptive and don’t require user action“; Dialogs: „critical
     information that requires a specific user task, decision, or acknowledgement“ und „A single
     action may be provided only if it’s an acknowledgement“.

     Er hängt einmal in App.svelte und liest stores/abholfach. Steht eine Rückfrage, wartet er: „full-screen
     dialogs are the only dialogs over which other dialogs can appear“, und Escape gehörte sonst dem
     verdeckten der beiden. -->
<script>
	import Dialog from './Dialog.svelte';
	import Button from './Button.svelte';
	import { abholfachStore } from '../../stores/abholfach.svelte.js';
	import { bestaetigungStore } from '../../stores/bestaetigung.svelte.js';
	import { anzahlText } from '../../utils/format.js';

	const exemplare = $derived(abholfachStore.exemplare);
</script>

{#if exemplare.length > 0 && !bestaetigungStore.anfrage}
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
				{anzahlText(exemplare.length, 'Exemplar ist', 'Exemplare sind')} vorgemerkt und
				{exemplare.length === 1 ? 'gehört' : 'gehören'} nicht ins Regal
			</p>
			<!-- M3, Dialogs: Titel und Knopf bleiben stehen, nur die Liste scrollt. -->
			<ul class="max-h-[50vh] overflow-y-auto">
				{#each exemplare as e, i (i)}
					<li class="py-2">
						<p class="text-base text-on-surface">{e.titel}</p>
						<p class="text-sm text-on-surface-variant">{e.barcode_id} · für {e.abholfach}</p>
					</li>
				{/each}
			</ul>
			<div class="flex justify-end">
				<Button onclick={abholfachStore.verstanden}>Verstanden</Button>
			</div>
		</div>
	</Dialog>
{/if}
