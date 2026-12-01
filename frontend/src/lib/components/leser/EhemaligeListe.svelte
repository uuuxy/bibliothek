<!-- @component EhemaligeListe — der Reiter „Ehemalige" der Schülerdatei: wer die
     Schule verlassen hat (laut LUSD-Import oder Versetzung), noch nicht anonymisiert. Die
     Abgängerliste meint die Abschlussklassen (noch an der Schule, Mai bis Juli); die
     Weggegangenen haben diese eigene Liste: dieselbe Serversuche wie „Aktive Schüler", mit
     status=ehemalige. -->
<script>
	import { onMount } from 'svelte';
	import Tabelle from '../ui/Tabelle.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import Icon from '../ui/Icon.svelte';
	import { apiFetch, leseApiFehler } from '../../apiFetch.js';
	import { normalisiereScan } from '../../utils/scanEinordnen.js';
	import { grenzeAus, istGekappt } from '../../utils/listenGrenze.js';
	import Suchpille from '../ui/Suchpille.svelte';
	import LadeFehler from '../ui/LadeFehler.svelte';
	import { ausleiheGesperrt } from './sperrStatus.js';

	/** @type {{ onSelect: (student: any) => void }} */
	let { onSelect } = $props();

	/** @type {any[]} */
	let zeilen = $state.raw([]);
	/** Die Grenze, die der Server für die geladene Liste nennt; 0, wenn keine gilt. */
	let grenze = $state(0);
	let laedt = $state(true);
	/** Leer heißt leer — ein Ladefehler heißt Ladefehler (wie im Papierkorb). */
	let ladefehler = $state('');
	let suche = $state('');
	/** @type {ReturnType<typeof setTimeout> | undefined} */
	let timer;
	// Nur die jüngste Anfrage schreibt die Liste — sonst entschiede die Antwortreihenfolge.
	let ladeNr = 0;

	async function lade() {
		const nr = ++ladeNr;
		laedt = true;
		try {
			const q = normalisiereScan(suche);
			const res = await apiFetch(
				`/api/schueler?status=ehemalige${q ? `&q=${encodeURIComponent(q)}` : ''}`
			);
			// Nur die jüngste Anfrage schreibt, aber sie schreibt in jedem Fall: Sonst blieben
			// nach einem gescheiterten Lauf die Treffer der vorigen Suche unter dem neuen
			// Suchtext stehen.
			// Erst gelesen, dann verglichen: Auch das Lesen des Rumpfs dauert.
			let liste = [];
			let fehler = '';
			let neueGrenze = 0;
			if (res.ok) {
				neueGrenze = grenzeAus(res);
				liste = (await res.json()) || [];
			} else fehler = await leseApiFehler(res);
			if (nr !== ladeNr) return;
			zeilen = liste;
			grenze = neueGrenze;
			ladefehler = fehler;
		} catch (err) {
			if (nr === ladeNr) {
				zeilen = [];
				grenze = 0;
				ladefehler = 'Die Ehemaligen konnten nicht geladen werden: Server nicht erreichbar';
			}
			console.error('Fehler beim Laden der Ehemaligen:', err);
		} finally {
			if (nr === ladeNr) laedt = false;
		}
	}

	function sucheAngestossen() {
		// Der Leerzustand gilt der Suche davor, nach der neuen Eingabe ist noch nicht gefragt.
		if (zeilen.length === 0) laedt = true;
		clearTimeout(timer);
		timer = setTimeout(lade, 250);
	}

	onMount(() => {
		lade();
		return () => clearTimeout(timer);
	});
</script>

<div class="w-full animate-fade-in flex flex-col gap-3 border-b border-outline-variant pb-5">
	<Suchpille
		id="ehemalige-suchfeld"
		bind:wert={suche}
		platzhalter="Name oder Ausweisnummer suchen …"
		etikett="Ehemalige suchen"
		oninput={sucheAngestossen}
	/>
	<p class="text-xs text-on-surface-variant">
		Wer die Schule verlassen hat, bleibt bis zum Ende der Karenzzeit hier stehen und wird danach
		automatisch anonymisiert. Offene Bücher mahnt das Mahnwesen; die Abschlussklassen vor der
		Entlassung stehen unter <em>Abgänger</em>.
	</p>
	<!-- Ohne Suchwort kappt der Server die Liste (Kopf X-Grenze); dann sagt es ein Satz über der
	     Liste, mit dem Weg zum Rest, wie in der Leserdatei. -->
	{#if !laedt && !ladefehler && istGekappt(zeilen.length, grenze)}
		<p class="text-sm text-on-surface-variant">
			Die ersten {zeilen.length} Ehemaligen. Suche nach Name oder Ausweisnummer, um die übrigen zu finden.
		</p>
	{/if}
</div>

{#if laedt}
	<div class="py-12 flex justify-center items-center">
		<Ladekreis size="lg" verzoegert />
	</div>
{:else if ladefehler}
	<LadeFehler onerneut={lade} titel="Ehemalige nicht geladen" text={ladefehler} />
{:else if zeilen.length === 0}
	<div class="py-12 text-center space-y-3 animate-fade-in">
		<div
			class="w-16 h-16 rounded-full bg-surface-container-low border border-outline-variant flex items-center justify-center text-on-surface-variant mx-auto"
		>
			<Icon name="archive" groesse={40} />
		</div>
		<h3 class="text-on-surface text-title-medium">
			{suche.trim() ? 'Keine Ehemaligen gefunden' : 'Keine Ehemaligen im Archiv'}
		</h3>
	</div>
{:else}
	<div class="overflow-x-auto">
		<Tabelle beschriftung="Ehemalige">
			<thead>
				<tr>
					<th>Abgang</th>
					<th>Name</th>
					<th>Ausweisnummer</th>
					<th>Offene Ausleihen</th>
					<th>Sperr-Status</th>
				</tr>
			</thead>
			<tbody>
				{#each zeilen as s (s.id)}
					<tr
						onclick={() => onSelect(s)}
						onkeydown={(e) => {
							if (e.key === 'Enter' || e.key === ' ') {
								e.preventDefault();
								onSelect(s);
							}
						}}
						tabindex="0"
						role="button"
						class="cursor-pointer animate-slide-up"
					>
						<td>{s.abgaenger_jahr || '–'}</td>
						<td class="font-medium">{s.vorname} {s.nachname}</td>
						<td class="font-mono">{s.barcode_id}</td>
						<td>
							{#if s.ausgeliehen_count > 0}
								{s.ausgeliehen_count}
								{s.ausgeliehen_count === 1 ? 'Ausleihe' : 'Ausleihen'}
								{#if s.ueberfaellig_count > 0}
									<span class="font-medium text-error">· {s.ueberfaellig_count} überfällig</span>
								{/if}
							{:else}
								<span class="text-on-surface-variant">–</span>
							{/if}
						</td>
						<td>
							{#if ausleiheGesperrt(s)}
								<span class="text-sm font-medium text-error">Sperre aktiv</span>
							{/if}
							<span class="sr-only">Profil anzeigen</span>
						</td>
					</tr>
				{/each}
			</tbody>
		</Tabelle>
	</div>
{/if}
