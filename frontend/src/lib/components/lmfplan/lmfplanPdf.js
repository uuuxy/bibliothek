// „Als PDF“ im Planer: das Blatt, das die Schulleitung abnimmt. Der Server zeichnet den gespeicherten
// Plan; was der Planer schon zeigt, aber noch nicht gespeichert ist, fehlte darauf ohne Hinweis.
// Deshalb wird es zuerst gespeichert, wie beim Veröffentlichen: Papier und Programm zeigen dasselbe.

import { melde } from '../../../inventur/lib/store.svelte.js';
import { bestaetigen } from '../../stores/bestaetigung.svelte.js';
import { fehlertext } from '../../utils/fehlertext.js';
import { ankerGesetzt, entwurfAus, ladePdf } from './lmfplanDienst.js';

/** @typedef {{ art: string, stand: import('./lmfplanDienst.js').PlanStand | null, entwurf: import('./lmfplanDienst.js').PlanEntwurf }} Gezeigt */

/** Zeigt der Planer etwas, das im gespeicherten Plan fehlt? Auch eine Klasse, die er selbst
 *  eingesetzt hat (lmfplanEinplanen.js), und der ganze Vorschlag, solange kein Plan läuft. Ohne
 *  Zeilen oder ohne Zeitraum gibt es am Vorschlag nichts zu speichern.
 *  @param {Gezeigt} gezeigt */
export function fehltImPdf({ art, stand, entwurf }) {
	if (stand?.plan && !stand.vorbei)
		return JSON.stringify(entwurf) !== JSON.stringify(entwurfAus(stand));
	return entwurf.zeilen.length > 0 && ankerGesetzt(art, entwurf);
}

/** Bei einem veröffentlichten Plan gilt jede Speicherung sofort: Dort fragt der Knopf vorher.
 *  @param {string} art */
function fragtVorher(art) {
	const fristen = art === 'rueckgabe' ? ', und die Termine werden die Fristen der Klassen' : '';
	return bestaetigen({
		titel: 'Änderungen zuerst speichern?',
		text: `Das PDF zeigt nur, was gespeichert ist. Der Plan ist veröffentlicht: Das Kollegium sieht die Änderungen sofort im Portal${fristen}.`,
		aktion: 'Speichern und als PDF'
	});
}

/** @param {Gezeigt} gezeigt
 *  @param {(art: string, entwurf: Gezeigt['entwurf']) => Promise<boolean>} speichern meldet selbst */
export async function alsPdf({ art, stand, entwurf }, speichern) {
	if (fehltImPdf({ art, stand, entwurf })) {
		const veroeffentlicht = stand?.plan?.veroeffentlicht_am && !stand.vorbei;
		if (veroeffentlicht && !(await fragtVorher(art))) return;
		if (!(await speichern(art, entwurf))) return;
	}
	await ladePdf(true).catch((e) => melde(fehlertext(e), 'error'));
}
