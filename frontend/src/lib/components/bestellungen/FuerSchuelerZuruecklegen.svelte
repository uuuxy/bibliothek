<!-- @component FuerSchuelerZuruecklegen — die Bücher, die Schüler vorgemerkt haben und die im Regal
     stehen: Jemand holt sie und scannt sie an der Theke, dann liegen sie im Abholfach. Zurückgelegt
     wird irgendein Exemplar; eine Nummer nennt die Liste nicht, sonst suchte jemand danach. -->
<script>
	import { onMount } from 'svelte';
	import { apiFetch, leseApiFehler } from '../../apiFetch.js';
	import { abonniereNeuladen } from '../../liveEvents.js';
	import { uiStore } from '../../stores/uiStore.svelte.js';
	import { fehlertext } from '../../utils/fehlertext.js';
	import { formatDatum } from '../../utils/format.js';
	import BuchZeile from '../ui/BuchZeile.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import LadeFehler from '../ui/LadeFehler.svelte';

	/** @typedef {{ id: string, titel: string, isbn?: string, cover_url?: string, signatur?: string, standort?: string, klasse: string, schueler_name: string, erstellt_am: string, verfuegbar: number }} VormerkungImRegal */

	/** Null, bis die erste Antwort da ist. @type {VormerkungImRegal[] | null} */
	let liste = $state(null);
	let ladefehler = $state('');
	/** Es gilt der jüngste Abruf: Eine ältere Antwort nennte ein Buch, das schon im Abholfach liegt. */
	let abruf = 0;

	/** Liefert false, wenn die Antwort nicht kam; die Live-Leitung holt sie dann nach. */
	async function laden() {
		const meiner = ++abruf;
		try {
			const res = await apiFetch('/api/vormerkungen/zuruecklegen');
			if (!res.ok) {
				// Ohne das Recht bleibt auch die Liste von vorhin nicht stehen: Sie nennt Namen.
				if (res.status === 403) liste = null;
				throw new Error(await leseApiFehler(res));
			}
			const neu = await res.json();
			if (meiner !== abruf) return true;
			liste = neu;
			ladefehler = '';
			uiStore.zurueckzulegen = neu.length;
			return true;
		} catch (err) {
			// Scheitert nur das Auffrischen, bleibt die Liste stehen: Danach wird gerade geholt.
			if (meiner === abruf && !liste) ladefehler = fehlertext(err);
			return false;
		}
	}

	function erneut() {
		ladefehler = '';
		void laden();
	}

	onMount(() => {
		void laden();
		// Gescannt wird an der Theke, oft an einem anderen Platz als dem mit dieser Liste.
		const abmelden = abonniereNeuladen('action', laden);
		// Nicht alles, was die Liste ändert, kommt über die Leitung, etwa eine Sperre oder ein neuer Standort.
		// Der Takt ist der der Zahl im Menü (stores/hintergrundAbrufe.svelte.js).
		const takt = setInterval(laden, 30_000);
		return () => {
			abmelden();
			clearInterval(takt);
		};
	});

	/** @param {VormerkungImRegal} v */
	const neben = (v) =>
		[
			v.schueler_name,
			v.signatur && `Signatur ${v.signatur}`,
			v.standort && `Standort ${v.standort}`,
			formatDatum(v.erstellt_am)
		]
			.filter(Boolean)
			.join(' · ');
</script>

<section>
	<h2 class="text-lg text-on-surface">Für Schüler zurücklegen</h2>
	{#if ladefehler}
		<LadeFehler titel="Vormerkungen nicht geladen" text={ladefehler} onerneut={erneut} />
	{:else if !liste}
		<div class="flex justify-center py-6">
			<Ladekreis etikett="Vormerkungen laden" size="lg" />
		</div>
	{:else if liste.length === 0}
		<p class="text-sm text-on-surface-variant">Zurzeit gibt es nichts zurückzulegen</p>
	{:else}
		<p class="text-sm text-on-surface-variant">
			Hol das Buch aus dem Regal und scanne es an der Theke, dann liegt es für das Kind bereit
		</p>
		<ul class="divide-y divide-outline-variant">
			{#each liste as v (v.id)}
				<BuchZeile
					titel={v.titel}
					coverUrl={v.cover_url}
					isbn={v.isbn}
					klasse={v.klasse}
					neben={neben(v)}
					chip={{ text: `${v.verfuegbar} verfügbar`, ton: 'erfolg' }}
				/>
			{/each}
		</ul>
	{/if}
</section>
