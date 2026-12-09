import { describe, it, expect } from 'vitest';
import { readFileSync, readdirSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { srcRoot } from './hygiene-quellen.js';
import { KATEGORIEN, rechteVon } from './components/einstellungen/kategorien.js';

// Zwei Struktur-Invarianten der Einstellungsseite. Beide sind Antworten auf Fragen aus
// dem Prüfraster vom 22.08.2026 („Konvention statt Regel", „zwei Wahrheitsquellen") —
// und der Punkt ist, dass sie ab jetzt von selbst gestellt werden, statt beim nächsten
// Durchgang von Hand.
//
// Warum es sie braucht: Seit dem 23.08.2026 beruht die Zusicherung „wer eine Kategorie
// speichert, ändert nichts in den anderen" darauf, dass jede Kategorie NUR ihre eigenen
// Felder in den Patch legt. Das ist im Code eine Verabredung zwischen sieben Dateien —
// nichts hindert eine davon, morgen ein fremdes Feld mitzuschicken, und das Backend
// würde es pflichtschuldig schreiben. Der e2e-Test daneben prüft GENAU EIN Paar
// (Datenschutz gegen den Rest); dieser hier prüft alle gegen alle.

const KATEGORIE_DIR = join(srcRoot, 'lib/components/einstellungen/kategorien');
// Die Zuordnung Kategorie → Bauteil steht seit dem 23.09.2026 in KategorieDetail.svelte.
const SHELL = join(srcRoot, 'lib/components/einstellungen/KategorieDetail.svelte');

// Das Vokabular der Einstellungs-Schlüssel — GELESEN aus internal/repository/einstellungen_patch.go,
// nicht danebengeschrieben.
//
// Bis zum 23.08.2026 stand hier eine handgepflegte Kopie der 23 Schlüssel. Sie war
// deckungsgleich, aber das war Zustand und keine Zusicherung: Ein neuer Schlüssel im Go-Struct
// hätte dieses Gate nicht erreicht — es prüft nur, ob jeder Schlüssel SEINER Liste genau einer
// Kategorie zugeordnet ist. Ein Feld, das keine Kategorie schickt, wäre also unsichtbar
// entstanden, und der Server hätte es (seit dem strengen Decoder) beim ersten Versuch mit 400
// abgelehnt. Genau die Bauform, gegen die dieses Gate antritt: zwei Wahrheitsquellen.
const PATCH_GO = join(srcRoot, '../../internal/repository/einstellungen_patch.go');
const ALLE_SCHLUESSEL = [
	...readFileSync(PATCH_GO, 'utf8').matchAll(/json:"([a-z_0-9]+)(?:,[^"]*)?"/g)
].map((m) => m[1]);

// Gegenprobe am Detektor selbst: Liest die Datei nicht (verschoben, umbenannt, Tags
// umgeschrieben), käme eine leere Liste heraus — und ein Gate über eine leere Liste ist
// grün, ohne etwas zu prüfen.
if (ALLE_SCHLUESSEL.length < 20) {
	throw new Error(
		`Das Einstellungs-Vokabular kam mit ${ALLE_SCHLUESSEL.length} Schlüsseln aus ${PATCH_GO} — ` +
			'erwartet sind mindestens 20. Wurde die Datei verschoben oder die json-Tags umgeschrieben?'
	);
}

// Das Recht, das ein Feld beim Speichern verlangt: sein Kennzeichen recht, ebenfalls gelesen.
const RECHT_VON = new Map(
	[
		...readFileSync(PATCH_GO, 'utf8').matchAll(/json:"([a-z_0-9]+)(?:,[^"]*)?" recht:"([a-z_]+)"/g)
	].map((m) => [m[1], m[2]])
);

/**
 * Die Kategorie, unter der eine Datei aus kategorien/ erscheint: der Zweig von KategorieDetail,
 * der sie zeigt, selbst oder über ein Bauteil, das sie einbindet (die Sommerferien stehen in
 * SchuljahreswechselBereich).
 * @param {string} datei
 * @returns {string | undefined} die id aus kategorien.js
 */
function kategorieVon(datei) {
	const shell = readFileSync(SHELL, 'utf8');
	const importe = new Map(
		[...shell.matchAll(/import (\w+) from '([^']+)'/g)].map((m) => [
			m[1],
			join(dirname(SHELL), m[2])
		])
	);
	const zeigt = (/** @type {string} */ tag) =>
		tag === datei.replace('.svelte', '') ||
		(importe.has(tag) && readFileSync(String(importe.get(tag)), 'utf8').includes(`/${datei}'`));
	const zweige = shell.matchAll(/aktiv === '([a-z]+)'[^}]*\}([\s\S]*?)(?=\{:else if|\{\/if\})/g);
	return [...zweige].find((z) => [...z[2].matchAll(/<(\w+)/g)].some((t) => zeigt(t[1])))?.[1];
}

