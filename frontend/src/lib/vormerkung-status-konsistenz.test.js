import { describe, it, expect } from 'vitest';
import { readdirSync, readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { dirname, join } from 'node:path';
import { ohneKommentare, relPfad, sammleQuelldateien, srcRoot } from './hygiene-quellen.js';

// Vokabular-Drift-Gate für vormerkungen.status (Vokabular-Sweep 19.08.2026).
//
// Die Statuswerte einer Vormerkung leben in der DB (chk_vormerkung_status in schema.sql)
// UND in der Oberfläche, die je Status etwas anderes zeigen muss. Bis zum 19.08.2026
// kannte die Oberfläche 'abholbereit' nicht: LeserVormerkungenKarte.svelte zeigte JEDE
// Reservierung als „Wartet seit …" — auch eine, die zur Abholung bereitlag und deren
// Frist bald verfiel. Der Zustand war in DB und Backend real, nur nirgends sichtbar.
//
// Dieses Gate hält die beiden Ebenen deckungsgleich: Jeder Statuswert, den die Datenbank
// erlaubt (und den der Verfall-/Zuteilungs-Cron real setzt), muss in der Oberfläche
// vorkommen. Bauform wie etikettformate-konsistenz.test.js — frei, deterministisch,
// Millisekunden. Kommt ein Status hinzu (z. B. 'verlaengert'), schlägt es rot aus, bis
// die Oberfläche ihn behandelt.

const libDir = dirname(fileURLToPath(import.meta.url));
const repoRoot = join(libDir, '..', '..', '..');

const schema = readFileSync(join(repoRoot, 'schema.sql'), 'utf8');
// Den Stand formuliert ein Helfer, und jede Anzeige der Vormerkungen muss ihn nutzen: Eine Anzeige
// mit eigener Formel zeigte eine abholbereite Vormerkung still als wartend.
const uiQuellen = [readFileSync(join(libDir, 'utils', 'vormerkungStand.js'), 'utf8')];
const anzeigen = [
	join('components', 'leserakte', 'LeserVormerkungenKarte.svelte'),
	join('components', 'buchakte', 'BuchakteVormerkungen.svelte'),
	join('components', 'katalog', 'OpacAusleihen.svelte'),
	join('components', 'katalog', 'OpacTreffer.svelte')
];

/** Liest die erlaubten Statuswerte aus chk_vormerkung_status. */
function statusWerteAusSchema() {
	const m = schema.match(/chk_vormerkung_status[\s\S]*?CHECK\s*\(status IN \(([^)]*)\)\)/);
	if (!m) throw new Error('chk_vormerkung_status nicht in schema.sql gefunden');
	return [...m[1].matchAll(/'([^']+)'/g)].map((x) => x[1]);
}

// 'wartend' ist der DOKUMENTIERTE Default: Die Oberfläche rendert ihn (und alles
// Unbekannte) als "Wartet seit …", ohne den Wert als Literal zu führen. Jeder Status
// DARÜBER HINAUS muss explizit behandelt werden — sonst zeigt die Oberfläche einen real
// gesetzten Zustand still als "wartend", genau der Bug, den dieses Gate schließt.
const DEFAULT_STATUS = 'wartend';

describe('Vormerkung-Status-Vokabular', () => {
	it('behandelt jeden von der DB erlaubten Nicht-Default-Status explizit in der Oberfläche', () => {
		const werte = statusWerteAusSchema();
		// Sanity-Floor: die Regex muss wirklich etwas gefunden haben.
		expect(werte.length).toBeGreaterThanOrEqual(2);
		expect(werte).toContain('abholbereit');
		expect(werte).toContain(DEFAULT_STATUS);

		const ui = uiQuellen.join('\n');
		const fehlend = werte
			.filter((w) => w !== DEFAULT_STATUS)
			.filter((w) => !ui.includes(`'${w}'`) && !ui.includes(`"${w}"`));
		expect(
			fehlend,
			`Diese von der DB erlaubten Vormerkungs-Status werden in keiner Anzeige-Datei explizit\n` +
				`behandelt — die Oberfläche würde sie still als "Wartet seit …" rendern:\n  ${fehlend.join('\n  ')}`
		).toEqual([]);
	});

	it('jede Anzeige der Vormerkungen nimmt den Stand aus dem Helfer', () => {
		for (const datei of anzeigen) {
			const quelle = readFileSync(join(libDir, datei), 'utf8');
			expect(quelle, datei).toContain('vormerkungStand(');
			expect(quelle, `${datei} rechnet den Stand selbst`).not.toMatch(/erstellt_am/);
		}
	});

	// Auf dem Bildschirm heißt es „Reservieren“ (FACHKONZEPT 4); zwei Wörter für dieselbe Sache läse
	// die Theke als zwei Sachen. In der Hilfe bleibt das andere Wort ein Suchwort („~“).
	//
	// Sieht nicht: das klein geschriebene Wort mitten in einem Satz des Codes, dort sieht es aus wie
	// ein Name, und die Sätze des Servers.
	it('heißt auf dem Bildschirm und in der Hilfe Reservierung', () => {
		const hilfe = join(libDir, 'components', 'hilfe', 'text');
		const blaetter = readdirSync(hilfe).map((n) => join(hilfe, n));
		const quellen = sammleQuelldateien(srcRoot);
		expect(blaetter.length).toBeGreaterThan(10);
		expect(quellen.length).toBeGreaterThan(300);
		const funde = [
			...quellen.filter((d) =>
				/(?<![\p{L}\d_$])(Vormerk|Vorgemerkt)/u.test(ohneKommentare(readFileSync(d, 'utf8')))
			),
			...blaetter.filter((d) =>
				/^(?![~@]).*(?<!_)(vormerk|vorgemerkt)/im.test(readFileSync(d, 'utf8'))
			)
		].map(relPfad);
		expect(funde, 'schreib „reservieren“, „reserviert“, „Reservierung“').toEqual([]);
	});
});
