import { describe, it, expect } from 'vitest';
import { mitVereinheitlichterNummer, normalisiereScan, ordneScanEin } from './scanEinordnen.js';

// Je FORM ein Fall — das ist der Punkt dieser Datei.
//
// Anlass: Der zweite Stufe-1-Nachweis am Stack (16.09.2026) endete mit „Netzwerkfehler",
// weil die Warteschlange nur `B-` annahm. Kein Gate konnte das sehen: Jeder Fall in
// stores/omniboxOffline.test.js scannt `B-10234`. Geprueft war genau der eine Weg, der
// funktionierte — deshalb hier jede Form, die an der Theke wirklich ueber den Tisch geht.
describe('Scan ohne Netz einordnen', () => {
	// Die Barcode-Liste des Rechners, klein gehalten: zwei nackte Nummern aus der bisherigen Bibliothekssoftware.
	const liste = new Set(['76887', '234567']);
	/** @param {string} n */
	const istBuch = (n) => liste.has(n);
	/** @param {string} s */
	const ein = (s) => ordneScanEin(s, istBuch);

	it('erkennt die Ausweis-Vorsilben A-, S- und L-', () => {
		// A- wird seit dem 16.09.2026 vergeben, S-/L- gibt es von frueher.
		expect(ein('A-00042')).toEqual({ art: 'ausweis', nummer: 'A-00042' });
		expect(ein('S-00042')).toEqual({ art: 'ausweis', nummer: 'S-00042' });
		expect(ein('L-4711')).toEqual({ art: 'ausweis', nummer: 'L-4711' });
	});

	it('erkennt B- und LMF- als Buch — auch ohne Barcode-Liste', () => {
		// Entscheidung vom 13.09.2026: Die Vorsilbe ist eindeutig, eine fehlende Liste darf
		// ein klar erkennbares Buch nicht verwerfen.
		const ohneListe = () => false;
		expect(ordneScanEin('B-00123', ohneListe)).toEqual({ art: 'buch', nummer: 'B-00123' });
		expect(ordneScanEin('LMF-2025-0007', ohneListe)).toEqual({
			art: 'buch',
			nummer: 'LMF-2025-0007'
		});
	});

	it('nimmt eine nackte Nummer, die auf der Liste steht', () => {
		// Der Altbestand traegt seine Mediennummer aus der bisherigen Bibliothekssoftware nackt als Exemplar-Barcode.
		expect(ein('76887')).toEqual({ art: 'buch', nummer: '76887' });
	});

	it('rechnet ein Etikett aus der bisherigen Bibliothekssoftware auf die Nummer zurueck und bucht unter DIESER', () => {
		// Der Strichcode traegt die EAN-13, die Liste die Nummer darin (gemessener Fall
		// aus altsoftwareEtikett.faelle.json: Aufdruck 76887).
		expect(ein('7688700012351')).toEqual({ art: 'buch', nummer: '76887' });
	});

	it('nennt ein Geraet beim Namen statt es still zu verwerfen', () => {
		// Geraete offline stehen nicht im Umfang — sie haengen an einer
		// Checkliste, die es ohne Netz nicht gibt. Der Bediener soll das erfahren.
		expect(ein('G-17')).toEqual({ art: 'geraet', nummer: 'G-17' });
	});

	it('haelt eine unbekannte Nummer fuer unklar — und raet NICHT auf Ausweis', () => {
		// Eine nackte Nummer kann ein Buch sein, das noch nicht in der Liste steht, oder die alte
		// Lesernummer eines Kindes. Wer hier raet, schreibt die naechsten Buecher einem fremden
		// Kind zu.
		expect(ein('999999')).toEqual({ art: 'unklar', nummer: '999999' });
		expect(ein('X12345678901')).toEqual({ art: 'unklar', nummer: 'X12345678901' });
	});

	it('erkennt einen Ausweis aus der bisherigen Bibliothekssoftware an seiner Form: B und elf Ziffern', () => {
		// Die Nummer des Kartenherstellers. Kein Buchetikett hat diese Form, und die Datenbank
		// laesst keine Nummer zu, die zugleich Buch und Ausweis ist.
		expect(ein('B12345678901')).toEqual({ art: 'ausweis', nummer: 'B12345678901' });
		// Nur genau diese Form: eine Ziffer mehr oder weniger, ein kleines b bleibt unklar.
		for (const nahe of ['B1234567890', 'B123456789012', 'b12345678901']) {
			expect(ein(nahe).art, nahe).toBe('unklar');
		}
		// Steht die Nummer als Buch in der Liste, gilt die Liste.
		expect(ordneScanEin('B12345678901', (n) => n === 'B12345678901').art).toBe('buch');
	});

	it('ein Etikett, dessen Nummer nicht auf der Liste steht, bleibt unklar', () => {
		// Sonst wuerde eine zufaellig gueltige EAN-13 zu einem Buch, das es nicht gibt.
		expect(ein('1234567012377')).toEqual({ art: 'unklar', nummer: '1234567012377' });
	});

	it('haelt eine getippte Eingabe fuer eine Suche, nicht fuer eine Nummer', () => {
		// „steht nicht in der Buchliste" waere ueber einen Namen schlicht falsch. Erkannt
		// am Fehlen von Ziffern oder an einem Leerzeichen — beides kommt aus keinem
		// Strichcode.
		expect(ein('Mueller')).toEqual({ art: 'suche', nummer: 'Mueller' });
		expect(ein('Anna Mueller')).toEqual({ art: 'suche', nummer: 'Anna Mueller' });
	});

	it('eine Nummer mit Ziffern bleibt unklar und wird NICHT zur Suche', () => {
		// Gegenprobe: Buchstaben und Ziffern ohne Leerzeichen sind eine Nummer. Die gehoert nicht
		// in die Namenssuche.
		expect(ein('X12345678901').art).toBe('unklar');
	});

	// Von Hand getippt: Gespeichert sind die Nummern mit grosser Vorsilbe, und der Server
	// schlaegt exakt nach. Gemeldet am Stack am 16.09.2026: „s-10001 ... hat nicht
	// funktioniert" — es war klein geschrieben.
	it('versteht eine klein geschriebene Vorsilbe und bucht unter der grossen', () => {
		expect(ein('s-10001')).toEqual({ art: 'ausweis', nummer: 'S-10001' });
		expect(ein('a-00042')).toEqual({ art: 'ausweis', nummer: 'A-00042' });
		expect(ordneScanEin('b-00123', () => false)).toEqual({ art: 'buch', nummer: 'B-00123' });
		expect(ordneScanEin('lmf-2025-0007', () => false)).toEqual({
			art: 'buch',
			nummer: 'LMF-2025-0007'
		});
	});

	it('macht aus „s-bahn" KEINEN Ausweis', () => {
		// Die Gegenprobe zur Vereinheitlichung: Ohne die Ziffern-Bedingung waere jedes
		// Wort mit Bindestrich eine Kartennummer.
		expect(ein('s-bahn').art).not.toBe('ausweis');
		expect(ein('b-movie').art).not.toBe('buch');
	});

	it('leerer Scan ist unklar, nicht Buch', () => {
		expect(ein('   ')).toEqual({ art: 'unklar', nummer: '' });
	});
});

