<script>
	import { onMount } from 'svelte';
	import { SvelteSet } from 'svelte/reactivity';
	import { apiFetch, leseApiFehler } from '../../apiFetch.js';
	import Icon from '../ui/Icon.svelte';
	import Button from '../ui/Button.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import LadeFehler from '../ui/LadeFehler.svelte';
	import { fehlertext } from '../../utils/fehlertext.js';
	import { anzahlText, formatDatum } from '../../utils/format.js';
	import { hatRecht } from '../../menue.js';
	import { authStore } from '../../stores/authStore.svelte.js';
	import { backupStatus } from '../../stores/backupStatus.svelte.js';
	import { snackbars } from '../../stores/snackbars.svelte.js';

	/** @typedef {{ bereich: string, stufe: 'kritisch' | 'warnung' | 'ok', befund: string, folge?: string, abhilfe?: string, ignoriert_seit?: string | null }} Befund */

	let bericht = $state(/** @type {{ gesamt: string, befunde: Befund[] } | null} */ (null));
	let laedt = $state(true);
	let fehler = $state('');
	/** Die Bereiche, deren „Ignorieren“ gerade gespeichert wird. */
	const speichert = new SvelteSet();

	// Dasselbe Recht, mit dem man die Alarm-Empfänger einstellt; die Tür verlangt es auch.
	const darfIgnorieren = $derived(hatRecht(authStore.currentUser, 'manage_settings'));

	/** @param {Befund} b */
	const zustand = (b) => (b.ignoriert_seit ? 'ignoriert' : b.stufe);

	// Die Reihenfolge der Bereiche kommt vom Server. Sortiert wird nur nach Dringlichkeit:
	// Wer diese Seite öffnet, will wissen, was ihn aufhält — nicht, was alles gut ist.
	const RANG = { kritisch: 0, warnung: 1, ignoriert: 2, ok: 3 };
	const ignoriert = $derived(bericht?.befunde.filter((b) => b.ignoriert_seit).length ?? 0);
	const offen = $derived(
		bericht?.befunde.filter((b) => b.stufe !== 'ok' && !b.ignoriert_seit).length ?? 0
	);
	const stand = $derived.by(() => {
		if (offen + ignoriert === 0) return 'Alles eingerichtet, nichts liegt still';
		const punkte = offen === 0 ? 'Kein Punkt' : anzahlText(offen, 'Punkt', 'Punkte');
		return `${punkte} offen${ignoriert ? `, ${ignoriert} ignoriert` : ''}`;
	});

	// Farben aus den M3-Rollen (styles/rollen.css), nicht aus der Tailwind-Palette — die
	// Ratsche in frontend-hygiene-farben.test.js laesst nur noch Rollen zu, und sie hat
	// beim ersten Anlauf dieser Datei zu Recht angeschlagen.
	//
	// Fuer „Warnung" gibt es keine eigene Rolle: M3 kennt error, aber kein warning. Sie
	// traegt deshalb dieselbe Farbe wie „kritisch" und unterscheidet sich am SYMBOL —
	// ein zweiter Kanal neben der Farbe ist ohnehin die Vorgabe (WCAG 1.4.1).
	/** @type {Record<ReturnType<typeof zustand>, { symbol: import('../ui/iconNamen.js').IconName, farbe: string, flaeche: string }>} */
	const AUSSEHEN = {
		kritisch: { symbol: 'report', farbe: 'text-error', flaeche: 'bg-error-container' },
		warnung: { symbol: 'warning', farbe: 'text-error', flaeche: 'bg-surface-container-low' },
		ignoriert: {
			symbol: 'notifications_off',
			farbe: 'text-on-surface-variant',
			flaeche: 'bg-surface'
		},
		ok: { symbol: 'check_circle', farbe: 'text-primary', flaeche: 'bg-surface' }
	};

	async function laden() {
		laedt = true;
		fehler = '';
		try {
			const res = await apiFetch('/api/admin/system/betriebsbereitschaft');
			if (!res.ok)
				throw new Error(await leseApiFehler(res, `Abruf fehlgeschlagen: HTTP ${res.status}`));
			const geladen = await res.json();
			// Nur beim Laden, nicht beim Klick auf „Ignorieren“: Die Zeile bleibt unter dem Zeiger
			// stehen, und derselbe Knopf nimmt es zurück.
			geladen.befunde.sort(
				(/** @type {Befund} */ a, /** @type {Befund} */ b) => RANG[zustand(a)] - RANG[zustand(b)]
			);
			bericht = geladen;
		} catch (e) {
			fehler = fehlertext(e);
		} finally {
			laedt = false;
		}
	}

	/** @param {Befund} b */
	async function schalteIgnorieren(b) {
		// Je Bereich: Der Klick auf den nächsten gilt schon, während dieser speichert.
		if (speichert.has(b.bereich)) return;
		speichert.add(b.bereich);
		try {
			const res = await apiFetch('/api/admin/system/betriebsbereitschaft/ignoriert', {
				method: 'PUT',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ bereich: b.bereich, stufe: b.stufe, ignoriert: !b.ignoriert_seit })
			});
			if (!res.ok)
				throw new Error(await leseApiFehler(res, `Nicht gespeichert: HTTP ${res.status}`));
			b.ignoriert_seit = (await res.json()).ignoriert_seit;
			// Der Hinweis auf eine fehlende Sicherung über jeder Seite gehört zu einem der Punkte. Ohne
			// await: Solange er lädt, nähme der Knopf den Klick zurück nicht an.
			backupStatus.aktualisiere();
		} catch (e) {
			snackbars.addToast(fehlertext(e), 'error');
		} finally {
			speichert.delete(b.bereich);
		}
	}

	onMount(laden);
