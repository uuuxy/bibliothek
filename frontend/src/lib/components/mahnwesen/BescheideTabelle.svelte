<!-- @component BescheideTabelle — der Reiter „Schadensersatz": wer schuldet Geld, und
     was ist der nächste Schritt.

     Die ersten drei Reiter des Mahnwesens fragen „Wer hat Bücher zu spät?". Dieser
     fragt nach dem Geld: Sobald ein Verlust oder Schaden gemeldet ist, endet die
     Ausleihe (internal/repository/schaden.go), das Kind fällt aus der Mahnliste und stünde sonst
     nirgends mehr. Deshalb hat die Stufe „Forderung offen, noch kein Brief" ihre eigene
     Zeile, oben, weil sie der
     erste Schritt ist; darunter die Briefe, abgelaufene Fristen zuerst (Server).

     Jede Zeile trägt ihren Zustand als Chip mit dem nächsten Schritt im Tipp und
     genau die Aktionen, die dazu passen: Bescheid erstellen, Nachdruck, Übergeben. -->
<script>
	import { bescheideStore } from '../../stores/bescheide.svelte.js';
	import { mahnwesenStore } from '../../stores/mahnwesen.svelte.js';
	import { passtZurSuche } from '../../utils/suchnorm.js';
	import Tabelle from '../ui/Tabelle.svelte';
	import { naechsteSortierung } from '../ui/TabelleSortierKopf.svelte';
	import BescheideKopf, { ordneBescheide } from './BescheideKopf.svelte';
	import StatusChip from '../ui/StatusChip.svelte';
	import Button from '../ui/Button.svelte';
	import LadeFehler from '../ui/LadeFehler.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import NameZurAkte from './NameZurAkte.svelte';
	import { bescheidStatus } from './bescheidStatus.js';
	import Icon from '../ui/Icon.svelte';
	import { formatDatum as datum, formatEuro } from '../../utils/format.js';
	import { zeigePdfAdresse, PDF_BLOCKIERT } from '../../utils/pdfImFenster.js';
	import { snackbars } from '../../stores/snackbars.svelte.js';

	/** @type {{ darfSchreiben: boolean, onBescheid: (schuelerId: string) => void }} */
	let { darfSchreiben, onBescheid } = $props();

	/** @param {any} b */
	function nachdruck(b) {
		if (!zeigePdfAdresse(`/api/bescheide/${b.id}/pdf`))
			snackbars.addToast(PDF_BLOCKIERT, 'warning');
	}

	const leer = $derived(
		bescheideStore.ausstehend.length === 0 && bescheideStore.zeilen.length === 0
	);

	// Suche und Klassenfilter der Seite gelten auch hier, nach derselben Regel wie in der Mahnliste.
	/** @param {any} z */
	const passt = (z) =>
		(!mahnwesenStore.gewaehlteKlasse || z.klasse === mahnwesenStore.gewaehlteKlasse) &&
		passtZurSuche(mahnwesenStore.suche, z.schueler_name, z.klasse);
	let sortierung = $state.raw({ spalte: '', absteigend: false });
	/** @param {string} spalte */
	const onsortiere = (spalte) => (sortierung = naechsteSortierung(sortierung, spalte));
	const geordnet = $derived(
		ordneBescheide(
			bescheideStore.ausstehend.filter(passt),
			bescheideStore.zeilen.filter(passt),
			sortierung
		)
	);
</script>

