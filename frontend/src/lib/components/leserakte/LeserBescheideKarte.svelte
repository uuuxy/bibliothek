<!-- @component LeserBescheideKarte — die Schadensersatz-Bescheide eines Schülers in
     seiner Akte.

     Fragen Eltern in der Bibliothek nach („wir haben da einen Brief bekommen"), braucht die
     Akte mehr als die Gebühr: die Referenznummer, die Frist und ob der Fall schon bei der
     Aufsicht liegt.

     Der Zustand kommt aus bescheidStatus.js, derselben Stelle wie in der Arbeitsliste.
     Nachdruck öffnet dasselbe PDF mit derselben Nummer (nie eine neue). -->
<script>
	import { bescheidStatus } from '../mahnwesen/bescheidStatus.js';
	import StatusChip from '../ui/StatusChip.svelte';
	import Button from '../ui/Button.svelte';
	import Icon from '../ui/Icon.svelte';
	import { anzahlText, formatDatum as datum, formatEuro } from '../../utils/format.js';
	import { zeigePdfAdresse, PDF_BLOCKIERT } from '../../utils/pdfImFenster.js';
	import { snackbars } from '../../stores/snackbars.svelte.js';

	/** @type {{ bescheide: any[] }} */
	let { bescheide = [] } = $props();

	/** @param {any} b */
	function nachdruck(b) {
		if (!zeigePdfAdresse(`/api/bescheide/${b.id}/pdf`))
			snackbars.addToast(PDF_BLOCKIERT, 'warning');
	}
</script>

<!-- Ohne Bescheid zeigt die Karte nichts: Der Bescheid ist der seltene Fall, und eine
     leere Karte „Schadensersatz-Bescheide" in jeder Akte läse sich wie eine offene
     Forderung. Die Entscheidung gehört hierher und nicht in die Akte — sonst muss jeder
     neue Einbauort sie noch einmal treffen. -->
{#if bescheide.length > 0}
	<div class="w-full h-full pt-2">
		<div class="flex items-center justify-between pb-3 border-b border-outline-variant mb-6">
			<h3 class="text-title-medium text-on-surface-variant">
				{anzahlText(bescheide.length, 'Schadensersatz-Bescheid', 'Schadensersatz-Bescheide')}
			</h3>
		</div>

		<div class="space-y-4">
			{#each bescheide as b (b.id)}
				{const stand = $derived(bescheidStatus(b, datum))}
				<div
					class="border-b border-outline-variant py-4 flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between"
				>
					<div class="flex flex-col gap-1">
						<h4 class="font-mono text-on-surface text-title-medium">{b.referenznummer}</h4>
						<span class="text-sm text-on-surface-variant">
							{b.anzahl_positionen}
							{b.anzahl_positionen === 1 ? 'Position' : 'Positionen'} · {formatEuro(b.gesamtbetrag)} ·
							vom {datum(b.brief_datum)}
						</span>
						<span class="text-sm text-on-surface-variant">Frist: {datum(b.frist_bis)}</span>
						<div class="mt-1">
							<StatusChip
								ton={stand.ton}
								icon={stand.icon}
								text={stand.text}
								tip={stand.tip}
								detail={stand.detail}
							/>
						</div>
					</div>
					<Button variant="secondary" class="self-end sm:self-auto" onclick={() => nachdruck(b)}>
						<Icon name="print" />
						Nachdruck
					</Button>
				</div>
			{/each}
		</div>
	</div>
{/if}
