<script>
	/**
	 * @component AnmeldeKarte — die Seite, auf der man sich anmeldet: Logo, zwei Felder, „Anmelden“.
	 * Personal und Schüler haben dieselbe; welche Zugangsdaten gelten, wann ein Feld fehlt und was nach
	 * dem Absenden geschieht, bestimmt die Seite, die sie einsetzt.
	 * @prop {string} untertitel - welche Zugangsdaten gelten
	 * @prop {string} name, passwort - was eingetragen ist (bind:)
	 * @prop {object} namensfeld - Kennung, Beschriftung, Art und Hinweis des ersten Felds (ui/Feld.svelte)
	 * @prop {string} passwortId
	 * @prop {boolean} passwortFehlt
	 * @prop {boolean} laeuft - die Anmeldung ist unterwegs
	 * @prop {string} fehler - warum sie nicht ging
	 * @prop {(e: SubmitEvent) => void} onsubmit
	 * @prop {() => void} onscan - ein Scan im Feld ist keine Eingabe
	 * @prop {import('svelte').Snippet} [davor] - was über der Karte steht
	 * @prop {import('svelte').Snippet} [children] - was unter dem Knopf steht
	 */
	import Button from '../ui/Button.svelte';
	import Feld from '../ui/Feld.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import logoUrl from '../../../assets/logo.png';
	import { scanSchutz } from '../../utils/scanErkennung.js';

	/** @type {{ untertitel: string, name: string, passwort: string, namensfeld: import('svelte').ComponentProps<typeof Feld>, passwortId: string, passwortFehlt: boolean, laeuft: boolean, fehler: string | null, onsubmit: (e: SubmitEvent) => void, onscan: () => void, davor?: import('svelte').Snippet, children?: import('svelte').Snippet }} */
	let {
		untertitel,
		name = $bindable(),
		passwort = $bindable(),
		namensfeld,
		passwortId,
		passwortFehlt,
		laeuft,
		fehler,
		onsubmit,
		onscan,
		davor,
		children
	} = $props();
</script>

<main class="min-h-screen flex flex-col items-center justify-center p-6 bg-surface">
	{@render davor?.()}
	<form
		{onsubmit}
		{@attach scanSchutz(onscan)}
		class="w-full max-w-md p-8 rounded-3xl bg-surface-container-lowest shadow-level1 flex flex-col items-center space-y-6 animate-fade-in no-print"
	>
		<img src={logoUrl} alt="Bibliosys" class="w-24 h-24 object-contain" />
		<div class="max-w-full text-center space-y-1.5 wrap-break-word">
			<h2 class="text-title-medium text-on-surface">Anmelden</h2>
			<p class="text-sm text-on-surface-variant">{untertitel}</p>
		</div>
		<!-- Die Beschriftung steht über dem Feld wie in jeder Maske: Ein Platzhalter verschwände beim
		     Tippen, und M3 verlangt „Label text should always be visible". -->
		<div class="w-full space-y-4">
			<Feld autocapitalize="none" spellcheck="false" bind:value={name} {...namensfeld} />
			<Feld
				id={passwortId}
				etikett="Passwort"
				type="password"
				autocomplete="current-password"
				bind:value={passwort}
				ungueltig={passwortFehlt}
				hint={passwortFehlt ? 'Bitte dein Passwort eintragen' : ''}
			/>
		</div>
		<Button type="submit" size="lg" disabled={laeuft} class="w-full sm:w-auto">
			{#if laeuft}
				<Ladekreis size="sm" farbe="aktuell" />
				Anmelden …
			{:else}
				Anmelden
			{/if}
		</Button>
		{#if fehler}
			<p role="alert" class="text-body-small-emphasized text-error animate-slide-up">
				{fehler}
			</p>
		{/if}
		{@render children?.()}
	</form>
</main>
