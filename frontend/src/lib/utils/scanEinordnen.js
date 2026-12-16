/**
 * Einordnung eines Scans ohne Netz: der Zwilling von internal/service/omnibox.go.
 *
 * Mit Netz entscheidet der Server, was ein Scan ist: Vorsilbe, sonst der Reihe nach Buch,
 * Schüler-, Lehrerausweis, Volltextsuche. Ohne Netz gibt es niemanden zu fragen, und die
 * Theke muss es selbst wissen; sonst laufen die folgenden Bücher auf die falsche Person,
 * und das fällt erst beim Nachbuchen auf.
 *
 * Die Regeln, und warum sie so sind:
 *
 *  - `A-` / `S-` / `L-` sind Ausweise. Vergeben wird nur `A-`; gelesen werden alle drei,
 *    weil es ältere Nummern gibt und Nummern nie recycelt werden. Dieselbe Liste wie im
 *    Server-Switch.
 *  - `B-` ist ein Buch, `LMF-` ebenfalls. Beide gelten auch ohne geladene Barcode-Liste:
 *    Die Vorsilbe ist eindeutig, und eine fehlende Liste darf nicht dazu führen, dass ein
 *    klar erkennbares Buch verworfen wird.
 *  - `G-` ist ein Gerät. Geräte gehören nicht zum Betrieb ohne Netz, sie hängen an einer
 *    Checkliste, die es ohne Netz nicht gibt. Deshalb eine eigene Art mit eigener Meldung
 *    statt eines stillen „unklar".
 *  - Alles andere ist eine nackte Nummer, und die entscheidet die Barcode-Liste. Erst
 *    roh nachschlagen, dann über die Rückrechnung aus der bisherigen Bibliothekssoftware: die bisherige Bibliothekssoftware druckt die
 *    Mediennummer im Klartext und codiert im Strichcode eine EAN-13 (altsoftwareEtikett.js).
 *    Steht sie drauf, ist es ein Buch.
 *  - Ein Schülerausweis aus der bisherigen Bibliothekssoftware liefert die Nummer des Kartenherstellers, ein „B" und elf
 *    Ziffern (etwa `B12345678901`). Steht sie nicht als Buch in der Liste, ist sie ein
 *    Ausweis: Kein Buchetikett hat diese Form, und die Datenbank lässt keine Nummer zu, die
 *    zugleich Buch und Ausweis ist. Alles Übrige ist „unklar".
 *
 * Warum „unklar" und nicht „dann eben Ausweis": Eine nackte Nummer kann ein Buch sein, das
 * noch nicht in der Liste steht, oder die alte Lesernummer eines Kindes. Wer hier rät,
 * schreibt die nächsten Bücher einem fremden Kind zu. Ein unklarer Scan sperrt deshalb
 * die Zuordnung, bis ein eindeutiger Ausweis kommt.
 */
import { dekodiereAltsoftwareEtikett } from './altsoftwareEtikett.js';
import { ohnePruefzeichen } from './code39Pruefzeichen.js';

/**
 * Vereinheitlicht die Vorsilbe eines Scans — `s-10001` wird zu `S-10001`.
 *
 * Warum das noetig ist: Gespeichert sind die Nummern mit GROSSER Vorsilbe, und der Server
 * schlaegt exakt nach (`WHERE barcode_id = $1`). Wer die Nummer von Hand tippt, weil eine
 * Karte nicht mehr lesbar ist, trifft sonst nichts — weder mit noch ohne Netz. Ein Scanner
 * liest den Aufdruck gross; ein Mensch tippt, wie er will.
 *
 * Warum NICHT einfach alles gross: Jemand sucht nach „s-bahn", und daraus wuerde ein
 * Ausweis „S-bahn". Deshalb greift die Vereinheitlichung nur, wenn hinter der Vorsilbe
 * wirklich eine ZIFFER steht — das trennt eine Nummer von einem Wort mit Bindestrich.
 *
 * Warum das ß: Ein Handscanner mit amerikanischer Tastatur tippt an einem deutschen Rechner
 * jeden Bindestrich als ß (`Sß10001`). In einer Nummer steht nie ein ß.
 *
 * @param {string} roh
 * @returns {string}
 */
export function normalisiereScan(roh) {
	const scan = (roh ?? '').trim();
	for (const v of ['LMF-', 'A-', 'S-', 'L-', 'B-', 'G-']) {
		const kopf = scan.slice(0, v.length);
		const vorsilbe = kopf.slice(0, -1).toUpperCase() + (kopf.endsWith('ß') ? '-' : kopf.slice(-1));
		if (scan.length > v.length && vorsilbe === v && /\d/.test(scan[v.length])) {
			return v + scan.slice(v.length).replaceAll('ß', '-');
		}
	}
	return scan;
}

