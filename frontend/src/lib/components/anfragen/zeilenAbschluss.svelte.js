import { tick } from 'svelte';
import { erzeugeDialogAnfrage } from '../ui/dialogAnfrage.svelte.js';
import { fehlertext } from '../../utils/fehlertext.js';

/**
 * Was die Fenster hinter „Abhaken“ und „Bereitstellen“ teilen (NotizDialog, GesuchtAbhaken): Sie schließen
 * die Zeile ab, zu der sie offen sind, und gehen danach zu. Sie hängen nicht an der Liste: Erledigt ein
 * anderer Platz die Zeile, bleibt das Angefangene stehen, und die Aktion sagt es. Aufruf beim Erzeugen
 * des Bauteils.
 * @param {() => { id: string } | null} zeile wozu das Fenster offen ist; null = zu
 * @param {() => void} schliesse
 */
export function erzeugeZeilenAbschluss(zeile, schliesse) {
	// Die Zeile, die gerade abgeschlossen wird; das Fenster kann inzwischen zu einer anderen offen sein.
	/** @type {string | null} */
	let unterwegs = $state(null);
	const anfrage = erzeugeDialogAnfrage(() => zeile() !== null);

	/**
	 * @param {(zeile: any) => Promise<string>} tue liefert den Grund, wenn der Server ablehnt, sonst ''
	 * @param {string} gescheitert was nicht geschah, als Titel („Nicht abgehakt“)
	 */
	async function schliesseAb(tue, gescheitert) {
		const gemeint = zeile();
		if (!gemeint) return;
		unterwegs = gemeint.id;
		const lauf = anfrage.beginne();
		const erneut = () => schliesseAb(tue, gescheitert);
		try {
			const grund = await tue(gemeint);
			if (grund) return lauf.scheitert(grund, gescheitert, erneut);
			if (zeile()?.id === gemeint.id) schliesse();
			// Mit der Zeile ist der Knopf weg, der den Fokus zurückbekäme (wie in Wareneingang).
			await tick();
			if (document.activeElement === document.body) document.getElementById('hauptinhalt')?.focus();
		} catch (err) {
			return lauf.scheitert(fehlertext(err), gescheitert, erneut);
		} finally {
			unterwegs = null;
		}
	}

	return /** @satisfies {object} */ ({
		/** Die Aktion ist gesperrt, auch während noch eine andere Zeile läuft. */
		get gesperrt() {
			return unterwegs !== null;
		},
		/** Es läuft die Zeile, die das Fenster zeigt: Der Knopf sagt es. */
		get laeuft() {
			return unterwegs !== null && unterwegs === zeile()?.id;
		},
		schliesseAb
	});
}
