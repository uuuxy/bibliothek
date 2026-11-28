import { describe, it, expect } from 'vitest';
import { readFileSync } from 'node:fs';
import { srcRoot, sammleQuelldateien, relPfad, ohneKommentare } from './hygiene-quellen.js';

// Ratsche: Ein Dateifeld trägt einen Namen, oder es ist für niemanden da (hidden).
//
// Den Dialog öffnet meist ein Knopf, der das Feld dahinter anklickt. Nur für das Auge versteckt
// (sr-only) bleibt das Feld für ein Vorlesegerät stehen, als zweiter Knopf ohne Namen. WCAG 2.1,
// 4.1.2 Name, Role, Value; axe-Regel „label“.
//
// e2e/barrierefreiheit-axe.spec.js öffnet nur die Hauptansichten. Sieht nicht: ein Feld, dessen Typ
// oder Klasse aus einem Ausdruck kommt, und ein Feld hinter einem label mit for.

/**
 * Alle Dateifelder einer Quelle mit ihrem Kopf und ob sie in einem label stehen.
 * @param {string} quelle
 */
function dateifelder(quelle) {
	return [...quelle.matchAll(/<input\b(?:=>|[^>])*?\btype="file"(?:=>|[^>])*>/g)].map((t) => {
		const davor = quelle.slice(0, t.index);
		const imLabel =
			(davor.match(/<label[\s>]/g) ?? []).length > (davor.match(/<\/label\s*>/g) ?? []).length;
		return { kopf: t[0], imLabel };
	});
}

/** @param {{ kopf: string, imLabel: boolean }} feld */
function istInOrdnung({ kopf, imLabel }) {
	const versteckt = /\shidden[\s/>]/.test(kopf) || /\bclass="(?:[^"]*\s)?hidden[\s"]/.test(kopf);
	return versteckt || imLabel || /\saria-label(?:ledby)?=/.test(kopf);
}

/** Alle Dateifelder im Quellbaum. */
function fundstellen() {
	return sammleQuelldateien(srcRoot)
		.filter((datei) => datei.endsWith('.svelte'))
		.flatMap((datei) =>
			dateifelder(ohneKommentare(readFileSync(datei, 'utf8'))).map((feld) => ({
				ort: relPfad(datei),
				gut: istInOrdnung(feld)
			}))
		);
}

describe('Ein Dateifeld trägt einen Namen oder ist versteckt', () => {
	it('der Detektor trennt die Fälle', () => {
		const faelle = [
			['<input type="file" class="sr-only" tabindex="-1" />', false],
			['<input type="file" onchange={(e) => (datei = nimmDatei(e))} class="sr-only" />', false],
			['<input type="file" class="overflow-hidden" />', false],
			['<input type="file" onchange={(e) => (datei = nimmDatei(e))} class="hidden" />', true],
			['<input type="file" hidden onchange={lade} />', true],
			['<input type="file" aria-label="Bild" />', true],
			['<label class="x"><input type="file" class="sr-only" /> Datei wählen</label>', true],
			['<label>Titel</label\n><input type="file" class="sr-only" />', false]
		];
		expect(faelle.map(([quelle]) => dateifelder(String(quelle)).map(istInOrdnung))).toEqual(
			faelle.map(([, gut]) => [gut])
		);
	});

	it('findet die Dateifelder im Quellbaum', () => {
		expect(fundstellen().length).toBeGreaterThan(6);
	});

	it('jedes Dateifeld ist in Ordnung', () => {
		expect(
			fundstellen()
				.filter((f) => !f.gut)
				.map((f) => f.ort),
			'Ein Dateifeld, das ein Knopf öffnet, trägt class="hidden"; ein sichtbares trägt ein aria-label'
		).toEqual([]);
	});
});
