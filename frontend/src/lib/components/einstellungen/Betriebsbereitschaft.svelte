<script>
	import { onMount } from 'svelte';
	import { apiFetch, leseApiFehler } from '../../apiFetch.js';
	import Icon from '../ui/Icon.svelte';
	import Button from '../ui/Button.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import LadeFehler from '../ui/LadeFehler.svelte';
	import { fehlertext } from '../../utils/fehlertext.js';

	let bericht = $state(/** @type {{ gesamt: string, befunde: any[] } | null} */ (null));
	let laedt = $state(true);
	let fehler = $state('');

	// Die Reihenfolge der Bereiche kommt vom Server. Sortiert wird nur nach Dringlichkeit:
	// Wer diese Seite öffnet, will wissen, was ihn aufhält — nicht, was alles gut ist.
	const RANG = { kritisch: 0, warnung: 1, ok: 2 };
	const sortiert = $derived(
		[...(bericht?.befunde ?? [])].sort((a, b) => RANG[a.stufe] - RANG[b.stufe])
	);
	const offen = $derived(sortiert.filter((b) => b.stufe !== 'ok').length);

	// Farben aus den M3-Rollen (styles/rollen.css), nicht aus der Tailwind-Palette — die
	// Ratsche in frontend-hygiene-farben.test.js laesst nur noch Rollen zu, und sie hat
	// beim ersten Anlauf dieser Datei zu Recht angeschlagen.
	//
	// Fuer „Warnung" gibt es keine eigene Rolle: M3 kennt error, aber kein warning. Sie
	// traegt deshalb dieselbe Farbe wie „kritisch" und unterscheidet sich am SYMBOL —
	// ein zweiter Kanal neben der Farbe ist ohnehin die Vorgabe (WCAG 1.4.1).
	const AUSSEHEN = {
		kritisch: { symbol: 'report', farbe: 'text-error', flaeche: 'bg-error-container' },
		warnung: { symbol: 'warning', farbe: 'text-error', flaeche: 'bg-surface-container-low' },
		ok: { symbol: 'check_circle', farbe: 'text-primary', flaeche: 'bg-surface' }
	};

	async function laden() {
		laedt = true;
		fehler = '';
		try {
			const res = await apiFetch('/api/admin/system/betriebsbereitschaft');
			if (!res.ok)
				throw new Error(await leseApiFehler(res, `Abruf fehlgeschlagen: HTTP ${res.status}`));
			bericht = await res.json();
		} catch (e) {
			fehler = fehlertext(e);
		} finally {
			laedt = false;
		}
	}

	onMount(laden);
</script>

<!-- Ein Reiter der Einstellungen, kein eigener Bildschirm, deshalb kein Seitenrahmen; die
     Hülle stellt Einstellungen. Der Einleitungssatz sagt, was diese Ansicht nicht ist, keine
     Fehlerliste: Sie zeigt, was eingerichtet, aber nicht in Betrieb ist, und solche Lücken
     melden sich nie von selbst. -->
<div class="space-y-6">
	<div class="flex items-start justify-between gap-4">
		<p class="max-w-2xl text-sm text-on-surface-variant">
			Was ist eingerichtet, aber nicht in Betrieb? Funktionen, die fertig sind und nichts tun, weil
			eine Einstellung fehlt, melden sich nirgends. Hier stehen sie.
		</p>
		<Button variant="secondary" onclick={laden} disabled={laedt} class="shrink-0">
			<Icon name="refresh" class={laedt ? 'animate-spin' : ''} />
			Neu prüfen
		</Button>
	</div>

	{#if fehler}
		<!-- Ohne eigenen Knopf: „Neu prüfen“ darüber lädt noch einmal. -->
		<LadeFehler titel="Betriebsbereitschaft nicht geladen" text={fehler} />
	{:else if laedt && !bericht}
		<div class="flex justify-center py-16"><Ladekreis size="lg" verzoegert /></div>
	{:else if bericht}
		<p class="text-sm font-medium text-on-surface-variant">
			{#if offen === 0}
				Alles eingerichtet, nichts liegt still
			{:else}
				{offen}
				{offen === 1 ? 'Punkt' : 'Punkte'} offen
			{/if}
		</p>

		<div class="divide-y divide-outline-variant border-y border-outline-variant">
			{#each sortiert as b (b.bereich)}
				{@const stil = AUSSEHEN[b.stufe] ?? AUSSEHEN.ok}

				<div class="flex gap-4 py-4 {stil.flaeche}">
					<Icon name={stil.symbol} class="mt-0.5 {stil.farbe}" />
					<div class="min-w-0">
						<p class="text-on-surface text-body-large-emphasized">{b.bereich}</p>
						<p class="mt-0.5 text-sm text-on-surface">{b.befund}</p>
						{#if b.folge}
							<p class="mt-1 text-sm text-on-surface-variant">{b.folge}</p>
						{/if}
						{#if b.abhilfe}
							<p class="mt-2 text-sm font-medium text-primary">{b.abhilfe}</p>
						{/if}
					</div>
				</div>
			{/each}
		</div>
	{/if}
</div>