/**
 * Die Eingabe `const eingabe = () => ({ … })` einer Kategorie, und nur sie: Was sie nennt,
 * schickt KategorieRahmen über speichereKategorie, und daran misst der Verlassen-Schutz, was
 * ungespeichert ist.
 *
 * Nicht die ganze Datei durchsuchen: Jede Kategorie LIEST ihre Felder auch
 * (`start.theke_leeren_minuten`), und ein Detektor, der beides in einen Topf wirft,
 * meldet ein Feld weiterhin als versorgt, nachdem der Schreibweg entfernt wurde. Genau
 * das ist beim Rückbau-Versuch passiert: Die Probe blieb grün, obwohl der Schlüssel aus
 * dem Patch verschwunden war. Ein Gate, das seine eigene Aussage nicht hält, ist
 * schlimmer als keins.
 *
 * @param {string} datei
 * @returns {string} der Text der Eingabe (leer, wenn es keine gibt)
 */
function eingabeText(datei) {
	const quelle = readFileSync(join(KATEGORIE_DIR, datei), 'utf8');
	const start = quelle.indexOf('const eingabe = () => (');
	if (start === -1) return '';
	let tiefe = 0;
	for (let i = start + 'const eingabe = () => '.length; i < quelle.length; i++) {
		if (quelle[i] === '(') tiefe++;
		else if (quelle[i] === ')' && --tiefe === 0) return quelle.slice(start, i);
	}
	return quelle.slice(start);
}

/** @param {string} datei @returns {string[]} die Schlüssel, die diese Kategorie SCHREIBT */
function schluesselIn(datei) {
	const eingabe = eingabeText(datei);
	return ALLE_SCHLUESSEL.filter((k) => new RegExp(`\\b${k}\\b`).test(eingabe));
}

/**
 * Der Stand beim Öffnen, den eine Kategorie ihrem Speichern mitgibt: der Text des Objekts
 * `const geladen = { … }` (leer, wenn es keins gibt).
 * @param {string} datei
 * @returns {string}
 */
function geladenerStand(datei) {
	const quelle = readFileSync(join(KATEGORIE_DIR, datei), 'utf8');
	const start = quelle.indexOf('const geladen = {');
	if (start === -1) return '';
	let tiefe = 0;
	for (let i = quelle.indexOf('{', start); i < quelle.length; i++) {
		if (quelle[i] === '{') tiefe++;
		else if (quelle[i] === '}' && --tiefe === 0) return quelle.slice(start, i);
	}
	return quelle.slice(start);
}

