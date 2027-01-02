<script>
	import { escapeSchliesst } from './escapeSchliesst.js';
	import { fokusFalle } from './fokusFalle.js';
	import { schleierSchliesst } from './schleierSchliesst.js';
	import { scanSchutz } from '../../utils/scanSchutz.js';
	import Icon from './Icon.svelte';
	/**
	 * Dialog — generic overlay container that accepts snippet render-props.
	 *
	 * Usage:
	 *   <Dialog open={showModal} onclose={() => showModal = false} size="md">
	 *     {#snippet header()}<h3>Titel</h3>{/snippet}
	 *     {#snippet children()}<p>Inhalt</p>{/snippet}
	 *   </Dialog>
	 *
	 * Props:
	 *   open     — controls visibility
	 *   onclose  — der Weg hinaus: Escape, das Kreuz und, solange nichts eingetragen ist, ein
	 *              Klick neben das Fenster (schleierSchliesst.js)
	 *   kreuz    — nur für ein Fenster ohne „Abbrechen“ oder „Schließen“ (Kamera, Meldungsliste):
	 *              Googles einfacher Dialog hat kein Kreuz, er schließt mit seinem Textknopf.
	 *   size     — "sm" | "md" | "lg" | "xl" | "2xl" | "3xl" | "4xl" | "voll" (default: "md")
	 *   onscan   — nur wo der Scan die Eingabe ist (Barcode ändern, neue Auflage): bekommt die Nummer.
	 *              Sonst nimmt ihn allein ein Feld mit `data-nimmt-scan` an (utils/scanSchutz.js).
	 *   header   — optional snippet: rendered inside the top bar (title area)
	 *   children — required snippet: the modal body content
	 *
	 *   ebene            — "basis" (z-50) | "darueber" (z-60) | "oberst" (z-100): die drei
	 *                      Stufen des Hauses. Ein Dialog, der aus der Schülerakte oder der
	 *                      Theke heraus öffnet, liegt über deren Overlay — sonst öffnete er
	 *                      unsichtbar dahinter.
	 *   beschriftung     — aria-label des Dialogs; beschriftetDurch — aria-labelledby
	 *                      (die id der Überschrift). Ohne Namen findet ihn weder ein
	 *                      Screenreader noch getByRole('dialog', { name }). Fehlen beide,
	 *                      benennt der header den Dialog.
	 *   size "voll"      — der M3 full-screen dialog: Vollbild auf dem Handy, 90 vh ab
	 *                      Tablet, ab lg 90 vw breit und nie niedriger als 850 px, soweit
	 *                      95 vh reichen (Klasse & Bücher zuweisen; Abweichung mit Grund in
	 *                      docs/sweeps.md, Dialogs).
	 */

	/** @type {{ open: boolean, onclose?: () => void, onscan?: (nummer: string) => void, size?: 'sm' | 'md' | 'lg' | 'xl' | '2xl' | '3xl' | '4xl' | 'voll', ebene?: 'basis' | 'darueber' | 'oberst', beschriftung?: string, beschriftetDurch?: string, kreuz?: boolean, header?: import('svelte').Snippet, children: import('svelte').Snippet }} */
	let {
		open,
		onclose,
		onscan,
		size = 'md',
		ebene = 'basis',
		beschriftung,
		beschriftetDurch,
		kreuz = false,
		header,
		children
	} = $props();

	// Wer den Titel nur als header übergibt, bekäme sonst einen Dialog ohne Namen: Der
	// Bildschirmleser sagte nur „Dialog", ausgerechnet bei „Endgültig löschen?".
	const kopfId = $props.id();
	const benanntDurch = $derived(beschriftetDurch ?? (header && !beschriftung ? kopfId : undefined));

	const voll = $derived(size === 'voll');
	const breitenKlasse = $derived(
		{
			sm: 'max-w-sm',
			md: 'max-w-md',
			lg: 'max-w-lg',
			xl: 'max-w-xl',
			'2xl': 'max-w-2xl',
			'3xl': 'max-w-3xl',
			'4xl': 'max-w-4xl',
			voll: 'rounded-none sm:rounded-3xl max-w-[100vw] lg:max-w-[90vw] h-dvh sm:h-[90vh] lg:h-212.5 lg:min-h-[90vh] max-h-dvh lg:max-h-[95vh]'
		}[size] ?? 'max-w-md'
	);
	const ebenenKlasse = $derived(
		{ basis: 'z-50', darueber: 'z-60', oberst: 'z-100' }[ebene] ?? 'z-50'
	);
