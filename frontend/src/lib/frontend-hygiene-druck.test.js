import { describe, it, expect } from 'vitest';
import { readFileSync } from 'node:fs';
import { srcRoot, sammleQuelldateien, relPfad } from './hygiene-quellen.js';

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
