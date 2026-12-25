import { describe, it, expect } from 'vitest';
import { readFileSync } from 'node:fs';
import { srcRoot, sammleQuelldateien, relPfad, ohneKommentare } from './hygiene-quellen.js';

// Was nicht aufs Papier soll, trägt no-print. Tailwinds print:hidden verliert gegen die Druckregel in
// designer/Druckvorschau.svelte, die jeden flex-Container zum Block macht: Das Element druckte mit,
// und am Bildschirm fiele nichts auf.
describe('Druck: ausblenden nur über no-print', () => {
	const dateien = sammleQuelldateien(srcRoot).filter((pfad) => pfad.endsWith('.svelte'));

	it('kein print:hidden in einem Bauteil', () => {
		const funde = dateien.filter((pfad) => readFileSync(pfad, 'utf8').includes('print:hidden'));
		expect(funde.map(relPfad)).toEqual([]);
	});

	it('liest die Bauteile überhaupt', () => {
		expect(dateien.length).toBeGreaterThan(100);
	});
});

// Jedes Blatt setzt der Server als PDF (internal/pdf), Listen und Zettel über utils/listenDruck.js:
// Kopf, Schrift und Tabelle sind damit überall gleich. Eine Seite, die ihr Papier selbst schreibt oder
// den Bildschirm druckt, hätte ein eigenes Aussehen. Die Ausweiskarte druckt der Browser, weil ihr
// Format der Kartendrucker vorgibt.
describe('Druck: ein Blatt kommt als PDF vom Server', () => {
	const KARTEN = [
		'src/lib/components/leser/ausweisdruck.svelte.js',
		'src/lib/components/leserakte/ausweisDruck.js',
		'src/lib/designer/AusweisDesigner.svelte'
	];
	const quellen = sammleQuelldateien(srcRoot).map((f) => ({
		pfad: relPfad(f),
		text: ohneKommentare(readFileSync(f, 'utf8'))
	}));

	it('window.print() nur für die Ausweiskarten', () => {
		const funde = quellen.filter((q) => /\bprint\(\)/.test(q.text)).map((q) => q.pfad);
		expect(funde.sort()).toEqual(KARTEN);
	});

	it('kein selbst geschriebenes Dokument', () => {
		const funde = quellen.filter((q) => /document\.write|srcdoc/.test(q.text));
		expect(funde.map((q) => q.pfad)).toEqual([]);
	});
});