describe('Einstellungs-Kategorien', () => {
	// Gespeichert wird nur, was vom Stand beim Öffnen abweicht (einstellungenSpeichern.js).
	// Ein Feld, das in der Eingabe steht und im Stand fehlt, weicht immer ab: Es ginge bei jedem
	// Speichern mit und überschriebe, was ein anderer Platz inzwischen gespeichert hat.
	it('gibt für jedes Feld, das eine Kategorie speichert, den Stand beim Öffnen mit', () => {
		const dateien = readdirSync(KATEGORIE_DIR).filter(
			(f) => f.endsWith('.svelte') && schluesselIn(f).length > 0
		);
		expect(dateien.length, 'der Detektor findet keine speichernde Kategorie').toBeGreaterThan(5);
		const ohneStand = dateien.flatMap((datei) => {
			const stand = geladenerStand(datei);
			const inEingabe = /\bgeladen\b/.test(eingabeText(datei));
			return schluesselIn(datei)
				.filter((k) => !inEingabe || !new RegExp(`\\b${k}:`).test(stand))
				.map((k) => `${datei}: ${k}`);
		});
		expect(
			ohneStand,
			'Diese Felder gehen bei jedem Speichern mit, auch unverändert — im Objekt „geladen" ' +
				'der Kategorie eintragen und „geladen" in ihre Eingabe geben'
		).toEqual([]);
	});

	it('lässt keine zwei Kategorien dasselbe Feld anfassen', () => {
		/** @type {Map<string, string[]>} */
		const besitzer = new Map();
		for (const datei of readdirSync(KATEGORIE_DIR).filter((f) => f.endsWith('.svelte'))) {
			for (const k of schluesselIn(datei)) {
				besitzer.set(k, [...(besitzer.get(k) ?? []), datei]);
			}
		}

		const doppelt = [...besitzer.entries()].filter(([, dateien]) => dateien.length > 1);
		expect(
			doppelt,
			`Diese Einstellungen werden von mehr als einer Kategorie geschrieben:\n` +
				doppelt.map(([k, d]) => `  ${k}: ${d.join(', ')}`).join('\n') +
				`\nDamit überschreibt ein Speichern in der einen still, was in der anderen steht —\n` +
				`genau der Zustand, den der Umbau vom 23.08.2026 beendet hat.`
		).toEqual([]);
	});

	it('lässt kein Einstellungsfeld ohne Kategorie zurück', () => {
		const vergeben = new Set(
			readdirSync(KATEGORIE_DIR)
				.filter((f) => f.endsWith('.svelte'))
				.flatMap(schluesselIn)
		);
		const heimatlos = ALLE_SCHLUESSEL.filter((k) => !vergeben.has(k));
		expect(
			heimatlos,
			`Diese Einstellungen kann niemand mehr ändern — sie stehen in keiner Kategorie:\n  ` +
				`${heimatlos.join(', ')}\nEin Feld, das die API kennt und die Oberfläche nicht, ` +
				`ist eine tote Einstellung (Bugklasse „Feature hängt an ungesetzter Einstellung").`
		).toEqual([]);
	});

	// Gespeichert wird je Kategorie, und der Server prüft jedes Feld gegen sein Recht
	// (EinstellungenPatch.Rechte). Öffnete eine Kategorie ein anderes Recht, sähe jemand Felder, die
	// er nicht speichern darf; mischte sie zwei, scheiterte das Speichern bei dem, der nur eines hat.
	it('öffnet jede Kategorie mit dem einen Recht, das ihre Felder zum Speichern brauchen', () => {
		expect(RECHT_VON.size, 'der Detektor liest kein Kennzeichen recht').toBe(
			ALLE_SCHLUESSEL.length
		);
		const dateien = readdirSync(KATEGORIE_DIR).filter(
			(f) => f.endsWith('.svelte') && schluesselIn(f).length > 0
		);
		const falsch = dateien.flatMap((datei) => {
			const rechte = [...new Set(schluesselIn(datei).map((k) => RECHT_VON.get(k)))];
			const id = kategorieVon(datei);
			const kategorie = KATEGORIEN.find((k) => k.id === id);
			if (rechte.length !== 1) return [`${datei}: Felder mit ${rechte.join(' und ')}`];
			if (!kategorie) return [`${datei}: in keinem Zweig von KategorieDetail`];
			const oeffnet = rechteVon(kategorie);
			if (!oeffnet.includes(String(rechte[0])))
				return [`${datei}: Felder verlangen ${rechte[0]}, ${id} öffnet ${oeffnet}`];
			// Mehrere Rechte darf nur eine Kategorie tragen, die ihre Felder in einem Bereich zeigt, der
			// jeden Teil hinter dessen Recht stellt (SchuljahreswechselBereich.test.js).
			const direkt = readFileSync(SHELL, 'utf8').includes(`<${datei.replace('.svelte', '')} `);
			return direkt && oeffnet.length > 1
				? [`${datei}: Felder verlangen ${rechte[0]}, ${id} öffnet auch mit ${oeffnet}`]
				: [];
		});
		expect(falsch).toEqual([]);
	});

	it('nennt jede Kategorie in der Liste genauso wie auf ihrer Detailfläche', () => {
		// Der Titel steht zweimal: einmal in der Liste links (kategorien.js), einmal als
		// Überschrift der Detailfläche — und aus ihm entsteht die Beschriftung des
		// Speichern-Knopfes („<Name> speichern"). Driften sie auseinander, heißt die
		// Kategorie links anders als der Knopf rechts.
		const quellen = [
			readFileSync(SHELL, 'utf8'),
			...readdirSync(KATEGORIE_DIR)
				.filter((f) => f.endsWith('.svelte'))
				.map((f) => readFileSync(join(KATEGORIE_DIR, f), 'utf8'))
		].join('\n');

		const ueberschriften = new Set(
			[...quellen.matchAll(/titel="([^"]+)"/g)].map((m) => m[1].replace(/\s+/g, ' '))
		);
		const fehlend = KATEGORIEN.map((k) => k.titel).filter((t) => !ueberschriften.has(t));

		expect(
			fehlend,
			`Diese Kategorien heißen auf ihrer Detailfläche anders als in der Liste ` +
				`(oder haben gar keine Überschrift):\n  ${fehlend.join(', ')}\n` +
				`Gefunden wurden: ${[...ueberschriften].join(' · ')}`
		).toEqual([]);
	});
});
