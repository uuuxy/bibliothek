import { describe, it, expect } from 'vitest';
import { readFileSync } from 'node:fs';
import { srcRoot, sammleQuelldateien, relPfad, ohneKommentare } from './hygiene-quellen.js';

// Ratsche: Ein Knopf ohne Fläche ist ein Textknopf oder ein Symbolknopf, nie etwas dazwischen.
//
// ui/Button führt dafür zwei Varianten. ghost steht in der Hauptfarbe (Material 3, Buttons,
// Specs: „Text icon & label: Primary"), denn ohne Fläche gilt: „the label text color must
// always be recognizable from non-button text and elements". symbol trägt nur ein Symbol und
// bleibt in on-surface-variant (Material 3, Icon buttons, Specs: „Standard icon: On surface
// variant"). Vertauscht stünde ein Menü-Symbol in Blau da, oder ein Wort in der Farbe der
// Beschriftungen daneben, das niemand als Knopf erkennt.
//
// Sieht nicht: eine Variante aus einem Ausdruck (variant={…}), einen von Hand gebauten
// <button> mit denselben Klassen und Inhalt, der über {@render …} in den Knopf kommt. Ob die
// Farbe am Bildschirm ankommt, misst sie nicht. Trefferfläche, Namen und Sprechblase jedes
// Symbolknopfs hält frontend-hygiene-symbolknoepfe.test.js.

/**
 * Alle <Button> einer Quelle mit Kopf und Inhalt. Der Kopf endet am ersten „>"
 * außerhalb von Klammern und Anführungszeichen: In onclick={() => …} steht selbst eines.
 * @param {string} quelle
 */
function knoepfe(quelle) {
	/** @type {{ start: number, kopf: string, inhalt: string }[]} */
	const gefunden = [];
	for (let start = quelle.indexOf('<Button'); start !== -1;) {
		let i = start + '<Button'.length;
		const istKnopf = !/[A-Za-z0-9_]/.test(quelle[i] ?? '');
		let tiefe = 0;
		let zitat = '';
		for (; istKnopf && i < quelle.length; i++) {
			const z = quelle[i];
			if (zitat) zitat = z === zitat ? '' : zitat;
			else if (z === '"' || z === "'" || z === '`') zitat = z;
			else if (z === '{') tiefe++;
			else if (z === '}') tiefe--;
			else if (z === '>' && tiefe === 0) break;
		}
		const ende = quelle.indexOf('</Button>', i);
		if (istKnopf && ende !== -1 && quelle[i - 1] !== '/') {
			gefunden.push({ start, kopf: quelle.slice(start, i), inhalt: quelle.slice(i + 1, ende) });
		}
		start = quelle.indexOf('<Button', i);
	}
	return gefunden;
}

/**
 * Trägt der Inhalt ein Wort? Bauteile und Blöcke ({#if}, {:else}) zählen nicht, ein Ausdruck
 * ({offen ? 'Zu' : 'Auf'}) und jeder Buchstabe schon. Ein einzelnes Zeichen wie „✕" ist ein
 * Symbol.
 * @param {string} inhalt
 */
