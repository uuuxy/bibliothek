import { describe, it, expect } from 'vitest';
import { readFileSync } from 'node:fs';
import {
	srcRoot,
	sammleQuelldateien,
	relPfad,
	ohneKommentare,
	elemente
} from './hygiene-quellen.js';

// Ratsche: Der Ladeindikator kommt aus ui/Ladekreis.svelte, nicht von Hand.
//
// Anlass (08.09.2026): 50 handgebaute `rounded-full … animate-spin`-Kreise in 45 Dateien,
// zehn Größen und ein Dutzend Farben. Ein rotierendes Icon (`animate-spin` an
// einer Icon-Komponente) bleibt erlaubt — das ist kein Nachbau, sondern ein Symbol.
// Der Nachbau erkennt sich an der Kombination aus animate-spin und rounded-full in
// EINER Klassenliste.
//
// Rot bewiesen am 08.09.2026 gegen den Bestand vor der Umstellung (50 Fundstellen).
const ERLAUBT = new Set(['src/lib/components/ui/Ladekreis.svelte']);
const NACHBAU =
	/class="[^"]*\banimate-spin\b[^"]*\brounded-full\b[^"]*"|class="[^"]*\brounded-full\b[^"]*\banimate-spin\b[^"]*"/g;

describe('Ladeindikator kommt aus ui/', () => {
	it('baut keinen Ladekreis aus rounded-full + animate-spin nach', () => {
		const treffer = [];
		for (const datei of sammleQuelldateien(srcRoot)) {
			if (!datei.endsWith('.svelte')) continue;
			const rel = relPfad(datei);
			if (ERLAUBT.has(rel)) continue;
			const n = (ohneKommentare(readFileSync(datei, 'utf8')).match(NACHBAU) || []).length;
			if (n) treffer.push(`${rel} (${n})`);
		}
		expect(treffer, 'Handgebauter Ladekreis — bitte ui/Ladekreis.svelte nehmen').toEqual([]);
	});

	// Der zweite Nachbau: blinkende Schrift „Lade …“ statt eines Ladeindikators (M3 Progress
	// indicators, „Use a loading indicator“ für Wartezeiten von 200 ms bis 5 s).
	const PULSTEXT = /class="[^"]*\banimate-pulse\b[^"]*"[^>]*>\s*Lade\b/g;
	it('zeigt das Laden nicht als pulsierenden Text', () => {
		const treffer = [];
		for (const datei of sammleQuelldateien(srcRoot)) {
			if (!datei.endsWith('.svelte')) continue;
			const n = (ohneKommentare(readFileSync(datei, 'utf8')).match(PULSTEXT) || []).length;
			if (n) treffer.push(`${relPfad(datei)} (${n})`);
		}
		expect(treffer, 'Pulsierender Ladetext — bitte ui/Ladekreis.svelte nehmen').toEqual([]);
	});

	// Der dritte Nachbau: Text statt Ladeindikator („Lade Auflagen …“, „Bestellung wird geladen …“).
	// M3, Loading indicator: „Use a loading indicator when a background process is running“; was
	// lädt, sagt sein Etikett („Loading indicator labels should explain which items are loading“).
	// Erlaubt bleibt der Text in einem Knopf und direkt hinter einem Ladekreis. Sieht nicht: Text
	// aus einem Ausdruck ({laedt ? 'Lade …' : ''}) und andere Wörter als „Lade …“ und „geladen …“.
	const LADETEXT = /^(?:Lade\s.+|(?:.*\s)?(?:[Ww]ird|[Ww]erden) geladen)\s*(?:…|\.\.\.)$/s;
	/** Das Markup einer .svelte-Quelle, ohne Kommentare, Skript und Stil. @param {string} quelle */
	const nurMarkup = (quelle) =>
		ohneKommentare(quelle).replace(/<(script|style)\b[\s\S]*?<\/\1>/g, ' ');
	/** Anfang und Ende jedes Knopfs im Markup. @param {string} markup */
	const knopfBereiche = (markup) =>
		/** @type {('Button' | 'button')[]} */ (['Button', 'button']).flatMap((tag) =>
			elemente(markup, tag).map((e) => [e.start, e.start + e.kopf.length + e.inhalt.length])
		);
	/** Bloßer Ladetext im Markup einer .svelte-Quelle. @param {string} quelle */
	const ladetexte = (quelle) => {
		const markup = nurMarkup(quelle);
		const knoepfe = knopfBereiche(markup);
		return [...markup.matchAll(/[>}]([^<>{}]+)(?=[<{])/g)]
			.filter((m) => LADETEXT.test(m[1].trim()))
			.filter((m) => !knoepfe.some(([von, bis]) => m.index > von && m.index <= bis))
			.filter((m) => !markup.startsWith('<Ladekreis', markup.lastIndexOf('<', m.index)))
			.map((m) => m[1].trim());
	};
	it('zeigt das Laden nicht als bloßen Text', () => {
		const treffer = [];
		for (const datei of sammleQuelldateien(srcRoot)) {
			if (!datei.endsWith('.svelte')) continue;
			for (const text of ladetexte(readFileSync(datei, 'utf8'))) {
				treffer.push(`${relPfad(datei)}: „${text}“`);
			}
		}
		expect(treffer, 'Ladetext ohne Ladekreis — bitte ui/Ladekreis.svelte nehmen').toEqual([]);
	});
	it('erkennt bloßen Ladetext und lässt Knopf, Ladekreis und andere Sätze stehen', () => {
		const muss = [
			'<p class="mt-1.5 text-sm">Lade Auflagen …</p>',
			'{#if laedt}Bestellung wird geladen …{:else}<p>{n}</p>{/if}',
			'<div onclick={() => (offen = !offen)}>\n\tExemplare werden geladen...\n</div>'
		];
		const darfNicht = [
			'<Button size="sm">Lade Daten …</Button>',
			'<button class="x">{#if laedt}Wird geladen …{:else}Neu laden{/if}</button>',
			'<div><Ladekreis size="sm" /> Forderungen werden geladen …</div>',
			'<p>Lade die LUSD-Exportdatei hoch, um die Änderungen zu prüfen.</p>',
			'<Ladekreis etikett="Lade Auflagen …" />'
		];
		for (const b of muss) expect(ladetexte(b), `nicht erkannt: ${b}`).toHaveLength(1);
		for (const b of darfNicht) expect(ladetexte(b), `fälschlich erkannt: ${b}`).toEqual([]);
	});

	// Ein Ladekreis, der allein steht, sagt dem Screenreader, was lädt (M3, Progress indicators,
	// Accessibility: „The label should include the process, such as "loading," and the affected
	// content“). Im Knopf sagt es dessen Beschriftung, auch aus einem Snippet, das nur in Knöpfen
	// steht. Sieht nicht: ein Etikett, das nichts sagt (etikett="Lädt").
	/** Ladekreise ohne Etikett außerhalb eines Knopfs. @param {string} quelle */
	const ohneEtikett = (quelle) => {
		const markup = nurMarkup(quelle);
		const knoepfe = knopfBereiche(markup);
		const imKnopf = (/** @type {number} */ i) => knoepfe.some(([von, bis]) => i > von && i <= bis);
		const snippetsImKnopf = [...markup.matchAll(/\{#snippet\s+(\w+)[\s\S]*?\{\/snippet\}/g)]
			.filter((s) => {
				const aufrufe = [...markup.matchAll(new RegExp(String.raw`\{@render\s+${s[1]}\(`, 'g'))];
				return aufrufe.length > 0 && aufrufe.every((a) => imKnopf(a.index));
			})
			.map((s) => [s.index, s.index + s[0].length]);
		return [...markup.matchAll(/<Ladekreis\b[^>]*>/g)].filter(
			(m) =>
				!/\betikett=/.test(m[0]) &&
				!imKnopf(m.index) &&
				!snippetsImKnopf.some(([von, bis]) => m.index > von && m.index < bis)
		).length;
	};
	it('nennt bei einem Ladekreis außerhalb eines Knopfs, was lädt', () => {
		const treffer = [];
		for (const datei of sammleQuelldateien(srcRoot)) {
			if (!datei.endsWith('.svelte')) continue;
			const n = ohneEtikett(readFileSync(datei, 'utf8'));
			if (n) treffer.push(`${relPfad(datei)} (${n})`);
		}
		expect(treffer, 'Ladekreis ohne Etikett: etikett="… lädt" setzen').toEqual([]);
	});
	it('erkennt den Ladekreis ohne Etikett', () => {
		const snippet = '{#snippet s()}<Ladekreis size="sm" />{/snippet}';
		expect(ohneEtikett('<div><Ladekreis size="lg" verzoegert /></div>')).toBe(1);
		expect(ohneEtikett('<div><Ladekreis etikett="Fächer laden" /></div>')).toBe(0);
		expect(ohneEtikett('<Button>{#if l}<Ladekreis size="sm" />{/if} Speichern</Button>')).toBe(0);
		expect(ohneEtikett(`${snippet}<Button>{@render s()}</Button>`)).toBe(0);
		expect(ohneEtikett(`${snippet}<Button>{@render s()}</Button><p>{@render s()}</p>`)).toBe(1);
	});
});
