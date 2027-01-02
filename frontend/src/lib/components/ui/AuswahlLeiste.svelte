<!-- @component AuswahlLeiste — die Aktionen für markierte Zeilen einer Liste (Material 3
     „floating toolbar").

     M3 Selection: „To exit a selection mode, tap each selected item until they're unselected,
     or tap an action on the toolbar." M3 Toolbars: Die schwebende Form „is best used for
     contextual actions relevant to the body content". Maße nach material-components-android
     (FloatingToolbar.md): Fläche `surface-container` (Farbschema „standard"), Form „50 %
     rounded", Abstand 16 dp zum Rand; darüber Erhebung wie ein Menü (shadow-level2).

     Die Leiste liegt unten über dem Inhalt statt oben in der Werkzeugleiste: Wer markiert,
     scrollt dabei durch die Liste, und ein Knopf oben wäre nach der dritten Zeile aus dem Bild.
     `sticky`, nicht `fixed`, und als letztes Kind der Spalte, die die Liste trägt: M3
     „Floating toolbars shouldn't exceed the edge of the window or pane", die Leiste gehört
     mittig unter ihre Liste. `fixed` zentrierte sie über dem Fenster, also auch über der Navigation.

     Die Aktionen kommen als children und richten sich nach der Breite der Spalte (@container); das
     X hebt die Markierung auf. Was nicht in eine Zeile passt, steht darunter; im schmalen Fenster
     sind es drei, und die volle Rundung schnitte dort in den Text. Die Meldungen der Anwendung
     stehen über der Leiste, wenn sie unten ankommt (actions/meldungenWeichenAus.js). -->
<script>
	import Icon from './Icon.svelte';
	import Button from './Button.svelte';
	import { meldungenWeichenAus } from '../../actions/meldungenWeichenAus.js';

	/** @type {{
	 *   satz: string,
	 *   beschriftung: string,
	 *   onleeren: () => void,
	 *   children: import('svelte').Snippet
	 * }} */
	let { satz, beschriftung, onleeren, children } = $props();
</script>

<div
	class="no-print pointer-events-none @container sticky bottom-4 z-40 flex justify-center"
	role="region"
	aria-label={beschriftung}
>
	<div
		class="pointer-events-auto flex min-h-16 max-w-full flex-wrap items-center gap-x-6 gap-y-2 rounded-full max-sm:rounded-3xl bg-surface-container py-3 pr-3 pl-6 text-on-surface shadow-level2"
		{@attach meldungenWeichenAus()}
	>
		<span class="text-sm whitespace-nowrap" aria-live="polite">{satz}</span>
		<div class="flex flex-wrap items-center gap-2">
			{@render children()}
			<Button
				variant="symbol"
				size="sm"
				aria-label="Auswahl aufheben"
				data-tip="Auswahl aufheben"
				onclick={onleeren}
			>
				<Icon name="close" />
			</Button>
		</div>
	</div>
</div>
