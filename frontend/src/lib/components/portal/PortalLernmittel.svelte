<script>
	/**
	 * @component PortalLernmittel
	 * Die Nur-Lese-Sicht des Kollegiums auf die Lernmittel: Bestand und Mengen je Jahrgang
	 * plus die Klassensatz-Zuordnung, damit Lehrkräfte sehen, was da ist und wie viel.
	 *
	 * Hinter der Anmeldung statt im öffentlichen OPAC: Der OPAC schließt
	 * Schulbücher aus (Suchtreffer-Flut, internal/api/portal/opac.go), und die Bestandszahlen der
	 * Schule gehören nicht offen ins Netz. Die Daten kommen über die Portal-Türen
	 * /api/portal/klassensaetze (Anmeldung genügt, kein
	 * view_books — das Recht würde der Rolle den ganzen Medienkatalog öffnen).
	 */
	import { onMount } from 'svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import Button from '../ui/Button.svelte';
	import { apiFetch } from '../../apiFetch.js';
	import KlassenKarte from '../../../inventur/lib/components/admin/KlassenKarte.svelte';
	import KlassenSuchfeld from '../../../inventur/lib/components/KlassenSuchfeld.svelte';
	import { klassenTreffer } from '../../../inventur/lib/klassenSuche.js';
	import SuchZustand from '../ui/SuchZustand.svelte';
	import SchulbuchBlatt from './SchulbuchBlatt.svelte';
	import { SEITENBLATT_PLATZ } from '../ui/Seitenblatt.svelte';

	/** @type {{ className: string, books: any[] }[]} */
	let klassensaetze = $state.raw([]);
	/** Immer nur eine Klasse offen — wie unter Bibliothek → Klassensätze. @type {string|null} */
	let offeneKlasse = $state(null);
	let laedt = $state(true);
	let ladefehler = $state(false);

	// Dieselbe Suche wie unter Bibliothek → Klassensätze: Bleibt eine Klasse übrig, klappt sie auf.
	let klassenSuche = $state('');
	let vorschlaegeOffen = $state(false);
	const treffer = $derived(klassenTreffer(klassensaetze, klassenSuche));
	$effect(() => {
		if (treffer.gruppen.length === 1) offeneKlasse = treffer.gruppen[0].className;
	});

	// Das Seitenblatt zeigt ein Buch der offenen Klasse; wechselt die Klasse, schließt es.
	let gewaehltId = $state(/** @type {string | null} */ (null));
	const gewaehlt = $derived(
		klassensaetze
			.find((g) => g.className === offeneKlasse)
			?.books.find((b) => b.id === gewaehltId) ?? null
	);
	/** @param {any} b */
	const waehle = (b) => (gewaehltId = gewaehltId === b.id ? null : b.id);

	async function lade() {
		laedt = true;
		ladefehler = false;
		try {
			const k = await apiFetch('/api/portal/klassensaetze');
			if (k.ok) klassensaetze = await k.json();
			else ladefehler = true;
		} catch {
			// Sonst sagte der leere Zustand unten „Noch keine Klassensätze zugeordnet", auch wenn
			// der Abruf gescheitert ist: keine fehlende Meldung, sondern eine falsche Auskunft.
			ladefehler = true;
		} finally {
			laedt = false;
		}
	}
	onMount(lade);
</script>

<!-- Ein Reiter = eine Liste. Der Reiter ist die Überschrift; Beitexte wären eine dritte
     Ebene unter Reiter und Abschnitt. Die Suche steht wie unter Bibliothek → Klassensätze immer
     da; `mt-2` setzt die Pille so weit unter die Reiter wie die im Reiter „Schulbücher“. -->
<div class="flex flex-col gap-6 pt-2 {gewaehlt ? SEITENBLATT_PLATZ : ''}">
	<KlassenSuchfeld
		bind:klassenSuche
		bind:isKlasseDropdownOpen={vorschlaegeOffen}
		klassen={laedt || ladefehler ? null : treffer.namen}
		onSelectKlasse={(klasse) => {
			klassenSuche = klasse;
			vorschlaegeOffen = false;
		}}
		class="mt-2 w-full"
	/>
	{#if laedt}
		<div class="flex justify-center py-16">
			<Ladekreis size="lg" verzoegert />
		</div>
	{:else if ladefehler}
		<p class="py-4 text-body-medium-emphasized text-error" role="alert">
			Die Klassensätze konnten nicht geladen werden. Das hier bedeutet NICHT, dass keine zugeordnet
			sind.
			<Button variant="ghost" size="sm" onclick={lade}>Erneut versuchen</Button>
		</p>
	{:else if klassensaetze.length === 0}
		<p class="py-4 text-sm text-on-surface-variant">Noch keine Klassensätze zugeordnet</p>
	{:else if treffer.gruppen.length === 0}
		<SuchZustand
			symbol="menu_book"
			titel="Keine Klasse gefunden"
			hinweis={`Zu „${klassenSuche}" gibt es keinen Klassensatz. Suchfeld leeren zeigt wieder alle.`}
		/>
	{:else}
		<!-- Dieselbe Karte wie unter Bibliothek → Klassensätze, nur lesend:
		     /api/portal/klassensaetze ist derselbe Handler wie /api/class-books, also auch
		     dieselbe Darstellung. -->
		<div>
			{#each treffer.gruppen as gruppe (gruppe.className)}
				<KlassenKarte
					group={gruppe}
					offen={offeneKlasse === gruppe.className}
					onToggle={() =>
						(offeneKlasse = offeneKlasse === gruppe.className ? null : gruppe.className)}
					onwahl={waehle}
					{gewaehltId}
				/>
			{/each}
		</div>
	{/if}
</div>
{#if gewaehlt}
	<SchulbuchBlatt buch={gewaehlt} onschliessen={() => (gewaehltId = null)} />
{/if}
