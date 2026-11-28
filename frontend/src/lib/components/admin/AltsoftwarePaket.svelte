<!--
  @component AltsoftwarePaket
  Die Übernahme aus Altsoftware: die eine verschlüsselte Datei mit Büchern, Lesern, Fotos und Ausleihen.
  Erst der Probelauf, der nichts schreibt und zeigt, was ankäme, dann die Übernahme derselben Datei.
  Zustand und Nachfragen in altsoftwarePaket.svelte.js, Texte in altsoftwarePaketText.js. Ob der Bereich
  steht, entscheidet die Seite (Datenverwaltung).
-->
<script>
	import { tick } from 'svelte';
	import { nimmDatei } from '../../utils/dateiwahl.js';
	import { meldeFormular } from '../../stores/verlassenSchutz.svelte.js';
	import Button from '../ui/Button.svelte';
	import Feld from '../ui/Feld.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import { PROTOKOLL_ADRESSE } from './altsoftwarePaket.svelte.js';
	import { ergebnisTitel, ergebnisZeilen, laufText } from './altsoftwarePaketText.js';

	/** @type {{ paket: import('./altsoftwarePaket.svelte.js').AltsoftwarePaket }} */
	let { paket } = $props();

	let datei = $state(/** @type {File | null} */ (null));
	let dateiFeld = $state(/** @type {HTMLInputElement | undefined} */ (undefined));
	let passwortFeld = $state(/** @type {HTMLInputElement | undefined} */ (undefined));
	let passwort = $state('');
	let verlangt = $state(false);

	const passwortFehlt = $derived(verlangt && passwort === '');
	const ergebnis = $derived(paket.laeuft ? null : (paket.stand?.ergebnis ?? null));
	const uebernehmbar = $derived(!!datei && paket.geprueft === datei);
	meldeFormular(() => passwort !== '');

	/** @param {Event} e */
	function beiDateiwahl(e) {
		const neu = nimmDatei(e);
		if (!neu) return;
		datei = neu;
		// Die Meldung galt der vorigen Datei.
		paket.fehler = '';
	}

	/** @param {boolean} probelauf */
	async function starte(probelauf) {
		if (!datei) return;
		verlangt = true;
		if (passwort === '') {
			await tick();
			passwortFeld?.focus();
			return;
		}
		await paket.starte(datei, passwort, probelauf);
		if (!probelauf && !paket.fehler) passwort = '';
		verlangt = false;
	}
</script>

<div>
	<h4 class="mb-1 text-title-small text-on-surface">Übernahme aus Altsoftware</h4>
	<p class="mb-4 text-sm text-on-surface-variant">
		Spielt die Paketdatei mit Büchern, Lesern, Fotos und Ausleihen ein. Der Probelauf schreibt
		nichts und zeigt, was ankäme. Die Übernahme läuft einmal, in ein Programm ohne Bücher und
		Schüler.
	</p>

	<div class="flex max-w-maske flex-col gap-4">
		<div>
			<input
				bind:this={dateiFeld}
				type="file"
				accept=".altsoftware"
				onchange={beiDateiwahl}
				disabled={paket.laeuft}
				class="hidden"
				data-testid="altsoftwarepaket-datei"
			/>
			<Button variant="secondary" onclick={() => dateiFeld?.click()} disabled={paket.laeuft}>
				{datei ? datei.name : 'Paketdatei auswählen …'}
			</Button>
		</div>

		<Feld
			bind:value={passwort}
			bind:element={passwortFeld}
			etikett="Passwort der Datei"
			type="password"
			autocomplete="off"
			aria-required="true"
			disabled={paket.laeuft}
			ungueltig={passwortFehlt}
			hint={passwortFehlt ? 'Bitte das Passwort eingeben, das zur Datei gehört' : ''}
		/>

		<div class="flex flex-wrap items-center gap-3">
			<Button
				size="lg"
				variant={uebernehmbar ? 'secondary' : 'primary'}
				onclick={() => starte(true)}
				disabled={paket.laeuft || !datei}
			>
				Probelauf starten
			</Button>
			{#if uebernehmbar}
				<Button size="lg" onclick={() => starte(false)} disabled={paket.laeuft}>
					Jetzt übernehmen
				</Button>
			{/if}
		</div>

		{#if paket.laeuft}
			<p role="status" class="flex items-center gap-3 text-sm text-on-surface-variant">
				<Ladekreis etikett="Übernahme aus Altsoftware läuft" />
				<span
					>{paket.sendet || !paket.stand
						? 'Die Datei wird hochgeladen'
						: laufText(paket.stand)}</span
				>
			</p>
		{:else if paket.fehler || ergebnis?.meldung}
			<div
				role="alert"
				class="rounded-xl border border-error bg-error-container px-4 py-3 text-sm text-on-error-container"
			>
				{paket.fehler || ergebnis?.meldung}
			</div>
		{:else if ergebnis}
			<div class="flex flex-col gap-3" role="status">
				<p class="text-body-medium-emphasized text-on-surface">{ergebnisTitel(ergebnis)}</p>
				<ul class="divide-y divide-outline-variant border-y border-outline-variant">
					{#each ergebnisZeilen(ergebnis) as zeile (zeile.titel)}
						<li class="py-3">
							<p class="text-base text-on-surface">{zeile.titel}</p>
							{#if zeile.zusatz}
								<p class="mt-0.5 text-sm text-on-surface-variant">{zeile.zusatz}</p>
							{/if}
						</li>
					{/each}
				</ul>
			</div>
		{/if}
		{#if !paket.laeuft && paket.stand?.ergebnis}
			<div>
				<Button variant="ghost" href={PROTOKOLL_ADRESSE} target="_blank" rel="noopener">
					Protokoll ansehen
				</Button>
			</div>
		{/if}
	</div>
</div>