<!-- Der Name führt auf „Gebühren & Schäden": Dort wird bezahlt und storniert. -->
{#snippet schueler(id, name, klasse)}
	<NameZurAkte
		{id}
		name={name || 'Angaben getilgt'}
		etikett="Akte von {name} öffnen"
		rolle="text-body-large-emphasized"
		reiter="gebuehren"
	/>
	{#if klasse}
		<span class="text-on-surface-variant"> · {klasse}</span>
	{/if}
{/snippet}

<!-- „Keine offenen Fälle" erst, wenn die Listen da sind: vorher der Ladekreis, nach einem
     Fehlschlag der Grund. Listen von vorhin bleiben stehen. -->
{#if leer && bescheideStore.ladefehler}
	<LadeFehler
		titel="Schadensersatz nicht geladen"
		text={bescheideStore.ladefehler}
		onerneut={() => bescheideStore.lade()}
	/>
{:else if leer && !bescheideStore.geladen}
	<div class="flex justify-center py-10"><Ladekreis etikett="Schadensersatz lädt" /></div>
{:else if leer}
	<div class="rounded-xl border border-outline-variant py-10 text-center">
		<p class="text-on-surface text-body-large-emphasized">Keine offenen Schadensersatz-Fälle</p>
		<p class="mt-1 text-sm text-on-surface-variant">
			Ein Fall beginnt in der Leserakte mit „Verlust oder Schaden melden“ an der Ausleihzeile. Er
			steht dann hier, bis der Bescheid erstellt, die Frist abgelaufen und der Fall übergeben ist.
		</p>
	</div>
{:else}
	<div class="w-full pb-6">
		<div class="w-full overflow-x-auto">
			<Tabelle beschriftung="Schadensersatz: Forderungen und Bescheide" class="whitespace-nowrap">
				<BescheideKopf {sortierung} {onsortiere} />
				<tbody>
					{#each geordnet.ausstehend as z (z.schueler_id)}
						<tr>
							<td><span class="text-sm text-on-surface-variant">noch keine</span></td>
							<td>
								{@render schueler(z.schueler_id, z.schueler_name, z.klasse)}
								<span class="block text-sm text-on-surface-variant">
									{z.anzahl}
									{z.anzahl === 1 ? 'Forderung' : 'Forderungen'} · seit {datum(z.seit)}
								</span>
							</td>
							<td class="text-right tabular-nums">{formatEuro(z.summe)}</td>
							<td><span class="text-on-surface-variant">–</span></td>
							<td>
								{#if z.land}
									<StatusChip
										ton="warten"
										icon="description"
										text="Bescheid noch nicht erstellt"
										tip="Verlust oder Schaden ist gemeldet. Der Brief mit Referenznummer und Frist fehlt noch."
									/>
								{:else}
									<StatusChip
										ton="neutral"
										text="Kein Bescheid des Landes"
										tip="Für Bücher der Schülerbücherei und für Geräte gibt es keinen Bescheid des Landes; bezahlt wird in der Akte"
									/>
								{/if}
							</td>
							<td class="text-right whitespace-nowrap">
								{#if darfSchreiben && z.land}
									<Button variant="tonal" onclick={() => onBescheid(z.schueler_id)}>
										Bescheid erstellen
									</Button>
								{/if}
							</td>
						</tr>
					{/each}
					{#each geordnet.zeilen as b (b.id)}
						{const stand = $derived(bescheidStatus(b, datum))}
						<tr>
							<!-- Optik gehört in die Zelle, nicht an sie (Tabellen-Ratsche): <td> trägt
							     nur Breite, Ausrichtung, Umbruch und Ziffernform. -->
							<td><span class="font-mono text-sm">{b.referenznummer}</span></td>
							<td>
								{#if b.schueler_id}
									{@render schueler(b.schueler_id, b.schueler_name, b.klasse)}
								{:else}
									<span class="text-on-surface text-body-medium-emphasized">Angaben getilgt</span>
								{/if}
								<span class="block text-sm text-on-surface-variant">
									{b.anzahl_positionen}
									{b.anzahl_positionen === 1 ? 'Position' : 'Positionen'} · vom {datum(
										b.brief_datum
									)}
								</span>
							</td>
							<td class="text-right tabular-nums">{formatEuro(b.gesamtbetrag)}</td>
							<td class="tabular-nums">{datum(b.frist_bis)}</td>
							<td>
								<StatusChip
									ton={stand.ton}
									icon={stand.icon}
									text={stand.text}
									tip={stand.tip}
									detail={stand.detail}
								/>
							</td>
							<td class="space-x-2 text-right whitespace-nowrap">
								<Button variant="secondary" onclick={() => nachdruck(b)}>
									<Icon name="print" />
									Nachdruck
								</Button>
								{#if darfSchreiben && b.status === 'offen' && b.frist_abgelaufen}
									<Button
										variant="tonal"
										onclick={() => bescheideStore.uebergebe(b.id)}
										disabled={bescheideStore.uebergibt !== ''}
									>
										{#if bescheideStore.uebergibt === b.id}<Ladekreis
												size="sm"
												farbe="aktuell"
											/>{/if}
										Übergeben
									</Button>
								{/if}
							</td>
						</tr>
					{/each}
					{#if geordnet.ausstehend.length === 0 && geordnet.zeilen.length === 0}
						<tr>
							<td colspan="6" class="text-center">Keine Treffer für die Klasse oder die Suche</td>
						</tr>
					{/if}
				</tbody>
			</Tabelle>
		</div>
	</div>
{/if}
