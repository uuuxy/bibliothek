<script>
	/**
	 * @component PortalTrefferkarte
	 * Ein Suchtreffer im Kollegiums-Portal: Cover, Titelangaben, Verfügbarkeit, die
	 * Warteschlange und zwei Aktionen — „Klassensatz reservieren" und „Problem melden". Je
	 * Karte ist höchstens eines der beiden Formulare offen; ihr Zustand gehört dem Aufrufer.
	 *
	 * @prop {any} treffer
	 * @prop {any} formular - Reservierung dieses Titels (klassensatzReservierung.svelte.js).
	 * @prop {import('./problemMeldung.svelte.js').MeldeFormular} meldung - Meldung zu diesem Titel.
	 * @prop {{ klasse: string, anzahl: number, erstellt_am: string }[]} warteschlange
	 * @prop {() => void} ontoggle
	 * @prop {() => void} onsenden
	 * @prop {() => void} onmelden - öffnet oder schließt „Problem melden".
	 * @prop {() => Promise<boolean>} onmeldungsenden - true, wenn die Meldung angenommen ist.
	 * @prop {() => void} onmeldungabbrechen
	 */
	import { onDestroy, tick } from 'svelte';
	import Button from '../ui/Button.svelte';
	import KlassensatzFormular from './KlassensatzFormular.svelte';
	import ProblemFormular from './ProblemFormular.svelte';
	import BuchCover from '../ui/BuchCover.svelte';
	import { bestandSatz, zulaufSatz } from '../../utils/format.js';
	import { freiNachSchlange, summeDerSchlange } from '../../utils/klassensatzSchlange.js';

	/** @type {{ treffer: any, formular: any, meldung: import('./problemMeldung.svelte.js').MeldeFormular, warteschlange: { klasse: string, anzahl: number, erstellt_am: string }[], ontoggle: () => void, onsenden: () => void, onmelden: () => void, onmeldungsenden: () => Promise<boolean>, onmeldungabbrechen: () => void }} */
	let {
		treffer,
		formular,
		meldung,
		warteschlange,
		ontoggle,
		onsenden,
		onmelden,
		onmeldungsenden,
		onmeldungabbrechen
	} = $props();

	/** @type {HTMLButtonElement | undefined} */
	let meldeKnopf = $state();

	// Schließt das Formular, geht der Fokus zurück auf den Knopf, der es geöffnet hat.
	async function schliesseMeldung() {
		onmeldungabbrechen();
		await tick();
		meldeKnopf?.focus();
	}
	async function sendeMeldung() {
		if (!(await onmeldungsenden())) return;
		await tick();
		meldeKnopf?.focus();
	}

	// Verschwindet der Treffer beim Weitersuchen, schließt seine Meldung, die Eingabe bleibt:
	// Offen zöge sie den Fokus aus dem Suchfeld, sobald der Treffer wiederkommt.
	onDestroy(() => onmeldungabbrechen());

	// Reservieren bucht nichts — das Abzeichen „60 von 60 verfügbar" sinkt erst, wenn die
	// Bibliothek den Satz ausleiht. Die Vormerkungen werden hier abgezogen: eine Zahl, die
	// sagt, ob es jetzt reicht, statt „40 reserviert für 8a" daneben zum Selbstrechnen.
	// Dieselbe Rechnung wie in der Liste der Bücherei (utils/klassensatzSchlange.js).
	const vorgemerkt = $derived(summeDerSchlange(warteschlange));
	const rechnerischFrei = $derived(freiNachSchlange(treffer.verfuegbar, warteschlange));
	const reichtNicht = $derived(
		rechnerischFrei != null && vorgemerkt > 0 && Number(formular.anzahl) > rechnerischFrei
	);

	// Steht nichts im Regal, aber etwas ist bestellt, sagt das Abzeichen „30 bestellt" wie
	// im Medienkatalog. „nicht verfügbar (0 im Bestand)" läse sich wie ein Titel, den es
	// nicht gibt — reservieren lässt er sich aber schon.
	const nurBestellt = $derived(treffer.gesamt === 0 && treffer.im_zulauf > 0);

	// Steht etwas im Regal und ist Weiteres bestellt, nennt ein zweites Abzeichen den Zulauf:
	// Die Obergrenze der Reservierung zählt ihn mit.
	const zulaufDazu = $derived(treffer.gesamt > 0 && treffer.im_zulauf > 0);
</script>