</script>

<!-- Ein Reiter der Einstellungen, kein eigener Bildschirm, deshalb kein Seitenrahmen; Überschrift
     und Satz stellt KategorieRahmen. Wie „Fehler im Log“: links der Stand, rechts der Knopf. -->
<div class="space-y-6">
	<div class="flex items-start justify-between gap-4">
		{#if bericht && !fehler}
			<p role="status" class="text-sm font-medium text-on-surface-variant">{stand}</p>
		{:else}
			<span></span>
		{/if}
		<!-- Nicht während „Ignorieren“ speichert: Der Abruf könnte den Stand davor bringen. -->
		<Button
			variant="secondary"
			onclick={laden}
			disabled={laedt || speichert.size > 0}
			class="shrink-0"
		>
			<Icon name="refresh" class={laedt ? 'animate-spin' : ''} />
			Neu prüfen
		</Button>
	</div>

	{#if fehler}
		<!-- Ohne eigenen Knopf: „Neu prüfen“ darüber lädt noch einmal. -->
		<LadeFehler titel="Betriebsbereitschaft nicht geladen" text={fehler} />
	{:else if laedt && !bericht}
		<div class="flex justify-center py-16">
			<Ladekreis etikett="Betriebsbereitschaft lädt" size="lg" />
		</div>
	{:else if bericht}
		<div class="divide-y divide-outline-variant border-y border-outline-variant">
			{#each bericht.befunde as b (b.bereich)}
				{const stil = $derived(AUSSEHEN[zustand(b)] ?? AUSSEHEN.ok)}
				{const schrift = $derived(b.ignoriert_seit ? 'text-on-surface-variant' : 'text-on-surface')}

				<div class="flex gap-4 py-4 {stil.flaeche}">
					<Icon name={stil.symbol} class="mt-0.5 {stil.farbe}" />
					<!-- Schmal steht der Knopf unter dem Text, sonst bliebe neben ihm keine Zeile lesbar. -->
					<div class="flex min-w-0 flex-1 flex-col items-start gap-2 sm:flex-row sm:gap-4">
						<div class="min-w-0 flex-1">
							<p class="{schrift} text-body-large-emphasized">{b.bereich}</p>
							<p class="mt-0.5 text-sm {schrift}">{b.befund}</p>
							{#if b.ignoriert_seit}
								<p class="mt-1 text-sm text-on-surface-variant">
									Ignoriert seit {formatDatum(b.ignoriert_seit)}, löst keine Alarm-Mail aus
								</p>
							{:else}
								{#if b.folge}
									<p class="mt-1 text-sm text-on-surface-variant">{b.folge}</p>
								{/if}
								{#if b.abhilfe}
									<p class="mt-2 text-sm font-medium text-primary">{b.abhilfe}</p>
								{/if}
							{/if}
						</div>
						{#if darfIgnorieren && b.stufe !== 'ok'}
							{const tat = $derived(b.ignoriert_seit ? 'Nicht mehr ignorieren' : 'Ignorieren')}
							<Button
								variant="ghost"
								data-einmal
								class="shrink-0 max-sm:-ml-4"
								disabled={laedt}
								aria-label="{b.bereich}: {tat}"
								onclick={() => schalteIgnorieren(b)}
							>
								{tat}
							</Button>
						{/if}
					</div>
				</div>
			{/each}
		</div>
	{/if}
</div>
