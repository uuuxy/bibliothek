import { describe, it, expect } from 'vitest';
import {
	formatDatum,
	formatZeitpunkt,
	formatZahl,
	anzahlText,
	formatDateigroesse,
	bestandSatz,
	bestandKurz,
	bestandLage,
	zulaufSatz,
	jahrgangSpanne,
	verbindeSaetze,
	meldungAusTeilen
} from './format.js';
import jahrgangFaelle from './jahrgangSpanne.faelle.json';

describe('verbindeSaetze: ein Satz ohne Punkt, mehrere mit', () => {
	it('lässt einen einzelnen Satz ohne Punkt', () => {
		expect(verbindeSaetze('Kopieren nicht möglich', '', null)).toBe('Kopieren nicht möglich');
	});
	it('setzt hinter jeden von mehreren Sätzen einen Punkt, auch hinter den Satz des Servers', () => {
		expect(verbindeSaetze('Titel schon vorhanden', 'Die Eingaben werden verworfen')).toBe(
			'Titel schon vorhanden. Die Eingaben werden verworfen.'
		);
	});
	it('setzt keinen zweiten Punkt hinter einen Satz, der schon endet', () => {
		expect(verbindeSaetze('Erster Satz. Zweiter Satz.', 'Dritter')).toBe(
			'Erster Satz. Zweiter Satz. Dritter.'
		);
	});
});

// Eine Snackbar zur Zeit (M3): Was ein Vorgang zu sagen hat, steht in einer Meldung, und ein Satz,
// der etwas zu tun gibt, färbt sie als Warnung.
describe('meldungAusTeilen', () => {
	it('verbindet die Sätze und macht die Meldung mit einem Auftrag zur Warnung', () => {
		const teile = [
			{ text: '„Mathe 7“ ausgeliehen an Ida' },
			{
				text: 'Hinweis: Exemplar B-2 zurück ins Regal räumen',
				typ: /** @type {const} */ ('warning')
			},
			{ text: '', typ: /** @type {const} */ ('success') }
		];
		expect(meldungAusTeilen(teile)).toEqual([
			'„Mathe 7“ ausgeliehen an Ida. Hinweis: Exemplar B-2 zurück ins Regal räumen.',
			'warning'
		]);
	});
	it('bleibt ohne Auftrag ein Erfolg, und ohne Satz leer', () => {
		const erfolg = { text: 'Exemplar zurückgeholt', typ: /** @type {const} */ ('success') };
		expect(meldungAusTeilen([erfolg, { text: '', typ: 'warning' }])).toEqual([
			'Exemplar zurückgeholt',
			'success'
		]);
		expect(meldungAusTeilen([{ text: '', typ: 'warning' }])).toEqual(['', undefined]);
	});
});

