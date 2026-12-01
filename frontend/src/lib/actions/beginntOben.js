import { scrollbereich } from './resthoehe.js';

/**
 * `use:beginntOben={schluessel}` — die Ansicht beginnt oben: Beim Einhängen und mit jedem neuen
 * Schlüssel rollt der Bereich, in dem sie steht, an seinen Anfang. Er bleibt beim Wechsel der
 * Ansicht stehen und gäbe der neuen den Rollstand der alten; wer unten in einer Liste klickt,
 * sähe die Überschrift nicht. M3, List-detail: „Detail views should retain their scroll position
 * when navigating to other items“.
 *
 * Der Schlüssel ist, was die Ansicht ausmacht, etwa die Kennung des Kapitels.
 *
 * @type {import('svelte/action').Action<HTMLElement, unknown>}
 */
export function beginntOben(node) {
	const nachOben = () => {
		const bereich = scrollbereich(node);
		if (bereich) bereich.scrollTop = 0;
	};
	nachOben();
	return { update: nachOben };
}