// Am Rechner der Schule im Editor gemessen: Der Handscanner tippt mit amerikanischer Tastatur,
// Windows hat eine deutsche, und aus jedem Bindestrich wird ein ß.
describe('Handscanner mit amerikanischer Tastatur an einem deutschen Rechner', () => {
	/** @param {string} s */
	const ein = (s) => ordneScanEin(s, () => false);

	it('liest das ß hinter der Vorsilbe als Bindestrich', () => {
		expect(ein('Sß10001')).toEqual({ art: 'ausweis', nummer: 'S-10001' });
		expect(ein('Sß3344070029')).toEqual({ art: 'ausweis', nummer: 'S-3344070029' });
		expect(ein('Aß10006')).toEqual({ art: 'ausweis', nummer: 'A-10006' });
		expect(ein('Bß00123')).toEqual({ art: 'buch', nummer: 'B-00123' });
		expect(ein('Gß17')).toEqual({ art: 'geraet', nummer: 'G-17' });
		expect(ein('sß10001')).toEqual({ art: 'ausweis', nummer: 'S-10001' });
	});

	it('liest auch den zweiten Bindestrich einer LMF-Nummer', () => {
		expect(ein('LMFß2025ß0007')).toEqual({ art: 'buch', nummer: 'LMF-2025-0007' });
	});

	it('vereinheitlicht die Nummer im Rumpf einer Maske und lässt eine fehlende draußen', () => {
		expect(mitVereinheitlichterNummer({ barcode_id: 'Aß10007', vorname: 'N' })).toEqual({
			barcode_id: 'A-10007',
			vorname: 'N'
		});
		expect(mitVereinheitlichterNummer({ barcode_id: '' })).toEqual({ barcode_id: '' });
		expect(mitVereinheitlichterNummer({ vorname: 'N' })).toEqual({ vorname: 'N' });
	});

	it('lässt ein Wort mit ß stehen', () => {
		expect(normalisiereScan('Straße')).toBe('Straße');
		expect(normalisiereScan('Aßmann')).toBe('Aßmann');
		expect(normalisiereScan('Sß')).toBe('Sß');
	});
});