describe('format.js — eine deutsche Schreibweise', () => {
	it('Datum und Zeitpunkt: immer zweistellig, Zeitpunkt ohne Sekunden', () => {
		const t = new Date(2026, 8, 1, 21, 5, 3);
		expect(formatDatum(t)).toBe('01.09.2026');
		expect(formatZeitpunkt(t)).toBe('01.09.2026, 21:05');
		expect(formatDatum(null)).toBe('');
		expect(formatZeitpunkt('nicht-datum')).toBe('');
	});

	it('Zahl: Tausenderpunkt', () => {
		expect(formatZahl(12345)).toBe('12.345');
	});

	it('Dateigröße: SI-Einheiten, Komma, eine Nachkommastelle', () => {
		expect(formatDateigroesse(12_345)).toBe('12,3 kB');
		expect(formatDateigroesse(1_400_000)).toBe('1,4 MB');
		expect(formatDateigroesse(null)).toBe('0 kB');
	});

	it('Anzahl: Einzahl nur bei 1, Zahl mit Tausenderpunkt', () => {
		expect(anzahlText(1, 'Exemplar', 'Exemplare')).toBe('1 Exemplar');
		expect(anzahlText(0, 'Exemplar', 'Exemplare')).toBe('0 Exemplare');
		expect(anzahlText(2, 'Buch wurde', 'Bücher wurden')).toBe('2 Bücher wurden');
		expect(anzahlText(1234, 'Tag', 'Tage')).toBe('1.234 Tage');
		expect(anzahlText(null, 'Zeile', 'Zeilen')).toBe('0 Zeilen');
	});

	// Drei Fälle, und der dritte ist der Grund für die Funktion: „nicht gezählt" ist
	// nicht „keins da". Katalog und Theke beantworteten ihn bis 17.09.2026 verschieden.
	it('Bestand: Satz, „Keine Exemplare" bei 0 — und nichts, wenn niemand gezählt hat', () => {
		expect(bestandSatz(28, 27)).toBe('27 von 28 verfügbar');
		expect(bestandSatz(5, 0)).toBe('0 von 5 verfügbar');
		expect(bestandSatz(0, 0)).toBe('Keine Exemplare');
		expect(bestandSatz(null, null)).toBe('');
		expect(bestandSatz(undefined, undefined)).toBe('');
		// Zahl da, Verfügbarkeit fehlt: lieber 0 behaupten als „NaN von 3".
		expect(bestandSatz(3, undefined)).toBe('0 von 3 verfügbar');
	});

	// Nichts im Regal, alles bestellt: Der Titel steht in der Trefferliste, weil der Zulauf
	// als vorhanden zählt — der Satz muss sagen, warum.
	it('Bestand: „2 bestellt" statt „Keine Exemplare", wenn nur der Zulauf etwas hat', () => {
		expect(bestandSatz(0, 0, 2)).toBe('2 bestellt');
		expect(bestandSatz(0, 0, 0)).toBe('Keine Exemplare');
		expect(bestandSatz(0, 0, undefined)).toBe('Keine Exemplare');
		// Etwas im Regal: Die Zahl dort beantwortet die Frage an der Theke, der Zulauf nicht.
		expect(bestandSatz(1, 1, 2)).toBe('1 von 1 verfügbar');
		expect(bestandSatz(null, null, 2)).toBe('');
	});

	// Wo der Zulauf zur Frage gehört (Klassensatz im Portal), steht er neben dem Bestand —
	// in denselben Worten wie beim Titel, der nur bestellt ist.
	it('Zulauf: „20 bestellt", und nichts, wenn nichts bestellt ist', () => {
		expect(zulaufSatz(20)).toBe('20 bestellt');
		expect(zulaufSatz(2)).toBe(bestandSatz(0, 0, 2));
		expect(zulaufSatz(0)).toBe('');
		expect(zulaufSatz(null)).toBe('');
		expect(zulaufSatz(undefined)).toBe('');
	});

	// Der Chip auf der Katalogkachel: kurz, aber ohne Exemplare in denselben Worten wie der Satz.
	it('Bestand kurz: „27 von 28", ohne Exemplare die Worte des Satzes', () => {
		expect(bestandKurz(28, 27)).toBe('27 von 28');
		expect(bestandKurz(5, 0)).toBe('0 von 5');
		expect(bestandKurz(3, undefined)).toBe('0 von 3');
		expect(bestandKurz(0, 0)).toBe('Keine Exemplare');
		expect(bestandKurz(0, 0, 2)).toBe('2 bestellt');
		expect(bestandKurz(null, null)).toBe('');
		expect(bestandKurz(undefined, undefined, 2)).toBe('');
	});

	it('Bestand im Regal: alles, ein Teil oder nichts', () => {
		expect(bestandLage(28, 28)).toBe('alle');
		expect(bestandLage(28, 27)).toBe('teil');
		expect(bestandLage(28, 0)).toBe('keins');
		expect(bestandLage(28, undefined)).toBe('keins');
		expect(bestandLage(0, 0)).toBe('keins');
		expect(bestandLage(null, null)).toBe('keins');
	});

	// Dieselben Fälle prüft die Go-Seite am Ausdruck der Schulbuchliste
	// (internal/pdf/schulbuecher_test.go).
	it('Jahrgang: ein Jahr, eine Spanne, und leer ohne Eintrag', () => {
		expect(jahrgangFaelle.faelle.length).toBeGreaterThan(0);
		for (const f of jahrgangFaelle.faelle) {
			expect(jahrgangSpanne(f.von, f.bis), f.fall).toBe(f.soll);
		}
	});

	// Die Maske liefert leere Felder als null oder leeren Text, die Liste als 0.
	it('Jahrgang: eine halbe oder fehlende Angabe ergibt keinen Text', () => {
		expect(jahrgangSpanne(null, null)).toBe('');
		expect(jahrgangSpanne('', '')).toBe('');
		expect(jahrgangSpanne(undefined, undefined)).toBe('');
		expect(jahrgangSpanne(7, 0)).toBe('');
		expect(jahrgangSpanne('7', '9')).toBe('7–9');
	});
});
