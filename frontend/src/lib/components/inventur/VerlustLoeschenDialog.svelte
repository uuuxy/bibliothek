<!-- @component VerlustLoeschenDialog — Sicherheitsabfrage vorm endgültigen Löschen.

     Eigene, kleine Datei statt eines window.confirm(): Das Haus führt keine nativen
     Browser-Dialoge. Es ist ein echtes DELETE und kein Papierkorb — die Abfrage nennt die
     Zahl, statt nur „sicher?" zu fragen. -->
<script>
	import Dialog from '../ui/Dialog.svelte';
	import Button from '../ui/Button.svelte';
	import { anzahlText, formatZahl } from '../../utils/format.js';

	/** @type {{ open: boolean, anzahl: number, laeuft: boolean, onConfirm: () => void, onClose: () => void }} */
	let { open, anzahl, laeuft, onConfirm, onClose } = $props();
</script>

<Dialog {open} onclose={onClose} size="sm">
	{#snippet header()}
		<h3 class="dialog-titel">Endgültig löschen?</h3>
	{/snippet}
	<div class="p-6 space-y-4">
		<p class="text-sm text-on-surface-variant">
			{anzahlText(anzahl, 'Exemplar wird', 'Exemplare werden')} unwiderruflich aus dem Katalog entfernt.
			Der Fehlbestandsbericht selbst bleibt erhalten, nur die Datensätze der Exemplare sind danach weg,
			das lässt sich nicht rückgängig machen.
		</p>
		<div class="flex flex-wrap-reverse justify-end gap-2 pt-2">
			<Button variant="ghost" onclick={onClose}>Abbrechen</Button>
			<Button variant="danger-solid" onclick={onConfirm} disabled={laeuft}>
				{laeuft ? 'Wird gelöscht …' : `${formatZahl(anzahl)} endgültig löschen`}
			</Button>
		</div>
	</div>
</Dialog>
