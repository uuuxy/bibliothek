import { describe, it, expect } from 'vitest';
import { readFileSync } from 'node:fs';
import {
	srcRoot,
	sammleQuelldateien,
	relPfad,
	ohneKommentare,
	elemente
} from './hygiene-quellen.js';

// Ratsche: die Knöpfe in den Zeilen einer Liste, nach M3, Buttons (Guidelines). Gefüllt steht ein
// Knopf „sparingly, ideally for only one action on a page“, also nicht in jeder Zeile. Die
// Hauptaktion einer Zeile steht tonal: „useful in contexts where a lower-priority button requires
// slightly more emphasis than an outline would give“, und „Buttons with primary actions should
// have a higher visual emphasis through size, color, or shape“. Weitere Aktionen daneben stehen
// umrandet oder als Text. In einer Auswahlleiste, einer Werkzeugzeile, trägt nur eine Aktion
// Gewicht, gefüllt, tonal oder getönt (M3 Toolbars: „Avoid emphasizing more than one action at a
// time“).
//
// Sieht nicht: Zeilen, die ein eigenes Bauteil zeichnet (BedarfZeile im {#each} der Elternseite),
// Werkzeugzeilen ohne ui/AuswahlLeiste, eine Variante aus einem Ausdruck, Knöpfe in Zweigen, die
// nie zugleich dastehen, und ob eine einzelne Aktion einer Zeile deren Hauptaktion ist.

/**
 * Von {#each} bis {:else} oder {/each}: was je Zeile dasteht. Dazu jedes {#snippet}, das eine
 * Zeile mit {@render} zeichnet: Dort steht die Zeile außerhalb des {#each}.
 * @param {string} quelle
 */
