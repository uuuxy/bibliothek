import { snackbars } from '../../stores/snackbars.svelte.js';
import { nichtGespeichert } from '../../stores/bestaetigung.svelte.js';

/**
 * Die Anfrage eines Dialogs läuft weiter, wenn er schließt: „Abbrechen" ist nie gesperrt
 * (Material 3, Dialogs: „Dismissive actions are never disabled."). Was danach ankommt, zeigt
 * nicht mehr der Dialog, sondern die Snackbar (Material 3, Snackbar: „Snackbars inform users
 * of a process that an app has performed").
 *
 * Im Aufbau des Bauteils aufrufen; `offen` liest die Prop, die den Dialog öffnet. Mit `() => true`
 * zählt nur der Abbau, und der kommt bei einem Bauteil mit `out:` erst nach dem Ausblenden.
 * @param {() => boolean} offen
 */
export function erzeugeDialogAnfrage(offen) {
	// Zählt jedes Schließen und das Abbauen des Bauteils: Ein Dialog, der zu und wieder auf
	// ging, ist nicht mehr der, aus dem die Anfrage kam.
	let geschlossen = 0;
	$effect(() => {
		if (!offen()) geschlossen++;
	});
	$effect(() => () => geschlossen++);

	return {
		/** Vor dem Absenden aufrufen; das Ergebnis meldet die Antwort an der richtigen Stelle. */
		beginne() {
			const stand = geschlossen;
			const nochOffen = () => stand === geschlossen && offen();
			return {
				nochOffen,
				/**
				 * Steht im Dialog, solange er offen ist, sonst in der Snackbar.
				 * @param {string} text
				 * @param {(text: string) => void} imDialog
				 */
				fehler(text, imDialog) {
					if (nochOffen()) imDialog(text);
					else snackbars.addToast(text, 'error');
				},
				/**
				 * Die Aktion scheiterte, ohne dass es an einer Angabe lag. Solange der Dialog offen
				 * ist, sagt es ein eigener Dialog darüber, und der Dialog bleibt mit den Eingaben
				 * stehen (Material 3, Dialogs: „General errors such as network issues preventing
				 * saving or submitting should appear in a basic dialog when the confirming action
				 * fails."); sonst die Snackbar. Aufrufer schreiben `return lauf.scheitert(…)` ohne
				 * `await`: Ihr finally gibt die Sperre gleich frei, sonst fände „Erneut versuchen“ sie zu.
				 * @param {string} text
				 * @param {string} titel was nicht geschah („Nicht gelöscht“)
				 * @param {() => void} erneut läuft nach „Erneut versuchen“, wenn der Dialog noch offen ist
				 */
				async scheitert(text, titel, erneut) {
					if (!nochOffen()) {
						snackbars.addToast(text, 'error');
						return;
					}
					if ((await nichtGespeichert(text, titel)) && nochOffen()) erneut();
				},
				/**
				 * Der offene Dialog zeigt den Erfolg selbst, indem er schließt; ein geschlossener
				 * braucht die Snackbar, sonst hielte man die Sache für abgebrochen.
				 * @param {string} text
				 */
				erfolg(text) {
					if (!nochOffen()) snackbars.addToast(text, 'success');
				}
			};
		}
	};
}