</script>

{#if open}
	<!-- Die Dialog-Semantik sitzt am Fenster darunter, nicht am Hintergrund: Der Hintergrund
	     ist Dekoration (role="presentation"), das weiße Feld ist der Dialog. Der Schleier
	     trägt die Rolle scrim mit 32 % (M3, Elevation). -->
	<div
		class="fixed inset-0 bg-scrim/32 backdrop-blur-xs {ebenenKlasse} flex items-center justify-center {voll
			? 'p-0 sm:p-4'
			: 'p-4'} animate-fade-in"
		role="presentation"
		onmousedown={(e) => {
			// Der Schleier nimmt dem Dialog den Fokus nicht (M3: „Dialogs retain focus until dismissed“);
			// sonst stünde er nach einem Doppelklick auf der Seite dahinter, außerhalb der Fokusfalle.
			if (e.target === e.currentTarget) e.preventDefault();
		}}
		{@attach schleierSchliesst(() => onclose?.())}
	>
		<!-- Kein Rahmen: M3 gibt dem Dialog `container-elevation: level3` und weder
		     outline-width noch outline-color (material-web v0.192). Die Erhebung ist die
		     Abgrenzung. Die Fläche bleibt weiß wie die Arbeitsfläche. -->
		<div
			class="bg-surface-container-lowest w-full {breitenKlasse} {voll
				? ''
				: 'rounded-3xl flex flex-col max-h-full'} shadow-level3 overflow-hidden"
			role="dialog"
			aria-modal="true"
			aria-label={beschriftung}
			aria-labelledby={benanntDurch}
			tabindex="-1"
			{@attach escapeSchliesst(() => onclose?.())}
			{@attach fokusFalle}
			{@attach scanSchutz(onscan)}
		>
			{#if header}
				<!-- Ohne Linie und eigene Fläche: Der einfache Dialog von Material 3 hat keine
				     Kopfzeile, der Titel steht auf der Fläche des Dialogs. -mb-2 ergibt mit den
				     24 px Innenabstand des Inhalts die 16 px zwischen Titel und Text (Specs:
				     „Padding between title and body 16dp"). Sie trägt die Fläche des Dialogs und liegt
				     eine Ebene höher: Rollt der Inhalt, läuft er unter dem Titel hindurch. -->
				<div
					class="relative z-10 px-6 pt-6 -mb-2 flex shrink-0 items-center justify-between gap-4 bg-surface-container-lowest"
				>
					<!-- display: contents: Die Hülle trägt nur die id, die Kopfzeile bleibt, wie sie war. -->
					<div id={kopfId} class="contents">{@render header()}</div>
					{#if kreuz}
						<button
							onclick={() => onclose?.()}
							class="icon-btn text-on-surface-variant"
							aria-label="Schließen"
							data-tip="Schließen"
						>
							<Icon name="close" />
						</button>
					{/if}
				</div>
			{/if}
			{#if voll}
				{@render children()}
			{:else}
				<!-- Höher als das Fenster rollt der Inhalt, und der Titel bleibt stehen (M3, Dialogs,
				     Scrolling: „the dialog title is pinned at the top“). Ohne das lagen Titel und
				     Knöpfe außerhalb des Fensters und waren nicht zu erreichen. -->
				<div class="min-h-0 overflow-y-auto">{@render children()}</div>
			{/if}
		</div>
	</div>
{/if}
