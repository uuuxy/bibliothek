import { describe, it, expect } from 'vitest';
import { readFileSync } from 'node:fs';
import { srcRoot, sammleQuelldateien, relPfad, ohneKommentare, koepfe } from './hygiene-quellen.js';

// Ratsche: Jede Liste mit Kästchen zum Auswählen kennt Umschalt+Klick und Strg/Cmd+A.
//
// M3, Desktop: „Select a range: Shift + click“, „Select all: Control + A, or Cmd + A (Mac)“.
// Die Regel steht einmal in actions/mehrfachauswahl.js; eine Liste trägt {@attach mehrfachauswahl},
// ihr Kästchen für alle im Tabellenkopf data-auswahl-alle. Erkannt wird eine Liste an einem
// Kästchen in einem {#each}: <Kaestchen> oder <BuchZeile auswahl=…>, auch in einem Snippet, das
// die Schleife rendert.
//
// M3, Checkbox: „If some, but not all, child checkboxes are checked, the parent checkbox becomes
// an indeterminate checkbox“: Das Kästchen für alle trägt indeterminate. Die Leiste zur Auswahl
// sagt „ausgewählt“ wie das Kästchen „auswählen“ (Android: „Alle auswählen“, „%d ausgewählt“);
// „markiert“ heißt im Programm ein dauerhaftes Merkmal (als Filter, als gefunden).
//
// Sieht nicht: Zeilen aus einem eigenen Bauteil (BestandstabelleZeile, ExemplarKarte), deren
// Schleife im Elternteil steht, und Kästchen ohne ui/Kaestchen.

/** Kästchen in Schleifen, die keine Auswahl sind, mit Grund. */
const KEINE_AUSWAHL = {
	// Das Kästchen meldet ein Exemplar als gefunden; Umschalt+Klick löste das für viele aus.
	'src/lib/components/inventur/FehlbestandTabelle.svelte': 'Aktion je Zeile',
	// Optionen eines Formulars (welche Mails über den zweiten Absender gehen); Strg+A wählte
	// sonst auf der Einstellungsseite alle Mailarten.
	'src/lib/components/admin/MailZweiterAbsender.svelte': 'Optionen eines Formulars',
	// Optionen eines Formulars (für welche Bereiche ein Konto zuständig ist); Strg+A markiert im
	// Dialog den Text eines Felds, nicht alle Bereiche.
	'src/lib/components/benutzer/KontoBearbeitenDialog.svelte': 'Optionen eines Formulars'
};

const TRAEGT_AUSWAHL = /\{@attach mehrfachauswahl\}/;

/** Zeichnet der Kopf ein Kästchen: ui/Kaestchen oder ui/BuchZeile mit auswahl? @param {string} kopf */
const istKaestchen = (kopf) => kopf.startsWith('<Kaestchen') || /\bauswahl=/.test(kopf);

