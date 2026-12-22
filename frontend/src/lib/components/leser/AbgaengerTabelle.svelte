<!-- @component AbgaengerTabelle — die Liste der Abgänger mit offenen Posten in vier
     Zuständen desselben Bildschirmbereichs: Ladefehler, außerhalb der Saison (Hinweis mit
     den Daten), in der Saison ohne Posten („alle entlastet"), in der Saison mit Zeilen
     (Tabelle). Welcher Zustand gilt, sagt der Server über `fenster` — die Oberfläche
     rechnet keinen eigenen Kalender. Der Ladefehler schlägt alle anderen: Eine leere
     Liste nach gescheitertem Abruf ist nicht „alle entlastet", sonst entlässt die
     Bibliothek Schüler, ohne Bücher einzusammeln. -->
<script>
	import SuchZustand from '../ui/SuchZustand.svelte';
	import Tabelle from '../ui/Tabelle.svelte';
	import TabelleSortierKopf, {
		naechsteSortierung,
		nachNamen,
		ordne
	} from '../ui/TabelleSortierKopf.svelte';
	import LadeFehler from '../ui/LadeFehler.svelte';
	import { fokusAuffangen } from '../ui/fokusAuffangen.svelte.js';
	import { ausleiheGesperrt } from './sperrStatus.js';
	import { erlaubteBildschirme } from '../../menue.js';
	import { authStore } from '../../stores/authStore.svelte.js';
	import { ORDNUNG } from '../../utils/listenDruck.js';

	/** @type {{ zeilen: any[], leer: boolean, fenster: { offen: boolean, von: string, bis: string }, ladefehler?: string | null, onErneut?: () => void, onProfil: (student: any) => void }} */
	let { zeilen, leer, fenster, ladefehler = null, onErneut = () => {}, onProfil } = $props();

	// Die Liste geht mit view_graduates auf, die Akte mit view_students: Ohne das führte der Klick
	// zurück auf die Startseite (wie „Im Mahnwesen bearbeiten“ der Statistik).
	const akteOffen = $derived(erlaubteBildschirme(authStore.currentUser).has('students_dir'));

	// Ohne gewählte Spalte bleibt die Ordnung der Seite, überfällige zuerst. Die Kontoauszüge
	// holt der Druck über die Kennungen, ihre Reihenfolge hängt nicht an dieser.
	/** @type {Record<string, (a: any, b: any) => number>} */
	const SPALTE = {
		klasse: (a, b) => ORDNUNG.compare(a.klasse ?? '', b.klasse ?? ''),
		name: nachNamen,
		ausleihen: (a, b) => a.offene_buecher - b.offene_buecher,
		sperre: (a, b) => Number(ausleiheGesperrt(b)) - Number(ausleiheGesperrt(a))
	};
	let sortierung = $state.raw({ spalte: '', absteigend: false });
	const geordnet = $derived(ordne(zeilen, sortierung, SPALTE, nachNamen));
	/** @param {string} spalte */
	const onsortiere = (spalte) => (sortierung = naechsteSortierung(sortierung, spalte));

	/** @type {HTMLElement | undefined} */
	let liste = $state();
	// Eine Rückgabe am anderen Platz nimmt die Zeile aus der Liste, auf der vielleicht der Fokus steht.
	fokusAuffangen(
		() => zeilen,
		() => liste
	);
</script>

{#if ladefehler}
	<LadeFehler onerneut={onErneut} titel="Abgängerliste nicht geladen" text={ladefehler} />
{:else if !fenster.offen}
	<SuchZustand
		symbol="calendar_clock"
		titel="Abschlussklassen erscheinen hier ab Mai"
		hinweis="Vom {fenster.von} bis {fenster.bis} zeigt diese Liste die Abschlussklassen 9H, 10R und 13 mit noch offenen Büchern, zum Einsammeln vor der Entlassung. Wer die Schule schon verlassen hat und noch Bücher schuldet, steht in der Leserdatei unter „Ehemalige“."
	/>
{:else if leer}
	<SuchZustand
		symbol="check"
		titel="Alle Abgänger entlastet"
		hinweis="Kein Schüler der Abschlussklassen hat noch offene Lehrmittel"
	/>
{:else}
	<div bind:this={liste} class="overflow-x-auto">
		<Tabelle beschriftung="Abgänger mit offenen Ausleihen">
			<thead>
				<tr>
					<TabelleSortierKopf {sortierung} {onsortiere} spalte="klasse" text="Klasse" />
					<TabelleSortierKopf {sortierung} {onsortiere} spalte="name" text="Name" />
					<TabelleSortierKopf
						{sortierung}
						{onsortiere}
						spalte="ausleihen"
						text="Offene Ausleihen"
					/>
					<TabelleSortierKopf {sortierung} {onsortiere} spalte="sperre" text="Sperr-Status" />
				</tr>
			</thead>
			<tbody>
				{#each geordnet as student (student.id)}
					<tr
						onclick={akteOffen ? () => onProfil(student) : undefined}
						onkeydown={akteOffen
							? (e) => {
									if (e.key === 'Enter' || e.key === ' ') {
										e.preventDefault();
										onProfil(student);
									}
								}
							: undefined}
						tabindex={akteOffen ? 0 : undefined}
						role={akteOffen ? 'button' : undefined}
						class="animate-slide-up {akteOffen ? 'cursor-pointer' : ''}"
					>
						<td>{student.klasse}</td>
						<td class="font-medium">{student.vorname} {student.nachname}</td>
						<td>
							{student.offene_buecher}
							{student.offene_buecher === 1 ? 'Ausleihe' : 'Ausleihen'}
							{#if student.ueberfaellig > 0}
								<span class="font-medium text-error">
									· {student.ueberfaellig} überfällig
								</span>
							{/if}
						</td>
						<td>
							{#if ausleiheGesperrt(student)}
								<span class="text-sm font-medium text-error">Sperre aktiv</span>
							{/if}
							{#if akteOffen}
								<span class="sr-only">Profil anzeigen</span>
							{/if}
						</td>
					</tr>
				{/each}
			</tbody>
		</Tabelle>
	</div>
{/if}
