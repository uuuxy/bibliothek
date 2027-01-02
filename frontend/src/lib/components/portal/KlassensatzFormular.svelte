<!-- @component KlassensatzFormular — Klasse, Anzahl und Notiz einer Klassensatz-Reservierung
     am Treffer. Der Zustand gehört dem Aufrufer (klassensatzReservierung.svelte.js). -->
<script>
	import Button from '../ui/Button.svelte';
	import { erzeugeDialogAnfrage } from '../ui/dialogAnfrage.svelte.js';
	import Feld from '../ui/Feld.svelte';
	import Pflichthinweis from '../ui/Pflichthinweis.svelte';

	/** @type {{ formular: any, reichtNicht: boolean, rechnerischFrei: number | null, warteschlange: { klasse: string }[], onsenden: () => Promise<void>, onabbrechen: () => void }} */
	let { formular, reichtNicht, rechnerischFrei, warteschlange, onsenden, onabbrechen } = $props();

	// „Abbrechen“, ein anderer Reiter oder eine neue Suche nimmt das Formular weg: Eine Absage, die
	// danach kommt, sähe hier niemand. Am offenen Formular steht sie schon.
	const anfrage = erzeugeDialogAnfrage(() => true);
	async function senden() {
		const lauf = anfrage.beginne();
		const gesendet = formular;
		await onsenden();
		if (gesendet.error) lauf.fehler(gesendet.error, () => {});
	}
</script>

<div class="flex flex-col gap-4">
	<p class="text-sm font-medium text-on-surface">Klassensatz-Reservierung</p>
	<Pflichthinweis />
	<div class="grid grid-cols-2 gap-4">
		<Feld
			bind:value={formular.klasse}
			etikett="Klasse oder Kurs"
			aria-required="true"
			type="text"
			placeholder="z. B. 8G3"
		/>
		<Feld type="number" bind:value={formular.anzahl} etikett="Anzahl" min={1} max={200} />
	</div>
	<Feld
		bind:value={formular.notiz}
		etikett="Notiz"
		mehrzeilig
		zeilen={2}
		placeholder="z. B. Benötigt ab 15. September …"
	/>
	<!-- Anstellen bleibt erlaubt — aber die Lehrkraft soll es VOR dem Absenden wissen,
	     nicht erst aus der Bestätigung. -->
	{#if reichtNicht}
		<p class="text-xs text-on-surface-variant" role="status">
			Reicht aktuell nicht: {rechnerischFrei} rechnerisch frei, du stellst dich hinter
			{warteschlange.map((o) => o.klasse).join(', ')} an
		</p>
	{/if}
	{#if formular.error}
		<p role="alert" class="text-xs text-error">{formular.error}</p>
	{/if}
	<div class="flex flex-wrap-reverse justify-end gap-2">
		<Button variant="secondary" onclick={onabbrechen}>Abbrechen</Button>
		<Button onclick={senden} disabled={formular.loading}>
			{formular.loading ? 'Wird gesendet …' : 'Anfrage senden'}
		</Button>
	</div>
</div>
