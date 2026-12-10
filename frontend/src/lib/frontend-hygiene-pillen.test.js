import { describe, it, expect } from 'vitest';
import { readFileSync } from 'node:fs';
import { srcRoot, sammleQuelldateien, relPfad, ohneKommentare } from './hygiene-quellen.js';

// Ein Zustand, den man nur liest, steht in ui/StatusChip (docs/sweeps.md, Chips): 8 px Ecke,
// 24 px hoch, die Farbe nach seiner Bedeutung. Eine runde Pille von Hand sah aus wie ein Knopf
// („volle Pille wäre der Button“, StatusChip) und trug je Stelle eigene Größen und Farben.
// Erkannt an einer Klassenliste mit rounded-full, Seitenrand (px-) und Fläche (bg-): Ein Punkt
// oder Kreis ohne Text hat keinen Seitenrand. Ebenso ein Chip mit Ecke (rounded-sm bis -lg) und
// Label-Schrift, außer einer Nummer in Schreibmaschinenschrift (der Barcode in Buchakte und
// Titelpflege) und etwas zum Anklicken. Ein class-Attribut zählt ganz, samt der Zeichenketten in
// {…}, damit eine Fläche nach Bedingung mitzählt.
//
// Sieht nicht: Klassen aus class={…} oder aus Variablen, die sich aus mehreren Zeichenketten
// zusammensetzen, eine Pille mit fester Breite statt Seitenrand und die Bauteile in ui/, die
// selbst Pillen sind (Suchpille, Zaehlerpille, Button).
const ATTRIBUT = /\bclass="([^"]*)"/g;
const ZEICHENKETTE = /["'`]([^"'`]*\brounded-(?:full|lg|md|sm)\b[^"'`]*)["'`]/g;
const ECKIGER_CHIP = (/** @type {string} */ k) =>
	/\brounded-(?:lg|md|sm)\b/.test(k) &&
	/\btext-label-(?:small|medium)\b/.test(k) &&
	!/\b(?:font-mono|cursor-pointer)\b/.test(k);
const IST_PILLE = (/** @type {string} */ k) =>
	(/\brounded-full\b/.test(k) || ECKIGER_CHIP(k)) &&
	/(?:^|[\s'`])px-\d/.test(k) &&
	/(?:^|[\s'`])bg-/.test(k);

/** Handgebaute Pillen mit Text in einer Quelle. @param {string} quelle */
function pillen(quelle) {
	const ohne = ohneKommentare(quelle);
	const attribute = [...ohne.matchAll(ATTRIBUT)].map((m) => m[1]);
	const ketten = [...ohne.replace(ATTRIBUT, '').matchAll(ZEICHENKETTE)].map((m) => m[1]);
	return [...attribute, ...ketten].filter(IST_PILLE);
}

describe('Pillen mit Text kommen aus ui/StatusChip', () => {
	it('baut außerhalb von ui/ keine Pille mit Text von Hand', () => {
		const funde = [];
		for (const datei of sammleQuelldateien(srcRoot)) {
			const pfad = relPfad(datei);
			if (pfad.startsWith('src/lib/components/ui/')) continue;
			if (!datei.endsWith('.svelte') && !datei.endsWith('.js')) continue;
			for (const k of pillen(readFileSync(datei, 'utf8'))) funde.push(`${pfad}: ${k}`);
		}
		expect(funde, 'Pille von Hand: ui/StatusChip nehmen').toEqual([]);
	});

	it('erkennt die Pille und lässt Punkte ohne Text aus', () => {
		expect(
			pillen('<span class="rounded-full bg-primary-container px-2 py-0.5">x</span>')
		).toHaveLength(1);
		expect(pillen("const c = 'bg-secondary-container rounded-full px-3 py-0.5';")).toHaveLength(1);
		const nachBedingung = `<span class="px-2 rounded-full {n > 0 ? 'bg-primary' : 'bg-surface'}">`;
		expect(pillen(nachBedingung)).toHaveLength(1);
		expect(pillen('<span class="size-2 rounded-full bg-success"></span>')).toEqual([]);
		expect(pillen('<a class="rounded-full px-3 hover:bg-surface">Mehr</a>')).toEqual([]);
		expect(pillen('<span class="h-1.5 w-1.5 rounded-full bg-error"></span>')).toEqual([]);
		const eckig = 'px-2 py-1 rounded-lg bg-error text-on-error text-label-medium';
		expect(pillen(`<span class="${eckig}">Ausgeliehen</span>`)).toHaveLength(1);
		expect(pillen(`<span class="${eckig} font-mono">B-1</span>`)).toEqual([]);
		expect(pillen(`<label class="${eckig} cursor-pointer">Scannen</label>`)).toEqual([]);
		expect(pillen('<div class="rounded-lg bg-surface px-4 text-sm">Karte</div>')).toEqual([]);
	});
});
