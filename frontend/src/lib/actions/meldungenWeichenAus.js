import { snackbars } from '../stores/snackbars.svelte.js';

/**
 * `{@attach meldungenWeichenAus()}` — die Meldungen der Anwendung meiden dieses Element. Eine Leiste
 * am unteren Rand (`'unten'`) hebt sie an, die Navigation (`'links'`) rückt ihre Mitte nach rechts.
 * Wie `setAnchorView` der Snackbar bei Android; Material 3, Snackbar: „snackbars can be nudged
 * upwards to avoid overlapping with other UI elements near the bottom".
 *
 * @param {'unten' | 'links'} [seite='unten']
 * @returns {(node: HTMLElement) => () => void}
 */
export function meldungenWeichenAus(seite = 'unten') {
	return (node) => {
		snackbars.ausweichen.set(node, seite);
		return () => {
			snackbars.ausweichen.delete(node);
		};
	};
}
