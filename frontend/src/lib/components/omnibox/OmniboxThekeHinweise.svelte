<script>
	/**
	 * @component OmniboxThekeHinweise
	 * Die Hinweis-Banner unter dem Scanfeld der Theke, über dem Konto des geladenen Lesers. Ohne
	 * Leser, in der Schnellrückgabe, steht dort nur der Hinweis am zuletzt gescannten Buch.
	 *
	 * 1. Nicht ausgeliehen (utils/nichtAusgeliehen.js): Das gescannte Buch war auf jemand anderen
	 *    verbucht oder abgeschrieben. Ausgeliehen wird erst mit dem nächsten Scan.
	 * 2. Abholfach: Schüler scannen nicht selbst, der Hinweis sagt der Mitarbeiterin, dass
	 *    für den gerade gescannten Schüler ein vorgemerktes Buch im Abholfach liegt. Ohne
	 *    ihn stünde der Schüler an der Theke, während sein Buch im Fach auf den Ablauf der
	 *    Abholfrist wartet (repository.BestimmeAbholfrist).
	 * 3. Hinweise zu ausgegebenen Schulbüchern (utils/ausgabeHinweise.js): Das Kind hat das
	 *    Buch schon, sonst hat es niemand in der Klasse, oder es ist eine andere Auflage als
	 *    in der Klasse (andere Auflagen heißen andere Seitenzahlen). Je Hinweis eine Zeile wie
	 *    bei der Fremdrückgabe, kein Dialog: Die Ausleihe ist gebucht, wer will, scannt das
	 *    Buch erneut und nimmt es so zurück. Die Zeilen stehen, bis ein anderer Leser kommt;
	 *    eine Snackbar ginge nicht, M3: „Only one snackbar may be displayed at a time", und sie
	 *    verschwindet von selbst.
	 * 4. Reserviertes Exemplar (dieselbe Liste): Das Kind nahm ein anderes als das bereitgelegte.
	 *    Die Meldung unten sagt es auch, aber dort ist es nach Sekunden weg, und zu tun ist es
	 *    weiter; M3: „Snackbars communicate messages that […] don’t require user action“.
	 * 5. Hinweis am Exemplar (dieselbe Liste): „1 CD hinten im Buch“, bei Ausleihe und Rückgabe.
	 * 6. Bemerkung zum Leser aus seiner Akte, solange sie dasteht.
	 */
	import { onMount } from 'svelte';
	import Icon from '../ui/Icon.svelte';
	import { omniboxStore } from '../../stores/omnibox.svelte.js';
	import { authStore } from '../../stores/authStore.svelte.js';
	import { apiFetch } from '../../apiFetch.js';
	import { hatRecht } from '../../menue.js';
	import { formatDatum } from '../../utils/format.js';
	import { ladeAkteBeiAenderung } from '../leserakte/leserakteLive.js';

	/** @type {Record<string, import('../ui/iconNamen.js').IconName>} */
	const SYMBOL = { auflagen: 'library_books', hinweis: 'info', bemerkung: 'info' };

	/** @type {{ bemerkung?: string }} */
	let { bemerkung = '' } = $props();

	const leser = $derived(omniboxStore.aktiverLeser);
	const hinweise = $derived([
		...omniboxStore.ausgabeHinweise,
		...(bemerkung ? [{ exemplar: '', art: 'bemerkung', text: `Bemerkung: ${bemerkung}` }] : [])
	]);

	// Löscht ein anderer Platz eine Vormerkung des Lesers, meldet der Server das über die
	// Live-Leitung; der Hinweis nennt dann nur noch, was laut Warteliste bereitliegt. Hinzu kommt
	// nichts: Was er beim Scan nennt, wählt der Server enger aus (LadeAbholbereiteTitel).
	// Auf einer anderen Seite hört er nicht mit und fragt deshalb, sobald er wieder dasteht.
	onMount(() => {
		if (omniboxStore.abholbereit.length > 0) void gleicheAbholfachAb();
		return ladeAkteBeiAenderung(
			() => (omniboxStore.abholbereit.length > 0 ? omniboxStore.aktiverLeser?.id : undefined),
			gleicheAbholfachAb
		);
	});

	async function gleicheAbholfachAb() {
		const id = omniboxStore.aktiverLeser?.id;
		if (!id || !hatRecht(authStore.currentUser, 'manage_vormerkungen')) return true;
		try {
			const res = await apiFetch(`/api/vormerkungen?schueler_id=${id}`);
			if (!res.ok) return false;
			/** @type {{ titel: string, status: string }[]} */
			const liste = await res.json();
			const bereit = new Set(liste.filter((v) => v.status === 'abholbereit').map((v) => v.titel));
			if (omniboxStore.aktiverLeser?.id !== id) return true;
			for (const v of omniboxStore.abholbereit)
				if (!bereit.has(v.titel)) omniboxStore.nimmAusDemAbholfach(v.titel);
			return true;
		} catch {
			return false;
		}
	}
</script>

{#if leser && omniboxStore.nichtAusgeliehen}
	<!-- Eine Betonung, nicht vier: Der entscheidende Teil ist, auf wen NICHT
	     gebucht wurde. Wenn jedes zweite Wort fett ist, betont keines mehr. -->
	<div
		class="bg-warning-container text-on-warning-container no-print mb-2 flex w-full max-w-xl items-center space-x-2 rounded-lg p-3 text-xs"
	>
		<Icon name="warning" />
		<span>
			{omniboxStore.nichtAusgeliehen.anlass} und
			<strong class="font-medium">nicht auf {leser.vorname} gebucht</strong>.
			{omniboxStore.nichtAusgeliehen.danach}.
		</span>
	</div>
{/if}

{#each hinweise as hinweis (hinweis.exemplar + hinweis.art)}
	<div
		class="bg-warning-container text-on-warning-container no-print mb-2 flex w-full max-w-xl items-center space-x-2 rounded-lg p-3 text-xs"
		role="status"
	>
		<Icon name={SYMBOL[hinweis.art] ?? 'warning'} />
		<span class="min-w-0 wrap-break-word whitespace-pre-line">{hinweis.text}</span>
	</div>
{/each}

{#if leser && omniboxStore.abholbereit.length > 0}
	<div
		class="bg-primary-container text-on-primary-container no-print mb-2 flex w-full max-w-xl items-center space-x-2 rounded-lg p-3 text-xs"
	>
		<Icon name="inventory_2" />
		<span>
			Für {leser.vorname} liegt im Abholfach bereit, bitte direkt mitgeben:
			{#each omniboxStore.abholbereit as v, i (i)}
				{i > 0 ? ' · ' : ''}<strong class="font-medium">„{v.titel}“</strong>{v.bereitgestellt_bis
					? ` bis ${formatDatum(v.bereitgestellt_bis)}`
					: ''}
			{/each}
		</span>
	</div>
{/if}
