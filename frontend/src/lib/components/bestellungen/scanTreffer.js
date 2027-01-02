import { isbnFormen, normalisiereIsbn } from '../../utils/isbnFormen.js';

/**
 * Welches Buch der Trefferliste gescannt wurde, oder null: Dann wählt der Mensch in der Liste, denn beim
 * Bestellen wird nicht geraten.
 *
 *  1. Der Treffer mit der gescannten Nummer, in beiden Längen der ISBN. Steht das Buch im Katalog, gilt der
 *     Katalog: Kennt die DNB es auch, nennt die Suche es zweimal. Zwei Ausgaben sind nicht eindeutig.
 *  2. Trägt keiner die Nummer, der einzige Treffer zu einer ISBN: Nach ihr sucht die DNB genau. Zu einem
 *     Etikett nennt sie fremde Bücher, manchmal genau eines, und übernommen stünde es im Katalog.
 *
 * Die Prüfziffer rechnet hier niemand nach: Eine falsch gelesene Nummer findet nichts.
 *
 * @param {string} code Der gescannte Code
 * @param {Array<{isbn?: string, source?: string}> | undefined} treffer Ergebnis der Titelsuche
 * @returns {any} der eindeutige Treffer oder null
 */
export function scanTreffer(code, treffer) {
	const liste = Array.isArray(treffer) ? treffer : [];
	const formen = isbnFormen(code);
	const nummern = [normalisiereIsbn(code), ...formen].filter(Boolean);
	const mitNummer = liste.filter((t) => nummern.includes(normalisiereIsbn(t.isbn)));
	const imKatalog = mitNummer.filter((t) => t.source === 'local');
	const gemeint = imKatalog.length > 0 ? imKatalog : mitNummer;
	if (gemeint.length > 0) return gemeint.length === 1 ? gemeint[0] : null;
	return formen.length > 0 && liste.length === 1 ? liste[0] : null;
}

/**
 * Was ein Scan in der Titelsuche auslöst: sofort suchen, und bei eindeutigem Treffer direkt
 * übernehmen. Ohne eindeutigen Treffer bleibt die Trefferliste stehen — dann entscheidet
 * der Mensch, wie beim Tippen.
 *
 * Steht hier und nicht in BestellSuche.svelte, weil es eine Abfolge von Entscheidungen ist
 * und weil die Datei dort an der 200-Zeilen-Grenze liegt.
 *
 * @param {string} code
 * @param {{ sucheSofort: (q: string) => Promise<any>, showDropdown: boolean }} store
 * @param {(treffer: any) => void} uebernehmen
 * @returns {Promise<boolean>} true, wenn direkt übernommen wurde
 */
export async function scanUebernehmen(code, store, uebernehmen) {
	const eindeutig = scanTreffer(code, await store.sucheSofort(code));
	if (!eindeutig) return false;
	store.showDropdown = false;
	uebernehmen(eindeutig);
	return true;
}
