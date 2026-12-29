import { isbnFormen, normalisiereIsbn } from '../../lib/utils/isbnFormen.js';
import { suchnorm } from '../../lib/utils/suchnorm.js';
/**
 * Die Titelsuche im Browser: Medienkatalog (Suche & Filter), Titel-Verwaltung und
 * Klassensatz-Raster. Zwilling der Bedingung am Server (internal/repository/titelsuche.go);
 * beide prüfen titelsuche.faelle.json.
 */

// Kürzel und ihre Langform: Ein Kürzel sucht auch die Langform, das Wort selbst gilt weiter
// (Zwilling titelKuerzel am Server).
export const suchSynonyme = new Map([
	['powi', 'politik'],
	['mathe', 'mathematik'],
	['eng', 'englisch'],
	['deu', 'deutsch'],
	['franz', 'französisch'],
	['bio', 'biologie'],
	['che', 'chemie'],
	['phy', 'physik'],
	['geo', 'geographie'],
	['info', 'informatik'],
	['lat', 'latein'],
	['span', 'spanisch'],
	['rel', 'religion'],
	['reli', 'religion']
]);

/**
 * Trifft ein Buch den Jahrgang? Über die Spanne von–bis; ohne Spanne (0) trifft sie keinen.
 * @param {any} b
 * @param {number} jahrgang
 */
function trifftJahrgang(b, jahrgang) {
	const von = Number(b.jahrgangVon);
	const bis = Number(b.jahrgangBis);
	if (!von || !bis) return false;
	return jahrgang >= von && jahrgang <= bis;
}

/**
 * Die Titelsuche des Programms: Jeder Begriff muss mindestens ein Feld treffen, Umlaute und
 * Akzente zählen nicht (suchnorm). Eine Zahl zählt als Jahrgang (die Spanne von–bis),
 * Füllwörter wie „Klasse"/„Jg." fallen dann weg; im Text trifft eine Zahl nur als ganze Zahl.
 * Vorn steht, wessen Titel mit den meisten eingegebenen Wörtern beginnt.
 * @param {any[]} buecherArray
 * @param {string} searchQuery
 */
export function buecherSuchen(buecherArray, searchQuery) {
	const q = searchQuery.toLowerCase().trim();
	if (q === '') return Array.isArray(buecherArray) ? buecherArray : [];

	let terms = q.split(/\s+/);
	const hasNumber = terms.some((t) => !Number.isNaN(Number.parseInt(t, 10)));
	if (hasNumber) {
		terms = terms.filter((t) => !['klasse', 'kl', 'kl.', 'jahrgang', 'jg', 'jg.'].includes(t));
	}

	// Je Begriff einmal vorab die Schreibweisen derselben ISBN: Ein gescannter Strichcode
	// findet so auch den Bestand mit Bindestrichen oder zehnstelliger Alt-ISBN.
	const isbnJeTerm = terms.map((term) => isbnFormen(term));
	// Ein oder zwei Ziffern sind ein Jahrgang und kein Stück einer ISBN: „7" steht in jeder
	// ISBN-13 (978…) und träfe sonst fast jedes Buch.
	const istJahrgang = terms.map((term) => /^\d{1,2}\.?$/.test(term));
	const textJeTerm = terms.map(trifftText);
	// Eine ISBN mit Leerzeichen („978 3 16 148410 0“) zerfällt in Begriffe; als Ganzes ist sie eine.
	const woerter = q.split(/\s+/);
	const isbnGanz =
		woerter.length > 1 && woerter.every((w) => /^[0-9x-]+$/.test(w)) ? isbnFormen(q) : [];

	const treffer = (Array.isArray(buecherArray) ? buecherArray : []).filter(
		(/** @type {any} */ b) =>
			terms.every((term, i) =>
				trifftBegriff(b, term, textJeTerm[i], isbnJeTerm[i], istJahrgang[i])
			) ||
			(Boolean(b.isbn) && isbnGanz.includes(normalisiereIsbn(b.isbn)))
	);
	return vornNachTitelanfang(treffer, woerter);
}

/**
 * Der Vergleich eines Begriffs mit einem Textfeld. Ein Kürzel sucht auch seine Langform, das
 * Wort selbst gilt weiter („Mathe live“ über „mathe“). Ein Wort nur aus Ziffern trifft nur als
 * ganze Zahl: „1“ steht sonst in „10“ und „123“, und „red line 1“ fände jeden Band der Reihe.
 * @param {string} term
 * @returns {(feld: unknown) => boolean}
 */
