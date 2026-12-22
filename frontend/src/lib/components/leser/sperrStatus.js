// Die eine Antwort auf „darf dieser Leser ausleihen?" für die Anzeige, dieselbe Regel, die
// der Server an der Theke prüft (pruefeAusleihSperren in internal/service/ausleih_sperren.go):
// die zwei Sperren am Leser, und ein Kollege wird nie gesperrt. Liest jede Stelle ihre eigene
// Spalte, steht ein Gesperrter in der Liste als „Alles ok" da.
//
// ist_gesperrt ist die Sperre, die das Programm setzt (Ehemalige, Papierkorb,
// Anonymisierung); is_manually_blocked die von Hand. Der Knopf in der Akte hebt beide auf
// (internal/api/leser/leser_sperre.go) und richtet sich deshalb nach diesem Prädikat. Eine alte Sperre
// am Konto eines Kollegen zeigt die Anzeige nicht an, weil die Theke sie nicht prüft.
import { istKollegium } from './leserArt.js';

/** Die Spalte „Sperr-Status“ der Ehemaligen ordnet der Server nach derselben Regel
 *  (sqlLeserGesperrt in internal/repository/leser_sortierung.go, Fälle in testdata/leser_status.json).
 *  @param {any} s Leser-Objekt mit art / ist_gesperrt / is_manually_blocked */
export function ausleiheGesperrt(s) {
	if (istKollegium(s)) return false;
	return !!(s?.ist_gesperrt || s?.is_manually_blocked);
}

/**
 * Der Status, den die Leserdatei zeigt und nach dem sie sortiert: überfällig vor gesperrt vor
 * offener Forderung vor alles ok. Eine offene Forderung hält einen Schüler an der Theke an wie eine
 * Sperre (pruefeHinweise in internal/service/ausleih_sperren.go), einen Kollegen nicht. Der Server
 * ordnet nach derselben Regel (sqlStatusRang in internal/repository/leser_sortierung.go);
 * testdata/leser_status.json hält beide gleich.
 * @param {any} s Leser-Objekt mit ueberfaellig_count, forderung_offen und den Feldern von ausleiheGesperrt
 * @returns {'ueberfaellig' | 'gesperrt' | 'forderung' | 'ok'}
 */
export function leserStatus(s) {
	if (s?.ueberfaellig_count > 0) return 'ueberfaellig';
	if (ausleiheGesperrt(s)) return 'gesperrt';
	if (s?.forderung_offen && !istKollegium(s)) return 'forderung';
	return 'ok';
}
