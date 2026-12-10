import { describe, it, expect } from 'vitest';
import { readFileSync } from 'node:fs';
import {
	srcRoot,
	sammleQuelldateien,
	relPfad,
	ohneKommentare,
	elemente
} from './hygiene-quellen.js';

// Die Hinweiszeile unter einer Überschrift ist ein Satz (CLAUDE.md, „Hinweiszeile“); was darüber
// hinaus erklärt, steht in der Hilfe der Seite. M3, UX writing best practices: „People scan UI
// text in search of the most meaningful content to them.“ Der Text in einem Dialog zählt nicht:
// Er erklärt, was die Aktion bewirkt (M3, Dialogs: „concisely explains what's involved in the
// request“), wenn nötig in mehreren Sätzen.
//
// Eine Zeile, die nur unter einer Bedingung dasteht ({#if …} direkt nach der Überschrift), zählt
// mit. Sieht nicht: eine Hinweiszeile, die nicht direkt auf die Überschrift folgt, Text aus einem
// Ausdruck und einen zweiten Satz, der mit einer Zahl oder einem kleinen Buchstaben beginnt.
const HINWEIS = /<\/h[1-6]>\s*(?:\{#if\b[^}]*\}\s*)?<p\b[^>]*>([\s\S]*?)<\/p>/g;
// Zwischen Satzzeichen und schließender Klammer oder Anführung darf Leerraum stehen: Ein Tag dort wird
// unten zu einem Leerzeichen, etwa bei „(<em>Hinweis.</em>) Weiter“.
const SATZGRENZE = /[.!?…](?:\s*[“”")])?\s+(?=[A-ZÄÖÜ„{])/;
/** @type {('Dialog' | 'EingabeDialog' | 'BestaetigungsDialog')[]} */
const DIALOGE = ['Dialog', 'EingabeDialog', 'BestaetigungsDialog'];

/** Die Hinweiszeilen einer .svelte-Quelle außerhalb eines Dialogs. @param {string} quelle */
const hinweise = (quelle) => {
	const markup = ohneKommentare(quelle);
	const dialoge = DIALOGE.flatMap((tag) =>
		elemente(markup, tag).map((e) => [e.start, e.start + e.kopf.length + e.inhalt.length])
	);
	return [...markup.matchAll(HINWEIS)]
		.filter((m) => !dialoge.some(([von, bis]) => m.index > von && m.index < bis))
		.map((m) =>
			m[1]
				.replace(/<[^>]+>/g, ' ')
				.replace(/\s+/g, ' ')
				.trim()
		);
};
const mehrereSaetze = (/** @type {string} */ quelle) =>
	hinweise(quelle).filter((text) => SATZGRENZE.test(text));

describe('Hinweiszeile: ein Satz', () => {
	it('sagt unter einer Überschrift außerhalb eines Dialogs einen Satz', () => {
		const funde = [];
		let gesehen = 0;
		for (const datei of sammleQuelldateien(srcRoot)) {
			if (!datei.endsWith('.svelte')) continue;
			const quelle = readFileSync(datei, 'utf8');
			gesehen += hinweise(quelle).length;
			for (const text of mehrereSaetze(quelle)) funde.push(`${relPfad(datei)}: ${text}`);
		}
		expect(gesehen, 'Das Muster findet die Hinweiszeilen nicht mehr').toBeGreaterThan(40);
		expect(funde, 'Mehr als ein Satz: der Rest gehört in die Hilfe der Seite').toEqual([]);
	});

	it('erkennt den zweiten Satz', () => {
		expect(mehrereSaetze('<h2>Titel</h2>\n<p class="x">Ein Satz. Noch einer.</p>')).toHaveLength(1);
		expect(mehrereSaetze('<h2>Titel</h2><p>Ein Satz; noch einer</p>')).toEqual([]);
		expect(mehrereSaetze('<h3>T</h3>{#if n}<p>Fehlt: {n}. Sie stehen dort.</p>{/if}')).toHaveLength(
			1
		);
		expect(mehrereSaetze('<h2>T</h2><p>Am {datum(b.am)}; Sie müssen nichts tun</p>')).toEqual([]);
		expect(mehrereSaetze('<Dialog><h2>T</h2><p>Ein Satz. Noch einer.</p></Dialog>')).toEqual([]);
		expect(mehrereSaetze('<h2>T</h2><p>Ein Satz (<em>Hinweis.</em>) Noch einer</p>')).toHaveLength(
			1
		);
		expect(mehrereSaetze('<h2>T</h2><p>„<em>Ein Satz.</em>“ Noch einer</p>')).toHaveLength(1);
	});
});
