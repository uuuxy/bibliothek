<script>
	import Tabelle from '../ui/Tabelle.svelte';
	import { vormerkungStand } from '../../utils/vormerkungStand.js';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import SuchZustand from '../ui/SuchZustand.svelte';
	import BuchakteVormerken from './BuchakteVormerken.svelte';
	import { loescheVormerkung, loeschtVormerkung } from '../../utils/vormerkungLoeschen.js';
	import Icon from '../ui/Icon.svelte';
	import Button from '../ui/Button.svelte';
	import { untrack } from 'svelte';

	/** @type {{ vormerkungen: any[], titel: any, ladeAlles: (id: string) => void }} */
	let { vormerkungen = $bindable(), titel: angabe, ladeAlles } = $props();
	// Der Reiter gehört zu einem Titel: Was hier noch läuft, meint nie den, der inzwischen dasteht.
	const titel = untrack(() => angabe);

	// Eine abholbereite gibt ihr Exemplar frei: Der Nächste rückt nach, oder es geht ins Regal.
	// Beides ändert eine andere Vormerkung und das Exemplar, deshalb lädt die Akte dann neu.
	/** @param {any} v */
	async function loesche(v) {
		if (!(await loescheVormerkung(v))) return;
		vormerkungen = vormerkungen.filter((x) => x.id !== v.id);
		if (v.status === 'abholbereit' && titel?.id) ladeAlles(titel.id);
	}
</script>

<!-- Ohne eigene Überschrift: Der Reiter nennt den Inhalt, wie bei den anderen Reitern der Akte. -->
<div class="space-y-6 pt-4">
	<BuchakteVormerken bind:vormerkungen {titel} />

	{#if vormerkungen.length === 0}
		<SuchZustand symbol="schedule" titel="Keine Vormerkungen" />
	{:else}
		<Tabelle beschriftung="Vormerkungen" class="whitespace-nowrap">
			<thead>
				<tr>
					<th>Stand</th>
					<th>Schüler</th>
					<th>Notiz</th>
					<th class="text-right">Aktion</th>
				</tr>
			</thead>
			<tbody>
				{#each vormerkungen as v, _i (_i)}
					<tr>
						<!-- Wie in der Leserakte: Eine abholbereite Vormerkung nennt ihre Abholfrist. -->
						<td class="font-medium">{vormerkungStand(v)}</td>
						<!-- Textfarbe aus ui/Tabelle: Die Primärfarbe trägt, was man anklickt; der Name ist kein Knopf. -->
						<td class="text-body-medium-emphasized">
							{v.schueler_name || 'Unbekannt'}
						</td>
						<td>
							{v.notiz || '–'}
						</td>
						<td class="text-right">
							<!-- Gesperrt mit Ladekreis, solange die Anfrage läuft, wie in der Leserakte. -->
							<Button
								variant="symbol"
								size="sm"
								loeschen
								onclick={() => loesche(v)}
								disabled={loeschtVormerkung.has(v.id)}
								data-tip="Vormerkung löschen"
								aria-label="Vormerkung löschen"
							>
								{#if loeschtVormerkung.has(v.id)}
									<Ladekreis size="sm" farbe="aktuell" />
								{:else}
									<Icon name="delete" />
								{/if}
							</Button>
						</td>
					</tr>
				{/each}
			</tbody>
		</Tabelle>
	{/if}
</div>
