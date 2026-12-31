import { dequeueOfflineAction } from './offlineWarteschlange.js';
import { melde } from '../../inventur/lib/store.svelte.js';
import { aufgedruckteNummer } from '../utils/altsoftwareEtikett.js';
import { verbindeSaetze } from '../utils/format.js';
import { zuPruefendeFuer } from './offlinePruefung.js';

// Die Antwort der Nachbuch-Tür: Was der Server entschieden hat, verlässt die Warteschlange, und was
// ein Mensch ansehen muss, sagt die Theke an. offlineSync.svelte.js schickt die Portionen.

// 502 bis 504 und 423: Gebucht hat der Server nicht (Neustart, Sitzung nicht lesbar, gesperrt).
export const nichtErreicht = (/** @type {Response} */ res) =>
	[423, 502, 503, 504].includes(res.status);

// Endgueltige Ergebnisse: Der Eintrag ist erledigt und fliegt aus der Warteschlange.
// „wiederholen" ist das einzige, das NICHT endgueltig ist (Server nicht erreichbar, der
// Schluessel wird gerade gebucht, oder ein frueherer Scan desselben Buchs wartet) — dort endet die
// Runde.
const NACHBUCH_ENDGUELTIG = new Set([
	'ausgeliehen',
	'umgebucht',
	'bereits_ausgeliehen',
	'zurueckgegeben',
	'nur_reaktiviert',
	'nicht_gebucht',
	'veraltet',
	'bereits_gebucht'
]);

// Erledigt ist nur, was der Server entschieden hat. Acht der neun Antworten der Nachbuch-Tür
// sind endgültig (gebucht, umgebucht, schon dagewesen, abgelehnt): Der Eintrag gehört aus der
// Warteschlange. „wiederholen" heißt das Gegenteil (Server nicht erreichbar, derselbe Schlüssel
// wird gerade gebucht, oder ein früherer Scan desselben Buchs wartet): Der Eintrag bleibt liegen,
// und die Runde endet. Ein Schlüssel ohne Antwort bleibt ebenfalls liegen: Schweigen ist kein
// Erfolg.
/**
 * @param {any} antwort
 * @param {import('./offlineWarteschlange.js').OfflineEintrag[]} batchItems
 * @returns {Promise<{ pruefen: { barcode: string, meldung: string }[], weiter: boolean }>}
 */
export async function verarbeiteNachbuchErgebnisse(antwort, batchItems) {
	/** @type {{ barcode: string, meldung: string }[]} */
	const pruefen = [];
	let weiter = true;

	const versatz = Number(antwort?.uhr_versatz_sekunden ?? 0);
	if (Math.abs(versatz) > 60) {
		// Kein Abbruch: Der Server rechnet den Versatz selbst heraus. Die Zeile sagt nur,
		// dass die Uhr dieses Rechners deutlich falsch geht — das gehoert in die Wartung.
		console.warn(`Offline-Sync: Uhr dieses Rechners weicht um ${versatz} s ab.`);
	}

	// Nachschlagewerk als schlichtes Objekt: Reaktiv muss hier nichts sein, das Ding lebt nur
	// fuer die Dauer dieser Auswertung.
	/** @type {Record<string, any>} */
	const nachSchluessel = Object.create(null);
	for (const e of antwort?.ergebnisse ?? []) if (e?.schluessel) nachSchluessel[e.schluessel] = e;

	for (const posten of batchItems) {
		const erg = nachSchluessel[posten.id];
		if (!erg || !NACHBUCH_ENDGUELTIG.has(erg.ergebnis)) {
			weiter = false;
			continue;
		}

		pruefen.push(...zuPruefendeFuer(posten, erg));
		await dequeueOfflineAction(posten.id);
	}
	return { pruefen, weiter };
}

// Sagt dem Bediener, was er von Hand klären muss — mit Barcode und Grund je Eintrag. Das
// Muster steht im Haus schon fertig (useFehlbestand: „n gelöscht, m übersprungen").
/** @param {{ barcode: string, meldung: string }[]} pruefen */
export function meldeZuPruefende(pruefen) {
	if (pruefen.length === 0) return;
	const liste = pruefen.map((p) => `„${aufgedruckteNummer(p.barcode)}“: ${p.meldung}`).join('; ');
	const n = pruefen.length;
	const satz = n === 1 ? `Offline-Scan ${liste}` : `${n} Offline-Scans brauchen Prüfung: ${liste}`;
	melde(verbindeSaetze(satz, 'Bitte von Hand prüfen'), 'error');
}
