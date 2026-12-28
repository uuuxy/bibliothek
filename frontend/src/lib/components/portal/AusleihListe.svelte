<script>
	/**
	 * @component AusleihListe
	 * Was auf eine Person ausgeliehen ist, nur zum Lesen: „Deine Ausleihen“ im Portal des Kollegiums
	 * und im Schülerkonto des Katalogs. Gleiche Titel vom selben Tag stehen in einer Zeile, ein
	 * Klassensatz wären sonst 28 gleiche.
	 *
	 * @typedef {{ ausleihe_id: string, titel: string, isbn?: string, cover_url?: string,
	 *   ist_geraet: boolean, ausgeliehen_am?: string, rueckgabe_frist?: string }} Ausleihe
	 * @prop {Ausleihe[]} ausleihen
	 * @prop {boolean} [mitFrist] - nennt den Tag der Rückgabe statt des Tags der Ausleihe; ohne, weil
	 *   Ausleihen an das Kollegium keine Frist haben
	 */
	import { formatDatum } from '../../utils/format.js';
	import { istUeberfaellig } from '../../utils/ueberfaellig.js';
	import BuchZeile from '../ui/BuchZeile.svelte';

	/** @type {{ ausleihen: Ausleihe[], mitFrist?: boolean }} */
	let { ausleihen, mitFrist = false } = $props();

	/** @param {Ausleihe} a */
	const angabeZu = (a) =>
		mitFrist
			? `Zurück bis ${formatDatum(a.rueckgabe_frist)}`
			: `seit ${formatDatum(a.ausgeliehen_am)}`;

	const zeilen = $derived.by(() => {
		/** @type {{ ausleihe: Ausleihe, angabe: string, anzahl: number }[]} */
		const liste = [];
		for (const ausleihe of ausleihen) {
			const angabe = angabeZu(ausleihe);
			const gleiche = liste.find(
				(z) =>
					z.angabe === angabe &&
					z.ausleihe.titel === ausleihe.titel &&
					z.ausleihe.isbn === ausleihe.isbn &&
					z.ausleihe.ist_geraet === ausleihe.ist_geraet
			);
			if (gleiche) gleiche.anzahl++;
			else liste.push({ ausleihe, angabe, anzahl: 1 });
		}
		return liste;
	});

	/** @param {Ausleihe} a */
	const istZuSpaet = (a) =>
		mitFrist && istUeberfaellig({ rueckgabe_frist: a.rueckgabe_frist ?? '' });
</script>

<ul class="w-full max-w-3xl divide-y divide-outline-variant">
	{#each zeilen as { ausleihe, angabe, anzahl } (ausleihe.ausleihe_id)}
		<BuchZeile
			titel={ausleihe.titel}
			coverUrl={ausleihe.cover_url}
			isbn={ausleihe.isbn}
			symbol={ausleihe.ist_geraet ? 'devices' : ''}
			neben={anzahl > 1 ? `${anzahl} Stück · ${angabe}` : angabe}
			chip={istZuSpaet(ausleihe) ? { text: 'Überfällig', ton: 'fehler' } : undefined}
		/>
	{/each}
</ul>
