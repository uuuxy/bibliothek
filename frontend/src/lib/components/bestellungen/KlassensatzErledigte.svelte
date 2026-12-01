<script>
	/**
	 * @component KlassensatzErledigte
	 * Die zuletzt bereitgestellten Klassensätze samt Antwort der Bibliothek, der Rückweg der
	 * Abschluss-Notiz für die Theke: Stünde die Notiz („24 von 30, Rest bei der 8a") nur in
	 * der Bereit-Mail, könnte niemand nachschlagen, was zugesagt war, sobald die Mail
	 * scheitert oder die Adresse fehlt (Reservierung ohne Konto).
	 *
	 * @typedef {{ id: string, titel_name: string, isbn?: string, cover_url?: string,
	 *   klasse: string, anzahl: number, erledigt_notiz?: string, erledigt_am?: string }} Erledigte
	 */
	import BuchZeile from '../ui/BuchZeile.svelte';

	/** @type {{ erledigte: Erledigte[] }} */
	let { erledigte } = $props();

	// Die Liste kommt vom Server „Erledigte neueste zuerst" — hier nur die jüngsten
	// zehn: Die Theke schlägt nach, sie archiviert nicht.
	const juengste = $derived(erledigte.slice(0, 10));
</script>

{#if juengste.length > 0}
	<div>
		<h3 class="text-title-medium text-on-surface">Zuletzt bereitgestellt</h3>
		<ul class="divide-y divide-outline-variant">
			{#each juengste as r (r.id)}
				<BuchZeile
					titel={r.titel_name}
					coverUrl={r.cover_url}
					isbn={r.isbn}
					klasse={r.klasse}
					neben={[r.erledigt_am, r.erledigt_notiz && `Notiz: „${r.erledigt_notiz}"`]
						.filter(Boolean)
						.join(' · ')}
					anzahl={r.anzahl}
				/>
			{/each}
		</ul>
	</div>
{/if}