function zeilen(quelle) {
	/** @type {number[][]} */
	const bereiche = [];
	/** @type {{ name: string, von: number, bis: number }[]} */
	const snippets = [];
	/** @type {{ art: string, von: number, name: string }[]} */
	const offen = [];
	for (const m of quelle.matchAll(/\{([#:/])(\w+)/g)) {
		const oben = offen.at(-1);
		if (m[1] === '#') {
			const name = quelle.slice(m.index).match(/^\{#snippet\s+(\w+)/)?.[1] ?? '';
			offen.push({ art: m[2], von: m.index, name });
		} else if (oben?.art === 'each' && oben.von >= 0 && (m[1] === '/' || m[2] === 'else')) {
			bereiche.push([oben.von, m.index]);
			oben.von = -1;
		}
		if (m[1] !== '/') continue;
		const zu = offen.pop();
		if (zu?.art === 'snippet' && zu.name)
			snippets.push({ name: zu.name, von: zu.von, bis: m.index });
	}
	const inZeile = (/** @type {number} */ i) => bereiche.some(([von, bis]) => i > von && i < bis);
	const gezeichnet = snippets.filter((s) =>
		[...quelle.matchAll(new RegExp(String.raw`\{@render\s+${s.name}\(`, 'g'))].some((r) =>
			inZeile(r.index)
		)
	);
	return [...bereiche, ...gezeichnet.map((s) => [s.von, s.bis])];
}

/**
 * Variante und Inhalt eines <Button>. Ohne variant ist er gefüllt (ui/Button: variant = 'primary').
 * @param {{ kopf: string, inhalt: string }} k
 */
const knopf = (k) => ({
	variante:
		k.kopf.match(/\bvariant=(?:"([^"]*)"|\{)/)?.[1] ??
		(/\bvariant=/.test(k.kopf) ? '{…}' : 'primary'),
	text: k.inhalt
		.replace(/<(?:=>|[^>])*>/g, ' ')
		.replace(/\s+/g, ' ')
		.trim()
});

/** Die Knöpfe je Zeile: zu jeder innersten Zeile die ihrer <Button>. @param {string} quelle */
function knoepfeJeZeile(quelle) {
	const bereiche = zeilen(quelle);
	/** @type {Map<number, { variante: string, text: string }[]>} */
	const jeZeile = new Map();
	for (const k of elemente(quelle, 'Button')) {
		const innen = bereiche.filter(([von, bis]) => k.start > von && k.start < bis);
		if (innen.length === 0) continue;
		const von = Math.max(...innen.map(([v]) => v));
		jeZeile.set(von, [...(jeZeile.get(von) ?? []), knopf(k)]);
	}
	return [...jeZeile.values()];
}

const GEWICHT = new Set(['primary', 'tonal', 'danger', 'danger-solid', 'success']);

/** Auswahlleisten mit mehr als einer Aktion, die Gewicht trägt. @param {string} quelle */
const mehrGewichtInLeiste = (quelle) =>
	elemente(quelle, 'AuswahlLeiste')
		.map((l) => elemente(l.inhalt, 'Button').map(knopf))
		.map((leiste) => leiste.filter((k) => GEWICHT.has(k.variante)))
		.filter((schwer) => schwer.length > 1)
		.map((schwer) => schwer.map((k) => k.text).join(' · '));

/** Zeilen mit einem gefüllten Knopf. @param {string} quelle */
const gefuellteInZeile = (quelle) =>
	knoepfeJeZeile(quelle)
		.flat()
		.filter((k) => k.variante === 'primary' || k.variante === 'danger-solid')
		.map((k) => k.text);

/** Zeilen mit zwei Aktionen in Worten, keine davon tonal. @param {string} quelle */
const ohneHauptaktion = (quelle) =>
	knoepfeJeZeile(quelle)
		.map((zeile) => zeile.filter((k) => k.variante !== 'symbol'))
		.filter((worte) => worte.length >= 2 && !worte.some((k) => k.variante === 'tonal'))
		.filter((worte) => !worte.some((k) => k.variante === '{…}'))
		.map((worte) => worte.map((k) => k.text).join(' · '));

/** @param {(quelle: string) => string[]} pruefe */
function imQuellbaum(pruefe) {
	return sammleQuelldateien(srcRoot)
		.filter((f) => f.endsWith('.svelte'))
		.flatMap((f) =>
			pruefe(ohneKommentare(readFileSync(f, 'utf8'))).map((t) => `${relPfad(f)}: ${t}`)
		);
}

describe('Knöpfe in den Zeilen einer Liste', () => {
	it('der Detektor findet Zeile, Variante und Hauptaktion', () => {
		/** @param {string} a @param {string} b */
		const zwei = (a, b) =>
			`{#each l as x}<Button variant="${a}">A</Button><Button variant="${b}">B</Button>{/each}`;
		expect(ohneHauptaktion(zwei('secondary', 'secondary'))).toEqual(['A · B']);
		expect(ohneHauptaktion(zwei('secondary', 'danger'))).toEqual(['A · B']);
		expect(ohneHauptaktion(zwei('tonal', 'secondary'))).toEqual([]);
		expect(ohneHauptaktion(zwei('symbol', 'secondary'))).toEqual([]);
		// Außerhalb einer Liste und über zwei verschiedene Zeilen hinweg gilt die Regel nicht.
		expect(
			ohneHauptaktion(
				'<Button variant="secondary">A</Button><Button variant="secondary">B</Button>'
			)
		).toEqual([]);
		const getrennt = `{#each l as x}<Button variant="secondary">A</Button>{#each m as y}<Button variant="secondary">B</Button>{/each}{/each}`;
		expect(ohneHauptaktion(getrennt)).toEqual([]);
		expect(
			gefuellteInZeile('{#each l as x}<Button onclick={() => a > b}>Los</Button>{/each}')
		).toEqual(['Los']);
		expect(gefuellteInZeile('{#each l as x}{:else}<Button>Neu</Button>{/each}')).toEqual([]);
		// Ein Snippet ist eine Zeile, wenn ein {#each} es zeichnet.
		const snippet = '{#snippet zeile(x)}<Button>Los</Button>{/snippet}';
		expect(gefuellteInZeile(`${snippet}{#each l as x}{@render zeile(x)}{/each}`)).toEqual(['Los']);
		expect(gefuellteInZeile(`${snippet}{@render zeile(1)}`)).toEqual([]);
	});

	it('setzt keinen gefüllten Knopf in eine Zeile', () => {
		expect(
			imQuellbaum(gefuellteInZeile),
			'Gefüllter Knopf in jeder Zeile: Hauptaktion variant="tonal", weitere variant="secondary"'
		).toEqual([]);
	});

	it('hebt in einer Zeile mit zwei Aktionen die Hauptaktion tonal hervor', () => {
		expect(
			imQuellbaum(ohneHauptaktion),
			'Zwei gleich schwere Aktionen in einer Zeile: die Hauptaktion variant="tonal"'
		).toEqual([]);
	});
});

describe('Knöpfe in einer Auswahlleiste', () => {
	it('der Detektor zählt gefüllte, tonale und getönte Knöpfe', () => {
		/** @param {string} a @param {string} b */
		const leiste = (a, b) =>
			`<AuswahlLeiste {n}><Button ${a}>A</Button><Button variant="${b}">B</Button></AuswahlLeiste>`;
		expect(mehrGewichtInLeiste(leiste('', 'danger'))).toEqual(['A · B']);
		expect(mehrGewichtInLeiste(leiste('variant="tonal"', 'primary'))).toEqual(['A · B']);
		expect(mehrGewichtInLeiste(leiste('variant="secondary"', 'danger'))).toEqual([]);
		expect(mehrGewichtInLeiste(leiste('variant="ghost"', 'primary'))).toEqual([]);
	});

	it('hebt in einer Auswahlleiste nur eine Aktion hervor', () => {
		expect(
			imQuellbaum(mehrGewichtInLeiste),
			'Mehr als eine hervorgehobene Aktion in der Leiste: die übrigen variant="secondary"'
		).toEqual([]);
	});
});
