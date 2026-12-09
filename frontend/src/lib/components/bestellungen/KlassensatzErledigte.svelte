<script>
	/**
	 * @component KlassensatzErledigte
	 * Die zuletzt bereitgestellten Klassensätze samt Antwort der Bibliothek, der Rückweg der
	 * Abschluss-Notiz für die Theke: Stünde die Notiz („24 von 30, Rest bei der 8a") nur in
	 * der Bereit-Mail, könnte niemand nachschlagen, was zugesagt war, sobald die Mail
	 * scheitert oder die Adresse fehlt (Reservierung ohne Konto). Zugeklappt wie „Erledigt“ in
	 * Google Tasks: Offen zu sehen ist nur, was zu tun ist; nachgeschlagen wird mit einem Klick.
	 *
	 * @typedef {{ id: string, titel_name: string, isbn?: string, cover_url?: string,
	 *   klasse: string, anzahl: number, angefordert_von?: string, erledigt_notiz?: string,
	 *   erledigt_am?: string }} Erledigte
	 */
	import BuchZeile from '../ui/BuchZeile.svelte';
	import Icon from '../ui/Icon.svelte';

	/** @type {{ erledigte: Erledigte[] }} */
	let { erledigte } = $props();

	// Die Liste kommt mit dem zuletzt Bereitgestellten zuerst — hier nur die jüngsten
	// zehn: Die Theke schlägt nach, sie archiviert nicht.
	const juengste = $derived(erledigte.slice(0, 10));
	let offen = $state(false);
</script>

{#if juengste.length > 0}
	<section>
		<!-- Überschrift mit Knopf darin: Der Bildschirmleser findet den Abschnitt unter den
		     Überschriften und hört, ob er auf- oder zugeklappt ist. -->
		<h3 class="text-title-medium text-on-surface">
			<button
				type="button"
				class="-ml-1 inline-flex h-9 cursor-pointer items-center gap-1 rounded-full pr-3 pl-1"
				aria-expanded={offen}
				aria-controls="klassensatz-bereitgestellt"
				onclick={() => (offen = !offen)}
			>
				{#if offen}
					<Icon name="expand_more" />
				{:else}
					<Icon name="chevron_right" />
				{/if}
				Zuletzt bereitgestellt: {juengste.length}
			</button>
		</h3>
		{#if offen}
			<ul id="klassensatz-bereitgestellt" class="divide-y divide-outline-variant">
				{#each juengste as r (r.id)}
					<BuchZeile
						titel={r.titel_name}
						coverUrl={r.cover_url}
						isbn={r.isbn}
						klasse={r.klasse}
						neben={[
							r.angefordert_von,
							r.erledigt_am,
							r.erledigt_notiz && `Notiz: „${r.erledigt_notiz}“`
						]
							.filter(Boolean)
							.join(' · ')}
						anzahl={r.anzahl}
					/>
				{/each}
			</ul>
		{/if}
	</section>
{/if}