/** Die Snippets, die ein Kästchen zeichnen. @param {string} quelle */
function snippetsMitKaestchen(quelle) {
	const namen = new Set();
	for (const m of quelle.matchAll(/\{#snippet\s+(\w+)[\s\S]*?\{\/snippet\}/g)) {
		if ([...koepfe(m[0], 'Kaestchen'), ...koepfe(m[0], 'BuchZeile')].some(istKaestchen)) {
			namen.add(m[1]);
		}
	}
	return namen;
}

/** Steht ein Kästchen innerhalb eines {#each}-Blocks, auch über ein Snippet? @param {string} quelle */
function kaestchenInSchleife(quelle) {
	const snippets = snippetsMitKaestchen(quelle);
	let tiefe = 0;
	for (const m of quelle.matchAll(
		/\{#each\b|\{\/each\}|<(?:Kaestchen|BuchZeile)\b|\{@render\s+(\w+)/g
	)) {
		if (m[0] === '{#each') tiefe++;
		else if (m[0] === '{/each}') tiefe--;
		else if (tiefe === 0) continue;
		else if (
			m[1] ? snippets.has(m[1]) : istKaestchen(koepfe(quelle.slice(m.index), m[0].slice(1))[0])
		) {
			return true;
		}
	}
	return false;
}

/** Kästchen im Tabellenkopf ohne data-auswahl-alle. @param {string} quelle */
function kopfOhneMarke(quelle) {
	return [...quelle.matchAll(/<thead[\s\S]*?<\/thead>/g)].some((kopf) =>
		koepfe(kopf[0], 'Kaestchen').some((k) => !/data-auswahl-alle/.test(k))
	);
}

/** Kästchen für alle ohne den Strich bei teilweiser Auswahl. @param {string} quelle */
const alleOhneStrich = (quelle) =>
	koepfe(quelle, 'Kaestchen').some(
		(k) => /data-auswahl-alle/.test(k) && !/\bindeterminate\b/.test(k)
	);

/** Kästchen für alle ohne Sperre über einer leeren Liste. @param {string} quelle */
const alleOhneSperre = (quelle) =>
	koepfe(quelle, 'Kaestchen').some((k) => /data-auswahl-alle/.test(k) && !/\bdisabled\b/.test(k));

/** Kästchen für alle, die nur über Zeilen stehen: Ein Zweig davor fängt die leere Liste ab. */
const NUR_UEBER_ZEILEN = {
	'src/lib/components/katalog/Buecherstapel.svelte': 'nur bei stapel.buecher.length > 0',
	'src/lib/components/etiketten/EtikettenListe.svelte':
		'EtikettenNachdruck, nach offen.length === 0',
	'src/lib/components/etiketten/EtikettBarcodeSchritt.svelte':
		'nach vorhandeneExemplare.length === 0',
	'src/lib/components/leser/AktiveLeserListe.svelte': 'nach leserListe.length === 0',
	'src/lib/components/leser/EhemaligeTabelle.svelte': 'EhemaligeListe, nach zeilen.length === 0'
};

/** Der Kopf ohne Ausdrücke: Dort stehen Namen aus dem Code, kein Text. @param {string} kopf */
const sichtbarerText = (kopf) => kopf.replace(/\{[^{}]*\}/g, '');

function dateien() {
	return sammleQuelldateien(srcRoot)
		.filter((f) => f.endsWith('.svelte'))
		.map((f) => ({ pfad: relPfad(f), quelle: ohneKommentare(readFileSync(f, 'utf8')) }));
}

describe('Mehrfachauswahl in jeder Liste mit Kästchen (M3, Desktop)', () => {
	it('der Detektor erkennt Kästchen in Schleifen und unmarkierte Kopf-Kästchen', () => {
		expect(kaestchenInSchleife('{#each a as x}<Kaestchen checked />{/each}')).toBe(true);
		expect(kaestchenInSchleife('{#each a as x}{x}{/each}<Kaestchen etikett="Alle" />')).toBe(false);
		expect(kaestchenInSchleife('{#each a as x}<BuchZeile auswahl={z} />{/each}')).toBe(true);
		expect(kaestchenInSchleife('{#each a as x}<BuchZeile titel={x} />{/each}')).toBe(false);
		expect(
			kaestchenInSchleife(
				'{#snippet zeile(x)}<BuchZeile auswahl={z}></BuchZeile>{/snippet}{#each a as x}{@render zeile(x)}{/each}'
			)
		).toBe(true);
		expect(kopfOhneMarke('<thead><tr><th><Kaestchen checked={a} /></th></tr></thead>')).toBe(true);
		expect(kopfOhneMarke('<thead><Kaestchen\n\tdata-auswahl-alle\n\tchecked={a}\n/></thead>')).toBe(
			false
		);
		// Ein „>“ in einem Ausdruck beendet den Kopf nicht.
		expect(
			kopfOhneMarke('<thead><Kaestchen indeterminate={n > 0} onchange={() => a()} /></thead>')
		).toBe(true);
		expect(alleOhneStrich('<Kaestchen data-auswahl-alle checked={a} onchange={() => b()} />')).toBe(
			true
		);
		expect(alleOhneStrich('<Kaestchen data-auswahl-alle indeterminate={n > 0 && !a} />')).toBe(
			false
		);
		expect(alleOhneStrich('<Kaestchen checked={a} />')).toBe(false);
		expect(alleOhneSperre('<Kaestchen data-auswahl-alle checked={a} />')).toBe(true);
		expect(alleOhneSperre('<Kaestchen data-auswahl-alle disabled={x.length === 0} />')).toBe(false);
		expect(sichtbarerText('<AuswahlLeiste satz="{markiert.length} ausgewählt"')).not.toMatch(
			/markier/
		);
	});

	it('jede Liste mit Kästchen in einer Schleife trägt {@attach mehrfachauswahl}', () => {
		const listen = dateien().filter((d) => kaestchenInSchleife(d.quelle));
		// Fände der Detektor keine, bliebe die Ratsche still grün.
		expect(listen.length).toBeGreaterThan(8);
		expect(
			listen
				.filter((d) => !TRAEGT_AUSWAHL.test(d.quelle) && !(d.pfad in KEINE_AUSWAHL))
				.map((d) => d.pfad),
			'Eine Liste mit Kästchen trägt {@attach mehrfachauswahl} (actions/mehrfachauswahl.js).'
		).toEqual([]);
	});

	it('das Kästchen im Kopf einer solchen Liste trägt data-auswahl-alle', () => {
		expect(
			dateien()
				.filter((d) => TRAEGT_AUSWAHL.test(d.quelle) && kopfOhneMarke(d.quelle))
				.map((d) => d.pfad)
		).toEqual([]);
	});

	it('das Kästchen für alle zeigt bei teilweiser Auswahl den Strich', () => {
		const mitAlle = dateien().filter((d) =>
			koepfe(d.quelle, 'Kaestchen').some((k) => /data-auswahl-alle/.test(k))
		);
		expect(mitAlle.length).toBeGreaterThan(4);
		expect(mitAlle.filter((d) => alleOhneStrich(d.quelle)).map((d) => d.pfad)).toEqual([]);
	});

	// Über einer leeren Liste behielt das Kästchen für alle nach einem Klick seinen Haken: Es führt
	// einen eigenen Stand, solange `checked` sich nicht ändert (ui/Kaestchen.svelte), und „alle“ von
	// keiner Zeile ändert nichts. M3, States: „A disabled state communicates when a component or
	// element isn’t interactive“.
	it('das Kästchen für alle ist über einer leeren Liste gesperrt', () => {
		const mitAlle = dateien().filter((d) =>
			koepfe(d.quelle, 'Kaestchen').some((k) => /data-auswahl-alle/.test(k))
		);
		expect(mitAlle.length).toBeGreaterThan(4);
		expect(
			mitAlle
				.filter((d) => alleOhneSperre(d.quelle) && !(d.pfad in NUR_UEBER_ZEILEN))
				.map((d) => d.pfad),
			'disabled={liste.length === 0} wie in SchlagwortTabelle, sonst gehört die Liste in NUR_UEBER_ZEILEN'
		).toEqual([]);
		const ohneSperre = new Set(mitAlle.filter((d) => alleOhneSperre(d.quelle)).map((d) => d.pfad));
		expect(Object.keys(NUR_UEBER_ZEILEN).filter((p) => !ohneSperre.has(p))).toEqual([]);
	});

	it('die Leiste zur Auswahl sagt „ausgewählt“, nicht „markiert“', () => {
		const leisten = dateien().flatMap((d) =>
			koepfe(d.quelle, 'AuswahlLeiste').map((kopf) => ({ pfad: d.pfad, kopf }))
		);
		expect(leisten.length).toBeGreaterThan(3);
		expect(
			leisten.filter((l) => /markier/i.test(sichtbarerText(l.kopf))).map((l) => l.pfad)
		).toEqual([]);
	});

	it('jede Ausnahme trifft noch eine Liste', () => {
		const mitSchleife = new Set(
			dateien()
				.filter((d) => kaestchenInSchleife(d.quelle))
				.map((d) => d.pfad)
		);
		expect(Object.keys(KEINE_AUSWAHL).filter((p) => !mitSchleife.has(p))).toEqual([]);
	});
});
