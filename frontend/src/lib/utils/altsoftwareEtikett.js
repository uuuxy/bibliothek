/**
 * Rückrechnung eines Etiketts aus der bisherigen Bibliothekssoftware auf die Exemplarnummer — der Zwilling von
 * internal/pkg/altetikett/altetikett.go für die Anzeige und für die Theke ohne Netz.
 *
 * Die bisherige Bibliothekssoftware druckt die Mediennummer als Klartext, codiert im Strichcode aber eine EAN-13:
 * [Mediennummer, rechts mit Nullen auf 8 Stellen][Bibliotheksnummer, 3 Stellen]
 * [Stellenzahl der Mediennummer][Prüfziffer]. Ohne Netz muss die Theke das Etikett selbst
 * zurückrechnen und die Nummer in der Barcode-Liste nachschlagen; die Liste führt nur
 * Nummern.
 *
 * Die Bibliotheksnummer wird wie am Server nicht geprüft. Beide Seiten lesen dieselben Prüffälle
 * (altsoftwareEtikett.faelle.json); rechnen sie verschieden, wird der Go- oder der Vitest rot.
 *
 * @param {string} scan
 * @returns {string | null} die Exemplarnummer, oder null, wenn der Scan kein Etikett aus der bisherigen Bibliothekssoftware ist
 */
export function dekodiereAltsoftwareEtikett(scan) {
	if (typeof scan !== 'string' || !/^\d{13}$/.test(scan)) return null;
	if (!ean13PruefzifferStimmt(scan)) return null;

	const laenge = Number(scan[11]);
	if (laenge < 1 || laenge > 8) return null;
	const nummer = scan.slice(0, laenge);
	if (nummer.startsWith('0')) return null;
	// Zwischen Mediennummer und Bibliotheksnummer steht ausschließlich Polsterung.
	if (!/^0*$/.test(scan.slice(laenge, 8))) return null;
	return nummer;
}

/**
 * Die Nummer, die auf dem Buch steht: bei einem Etikett aus der bisherigen Bibliothekssoftware die kurze, sonst
 * der Barcode selbst (am Server altetikett.Aufdruck). Sie ist nur zum Lesen; an den Server geht der Barcode.
 * Auf sieben oder acht Stellen rechnet sich auch etwa jede neunte EAN vom Hersteller zurück (ISBN, DVD,
 * Spiel); sie steht ganz auf der Packung.
 * @param {string | null | undefined} barcode
 * @returns {string}
 */
export function aufgedruckteNummer(barcode) {
	const nummer = dekodiereAltsoftwareEtikett(barcode ?? '');
	return nummer && nummer.length <= 6 ? nummer : (barcode ?? '');
}

/**
 * Wie aufgedruckteNummer, für einen Scan, zu dem es vielleicht kein Buch gibt: Eine ISBN vom Verlag bleibt
 * immer ganz (am Server altetikett.GescannteNummer). Im Bestand kann auch eine kurze Nummer mit 978 beginnen.
 * @param {string} scan
 * @returns {string}
 */
export function gescannteNummer(scan) {
	return /^97[89]/.test(scan) ? scan : aufgedruckteNummer(scan);
}

/** @param {string} scan dreizehn Ziffern */
function ean13PruefzifferStimmt(scan) {
	let summe = 0;
	for (let i = 0; i < 12; i++) {
		summe += Number(scan[i]) * (i % 2 === 1 ? 3 : 1);
	}
	return Number(scan[12]) === (10 - (summe % 10)) % 10;
}