function hatWort(inhalt) {
	const rest = inhalt.replace(/<(?:=>|[^>])*>/g, ' ').replace(/\{[#:/@][^}]*\}/g, ' ');
	return /\{/.test(rest) || /[\p{L}\p{N}]/u.test(rest);
}

/** @param {'ghost' | 'symbol'} variante */
function fundstellen(variante) {
	/** @type {{ ort: string, wort: boolean }[]} */
	const treffer = [];
	for (const datei of sammleQuelldateien(srcRoot)) {
		if (!datei.endsWith('.svelte')) continue;
		const quelle = readFileSync(datei, 'utf8');
		let ab = 0;
		for (const k of knoepfe(ohneKommentare(quelle))) {
			// Die Zeile zählt in der Quelle mit Kommentaren, sonst zeigte die Meldung zu weit oben.
			const stelle = quelle.indexOf(k.kopf, ab);
			if (stelle !== -1) ab = stelle + 1;
			if (!k.kopf.includes(`variant="${variante}"`)) continue;
			const zeile = stelle === -1 ? '?' : quelle.slice(0, stelle).split('\n').length;
			treffer.push({ ort: `${relPfad(datei)}:${zeile}`, wort: hatWort(k.inhalt) });
		}
	}
	return treffer;
}

describe('Textknopf und Symbolknopf sind zwei Varianten', () => {
	it('der Detektor trennt Wort und Symbol', () => {
		const quelle = `
			<Button variant="ghost" onclick={() => (offen = !offen)}>Abbrechen</Button>
			<Button variant="ghost" disabled={a > b}>{laedt ? 'Wird geholt …' : 'Cover neu holen'}</Button>
			<Button variant="ghost" title="Sicherung übernehmen"><Upload size={16} /> Sicherung einspielen</Button>
			<Button variant="symbol" aria-label="Zeile {nummer} nach oben"><ArrowUp class="h-4 w-4" /></Button>
			<Button variant="symbol">{#if offen}<X />{:else}<Menu />{/if}</Button>
			<Button variant="symbol" onclick={() => (bearbeiten = false)}>✕</Button>
			<ButtonLeiste variant="ghost">kein Knopf</ButtonLeiste>`;
		expect(knoepfe(quelle).map((k) => hatWort(k.inhalt))).toEqual([
			true,
			true,
			true,
			false,
			false,
			false
		]);
	});

	it('kein Textknopf (ghost) trägt nur ein Symbol', () => {
		expect(
			fundstellen('ghost')
				.filter((f) => !f.wort)
				.map((f) => f.ort),
			'Ein Knopf, der nur ein Symbol trägt, ist variant="symbol": Als ghost stünde das ' +
				'Symbol in der Hauptfarbe (M3 Icon buttons: „Standard icon: On surface variant").'
		).toEqual([]);
	});

	it('kein Symbolknopf (symbol) trägt ein Wort', () => {
		expect(
			fundstellen('symbol')
				.filter((f) => f.wort)
				.map((f) => f.ort),
			'Ein Knopf mit Wort ist variant="ghost": Als symbol stünde das Wort in der Farbe der ' +
				'Beschriftungen und wäre nicht als Knopf zu erkennen (M3 Buttons: „Text icon & label: Primary").'
		).toEqual([]);
	});

	it('findet beide Varianten im Quellbaum', () => {
		// Hieße eine Variante eines Tages anders, bliebe die Ratsche sonst still grün.
		expect(fundstellen('ghost').length).toBeGreaterThan(0);
		expect(fundstellen('symbol').length).toBeGreaterThan(0);
	});
});

// M3, Buttons: „Since they have such strong emphasis, the filled style should be used sparingly,
// ideally for only one action on a page.“ Die Aktion einer Zeile ist umrandet (BescheideTabelle).
// Sieht nicht: einen Knopf in einem Bauteil oder Snippet, dessen Schleife anderswo steht, eine
// Variante aus einem Ausdruck, zwei verschiedene gefüllte Knöpfe in einem Bereich.
describe('Ein gefüllter Knopf steht nicht in jeder Zeile einer Liste', () => {
	/** Von {#each} bis {:else} oder {/each}: was je Zeile dasteht. @param {string} quelle */
	const zeilen = (quelle) => {
		/** @type {number[][]} */
		const bereiche = [];
		/** @type {{ art: string, von: number }[]} */
		const offen = [];
		for (const m of quelle.matchAll(/\{([#:/])(\w+)/g)) {
			const oben = offen.at(-1);
			if (m[1] === '#') offen.push({ art: m[2], von: m.index });
			else if (oben?.art === 'each' && oben.von >= 0 && (m[1] === '/' || m[2] === 'else')) {
				bereiche.push([oben.von, m.index]);
				oben.von = -1;
			}
			if (m[1] === '/') offen.pop();
		}
		return bereiche;
	};
	it('setzt keinen gefüllten Knopf in ein {#each}', () => {
		const treffer = [];
		for (const datei of sammleQuelldateien(srcRoot)) {
			if (!datei.endsWith('.svelte')) continue;
			const quelle = ohneKommentare(readFileSync(datei, 'utf8'));
			const bereiche = zeilen(quelle);
			for (const k of knoepfe(quelle)) {
				const variante = k.kopf.match(/\bvariant=("[^"]*"|\{)/)?.[1] ?? '"primary"';
				if (!['"primary"', '"danger-solid"'].includes(variante)) continue;
				if (bereiche.some(([von, bis]) => k.start > von && k.start < bis))
					treffer.push(`${relPfad(datei)}: ${k.inhalt.replace(/\s+/g, ' ').trim()}`);
			}
		}
		expect(treffer, 'Gefüllter Knopf in jeder Zeile, bitte variant="secondary"').toEqual([]);
	});
});

// Ein Link im Kleid eines Knopfs kommt aus ui/Button mit href, wie Googles Knöpfe in material-web
// (href, download). Von Hand gebaut altert er für sich: Ecke, Höhe, Schrift und der gesperrte
// Zustand liefen an vier Stellen auseinander, die Bestellliste stand mit 12 px Ecke da.
// Sieht nicht: Klassen aus einem Ausdruck, einen Kopf mit „>" vor class, einen Link ohne Knopfhöhe.
describe('Ein Link, der wie ein Knopf aussieht, ist ui/Button', () => {
	const ECKE = /\brounded-(?:full|xl|lg)\b/;
	const KNOPFHOEHE = /\b(?:h-(?:8|9|10)|py-[12])\b/;
	it('baut keinen Knopf aus einem <a> nach', () => {
		const funde = sammleQuelldateien(srcRoot)
			.filter((f) => f.endsWith('.svelte'))
			.flatMap((f) =>
				[...ohneKommentare(readFileSync(f, 'utf8')).matchAll(/<a\b[^>]*?\sclass="([^"]*)"/g)]
					.filter((m) => ECKE.test(m[1]) && KNOPFHOEHE.test(m[1]))
					.map((m) => `${relPfad(f)}: ${m[1].slice(0, 90)}`)
			);
		expect(funde, 'Link als Knopf gebaut: <Button href=…> aus ui/Button nehmen').toEqual([]);
	});
});

// M3, Desktop, Adapt components: „On desktop, maintain default component widths and padding,
// and don't stretch these components to fill the pane." Auf dem Handy darf ein Knopf die Breite
// füllen („work well on mobile"), ab der Fensterklasse medium (600 dp, sm:) nicht mehr.
// Sieht nicht: Breiten aus einem Ausdruck und einen Knopf, den ein Raster oder flex-1 dehnt.
describe('Ein Knopf füllt am Desktop nicht die Breite', () => {
	it('nimmt w-full nur unterhalb der Fensterklasse medium', () => {
		const funde = sammleQuelldateien(srcRoot)
			.filter((f) => f.endsWith('.svelte'))
			.flatMap((f) =>
				knoepfe(ohneKommentare(readFileSync(f, 'utf8')))
					.filter((k) => /\bw-full\b/.test(k.kopf) && !/\b(?:sm|md):w-auto\b/.test(k.kopf))
					.map((k) => `${relPfad(f)}: ${k.kopf.replace(/\s+/g, ' ').slice(0, 80)}`)
			);
		expect(funde, 'w-full sm:w-auto: am Desktop behält der Knopf seine Breite').toEqual([]);
	});
});
