<!-- @component SignaturWahl — das Feld „Signatur“ am Buch und bei der Bestellung. Vorgeschlagen
     werden die Signaturen aus dem Bestand mit ihrem Namen, daneben zwei Cover; gewählt kommt das
     Kürzel des Buchs dazu. Eine Signatur, die es noch nicht gibt, legt die letzte Zeile der Liste
     an, wer edit_books hat, wie Google Notizen ein neues Label („enter a name and click Create“). -->
<script>
	import { onMount } from 'svelte';
	import VorschlagFeld from '../ui/VorschlagFeld.svelte';
	import SignaturCoverVorschau from './SignaturCoverVorschau.svelte';
	import SignaturDialog from './SignaturDialog.svelte';
	import { authStore } from '../../stores/authStore.svelte.js';
	import { hatRecht } from '../../menue.js';
	import {
		ladeSignaturen,
		neueRegaladresse,
		signaturMitKuerzel,
		signaturVorschlaege
	} from '../../utils/signaturen.js';

	/**
	 * autor und titel bilden das Kürzel des Buchs, ohne beide gilt das Feld für verschiedene Bücher;
	 * vorhandene gibt die geladene Liste nach außen.
	 * Alles Weitere (etikett, hint, placeholder, required …) geht an das Feld.
	 * @type {{
	 *   value?: string | null,
	 *   autor?: string,
	 *   titel?: string,
	 *   vorhandene?: import('../../utils/signaturen.js').Signatur[]
	 * } & Omit<import('svelte').ComponentProps<typeof VorschlagFeld>, 'value' | 'vorschlaege' | 'neu' | 'vorschau' | 'onwaehlen'>}
	 */
	let {
		value = $bindable(),
		autor = '',
		titel = '',
		vorhandene = $bindable([]),
		...rest
	} = $props();

	/** Das Kürzel, mit dem der Dialog öffnet; null = zu. @type {string | null} */
	let anzulegen = $state(null);
	const darfAnlegen = $derived(hatRecht(authStore.currentUser, 'edit_books'));
	const unbekannt = $derived(darfAnlegen ? neueRegaladresse(value, vorhandene) : '');
	const neu = $derived(
		unbekannt
			? { text: `„${unbekannt}“ als neue Signatur anlegen`, tat: () => (anzulegen = unbekannt) }
			: undefined
	);

	let lebt = true;
	async function lade() {
		const liste = await ladeSignaturen();
		if (lebt) vorhandene = liste;
	}
	onMount(() => {
		lade();
		return () => (lebt = false);
	});
</script>

<VorschlagFeld
	bind:value
	vorschlaege={signaturVorschlaege(vorhandene)}
	{neu}
	onwaehlen={(wert) => (value = signaturMitKuerzel(wert, autor, titel))}
	{...rest}
>
	{#snippet vorschau(/** @type {string} */ wert)}
		<SignaturCoverVorschau signatur={wert} />
	{/snippet}
</VorschlagFeld>

<!-- In einer Hülle ohne eigenen Kasten: Ein Abstand zwischen Geschwistern (space-y) verschöbe
     sonst den Schleier des Dialogs. -->
<div class="contents">
	<SignaturDialog
		auftrag={anzulegen === null
			? null
			: { art: 'anlegen', kuerzel: anzulegen, buch: autor || titel ? { autor, titel } : undefined }}
		onclose={() => (anzulegen = null)}
		onfertig={(signatur, offen) => {
			// Nach „Abbrechen“ bleibt das Feld, wie es ist; die neue Signatur steht dann zur Wahl.
			if (offen) {
				value = signaturMitKuerzel(signatur, autor, titel);
				anzulegen = null;
			}
			lade();
		}}
	/>
</div>