<div class="w-full">
	<!-- Mit Umbruch: Reicht die Breite nicht für Titel und Aktionen nebeneinander, rücken die
	     Aktionen unter den Text, statt den Titel auf null zu drücken. -->
	<div class="flex flex-wrap gap-4 p-4">
		<BuchCover
			coverUrl={treffer.cover_url}
			isbn={treffer.isbn}
			titel={treffer.titel || treffer.title}
			groesse="gross"
			nurGespeichert
			dekorativ
		/>

		<div class="min-w-0 flex-1 basis-48">
			<h3 class="truncate text-title-medium leading-tight text-on-surface">
				{treffer.titel || treffer.title || 'Unbekannter Titel'}
			</h3>
			<p class="mt-0.5 text-xs text-on-surface-variant">{treffer.autor ?? treffer.author ?? ''}</p>
			{#if treffer.isbn}
				<p class="mt-1 text-label-small text-outline">ISBN {treffer.isbn}</p>
			{/if}

			<!-- Für einen Klassensatz zählt beides: wie viele gerade frei sind UND wie viele
			     es überhaupt gibt. „3 verfügbar" allein sagt einer Lehrkraft nicht, ob der
			     Titel für 28 Schüler je reichen kann. -->
			{#if treffer.verfuegbar != null}
				<p class="mt-1.5 text-xs">
					<span
						class="inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-label-small {nurBestellt
							? 'bg-surface-container-high text-on-surface-variant'
							: treffer.verfuegbar > 0
								? 'bg-secondary-container text-on-secondary-container'
								: 'bg-error-container text-on-error-container'}"
					>
						{#if nurBestellt}
							{bestandSatz(treffer.gesamt, treffer.verfuegbar, treffer.im_zulauf)}
						{:else if treffer.verfuegbar > 0}
							{treffer.verfuegbar} von {treffer.gesamt} verfügbar
						{:else}
							nicht verfügbar, {treffer.gesamt} im Bestand
						{/if}
					</span>
					{#if zulaufDazu}
						<span
							class="ml-1 inline-flex items-center gap-1 rounded-full bg-surface-container-high px-2 py-0.5 text-label-small text-on-surface-variant"
						>
							{zulaufSatz(treffer.im_zulauf)}
						</span>
					{/if}
					{#if vorgemerkt > 0 && rechnerischFrei != null}
						<span
							class="ml-1 inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-label-small {rechnerischFrei >
							0
								? 'bg-surface-container-high text-on-surface-variant'
								: 'bg-error-container text-on-error-container'}"
						>
							{vorgemerkt} vorgemerkt · {rechnerischFrei} rechnerisch frei
						</span>
					{/if}
				</p>
			{/if}

			<!-- Die Warteschlange VOR dem Klick: Reservieren sperrt nichts — wer denselben
			     Titel will, stellt sich an. Ohne diese Zeile erführe die Lehrkraft erst aus
			     der Bestätigung, dass die 8a vor ihr dran ist. -->
			{#each warteschlange as o, _i (_i)}
				<p class="mt-1 text-xs">
					<span
						class="inline-flex items-center gap-1 rounded-full bg-surface-container-high px-2 py-0.5 text-label-small text-on-surface-variant"
					>
						{o.anzahl} reserviert für {o.klasse} seit {o.erstellt_am}
					</span>
				</p>
			{/each}
		</div>

		<!-- Zwei Aktionen in zwei Gewichten: die häufige tonal, die seltene als Textknopf; der
		     gefüllte Knopf bleibt dem Absenden im Formular, „Abbrechen“ steht umrandet. Die
		     Bestätigung ersetzt den Knopf nicht: Wer den Titel für die 8a reserviert hat, braucht
		     ihn direkt danach für die 8b. -->
		<div class="ml-auto flex max-w-full shrink-0 flex-col items-end gap-2">
			<div class="flex flex-wrap items-center justify-end gap-1">
				<Button variant={formular.open ? 'secondary' : 'tonal'} size="sm" onclick={ontoggle}>
					{#if formular.open}
						Abbrechen
					{:else if formular.success}
						Weitere Klasse reservieren
					{:else}
						Klassensatz reservieren
					{/if}
				</Button>
				<Button
					variant="ghost"
					size="sm"
					bind:element={meldeKnopf}
					aria-expanded={meldung.open}
					aria-label="Problem melden zu {treffer.titel || treffer.title || 'Unbekannter Titel'}"
					onclick={onmelden}
				>
					Problem melden
				</Button>
			</div>
			{#if formular.success}
				<!-- Der ganze Satz steht da, nicht nur in einer Sprechblase: Wann der Satz an der Reihe
				     ist, braucht auch, wer am Tablet ohne Maus reserviert (M3 Tooltips: „Don't hide
				     critical information within tooltips“). -->
				<span class="text-right text-xs font-medium text-primary">✓ {formular.success}</span>
			{/if}
		</div>
	</div>

	{#if formular.open}
		<div class="border-t border-outline-variant bg-surface-container-low px-4 py-4">
			<KlassensatzFormular {formular} {reichtNicht} {rechnerischFrei} {warteschlange} {onsenden} />
		</div>
	{:else if meldung.open}
		<div class="border-t border-outline-variant bg-surface-container-low px-4 py-4">
			<ProblemFormular formular={meldung} onsenden={sendeMeldung} onabbrechen={schliesseMeldung} />
		</div>
	{/if}
</div>
