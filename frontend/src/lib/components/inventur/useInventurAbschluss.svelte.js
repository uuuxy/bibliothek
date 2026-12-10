import { snackbars } from '../../stores/snackbars.svelte.js';
import { bestaetigen } from '../../stores/bestaetigung.svelte.js';
import { schliesseAb } from './inventurApi.js';
import { anzahlText, formatZahl } from '../../utils/format.js';

/**
 * Was die Rückfrage vor dem Abschluss sagt: wie viele Bücher als verloren gebucht werden.
 * @param {number} fehlend erwartete, nicht gescannte Exemplare, wie der Server sie zählt
 */
export function abschlussText(fehlend) {
	if (fehlend <= 0) {
		return 'Alle Bücher aus dem Bereich dieser Inventur sind gescannt. Es wird keines als verloren markiert.';
	}
	return fehlend === 1
		? '1 Buch aus dem Bereich dieser Inventur ist nicht gescannt. Es wird unwiderruflich als verloren markiert und ausgesondert.'
		: `${formatZahl(fehlend)} Bücher aus dem Bereich dieser Inventur sind nicht gescannt. Sie werden unwiderruflich als verloren markiert und ausgesondert.`;
}

/**
 * Was die Rückfrage sagt, wenn noch keines der erwarteten Bücher gescannt ist: Abschließen
 * sonderte dann den ganzen Bereich aus, gemeint ist fast immer Verwerfen.
 * @param {number} erwartet Exemplare im Bereich, wie der Server sie zählt
 */
export function nichtsGescanntText(erwartet) {
	return erwartet === 1
		? 'Das Buch dieser Inventur ist noch nicht gescannt. Verwerfen beendet die Inventur, kein Buch wird als verloren markiert. Abschließen würde es aussondern.'
		: `Von den ${formatZahl(erwartet)} Büchern dieser Inventur ist noch keines gescannt. Verwerfen beendet die Inventur, kein Buch wird als verloren markiert. Abschließen würde alle aussondern.`;
}

/**
 * Der Abschluss einer laufenden Inventur: Rückfrage, dann Abschluss oder, ohne einen Scan,
 * Verwerfen. Teil von useInventur; Lauf, Fehlbestand und der Weg zum Startschirm kommen von dort.
 * @param {{ lauf: any, fb: any, warteAufScans: () => Promise<void>, zurueckZumStart: () => Promise<void> }} teile
 */
export function useInventurAbschluss({ lauf, fb, warteAufScans, zurueckZumStart }) {
	// Ein großer Bereich braucht Sekunden bis zur Antwort. So lange steht der Knopf gesperrt mit
	// Ladekreis, sonst klickt man ein zweites Mal und schickt den Abschluss doppelt.
	let schliesstAb = $state(false);

	async function schliesseInventurAb() {
		const r = await schliesseAb(lauf.laufKennung);
		if (r.ok) {
			const verloren = anzahlText(r.data.verloren_gemeldet, 'Buch wurde', 'Bücher wurden');
			snackbars.addToast(`Inventur abgeschlossen. ${verloren} als verloren markiert.`, 'success');
			// Die Liste vor dem Zurücksetzen sichern: Mit der Zahl allein geht niemand ins Regal, und
			// nach der Aussonderung fallen die Exemplare aus dem Bereich der Inventur.
			fb.setzeFehlbestand(r.data.fehlbestand ?? [], lauf.stand.label, lauf.laufKennung);
			await zurueckZumStart();
		} else {
			snackbars.addToast(r.error || 'Fehler beim Abschließen der Inventur', 'error');
			// Ohne Antwort (status 0) oder mit „kein laufender Lauf" (404) kann der Server schon
			// abgeschlossen haben; die Seite zeigt dann seinen Stand statt des Scanfelds.
			if (r.status === 0 || r.status === 404) await zurueckZumStart();
		}
	}

	/**
	 * Fragt vor dem Abschluss nach. Bei „nein" läuft die Inventur weiter, und der Fokus geht
	 * zurück ins Scanfeld, damit der nächste Scan gezählt wird.
	 * @param {Function} [focusInput]
	 */
	async function abschliessenNachRueckfrage(focusInput) {
		if (schliesstAb) return;
		// Erst wenn jeder Scan gebucht ist, stimmt die Zahl in der Rückfrage.
		await warteAufScans();
		// Ein anderes Gerät kann im selben Lauf gescannt haben; es zählt der Stand des Servers.
		await lauf.ladeOffeneLaeufe();
		const aktuell = (lauf.offeneLaeufe ?? []).find((l) => l.session_id === lauf.laufKennung);
		if (aktuell)
			Object.assign(lauf.stand, { erwartet: aktuell.erwartet, fehlend: aktuell.fehlend });
		const nichtsGescannt = lauf.stand.erwartet > 0 && lauf.stand.fehlend >= lauf.stand.erwartet;
		const ja = await bestaetigen(
			nichtsGescannt
				? {
						titel: `Inventur „${lauf.stand.label}“ verwerfen?`,
						text: nichtsGescanntText(lauf.stand.erwartet),
						aktion: 'Verwerfen',
						// Wie „Verwerfen“ in der Übersicht (InventurLaeufe): Der Fokus steht auf
						// „Abbrechen“, ein Scan mit Enter verwirft also nichts.
						gefaehrlich: true
					}
				: {
						titel: 'Inventur abschließen?',
						text: abschlussText(lauf.stand.fehlend),
						aktion: 'Abschließen',
						gefaehrlich: true
					}
		);
		if (!ja) {
			focusInput?.();
			return;
		}
		schliesstAb = true;
		try {
			if (nichtsGescannt) {
				await lauf.verwerfeLauf({ session_id: lauf.laufKennung });
				await zurueckZumStart();
			} else {
				await schliesseInventurAb();
			}
		} finally {
			schliesstAb = false;
		}
	}

	return /** @satisfies {object} */ ({
		get schliesstAb() {
			return schliesstAb;
		},
		abschliessenNachRueckfrage
	});
}
