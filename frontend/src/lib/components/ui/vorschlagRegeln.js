/** Die Regeln des Felds mit Vorschlägen (VorschlagFeld) — als reine Funktionen.
 *
 *  Eigene Datei aus demselben Grund wie selectTastatur.js: Welche Einträge passen und was eine
 *  Taste tut, geht leicht still kaputt und ist ohne gerendertes Bauteil prüfbar. */

/**
 * Ein Vorschlag: sein Wert, der Text der Zeile, wo er mehr sagt als der Wert („Kri · Krimi"), und
 * was rechts in der Zeile steht. Der leere Wert gehört der Zeile, die anlegt (siehe `neu`).
 * @typedef {{ wert: string, text?: string, zusatz?: string }} Vorschlag
 */

/**
 * Die Vorschläge zum getippten Text: erst die, deren Zeile mit ihm beginnt, dann die, die ihn
 * enthalten, jeweils in der Reihenfolge des Aufrufers. Groß- und Kleinschreibung zählt nicht,
 * ein leerer Text lässt alle stehen. Jeder Wert kommt nur einmal vor, weil die Liste ihre
 * Zeilen nach ihm schlüsselt. `neu` ist der Text der letzten Zeile, die anlegt, was getippt ist.
 * @param {Vorschlag[]} vorschlaege
 * @param {string} text
 * @param {string} [neu]
 * @returns {Vorschlag[]}
 */
export function passendeVorschlaege(vorschlaege, text, neu = '') {
	const gesucht = text.trim().toLocaleLowerCase('de');
	const gesehen = new Set();
	/** @type {Vorschlag[]} */
	const vorn = [];
	/** @type {Vorschlag[]} */
	const dahinter = [];
	for (const v of vorschlaege) {
		if (gesehen.has(v.wert)) continue;
		gesehen.add(v.wert);
		const zeile = (v.text ?? v.wert).toLocaleLowerCase('de');
		if (zeile.startsWith(gesucht)) vorn.push(v);
		else if (zeile.includes(gesucht)) dahinter.push(v);
	}
	return [...vorn, ...dahinter, ...(neu ? [{ wert: '', text: neu }] : [])];
}

/** Die Zeile der Liste zu einem Vorschlag (SelectListe). @param {Vorschlag} v */
export const zeileZuVorschlag = (v) => ({
	value: v.wert,
	label: v.text ?? v.wert,
	zusatz: v.zusatz,
	neu: v.wert === ''
});

/**
 * @typedef {{
 *   tat: 'nichts' | 'oeffnen' | 'wandern' | 'waehlen' | 'schliessen',
 *   richtung?: number,
 *   verhindern: boolean
 * }} VorschlagBefehl
 */

/**
 * Was eine Taste im Feld tut. Verhindert wird nur, was die Liste selbst braucht: Enter ohne
 * markierten Vorschlag geht an das Formular, Escape bei geschlossener Liste an den Dialog.
 * @param {string} taste KeyboardEvent.key
 * @param {boolean} offen die Liste ist zu sehen
 * @param {number} aktiv der markierte Vorschlag, −1 = keiner
 * @param {number} anzahl die passenden Vorschläge
 * @returns {VorschlagBefehl}
 */
export function vorschlagTaste(taste, offen, aktiv, anzahl) {
	const nichts = { tat: /** @type {const} */ ('nichts'), verhindern: false };
	switch (taste) {
		case 'ArrowDown':
			if (offen) return { tat: 'wandern', richtung: 1, verhindern: true };
			return anzahl > 0 ? { tat: 'oeffnen', verhindern: true } : nichts;
		case 'ArrowUp':
			return offen ? { tat: 'wandern', richtung: -1, verhindern: true } : nichts;
		case 'Enter':
			return offen && aktiv >= 0 ? { tat: 'waehlen', verhindern: true } : nichts;
		case 'Escape':
			return offen ? { tat: 'schliessen', verhindern: true } : nichts;
		case 'Tab':
			return offen ? { tat: 'schliessen', verhindern: false } : nichts;
		default:
			return nichts;
	}
}