// Ein Etikett von VOR dem 17.09.2026. Damals druckte die Anwendung Code 39
// MIT Prüfzeichen; das Lesegerät gibt es als Teil der Nummer zurück. Online löst der
// Server das auf — ohne Netz muss die Theke dasselbe können, sonst gälte ein Buch offline
// als unklar, das online gebucht wird.
describe('Aufdruck mit Code-39-Prüfzeichen (Etiketten von früher)', () => {
	// „76887" ist eine nackte Mediennummer aus der bisherigen Bibliothekssoftware aus dem Altbestand; ihr Prüfzeichen ist
	// ein Bindestrich (code39.faelle.json).
	const listeKennt76887 = (/** @type {string} */ n) => n === '76887';

	it('findet das Buch über die gekürzte Nummer', () => {
		expect(ordneScanEin('76887-', listeKennt76887)).toEqual({ art: 'buch', nummer: '76887' });
	});

	it('bucht unter der NUMMER, nicht unter dem Aufdruck', () => {
		// Der Server kennt nur „76887". Käme hier der volle Scan zurück, scheiterte das
		// Nachbuchen später — und zwar erst, wenn das Netz wieder da ist.
		expect(ordneScanEin('76887-', listeKennt76887).nummer).not.toBe('76887-');
	});

	it('rät nicht, wenn die gekürzte Nummer nicht in der Liste steht', () => {
		// Die Nachsicht darf nichts erfinden: Kennt die Liste die Nummer nicht, bleibt der
		// Scan unklar — und die Theke sperrt die Zuordnung, statt auf ein fremdes Buch zu
		// buchen.
		expect(ordneScanEin('76887-', () => false).art).toBe('unklar');
	});

	it('lässt einen Scan OHNE Prüfzeichen unverändert', () => {
		// Der Normalfall seit dem 17.09.2026: Code 128. Er wird roh gefunden, und die
		// Nachsicht fasst ihn nie an.
		expect(ordneScanEin('76887', listeKennt76887)).toEqual({ art: 'buch', nummer: '76887' });
	});

	it('greift erst NACH der Rückrechnung aus der bisherigen Bibliothekssoftware', () => {
		// Ein gültiges Etikett aus der bisherigen Bibliothekssoftware muss über seinen eigenen Weg aufgelöst werden. Die
		// Reihenfolge ist die Zusicherung: roh, die bisherige Bibliothekssoftware, dann erst das Prüfzeichen.
		expect(ordneScanEin('7688700012351', (n) => n === '76887')).toEqual({
			art: 'buch',
			nummer: '76887'
		});
	});
});
