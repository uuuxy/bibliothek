<script>
	import { formatZahl } from '../../utils/format.js';

	/**
	 * @component Zaehlerpille — das Zähler-Badge nach Material 3 („large badge"), eine
	 * Fassung für Seitenleiste und Reiter: Mit zweien stünde dieselbe Zahl einmal als
	 * „999+" und daneben als „20000".
	 *
	 * Die Kappung ist keine Platzfrage, sondern eine Aussage: Ob 20.000 oder 12.000 Etiketten
	 * offen sind, ändert keine Entscheidung. „Mehr als du heute schaffst" ist die ganze
	 * Information, und eine fünfstellige Zahl machte aus der 16-px-Pille einen 45 px langen
	 * Strich.
	 *
	 * Die volle Zahl geht nicht verloren: Sie steht als unsichtbarer Text hinter der Pille, damit
	 * ein Screenreader sie vorliest; die sichtbare Kurzform ist für ihn ausgeblendet. Ein
	 * aria-label ist an einem <span> ohne Rolle nicht erlaubt und wird dort meist nicht
	 * vorgelesen. Der Text steht neben der Pille und nicht in ihr: Dort gälte für ihn die
	 * Schriftgröße des Badges (e2e/typo-rollen.spec.js misst jeden Text in einer Pille).
	 *
	 * Maße nach M3: 16 dp Höhe, 4 dp Polsterung, label-small, voll gerundet, und die
	 * Farbrolle ist `error` — auch am Reiter. M3 kennt für das Badge keine zweite.
	 *
	 * In der aufgeklappten Navigation steht die Zahl als Text am Ende der Zeile: Googles Token
	 * md.comp.navigation-drawer nennen „large-badge-label-color: on-surface-variant" in label
	 * large und keine Fläche (`alsText`).
	 *
	 * @prop {number} anzahl - 0 oder weniger zeigt nichts (M3: kein leeres Badge).
	 * @prop {string} [beschreibung] - was gezählt wird, z. B. "Etiketten offen".
	 * @prop {boolean} [alsText] - Zahl ohne Pille, für die aufgeklappte Navigation.
	 * @prop {string} [klasse]
	 */
	/** @type {{ anzahl: number, beschreibung?: string, alsText?: boolean, klasse?: string }} */
	let { anzahl, beschreibung = 'offen', alsText = false, klasse = '' } = $props();

	const KAPPUNG = 999;
	const text = $derived(anzahl > KAPPUNG ? `${KAPPUNG}+` : String(anzahl));
</script>

{#if anzahl > 0}
	<span
		class="{alsText
			? 'text-label-large text-on-surface-variant'
			: 'inline-flex h-4 min-w-4 items-center justify-center rounded-full bg-error px-1 text-label-small text-on-error'} {klasse}"
		aria-hidden="true"
	>
		{text}
	</span>
	<span class="sr-only">{formatZahl(anzahl)} {beschreibung}</span>
{/if}