/**
 * Vereinheitlicht die Nummer in einem Rumpf, den eine Maske an den Server schickt: gespeichert
 * wird, was die Theke beim Scan nachschlägt. Fehlt die Nummer im Rumpf, bleibt sie draußen, denn
 * ein leerer Wert hieße am Server „Nummer leeren".
 *
 * @template {Record<string, unknown>} T
 * @param {T} rumpf
 * @returns {T}
 */
export function mitVereinheitlichterNummer(rumpf) {
	const nummer = rumpf.barcode_id;
	return typeof nummer === 'string' ? { ...rumpf, barcode_id: normalisiereScan(nummer) } : rumpf;
}

/** Die Vorsilben eines Ausweises — dieselbe Menge wie im Server-Switch. */
export const AUSWEIS_VORSILBEN = ['A-', 'S-', 'L-'];

/** Vorsilben, die ein Buch auch ohne Barcode-Liste eindeutig machen. */
export const BUCH_VORSILBEN = ['B-', 'LMF-'];

/** Die Form eines Schülerausweises aus der bisherigen Bibliothekssoftware: „B" und elf Ziffern, die Nummer des Kartenherstellers. */
const ALTER_AUSWEIS = /^B\d{11}$/;

/**
 * @typedef {{ art: 'buch' | 'ausweis' | 'geraet' | 'suche' | 'unklar', nummer: string }} ScanEinordnung
 */

/**
 * Ordnet einen Scan ohne Netz ein.
 *
 * @param {string} roh der gescannte Text
 * @param {(nummer: string) => boolean} istBuch Nachschlag in der Barcode-Liste des Rechners
 * @returns {ScanEinordnung}
 */
export function ordneScanEin(roh, istBuch) {
	const scan = normalisiereScan(roh);
	if (scan === '') return { art: 'unklar', nummer: '' };

	if (AUSWEIS_VORSILBEN.some((v) => scan.startsWith(v))) return { art: 'ausweis', nummer: scan };
	if (BUCH_VORSILBEN.some((v) => scan.startsWith(v))) return { art: 'buch', nummer: scan };
	if (scan.startsWith('G-')) return { art: 'geraet', nummer: scan };

	// Eine Eingabe ist kein Scan: Wer einen Namen tippt, sucht eine Person, und die Suche
	// braucht den Server, denn auf dem Theken-Rechner liegen keine Personendaten. Das
	// verdient eine eigene Auskunft: „steht nicht in der Buchliste" wäre über einen Namen
	// schlicht falsch und hülfe niemandem weiter.
	//
	// Erkannt am Fehlen von Ziffern oder an einem Leerzeichen — beides kommt aus keinem
	// Strichcode. Eine Nummer wie B12345678901 bleibt damit eine Nummer, ein „Mueller" oder
	// „Anna Mueller" wird zur Suche.
	if (!/\d/.test(scan) || /\s/.test(scan)) return { art: 'suche', nummer: scan };

	// Ohne Vorsilbe entscheidet die Liste. Roh zuerst: Der Altbestand traegt seine
	// Mediennummer aus der bisherigen Bibliothekssoftware nackt als Exemplar-Barcode.
	if (istBuch(scan)) return { art: 'buch', nummer: scan };

	// Dann das Etikett: Der Strichcode traegt die EAN-13, die Liste die Nummer darin.
	// Gebucht wird unter der NUMMER, nicht unter dem Aufdruck — der Server kennt nur sie.
	const ausEtikett = dekodiereAltsoftwareEtikett(scan);
	if (ausEtikett !== null && istBuch(ausEtikett)) return { art: 'buch', nummer: ausEtikett };

	// Ein Ausweis aus der bisherigen Bibliothekssoftware hat keine Vorsilbe, aber eine eigene Form. Er kommt vor dem
	// gekürzten Scan, wie am Server der Ausweis vor dem zweiten Versuch (omnibox.go).
	if (ALTER_AUSWEIS.test(scan)) return { art: 'ausweis', nummer: scan };

	// Zuletzt ein älterer Aufdruck: Code 39 mit Prüfzeichen, das das Lesegerät als Teil der
	// Nummer zurückgibt (aus „76887" wird „76887-"). Diese Karten und Etiketten sind im
	// Umlauf und sollen weiter funktionieren; der Server macht online dasselbe
	// (internal/service/omnibox.go).
	//
	// Zuletzt und nur mit Treffer in der Liste: Bei 43 möglichen Zeichen sieht im Schnitt
	// jeder 43. gültige Code zufällig so aus, als hänge ein Prüfzeichen dran. Erst hier
	// unten, nachdem roh und die bisherige Bibliothekssoftware nichts ergeben haben, ist ein falscher Treffer nur dort
	// möglich, wo die gekürzte Nummer existiert und die volle nicht.
	const ohneZeichen = ohnePruefzeichen(scan);
	if (ohneZeichen !== null && istBuch(ohneZeichen)) return { art: 'buch', nummer: ohneZeichen };

	return { art: 'unklar', nummer: scan };
}