function trifftText(term) {
	if (/^\d+$/.test(term)) {
		const zahl = ohneFuehrendeNullen(term);
		return (feld) => typeof feld === 'string' && zahlenIn(feld).includes(zahl);
	}
	const lang = suchSynonyme.get(term);
	const normen = lang ? [suchnorm(term), suchnorm(lang)] : [suchnorm(term)];
	return (feld) => normen.some((n) => enthaelt(feld, n));
}

/**
 * Vorn steht, wessen Titel mit den meisten eingegebenen Wörtern beginnt; sonst bleibt die
 * Reihenfolge der Liste, nach dem Titel. Zwilling von sqlTitelanfangZuerst am Server: Ausleihe,
 * Mein Portal und Katalog zeigen dieselben Treffer zuerst.
 * @param {any[]} treffer
 * @param {string[]} woerter die Eingabe, Füllwörter eingeschlossen
 */
export function vornNachTitelanfang(treffer, woerter) {
	const normen = woerter.map((w) => suchnorm(w));
	const rang = (/** @type {any} */ b) => {
		const titel = typeof b.title === 'string' ? normiert(b.title) : '';
		return normen.filter((n) => titel.startsWith(n)).length;
	};
	return treffer
		.map((b) => ({ b, rang: rang(b) }))
		.sort((x, y) => y.rang - x.rang)
		.map((x) => x.b);
}

// suchnorm je Text einmal: Suche & Filter und die Titel-Verwaltung suchen bei jedem Tastendruck
// über alle Titel, und suchnorm ist dabei der teure Teil (13.000 Titel: 13 bis 30 ms je Taste).
const gemerkt = new Map();
/** @param {string} text */
function normiert(text) {
	if (!gemerkt.has(text)) {
		if (gemerkt.size > 200_000) gemerkt.clear();
		gemerkt.set(text, suchnorm(text));
	}
	return gemerkt.get(text);
}

/** @param {unknown} feld @param {string} norm */
const enthaelt = (feld, norm) => typeof feld === 'string' && normiert(feld).includes(norm);

/**
 * Die ganzen Zahlen eines Texts nach suchnorm: „Englisch 10 / Red“ enthält die 10, nicht die 1.
 * Führende Nullen zählen nicht: „Heft 02“ enthält die 2 (sqlEnthaeltZahl am Server).
 */
const zahlenIn = (/** @type {string} */ text) =>
	normiert(text).split(/\D+/).map(ohneFuehrendeNullen);

const ohneFuehrendeNullen = (/** @type {string} */ zahl) => zahl.replace(/^0+(?=\d)/, '');

/**
 * Trifft der Begriff das Buch in mindestens einem Feld?
 * @param {any} b
 * @param {string} term
 * @param {(feld: unknown) => boolean} trifftFeld der Vergleich mit einem Textfeld (trifftText)
 * @param {string[]} isbnFormenDesBegriffs die Schreibweisen des Begriffs als ISBN; leer, wenn er keine ist
 * @param {boolean} istJahrgang der Begriff ist ein Jahrgang und kein Stück einer ISBN
 */
function trifftBegriff(b, term, trifftFeld, isbnFormenDesBegriffs, istJahrgang) {
	if (trifftFeld(b.title)) return true;
	// Ein Stück der ISBN, Bindestriche zählen auf keiner Seite: „978-3-06“ findet 9783060….
	const isbnStueck = term.replaceAll('-', '');
	if (!istJahrgang && isbnStueck && b.isbn?.replaceAll('-', '').toLowerCase().includes(isbnStueck))
		return true;
	if (
		b.isbn &&
		isbnFormenDesBegriffs.length > 0 &&
		isbnFormenDesBegriffs.includes(normalisiereIsbn(b.isbn))
	)
		return true;
	if (trifftFeld(b.author) || trifftFeld(b.subject)) return true;
	if (b.istLernmittel && 'lernmittel'.includes(term)) return true;
	// Die Signatur ist die Regaladresse (Handbuch). Die eigene eines Exemplars findet den Titel auch,
	// wie die Suche am Server (repository.sqlTitelUeberExemplarSignatur).
	if (trifftFeld(b.signatur)) return true;
	if (b.signaturen?.some((/** @type {{ signatur: string }} */ s) => trifftFeld(s.signatur)))
		return true;
	// Schlagworte und die Verweise darauf, Reihe und Sprachen außer Deutsch. Welche Wörter einen
	// Titel finden, entscheidet der Server (repository.ladeSuchwoerterDerTitel) — dieselbe
	// Regel, nach der die Titel-Verwaltung und das Portal am Server suchen.
	if (
		Array.isArray(b.suchwoerter) &&
		b.suchwoerter.some((/** @type {string} */ w) => trifftFeld(w))
	)
		return true;
	const num = Number.parseInt(term, 10);
	return !Number.isNaN(num) && trifftJahrgang(b, num);
}
