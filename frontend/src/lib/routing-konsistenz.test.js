import { describe, it, expect } from 'vitest';
import { readFileSync, readdirSync, statSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { dirname, join } from 'node:path';
import { menueGruppen } from './menue.js';
import { pfadJeBildschirm } from './routenTabelle.js';

// Invariante gegen die "weiße Seite"-Bugklasse: JEDER Wert, der jemals auf
// uiStore.activeTab gesetzt werden kann (Literal-Zuweisung, Seitenleiste-Menü-ID,
// pfadJeBildschirm-Deeplink), MUSS vom Router auch gerendert werden. Der White-Screen
// beim Etikettendruck war genau ein Bruch dieser Invariante (App.svelte setzte
// 'labels', der Router kannte nur 'druck-center') — und blieb wochenlang
// unbemerkt, weil kein Gate darauf lief. Dieser Test ist dieses Gate: frei,
// deterministisch, Millisekunden. Kein LLM-Scan nötig.

const libDir = dirname(fileURLToPath(import.meta.url));
const srcRoot = join(libDir, '..');

/** @param {string} p */
function collectSourceFiles(p) {
	/** @type {string[]} */
	const out = [];
	for (const entry of readdirSync(p)) {
		if (entry === 'node_modules') continue;
		const full = join(p, entry);
		if (statSync(full).isDirectory()) out.push(...collectSourceFiles(full));
		else if (/\.(svelte|js)$/.test(entry) && !entry.endsWith('.test.js')) out.push(full);
	}
	return out;
}

/**
 * Reine Prüf-Logik — bewusst als Funktion, damit ein zweiter Test mit
 * synthetischem "kaputtem" Input beweist, dass der Checker einen unbehandelten
 * Tab wirklich meldet (ein grüner Test, der nichts fängt, wäre wertlos).
 * `tabKeys` kommt seit dem 17.09.2026 als WERT herein, nicht mehr als Regex über den
 * Quelltext des Routers. Vorher stand dort `?.[1] ?? ''` — und als die Tabelle in ein
 * eigenes Modul zog, fiel dieser Teil der Prüfung auf eine leere Liste zurück, ohne rot zu
 * werden: Die Nicht-leer-Garantie unten zählt die Summe, und die Menü-IDs allein reichen
 * über ihre Schwelle. Ein Gate, das man durch Verschieben einer Datei stumm schalten kann,
 * ist eines zu wenig.
 *
 * @param {{ routerSrc: string, menuSrc: string, assignmentSrcs: string[], tabKeys: string[] }} sources
 */
function findUnrenderableTabs({ routerSrc, menuSrc, assignmentSrcs, tabKeys }) {
	const rendered = new Set(
		[...routerSrc.matchAll(/uiStore\.activeTab === '([^']+)'/g)].map((m) => m[1])
	);

	const menuIds = [...menuSrc.matchAll(/id: '([^']+)'/g)].map((m) => m[1]);

	const literals = assignmentSrcs.flatMap((src) =>
		[...src.matchAll(/uiStore\.activeTab\s*=\s*'([^']+)'/g)].map((m) => m[1])
	);

	const targets = new Set([...tabKeys, ...menuIds, ...literals]);
	const unrenderable = [...targets].filter((t) => !rendered.has(t));
	return { rendered, targets, unrenderable };
}

describe('Routing-Konsistenz (activeTab ↔ Router)', () => {
	it('jeder erreichbare activeTab-Wert wird vom Router gerendert', () => {
		const routerSrc = readFileSync(join(libDir, 'Router.svelte'), 'utf8');
		const menuSrc = readFileSync(join(libDir, 'menue.js'), 'utf8');
		const assignmentSrcs = collectSourceFiles(srcRoot).map((f) => readFileSync(f, 'utf8'));

		const tabKeys = Object.keys(pfadJeBildschirm);
		const { rendered, targets, unrenderable } = findUnrenderableTabs({
			routerSrc,
			menuSrc,
			assignmentSrcs,
			tabKeys
		});

		// Nicht-leer-Garantie: schützt davor, dass ein kaputtes Regex den Test
		// leer und damit fälschlich grün werden lässt. JEDE Quelle einzeln — die Summe
		// verdeckt, dass eine von ihnen versiegt ist (siehe oben, 17.09.2026).
		expect(rendered.size).toBeGreaterThan(10);
		expect(targets.size).toBeGreaterThan(10);
		expect(tabKeys.length).toBeGreaterThan(10);

		expect(unrenderable).toEqual([]);
	});

	// Ohne Adresse öffnet der Klick den Bildschirm, und nach dem Neuladen steht ein anderer da.
	it('jeder Menüpunkt hat eine eigene Adresse', () => {
		const punkte = menueGruppen.flatMap((g) => g.items.map((i) => i.id));
		expect(punkte.length).toBeGreaterThan(10);
		expect(punkte.filter((id) => !pfadJeBildschirm[id])).toEqual([]);
		const adressen = Object.values(pfadJeBildschirm);
		expect(adressen.filter((a, i) => adressen.indexOf(a) !== i)).toEqual([]);
	});

	it('Checker meldet einen unbehandelten Tab (Negativ-Beweis)', () => {
		const { unrenderable } = findUnrenderableTabs({
			routerSrc: "uiStore.activeTab === 'a'\nuiStore.activeTab === 'b'",
			menuSrc: "{ id: 'b' }",
			assignmentSrcs: ["uiStore.activeTab = 'ghost'"],
			tabKeys: ['a']
		});
		expect(unrenderable).toContain('ghost');
	});
});
