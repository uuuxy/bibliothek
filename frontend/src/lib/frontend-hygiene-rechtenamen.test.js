import { describe, it, expect } from 'vitest';
import { readFileSync, readdirSync } from 'node:fs';
import { join } from 'node:path';
import { srcRoot, repoFrontend, sammleQuelldateien, relPfad } from './hygiene-quellen.js';
import { rechteBeschreibungen } from './components/benutzer/rechteKategorien.js';

// Hinweise wie „Einschalten braucht das Recht „Schule und Ausleihregeln einstellen““ nennen ein
// Recht mit dem Namen, unter dem es in „Benutzer & Rechte“ steht (rechteKategorien.js samt
// rechteAdministration.js). Ändert sich dort ein Name, nennt der Hinweis still den alten, und
// wer das Recht erteilen soll, findet es nicht.
//
// Blind für einen Namen, vor dem nicht „Recht“ oder „Rechte“ steht, für einen aus Variablen
// zusammengesetzten Text und dafür, ob das genannte Recht das ist, das die Tür verlangt.

const NAMEN = new Set(rechteBeschreibungen.flatMap((k) => k.items.map((i) => i.label)));
const HILFE = join(srcRoot, 'lib', 'components', 'hilfe', 'text');
const BROWSERTESTS = join(repoFrontend, 'e2e');

/**
 * Die Namen in Anführungszeichen nach „Recht“ oder „Rechte“, auch mehrere („… und „…““) und
 * über eine umbrochene Kommentarzeile hinweg.
 * @param {string} text
 */
function genannteRechte(text) {
	const flach = text.replace(/\n\s*(?:\/\/|\*)?\s*/g, ' ');
	/** @type {string[]} */
	const namen = [];
	const stelle = /Rechte?n? „[^“"]+[“"](?:(?:,\s*|\s+(?:und|oder)\s+)„[^“"]+[“"])*/g;
	for (const m of flach.matchAll(stelle)) {
		for (const n of m[0].matchAll(/„([^“"]+)[“"]/g)) namen.push(n[1]);
	}
	return namen;
}

/** @param {string[]} dateien */
function nennungen(dateien) {
	return dateien.flatMap((f) =>
		genannteRechte(readFileSync(f, 'utf8')).map((name) => ({ datei: relPfad(f), name }))
	);
}

const QUELLEN = {
	Quelltext: nennungen(sammleQuelldateien(srcRoot)),
	Hilfe: nennungen(readdirSync(HILFE).map((f) => join(HILFE, f))),
	Browsertests: nennungen(
		readdirSync(BROWSERTESTS)
			.filter((f) => f.endsWith('.js'))
			.map((f) => join(BROWSERTESTS, f))
	)
};

describe('Namen der Rechte in Hinweisen', () => {
	it('nennt nur Rechte, die es unter diesem Namen gibt', () => {
		const falsch = Object.values(QUELLEN)
			.flat()
			.filter((n) => !NAMEN.has(n.name))
			.map((n) => `${n.datei}: „${n.name}“`);
		expect(falsch).toEqual([]);
	});

	// Ohne Fund je Quelle liefe die Prüfung ins Leere, etwa nach einem Umzug der Hilfetexte.
	it.each(Object.keys(QUELLEN))('findet Nennungen in %s', (quelle) => {
		expect(QUELLEN[/** @type {keyof typeof QUELLEN} */ (quelle)].length).toBeGreaterThan(0);
	});

	it('Detektor greift (Gegenprobe)', () => {
		expect(genannteRechte('Einschalten braucht das Recht „Technik einstellen“.')).toEqual([
			'Technik einstellen'
		]);
		expect(
			genannteRechte('// eines der Rechte „Erstes Recht“ und\n\t\t// „Zweites Recht“.')
		).toEqual(['Erstes Recht', 'Zweites Recht']);
		expect(genannteRechte('Das Recht „Benutzer & Rechte verwalten" fehlt')).toEqual([
			'Benutzer & Rechte verwalten'
		]);
		expect(NAMEN.has('Erstes Recht')).toBe(false);
	});
});
