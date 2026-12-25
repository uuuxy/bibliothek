import { describe, it, expect } from 'vitest';
import { readFileSync } from 'node:fs';
import { srcRoot, sammleQuelldateien, relPfad, ohneKommentare } from './hygiene-quellen.js';

// M3, Dialogs: „General errors such as network issues preventing saving or submitting should
// appear in a basic dialog when the confirming action fails.“ Scheitert die Aktion eines
// Dialogs, sagt es ui/dialogAnfrage (`lauf.scheitert`) in einem eigenen Dialog mit „Erneut
// versuchen“, und der Dialog bleibt mit den Eingaben stehen. Die Snackbar nimmt er nur, wenn er
// schon zu ist. apiPost, apiPut und apiDelete melden selbst mit der Snackbar (apiFetch.js), ein
// `addToast(…, 'error')` ebenso; in einer Datei mit Dialog verrät beides den alten Weg. Gezählt
// wird jede Nennung außerhalb der Importe, auch die gewählte: `(neu ? apiPost : apiPut)(…)`.
// Nicht gesehen wird Logik, die in einer eigenen .svelte.js steht (bescheidFormular, useLeserakte).
const MELDET_MIT_SNACKBAR =
	/\b(apiPost|apiPut|apiDelete)\b|addToast\((?:[^()]|\([^()]*\))*,\s*'error'/g;
const IMPORT = /^\s*import\b[\s\S]*?\bfrom\s*['"][^'"]+['"];?/gm;
const ZEIGT_DIALOG = /<(Dialog|EingabeDialog)\b/;

/** @param {string} quelle */
const snackbarFehler = (quelle) => {
	const ohne = ohneKommentare(quelle).replace(IMPORT, '');
	return ZEIGT_DIALOG.test(ohne) ? (ohne.match(MELDET_MIT_SNACKBAR) ?? []).length : 0;
};

// Abweichung mit Grund: Diese Stellen melden außerhalb eines Dialogs.
/** @type {Record<string, number>} */
const AUSSERHALB = {
	// „Rückgängig“ steht in der Meldung; der Dialog ist dann zu.
	'src/inventur/lib/components/SchlagwortDialog.svelte': 1,
	// „Fach löschen“: Die Rückfrage ist zu, wenn gelöscht wird (stores/bestaetigung).
	'src/lib/components/systematik/Faecher.svelte': 1,
	// „Bezahlt“ steht in der Zeile; nur der Storno-Dialog nimmt lauf.scheitert.
	'src/lib/components/leserakte/LeserGebuehrenKarte.svelte': 1
};

describe('Dialoge melden ihr Scheitern in einem eigenen Dialog', () => {
	it('der Detektor erkennt den alten Weg und lässt den neuen durch', () => {
		expect(snackbarFehler('<Dialog>x</Dialog><script>await apiPut(u, d);</script>')).toBe(1);
		expect(snackbarFehler('<EingabeDialog />\nawait (neu ? apiPost : apiPut)(u, d);')).toBe(2);
		expect(
			snackbarFehler("\timport { apiPost,\n\t\tapiPut } from '../../apiFetch.js';\n<Dialog />"),
			'Import allein'
		).toBe(0);
		expect(
			snackbarFehler(
				"<EingabeDialog />\nsnackbars.addToast(await leseApiFehler(res, 'Nein'), 'error');"
			)
		).toBe(1);
		expect(snackbarFehler('<Dialog />\nlauf.scheitert(text, "Nicht geändert", speichern);')).toBe(
			0
		);
		expect(snackbarFehler("<Dialog />\nsnackbars.addToast('Gespeichert', 'success');")).toBe(0);
		expect(snackbarFehler('await apiPut(u, d);'), 'ohne Dialog keine Aussage').toBe(0);
		expect(snackbarFehler('<Dialog />\n// apiPut( meldete früher selbst'), 'Kommentar').toBe(0);
	});

	it('kein Dialog meldet mit der Snackbar, außer den genannten Stellen', () => {
		const dateien = sammleQuelldateien(srcRoot).filter((f) => f.endsWith('.svelte'));
		const mitDialog = dateien.filter((f) => ZEIGT_DIALOG.test(readFileSync(f, 'utf8')));
		expect(mitDialog.length, 'die Suche findet die Dialoge').toBeGreaterThan(25);

		/** @type {Record<string, number>} */
		const funde = {};
		for (const f of mitDialog) {
			const n = snackbarFehler(readFileSync(f, 'utf8'));
			if (n > 0) funde[relPfad(f)] = n;
		}
		expect(
			funde,
			'Ein Dialog meldet ein Scheitern mit der Snackbar. Bitte ui/dialogAnfrage nehmen ' +
				'(lauf.scheitert, Muster: bestellungen/BestellMittelDialog.svelte); steht die Stelle ' +
				'außerhalb des Dialogs, mit Grund in AUSSERHALB eintragen. Ist eine Ausnahme ' +
				'weggefallen, bitte austragen.'
		).toEqual(AUSSERHALB);
	});
});
