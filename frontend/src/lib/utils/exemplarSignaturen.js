// utils/exemplarSignaturen.js
// Unter welchen Signaturen die Exemplare eines Buchs stehen: im Kopf der Buchakte, auf der Kachel im
// Medienkatalog und am Treffer der Theke. Gezählt werden die Exemplare im Bestand; eines ohne
// eigene Signatur steht unter der des Titels (repository.sqlExemplarSignatur).

/**
 * Je Signatur eine Zeile mit der Zahl ihrer Exemplare, die häufigste zuerst wie die Standorte
 * (standortZeile).
 * @param {{ signatur?: string, anzahl: number }[]} zahlen
 * @returns {{ signatur: string, anzahl: number }[]}
 */
function haeufigsteZuerst(zahlen) {
	/** @type {Map<string, number>} */
	const jeSignatur = new Map();
	for (const { signatur, anzahl } of zahlen) {
		if (signatur && anzahl > 0) jeSignatur.set(signatur, (jeSignatur.get(signatur) ?? 0) + anzahl);
	}
	return [...jeSignatur]
		.map(([signatur, anzahl]) => ({ signatur, anzahl }))
		.sort(
			(a, b) => b.anzahl - a.anzahl || a.signatur.localeCompare(b.signatur, 'de', { numeric: true })
		);
}

/**
 * Aus den einzelnen Exemplaren der Buchakte, je Signatur mit ihrer Zahl.
 * @param {{ signatur?: string, im_bestand?: boolean }[]} exemplare
 * @param {string} desTitels
 */
export const signaturenDerExemplare = (exemplare, desTitels) =>
	haeufigsteZuerst(
		exemplare
			.filter((ex) => ex.im_bestand)
			.map((ex) => ({ signatur: ex.signatur || desTitels, anzahl: 1 }))
	);

/**
 * Aus den Zahlen einer Titelliste: `signaturen` nennt die eigenen Signaturen von Exemplaren
 * (repository.SignaturBestand), die übrigen stehen unter der des Titels. Ist kein Exemplar im
 * Bestand, etwa weil alle bestellt sind, gilt die Signatur des Titels.
 * @param {{ signatur?: string, gesamt?: number, signaturen?: { signatur: string, gesamt: number }[] }[]} auflagen
 *   die Auflagen des Buchs, die neueste zuerst; meist nur eine
 * @returns {string[]}
 */
export function signaturenDesBuchs(auflagen) {
	const zahlen = auflagen.flatMap((a) => {
		const eigene = (a.signaturen ?? []).map((s) => ({ signatur: s.signatur, anzahl: s.gesamt }));
		const uebrige = (a.gesamt ?? 0) - eigene.reduce((summe, s) => summe + s.anzahl, 0);
		return [{ signatur: a.signatur, anzahl: uebrige }, ...eigene];
	});
	const gezaehlt = haeufigsteZuerst(zahlen).map((s) => s.signatur);
	if (gezaehlt.length > 0) return gezaehlt;
	const desTitels = auflagen.find((a) => a.signatur)?.signatur;
	return desTitels ? [desTitels] : [];
}

/**
 * Die Signaturen einer Zeile der Statistik zum Lesen, häufigste zuerst. Nur die Titel eines Fachs
 * bringen `signaturen` mit; sonst steht die des Titels.
 * @param {{ systematik?: string, exemplare?: number, signaturen?: { signatur: string, gesamt: number }[] }} zeile
 */
export const signaturenDerZeile = (zeile) =>
	signaturenDesBuchs([
		{ signatur: zeile.systematik, gesamt: zeile.exemplare, signaturen: zeile.signaturen }
	]).join(' · ');
