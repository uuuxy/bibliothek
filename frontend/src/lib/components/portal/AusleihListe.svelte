<script>
	/**
	 * @component AusleihListe
	 * Was auf eine Person ausgeliehen ist: „Deine Ausleihen“ im Portal des Kollegiums und im
	 * Schülerkonto des Katalogs. Gleiche Titel vom selben Tag stehen in einer Zeile, ein Klassensatz
	 * wären sonst 28 gleiche; im Schülerkonto steht jedes Buch für sich, mit seinem Barcode.
	 *
	 * @typedef {{ ausleihe_id: string, barcode_id?: string, titel: string, isbn?: string,
	 *   cover_url?: string, ist_geraet: boolean, ausgeliehen_am?: string, rueckgabe_frist?: string,
	 *   gesucht_seit?: string, verlaengerbarkeit?: string, verlaengerungen?: number, noch_verlaengerbar?: number }} Ausleihe
	 * @prop {Ausleihe[]} ausleihen
	 * @prop {boolean} [mitFrist] - nennt den Barcode und den Tag der Rückgabe statt des Tags der
	 *   Ausleihe; ohne, weil Ausleihen an das Kollegium keine Frist haben und sich sonst kein
	 *   Klassensatz zusammenfassen ließe
	 * @prop {(a: Ausleihe) => void} [onverlaengern] - im Schülerkonto: Der Knopf steht, wo der Server das
	 *   Verlängern erlaubt, sonst der Grund
	 */
	import { formatDatum } from '../../utils/format.js';
	import { aufgedruckteNummer } from '../../utils/altsoftwareEtikett.js';
	import { istUeberfaellig } from '../../utils/ueberfaellig.js';
	import { verlaengertAusleihe } from '../../utils/ausleiheVerlaengern.js';
	import BuchZeile from '../ui/BuchZeile.svelte';
	import Button from '../ui/Button.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';

	/** @type {{ ausleihen: Ausleihe[], mitFrist?: boolean, onverlaengern?: (a: Ausleihe) => void }} */
	let { ausleihen, mitFrist = false, onverlaengern = undefined } = $props();

	/** Zu service.Verlaengerbarkeit; überfällig nennt schon der Chip. Geschützte Zeichen halten die
	 * Zahl am Handy bei ihrem Wort, auch beim Barcode.
	 * @type {Record<string, (a: Ausleihe) => string>} */
	const VERLAENGERN = {
		moeglich: (a) => `noch\u00a0${a.noch_verlaengerbar}\u2011mal\u00a0verlängerbar`,
		anderer_wartet: () => 'ein anderes Kind wartet darauf',
		hoechstzahl: (a) => `schon\u00a0${a.verlaengerungen}\u2011mal\u00a0verlängert`,
		schulbuch: () => 'Schulbuch',
		nur_theke: () => 'nur an der Theke verlängerbar',
		schuljahr_ende: () => 'länger geht es vor den Ferien nicht'
	};
	/** @param {Ausleihe} a */
	const laesstSichVerlaengern = (a) => !!onverlaengern && a.verlaengerbarkeit === 'moeglich';

	/** @param {Ausleihe} a */
	const angabeZu = (a) => {
		if (!mitFrist) return `seit ${formatDatum(a.ausgeliehen_am)}`;
		const verlaengern = VERLAENGERN[a.verlaengerbarkeit ?? '']?.(a);
		const zurueck = `Zurück bis ${formatDatum(a.rueckgabe_frist)}`;
		return [`Barcode\u00a0${aufgedruckteNummer(a.barcode_id)}`, zurueck, verlaengern]
			.filter(Boolean)
			.join(' · ');
	};

	const zeilen = $derived.by(() => {
		/** @type {{ ausleihe: Ausleihe, angabe: string, anzahl: number }[]} */
		const liste = [];
		for (const ausleihe of ausleihen) {
			const angabe = angabeZu(ausleihe);
			const gleiche = liste.find(
				(z) =>
					!mitFrist &&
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

	/** Ein gesuchtes Buch ist nach Angabe des Schülers zurück und heißt nicht überfällig, wie auf dem
	 * Kontoauszug. @param {Ausleihe} a */
	const stand = (a) => {
		if (!mitFrist) return undefined;
		if (a.gesucht_seit)
			return {
				text: 'Gesucht',
				ton: 'warten',
				tip: `Die Bibliothek sucht es seit ${formatDatum(a.gesucht_seit)}`
			};
		if (istUeberfaellig({ rueckgabe_frist: a.rueckgabe_frist ?? '' }))
			return { text: 'Überfällig', ton: 'fehler' };
	};
</script>

<ul class="w-full max-w-3xl divide-y divide-outline-variant">
	{#each zeilen as { ausleihe, angabe, anzahl } (ausleihe.ausleihe_id)}
		{#snippet verlaengern()}
			<Button
				variant="tonal"
				size="sm"
				data-einmal
				disabled={verlaengertAusleihe.has(ausleihe.ausleihe_id)}
				onclick={() => onverlaengern?.(ausleihe)}
				aria-label="{ausleihe.titel} verlängern"
			>
				{#if verlaengertAusleihe.has(ausleihe.ausleihe_id)}
					<Ladekreis size="sm" farbe="aktuell" />
				{/if}
				Verlängern
			</Button>
		{/snippet}
		<BuchZeile
			titel={ausleihe.titel}
			coverUrl={ausleihe.cover_url}
			isbn={ausleihe.isbn}
			symbol={ausleihe.ist_geraet ? 'devices' : ''}
			neben={anzahl > 1 ? `${anzahl} Stück · ${angabe}` : angabe}
			chip={stand(ausleihe)}
			aktion={laesstSichVerlaengern(ausleihe) ? verlaengern : undefined}
		/>
	{/each}
</ul>
