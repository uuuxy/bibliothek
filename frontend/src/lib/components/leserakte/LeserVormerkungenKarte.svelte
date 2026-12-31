<script>
	import Icon from '../ui/Icon.svelte';
	import Button from '../ui/Button.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import StatusChip from '../ui/StatusChip.svelte';
	import { anzahlText } from '../../utils/format.js';
	import { vormerkungStand } from '../../utils/vormerkungStand.js';
	import { loescheVormerkung, loeschtVormerkung } from '../../utils/vormerkungLoeschen.js';

	/** @type {{ vormerkungen: any[] }} */
	let { vormerkungen = $bindable() } = $props();

	/** @param {any} v */
	async function loesche(v) {
		if (await loescheVormerkung(v)) vormerkungen = vormerkungen.filter((x) => x.id !== v.id);
	}
</script>

<div class="w-full h-full pt-2">
	<div class="flex items-center justify-between pb-3 border-b border-outline-variant mb-6">
		<h3 class="text-title-medium text-on-surface-variant">
			{anzahlText(vormerkungen?.length, 'reserviertes Buch', 'reservierte Bücher')}
		</h3>
	</div>

	<div class="space-y-4">
		<!-- Die Akte lädt an der Theke auf ein Signal der Leitung neu: An der Stelle in der Liste
			     rückte der Fokus auf den Löschknopf der nächsten Vormerkung. -->
		{#each vormerkungen as v (v.id)}
			<div class="border-b border-outline-variant py-4 flex items-start justify-between">
				<div class="flex flex-col gap-1">
					<h4 class="text-on-surface text-title-medium">{v.titel}</h4>
					<!-- Text wie in der Buchakte (vormerkungStand); abholbereit grün wie „bereit“ im Portal. -->
					<div class="flex items-center gap-2">
						<StatusChip
							ton={v.status === 'abholbereit' ? 'erfolg' : 'warten'}
							text={vormerkungStand(v)}
						/>
					</div>
					{#if v.notiz}
						<p class="text-sm text-on-surface-variant mt-1 italic">Notiz: {v.notiz}</p>
					{/if}
				</div>
				<!-- Gesperrt mit Ladekreis, solange die Anfrage läuft, wie „Verlängern" daneben. -->
				<Button
					variant="symbol"
					size="sm"
					loeschen
					onclick={() => loesche(v)}
					disabled={loeschtVormerkung.has(v.id)}
					data-tip="Reservierung löschen"
					aria-label="Reservierung löschen"
				>
					{#if loeschtVormerkung.has(v.id)}
						<Ladekreis size="sm" farbe="aktuell" />
					{:else}
						<Icon name="delete" />
					{/if}
				</Button>
			</div>
		{/each}
	</div>
</div>
