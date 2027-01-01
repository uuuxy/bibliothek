/**
 * Exemplare, die ins Abholfach gehören, weil jemand auf sie wartet: nach dem Einbuchen, nach
 * „Verfügbar“ in der Buchakte, nach „Gefunden“ im Fehlbestandsbericht und unter „Meldungen“, nach „Im
 * Regal“ an einem nicht abgeholten Buch, nach einem Scan auf der Seite „Anfragen“. Sie stehen hier und
 * nicht in der Ansicht, weil die Antwort des Servers auch kommt, wenn die Ansicht inzwischen zu ist, und
 * weil die nächste Antwort die vorige nicht verdrängen darf. Der Dialog (ui/AbholfachDialog) hängt wie
 * die Rückfrage einmal in App.svelte.
 */

/** @typedef {{ barcode_id: string, titel: string, abholfach: string }} ImAbholfach */

/** @type {ImAbholfach[]} */
let ungelesen = $state.raw([]);
/** Wer nach „Verstanden“ weiterarbeitet. @type {(() => void)[]} */
let wartende = [];
// Eine Ansicht nennt nur in der Anmeldung, in der sie aufging: Ihre späte Antwort zeigte sonst neben
// der Anmeldemaske einen Namen.
let anmeldung = 0;

export const abholfachStore = /** @satisfies {object} */ ({
	get exemplare() {
		return ungelesen;
	},
	get offen() {
		return ungelesen.length > 0;
	},
	verstanden() {
		const weiter = wartende;
		wartende = [];
		ungelesen = [];
		for (const arbeiteWeiter of weiter) arbeiteWeiter();
	},
	/** Beim Abmelden: Wer noch wartete, wartet nicht mehr, seine Ansicht ist weg. */
	verwirf() {
		anmeldung++;
		wartende = [];
		ungelesen = [];
	}
});

/**
 * Im Aufbau der Ansicht aufrufen, die einbucht oder freigibt.
 * @returns {(exemplare: ImAbholfach[]) => Promise<void>} nennt sie neben den noch ungelesenen; erfüllt,
 *   sobald jemand sie gelesen hat, ohne Exemplare sofort
 */
export function erzeugeAbholfachHinweis() {
	const meine = anmeldung;
	return (exemplare) =>
		new Promise((gelesen) => {
			if (exemplare.length === 0) return gelesen();
			if (meine !== anmeldung) return;
			ungelesen = [...ungelesen, ...exemplare];
			wartende.push(gelesen);
		});
}
