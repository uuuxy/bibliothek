<!-- @component LmfPlanKopf — die Kopfzeile des Planers: Art des Plans, die Aktionen und
     zu einem gespeicherten Plan der eine Satz, ob das Kollegium ihn sieht (Entwurf oder
     veröffentlicht). Gespeichert wird ein Entwurf;
     „Veröffentlichen" (Migration 100) macht ihn für Portal und PDF des Kollegiums
     sichtbar und setzt beim Büchertausch die Fristen. Vorher nimmt die Schulleitung
     ihn ab, dafür das PDF. Die Aktionen erscheinen nur, wenn ein
     Stand geladen ist — „Plan speichern" auf einem gescheiterten Laden würde den echten
     Plan durch den Entwurf ersetzen (ui/LadeFehler.svelte).

     Die Leiste haftet beim Scrollen oben (M3 Top App Bar: die Aktionen der Seite
     bleiben erreichbar, während der Inhalt darunter durchläuft) — bei 60 Zeilen lag
     „Plan speichern" sonst zwei Bildschirmhöhen über der letzten Änderung. Der
     Scroll-Container ist <main> (App.svelte), deshalb genügt sticky top-0. -->
<script>
	import Icon from '../ui/Icon.svelte';
	import Button from '../ui/Button.svelte';
	import Segmente from '../ui/Segmente.svelte';
	import { ARTEN, datumKurz } from './lmfplanDienst.js';

	/** @type {{ art: string, stand: any, laedt: boolean, ladeFehler: boolean, speichert: boolean, neu: number, onart: (a: string) => void, onpdf: () => void, onverwerfen: () => void, onspeichern: () => void, onveroeffentlichen: () => void }} */
	let {
		art,
		stand,
		laedt,
		ladeFehler,
		speichert,
		neu,
		onart,
		onpdf,
		onverwerfen,
		onspeichern,
		onveroeffentlichen
	} = $props();

	const laufend = $derived(Boolean(stand?.plan) && !stand.vorbei);
	const veroeffentlicht = $derived(laufend && Boolean(stand.plan.veroeffentlicht_am));
</script>

<div class="@container sticky top-0 z-10 -mt-6 bg-surface-container-lowest pt-6 pb-3">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<Segmente
			etikett="Art des Plans"
			optionen={ARTEN.map((a) => ({ wert: a.wert, text: a.label, kurz: a.kurz }))}
			wert={art}
			onwahl={onart}
		/>
		<!-- Während des Ladens keine Aktionen: Sonst schickte „Plan verwerfen" das DELETE an die
		     neue Art, entschiede seine Sperre aber am alten Plan, und der Bestätigungsdialog
		     zeigte dessen Datum. -->
		{#if !ladeFehler && !laedt}
			<div class="flex flex-wrap items-center gap-2 max-sm:w-full">
				<!-- Im schmalen Fenster bleiben die Symbole: Der Kopf bleibt beim Rollen stehen, mit
				     jedem Wort nähme er dort eine Zeile mehr. -->
				<Button
					variant="secondary"
					class="@max-md:px-2"
					data-tip="Als PDF"
					onclick={onpdf}
					disabled={speichert}
				>
					<Icon name="download" />
					<span class="@max-md:sr-only">Als PDF</span>
				</Button>
				<Button
					variant="secondary"
					class="@max-md:px-2"
					data-tip="Plan verwerfen"
					onclick={onverwerfen}
					disabled={!stand?.plan || stand.vorbei || speichert}
				>
					<Icon name="delete" />
					<span class="@max-md:sr-only">Plan verwerfen</span>
				</Button>
				{#if laufend && !veroeffentlicht}
					<!-- Umrandet: In der Werkzeugzeile trägt allein „Plan speichern“ Gewicht (M3 Toolbars:
					     „Avoid emphasizing more than one action at a time“). -->
					<Button variant="secondary" onclick={onveroeffentlichen} disabled={speichert}>
						<Icon name="send" />
						Veröffentlichen
					</Button>
				{/if}
				<Button class="max-sm:ml-auto" onclick={onspeichern} disabled={speichert}>
					Plan speichern
				</Button>
			</div>
		{/if}
	</div>

	{#if !laedt && !ladeFehler && laufend}
		<!-- Nur dieser Satz zeigt, ob das Kollegium den Plan sieht; der Knopf „Veröffentlichen"
		     fehlt danach einfach. Beim Vorschlag steht keiner: Gespeichert ist nichts, und
		     wer Geändertes verlassen will, wird gefragt (verlassenSchutz). Klassen, die der
		     Planer beim Öffnen eingesetzt hat (lmfplanEinplanen.js), stehen erst nach „Plan
		     speichern" im gespeicherten Plan; das sagt der Zusatz. -->
		<p class="mt-3 max-w-3xl text-sm text-on-surface-variant" data-testid="lmf-plan-hinweis">
			{#if veroeffentlicht}
				Veröffentlicht am {datumKurz(stand.plan.veroeffentlicht_am.slice(0, 10))}
			{:else}
				Entwurf, noch nicht veröffentlicht
			{/if}
			{#if neu > 0}
				· {neu === 1 ? 'Eine Klasse' : `${neu} Klassen`} neu eingeplant, noch nicht gespeichert
			{/if}
		</p>
	{/if}
</div>
