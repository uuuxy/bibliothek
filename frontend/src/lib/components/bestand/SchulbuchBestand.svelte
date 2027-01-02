<!-- @component SchulbuchBestand — der Bestand der Schulbücher je Fach und darunter, was im Halbjahr
     ausgesondert wurde: der Nachweis, den die Schule zum 15.3. und 15.9. ausdruckt und abheftet
     (Leitfaden Lernmittelfreiheit, 11.3 und 11.5).

     Gliederung, Überschriften und Summen kommen vom Server, damit Blatt und Bildschirm dasselbe
     sagen. Einen Zeitraum wählt hier niemand: Der Bestand gilt für heute, und wo das Halbjahr
     beginnt, weiß der Server. -->
<script>
	import { onMount } from 'svelte';
	import { apiFetch, leseApiFehler } from '../../apiFetch.js';
	import { auflagenAufschluesselung } from '../../utils/auflagenText.js';
	import { anzahlText, formatZahl, jahrgangSpanne } from '../../utils/format.js';
	import { ORDNUNG } from '../../utils/listenDruck.js';
	import { wartenHilft } from '../../utils/wartenHilft.js';
	import Abschnitt from '../ui/Abschnitt.svelte';
	import Button from '../ui/Button.svelte';
	import Icon from '../ui/Icon.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import LadeFehler from '../ui/LadeFehler.svelte';
	import SuchZustand from '../ui/SuchZustand.svelte';
	import Tabelle from '../ui/Tabelle.svelte';
	import TabelleSortierKopf, {
		naechsteSortierung,
		ordne,
		wieGeliefert
	} from '../ui/TabelleSortierKopf.svelte';
	import { ABGANG_SPALTEN } from './abgangSpalten.js';
	import BestandsbuchAbschnitt from './BestandsbuchAbschnitt.svelte';

	const NICHT_GELADEN = 'Der Schulbuch-Bestand konnte nicht geladen werden';
	const ZAHLEN = [
		['exemplare', 'Exemplare'],
		['verliehen', 'Verliehen'],
		['verfuegbar', 'Verfügbar']
	];

	let bestand = $state.raw(/** @type {any} */ (null));
	let fehler = $state('');
	let erneutHilft = $state(true);
	// Die Wahl gilt für alle Fächer zugleich. Vorgabe ist die Ordnung des Blatts: nach Jahrgang,
	// darin nach Titel; sie entscheidet auch bei gleichen Werten.
	let sortierung = $state.raw({ spalte: 'jahrgang', absteigend: false });
	const kopf = $derived({
		sortierung,
		onsortiere: (/** @type {string} */ spalte) =>
			(sortierung = naechsteSortierung(sortierung, spalte))
	});
	/** @param {any[]} zeilen */
	function geordnet(zeilen) {
		const jahrgang = wieGeliefert(zeilen);
		/** @type {Record<string, (a: any, b: any) => number>} */
		const spalten = {
			titel: (a, b) => ORDNUNG.compare(a.title, b.title),
			jahrgang,
			exemplare: (a, b) => a.gesamt - b.gesamt,
			verliehen: (a, b) => a.verliehen - b.verliehen,
			verfuegbar: (a, b) => a.verfuegbar - b.verfuegbar
		};
		return ordne(zeilen, sortierung, spalten, jahrgang);
	}

	const summe = $derived(
		bestand?.anzahl_titel > 0 &&
			[
				`${formatZahl(bestand.anzahl_titel)} Titel mit ${anzahlText(bestand.exemplare, 'Exemplar', 'Exemplaren')}: ${formatZahl(bestand.verliehen)} verliehen`,
				`${formatZahl(bestand.verfuegbar)} verfügbar`,
				bestand.uebrige > 0 &&
					`${formatZahl(bestand.uebrige)} gesperrt, reserviert oder im Abholfach`
			]
				.filter(Boolean)
				.join(', ')
	);

	async function laden() {
		fehler = '';
		try {
			const res = await apiFetch('/api/bestand/schulbuecher');
			if (!res.ok) {
				fehler = await leseApiFehler(res, NICHT_GELADEN);
				erneutHilft = wartenHilft(res.status);
				return;
			}
			bestand = await res.json();
		} catch (e) {
			fehler = NICHT_GELADEN;
			erneutHilft = true;
			console.error('Schulbuch-Bestand:', e);
		}
	}

	onMount(laden);
</script>

<div class="py-6 space-y-6">
	<div class="flex flex-wrap items-center gap-4">
		{#if summe}
			<p class="text-sm text-on-surface-variant">{summe}</p>
		{/if}
		<Button href="/api/bestand/schulbuecher/pdf" target="_blank" rel="noopener" class="ml-auto">
			<Icon name="print" />
			Ausdrucken
		</Button>
	</div>

	{#if fehler}
		<LadeFehler
			titel="Schulbuch-Bestand nicht geladen"
			text={fehler}
			onerneut={erneutHilft ? laden : undefined}
		/>
	{:else if !bestand}
		<Ladekreis etikett="Schulbuch-Bestand lädt" />
	{:else}
		{#each bestand.faecher as fach (fach)}
			<section>
				<Abschnitt titel="{fach.titel} · {anzahlText(fach.exemplare, 'Exemplar', 'Exemplare')}" />
				<div class="overflow-x-auto">
					<Tabelle beschriftung="Schulbuch-Bestand, {fach.titel}">
						<thead>
							<tr>
								<TabelleSortierKopf {...kopf} spalte="titel" text="Titel" />
								<th class="w-40">ISBN</th>
								<TabelleSortierKopf {...kopf} spalte="jahrgang" text="Jahrgang" class="w-32" />
								{#each ZAHLEN as [spalte, text] (spalte)}
									<TabelleSortierKopf {...kopf} {spalte} {text} class="w-32 text-right" />
								{/each}
							</tr>
						</thead>
						<tbody>
							{#each geordnet(fach.zeilen) as buch (buch.id)}
								<tr>
									<td>
										{buch.title}
										{#if buch.auflagenBestand?.length}
											<p class="text-xs text-on-surface-variant">
												{auflagenAufschluesselung(buch.auflagenBestand)}
											</p>
										{/if}
									</td>
									<td class="whitespace-nowrap tabular-nums">{buch.isbn}</td>
									<td class="whitespace-nowrap tabular-nums">
										{jahrgangSpanne(buch.jahrgangVon, buch.jahrgangBis)}
									</td>
									<td class="text-right tabular-nums">{formatZahl(buch.gesamt)}</td>
									<td class="text-right tabular-nums">{formatZahl(buch.verliehen)}</td>
									<td class="text-right tabular-nums">{formatZahl(buch.verfuegbar)}</td>
								</tr>
							{/each}
						</tbody>
					</Tabelle>
				</div>
			</section>
		{:else}
			<SuchZustand symbol="book" titel="Keine Schulbücher im Bestand" />
		{/each}
		<section>
			<BestandsbuchAbschnitt
				abschnitt={bestand.aussonderungen}
				spalten={ABGANG_SPALTEN}
				buchname="Schulbuch-Bestand"
			>
				{#snippet nichts()}
					<p class="text-sm text-on-surface-variant">
						In dieser Zeit wurde kein Schulbuch ausgesondert
					</p>
				{/snippet}
			</BestandsbuchAbschnitt>
		</section>
	{/if}
</div>
