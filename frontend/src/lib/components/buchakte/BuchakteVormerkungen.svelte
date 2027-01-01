<script>
	import Tabelle from '../ui/Tabelle.svelte';
	import { vormerkungStand } from '../../utils/vormerkungStand.js';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import SuchZustand from '../ui/SuchZustand.svelte';
	import BuchakteVormerkenDialog from './BuchakteVormerkenDialog.svelte';
	import { loescheVormerkung, loeschtVormerkung } from '../../utils/vormerkungLoeschen.js';
	import Icon from '../ui/Icon.svelte';
	import Button from '../ui/Button.svelte';
	import { untrack } from 'svelte';

	/** @type {{ vormerkungen: any[], titel: any, ladeAlles: (id: string) => void }} */
	let { vormerkungen = $bindable(), titel: angabe, ladeAlles } = $props();
	// Der Reiter gehört zu einem Titel: Was hier noch läuft, meint nie den, der inzwischen dasteht.
	const titel = untrack(() => angabe);
	let reserviert = $state(false);

	// Eine Vormerkung hält ein Exemplar fest, im Abholfach oder im Regal. Fällt sie weg oder kommt eine
	// hinzu, ändern sich die Zahlen im Kopf und manchmal eine andere Vormerkung: Die Akte lädt neu.
	const ladeNeu = () => titel?.id && ladeAlles(titel.id);

	/** @param {any} v */
	async function loesche(v) {
		if (!(await loescheVormerkung(v))) return;
		vormerkungen = vormerkungen.filter((x) => x.id !== v.id);
		ladeNeu();
	}
</script>

<!-- Ohne eigene Überschrift: Der Reiter nennt den Inhalt, wie bei den anderen Reitern der Akte. -->
<div class="space-y-6 pt-4">
	<!-- Vorn bei der Liste wie „<Sache> anlegen“ (ARCHITEKTUR 5.3), das Plus als Symbol. -->
	<div class="flex">
		<Button onclick={() => (reserviert = true)}>
			<Icon name="add" />
			Für Schüler reservieren
		</Button>
	</div>

	{#if vormerkungen.length === 0}
		<SuchZustand symbol="schedule" titel="Keine Reservierungen von Schülern" />
	{:else}
		<Tabelle beschriftung="Reservierungen" class="whitespace-nowrap">
			<thead>
				<tr>
					<th>Stand</th>
					<th>Schüler</th>
					<th>Notiz</th>
					<th class="text-right">Aktion</th>
				</tr>
			</thead>
			<tbody>
				{#each vormerkungen as v (v.id)}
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
								data-tip="Reservierung löschen"
								aria-label="Reservierung löschen"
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

{#if reserviert}
	<BuchakteVormerkenDialog {titel} onclose={() => (reserviert = false)} {ladeNeu} />
{/if}
